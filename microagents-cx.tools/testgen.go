// testgen writes the generated tests of a micro agent from its table,
// AGENT-cx.test/tests.table: one test per tool, one per ordered pair of
// tools, and one per chain. A test is flat files in AGENT-cx.test named
// after it: NAME.inbound.txt and the fixture, one NAME.spiffs+DIR+FILE per
// file below spiffs/. Recording adds NAME.tape.txt and
// NAME.expected-output.txt. A test whose inputs the table changes is written
// again without its recording, a test the table no longer has is removed,
// and the tests that need recording are printed for
// `run-tests.cx ++record=AGENT`.
//
//	testgen -agent femtoclaw
//	testgen -agent femtoclaw -check
//
// The table has one tab separated line per entry, with the \n, \t and \\
// escapes of inbound.txt in the last field:
//
//	inbound	telegram	3003            fields put before each message
//	file	notes.md	text            a fixture file below spiffs/
//	pair	read_file	{"path":...}    the call a pair test makes of a tool
//	case	read_file	message         a message of the test of a tool
//	chain	copy-file	message         a message of a chain test
//
// "{uptime}" in an inbound field becomes 1000 times the message number.
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type table struct {
	inbound []string
	files   map[string]string
	pairs   []pairCall
	cases   map[string][]string
	chains  map[string][]string
	tools   []string
	order   []string
}

type pairCall struct {
	tool string
	args string
}

func testgenMain() {
	agent := flag.String("agent", "", "agent, for example femtoclaw")
	dir := flag.String("dir", ".", "the repository root, which holds AGENT-cx.test")
	check := flag.Bool("check", false, "only check that the tests match the table")
	flag.Parse()
	var err error
	if *check {
		err = checkTests(*dir, *agent)
	} else {
		err = update(*dir, *agent)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "testgen:", err)
		os.Exit(1)
	}
}

// testFolder is the folder that holds the tests of agent.
func testFolder(dir, agent string) string {
	return filepath.Join(dir, agent+"-cx.test")
}

// generate writes the tests of the table of agent into the empty folder
// testsDir and returns their names.
func generate(dir, agent, testsDir string) ([]string, error) {
	if agent == "" {
		return nil, errors.New("-agent is required")
	}
	t, err := readTable(filepath.Join(testFolder(dir, agent), "tests.table"))
	if err != nil {
		return nil, err
	}
	var written []string
	write := func(name string, messages []string) error {
		if strings.ContainsAny(name, ".+/") {
			return fmt.Errorf("test name %q has a dot, a plus or a slash", name)
		}
		if err := writeTest(testsDir, name, t, messages); err != nil {
			return err
		}
		written = append(written, name)
		return nil
	}
	for _, tool := range t.tools {
		if err := write("tool-"+tool, t.cases[tool]); err != nil {
			return nil, err
		}
	}
	for _, a := range t.pairs {
		for _, b := range t.pairs {
			message := fmt.Sprintf("Pair %s then %s [[tool %s %s]] [[then]] [[tool %s %s]]", a.tool, b.tool, a.tool, a.args, b.tool, b.args)
			if err := write("pair-"+a.tool+"-then-"+b.tool, []string{message}); err != nil {
				return nil, err
			}
		}
	}
	for _, name := range t.order {
		if err := write("chain-"+name, t.chains[name]); err != nil {
			return nil, err
		}
	}
	return written, nil
}

func readTable(path string) (*table, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	t := &table{files: map[string]string{}, cases: map[string][]string{}, chains: map[string][]string{}}
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 1<<20), 1<<20)
	line := 0
	for scanner.Scan() {
		line++
		text := scanner.Text()
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		fields := strings.Split(text, "\t")
		bad := fmt.Errorf("%s:%d: cannot read %q", path, line, text)
		switch {
		case fields[0] == "inbound" && len(fields) >= 2:
			t.inbound = fields[1:]
		case fields[0] == "file" && len(fields) == 3:
			t.files[fields[1]] = unescape(fields[2])
		case fields[0] == "pair" && len(fields) == 3:
			t.pairs = append(t.pairs, pairCall{tool: fields[1], args: fields[2]})
		case fields[0] == "case" && len(fields) == 3:
			if _, seen := t.cases[fields[1]]; !seen {
				t.tools = append(t.tools, fields[1])
			}
			t.cases[fields[1]] = append(t.cases[fields[1]], fields[2])
		case fields[0] == "chain" && len(fields) == 3:
			if _, seen := t.chains[fields[1]]; !seen {
				t.order = append(t.order, fields[1])
			}
			t.chains[fields[1]] = append(t.chains[fields[1]], fields[2])
		default:
			return nil, bad
		}
	}
	return t, scanner.Err()
}

// unescape undoes the \n, \t and \\ escapes of the table.
func unescape(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
			switch s[i] {
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			default:
				b.WriteByte(s[i])
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// writeTest writes the input files of the test name into folder.
func writeTest(folder, name string, t *table, messages []string) error {
	if len(messages) == 0 {
		return fmt.Errorf("%s has no messages", name)
	}
	var inbound strings.Builder
	for i, message := range messages {
		for _, field := range t.inbound {
			inbound.WriteString(strings.ReplaceAll(field, "{uptime}", strconv.Itoa(1000*(i+1))))
			inbound.WriteByte('\t')
		}
		inbound.WriteString(message)
		inbound.WriteByte('\n')
	}
	if err := os.WriteFile(filepath.Join(folder, name+".inbound.txt"), []byte(inbound.String()), 0o644); err != nil {
		return err
	}
	names := make([]string, 0, len(t.files))
	for file := range t.files {
		names = append(names, file)
	}
	sort.Strings(names)
	for _, file := range names {
		if strings.Contains(file, "+") {
			return fmt.Errorf("fixture %q has a plus, which stands for a slash in a test file name", file)
		}
		path := filepath.Join(folder, name+".spiffs+"+strings.ReplaceAll(file, "/", "+"))
		if err := os.WriteFile(path, []byte(t.files[file]), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func generatedName(name string) bool {
	return strings.HasPrefix(name, "tool-") || strings.HasPrefix(name, "pair-") || strings.HasPrefix(name, "chain-")
}

// recorded is what recording adds to a test.
var recorded = map[string]bool{"tape.txt": true, "expected-output.txt": true}

// testInputs returns the input files of the test name in folder, keyed by
// their part after "name.", without the recording.
func testInputs(folder, name string) (map[string]string, error) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, err
	}
	files := map[string]string{}
	for _, e := range entries {
		part, found := strings.CutPrefix(e.Name(), name+".")
		if !found || recorded[part] {
			continue
		}
		data, err := os.ReadFile(filepath.Join(folder, e.Name()))
		if err != nil {
			return nil, err
		}
		files[part] = string(data)
	}
	return files, nil
}

// sameInputs reports whether the committed test holds exactly the inputs
// of the generated one, besides its recording.
func sameInputs(generated, committed, name string) bool {
	want, err := testInputs(generated, name)
	if err != nil {
		return false
	}
	have, err := testInputs(committed, name)
	if err != nil || len(have) != len(want) {
		return false
	}
	for part, data := range want {
		if have[part] != data {
			return false
		}
	}
	return true
}

// committedGenerated returns the names of the generated tests in folder.
func committedGenerated(folder string) ([]string, error) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var names []string
	for _, e := range entries {
		name, _, _ := strings.Cut(e.Name(), ".")
		if generatedName(name) && !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	return names, nil
}

// compare generates the tests of agent into a temporary folder and calls
// found for each with whether the committed one has the same inputs. It
// returns the committed generated tests the table no longer has.
func compare(dir, agent string, found func(name, generated string, same bool) error) ([]string, int, error) {
	tmp, err := os.MkdirTemp("", "testgen-")
	if err != nil {
		return nil, 0, err
	}
	defer os.RemoveAll(tmp)
	written, err := generate(dir, agent, tmp)
	if err != nil {
		return nil, 0, err
	}
	committed := testFolder(dir, agent)
	want := map[string]bool{}
	for _, name := range written {
		want[name] = true
		if err := found(name, tmp, sameInputs(tmp, committed, name)); err != nil {
			return nil, 0, err
		}
	}
	names, err := committedGenerated(committed)
	if err != nil {
		return nil, 0, err
	}
	var stale []string
	for _, name := range names {
		if !want[name] {
			stale = append(stale, name)
		}
	}
	return stale, len(written), nil
}

// checkTests fails when a committed test is missing, extra, has other
// inputs than the table gives, or has no recording.
func checkTests(dir, agent string) error {
	committed := testFolder(dir, agent)
	stale, count, err := compare(dir, agent, func(name, _ string, same bool) error {
		if !same {
			return fmt.Errorf("%s-cx.test/%s differs from the table, run testgen -agent %s and record it", agent, name, agent)
		}
		if _, err := os.Stat(filepath.Join(committed, name+".tape.txt")); err != nil {
			return fmt.Errorf("%s-cx.test/%s is not recorded", agent, name)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if len(stale) > 0 {
		return fmt.Errorf("%s-cx.test/%s is not in the table", agent, stale[0])
	}
	fmt.Printf("%s: %d generated tests match tests.table\n", agent, count)
	return nil
}

// testFilesRemove removes the files of the test name from folder.
func testFilesRemove(folder, name string) error {
	paths, err := filepath.Glob(filepath.Join(folder, name+".*"))
	if err != nil {
		return err
	}
	for _, path := range paths {
		if err := os.Remove(path); err != nil {
			return err
		}
	}
	return nil
}

// update writes the tests whose inputs changed, removes the ones the table
// no longer has, and prints the names of the tests that need recording.
func update(dir, agent string) error {
	committed := testFolder(dir, agent)
	stale, _, err := compare(dir, agent, func(name, generated string, same bool) error {
		if !same {
			if err := testFilesRemove(committed, name); err != nil {
				return err
			}
			inputs, err := testInputs(generated, name)
			if err != nil {
				return err
			}
			for part, data := range inputs {
				if err := os.WriteFile(filepath.Join(committed, name+"."+part), []byte(data), 0o644); err != nil {
					return err
				}
			}
		}
		if _, err := os.Stat(filepath.Join(committed, name+".tape.txt")); err != nil {
			fmt.Println(name)
		}
		return nil
	})
	if err != nil {
		return err
	}
	for _, name := range stale {
		if err := testFilesRemove(committed, name); err != nil {
			return err
		}
	}
	return nil
}
