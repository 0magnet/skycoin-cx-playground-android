package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStubUsageIsEstimated(t *testing.T) {
	body := `{"model":"m","messages":[{"role":"user","content":"hello"}]}`
	status, data, err := StubReplyFor([]byte(body))
	if err != nil || status != 200 {
		t.Fatal(status, err)
	}
	var reply struct {
		Content json.RawMessage `json:"content"`
		Usage   anthropicUsage  `json:"usage"`
	}
	if err := json.Unmarshal(data, &reply); err != nil {
		t.Fatal(err)
	}
	if want := (len(body) + 3) / 4; reply.Usage.InputTokens != want {
		t.Errorf("input_tokens %d, want %d", reply.Usage.InputTokens, want)
	}
	if want := (len(reply.Content) + 3) / 4; reply.Usage.OutputTokens != want {
		t.Errorf("output_tokens %d, want %d", reply.Usage.OutputTokens, want)
	}
}

func TestMetricsRowsSumTheRounds(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "metrics.txt")
	if err := os.WriteFile(path, []byte("round\t1\t1000\t5000\t2000\t3000\nround\t2\t1000\t5000\t2000\t1000\ntotal\t40000\t4000\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	reply := `{"model":"m","content":[{"type":"tool_use"}],"usage":{"input_tokens":10,"output_tokens":3}}`
	tape := []byte("net-request\tu\tabcd\nnet-reply\t200\t" + reply + "\nnet-request\tu\tabcdefgh\nnet-reply\t200\t" + reply + "\n")
	run := harnessRun{harness: harnessCReference, phase: "replay", networkSource: "http", solved: "yes"}
	if err := harnessRunRead(&run, path, tape); err != nil {
		t.Fatal(err)
	}
	c := &config{run: "r"}
	rows := metricsRows(c, task{name: "t", tier: "easy", category: "fix-bug", network: "no"}, "femtoclaw", run, tape)
	if len(rows) != 3 {
		t.Fatalf("%d rows, want 3", len(rows))
	}
	total := rows[2]
	if total.round != "total" || total.encode != 2 || total.networkTime != 10 || total.decode != 4 || total.total != 40 || total.other != 24 || total.nonNetwork != 30 {
		t.Errorf("total row %+v", total)
	}
	if total.tokensIn != 20 || total.tokensOut != 6 || total.calls != 2 || total.sent != 12 || total.tokens != "reply" || total.model != "m" {
		t.Errorf("tape fields of the total row %+v", total)
	}
	tsv := filepath.Join(dir, "m.tsv")
	if err := metricsWrite(tsv, rows); err != nil {
		t.Fatal(err)
	}
	back, err := metricsRead(tsv)
	if err != nil || len(back) != 3 || back[2] != total {
		t.Errorf("read back %+v, %v", back, err)
	}
	if err := harnessRunRead(&run, path, tape[:strings.Index(string(tape), "\nnet-request")+1]); err == nil {
		t.Error("two rounds against a tape of one were accepted")
	}
}
