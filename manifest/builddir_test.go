package manifest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestFiles(t *testing.T, root string, files map[string]string) {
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

func TestReadDirOverrideReplacesIncludedFile(t *testing.T) {
	root := t.TempDir()
	writeTestFiles(t, root, map[string]string{
		"port/001-a.cx":       "base a",
		"port/002-b.cx":       "base b",
		"phone/002-b.cx":      "phone b",
		"app/" + MetaFile:     "[app]\nname = T\n\n[include]\n../port\n\n[override]\n../phone\n",
		"bad/" + MetaFile:     "[app]\nname = T\n\n[include]\n../port\n\n[override]\n../extra\n",
		"extra/003-new.cx":    "new",
		"twice/" + MetaFile:   "[app]\nname = T\n\n[include]\n../port\n../phone\n",
		"twice/unrelated.txt": "x",
	})
	files, meta, err := ReadDir(filepath.Join(root, "app"))
	if err != nil {
		t.Fatal(err)
	}
	if len(meta.Override) != 0 || len(meta.Include) != 0 {
		t.Fatalf("meta keeps include %v or override %v", meta.Include, meta.Override)
	}
	if got := string(files["001-a.cx"].Data); got != "base a" {
		t.Fatalf("001-a.cx = %q", got)
	}
	if got := string(files["002-b.cx"].Data); got != "phone b" {
		t.Fatalf("002-b.cx = %q, want the override", got)
	}
	if _, _, err := ReadDir(filepath.Join(root, "bad")); err == nil || !strings.Contains(err.Error(), "replaces no file") {
		t.Fatalf("an override of a missing file gave %v", err)
	}
	if _, _, err := ReadDir(filepath.Join(root, "twice")); err == nil || !strings.Contains(err.Error(), "listed twice") {
		t.Fatalf("an include listed twice gave %v", err)
	}
}
