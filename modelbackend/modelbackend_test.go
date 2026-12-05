package modelbackend

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testRequest = `{"model":"claude-opus-4-5","max_tokens":10,"system":"be brief","messages":[{"role":"user","content":"hi"}]}`

type seenRequest struct {
	path, key, authorization, version string
	body                              map[string]any
}

func testServer(t *testing.T, reply string, seen *seenRequest) *httptest.Server {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		*seen = seenRequest{path: r.URL.Path, key: r.Header.Get("x-api-key"), authorization: r.Header.Get("Authorization"), version: r.Header.Get("anthropic-version")}
		if err := json.Unmarshal(b, &seen.body); err != nil {
			t.Errorf("request %q: %v", b, err)
		}
		io.WriteString(w, reply)
	}))
	t.Cleanup(server.Close)
	return server
}

func TestFunctionalRequestBackendKeepsTheRequest(t *testing.T) {
	var seen seenRequest
	server := testServer(t, `{"content":[]}`, &seen)
	status, reply, err := Request(context.Background(), Settings{Provider: ProviderBackend, URL: server.URL}, []byte(testRequest))
	if err != nil || status != 200 || string(reply) != `{"content":[]}` {
		t.Fatalf("%d %q %v", status, reply, err)
	}
	if seen.path != "/v1/messages" || seen.key != "" || seen.authorization != "" || seen.body["model"] != "claude-opus-4-5" {
		t.Fatalf("backend saw %+v", seen)
	}
}

func TestFunctionalRequestAnthropicSetsKeyAndModel(t *testing.T) {
	var seen seenRequest
	server := testServer(t, `{"content":[]}`, &seen)
	s := Settings{Provider: ProviderAnthropic, URL: server.URL + "/v1/messages", Key: "test-key"}
	if _, _, err := Request(context.Background(), s, []byte(testRequest)); err != nil {
		t.Fatal(err)
	}
	if seen.key != "test-key" || seen.version == "" || seen.body["model"] != ProviderDefaultModel[ProviderAnthropic] {
		t.Fatalf("anthropic saw %+v", seen)
	}
}

func TestFunctionalRequestOpenRouterTranslates(t *testing.T) {
	var seen seenRequest
	server := testServer(t, `{"id":"x","model":"m","choices":[{"message":{"role":"assistant","content":"hello"},"finish_reason":"stop"}]}`, &seen)
	s := Settings{Provider: ProviderOpenRouter, URL: server.URL + "/api/v1/chat/completions", Key: "test-key"}
	status, reply, err := Request(context.Background(), s, []byte(testRequest))
	if err != nil || status != 200 {
		t.Fatal(status, err)
	}
	if seen.authorization != "Bearer test-key" || seen.key != "" || seen.body["model"] != "qwen/qwen3.8-27b" {
		t.Fatalf("openrouter saw %+v", seen)
	}
	messages := seen.body["messages"].([]any)
	if len(messages) != 2 || messages[0].(map[string]any)["role"] != "system" {
		t.Fatalf("messages %v", messages)
	}
	if !strings.Contains(string(reply), `"stop_reason":"end_turn"`) || !strings.Contains(string(reply), `"text":"hello"`) {
		t.Fatalf("reply %s", reply)
	}
}

func TestFunctionalSettingsRoundTripIsPrivate(t *testing.T) {
	dir := t.TempDir()
	if s, err := SettingsRead(dir); err != nil || s.Provider != ProviderBackend {
		t.Fatalf("no settings gave %+v %v", s, err)
	}
	want := Settings{Provider: ProviderOpenRouter, Model: "qwen/qwen3.8-27b", Key: "test-secret-key"}
	if err := SettingsWrite(dir, want); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(filepath.Join(dir, SettingsFile))
	if err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("settings file mode %v %v", st.Mode(), err)
	}
	got, err := SettingsRead(dir)
	if err != nil || got != want {
		t.Fatalf("read %+v %v, want %+v", got, err, want)
	}
	if strings.Contains(got.Summary(), "test-secret") || strings.Contains(got.KeyText(), "test-secret") {
		t.Fatalf("summary shows the key: %s", got.Summary())
	}
}
