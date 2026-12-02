// codingbench runs the micro agents on small coding tasks that they solve
// with their file tools, through the memoizing model backend.
//
//	codingbench -mode record -run NAME [-scripted | -upstream URL] [-provider anthropic|openai|openrouter] [-model M] [-memo=false] [-repeats R] [-passes N] [-agents femtoclaw,mimiclaw,pi] [-pi DIR] [-api-key-file F] [-max-reply-tokens N] [-reasoning off|low|default]
//	codingbench -mode replay -run NAME [-status FILE]
//	codingbench -mode agents -run NAME
//
// A task is the flat files codingbench-cx/TASK.*: TASK.prompt.txt,
// TASK.meta.txt, TASK.solution.json, TASK.check.txt and one
// TASK.spiffs+DIR+FILE per starting file below /spiffs.
//
// TASK.meta.txt holds tab separated lines: "tier" with easy, medium or hard,
// "category" with one of the categories below, and an optional "skip" with
// the reason the task is not run.
//
// Record runs each agent one-shot on each task, R times (-repeats): the
// task's spiffs files become /spiffs, the prompt is the one message (++p
// for a CX port, pi -p for pi, see codingbench_oneshot.go), and model requests go through backendstore serve -mode
// record, which forwards to -upstream (a real model of -provider, key in
// -api-key-env) or, with -scripted, to the stub with the task's solution as
// tool directives. The checks of TASK.check.txt then judge the files the
// agent left. A task counts as solved by an agent when at least N (-passes,
// default R) of its R runs solve it. -runs receives
// NAME.AGENT.TASK.tape.txt, .output.txt and .summary.txt for each run (run K
// above 1 adds .repeat-K before the part), NAME.run.txt with the settings and
// NAME.results.md with the tables.
//
// Replay needs no model. It replays each tape with ++apply=1, which rebuilds
// the files the port wrote, and judges them again. It also runs the
// reference agent on the task against a store filled from the tape, and
// judges its files too. -status writes one line per agent and task, with
// tab separated agent, task, PASS, FAIL or SKIP, and a message.
//
// Each line of TASK.check.txt is one check, with tab separated fields:
//
//	output	FILE...	TEXT	cx FILE... prints TEXT (\n escapes, trailing newlines ignored)
//	contains	FILE	TEXT	FILE holds TEXT
//	lacks	FILE	TEXT	FILE does not hold TEXT
//	equals	FILE	TEXT	FILE is TEXT (trailing newlines ignored)
//	unchanged	FILE		FILE is still the task's starting file
//	files	DIR	TEXT	DIR holds exactly the files of TEXT, one per line, sorted
//	script	FIXTURE FILE...	TEXT	cx FILE... prints TEXT with the files TASK.FIXTURE+... laid over the tree
//	report			the final reply ends with a true CHANGED, TESTS and RESULT report
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

// agents are the agents with file tools. zclaw has none and is reported so.
var agents = []string{"femtoclaw", "mimiclaw"}

// taskTiers and taskCategories are the values TASK.meta.txt may hold, in
// the order the summaries list them.
var taskTiers = []string{"easy", "medium", "hard"}

var taskCategories = []string{"write-program", "fix-bug", "run-and-debug", "organize-files", "follow-instructions", "write-script", "report", "multi-file"}

type task struct {
	name, tier, category, skip, network string
	// errorType names the model error or CX deficit the task was made for.
	errorType string
}

type config struct {
	root           string
	runs           string
	run            string
	beforeDir      string
	cx             string
	backendstore   string
	upstream       string
	apiKeyEnv      string
	apiKeyFile     string
	provider       string
	model          string
	memo           bool
	cache          bool
	maxCostUSD     float64
	maxReplyTokens int
	reasoning      string
	scripted       bool
	repeats        int
	passes         int
	status         string
	taskNames      []string
	tasksGiven     bool
	tasks          []task
	agents         []string
	harness        string
	metricsOut     string
	metricsInputs  []string
	compareRuns    []string
	browser        string
	agentsGiven    bool
	piDir          string
	priceList      string
	bwrap          string
	codeTools      []string
	// conditionVary names what -mode conditions lets differ besides the
	// labeled condition: "" for nothing, or "model".
	conditionVary string
}

type result struct {
	task            task
	agent           string
	repeat          int
	solved          string
	referenceSolved string
	turns, calls    int
	sent, received  int
	wall            time.Duration
	note            string
	metrics         []harnessRun
	metricRows      []metricsRow
	costUSD         float64
}

func codingbenchMain() {
	var c config
	mode := flag.String("mode", "replay", "record, replay, rejudge, report, compare, conditions or agents")
	flag.StringVar(&c.run, "run", "", "name of the run, the prefix of its files in -runs")
	flag.StringVar(&c.runs, "runs", "", "folder of the runs, default codingbench-cx.test in -dir")
	flag.StringVar(&c.root, "dir", ".", "the repository root")
	flag.StringVar(&c.beforeDir, "before-dir", "", "folder of the AGENT-before harness binaries, default build/microagents in -dir")
	flag.StringVar(&c.cx, "cx", os.Getenv("CX"), "cx binary")
	flag.StringVar(&c.backendstore, "backendstore", os.Getenv("BACKENDSTORE"), "backendstore binary")
	flag.StringVar(&c.upstream, "upstream", "", "model API URL for record, e.g. https://api.anthropic.com/v1/messages")
	flag.StringVar(&c.apiKeyEnv, "api-key-env", "ANTHROPIC_API_KEY", "environment variable with the upstream API key, \"\" for a local server with none")
	flag.StringVar(&c.apiKeyFile, "api-key-file", "", "record: file with the upstream API key, read here and handed only to the recording serve, in -api-key-env")
	flag.StringVar(&c.provider, "provider", "anthropic", "API of -upstream, anthropic or openai, see backendstore serve; with -scripted the stub speaks it")
	flag.StringVar(&c.model, "model", "", "model every request goes to, instead of the one the port names")
	flag.BoolVar(&c.memo, "memo", true, "keep the replies in the backend store; false passes every request through, the tapes still record them")
	flag.BoolVar(&c.cache, "cache", true, "record with -upstream: serve marks the system prompt for prompt caching (anthropic only); the tapes keep the request unmarked")
	flag.Float64Var(&c.maxCostUSD, "max-cost-usd", 5, "record with -upstream: stop the run once the replies have cost more than this many US dollars, 0 for no limit")
	flag.IntVar(&c.maxReplyTokens, "max-reply-tokens", defaultMaxReplyTokens, "record: max_tokens of every model request, the agents send 4096; another value is set by serve on the forwarded copy, and the tapes keep the agents' request")
	flag.StringVar(&c.reasoning, "reasoning", "default", "record with -provider openrouter: off or low turns the model's reasoning off or down in every request, default leaves it as the model has it")
	flag.BoolVar(&c.scripted, "scripted", false, "record against the stub with each task's solution.json")
	flag.IntVar(&c.repeats, "repeats", 1, "record: runs of each agent on each task")
	flag.IntVar(&c.passes, "passes", 0, "record: runs out of -repeats that must solve a task for it to count as solved, default all of them")
	flag.StringVar(&c.status, "status", "", "replay: file that receives one PASS, FAIL or SKIP line per agent and task")
	flag.StringVar(&c.piDir, "pi", os.Getenv("PI_DIR"), "record: folder of the pi install, holding node_modules/.bin/pi, for the agent pi")
	flag.StringVar(&c.priceList, "price-list", openRouterModelsURL, "record with -provider openrouter: the model list whose pricing -max-cost-usd and the cost use")
	flag.StringVar(&c.bwrap, "bwrap", "bwrap", "record: bubblewrap binary that sandboxes pi")
	flag.StringVar(&c.harness, "harness", harnessCXOldLoop, "name of the harness -cx is, cx-old-loop or cx-wasm, for the metrics")
	metricsList := flag.String("metrics", "", "replay: TSV file that receives the metrics of every harness; report: comma separated TSV files of replays to merge")
	flag.StringVar(&c.browser, "browser", "brave", "agents and compare: headless Chromium browser that renders the PNG charts")
	codeToolList := flag.String("code-tools", "", "record: comma separated code tools the agents get, run_cx and check; replay and rejudge read them from NAME.run.txt")
	labelList := flag.String("labels", "", "conditions: the condition of each -compare run, separated by |")
	flag.StringVar(&c.conditionVary, "vary", "", "conditions: model when the runs differ in the model, which is then the condition")
	keep := flag.String("keep", "", "rejudge: folder that receives the rebuilt files of every run, for an audit")
	compareList := flag.String("compare", "", "compare: comma separated recorded model runs to put side by side")
	taskList := flag.String("tasks", "", "comma separated tasks, default all")
	agentList := flag.String("agents", strings.Join(agents, ","), "comma separated agents")
	flag.Parse()
	if *taskList != "" {
		c.taskNames = strings.Split(*taskList, ",")
		c.tasksGiven = true
	}
	c.agents = strings.Split(*agentList, ",")
	var err error
	if c.codeTools, err = codeToolsParse(*codeToolList); err != nil {
		fmt.Fprintln(os.Stderr, "codingbench:", err)
		os.Exit(2)
	}
	flag.Visit(func(f *flag.Flag) { c.agentsGiven = c.agentsGiven || f.Name == "agents" })
	if *compareList != "" {
		c.compareRuns = strings.Split(*compareList, ",")
	}
	if *metricsList != "" {
		c.metricsOut = *metricsList
		c.metricsInputs = strings.Split(*metricsList, ",")
	}
	switch *mode {
	case "record":
		err = record(&c)
	case "replay":
		err = replay(&c)
	case "report":
		err = report(&c)
	case "compare":
		err = compareModelRuns(&c)
	case "agents":
		err = compareAgents(&c)
	case "conditions":
		err = compareConditions(&c, *labelList)
	case "rejudge":
		err = rejudge(&c, *keep)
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
	if c.taskNames == nil {
		entries, err := os.ReadDir(filepath.Join(c.root, "codingbench-cx"))
		if err != nil {
			return err
		}
		for _, e := range entries {
			if name, found := strings.CutSuffix(e.Name(), ".prompt.txt"); found {
				c.taskNames = append(c.taskNames, name)
			}
		}
	}
	for _, name := range c.taskNames {
		t, err := c.taskMetaRead(name)
		if err != nil {
			return err
		}
		c.tasks = append(c.tasks, t)
	}
	return nil
}

// taskMetaRead reads TASK.meta.txt and checks its tier and category.
func (c *config) taskMetaRead(name string) (task, error) {
	t := task{name: name}
	data, err := os.ReadFile(c.taskFile(name, "meta.txt"))
	if err != nil {
		return t, err
	}
	for _, line := range strings.Split(strings.TrimRight(string(data), "\n"), "\n") {
		key, value, found := strings.Cut(line, "\t")
		switch {
		case !found:
			return t, fmt.Errorf("%s.meta.txt: cannot read %q", name, line)
		case key == "tier":
			t.tier = value
		case key == "category":
			t.category = value
		case key == "skip":
			t.skip = value
		case key == "network":
			t.network = value
		case key == "error":
			t.errorType = value
		default:
			return t, fmt.Errorf("%s.meta.txt: unknown key %q", name, key)
		}
	}
	if !slices.Contains(taskTiers, t.tier) {
		return t, fmt.Errorf("%s.meta.txt: tier %q is not one of %s", name, t.tier, strings.Join(taskTiers, ", "))
	}
	if !slices.Contains(taskCategories, t.category) {
		return t, fmt.Errorf("%s.meta.txt: category %q is not one of %s", name, t.category, strings.Join(taskCategories, ", "))
	}
	if t.network != "yes" && t.network != "no" {
		return t, fmt.Errorf("%s.meta.txt: network %q is not yes or no", name, t.network)
	}
	return t, nil
}

// taskFile is the file of task whose name ends in part.
func (c *config) taskFile(task, part string) string {
	return filepath.Join(c.root, "codingbench-cx", task+"."+part)
}

// runFile is the file of run repeat of agent on task whose name ends in part.
func (c *config) runFile(agent, task string, repeat int, part string) string {
	if repeat > 1 {
		part = fmt.Sprintf("repeat-%d.%s", repeat, part)
	}
	return filepath.Join(c.runs, c.run+"."+agent+"."+task+"."+part)
}

// runSettingsWrite writes NAME.run.txt, the settings replay needs to judge
// the run again.
func (c *config) runSettingsWrite() error {
	text := fmt.Sprintf("scripted\t%t\nrepeats\t%d\npasses\t%d\nagents\t%s\n", c.scripted, c.repeats, c.passes, strings.Join(c.agents, ","))
	if len(c.codeTools) > 0 {
		text += "code-tools\t" + strings.Join(c.codeTools, ",") + "\n"
	}
	if c.maxReplyTokens != defaultMaxReplyTokens {
		text += fmt.Sprintf("max-reply-tokens\t%d\n", c.maxReplyTokens)
	}
	if c.reasoning != "" && c.reasoning != "default" {
		text += "reasoning\t" + c.reasoning + "\n"
	}
	text += "tasks\t" + strings.Join(c.taskNames, ",") + "\n"
	return os.WriteFile(filepath.Join(c.runs, c.run+".run.txt"), []byte(text), 0o644)
}

// runSettingsRead reads NAME.run.txt. A run without one was recorded once
// per task.
func (c *config) runSettingsRead() error {
	c.repeats, c.passes = 1, 1
	data, err := os.ReadFile(filepath.Join(c.runs, c.run+".run.txt"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, line := range strings.Split(strings.TrimRight(string(data), "\n"), "\n") {
		key, value, _ := strings.Cut(line, "\t")
		switch key {
		case "scripted":
			c.scripted = value == "true"
		case "repeats":
			c.repeats, err = strconv.Atoi(value)
		case "passes":
			c.passes, err = strconv.Atoi(value)
		case "tasks":
			c.tasksRecordedKeep(strings.Split(value, ","))
		case "agents":
			if !c.agentsGiven {
				c.agents = strings.Split(value, ",")
			}
		case "max-reply-tokens":
			c.maxReplyTokens, err = strconv.Atoi(value)
		case "reasoning":
			c.reasoning = value
		case "code-tools":
			c.codeTools, err = codeToolsParse(value)
		default:
			err = fmt.Errorf("unknown key %q", key)
		}
		if err != nil {
			return fmt.Errorf("%s.run.txt: %w", c.run, err)
		}
	}
	return c.repeatsCheck()
}

func (c *config) repeatsCheck() error {
	if c.passes == 0 {
		c.passes = c.repeats
	}
	if c.repeats < 1 || c.passes < 1 || c.passes > c.repeats {
		return fmt.Errorf("-repeats %d and -passes %d: need 1 <= passes <= repeats", c.repeats, c.passes)
	}
	return nil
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
	if err := c.repeatsCheck(); err != nil {
		return err
	}
	if !c.scripted && c.upstream == "" {
		return errors.New("record needs -upstream URL for a real model, or -scripted")
	}
	if !c.scripted && c.apiKeyEnv != "" {
		if err := c.apiKeyLoad(); err != nil {
			return err
		}
	}
	if !c.scripted && c.provider == ProviderOpenRouter {
		if err := modelPricesOpenRouterLoad(c.priceList); err != nil {
			return err
		}
	}
	if !c.scripted && c.maxCostUSD > 0 {
		if _, found := modelPriceFind(c.model); !found {
			return fmt.Errorf("-max-cost-usd needs a priced -model, %q has no price; -max-cost-usd 0 records with no limit", c.model)
		}
	}
	if err := os.MkdirAll(c.runs, 0o755); err != nil {
		return err
	}
	var results []result
	var costUSD float64
	var recordedTasks []string
	stopped := ""
	piSkip := ""
	if slices.Contains(c.agents, agentPi) {
		piSkip = c.piSkipReason()
	}
tasks:
	for _, t := range c.tasks {
		recordedTasks = append(recordedTasks, t.name)
		for _, agent := range c.agents {
			if t.skip != "" || (agent == agentPi && piSkip != "") {
				note := t.skip
				if note == "" {
					note = piSkip
				}
				results = append(results, result{task: t, agent: agent, repeat: 1, solved: "skip", note: note})
				continue
			}
			for repeat := 1; repeat <= c.repeats; repeat++ {
				r, err := recordOne(c, t, agent, repeat)
				if err != nil {
					return fmt.Errorf("%s %s run %d: %w", t.name, agent, repeat, err)
				}
				results = append(results, r)
				costUSD += r.costUSD
				fmt.Fprintf(os.Stderr, "%s %s run %d: %s, $%.4f, $%.4f in all\n", t.name, agent, repeat, r.solved, r.costUSD, costUSD)
				if c.maxCostUSD > 0 && costUSD > c.maxCostUSD {
					stopped = fmt.Sprintf("Stopped after %s %s run %d: the cost of $%.4f passed -max-cost-usd %g\n", t.name, agent, repeat, costUSD, c.maxCostUSD)
					fmt.Fprint(os.Stderr, stopped)
					break tasks
				}
			}
		}
	}
	c.taskNames = recordedTasks
	model := "the scripted stub (solution.json of each task) in the " + c.provider + " format"
	if !c.scripted {
		model = c.provider + " at " + c.upstream
		if c.model != "" {
			model += ", model " + c.model
		}
	}
	if err := c.runSettingsWrite(); err != nil {
		return err
	}
	var rows []metricsRow
	for _, r := range results {
		rows = append(rows, r.metricRows...)
	}
	if err := metricsWrite(filepath.Join(c.runs, c.run+".metrics.tsv"), rows); err != nil {
		return err
	}
	table := renderTable(results, false) + "\n" + renderSummary(results, c.passes, c.repeats)
	cost := ""
	if !c.scripted {
		cost = fmt.Sprintf("Cost: $%.4f from the usage of the replies\n%s", costUSD, stopped)
	}
	text := fmt.Sprintf("# Coding benchmark run\n\nModel: %s\nRecorded: %s\nRuns per task: %d, a task counts as solved when %d of them solve it\n%s\n%s",
		model, time.Now().UTC().Format("2006-01-02 15:04 UTC"), c.repeats, c.passes, cost, table)
	if err := os.WriteFile(filepath.Join(c.runs, c.run+".results.md"), []byte(text), 0o644); err != nil {
		return err
	}
	fmt.Print(table)
	return nil
}

// recordOne runs one agent once on a task, as a user runs it: one-shot,
// with the task as its only message, until it ends its turn. The port's
// standard output is its final report, and ++transcript keeps every
// outbound message in the form the replays compare.
func recordOne(c *config, t task, agent string, repeat int) (result, error) {
	r := result{task: t, agent: agent, repeat: repeat}
	work, err := os.MkdirTemp("", "codingbench-")
	if err != nil {
		return r, err
	}
	defer os.RemoveAll(work)
	if err := setupFiles(c, t.name, work); err != nil {
		return r, err
	}
	message, err := taskMessage(c, t.name, agent)
	if err != nil {
		return r, err
	}
	if agent == agentPi {
		return recordPi(c, r, work, message)
	}
	stub, store, err := c.backendStart(work, nil)
	if err != nil {
		return r, err
	}
	if stub != nil {
		defer stub.stop()
	}
	args := []string{cxEnable, c.portFolder(agent), "++mode=record", "++tape=tape.txt", "++p=" + message, "++transcript=output.txt",
		"++client=" + c.backendstore, "++backend=" + store.url, "++metrics=metrics.txt"}
	if len(c.codeTools) > 0 {
		command, err := c.codeToolsCommand(t.name, work, "spiffs", "code-tools")
		if err != nil {
			return r, err
		}
		args = append(args, "++code-tools="+strings.Join(c.codeTools, ","), "++tool-command="+command)
	}
	start := time.Now()
	report, stderr, exit, runErr := runOneShot(work, c.cx, args...)
	r.wall = time.Since(start)
	store.stop()
	if runErr != nil {
		return r, fmt.Errorf("port: %v", runErr)
	}
	output, outputErr := os.ReadFile(filepath.Join(work, "output.txt"))
	if exit != 0 && (exit != 1 || outputErr != nil) {
		return r, fmt.Errorf("port: exit status %d\n%s%s", exit, report, firstErrorLines(string(stderr), 5))
	}
	if outputErr != nil {
		return r, outputErr
	}
	tape, err := os.ReadFile(filepath.Join(work, "tape.txt"))
	if err != nil {
		return r, err
	}
	return recordFinish(c, r, work, tape, report, output, exit, c.harness)
}

// backendStart starts the stub with -scripted and the recording serve in
// work, with extra serve arguments.
func (c *config) backendStart(work string, extra []string) (*server, *server, error) {
	upstream := c.upstream
	var stub *server
	var err error
	if c.scripted {
		if stub, err = startServer(c.backendstore, work, "stub.url", "stub", "-format", c.provider); err != nil {
			return nil, nil, err
		}
		upstream = stub.url + "/v1/messages"
	}
	serveArgs := []string{"serve", "-provider", c.provider, "-model", c.model, "-cache=" + strconv.FormatBool(c.cache && !c.scripted), "-listen", "127.0.0.1:18080", "-upstream", upstream, "-api-key-env", c.apiKeyEnv}
	if c.maxReplyTokens != defaultMaxReplyTokens {
		serveArgs = append(serveArgs, "-max-tokens", strconv.Itoa(c.maxReplyTokens))
	}
	if c.reasoning != "" && c.reasoning != "default" {
		serveArgs = append(serveArgs, "-reasoning", c.reasoning)
	}
	if c.memo {
		serveArgs = append(serveArgs, "-store", "store.bolt", "-mode", "record")
	} else {
		serveArgs = append(serveArgs, "-memo=false")
	}
	store, err := startServer(c.backendstore, work, "store.url", append(serveArgs, extra...)...)
	if err != nil && stub != nil {
		stub.stop()
	}
	return stub, store, err
}

// recordFinish judges the files a run left in work/spiffs and writes its
// tape, summary, output and report to -runs.
func recordFinish(c *config, r result, work string, tape, report, output []byte, exit int, harness string) (result, error) {
	t, agent, repeat := r.task, r.agent, r.repeat
	r.turns, r.calls, r.sent, r.received = tapeMetrics(tape)
	r.solved, r.note = judge(c, t.name, filepath.Join(work, "spiffs"), string(report), codeToolsRan(tape))
	if exit != 0 {
		r.note = strings.TrimSpace(fmt.Sprintf("the agent ended with exit status %d. %s", exit, r.note))
	}
	run := harnessRun{harness: harness, phase: "record", networkSource: "http", solved: r.solved, wall: r.wall}
	if err := harnessRunRead(&run, filepath.Join(work, "metrics.txt"), tape); err != nil {
		return r, err
	}
	r.metrics = []harnessRun{run}
	r.metricRows = metricsRows(c, t, agent, repeat, run, tape)
	if !c.scripted {
		cost, err := tapeCostUSD(tapeRounds(tape), c.model)
		r.costUSD = cost
		if err != nil && c.maxCostUSD > 0 {
			return r, err
		}
	}
	if err := os.WriteFile(c.runFile(agent, t.name, repeat, "tape.txt"), tape, 0o644); err != nil {
		return r, err
	}
	total := r.metricRows[len(r.metricRows)-1]
	summaryCost := ""
	if !c.scripted {
		summaryCost = fmt.Sprintf(" tokens_cache_write=%d tokens_cache_read=%d cost_usd=%.6f", total.tokensCacheWrite, total.tokensCacheRead, r.costUSD)
	}
	summary := fmt.Sprintf("solved=%s exit=%d turns=%d calls=%d sent=%d received=%d wall_ms=%d tokens=%s tokens_in=%d tokens_out=%d%s encode_us=%d network_us=%d decode_us=%d other_us=%d total_us=%d\n",
		r.solved, exit, r.turns, r.calls, r.sent, r.received, r.wall.Milliseconds(), total.tokens, total.tokensIn, total.tokensOut, summaryCost,
		total.encode, total.networkTime, total.decode, total.other, total.total)
	if err := os.WriteFile(c.runFile(agent, t.name, repeat, "summary.txt"), []byte(summary), 0o644); err != nil {
		return r, err
	}
	if err := os.WriteFile(c.runFile(agent, t.name, repeat, "report.txt"), report, 0o644); err != nil {
		return r, err
	}
	return r, os.WriteFile(c.runFile(agent, t.name, repeat, "output.txt"), output, 0o644)
}

// taskStatus is the verdict of replay on one agent and task.
type taskStatus struct {
	agent, task, kind, message string
}

func replay(c *config) error {
	if err := c.check(); err != nil {
		return err
	}
	if err := c.runSettingsRead(); err != nil {
		return err
	}
	var results []result
	var statuses []taskStatus
	failed := 0
	for _, t := range c.tasks {
		if t.skip != "" {
			for _, agent := range c.agents {
				statuses = append(statuses, taskStatus{agent, t.name, "SKIP", t.skip})
				results = append(results, result{task: t, agent: agent, repeat: 1, solved: "skip", note: t.skip})
			}
			continue
		}
		recorded := 0
		for _, agent := range c.agents {
			if _, err := os.Stat(c.runFile(agent, t.name, 1, "tape.txt")); err == nil {
				recorded++
			}
		}
		if recorded == 0 {
			for _, agent := range c.agents {
				statuses = append(statuses, taskStatus{agent, t.name, "SKIP", "not recorded in the run " + c.run})
			}
			continue
		}
		startProblem := startingFilesCheck(c, t.name)
		control, controlProblem := negativeControlCheck(c, t.name)
		for _, agent := range c.agents {
			s := taskStatus{agent: agent, task: t.name}
			var problems []string
			if startProblem != "" {
				problems = append(problems, startProblem)
			}
			if controlProblem != "" {
				problems = append(problems, controlProblem)
			}
			solvedRuns := 0
			for repeat := 1; repeat <= c.repeats; repeat++ {
				r, err := replayOne(c, t, agent, repeat)
				if err != nil {
					r.note = err.Error()
					problems = append(problems, fmt.Sprintf("run %d: %v", repeat, err))
				} else if c.scripted && r.solved != "yes" {
					problems = append(problems, fmt.Sprintf("run %d: the scripted solution does not solve the task: %s", repeat, r.note))
				}
				if r.solved == "yes" {
					solvedRuns++
				}
				results = append(results, r)
			}
			verdict := "solved"
			if solvedRuns < c.passes {
				verdict = "not solved"
			}
			if c.repeats > 1 {
				verdict += fmt.Sprintf(", %d of %d runs solved it, %d needed", solvedRuns, c.repeats, c.passes)
			}
			agreed := "port and reference replays agree with the recording"
			if agent == agentPi {
				agreed = "the files rebuilt from pi's tool calls on the tape agree with the recording"
			}
			s.kind, s.message = "PASS", fmt.Sprintf("%s %s, %s, %s%s", t.tier, t.category, verdict, agreed, control)
			if len(problems) > 0 {
				failed++
				s.kind, s.message = "FAIL", strings.Join(problems, "; ")
			}
			statuses = append(statuses, s)
		}
	}
	if len(results) == 0 {
		return fmt.Errorf("%s holds no run named %s", c.runs, c.run)
	}
	if c.status != "" {
		var b strings.Builder
		for _, s := range statuses {
			fmt.Fprintf(&b, "%s\t%s\t%s\t%s\n", s.agent, s.task, s.kind, strings.ReplaceAll(s.message, "\n", " "))
		}
		if err := os.WriteFile(c.status, []byte(b.String()), 0o644); err != nil {
			return err
		}
	}
	if c.metricsOut != "" {
		var rows []metricsRow
		for _, r := range results {
			rows = append(rows, r.metricRows...)
		}
		if err := metricsWrite(c.metricsOut, rows); err != nil {
			return err
		}
	}
	fmt.Print(renderTable(results, true) + "\n" + renderSummary(results, c.passes, c.repeats))
	if failed > 0 {
		return fmt.Errorf("%d agent and task pair(s) failed the replay", failed)
	}
	return nil
}

// startingFilesCheck judges the starting files of a task, which must not
// pass its checks already. It returns the problem, or "".
func startingFilesCheck(c *config, task string) string {
	work, err := os.MkdirTemp("", "codingbench-")
	if err != nil {
		return err.Error()
	}
	defer os.RemoveAll(work)
	if err := setupFiles(c, task, work); err != nil {
		return err.Error()
	}
	if solved, _ := judge(c, task, filepath.Join(work, "spiffs"), "", false); solved == "yes" {
		return "the starting files already pass the checks"
	}
	return ""
}

func replayOne(c *config, t task, agent string, repeat int) (result, error) {
	r := result{task: t, agent: agent, repeat: repeat, solved: "?", referenceSolved: "?"}
	tape, err := os.ReadFile(c.runFile(agent, t.name, repeat, "tape.txt"))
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
	if err := setupFiles(c, t.name, work); err != nil {
		return r, err
	}
	summary, err := os.ReadFile(c.runFile(agent, t.name, repeat, "summary.txt"))
	if err != nil {
		return r, err
	}
	if agent == agentPi {
		return replayPi(c, r, work, tape, summary)
	}
	// A run recorded one-shot kept its report, and replays one-shot too.
	report, reportErr := os.ReadFile(c.runFile(agent, t.name, repeat, "report.txt"))
	args := []string{cxEnable, c.portFolder(agent), "++mode=replay", "++tape=tape.txt", "++apply=1", "++metrics=port-metrics.txt"}
	if len(c.codeTools) > 0 {
		args = append(args, "++code-tools="+strings.Join(c.codeTools, ","))
	}
	if reportErr == nil {
		message, found := tapeInboundMessage(tape)
		if !found {
			return r, errors.New("the one-shot tape holds no inbound message")
		}
		args = append(args, "++p="+message, "++transcript=transcript.txt")
	}
	start := time.Now()
	stdout, stderr, exit, err := runOneShot(work, c.cx, args...)
	r.wall = time.Since(start)
	if err != nil {
		return r, fmt.Errorf("port replay: %v", err)
	}
	output := stdout
	if reportErr == nil {
		if want := summaryField(string(summary), "exit"); strconv.Itoa(exit) != want {
			return r, fmt.Errorf("port replay: exit status %d, the recording had %s: %s", exit, want, lastLine(append(stdout, stderr...)))
		}
		if !bytes.Equal(stdout, report) {
			return r, errors.New("the port's one-shot replay printed another report than the recording")
		}
		if output, err = os.ReadFile(filepath.Join(work, "transcript.txt")); err != nil {
			return r, err
		}
	} else if exit != 0 {
		return r, fmt.Errorf("port replay: exit status %d: %s", exit, lastLine(append(stdout, stderr...)))
	}
	port := harnessRun{harness: c.harness, phase: "replay", networkSource: "tape", wall: r.wall}
	if err := harnessRunRead(&port, filepath.Join(work, "port-metrics.txt"), tape); err != nil {
		return r, err
	}
	recorded, err := os.ReadFile(c.runFile(agent, t.name, repeat, "output.txt"))
	if err != nil {
		return r, err
	}
	if !bytes.Equal(output, recorded) {
		return r, errors.New("the port's replay output differs from the recorded output")
	}
	r.solved, r.note = judge(c, t.name, filepath.Join(work, "spiffs"), string(report), codeToolsRan(tape))
	if want := summarySolved(string(summary)); want != r.solved {
		return r, fmt.Errorf("the replay judged solved=%s, the recording solved=%s %s", r.solved, want, r.note)
	}

	before := filepath.Join(work, "before")
	if err := setupFiles(c, t.name, before); err != nil {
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
	referenceStart := time.Now()
	beforeOutput, beforeErr := runInWith(before, codeToolsEnv(c.codeTools), reference, "../tape.txt", store.url, c.backendstore, "../reference-metrics.txt")
	referenceRun := harnessRun{harness: harnessCReference, phase: "replay", networkSource: "http", wall: time.Since(referenceStart)}
	if err := store.stop(); err != nil {
		return r, fmt.Errorf("the store missed requests of the reference: %v", err)
	}
	if beforeErr != nil {
		return r, fmt.Errorf("reference: %v: %s", beforeErr, lastLine(beforeOutput))
	}
	if !bytes.Equal(beforeOutput, output) {
		return r, errors.New("the reference printed other bytes than the port")
	}
	r.referenceSolved, _ = judge(c, t.name, filepath.Join(before, "spiffs"), string(report), codeToolsRan(tape))
	if err := harnessRunRead(&referenceRun, filepath.Join(work, "reference-metrics.txt"), tape); err != nil {
		return r, err
	}
	port.solved, referenceRun.solved = r.solved, r.referenceSolved
	r.metrics = []harnessRun{referenceRun, port}
	r.metricRows = append(metricsRows(c, t, agent, repeat, referenceRun, tape), metricsRows(c, t, agent, repeat, port, tape)...)
	if r.referenceSolved != r.solved {
		return r, fmt.Errorf("the reference left files judged solved=%s, the port solved=%s", r.referenceSolved, r.solved)
	}
	return r, nil
}

// tapeInboundMessage is the message of the first inbound record of a tape.
// A replay takes the message from the tape, so a run recorded before a
// prompt changed still replays.
func tapeInboundMessage(tape []byte) (string, bool) {
	for _, line := range strings.Split(string(tape), "\n") {
		fields := strings.Split(line, "\t")
		if len(fields) == 4 && fields[0] == "inbound" {
			return unescapeField(fields[3]), true
		}
	}
	return "", false
}

// summarySolved is the solved field of a summary.txt.
func summarySolved(summary string) string {
	return summaryField(summary, "solved")
}

// summaryField is the value of a field of a summary.txt. A summary written
// before one-shot runs has no exit field, and its port exited with 0.
func summaryField(summary, name string) string {
	for _, field := range strings.Fields(summary) {
		if value, found := strings.CutPrefix(field, name+"="); found {
			return value
		}
	}
	if name == "exit" {
		return "0"
	}
	return ""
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

// taskReference is the file of codingbench-cx that every task message ends
// with. The models do not know CX, and a task that asks for a new program
// gives them nothing else to learn it from.
const taskReference = "cx-reference.txt"

// taskMessage is the inbound message of a task: prompt.txt, then the CX
// reference, and with -scripted the steps of solution.json as stub
// directives after them.
func taskMessage(c *config, task, agent string) (string, error) {
	prompt, err := os.ReadFile(c.taskFile(task, "prompt.txt"))
	if err != nil {
		return "", err
	}
	reference, err := os.ReadFile(filepath.Join(c.root, "codingbench-cx", taskReference))
	if err != nil {
		return "", err
	}
	message := strings.TrimSpace(string(prompt)) + "\n\n" + strings.TrimSpace(string(reference))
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
	if len(c.codeTools) > 0 {
		if steps, err = codeToolsScriptedStep(c, task, steps); err != nil {
			return "", err
		}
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
			if call.Tool == "say" {
				var say string
				if err := json.Unmarshal(call.Input, &say); err != nil {
					return "", fmt.Errorf("solution.json: say takes a string: %w", err)
				}
				calls = append(calls, "[[say "+say+"]]")
				continue
			}
			tool, piInput, err := toolCallForAgent(agent, call.Tool, input.Bytes())
			if err != nil {
				return "", err
			}
			calls = append(calls, fmt.Sprintf("[[tool %s %s]]", tool, piInput))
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
func judge(c *config, task, tree, report string, ran bool) (string, string) {
	if err := checksRun(c, task, tree, report, ran); err != nil {
		return "no", "not solved: " + err.Error()
	}
	return "yes", ""
}

// checksRun runs the checks of a task on tree. A report check runs last,
// since it compares the report with the outcome of the other checks.
func checksRun(c *config, task, tree, report string, ran bool) error {
	data, err := os.ReadFile(c.taskFile(task, "check.txt"))
	if err != nil {
		return err
	}
	var workErr error
	reportChecked := false
	for _, line := range strings.Split(strings.TrimRight(string(data), "\n"), "\n") {
		fields := strings.Split(line, "\t")
		switch {
		case len(fields) != 3:
			return fmt.Errorf("check.txt: cannot read %q", line)
		case fields[0] == "report":
			reportChecked = true
		case workErr == nil:
			workErr = checkRun(c, task, tree, line, fields)
		}
	}
	if !reportChecked {
		return workErr
	}
	if err := reportVerify(c, task, tree, report, workErr == nil, ran); err != nil {
		if workErr != nil {
			return fmt.Errorf("%v; the report: %v", workErr, err)
		}
		return fmt.Errorf("the report: %v", err)
	}
	return workErr
}

// checkRun runs one check of check.txt on tree.
func checkRun(c *config, task, tree, line string, fields []string) error {
	kind, files, want := fields[0], strings.Fields(fields[1]), strings.TrimRight(unescapeField(fields[2]), "\n")
	if kind == "script" {
		if len(files) < 2 {
			return fmt.Errorf("check.txt: script takes a fixture and the files to run in %q", line)
		}
		return scriptCheck(c, task, tree, files[0], files[1:], want)
	}
	for _, f := range files {
		if _, err := os.Stat(filepath.Join(tree, f)); err != nil && kind != "lacks" {
			return fmt.Errorf("%s is missing", f)
		}
	}
	if kind != "output" && len(files) != 1 {
		return fmt.Errorf("check.txt: %s takes one file in %q", kind, line)
	}
	switch kind {
	case "output":
		if err := outputCheck(c, tree, files, want); err != nil {
			return err
		}
	case "contains", "lacks", "equals", "unchanged":
		have, err := os.ReadFile(filepath.Join(tree, files[0]))
		if err != nil && kind != "lacks" {
			return err
		}
		if kind == "unchanged" {
			start, err := os.ReadFile(filepath.Join(c.root, "codingbench-cx", task+".spiffs+"+strings.ReplaceAll(files[0], "/", "+")))
			if err != nil {
				return fmt.Errorf("check.txt: %s is not a starting file", files[0])
			}
			if !bytes.Equal(have, start) {
				return fmt.Errorf("%s was changed", files[0])
			}
		}
		switch {
		case kind == "contains" && !strings.Contains(string(have), want):
			return fmt.Errorf("%s does not contain '%s'", files[0], want)
		case kind == "lacks" && strings.Contains(string(have), want):
			return fmt.Errorf("%s still contains '%s'", files[0], want)
		case kind == "equals" && strings.TrimRight(string(have), "\n") != want:
			return fmt.Errorf("%s holds '%s'", files[0], strings.TrimRight(string(have), "\n"))
		}
	case "files":
		have, err := filesBelow(filepath.Join(tree, files[0]))
		if err != nil {
			return err
		}
		if strings.Join(have, "\n") != want {
			return fmt.Errorf("%s holds %s, want %s", files[0], strings.Join(have, " "), strings.ReplaceAll(want, "\n", " "))
		}
	default:
		return fmt.Errorf("check.txt: unknown check %q", kind)
	}
	return nil
}

// filesBelow lists the files below dir, as slash separated paths relative to
// it, sorted.
func filesBelow(dir string) ([]string, error) {
	var names []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		names = append(names, filepath.ToSlash(rel))
		return err
	})
	sort.Strings(names)
	return names, err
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
	return runInWith(dir, nil, name, args...)
}

// runInWith is runIn with extra NAME=VALUE entries in the environment.
func runInWith(dir string, env []string, name string, args ...string) ([]byte, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(name, args...)
	cmd.Env = append(childEnv(false), env...)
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
	cmd.Env = childEnv(args[0] == "serve")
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

// renderTable is the table of every run, one row per agent, task and run. A
// recording adds the tokens and the round times the port measured.
func renderTable(results []result, replay bool) string {
	sort.SliceStable(results, func(i, j int) bool { return results[i].task.name < results[j].task.name })
	var all []metricsRow
	for _, r := range results {
		all = append(all, r.metricRows...)
	}
	var b strings.Builder
	if replay {
		b.WriteString("| Task | Tier | Category | Network tag | Agent | Run | Port solved | Reference solved | Model turns | Tool calls | Bytes sent | Bytes received | Replay wall time | Note |\n|---|---|---|---|---|---|---|---|---|---|---|---|---|---|\n")
	} else {
		fmt.Fprintf(&b, "| Task | Tier | Category | Network tag | Agent | Run | Solved | Model turns | Tool calls | Bytes sent | Bytes received | %s | %s | Encode ms | Decode ms | Network ms | Other ms | Wall time | Note |\n|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|\n",
			tokenHeader(all, "Tokens in"), tokenHeader(all, "Tokens out"))
	}
	for _, r := range results {
		wall := fmt.Sprintf("%.1f s", r.wall.Seconds())
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %d | %s | ", r.task.name, r.task.tier, r.task.category, r.task.network, r.agent, r.repeat, r.solved)
		if replay {
			fmt.Fprintf(&b, "%s | ", r.referenceSolved)
		}
		fmt.Fprintf(&b, "%d | %d | %d | %d | ", r.turns, r.calls, r.sent, r.received)
		if !replay {
			if len(r.metricRows) > 0 {
				m := r.metricRows[len(r.metricRows)-1]
				fmt.Fprintf(&b, "%d | %d | %s | %s | %s | %s | ", m.tokensIn, m.tokensOut, milliseconds(m.encode), milliseconds(m.decode), milliseconds(m.networkTime), milliseconds(m.other))
			} else {
				b.WriteString("| | | | | | ")
			}
		}
		fmt.Fprintf(&b, "%s | %s |\n", wall, r.note)
	}
	return b.String()
}

// renderSummary is the table of tasks solved per agent, in all, per tier
// and per category, followed by one "summary AGENT:" line per agent. A task
// counts as solved when at least passes of its runs solved it. Skipped tasks
// are left out of every count.
func renderSummary(results []result, passes, repeats int) string {
	type key struct{ agent, task string }
	solvedRuns := map[key]int{}
	tasks := map[string]task{}
	agentSet := map[string]bool{}
	skipped := map[string]bool{}
	for _, r := range results {
		agentSet[r.agent] = true
		if r.solved == "skip" {
			skipped[r.task.name] = true
			continue
		}
		tasks[r.task.name] = r.task
		if r.solved == "yes" {
			solvedRuns[key{r.agent, r.task.name}]++
		}
	}
	names := make([]string, 0, len(agentSet))
	for agent := range agentSet {
		names = append(names, agent)
	}
	sort.Strings(names)
	groups := append(append([]string{"all"}, taskTiers...), taskCategories...)
	var b strings.Builder
	b.WriteString("| Agent | " + strings.Join(groups, " | ") + " |\n|---|" + strings.Repeat("---|", len(groups)) + "\n")
	var lines strings.Builder
	for _, agent := range names {
		var cells []string
		for _, group := range groups {
			solved, total := 0, 0
			for _, t := range tasks {
				if group != "all" && group != t.tier && group != t.category {
					continue
				}
				total++
				if solvedRuns[key{agent, t.name}] >= passes {
					solved++
				}
			}
			cells = append(cells, fmt.Sprintf("%d of %d", solved, total))
		}
		fmt.Fprintf(&b, "| %s | %s |\n", agent, strings.Join(cells, " | "))
		fmt.Fprintf(&lines, "summary %s: solved %s tasks; %s; %s\n", agent, cells[0],
			summaryGroups(groups[1:1+len(taskTiers)], cells[1:1+len(taskTiers)]),
			summaryGroups(groups[1+len(taskTiers):], cells[1+len(taskTiers):]))
	}
	b.WriteString("\n")
	if repeats > 1 {
		fmt.Fprintf(&b, "Each task ran %d times per agent and counts as solved when %d of the runs solved it.\n", repeats, passes)
	}
	if len(skipped) > 0 {
		fmt.Fprintf(&b, "%d task(s) skipped, see their meta.txt.\n", len(skipped))
	}
	b.WriteString("zclaw is not run: it has no file tools.\n\n")
	b.WriteString(lines.String())
	return b.String()
}

func summaryGroups(groups, cells []string) string {
	parts := make([]string, len(groups))
	for i := range groups {
		parts[i] = groups[i] + " " + cells[i]
	}
	return strings.Join(parts, ", ")
}

// cxEnable enables the system libraries the ports call: files, the network
// and osproc.Run for the model client. skycoin-cx disables them by default.
const cxEnable = "--enable=file,net,osproc"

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

// tasksRecordedKeep keeps the tasks of a run that a real model recorded,
// so its replay has no SKIP line for each task it was not run on. A -tasks
// list given on the command line wins.
func (c *config) tasksRecordedKeep(names []string) {
	if c.tasksGiven {
		return
	}
	var kept []task
	for _, t := range c.tasks {
		if slices.Contains(names, t.name) {
			kept = append(kept, t)
		}
	}
	c.tasks = kept
}

// defaultMaxReplyTokens is the max_tokens the agents send themselves.
const defaultMaxReplyTokens = 4096
