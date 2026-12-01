package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestTaskReferencesAndNegativeControls judges every task three ways with
// real cx: its starting files and its negative control must fail, and its
// reference solution must pass. A task made for an error type must have a
// negative control. CODINGBENCH_CX=microagents-cx.tools/cx-wasm.sh with
// CX_WASM set runs the same on cx.wasm.
func TestTaskReferencesAndNegativeControls(t *testing.T) {
	c := realCX(t)
	entries, err := os.ReadDir("../codingbench-cx")
	if err != nil {
		t.Fatal(err)
	}
	controls := 0
	for _, e := range entries {
		name, found := strings.CutSuffix(e.Name(), ".prompt.txt")
		if !found {
			continue
		}
		meta, err := c.taskMetaRead(name)
		if err != nil {
			t.Fatal(err)
		}
		if problem := startingFilesCheck(c, name); problem != "" {
			t.Errorf("%s: %s", name, problem)
		}
		if solved, note, err := solutionJudge(c, name, "solution.json"); err != nil || solved != "yes" {
			t.Errorf("%s: the reference solution: %s %s %v", name, solved, note, err)
		}
		if _, err := os.Stat(c.taskFile(name, "wrong.json")); err != nil {
			if meta.errorType != "" {
				t.Errorf("%s: made for %s, but has no wrong.json", name, meta.errorType)
			}
			continue
		}
		controls++
		if solved, note, err := solutionJudge(c, name, "wrong.json"); err != nil || solved != "no" {
			t.Errorf("%s: the negative control: %s %s %v", name, solved, note, err)
		} else {
			t.Logf("%s: the negative control fails: %s", name, note)
		}
	}
	if controls == 0 {
		t.Fatal("no task has a negative control")
	}
}

// TestSolutionApply checks the file calls a solution step makes.
func TestSolutionApply(t *testing.T) {
	spiffs := t.TempDir()
	filesWrite(t, spiffs, map[string]string{"a.cx": "one two"})
	steps := func(text string) [][]toolCall {
		var s [][]toolCall
		if err := json.Unmarshal([]byte(text), &s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	report, ran, err := solutionApply(steps(`[[{"tool":"list_dir","input":{}}],[{"tool":"edit_file","input":{"path":"/spiffs/a.cx","old_string":"two","new_string":"2"}},{"tool":"write_file","input":{"path":"/spiffs/lib/b.cx","content":"b"}}],[{"tool":"say","input":"done"}]]`), spiffs)
	if err != nil || report != "done" || ran {
		t.Fatalf("%q %v %v", report, ran, err)
	}
	if got := treeRead(t, spiffs); got["a.cx"] != "one 2" || got["lib/b.cx"] != "b" {
		t.Fatalf("files %v", got)
	}
	for _, bad := range []string{
		`[[{"tool":"edit_file","input":{"path":"/spiffs/a.cx","old_string":"three","new_string":"3"}}]]`,
		`[[{"tool":"write_file","input":{"path":"/spiffs/../x","content":"x"}}]]`,
		`[[{"tool":"delete_file","input":{"path":"/spiffs/a.cx"}}]]`,
	} {
		if _, _, err := solutionApply(steps(bad), spiffs); err == nil {
			t.Errorf("%s: applied", bad)
		}
	}
	if _, ran, _ := solutionApply(steps(`[[{"tool":"run_cx","input":{"files":["/spiffs/a.cx"]}}]]`), spiffs); !ran {
		t.Error("a run_cx step does not count as a test run")
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(spiffs), "x")); err == nil {
		t.Error("a write left /spiffs")
	}
}
