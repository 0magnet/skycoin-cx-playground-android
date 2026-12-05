package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx-playground-android/store"
)

func testFilesWrite(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// An app that includes a folder and overrides one of its files bundles the
// override in place of the included file, and an override of a file the
// include lacks and an include listed twice make the bundle fail.
func TestIntegrationBundleOverridesIncludedFile(t *testing.T) {
	root := t.TempDir()
	testFilesWrite(t, root, map[string]string{
		"port/main.cx":    "base main",
		"port/lib.cx":     "base lib",
		"phone/lib.cx":    "phone lib",
		"app/cxapp.txt":   "[app]\nname = T\n\n[include]\n../port\n\n[override]\n../phone\n",
		"bad/cxapp.txt":   "[app]\nname = T\n\n[include]\n../port\n\n[override]\n../extra\n",
		"extra/new.cx":    "new",
		"twice/cxapp.txt": "[app]\nname = T\n\n[include]\n../port\n../phone\n",
	})
	binary := filepath.Join(root, "cxmanifest")
	if output, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, output)
	}
	bundle := func(app string) (string, string, error) {
		out := filepath.Join(root, "out-"+app)
		output, err := exec.Command(binary, "bundle", "-o", out, filepath.Join(root, app)).CombinedOutput()
		return out, string(output), err
	}

	out, output, err := bundle("app")
	if err != nil {
		t.Fatalf("bundle: %v\n%s", err, output)
	}
	source := store.FSSource{FS: os.DirFS(out)}
	apps, errs, err := store.List(source)
	if err != nil || len(errs) > 0 || len(apps) != 1 {
		t.Fatal(apps, errs, err)
	}
	files, err := store.Load(source, apps[0])
	if err != nil {
		t.Fatal(err)
	}
	if got := string(files["main.cx"]); got != "base main" {
		t.Errorf("main.cx = %q", got)
	}
	if got := string(files["lib.cx"]); got != "phone lib" {
		t.Errorf("lib.cx = %q, want the override", got)
	}
	if meta := string(files["cxapp.txt"]); strings.Contains(meta, "[include]") || strings.Contains(meta, "[override]") {
		t.Errorf("the bundled cxapp.txt keeps its include or override:\n%s", meta)
	}
	for app, want := range map[string]string{"bad": "replaces no file", "twice": "listed twice"} {
		if _, output, err := bundle(app); err == nil || !strings.Contains(output, want) {
			t.Errorf("bundle of %s: %v, want %q in\n%s", app, err, want, output)
		}
	}
}
