package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestCodeToolRunCx checks the output of run_cx, its path checks, and that
// a program runs on a copy, so what it writes is gone afterwards.
func TestCodeToolRunCx(t *testing.T) {
	spiffs := t.TempDir()
	if err := os.WriteFile(filepath.Join(spiffs, "main.cx"), []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c := fakeCX(t, `echo "args $*"; echo "warning: slow" >&2; echo made > new.txt; exit 3`)
	got := codeToolRunCxOutput(c, spiffs, []byte(`{"files":["/spiffs/main.cx"],"args":["7"]}`))
	want := "exit code 3\nstdout:\nargs --enable=file main.cx ++7\n\nstderr:\nwarning: slow\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if _, err := os.Stat(filepath.Join(spiffs, "new.txt")); err == nil {
		t.Error("the program wrote into the agent's files")
	}
	for input, wantErr := range map[string]string{
		`{"files":[]}`:                  "needs at least one file",
		`{"files":["/etc/passwd"]}`:     "is not a file below /spiffs/",
		`{"files":["/spiffs/../x.cx"]}`: "is not a file below /spiffs/",
		`{"files":["/spiffs/gone.cx"]}`: "/spiffs/gone.cx does not exist",
		`not json`:                      "run_cx takes",
	} {
		if got := codeToolRunCxOutput(c, spiffs, []byte(input)); !strings.HasPrefix(got, "Error: ") || !strings.Contains(got, wantErr) {
			t.Errorf("%s: got %q, want an error with %q", input, got, wantErr)
		}
	}
	long := codeToolRunCxOutput(fakeCX(t, "head -c 9000 /dev/zero | tr '\\0' x"), spiffs, []byte(`{"files":["/spiffs/main.cx"]}`))
	if len(long) > codeToolOutputLimit+100 || !strings.Contains(long, "more bytes not shown") {
		t.Errorf("a long output was not cut: %d bytes", len(long))
	}
}

// TestCodeToolCheckHidesFixtures checks that check runs the visible checks
// one by one, shows a line diff, and says nothing of a script check, whose
// fixture codeToolsPrepare does not copy either.
func TestCodeToolCheckHidesFixtures(t *testing.T) {
	root := t.TempDir()
	tasks := filepath.Join(root, "codingbench-cx")
	spiffs := filepath.Join(root, "spiffs")
	for path, text := range map[string]string{
		filepath.Join(tasks, "demo.check.txt"):              "output\tmain.cx\tone\\ntwo\nscript\tfixture-other main.cx\tsecret result\nunchanged\tdata.txt\t\nlacks\tmain.cx\t42\nreport\t\t\n",
		filepath.Join(tasks, "demo.spiffs+data.txt"):        "a\n",
		filepath.Join(tasks, "demo.fixture-other+data.txt"): "hidden fixture\n",
		filepath.Join(spiffs, "data.txt"):                   "a\n",
		filepath.Join(spiffs, "main.cx"):                    "package main\n",
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	prepared := filepath.Join(t.TempDir(), "code-tools")
	c := fakeCX(t, `printf 'one\nthree\n'`)
	c.root = root
	if err := codeToolsPrepare(c, "demo", prepared); err != nil {
		t.Fatal(err)
	}
	copied, err := filesBelow(prepared)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(copied, ",") != "codingbench-cx/demo.check.txt,codingbench-cx/demo.spiffs+data.txt" {
		t.Fatalf("prepared %v", copied)
	}
	c.root = prepared
	got := codeToolCheckOutput(c, spiffs, "demo")
	want := "check 1 of 3, output main.cx: FAIL\nthe output differs, - is expected and + is printed:\n  one\n- two\n+ three\n" +
		"check 2 of 3, unchanged data.txt: PASS\ncheck 3 of 3, lacks main.cx '42': PASS\n2 of 3 checks pass"
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
	for _, hidden := range []string{"secret", "fixture", "script", "report"} {
		if strings.Contains(got, hidden) {
			t.Errorf("the output names %q", hidden)
		}
	}
	if got := codeToolCheckOutput(c, spiffs, "other"); got != "Error: check is not available for this task" {
		t.Errorf("a task without checks: %q", got)
	}
}

// TestCodeToolDefinitionsInPorts checks that the CX ports and the C
// references send the code tools with exactly the names, descriptions,
// schemas and prompt lines of codeToolDefinitions, which pi gets from
// backendstore tool -describe.
func TestCodeToolDefinitionsInPorts(t *testing.T) {
	read := func(path string) string {
		data, err := os.ReadFile(filepath.Join("..", path))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	ports := map[string][2]string{
		"femtoclaw": {"femtoclaw-cx/079-tool-definitions.cx", "femtoclaw-cx/074-context-build-system-prompt.cx"},
		"mimiclaw":  {"mimiclaw-cx/082-tool-definitions.cx", "mimiclaw-cx/077-context-build-system-prompt.cx"},
	}
	for agent, files := range ports {
		definitions, prompt := read(files[0]), read(files[1])
		registry := read(agent + "-c/main-tools-tool_registry.c")
		agentHarness := read(agent + "-cx.tools/harness.c")
		for _, d := range codeToolDefinitions {
			quoted := []string{strconv.Quote(d.Name), strconv.Quote(d.Description), strconv.Quote(string(d.InputSchema))}
			for _, q := range quoted {
				if !strings.Contains(definitions, q) {
					t.Errorf("%s: %s lacks %s", agent, files[0], q)
				}
				if !strings.Contains(registry, q) {
					t.Errorf("%s: the C registry lacks %s", agent, q)
				}
			}
			line := strconv.Quote(d.PromptLine)
			if !strings.Contains(prompt, line) {
				t.Errorf("%s: %s lacks the prompt line %s", agent, files[1], line)
			}
			if !strings.Contains(agentHarness, line) {
				t.Errorf("%s: the C harness lacks the prompt line %s", agent, line)
			}
		}
		if !strings.Contains(agentHarness, "tool_run_from_tape") {
			t.Errorf("%s: the C harness has no tool_run_from_tape", agent)
		}
	}
	var described []codeToolDefinition
	data, err := json.Marshal(codeToolDefinitions)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &described); err != nil || len(described) != 2 || described[0].Name != codeToolRunCx {
		t.Fatalf("-describe gives %s: %v", data, err)
	}
}

// TestCodeToolsScriptedStep checks the step a scripted run adds, and that a
// closing report then says the agent ran the program.
func TestCodeToolsScriptedStep(t *testing.T) {
	root := t.TempDir()
	tasks := filepath.Join(root, "codingbench-cx")
	if err := os.MkdirAll(tasks, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tasks, "demo.check.txt"), []byte("contains\ta.cx\tx\noutput\tsub/a.cx b.cx\thi\nreport\t\t\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c := &config{root: root, codeTools: []string{codeToolRunCx, codeToolCheck}}
	steps := [][]toolCall{
		{{Tool: "write_file", Input: json.RawMessage(`{}`)}},
		{{Tool: "say", Input: json.RawMessage(`"done\nTESTS: not-run\nRESULT: pass"`)}},
	}
	got, err := codeToolsScriptedStep(c, "demo", steps)
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := json.Marshal(got)
	want := `[[{"tool":"write_file","input":{}}],[{"tool":"run_cx","input":{"files":["/spiffs/sub/a.cx","/spiffs/b.cx"]}},{"tool":"check","input":{}}],[{"tool":"say","input":"done\nTESTS: ran\nRESULT: pass"}]]`
	if string(encoded) != want {
		t.Fatalf("got %s\nwant %s", encoded, want)
	}
}

// TestCodeToolsRan checks that a code tool call on any reply of a tape
// counts, from a port's tape and from pi's alike.
func TestCodeToolsRan(t *testing.T) {
	reply := func(name string) string {
		return "net-reply\t200\t" + escapeField(`{"content":[{"type":"text","text":"x"},{"type":"tool_use","name":"`+name+`","input":{}}]}`)
	}
	for tape, want := range map[string]bool{
		reply("write_file") + "\n" + reply("check"): true,
		reply("run_cx"):             true,
		reply("write"):              false,
		"tool-run\trun_cx\t{}\tout": false,
		"net-reply\t200\tnot json":  false,
	} {
		if got := codeToolsRan([]byte(tape)); got != want {
			t.Errorf("%q: got %v, want %v", tape, got, want)
		}
	}
}
