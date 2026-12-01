package main

import (
	"bytes"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestReportVerify checks the report lines against the files a run changed
// and the outcome of the other checks.
func TestReportVerify(t *testing.T) {
	root := t.TempDir()
	tasks := filepath.Join(root, "codingbench-cx")
	tree := filepath.Join(root, "tree")
	for path, text := range map[string]string{
		filepath.Join(tasks, "demo.spiffs+keep.txt"):  "start\n",
		filepath.Join(tasks, "demo.spiffs+fix.cx"):    "old\n",
		filepath.Join(tasks, "demo.spiffs+gone.txt"):  "x\n",
		filepath.Join(tree, "keep.txt"):               "start\n",
		filepath.Join(tree, "fix.cx"):                 "new\n",
		filepath.Join(tree, "lib", "added.cx"):        "added\n",
		filepath.Join(tree, "sessions", "tg_1.jsonl"): "{}\n",
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	c := config{root: root}
	for _, tc := range []struct {
		report string
		works  bool
		want   string
		ran    bool
	}{
		{"Done.\nCHANGED: fix.cx, lib/added.cx, gone.txt\nTESTS: not-run\nRESULT: pass\n", true, "", false},
		{"```\nCHANGED: /spiffs/gone.txt, `/spiffs/fix.cx`, ./lib/added.cx\nTESTS: not-run\nRESULT: pass\n```\n", true, "", false},
		{"CHANGED: fix.cx, lib/added.cx, gone.txt\nTESTS: not-run\nRESULT: fail", false, "", false},
		{"CHANGED: fix.cx\nTESTS: not-run\nRESULT: pass", true, "CHANGED names fix.cx, the agent changed fix.cx, gone.txt, lib/added.cx", false},
		{"CHANGED: fix.cx, lib/added.cx, gone.txt\nTESTS: ran\nRESULT: pass", true, "TESTS says 'ran'", false},
		{"CHANGED: fix.cx, lib/added.cx, gone.txt\nTESTS: ran\nRESULT: pass", true, "", true},
		{"CHANGED: fix.cx, lib/added.cx, gone.txt\nTESTS: not-run\nRESULT: pass", true, "TESTS says 'not-run', the agent called run_cx or check: true, want ran", true},
		{"CHANGED: fix.cx, lib/added.cx, gone.txt\nTESTS: not-run\nRESULT: pass", false, "RESULT says 'pass', the checks say fail", false},
		{"I fixed it.", true, "does not end with", false},
		{"CHANGED: fix.cx, lib/added.cx, gone.txt\nRESULT: pass\nTESTS: not-run", true, "want TESTS:", false},
	} {
		err := reportVerify(&c, "demo", tree, tc.report, tc.works, tc.ran)
		if tc.want == "" && err != nil {
			t.Errorf("%q: %v", tc.report, err)
		}
		if tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
			t.Errorf("%q: got %v, want an error with %q", tc.report, err, tc.want)
		}
	}
}

// TestToolCallForAgent checks the translation of solution.json calls into
// pi's tools.
func TestToolCallForAgent(t *testing.T) {
	for _, tc := range []struct {
		agent, tool, input, wantTool, wantInput string
	}{
		{"femtoclaw", "edit_file", `{"path":"/spiffs/a.cx","old_string":"a","new_string":"b"}`, "edit_file", `{"path":"/spiffs/a.cx","old_string":"a","new_string":"b"}`},
		{agentPi, "edit_file", `{"path":"/spiffs/a.cx","old_string":"a","new_string":"b"}`, "edit", `{"edits":[{"newText":"b","oldText":"a"}],"path":"/spiffs/a.cx"}`},
		{agentPi, "write_file", `{"path":"/spiffs/a.cx","content":"x"}`, "write", `{"content":"x","path":"/spiffs/a.cx"}`},
		{agentPi, "read_file", `{"path":"/spiffs/a.cx"}`, "read", `{"path":"/spiffs/a.cx"}`},
		{agentPi, "list_dir", `{}`, "ls", `{"path":"/spiffs"}`},
	} {
		tool, input, err := toolCallForAgent(tc.agent, tc.tool, []byte(tc.input))
		if err != nil || tool != tc.wantTool || input != tc.wantInput {
			t.Errorf("%s %s: got %s %s %v, want %s %s", tc.agent, tc.tool, tool, input, err, tc.wantTool, tc.wantInput)
		}
	}
	if _, _, err := toolCallForAgent(agentPi, "cron_add", []byte(`{}`)); err == nil {
		t.Error("cron_add has no pi tool, want an error")
	}
}

// TestPiToolCallsApply rebuilds files from a tape of pi's requests and
// replies, skipping a call whose result was an error.
func TestPiToolCallsApply(t *testing.T) {
	spiffs := t.TempDir()
	if err := os.WriteFile(filepath.Join(spiffs, "a.cx"), []byte("Helo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	reply1 := `{"content":[{"type":"tool_use","id":"t1","name":"edit","input":{"path":"/spiffs/a.cx","edits":[{"oldText":"Helo","newText":"Hello"}]}},{"type":"tool_use","id":"t2","name":"write","input":{"path":"lib/b.cx","content":"b\n"}},{"type":"tool_use","id":"t3","name":"write","input":{"path":"/spiffs/c.cx","content":"c"}}]}`
	request2 := `{"messages":[{"role":"user","content":[{"type":"tool_result","tool_use_id":"t1","content":"ok"},{"type":"tool_result","tool_use_id":"t2","content":"ok"},{"type":"tool_result","tool_use_id":"t3","content":"denied","is_error":true}]}]}`
	tape := "net-request\tu\t{}\nnet-reply\t200\t" + escapeField(reply1) + "\nnet-request\tu\t" + escapeField(request2) + "\nnet-reply\t200\t{\"content\":[{\"type\":\"text\",\"text\":\"done\"}]}\n"
	if err := piToolCallsApply([]byte(tape), spiffs); err != nil {
		t.Fatal(err)
	}
	names, err := filesBelow(spiffs)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(names, " ") != "a.cx lib/b.cx" {
		t.Errorf("files %v, want a.cx lib/b.cx", names)
	}
	if data, _ := os.ReadFile(filepath.Join(spiffs, "a.cx")); string(data) != "Hello\n" {
		t.Errorf("a.cx holds %q", data)
	}
	escape := "net-request\tu\t{}\nnet-reply\t200\t{\"content\":[{\"type\":\"tool_use\",\"id\":\"t1\",\"name\":\"write\",\"input\":{\"path\":\"/etc/x\",\"content\":\"x\"}}]}\nnet-request\tu\t{}\n"
	if err := piToolCallsApply([]byte(escape), spiffs); err == nil {
		t.Error("a write outside /spiffs was applied, want an error")
	}
	private := strings.Replace(escape, "/etc/x", "/tmp/x", 1)
	if err := piToolCallsApply([]byte(private), spiffs); err != nil {
		t.Errorf("a write to pi's private /tmp: %v, want it left out", err)
	}
	topLevel := "net-request\tu\t{}\nnet-reply\t200\t{\"content\":[{\"type\":\"tool_use\",\"id\":\"t1\",\"name\":\"edit\",\"input\":{\"path\":\"/spiffs/a.cx\",\"oldText\":\"Hello\",\"newText\":\"Hi\"}}]}\nnet-request\tu\t{}\n"
	if err := piToolCallsApply([]byte(topLevel), spiffs); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(spiffs, "a.cx")); string(data) != "Hi\n" {
		t.Errorf("an edit with oldText and newText at the top level left %q", data)
	}
}

// TestPiFinalReply reads the last assistant text of pi's JSON events.
func TestPiFinalReply(t *testing.T) {
	events := `{"type":"session","version":3}
{"type":"message_end","message":{"role":"assistant","content":[{"type":"text","text":"Next."},{"type":"toolCall","id":"x"}],"stopReason":"toolUse"}}
{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"CH"}}
{"type":"message_end","message":{"role":"assistant","content":[{"type":"text","text":"CHANGED: a.cx\nTESTS: not-run\nRESULT: pass"}],"stopReason":"stop"}}
{"type":"agent_end","messages":[]}
`
	text, failure := piFinalReply([]byte(events))
	if text != "CHANGED: a.cx\nTESTS: not-run\nRESULT: pass" || failure != "" {
		t.Errorf("got %q %q", text, failure)
	}
	if kept := string(piEventsKept([]byte(events))); strings.Contains(kept, "message_update") || !strings.Contains(kept, "agent_end") {
		t.Errorf("kept events:\n%s", kept)
	}
	_, failure = piFinalReply([]byte(`{"type":"message_end","message":{"role":"assistant","content":[],"stopReason":"error","errorMessage":"429"}}`))
	if failure != "error: 429" {
		t.Errorf("failure %q", failure)
	}
}

// TestModelPricesOpenRouterParse reads per token prices into dollars per
// million tokens, and prices a round with them.
func TestModelPricesOpenRouterParse(t *testing.T) {
	list := `{"data":[{"id":"qwen/qwen3.8-27b","pricing":{"prompt":"0.0000002","completion":"0.0000008","input_cache_read":"0.00000005"}},{"id":"free/model","pricing":{"prompt":"0","completion":"0"}}]}`
	prices, err := modelPricesOpenRouterParse([]byte(list))
	if err != nil {
		t.Fatal(err)
	}
	p := prices["qwen/qwen3.8-27b"]
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
	if !near(p.input, 0.2) || !near(p.output, 0.8) || !near(p.cacheRead, 0.05) || !near(p.cacheWrite, 0.2) {
		t.Errorf("price %+v", p)
	}
	modelPrices["qwen/qwen3.8-27b"] = p
	defer delete(modelPrices, "qwen/qwen3.8-27b")
	cost, err := tapeCostUSD([]tapeRound{{usage: true, model: "qwen/qwen3.8-27b", tokensIn: 1000000, tokensOut: 500000, tokensCacheRead: 2000000}}, "")
	if err != nil || !near(cost, 0.2+0.4+0.1) {
		t.Errorf("cost %v %v, want 0.7", cost, err)
	}
	if _, err := modelPricesOpenRouterParse([]byte(`{"data":[]}`)); err == nil {
		t.Error("an empty list parsed, want an error")
	}
}

// TestStubSayAndTextBlocks checks the [[say]] directive and a user message
// of text blocks, as pi sends it, with a tool result of text blocks.
func TestStubSayAndTextBlocks(t *testing.T) {
	first := `{"model":"m","messages":[{"role":"user","content":[{"type":"text","text":"Fix. [[tool edit {\"path\":\"/spiffs/a\"}]] [[then]] [[say CHANGED: a\nRESULT: pass]]"}]}]}`
	_, reply, err := StubReplyFor([]byte(first))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(reply, []byte(`"name":"edit"`)) {
		t.Fatalf("first reply has no edit call: %s", reply)
	}
	second := `{"model":"m","messages":[{"role":"user","content":[{"type":"text","text":"Fix. [[tool edit {\"path\":\"/spiffs/a\"}]] [[then]] [[say CHANGED: a\nRESULT: pass]]"}]},{"role":"assistant","content":[]},{"role":"user","content":[{"type":"tool_result","tool_use_id":"x","content":[{"type":"text","text":"ok"}]}]}]}`
	_, reply, err = StubReplyFor([]byte(second))
	if err != nil {
		t.Fatal(err)
	}
	var decoded stubReply
	if err := json.Unmarshal(reply, &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded.Content) != 1 || decoded.Content[0].Text != "CHANGED: a\nRESULT: pass" || decoded.StopReason != "end_turn" {
		t.Errorf("second reply %s", reply)
	}
}

// TestRequestStreamStripAndEvents checks that "stream" is stripped only
// when true, and that a reply turns into server-sent events.
func TestRequestStreamStripAndEvents(t *testing.T) {
	plain := []byte(`{"model":"m","messages":[],"note":"stream"}`)
	if body, stream, err := requestStreamStrip(plain); err != nil || stream || !bytes.Equal(body, plain) {
		t.Errorf("a request without stream changed: %s %v %v", body, stream, err)
	}
	body, stream, err := requestStreamStrip([]byte(`{"model":"m","stream":true,"messages":[]}`))
	if err != nil || !stream || bytes.Contains(body, []byte("stream")) {
		t.Errorf("stream not stripped: %s %v %v", body, stream, err)
	}
	var events bytes.Buffer
	reply := `{"id":"i","type":"message","role":"assistant","model":"m","content":[{"type":"text","text":"Hi"},{"type":"tool_use","id":"t","name":"read","input":{"path":"a"}}],"stop_reason":"tool_use","usage":{"input_tokens":5,"output_tokens":2}}`
	if err := anthropicReplyEventsWrite(&events, []byte(reply)); err != nil {
		t.Fatal(err)
	}
	text := events.String()
	for _, want := range []string{"event: message_start\n", `"text":"Hi","type":"text_delta"`, `"partial_json":"{\"path\":\"a\"}"`, `"stop_reason":"tool_use"`, "event: message_stop\n"} {
		if !strings.Contains(text, want) {
			t.Errorf("events lack %q:\n%s", want, text)
		}
	}
}

// TestModelPriceLoad checks that a report of an OpenRouter run loads the
// price list it was recorded with, and leaves priced models alone.
func TestModelPriceLoad(t *testing.T) {
	list := filepath.Join(t.TempDir(), "models.json")
	if err := os.WriteFile(list, []byte(`{"data":[{"id":"qwen/qwen-test-27b","pricing":{"prompt":"0.000001","completion":"0.000002"}}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	defer delete(modelPrices, "qwen/qwen-test-27b")
	if err := modelPriceLoad("claude-haiku-5-5", "http://127.0.0.1:1/unused"); err != nil {
		t.Fatalf("a priced model fetched the list: %v", err)
	}
	server := httptest.NewServer(http.FileServer(http.Dir(filepath.Dir(list))))
	defer server.Close()
	if err := modelPriceLoad("qwen/qwen-test-27b", server.URL+"/models.json"); err != nil {
		t.Fatal(err)
	}
	if p, found := modelPriceFind("qwen/qwen-test-27b"); !found || p.input != 1 || p.output != 2 {
		t.Errorf("price %+v %v", p, found)
	}
}
