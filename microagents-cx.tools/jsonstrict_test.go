package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestFunctionalTapeJSONIsStrict checks StrictJSONCheck on valid and invalid
// text, then every model request, model reply and session
// line of every committed agent tape with StrictJSONCheck. A reply may fail
// only when a [[raw ...]] directive in the inbound messages asked for it. A
// request may hold bytes that are not UTF-8 only where C copies them in and
// the port reported it.
func TestFunctionalTapeJSONIsStrict(t *testing.T) {
	for _, valid := range []string{`{}`, ` [1,-0,0.5,1e5,1E-2,"é😀",true,null] `, `"x"`} {
		if err := StrictJSONCheck(valid); err != nil {
			t.Errorf("%s: %v", valid, err)
		}
	}
	for _, invalid := range []string{`{"a":1,}`, `[01]`, `[1.]`, `["\x"]`, `["\ud83d"]`, `["\ude00"]`, `["\ud83dx"]`, `["\ud83d\u0041"]`, "[\"\x01\"]", "[\"\xff\"]", `{} x`, string([]byte{0xEF, 0xBB, 0xBF}) + "{}", `[.5]`, `{"a" 1}`} {
		if StrictJSONCheck(invalid) == nil {
			t.Errorf("%q passed", invalid)
		}
	}
	tapes, err := filepath.Glob("../*-cx.test/*.tape.txt")
	if err != nil || len(tapes) == 0 {
		t.Fatal("no tapes", err)
	}
	checked := 0
	for _, tape := range tapes {
		data, err := os.ReadFile(tape)
		if err != nil {
			t.Fatal(err)
		}
		report, _ := os.ReadFile(strings.TrimSuffix(tape, ".tape.txt") + ".expected-report.txt")
		copiedAsC := strings.Contains(string(report), "json output: ")
		var inbound strings.Builder
		for _, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(line, "inbound\t") {
				inbound.WriteString(TapeUnescape(line))
			}
		}
		for n, line := range strings.Split(string(data), "\n") {
			fields := strings.Split(line, "\t")
			if len(fields) != 3 {
				continue
			}
			jsonText := fields[0] == "net-request" || fields[0] == "net-reply" ||
				(fields[0] == "file-append" && strings.HasSuffix(fields[1], ".jsonl"))
			if !jsonText {
				continue
			}
			body := TapeUnescape(fields[2])
			checked++
			if err := StrictJSONCheck(body); err != nil {
				if fields[0] == "net-reply" && strings.Contains(inbound.String(), "[[raw "+fields[1]+" "+body) {
					continue
				}
				if fields[0] != "net-reply" && copiedAsC && err.Error() == "not UTF-8" {
					continue
				}
				t.Errorf("%s line %d %s: %v", tape, n+1, fields[0], err)
			}
		}
	}
	t.Logf("%d JSON texts checked", checked)
}

// jsonLayerFiles are the files of the JSON layer, which each port holds
// the same.
var jsonLayerFiles = []string{"hex-digit.cx", "utf8-encode.cx", "json-kind-values.cx", "json-node.cx",
	"json-tree.cx", "json-report.cx", "json-key-equal-fold.cx", "json-utf8-length.cx", "json-escape-string.cx",
	"json-whitespace-skip.cx", "f64-decimal-digits.cx", "f64-format-g.cx", "json-number-overflows.cx",
	"json-strtod.cx", "json-number-print.cx", "json-strtod-length.cx", "json-number-rfc.cx",
	"json-hex-four-or-zero.cx", "json-parse-string.cx", "json-parse-value.cx", "json-parse.cx",
	"json-print.cx", "json-item.cx", "json-member-string.cx", "json-member-number-int.cx"}

// dateLayerFiles are the files of the date layer, which each port holds the
// same. See docs/DateFormat.md.
var dateLayerFiles = []string{"date-int32.cx", "date-days-from-civil.cx", "date-civil.cx", "date-two-digits.cx",
	"date-format.cx", "date-format-timestamp.cx", "date-parse-http.cx"}

func TestFunctionalJSONLayerIsShared(t *testing.T) {
	layerSharedCheck(t, "JSON", jsonLayerFiles)
}

func TestFunctionalDateLayerIsShared(t *testing.T) {
	layerSharedCheck(t, "date", dateLayerFiles)
}

// layerSharedCheck checks that the three ports hold the same files of a layer.
func layerSharedCheck(t *testing.T, layer string, layerFiles []string) {
	layers := map[string]map[string]string{}
	agents := []string{"femtoclaw", "mimiclaw", "zclaw"}
	for _, agent := range agents {
		paths, _ := filepath.Glob("../" + agent + "-cx/*.cx")
		layers[agent] = map[string]string{}
		for _, path := range paths {
			name := filepath.Base(path)[4:]
			if slices.Contains(layerFiles, name) {
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				layers[agent][name] = string(data)
			}
		}
	}
	for _, agent := range agents {
		if len(layers[agent]) != len(layerFiles) {
			t.Errorf("%s-cx has %d of the %d %s layer files", agent, len(layers[agent]), len(layerFiles), layer)
		}
	}
	for name, text := range layers["femtoclaw"] {
		for _, agent := range agents[1:] {
			if layers[agent][name] != text {
				t.Errorf("%s-cx/%s differs from femtoclaw-cx/%s", agent, name, name)
			}
		}
	}
}
