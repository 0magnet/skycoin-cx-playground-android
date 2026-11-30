package modelbackend

// The translation between the Anthropic Messages format of the agents and
// the OpenAI chat completions format of OpenAI and OpenRouter. It is a copy
// of microagents-cx.tools/backendstore_provider.go, a module of its own.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

type anthropicBlock struct {
	Type      string          `json:"type"`
	Text      string          `json:"text,omitempty"`
	ID        string          `json:"id,omitempty"`
	Name      string          `json:"name,omitempty"`
	Input     json.RawMessage `json:"input,omitempty"`
	ToolUseID string          `json:"tool_use_id,omitempty"`
	Content   json.RawMessage `json:"content,omitempty"`
	IsError   bool            `json:"is_error,omitempty"`
}

type anthropicMessage struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
}

type anthropicTool struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	InputSchema json.RawMessage `json:"input_schema"`
}

type anthropicRequest struct {
	Model     string             `json:"model"`
	MaxTokens int                `json:"max_tokens,omitempty"`
	System    string             `json:"system,omitempty"`
	Messages  []anthropicMessage `json:"messages"`
	Tools     []anthropicTool    `json:"tools,omitempty"`
}

type anthropicUsage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

type anthropicReply struct {
	ID         string           `json:"id"`
	Type       string           `json:"type"`
	Role       string           `json:"role"`
	Model      string           `json:"model"`
	Content    []anthropicBlock `json:"content"`
	StopReason string           `json:"stop_reason"`
	Usage      *anthropicUsage  `json:"usage,omitempty"`
}

type openAIToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

type openAIMessage struct {
	Role       string           `json:"role"`
	Content    *string          `json:"content"`
	ToolCalls  []openAIToolCall `json:"tool_calls,omitempty"`
	ToolCallID string           `json:"tool_call_id,omitempty"`
}

type openAITool struct {
	Type     string `json:"type"`
	Function struct {
		Name        string          `json:"name"`
		Description string          `json:"description,omitempty"`
		Parameters  json.RawMessage `json:"parameters"`
	} `json:"function"`
}

type openAIRequest struct {
	Model     string          `json:"model"`
	MaxTokens int             `json:"max_tokens,omitempty"`
	Messages  []openAIMessage `json:"messages"`
	Tools     []openAITool    `json:"tools,omitempty"`
}

type openAIReply struct {
	ID      string `json:"id"`
	Model   string `json:"model"`
	Choices []struct {
		Message      openAIMessage `json:"message"`
		FinishReason string        `json:"finish_reason"`
	} `json:"choices"`
	Usage *struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
	} `json:"usage,omitempty"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error,omitempty"`
}

func stringPointer(s string) *string { return &s }

// anthropicBlocks reads message content, a string or a list of blocks.
func anthropicBlocks(content json.RawMessage) ([]anthropicBlock, error) {
	var text string
	if json.Unmarshal(content, &text) == nil {
		return []anthropicBlock{{Type: "text", Text: text}}, nil
	}
	var blocks []anthropicBlock
	err := json.Unmarshal(content, &blocks)
	return blocks, err
}

// toolResultText is the text of a tool_result content, a string or text
// blocks.
func toolResultText(content json.RawMessage) string {
	if len(content) == 0 {
		return ""
	}
	var text string
	if json.Unmarshal(content, &text) == nil {
		return text
	}
	var blocks []anthropicBlock
	json.Unmarshal(content, &blocks)
	var b bytes.Buffer
	for _, block := range blocks {
		b.WriteString(block.Text)
	}
	return b.String()
}

// OpenAIRequestFromAnthropic translates an Anthropic Messages request into
// an OpenAI chat completions request. The system prompt becomes the first
// message, a tool_use block a tool call of the assistant message and a
// tool_result block a message of role tool.
func OpenAIRequestFromAnthropic(body []byte) ([]byte, error) {
	var in anthropicRequest
	if err := json.Unmarshal(body, &in); err != nil {
		return nil, err
	}
	out := openAIRequest{Model: in.Model, MaxTokens: in.MaxTokens}
	if in.System != "" {
		out.Messages = append(out.Messages, openAIMessage{Role: "system", Content: stringPointer(in.System)})
	}
	for _, m := range in.Messages {
		blocks, err := anthropicBlocks(m.Content)
		if err != nil {
			return nil, err
		}
		message := openAIMessage{Role: m.Role}
		var text bytes.Buffer
		for _, b := range blocks {
			switch b.Type {
			case "text":
				text.WriteString(b.Text)
			case "tool_use":
				call := openAIToolCall{ID: b.ID, Type: "function"}
				call.Function.Name = b.Name
				call.Function.Arguments = string(b.Input)
				message.ToolCalls = append(message.ToolCalls, call)
			case "tool_result":
				result := toolResultText(b.Content)
				if b.IsError {
					result = "error: " + result
				}
				out.Messages = append(out.Messages, openAIMessage{Role: "tool", ToolCallID: b.ToolUseID, Content: stringPointer(result)})
			default:
				return nil, fmt.Errorf("content block of type %q has no translation", b.Type)
			}
		}
		if text.Len() > 0 || len(message.ToolCalls) > 0 {
			if text.Len() > 0 || m.Role != "assistant" {
				message.Content = stringPointer(text.String())
			}
			out.Messages = append(out.Messages, message)
		}
	}
	for _, t := range in.Tools {
		tool := openAITool{Type: "function"}
		tool.Function.Name = t.Name
		tool.Function.Description = t.Description
		tool.Function.Parameters = t.InputSchema
		out.Tools = append(out.Tools, tool)
	}
	return json.Marshal(out)
}

// openAIStopReasons maps an OpenAI finish reason to an Anthropic stop
// reason.
var openAIStopReasons = map[string]string{
	"stop":           "end_turn",
	"tool_calls":     "tool_use",
	"function_call":  "tool_use",
	"length":         "max_tokens",
	"content_filter": "refusal",
}

// AnthropicReplyFromOpenAI translates an OpenAI chat completions reply and
// its status into an Anthropic Messages reply. An error reply becomes an
// Anthropic error with the same status.
func AnthropicReplyFromOpenAI(status int, body []byte) (int, []byte, error) {
	var in openAIReply
	if err := json.Unmarshal(body, &in); err != nil || status != http.StatusOK || in.Error != nil || len(in.Choices) == 0 {
		message := string(body)
		kind := "api_error"
		if in.Error != nil {
			message, kind = in.Error.Message, in.Error.Type
		}
		if status == http.StatusOK {
			status = http.StatusBadGateway
		}
		reply, err := json.Marshal(anthropicError{Type: "error", Error: anthropicErrorDetail{Type: kind, Message: message}})
		return status, reply, err
	}
	choice := in.Choices[0]
	out := anthropicReply{ID: in.ID, Type: "message", Role: "assistant", Model: in.Model, StopReason: openAIStopReasons[choice.FinishReason]}
	if out.StopReason == "" {
		out.StopReason = "end_turn"
	}
	if choice.Message.Content != nil && *choice.Message.Content != "" {
		out.Content = append(out.Content, anthropicBlock{Type: "text", Text: *choice.Message.Content})
	}
	for _, call := range choice.Message.ToolCalls {
		input := json.RawMessage(call.Function.Arguments)
		if !json.Valid(input) || len(input) == 0 {
			input = json.RawMessage(`{}`)
		}
		out.Content = append(out.Content, anthropicBlock{Type: "tool_use", ID: call.ID, Name: call.Function.Name, Input: input})
	}
	if len(choice.Message.ToolCalls) > 0 {
		out.StopReason = "tool_use"
	}
	if in.Usage != nil {
		out.Usage = &anthropicUsage{InputTokens: in.Usage.PromptTokens, OutputTokens: in.Usage.CompletionTokens}
	}
	reply, err := json.Marshal(out)
	return status, reply, err
}

type anthropicError struct {
	Type  string               `json:"type"`
	Error anthropicErrorDetail `json:"error"`
}

type anthropicErrorDetail struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}
