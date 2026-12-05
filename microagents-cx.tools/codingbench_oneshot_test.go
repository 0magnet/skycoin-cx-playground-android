package main

import (
	"bytes"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// TestModelPricesOpenRouterParse reads per token prices into dollars per
// million tokens, and prices a round with them.
func TestFunctionalModelPricesOpenRouterParse(t *testing.T) {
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
func TestFunctionalStubSayAndTextBlocks(t *testing.T) {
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

// TestModelPriceLoad checks that a report of an OpenRouter run loads the
// price list it was recorded with, and leaves priced models alone.
func TestIntegrationModelPriceLoad(t *testing.T) {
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
