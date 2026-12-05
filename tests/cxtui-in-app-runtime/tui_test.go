// Package cxtuiruntime runs the bundled cx-tui apps the way the playground
// app runs them, through store and cxrun, with the typed lines as terminal
// input and app.ModelRequest answered in Go.
package cxtuiruntime

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx-playground-android/cxrun"
	"github.com/skycoin/skycoin-cx-playground-android/store"
)

// modelReply asks for get_current_time when the request has no tool result
// yet, and answers with text after it.
func modelReply(body string) (int32, string) {
	if strings.Contains(body, "What time") && !strings.Contains(body, "tool_result") {
		return 200, `{"id":"msg_test","type":"message","role":"assistant","content":[{"type":"tool_use","id":"toolu_test","name":"get_current_time","input":{}}],"stop_reason":"tool_use"}`
	}
	return 200, `{"id":"msg_test","type":"message","role":"assistant","content":[{"type":"text","text":"Test reply."}],"stop_reason":"end_turn"}`
}

func runApp(t *testing.T, name, input string) string {
	t.Helper()
	src := store.FSSource{FS: os.DirFS("../../cmd/cxplayground/bundle")}
	apps, errs, err := store.List(src)
	if err != nil || len(errs) > 0 {
		t.Fatal(err, errs)
	}
	var app *store.App
	for i := range apps {
		if apps[i].Manifest.Name == name {
			app = &apps[i]
		}
	}
	if app == nil {
		t.Fatalf("no %s app in the bundle", name)
	}
	files, err := store.Load(src, *app)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if _, err := store.WriteDataFiles(dir, files); err != nil {
		t.Fatal(err)
	}
	var requests int
	opts := cxrun.Options{
		Args:      append(append([]string(nil), app.Manifest.Args...), "++backend=http://127.0.0.1:18080"),
		Dir:       dir,
		Libraries: cxrun.LibrariesAll(),
		Stdin:     strings.NewReader(input),
		ModelRequest: func(body string) (int32, string) {
			requests++
			return modelReply(body)
		},
	}
	var out bytes.Buffer
	if err := cxrun.RunWith(files, app.Manifest.Entry, opts, nil, &out); err != nil {
		t.Fatalf("%s: %v\n%s", name, err, out.String())
	}
	if requests == 0 && strings.Contains(input, "What time") {
		t.Fatalf("%s made no model request", name)
	}
	return out.String()
}

func TestIntegrationTUIAgentTurnsAndProgramRun(t *testing.T) {
	for _, name := range []string{"Femtoclaw TUI", "Mimiclaw TUI", "Zclaw TUI"} {
		t.Run(name, func(t *testing.T) {
			out := runApp(t, name, "What time is it?\n/run squares.cx.txt\n/quit\n")
			for _, want := range []string{
				"cx-tui, chatting with ",
				"model round 1: status 200, tool_use",
				"tool get_current_time {}",
				"model round 2: status 200, end_turn",
				"Test reply.",
				"turn 1 done after 2 model rounds",
				"running squares.cx.txt",
				"5 squared is 25",
				"squares.cx.txt ended with code 0",
				"session ended after 1 turns and 2 model rounds",
			} {
				if !strings.Contains(out, want) {
					t.Errorf("no %q in\n%s", want, out)
				}
			}
		})
	}
}

func TestIntegrationTUIRunsTypedProgram(t *testing.T) {
	out := runApp(t, "Femtoclaw TUI", "/cx\npackage main\nfunc main() {\n\tprintf(\"typed %d\\n\", 6 * 7)\n}\n.\n/quit\n")
	if !strings.Contains(out, "typed 42") || !strings.Contains(out, "typed.cx ended with code 0") {
		t.Fatalf("output\n%s", out)
	}
}

// TestTUIAppsRunOneAfterAnother runs the zclaw build, which has the most
// source files, before the femtoclaw build in one process, as the app does
// when the user opens one after the other.
func TestIntegrationTUIAppsRunOneAfterAnother(t *testing.T) {
	runApp(t, "Zclaw TUI", "/run squares.cx.txt\n/quit\n")
	if out := runApp(t, "Femtoclaw TUI", "/quit\n"); !strings.Contains(out, "session ended after 0 turns") {
		t.Fatalf("output\n%s", out)
	}
}
