// Package modelbackend sends the model requests of a micro agent from the
// app, for app.ModelRequest. The agents send Anthropic Messages requests. The
// user sets where they go: a backendstore serve run elsewhere (D137), or a
// provider directly with a key kept on the device.
package modelbackend

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/skycoin/skycoin-cx-playground-android/textform"
)

// The providers a request can go to. ProviderBackend is a backendstore
// serve, which holds the key itself. The others are called directly.
const (
	ProviderBackend    = "backend"
	ProviderAnthropic  = "anthropic"
	ProviderOpenAI     = "openai"
	ProviderOpenRouter = "openrouter"
)

// Providers lists the providers in the order the settings screen offers them.
var Providers = []string{ProviderBackend, ProviderAnthropic, ProviderOpenAI, ProviderOpenRouter}

// ProviderDefaultURL is the endpoint of each provider when Settings.URL is
// empty. zclaw-c/main-config.h has the same OpenRouter URL.
var ProviderDefaultURL = map[string]string{
	ProviderBackend:    "http://127.0.0.1:18080",
	ProviderAnthropic:  "https://api.anthropic.com/v1/messages",
	ProviderOpenAI:     "https://api.openai.com/v1/chat/completions",
	ProviderOpenRouter: "https://openrouter.ai/api/v1/chat/completions",
}

// ProviderDefaultModel is the model each direct provider uses when
// Settings.Model is empty. The backend keeps the model the agent names.
var ProviderDefaultModel = map[string]string{
	ProviderAnthropic:  "claude-haiku-5-5",
	ProviderOpenRouter: "qwen/qwen3.8-27b",
}

// Settings say where the model requests of the agents go.
type Settings struct {
	Provider string
	// URL is the backendstore serve URL for ProviderBackend, or the
	// endpoint of a direct provider. Empty means ProviderDefaultURL.
	URL string
	// Model replaces the model the agent names. Empty keeps it for the
	// backend and means ProviderDefaultModel for a direct provider.
	Model string
	// Key is the API key of a direct provider. It is never logged or shown.
	Key string
}

// SettingsFile is the settings file in the app's private files dir.
const SettingsFile = "model-settings.txt"

// SettingsRead reads the settings in dir. Missing settings are the backend
// at its default URL.
func SettingsRead(dir string) (Settings, error) {
	s := Settings{Provider: ProviderBackend}
	b, err := os.ReadFile(filepath.Join(dir, SettingsFile))
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	d, err := textform.Parse(string(b))
	if err != nil {
		return s, err
	}
	section, found := d.Section("model")
	if !found {
		return s, fmt.Errorf("%s: no [model] section", SettingsFile)
	}
	keys, err := section.Keys("provider", "url", "model", "key")
	if err != nil {
		return s, err
	}
	s = Settings{Provider: keys["provider"], URL: keys["url"], Model: keys["model"], Key: keys["key"]}
	if _, known := ProviderDefaultURL[s.Provider]; !known {
		return Settings{Provider: ProviderBackend}, fmt.Errorf("%s: unknown provider %q", SettingsFile, s.Provider)
	}
	return s, nil
}

// SettingsWrite writes s to dir, readable by the app alone.
func SettingsWrite(dir string, s Settings) error {
	var w textform.Writer
	w.Comment("Model backend of the micro agents. Private to the app.")
	w.Section("model")
	w.Key("provider", s.Provider)
	for _, kv := range [][2]string{{"url", s.URL}, {"model", s.Model}, {"key", s.Key}} {
		if kv[1] != "" {
			w.Key(kv[0], kv[1])
		}
	}
	path := filepath.Join(dir, SettingsFile)
	temporary := path + ".new"
	if err := os.WriteFile(temporary, w.Bytes(), 0o600); err != nil {
		return err
	}
	return os.Rename(temporary, path)
}

// Endpoint is the URL a request goes to.
func (s Settings) Endpoint() string {
	url := s.URL
	if url == "" {
		url = ProviderDefaultURL[s.Provider]
	}
	if s.Provider == ProviderBackend {
		return url + "/v1/messages"
	}
	return url
}

// ModelUsed is the model a request goes to, "" when the request keeps its own.
func (s Settings) ModelUsed() string {
	if s.Model != "" || s.Provider == ProviderBackend {
		return s.Model
	}
	return ProviderDefaultModel[s.Provider]
}

// KeyText describes the stored key without showing any of it.
func (s Settings) KeyText() string {
	if s.Key == "" {
		return "no key stored"
	}
	return fmt.Sprintf("key stored, %d characters", len(s.Key))
}

// Summary is one line about the settings for the screen and the log. It
// never holds the key.
func (s Settings) Summary() string {
	model := s.ModelUsed()
	if model == "" {
		model = "the agent's model"
	}
	text := fmt.Sprintf("%s %s, %s", s.Provider, s.Endpoint(), model)
	if s.Provider != ProviderBackend {
		text += ", " + s.KeyText()
	}
	return text
}

// Client sends the requests. Its timeout bounds one model round.
var Client = &http.Client{Timeout: 5 * time.Minute}

// Request sends one Anthropic Messages request body and returns the
// Anthropic reply and its status.
func Request(ctx context.Context, s Settings, body []byte) (int, []byte, error) {
	var err error
	if model := s.ModelUsed(); model != "" {
		if body, err = requestModelSet(body, model); err != nil {
			return 0, nil, err
		}
	}
	openAIFormat := s.Provider == ProviderOpenAI || s.Provider == ProviderOpenRouter
	if openAIFormat {
		if body, err = OpenAIRequestFromAnthropic(body); err != nil {
			return 0, nil, err
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.Endpoint(), bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	switch {
	case s.Provider == ProviderAnthropic:
		req.Header.Set("anthropic-version", "2023-06-01")
		req.Header.Set("x-api-key", s.Key)
	case openAIFormat && s.Key != "":
		req.Header.Set("Authorization", "Bearer "+s.Key)
	}
	resp, err := Client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	reply, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, nil, err
	}
	if openAIFormat {
		return AnthropicReplyFromOpenAI(resp.StatusCode, reply)
	}
	return resp.StatusCode, reply, nil
}

// requestModelSet returns the request with its model replaced, keeping the
// other fields, as backendstore serve -model does.
func requestModelSet(body []byte, model string) ([]byte, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		return nil, err
	}
	encoded, _ := json.Marshal(model)
	fields["model"] = encoded
	return json.Marshal(fields)
}
