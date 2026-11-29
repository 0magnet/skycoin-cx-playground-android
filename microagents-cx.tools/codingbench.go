// codingbench runs the micro agents on small coding tasks that they solve
// with their file tools, through the memoizing model backend.
//
//	codingbench -mode record -run NAME [-scripted | -upstream URL] [-provider anthropic|openai] [-model M] [-memo=false]
//	codingbench -mode replay -run NAME
//
// A task is the flat files codingbench-cx/TASK.*: TASK.prompt.txt,
// TASK.solution.json, TASK.check.txt and one TASK.spiffs+DIR+FILE per
// starting file below /spiffs.
//
// Record runs the CX port of each agent in record mode on each task: the
// task's spiffs files become /spiffs, the prompt is the inbound message,
// and model requests go through backendstore serve -mode record, which
// forwards to -upstream (a real model of -provider, key in -api-key-env)
// or, with -scripted, to the stub with the task's solution as tool
// directives. The checks of TASK.check.txt then judge the files the agent
// left. -runs receives NAME.AGENT.TASK.tape.txt, .output.txt and
// .summary.txt for each run and NAME.results.md with the table.
//
// Replay needs no model. It replays each tape with ++apply=1, which rebuilds
// the files the port wrote, and judges them again. It also runs the
// reference agent on the task against a store filled from the
// tape, and judges its files too.
//
// Each line of TASK.check.txt is one check, with tab separated fields:
//
//	output	FILE...	TEXT	cx FILE... prints TEXT (\n escapes, trailing newlines ignored)
//	contains	FILE	TEXT	FILE holds TEXT
//	lacks	FILE	TEXT	FILE does not hold TEXT
//	equals	FILE	TEXT	FILE is TEXT (trailing newlines ignored)
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// agents are the agents with file tools. zclaw has none and is reported so.
var agents = []string{"femtoclaw", "mimiclaw"}

type config struct {
	root         string
	runs         string
	run          string
	beforeDir    string
	cx           string
	backendstore string
	upstream     string
	apiKeyEnv    string
	provider     string
	model        string
	memo         bool
	scripted     bool
	tasks        []string
	agents       []string
}

type result struct {
	task, agent     string
	solved          string
	referenceSolved string
	turns, calls    int
	sent, received  int
	wall            time.Duration
	note            string
}

func codingbenchMain() {
	var c config
	mode := flag.String("mode", "replay", "record or replay")
	flag.StringVar(&c.run, "run", "", "name of the run, the prefix of its files in -runs")
	flag.StringVar(&c.runs, "runs", "", "folder of the runs, default codingbench-cx.test in -dir")
	flag.StringVar(&c.root, "dir", ".", "the repository root")
	flag.StringVar(&c.beforeDir, "before-dir", "", "folder of the AGENT-before harness binaries, default build/microagents in -dir")
	flag.StringVar(&c.cx, "cx", os.Getenv("CX"), "cx binary")
	flag.StringVar(&c.backendstore, "backendstore", os.Getenv("BACKENDSTORE"), "backendstore binary")
	flag.StringVar(&c.upstream, "upstream", "", "model API URL for record, e.g. https://api.anthropic.com/v1/messages")
	flag.StringVar(&c.apiKeyEnv, "api-key-env", "ANTHROPIC_API_KEY", "environment variable with the upstream API key, \"\" for a local server with none")
	flag.StringVar(&c.provider, "provider", "anthropic", "API of -upstream, anthropic or openai, see backendstore serve; with -scripted the stub speaks it")
	flag.StringVar(&c.model, "model", "", "model every request goes to, instead of the one the port names")
	flag.BoolVar(&c.memo, "memo", true, "keep the replies in the backend store; false passes every request through, the tapes still record them")
	flag.BoolVar(&c.scripted, "scripted", false, "record against the stub with each task's solution.json")
	taskList := flag.String("tasks", "", "comma separated tasks, default all")
	agentList := flag.String("agents", strings.Join(agents, ","), "comma separated agents")
	flag.Parse()
	if *taskList != "" {
		c.tasks = strings.Split(*taskList, ",")
	}
	c.agents = strings.Split(*agentList, ",")
	var err error
	switch *mode {
	case "record":
		err = record(&c)
	case "replay":
		err = replay(&c)
	default:
		err = fmt.Errorf("unknown mode %q", *mode)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "codingbench:", err)
		os.Exit(1)
	}
}

func (c *config) check() error {
	if c.run == "" || strings.ContainsAny(c.run, "./") || c.cx == "" || c.backendstore == "" {
		return errors.New("-run NAME without a dot or slash, -cx and -backendstore are required")
	}
	var err error
	if c.root, err = filepath.Abs(c.root); err != nil {
		return err
	}
	if c.runs == "" {
		c.runs = filepath.Join(c.root, "codingbench-cx.test")
	}
	if c.runs, err = filepath.Abs(c.runs); err != nil {
		return err
	}
	if c.beforeDir == "" {
		c.beforeDir = filepath.Join(c.root, "build", "microagents")
	}
	if c.tasks == nil {
		entries, err := os.ReadDir(filepath.Join(c.root, "codingbench-cx"))
		if err != nil {
			return err
		}
		for _, e := range entries {
			if task, found := strings.CutSuffix(e.Name(), ".prompt.txt"); found {
				c.tasks = append(c.tasks, task)
			}
		}
	}
	return nil
}

// taskFile is the file of task whose name ends in part.
func (c *config) taskFile(task, part string) string {
	return filepath.Join(c.root, "codingbench-cx", task+"."+part)
}

// runFile is the file of the run of agent on task whose name ends in part.
func (c *config) runFile(agent, task, part string) string {
	return filepath.Join(c.runs, c.run+"."+agent+"."+task+"."+part)
}

// portFolder is the folder of an agent's CX port. cx takes the folder rather
// than its files, which keeps the command line short enough for cx.wasm.
func (c *config) portFolder(agent string) string {
	return filepath.Join(c.root, agent+"-cx")
}

func record(c *config) error {
	if err := c.check(); err != nil {
		return err
	}
	if !c.scripted && c.upstream == "" {
		return errors.New("record needs -upstream URL for a real model, or -scripted")
	}
	if !c.scripted && c.apiKeyEnv != "" && os.Getenv(c.apiKeyEnv) == "" {
		return fmt.Errorf("record against %s needs the API key in %s", c.upstream, c.apiKeyEnv)
	}
	var results []result
	for _, task := range c.tasks {
		for _, agent := range c.agents {
			r, err := recordOne(c, task, agent)
			if err != nil {
				return fmt.Errorf("%s %s: %w", task, agent, err)
			}
			results = append(results, r)
			fmt.Fprintf(os.Stderr, "%s %s: %s\n", task, agent, r.solved)
		}
	}
	model := "the scripted stub (solution.json of each task) in the " + c.provider + " format"
	if !c.scripted {
		model = c.provider + " at " + c.upstream
		if c.model != "" {
			model += ", model " + c.model
		}
	}
	table := renderTable(results, false)
	text := fmt.Sprintf("# Coding benchmark run\n\nModel: %s\nRecorded: %s\n\n%s", model, time.Now().UTC().Format("2006-01-02 15:04 UTC"), table)
	if err := os.WriteFile(filepath.Join(c.runs, c.run+".results.md"), []byte(text), 0o644); err != nil {
		return err
	}
	fmt.Print(table)
	return nil
}

func recordOne(c *config, task, agent string) (result, error) {
	r := result{task: task, agent: agent}
	work, err := os.MkdirTemp("", "codingbench-")
	if err != nil {
		return r, err
	}
	defer os.RemoveAll(work)
	if err := setupFiles(c, task, work); err != nil {
		return r, err
	}
	message, err := taskMessage(c, task)
	if err != nil {
		return r, err
	}
	inbound := "telegram\t1\t" + escapeField(message) + "\n"
	if err := os.WriteFile(filepath.Join(work, "inbound.txt"), []byte(inbound), 0o644); err != nil {
		return r, err
	}

	upstream := c.upstream
	var stub *server
	if c.scripted {
		if stub, err = startServer(c.backendstore, work, "stub.url", "stub", "-format", c.provider); err != nil {
			return r, err
		}
		defer stub.stop()
		upstream = stub.url + "/v1/messages"
	}
	serveArgs := []string{"serve", "-provider", c.provider, "-model", c.model, "-listen", "127.0.0.1:18080", "-upstream", upstream, "-api-key-env", c.apiKeyEnv}
	if c.memo {
		serveArgs = append(serveArgs, "-store", "store.bolt", "-mode", "record")
	} else {
		serveArgs = append(serveArgs, "-memo=false")
	}
	store, err := startServer(c.backendstore, work, "store.url", serveArgs...)
	if err != nil {
		return r, err
	}
	args := []string{cxEnable, c.portFolder(agent), "++mode=record", "++tape=tape.txt", "++inbound=inbound.txt",
		"++client=" + c.backendstore, "++backend=" + store.url}
	start := time.Now()
	output, runErr := runIn(work, c.cx, args...)
	r.wall = time.Since(start)
	store.stop()
	if runErr != nil {
		return r, fmt.Errorf("port: %v\n%s", runErr, output)
	}
	tape, err := os.ReadFile(filepath.Join(work, "tape.txt"))
	if err != nil {
		return r, err
	}
	r.turns, r.calls, r.sent, r.received = tapeMetrics(tape)
	r.solved, r.note = judge(c, task, filepath.Join(work, "spiffs"))
	if err := os.MkdirAll(c.runs, 0o755); err != nil {
		return r, err
	}
	if err := os.WriteFile(c.runFile(agent, task, "tape.txt"), tape, 0o644); err != nil {
		return r, err
	}
	summary := fmt.Sprintf("solved=%s turns=%d calls=%d sent=%d received=%d wall_ms=%d\n",
		r.solved, r.turns, r.calls, r.sent, r.received, r.wall.Milliseconds())
	if err := os.WriteFile(c.runFile(agent, task, "summary.txt"), []byte(summary), 0o644); err != nil {
		return r, err
	}
	return r, os.WriteFile(c.runFile(agent, task, "output.txt"), output, 0o644)
}

func replay(c *config) error {
	if err := c.check(); err != nil {
		return err
	}
	var results []result
	failed := 0
	for _, task := range c.tasks {
		for _, agent := range c.agents {
			if _, err := os.Stat(c.runFile(agent, task, "tape.txt")); err != nil {
				continue
			}
			r, err := replayOne(c, task, agent)
			if err != nil {
				failed++
				r.note = err.Error()
			}
			results = append(results, r)
		}
	}
	if len(results) == 0 {
		return fmt.Errorf("%s holds no run named %s", c.runs, c.run)
	}
	fmt.Print(renderTable(results, true))
	if failed > 0 {
		return fmt.Errorf("%d replay(s) diverged from the recording", failed)
	}
	return nil
}

func replayOne(c *config, task, agent string) (result, error) {
	r := result{task: task, agent: agent, solved: "?", referenceSolved: "?"}
	tape, err := os.ReadFile(c.runFile(agent, task, "tape.txt"))
	if err != nil {
		return r, err
	}
	r.turns, r.calls, r.sent, r.received = tapeMetrics(tape)
	work, err := os.MkdirTemp("", "codingbench-")
	if err != nil {
		return r, err
	}
	defer os.RemoveAll(work)
	if err := os.WriteFile(filepath.Join(work, "tape.txt"), tape, 0o644); err != nil {
		return r, err
	}
	if err := setupFiles(c, task, work); err != nil {
		return r, err
	}
	start := time.Now()
	output, err := runIn(work, c.cx, cxEnable, c.portFolder(agent), "++mode=replay", "++tape=tape.txt", "++apply=1")
	r.wall = time.Since(start)
	if err != nil {
		return r, fmt.Errorf("port replay: %v: %s", err, lastLine(output))
	}
	recorded, err := os.ReadFile(c.runFile(agent, task, "output.txt"))
	if err != nil {
		return r, err
	}
	if !bytes.Equal(output, recorded) {
		return r, errors.New("the port's replay output differs from the recorded output")
	}
	r.solved, r.note = judge(c, task, filepath.Join(work, "spiffs"))

	before := filepath.Join(work, "before")
	if err := setupFiles(c, task, before); err != nil {
		return r, err
	}
	if _, err := runIn(work, c.backendstore, "import", "-tape", "tape.txt", "-store", "store.bolt"); err != nil {
		return r, err
	}
	store, err := startServer(c.backendstore, work, "replay.url", "serve", "-store", "store.bolt", "-mode", "replay")
	if err != nil {
		return r, err
	}
	reference := filepath.Join(c.beforeDir, agent+"-before")
	if v := os.Getenv(strings.ToUpper(agent) + "_BEFORE"); v != "" {
		reference = v
	}
	beforeOutput, beforeErr := runIn(before, reference, "../tape.txt", store.url, c.backendstore)
	if err := store.stop(); err != nil {
		return r, fmt.Errorf("the store missed requests of the reference: %v", err)
	}
	if beforeErr != nil {
		return r, fmt.Errorf("reference: %v: %s", beforeErr, lastLine(beforeOutput))
	}
	if !bytes.Equal(beforeOutput, output) {
		return r, errors.New("the reference printed other bytes than the port")
	}
	r.referenceSolved, _ = judge(c, task, filepath.Join(before, "spiffs"))
	return r, nil
}

// setupFiles writes the starting files of the task to dir/spiffs, plus the
// sessions folder the agents append chat history to.
func setupFiles(c *config, task, dir string) error {
	if err := os.MkdirAll(filepath.Join(dir, "spiffs", "sessions"), 0o755); err != nil {
		return err
	}
	_, err := testFilesUnpack(filepath.Join(c.root, "codingbench-cx", task), dir, "spiffs+")
	return err
}

type toolCall struct {
	Tool  string          `json:"tool"`
	Input json.RawMessage `json:"input"`
}

// taskMessage is the inbound message of a task: prompt.txt, and with
// -scripted the steps of solution.json as stub directives after it.
func taskMessage(c *config, task string) (string, error) {
	prompt, err := os.ReadFile(c.taskFile(task, "prompt.txt"))
	if err != nil {
		return "", err
	}
	message := strings.TrimSpace(string(prompt))
	if !c.scripted {
		return message, nil
	}
	data, err := os.ReadFile(c.taskFile(task, "solution.json"))
	if err != nil {
		return "", err
	}
	var steps [][]toolCall
	if err := json.Unmarshal(data, &steps); err != nil {
		return "", fmt.Errorf("solution.json: %w", err)
	}
	var parts []string
	for _, step := range steps {
		var calls []string
		for _, call := range step {
			var input bytes.Buffer
			if err := json.Compact(&input, call.Input); err != nil {
				return "", err
			}
			if strings.Contains(input.String(), "]]") {
				return "", fmt.Errorf("solution.json: %s input holds ]], which ends a stub directive", call.Tool)
			}
			calls = append(calls, fmt.Sprintf("[[tool %s %s]]", call.Tool, input.String()))
		}
		parts = append(parts, strings.Join(calls, " "))
	}
	return message + " " + strings.Join(parts, " [[then]] "), nil
}

// escapeField escapes a line of inbound.txt.
func escapeField(s string) string {
	return strings.NewReplacer(`\`, `\\`, "\n", `\n`, "\t", `\t`, "\r", `\r`).Replace(s)
}

func unescapeField(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
			switch s[i] {
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			case 'r':
				b.WriteByte('\r')
			default:
				b.WriteByte(s[i])
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// tapeMetrics counts the model turns, the tool calls the model asked for,
// and the request and reply bytes on a tape.
func tapeMetrics(tape []byte) (turns, calls, sent, received int) {
	for _, line := range strings.Split(string(tape), "\n") {
		fields := strings.Split(line, "\t")
		if len(fields) != 3 {
			continue
		}
		switch fields[0] {
		case "net-request":
			turns++
			sent += len(unescapeField(fields[2]))
		case "net-reply":
			body := unescapeField(fields[2])
			received += len(body)
			var reply struct {
				Content []struct {
					Type string `json:"type"`
				} `json:"content"`
			}
			if json.Unmarshal([]byte(body), &reply) == nil {
				for _, block := range reply.Content {
					if block.Type == "tool_use" {
						calls++
					}
				}
			}
		}
	}
	return
}

// judge runs the checks of the task on the files the agent left in tree. It
// returns "yes", or "no" and why.
func judge(c *config, task, tree string) (string, string) {
	if err := checksRun(c, task, tree); err != nil {
		return "no", "not solved: " + err.Error()
	}
	return "yes", ""
}

func checksRun(c *config, task, tree string) error {
	data, err := os.ReadFile(c.taskFile(task, "check.txt"))
	if err != nil {
		return err
	}
	for _, line := range strings.Split(strings.TrimRight(string(data), "\n"), "\n") {
		fields := strings.Split(line, "\t")
		if len(fields) != 3 {
			return fmt.Errorf("check.txt: cannot read %q", line)
		}
		kind, files, want := fields[0], strings.Fields(fields[1]), unescapeField(fields[2])
		for _, f := range files {
			if _, err := os.Stat(filepath.Join(tree, f)); err != nil && kind != "lacks" {
				return fmt.Errorf("%s is missing", f)
			}
		}
		switch kind {
		case "output":
			var stdout, stderr bytes.Buffer
			cmd := exec.Command(c.cx, append([]string{cxEnable}, files...)...)
			cmd.Dir = tree
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("cx %s failed: %s", fields[1], firstErrorLines(stderr.String(), 3))
			}
			if got := strings.TrimRight(stdout.String(), "\n"); got != want {
				return fmt.Errorf("cx %s printed '%s', want '%s'", fields[1], got, want)
			}
		case "contains", "lacks", "equals":
			if len(files) != 1 {
				return fmt.Errorf("check.txt: %s takes one file in %q", kind, line)
			}
			have, err := os.ReadFile(filepath.Join(tree, files[0]))
			if err != nil && kind != "lacks" {
				return err
			}
			switch {
			case kind == "contains" && !strings.Contains(string(have), want):
				return fmt.Errorf("%s does not contain '%s'", files[0], want)
			case kind == "lacks" && strings.Contains(string(have), want):
				return fmt.Errorf("%s still contains '%s'", files[0], want)
			case kind == "equals" && strings.TrimRight(string(have), "\n") != want:
				return fmt.Errorf("%s holds '%s'", files[0], strings.TrimRight(string(have), "\n"))
			}
		default:
			return fmt.Errorf("check.txt: unknown check %q", kind)
		}
	}
	return nil
}

// firstErrorLines returns the first n lines of a cx stderr that are not
// warnings, on one line.
func firstErrorLines(stderr string, n int) string {
	var lines []string
	for _, line := range strings.Split(stderr, "\n") {
		if line != "" && !strings.HasPrefix(line, "warning") && len(lines) < n {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, " ")
}

func lastLine(b []byte) string {
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	return lines[len(lines)-1]
}

func runIn(dir, name string, args ...string) ([]byte, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		stdout.Write(stderr.Bytes())
	}
	return stdout.Bytes(), err
}

type server struct {
	cmd *exec.Cmd
	url string
	bin string
}

// startServer starts backendstore with args and waits for the URL it
// writes to addressFile in dir.
func startServer(bin, dir, addressFile string, args ...string) (*server, error) {
	cmd := exec.Command(bin, append(args, "-address-file", addressFile)...)
	cmd.Dir = dir
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if data, err := os.ReadFile(filepath.Join(dir, addressFile)); err == nil && len(data) > 0 {
			return &server{cmd: cmd, url: strings.TrimSpace(string(data)), bin: bin}, nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	cmd.Process.Kill()
	return nil, fmt.Errorf("%s %s did not start", bin, args[0])
}

func (s *server) stop() error {
	if s.cmd.ProcessState != nil {
		return nil
	}
	if err := exec.Command(s.bin, "stop", "-url", s.url).Run(); err != nil {
		return err
	}
	return s.cmd.Wait()
}

func renderTable(results []result, replay bool) string {
	sort.SliceStable(results, func(i, j int) bool { return results[i].task < results[j].task })
	var b strings.Builder
	if replay {
		b.WriteString("| Task | Agent | Port solved | Reference solved | Model turns | Tool calls | Bytes sent | Bytes received | Replay wall time | Note |\n|---|---|---|---|---|---|---|---|---|---|\n")
	} else {
		b.WriteString("| Task | Agent | Solved | Model turns | Tool calls | Bytes sent | Bytes received | Wall time | Note |\n|---|---|---|---|---|---|---|---|---|\n")
	}
	solved := map[string]int{}
	for _, r := range results {
		wall := fmt.Sprintf("%.1f s", r.wall.Seconds())
		if replay {
			fmt.Fprintf(&b, "| %s | %s | %s | %s | %d | %d | %d | %d | %s | %s |\n", r.task, r.agent, r.solved, r.referenceSolved, r.turns, r.calls, r.sent, r.received, wall, r.note)
		} else {
			fmt.Fprintf(&b, "| %s | %s | %s | %d | %d | %d | %d | %s | %s |\n", r.task, r.agent, r.solved, r.turns, r.calls, r.sent, r.received, wall, r.note)
		}
		if r.solved == "yes" {
			solved[r.agent]++
		}
	}
	tasks := map[string]bool{}
	for _, r := range results {
		tasks[r.task] = true
	}
	var names []string
	for agent := range solved {
		names = append(names, agent)
	}
	sort.Strings(names)
	b.WriteString("\n")
	for _, agent := range names {
		fmt.Fprintf(&b, "%s solved %d of %d tasks. ", agent, solved[agent], len(tasks))
	}
	b.WriteString("zclaw is not run: it has no file tools.\n")
	return b.String()
}

// cxEnable enables the system libraries the ports call: files, the network
// and os.Run for the model client. skycoin-cx disables them by default.
const cxEnable = "--enable=file,net,process"

// testFilePath turns the part of a flat test file name after its test name
// into the path it has in the run directory: "spiffs+config+SOUL.md"
// becomes "spiffs/config/SOUL.md".
func testFilePath(part string) string {
	return filepath.FromSlash(strings.ReplaceAll(part, "+", "/"))
}

// testFilesUnpack copies the files of the test prefix, FOLDER/NAME, whose
// part after "NAME." starts with only into dst, rebuilding the folders that
// the + in their names stand for. It returns the paths it wrote below dst.
func testFilesUnpack(prefix, dst, only string) ([]string, error) {
	folder, name := filepath.Dir(prefix), filepath.Base(prefix)+"."
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, err
	}
	var written []string
	for _, e := range entries {
		part, found := strings.CutPrefix(e.Name(), name)
		if !found || e.IsDir() || !strings.HasPrefix(part, only) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(folder, e.Name()))
		if err != nil {
			return nil, err
		}
		rel := testFilePath(part)
		target := filepath.Join(dst, rel)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			return nil, err
		}
		written = append(written, rel)
	}
	return written, os.MkdirAll(dst, 0o755)
}
