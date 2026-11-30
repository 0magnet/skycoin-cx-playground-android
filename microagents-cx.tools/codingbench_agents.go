package main

// codingbench -mode agents -run NAME compares the agents of one recorded
// run, which all used the same model: tasks solved per category and tier,
// model rounds, tokens from the usage of the replies, time and cost. It
// reads NAME.metrics.tsv and NAME.run.txt, and writes NAME.agents.md and one
// PNG chart per measure, NAME.agents-MEASURE.png (SVG made here, turned into
// PNG by rsvg-convert).

import (
	"errors"
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

// agentColors are the categorical slots 1 to 3 of the dataviz palette,
// checked with its validator (all checks pass; the third needs the direct
// value labels every bar has).
var agentColors = map[string]string{"femtoclaw": "#2a78d6", "mimiclaw": "#eb6834", agentPi: "#1baf7a"}

// agentRun is one recorded run of an agent on a task.
type agentRun struct {
	task                                   task
	solved                                 bool
	rounds, calls                          int
	tokensIn, tokensOut, cacheRead, cacheW int
	wallSeconds, costUSD                   float64
}

func compareAgents(c *config) error {
	if c.run == "" || strings.ContainsAny(c.run, "./") {
		return errors.New("-run NAME without a dot or slash is required")
	}
	if c.runs == "" {
		c.runs = filepath.Join(c.root, "codingbench-cx.test")
	}
	if err := c.runSettingsRead(); err != nil {
		return err
	}
	rows, err := metricsRead(filepath.Join(c.runs, c.run+".metrics.tsv"))
	if err != nil {
		return err
	}
	type runKey struct {
		agent, task string
		repeat      int
	}
	runs := map[runKey]*agentRun{}
	var keys []runKey
	model := ""
	for _, r := range rows {
		if r.phase != "record" {
			continue
		}
		k := runKey{r.agent, r.task, r.repeat}
		ar := runs[k]
		if ar == nil {
			ar = &agentRun{task: task{name: r.task, tier: r.tier, category: r.category}}
			runs[k] = ar
			keys = append(keys, k)
		}
		if r.round != "total" {
			ar.rounds++
			continue
		}
		model = r.model
		ar.solved = r.solved == "yes"
		ar.calls, ar.tokensIn, ar.tokensOut, ar.cacheRead, ar.cacheW = r.calls, r.tokensIn, r.tokensOut, r.tokensCacheRead, r.tokensCacheWrite
		ar.wallSeconds = float64(r.wall) / 1e6
		round := tapeRound{usage: true, model: r.model, tokensIn: r.tokensIn, tokensOut: r.tokensOut, tokensCacheRead: r.tokensCacheRead, tokensCacheWrite: r.tokensCacheWrite}
		if r.tokens == "reply" {
			ar.costUSD, _ = tapeCostUSD([]tapeRound{round}, r.model)
		}
	}
	agents := []string{}
	for _, a := range c.agents {
		if a != "" {
			agents = append(agents, a)
		}
	}
	if err := agentsHaveColors(agents); err != nil {
		return err
	}
	byAgent := map[string][]*agentRun{}
	tasksOf := map[string]map[string]bool{}
	for _, k := range keys {
		byAgent[k.agent] = append(byAgent[k.agent], runs[k])
		if tasksOf[k.agent] == nil {
			tasksOf[k.agent] = map[string]bool{}
		}
		tasksOf[k.agent][k.task] = true
	}
	// Only tasks every agent ran are compared, so a cost stop or a skip
	// leaves no agent with an easier set.
	common := map[string]task{}
	for _, k := range keys {
		all := true
		for _, a := range agents {
			all = all && tasksOf[a][k.task]
		}
		if all {
			common[k.task] = runs[k].task
		}
	}
	if len(common) == 0 {
		return fmt.Errorf("%s: no task was recorded for every agent of %s", c.run, strings.Join(agents, ", "))
	}
	for _, a := range agents {
		kept := byAgent[a][:0]
		for _, ar := range byAgent[a] {
			if _, found := common[ar.task.name]; found {
				kept = append(kept, ar)
			}
		}
		byAgent[a] = kept
	}
	groups := append(append([]string{"all"}, taskTiers...), taskCategories...)
	solved := func(agent, group string) (int, int) {
		passes := map[string]int{}
		for _, ar := range byAgent[agent] {
			if ar.solved {
				passes[ar.task.name]++
			}
		}
		k, n := 0, 0
		for name, t := range common {
			if group != "all" && group != t.tier && group != t.category {
				continue
			}
			n++
			if passes[name] >= c.passes {
				k++
			}
		}
		return k, n
	}

	var md strings.Builder
	fmt.Fprintf(&md, "# Agent harnesses on one model, run %s\n\n", c.run)
	measured := "All numbers are measured: tokens come from the usage of the replies on the tapes, time is the wall time of each run, and cost is priced from those tokens."
	if model == "scripted-stub" {
		model = "scripted-stub (harness check, scripted answers)"
		measured = "This is a harness check with scripted answers, not a model result. Its token counts are the stub's estimates, ceil(bytes / 4), and it costs nothing. Rounds and time are measured."
	}
	fmt.Fprintf(&md, "Model: %s. Every agent ran each of the %d tasks %d times, one-shot, and a task counts as solved when %d of its runs solved it. pi is the external CLI agent harness (pi --mode json -p), femtoclaw and mimiclaw are the CX ports run with ++p. %s\n\n",
		model, len(common), c.repeats, c.passes, measured)
	md.WriteString("## Tasks solved\n\n| Agent | " + strings.Join(groups, " | ") + " |\n|---|" + strings.Repeat("---|", len(groups)) + "\n")
	for _, a := range agents {
		var cells []string
		for _, g := range groups {
			k, n := solved(a, g)
			if n > 0 {
				cells = append(cells, fmt.Sprintf("%d of %d", k, n))
			} else {
				cells = append(cells, "-")
			}
		}
		fmt.Fprintf(&md, "| %s | %s |\n", a, strings.Join(cells, " | "))
	}
	md.WriteString("\n## Per run\n\nMeans over every run, medians and 90th percentiles in brackets. Input tokens are the uncached input.\n\n")
	md.WriteString("| Agent | Runs | Runs solved | Model rounds, mean (median) | Tool calls, mean | Input tokens, mean | Cache read, mean | Cache write, mean | Output tokens, mean | Wall time s, median (p90) | Cost, all runs |\n|---|---|---|---|---|---|---|---|---|---|---|\n")
	for _, a := range agents {
		rs := byAgent[a]
		mean := func(f func(*agentRun) float64) float64 {
			total := 0.0
			for _, ar := range rs {
				total += f(ar)
			}
			return total / float64(len(rs))
		}
		values := func(f func(*agentRun) float64) []float64 {
			var v []float64
			for _, ar := range rs {
				v = append(v, f(ar))
			}
			sort.Float64s(v)
			return v
		}
		solvedRuns, cost := 0, 0.0
		for _, ar := range rs {
			if ar.solved {
				solvedRuns++
			}
			cost += ar.costUSD
		}
		rounds := values(func(ar *agentRun) float64 { return float64(ar.rounds) })
		walls := values(func(ar *agentRun) float64 { return ar.wallSeconds })
		fmt.Fprintf(&md, "| %s | %d | %d | %.2f (%.0f) | %.2f | %.0f | %.0f | %.0f | %.0f | %.1f (%.1f) | $%.4f |\n", a, len(rs), solvedRuns,
			mean(func(ar *agentRun) float64 { return float64(ar.rounds) }), comparePercentile(rounds, 50),
			mean(func(ar *agentRun) float64 { return float64(ar.calls) }),
			mean(func(ar *agentRun) float64 { return float64(ar.tokensIn) }),
			mean(func(ar *agentRun) float64 { return float64(ar.cacheRead) }),
			mean(func(ar *agentRun) float64 { return float64(ar.cacheW) }),
			mean(func(ar *agentRun) float64 { return float64(ar.tokensOut) }),
			comparePercentile(walls, 50), comparePercentile(walls, 90), cost)
	}

	categoryGroups := append([]string{"all"}, taskCategories...)
	var charts []agentChart
	passRate := func(title, file string, gs []string) agentChart {
		ch := agentChart{title: title, file: file, unit: "%", maximum: 100}
		for _, g := range gs {
			cg := agentChartGroup{label: g}
			for _, a := range agents {
				k, n := solved(a, g)
				if n == 0 {
					continue
				}
				cg.values = append(cg.values, 100*float64(k)/float64(n))
				cg.labels = append(cg.labels, fmt.Sprintf("%d of %d", k, n))
			}
			if len(cg.values) == len(agents) {
				ch.groups = append(ch.groups, cg)
			}
		}
		return ch
	}
	charts = append(charts,
		passRate("Tasks solved by category, "+model, "pass-rate-category", categoryGroups),
		passRate("Tasks solved by tier, "+model, "pass-rate-tier", append([]string{"all"}, taskTiers...)))
	perCategory := func(title, file, unit string, f func([]*agentRun) float64, format string) agentChart {
		ch := agentChart{title: title, file: file, unit: unit}
		for _, g := range categoryGroups {
			cg := agentChartGroup{label: g}
			for _, a := range agents {
				var in []*agentRun
				for _, ar := range byAgent[a] {
					if g == "all" || ar.task.category == g {
						in = append(in, ar)
					}
				}
				if len(in) == 0 {
					continue
				}
				v := f(in)
				cg.values = append(cg.values, v)
				cg.labels = append(cg.labels, fmt.Sprintf(format, v))
			}
			if len(cg.values) == len(agents) {
				ch.groups = append(ch.groups, cg)
			}
		}
		return ch
	}
	meanOf := func(f func(*agentRun) float64) func([]*agentRun) float64 {
		return func(rs []*agentRun) float64 {
			total := 0.0
			for _, ar := range rs {
				total += f(ar)
			}
			return total / float64(len(rs))
		}
	}
	medianWall := func(rs []*agentRun) float64 {
		var v []float64
		for _, ar := range rs {
			v = append(v, ar.wallSeconds)
		}
		sort.Float64s(v)
		return comparePercentile(v, 50)
	}
	charts = append(charts,
		perCategory("Model rounds per run, mean, "+model, "rounds", "", meanOf(func(ar *agentRun) float64 { return float64(ar.rounds) }), "%.1f"),
		perCategory("Tokens per run, mean, "+model, "tokens", "", meanOf(func(ar *agentRun) float64 {
			return float64(ar.tokensIn + ar.tokensOut + ar.cacheRead + ar.cacheW)
		}), "%.0f"),
		perCategory("Wall time per run, median, "+model, "time", "s", medianWall, "%.1f"))

	md.WriteString("\n## Charts\n\n")
	for _, ch := range charts {
		svgPath := filepath.Join(c.runs, c.run+".agents-"+ch.file+".svg")
		pngPath := filepath.Join(c.runs, c.run+".agents-"+ch.file+".png")
		if err := os.WriteFile(svgPath, []byte(ch.svg(agents)), 0o644); err != nil {
			return err
		}
		convert := exec.Command("rsvg-convert", "-w", "1100", "-b", "#fcfcfb", "-o", pngPath, svgPath)
		convert.Env = childEnv(false)
		if out, err := convert.CombinedOutput(); err != nil {
			return fmt.Errorf("rsvg-convert: %v: %s", err, out)
		}
		if err := os.Remove(svgPath); err != nil {
			return err
		}
		fmt.Fprintf(&md, "![%s](%s)\n\n", ch.title, filepath.Base(pngPath))
	}
	return os.WriteFile(filepath.Join(c.runs, c.run+".agents.md"), []byte(md.String()), 0o644)
}

type agentChartGroup struct {
	label  string
	values []float64
	labels []string
}

// agentChart is a horizontal grouped bar chart, one group per category and
// one bar per agent, each bar labeled with its value.
type agentChart struct {
	title, file, unit string
	maximum           float64
	groups            []agentChartGroup
}

func (ch agentChart) svg(agents []string) string {
	const width, labelWidth, valueWidth, barHeight, barGap, groupGap, top = 1100, 210, 110, 22, 2, 18, 104
	maximum := ch.maximum
	for _, g := range ch.groups {
		for _, v := range g.values {
			maximum = max(maximum, v)
		}
	}
	if maximum == 0 {
		maximum = 1
	}
	groupHeight := len(agents)*(barHeight+barGap) - barGap
	height := top + len(ch.groups)*(groupHeight+groupGap) + 20
	plot := float64(width - labelWidth - valueWidth - 20)
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" font-family="DejaVu Sans, sans-serif">`, width, height, width, height)
	fmt.Fprintf(&b, `<rect width="%d" height="%d" fill="#fcfcfb"/>`, width, height)
	fmt.Fprintf(&b, `<text x="20" y="38" font-size="24" font-weight="bold" fill="#0b0b0b">%s</text>`, html.EscapeString(ch.title))
	x := 20.0
	for _, a := range agents {
		fmt.Fprintf(&b, `<rect x="%.0f" y="58" width="18" height="18" rx="3" fill="%s"/><text x="%.0f" y="73" font-size="18" fill="#52514e">%s</text>`, x, agentColors[a], x+26, html.EscapeString(a))
		x += 26 + float64(len(a))*11 + 34
	}
	y := top
	for _, g := range ch.groups {
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-size="18" fill="#0b0b0b" text-anchor="end">%s</text>`, labelWidth-12, y+groupHeight/2+6, html.EscapeString(g.label))
		for i, v := range g.values {
			by := y + i*(barHeight+barGap)
			w := plot * v / maximum
			if v > 0 && w < 4 {
				w = 4
			}
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%.1f" height="%d" rx="4" fill="%s"/>`, labelWidth, by, w, barHeight, agentColors[agents[i]])
			fmt.Fprintf(&b, `<text x="%.1f" y="%d" font-size="16" fill="#52514e">%s</text>`, float64(labelWidth)+w+8, by+barHeight-5, html.EscapeString(g.labels[i]+ch.unitSuffix()))
		}
		fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#d6d5d0" stroke-width="1"/>`, labelWidth, y-4, labelWidth, y+groupHeight+4)
		y += groupHeight + groupGap
	}
	b.WriteString("</svg>\n")
	return b.String()
}

func (ch agentChart) unitSuffix() string {
	if ch.unit == "s" {
		return " s"
	}
	return ""
}

// agentsHaveColors checks that every agent of a comparison has a color.
func agentsHaveColors(agents []string) error {
	for _, a := range agents {
		if _, found := agentColors[a]; !found {
			return fmt.Errorf("agent %s has no chart color", a)
		}
	}
	if len(agents) > len(agentColors) || slices.Contains(agents, "") {
		return errors.New("the agents of the run cannot be charted")
	}
	return nil
}
