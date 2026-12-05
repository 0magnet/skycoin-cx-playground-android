package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

var (
	toolsOnce sync.Once
	toolsDir  string
	toolsErr  error
)

// toolsBinary builds this package once for the test binary and returns the
// path of the program named name, which runs the tool of that name.
func toolsBinary(t *testing.T, name string) string {
	t.Helper()
	toolsOnce.Do(func() {
		toolsDir, toolsErr = os.MkdirTemp("", "microagents-tools-")
		if toolsErr != nil {
			return
		}
		command := exec.Command("go", "build", "-o", filepath.Join(toolsDir, "backendstore"), ".")
		command.Env = append(os.Environ(), "GOWORK=off")
		if output, err := command.CombinedOutput(); err != nil {
			toolsErr = &toolsBuildError{err: err, output: string(output)}
			return
		}
		for _, other := range []string{"codingbench", "testgen", "portlayout"} {
			data, err := os.ReadFile(filepath.Join(toolsDir, "backendstore"))
			if err == nil {
				err = os.WriteFile(filepath.Join(toolsDir, other), data, 0o755)
			}
			if err != nil {
				toolsErr = err
				return
			}
		}
	})
	if toolsErr != nil {
		t.Fatal(toolsErr)
	}
	return filepath.Join(toolsDir, name)
}

type toolsBuildError struct {
	err    error
	output string
}

func (e *toolsBuildError) Error() string { return "go build: " + e.err.Error() + "\n" + e.output }

// TestMain removes the programs toolsBinary built.
func TestMain(m *testing.M) {
	code := m.Run()
	if toolsDir != "" {
		os.RemoveAll(toolsDir)
	}
	os.Exit(code)
}

// serveStart runs serve with the arguments until the test ends and returns
// its URL.
func serveStart(t *testing.T, arguments ...string) string {
	t.Helper()
	address, stop := serveStartStoppable(t, arguments...)
	t.Cleanup(stop)
	return address
}

// serveStartStoppable runs serve with the arguments and returns its URL and
// a function that stops it and waits for it to exit.
func serveStartStoppable(t *testing.T, arguments ...string) (string, func()) {
	t.Helper()
	addressFile := filepath.Join(t.TempDir(), "address")
	done := make(chan error, 1)
	go func() { done <- runServe(append(arguments, "-address-file", addressFile)) }()
	address := addressWait(t, addressFile, done)
	var once sync.Once
	return address, func() {
		once.Do(func() {
			if response, err := http.Get(address + stopPath); err == nil {
				io.Copy(io.Discard, response.Body)
				response.Body.Close()
			}
			<-done
		})
	}
}

// providerFake answers every request with a Messages reply and sends the
// API key and the body it got to keys and bodies.
func providerFake(t *testing.T, reply string, keys, bodies chan string) *httptest.Server {
	t.Helper()
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		keys <- r.Header.Get("x-api-key")
		bodies <- string(body)
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, reply)
	}))
	t.Cleanup(provider.Close)
	return provider
}

const messagesReply = `{"id":"i","type":"message","role":"assistant","model":"m","content":[{"type":"text","text":"Hi"},{"type":"tool_use","id":"t","name":"read","input":{"path":"a"}}],"stop_reason":"tool_use","usage":{"input_tokens":5,"output_tokens":2}}`

// TestIntegrationServeStreamsReply posts a request that asks for a stream,
// and wants the provider to get it without the stream and the client to get
// server-sent events, and a request that only mentions stream to get the
// plain reply.
func TestIntegrationServeStreamsReply(t *testing.T) {
	keys, bodies := make(chan string, 8), make(chan string, 8)
	provider := providerFake(t, messagesReply, keys, bodies)
	address := serveStart(t, "-memo=false", "-upstream", provider.URL, "-api-key-env", "BACKENDSTORE_UNSET_KEY")
	post := func(body string) (string, string) {
		response, err := http.Post(address+"/v1/messages", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		data, _ := io.ReadAll(response.Body)
		<-keys
		return string(data), <-bodies
	}
	events, sent := post(`{"model":"m","stream":true,"messages":[]}`)
	if strings.Contains(sent, "stream") {
		t.Errorf("the provider got the stream flag: %s", sent)
	}
	for _, want := range []string{"event: message_start\n", `"text":"Hi","type":"text_delta"`, `"partial_json":"{\"path\":\"a\"}"`, `"stop_reason":"tool_use"`, "event: message_stop\n"} {
		if !strings.Contains(events, want) {
			t.Errorf("the events lack %q:\n%s", want, events)
		}
	}
	plain := `{"model":"m","messages":[],"note":"stream"}`
	reply, sent := post(plain)
	if sent != plain || !bytes.Equal([]byte(reply), []byte(messagesReply)) {
		t.Errorf("a request that only mentions stream changed: sent %q, reply %q", sent, reply)
	}
}

// TestIntegrationBackendstoreListdir runs backendstore listdir on a folder
// with names in several folders and wants the files only, as paths below
// the root in byte order.
func TestIntegrationBackendstoreListdir(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"b.md", "memory/a.md", "a.md", "skills/z/x.md", "a/z.md"} {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	command := exec.Command(toolsBinary(t, "backendstore"), "listdir", "-root", root)
	var stderr bytes.Buffer
	command.Stderr = &stderr
	out, err := command.Output()
	if err != nil {
		t.Fatalf("%v: %s", err, stderr.String())
	}
	if want := "a.md\na/z.md\nb.md\nmemory/a.md\nskills/z/x.md\n"; string(out) != want {
		t.Fatalf("listdir printed %q, want %q", out, want)
	}
}

// addressWait waits for serve to write its URL to addressFile.
func addressWait(t *testing.T, addressFile string, done chan error) string {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case err := <-done:
			t.Fatalf("serve stopped: %v", err)
		default:
		}
		if data, err := os.ReadFile(addressFile); err == nil && len(data) > 0 {
			return strings.TrimSpace(string(data))
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("serve wrote no address")
	return ""
}

// serveSend posts body to serve and returns the status and the reply, and
// the body the provider got.
func serveSend(t *testing.T, address string, bodies chan string, body string) (int, string, string) {
	t.Helper()
	response, err := http.Post(address+"/v1/messages", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	data, _ := io.ReadAll(response.Body)
	return response.StatusCode, string(data), <-bodies
}

// TestIntegrationServeProviderRequests posts the requests the ports send to
// serve for each provider, and wants the provider to get the request in its
// own API with the limits, the system prompt and the cache mark, the port
// to get the reply as a Messages reply, and a stored reply to be found only
// by the provider and the model that made it.
func TestIntegrationServeProviderRequests(t *testing.T) {
	keys, bodies := make(chan string, 8), make(chan string, 8)
	openAIReply := `{"id":"chatcmpl-1","model":"m","choices":[{"message":{"role":"assistant","content":"On it.",` +
		`"tool_calls":[{"id":"call_1","type":"function","function":{"name":"read_file","arguments":"{\"path\":\"/spiffs/a.md\"}"}}]},` +
		`"finish_reason":"tool_calls"}],"usage":{"prompt_tokens":10,"completion_tokens":3}}`
	openAI := providerFake(t, openAIReply, keys, bodies)
	args := func(provider string, more ...string) []string {
		return append([]string{"-provider", provider, "-memo=false", "-upstream", openAI.URL, "-api-key-env", "BACKENDSTORE_UNSET_KEY"}, more...)
	}

	address := serveStart(t, args("openai")...)
	status, reply, sent := serveSend(t, address, bodies, providerTestRequest)
	<-keys
	wantSent := `{"model":"claude-opus-4-5","max_tokens":4096,"messages":[` +
		`{"role":"system","content":"You are terse."},` +
		`{"role":"user","content":"read /spiffs/a.md"},` +
		`{"role":"assistant","content":"Let me check.","tool_calls":[{"id":"toolu_1","type":"function","function":{"name":"read_file","arguments":"{\"path\":\"/spiffs/a.md\"}"}}]},` +
		`{"role":"tool","content":"hello","tool_call_id":"toolu_1"}],` +
		`"tools":[{"type":"function","function":{"name":"read_file","description":"Read a file.","parameters":{"type":"object","properties":{"path":{"type":"string"}},"required":["path"]}}}]}`
	if sent != wantSent {
		t.Errorf("the openai provider got\n%s\nwant\n%s", sent, wantSent)
	}
	wantReply := `{"id":"chatcmpl-1","type":"message","role":"assistant","model":"m","content":[{"type":"text","text":"On it."},` +
		`{"type":"tool_use","id":"call_1","name":"read_file","input":{"path":"/spiffs/a.md"}}],"stop_reason":"tool_use","usage":{"input_tokens":10,"output_tokens":3}}`
	if status != 200 || reply != wantReply {
		t.Errorf("the port got %d %s, want %s", status, reply, wantReply)
	}

	blocks := `{"model":"m","system":[{"type":"text","text":"You are terse."},{"type":"text","text":"Be brief."}],"messages":[{"role":"user","content":"hi"}]}`
	_, _, sent = serveSend(t, address, bodies, blocks)
	<-keys
	if want := `{"model":"m","messages":[{"role":"system","content":"You are terse.\n\nBe brief."},{"role":"user","content":"hi"}]}`; sent != want {
		t.Errorf("system blocks reached the provider as\n%s\nwant\n%s", sent, want)
	}

	limited := serveStart(t, args("openrouter", "-max-tokens", "16384", "-reasoning", "off")...)
	_, _, sent = serveSend(t, limited, bodies, `{"model":"m","max_tokens":4096,"messages":[]}`)
	<-keys
	if !strings.Contains(sent, `"max_tokens":16384`) || !strings.Contains(sent, `"reasoning":{"effort":"none"}`) || strings.Contains(sent, "4096") {
		t.Errorf("the provider got %s, want max_tokens 16384 and reasoning none", sent)
	}

	empty := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		io.WriteString(w, `{"id":"x","choices":[]}`)
	}))
	t.Cleanup(empty.Close)
	emptyAddress := serveStart(t, "-provider", "openai", "-memo=false", "-upstream", empty.URL, "-api-key-env", "BACKENDSTORE_UNSET_KEY")
	if response, err := http.Post(emptyAddress+"/v1/messages", "application/json", strings.NewReader(`{"model":"m","messages":[]}`)); err != nil {
		t.Fatal(err)
	} else {
		response.Body.Close()
		if response.StatusCode != http.StatusBadGateway {
			t.Errorf("a reply with no choices reached the port as status %d, want 502", response.StatusCode)
		}
	}

	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		w.WriteHeader(http.StatusTooManyRequests)
		io.WriteString(w, `{"error":{"message":"slow down","type":"rate_limit"}}`)
	}))
	t.Cleanup(slow.Close)
	slowAddress := serveStart(t, "-provider", "openai", "-memo=false", "-upstream", slow.URL, "-api-key-env", "BACKENDSTORE_UNSET_KEY")
	response, err := http.Post(slowAddress+"/v1/messages", "application/json", strings.NewReader(`{"model":"m","messages":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(response.Body)
	response.Body.Close()
	if response.StatusCode != 429 || string(data) != `{"type":"error","error":{"type":"rate_limit","message":"slow down"}}` {
		t.Errorf("a rate limit reached the port as %d %s", response.StatusCode, data)
	}

	anthropic := providerFake(t, messagesReply, keys, bodies)
	cacheArgs := func(more ...string) []string {
		return append([]string{"-memo=false", "-upstream", anthropic.URL, "-api-key-env", "BACKENDSTORE_UNSET_KEY"}, more...)
	}
	cached := serveStart(t, cacheArgs()...)
	for _, tc := range []struct{ name, request, wantSystem string }{
		{"string", `{"model":"m","system":"You are terse.","messages":[]}`,
			`[{"cache_control":{"type":"ephemeral"},"text":"You are terse.","type":"text"}]`},
		{"blocks", `{"model":"m","system":[{"type":"text","text":"a"},{"type":"text","text":"b"}],"messages":[]}`,
			`[{"text":"a","type":"text"},{"cache_control":{"type":"ephemeral"},"text":"b","type":"text"}]`},
		{"marked", `{"model":"m","system":[{"type":"text","text":"a","cache_control":{"type":"ephemeral","ttl":"1h"}}],"messages":[]}`,
			`[{"type":"text","text":"a","cache_control":{"type":"ephemeral","ttl":"1h"}}]`},
		{"empty", `{"model":"m","system":"","messages":[]}`, `""`},
		{"none", `{"model":"m","messages":[]}`, ``},
	} {
		_, _, sent = serveSend(t, cached, bodies, tc.request)
		<-keys
		var fields map[string]json.RawMessage
		if err := json.Unmarshal([]byte(sent), &fields); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if string(fields["system"]) != tc.wantSystem || string(fields["model"]) != `"m"` || string(fields["messages"]) != `[]` {
			t.Errorf("%s: the provider got %s, want system %s", tc.name, sent, tc.wantSystem)
		}
	}

	store := filepath.Join(t.TempDir(), "store.bolt")
	record := func(provider, model, mode string) int {
		extra := []string{"-memo=true", "-store", store, "-mode", mode, "-provider", provider, "-upstream", openAI.URL, "-api-key-env", "BACKENDSTORE_UNSET_KEY"}
		if model != "" {
			extra = append(extra, "-model", model)
		}
		address, stop := serveStartStoppable(t, extra...)
		defer stop()
		response, err := http.Post(address+"/v1/messages", "application/json", strings.NewReader(providerTestRequest))
		if err != nil {
			t.Fatal(err)
		}
		io.Copy(io.Discard, response.Body)
		response.Body.Close()
		if mode == "record" {
			<-keys
			<-bodies
		}
		return response.StatusCode
	}
	if status := record("openai", "a", "record"); status != 200 {
		t.Fatalf("record: status %d", status)
	}
	for _, tc := range []struct {
		provider, model string
		want            int
	}{{"openai", "a", 200}, {"anthropic", "a", http.StatusBadGateway}, {"openai", "b", http.StatusBadGateway}} {
		if status := record(tc.provider, tc.model, "replay"); status != tc.want {
			t.Errorf("replay of provider %s and model %s: status %d, want %d", tc.provider, tc.model, status, tc.want)
		}
	}
}
