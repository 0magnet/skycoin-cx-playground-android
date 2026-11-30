package main

// The charts of a coding benchmark run, one HTML page of inline SVG
// sections that codingbench -mode report writes to NAME.chart.html. A
// section alone is shown when the page is opened with #ID, which is how
// each section is rendered to its own PNG.

import (
	"fmt"
	"html"
	"sort"
	"strconv"
	"strings"
)

const (
	chartWidth      = 1400
	chartLabelWidth = 250
	chartRowHeight  = 16
)

// chartSection is one section of the page and the height it needs.
type chartSection struct {
	id, title, note, body string
	height                int
}

// chartTimePart is one part of a stacked time bar.
type chartTimePart struct {
	name, color string
	value       func(metricsRow) int64
}

var chartTimeParts = []chartTimePart{
	{"encode", "var(--series-1)", func(r metricsRow) int64 { return r.encode }},
	{"decode", "var(--series-2)", func(r metricsRow) int64 { return r.decode }},
	{"network", "var(--series-3)", func(r metricsRow) int64 { return r.networkTime }},
	{"other", "var(--series-4)", func(r metricsRow) int64 { return r.other }},
}

var chartHarnessColors = map[string]string{
	harnessCReference: "var(--series-1)",
	harnessCXOldLoop:  "var(--series-2)",
	harnessCXWasm:     "var(--series-3)",
	harnessPiCLI:      "var(--series-4)",
}

var chartAgentColors = map[string]string{"femtoclaw": "var(--series-1)", "mimiclaw": "var(--series-2)"}

// chartMetric is one metric of the per agent and agent against agent charts.
type chartMetric struct {
	name, unit string
	time       bool
	value      func(metricsRow) float64
}

func chartMetrics(rows []metricsRow) []chartMetric {
	in, out := tokenHeader(rows, "tokens in"), tokenHeader(rows, "tokens out")
	return []chartMetric{
		{"turns", "", false, func(r metricsRow) float64 { return float64(r.turns) }},
		{in, "", false, func(r metricsRow) float64 { return float64(r.tokensIn) }},
		{out, "", false, func(r metricsRow) float64 { return float64(r.tokensOut) }},
		{"tool calls", "", false, func(r metricsRow) float64 { return float64(r.calls) }},
		{"bytes sent", "", false, func(r metricsRow) float64 { return float64(r.sent) }},
		{"bytes received", "", false, func(r metricsRow) float64 { return float64(r.received) }},
		{"encode", "ms", true, func(r metricsRow) float64 { return float64(r.encode) / 1000 }},
		{"decode", "ms", true, func(r metricsRow) float64 { return float64(r.decode) / 1000 }},
		{"network", "ms", true, func(r metricsRow) float64 { return float64(r.networkTime) / 1000 }},
		{"other", "ms", true, func(r metricsRow) float64 { return float64(r.other) / 1000 }},
	}
}

func chartNumber(v float64, unit string) string {
	if unit == "ms" {
		return strconv.FormatFloat(v, 'f', 3, 64) + " ms"
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func chartRect(b *strings.Builder, x, y, w, h float64, color, title string) {
	if w < 1 {
		w = 1
	}
	fmt.Fprintf(b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="1.5" fill="%s"><title>%s</title></rect>`, x, y, w, h, color, html.EscapeString(title))
}

func chartText(b *strings.Builder, x, y float64, class, anchor, text string) {
	fmt.Fprintf(b, `<text x="%.1f" y="%.1f" class="%s" text-anchor="%s">%s</text>`, x, y, class, anchor, html.EscapeString(text))
}

func chartLegend(b *strings.Builder, x, y float64, names, colors []string) float64 {
	for i, name := range names {
		chartRect(b, x, y-9, 10, 10, colors[i], name)
		chartText(b, x+14, y, "t", "start", name)
		x += 24 + float64(len(name))*7
	}
	return y + 14
}

func chartSVG(height int, body string) string {
	return fmt.Sprintf(`<svg width="%d" height="%d" viewBox="0 0 %d %d" role="img">%s</svg>`, chartWidth, height, chartWidth, height, body)
}

// chartTasks lists the tasks of rows with their network tag, sorted.
func chartTasks(totals []metricsRow) (names []string, network map[string]string) {
	network = map[string]string{}
	for _, r := range totals {
		if _, found := network[r.task]; !found {
			names = append(names, r.task)
		}
		network[r.task] = r.network
	}
	sort.Strings(names)
	return names, network
}

// chartFind is the total row of a task, agent and harness label.
func chartFind(totals []metricsRow, task, agent, harness string) (metricsRow, bool) {
	for _, r := range totals {
		if r.task == task && r.agent == agent && harnessLabel(r) == harness {
			return r, true
		}
	}
	return metricsRow{}, false
}

// chartPassRate is the pass rate per model, agent and harness, with tiers.
func chartPassRate(totals []metricsRow, passes int) chartSection {
	var b strings.Builder
	rates := passRates(totals, passes)
	y := 20.0
	columns := []string{"model", "agent", "harness", "solved", "rate"}
	xs := []float64{0, 180, 300, 500, 600}
	for i, c := range columns {
		chartText(&b, xs[i], y, "m", "start", c)
	}
	for i, tier := range taskTiers {
		chartText(&b, 960+float64(i)*140, y, "m", "start", tier)
	}
	y += 10
	for _, p := range rates {
		y += 22
		chartText(&b, xs[0], y, "t", "start", p.model)
		chartText(&b, xs[1], y, "t", "start", p.agent)
		chartText(&b, xs[2], y, "t", "start", p.harness)
		chartText(&b, xs[3], y, "t", "start", fmt.Sprintf("%d of %d", p.solved, p.total))
		color := chartHarnessColors[p.harness]
		if color == "" {
			color = "var(--series-4)"
		}
		fmt.Fprintf(&b, `<rect x="600" y="%.1f" width="300" height="10" rx="1.5" fill="var(--grid)"/>`, y-9)
		chartRect(&b, 600, y-9, 3*p.rate(), 10, color, fmt.Sprintf("%s %s %s: %.0f%%", p.model, p.agent, p.harness, p.rate()))
		chartText(&b, 908, y, "t", "start", fmt.Sprintf("%.0f%%", p.rate()))
		for i, tier := range taskTiers {
			chartText(&b, 960+float64(i)*140, y, "t", "start", fmt.Sprintf("%d of %d", p.tierSolved[tier], p.tierTotal[tier]))
		}
	}
	height := int(y) + 20
	return chartSection{id: "pass-rate", title: "Pass rate per model, agent and harness",
		note:   "Tasks solved by each agent on each harness, per model. Today the only model is the scripted stub, whose solutions must solve every task.",
		body:   chartSVG(height, b.String()),
		height: height}
}

// chartHarness compares the harnesses of one agent per task: the rounds and
// the stacked encode, decode, network and other time of each harness, with
// network and non-network tasks apart.
func chartHarness(rows, totals []metricsRow, agent string) chartSection {
	tasks, network := chartTasks(totals)
	labels := harnessLabels(totals)
	var maxTotal int64 = 1
	for _, r := range totals {
		if r.agent == agent && r.total > maxTotal {
			maxTotal = r.total
		}
	}
	barX, barWidth := float64(chartLabelWidth+200), float64(chartWidth-chartLabelWidth-200-110)
	var b strings.Builder
	names, colors := []string{}, []string{}
	for _, p := range chartTimeParts {
		names, colors = append(names, p.name), append(colors, p.color)
	}
	y := chartLegend(&b, 0, 16, names, colors) + 10
	chartText(&b, chartLabelWidth+10, y, "m", "start", "harness")
	chartText(&b, chartLabelWidth+180, y, "m", "end", "rounds")
	chartText(&b, barX, y, "m", "start", "0 ms")
	chartText(&b, barX+barWidth, y, "m", "end", milliseconds(maxTotal)+" ms")
	for _, tag := range []string{"yes", "no"} {
		y += 30
		title := "Non-network tasks"
		if tag == "yes" {
			title = "Network tasks"
		}
		chartText(&b, 0, y, "h", "start", title)
		count := 0
		for _, task := range tasks {
			if network[task] != tag {
				continue
			}
			count++
			y += 8
			chartText(&b, 0, y+float64(chartRowHeight)-4, "t", "start", task)
			for _, label := range labels {
				r, found := chartFind(totals, task, agent, label)
				if !found {
					continue
				}
				y += chartRowHeight
				chartText(&b, chartLabelWidth+10, y-4, "m", "start", label)
				chartText(&b, chartLabelWidth+180, y-4, "t", "end", strconv.Itoa(roundCount(rows, r)))
				x := barX
				for _, p := range chartTimeParts {
					w := barWidth * float64(p.value(r)) / float64(maxTotal)
					if w > 0 {
						chartRect(&b, x, y-12, w, 10, p.color, fmt.Sprintf("%s %s %s: %s %s ms", task, label, agent, p.name, milliseconds(p.value(r))))
						x += w + 1
					}
				}
				chartText(&b, x+6, y-4, "m", "start", milliseconds(r.total)+" ms")
			}
		}
		if count == 0 {
			y += 20
			chartText(&b, 0, y, "m", "start", "No task is tagged network "+tag+".")
		}
	}
	height := int(y) + 20
	return chartSection{id: "harness-" + agent, title: agent + ": rounds and time per task and harness",
		note:   "One bar per harness: encode, decode, network and other time stacked, on one scale for the whole chart. The C reference and the recording send each request over HTTP to a local server. The CX ports replay, so their network time is reading the reply from the tape. cx-wasm times have a resolution of 1 ms.",
		body:   chartSVG(height, b.String()),
		height: height}
}

// chartAgent is one agent's grid: the tasks down, a column per metric, and
// for the time metrics one bar per harness.
func chartAgent(rows, totals []metricsRow, agent string) chartSection {
	tasks, _ := chartTasks(totals)
	metrics := chartMetrics(rows)
	labels := []string{}
	for _, l := range harnessLabels(totals) {
		if chartHarnessColors[l] != "" {
			labels = append(labels, l)
		}
	}
	columnWidth := float64(chartWidth-chartLabelWidth) / float64(len(metrics))
	maxima := make([]float64, len(metrics))
	for i, m := range metrics {
		for _, r := range totals {
			if r.agent == agent && chartHarnessColors[harnessLabel(r)] != "" {
				maxima[i] = max(maxima[i], m.value(chartWithTurns(rows, r)))
			}
		}
		if maxima[i] == 0 {
			maxima[i] = 1
		}
	}
	var b strings.Builder
	colors := []string{}
	for _, l := range labels {
		colors = append(colors, chartHarnessColors[l])
	}
	y := chartLegend(&b, 0, 16, labels, colors) + 14
	for i, m := range metrics {
		x := float64(chartLabelWidth) + float64(i)*columnWidth
		name, estimated, _ := strings.Cut(m.name, " (")
		chartText(&b, x, y, "m", "start", name)
		if estimated != "" {
			chartText(&b, x, y+13, "m", "start", "("+estimated)
		}
		chartText(&b, x, y+26, "m", "start", "max "+chartNumber(maxima[i], m.unit))
	}
	y += 35
	rowHeight := 22.0
	for _, task := range tasks {
		chartText(&b, 0, y+14, "t", "start", task)
		reference, found := chartFind(totals, task, agent, harnessCReference)
		if !found && len(labels) > 0 {
			reference, _ = chartFind(totals, task, agent, labels[0])
		}
		reference = chartWithTurns(rows, reference)
		for i, m := range metrics {
			x := float64(chartLabelWidth) + float64(i)*columnWidth
			barMax := columnWidth - 52
			if m.time {
				for k, label := range labels {
					r, found := chartFind(totals, task, agent, label)
					if !found {
						continue
					}
					v := m.value(r)
					chartRect(&b, x, y+3+float64(k)*6, (columnWidth-14)*v/maxima[i], 5, chartHarnessColors[label],
						fmt.Sprintf("%s %s %s: %s", task, label, m.name, chartNumber(v, m.unit)))
				}
				continue
			}
			v := m.value(reference)
			chartRect(&b, x, y+6, barMax*v/maxima[i], 9, "var(--series-1)", fmt.Sprintf("%s %s: %s", task, m.name, chartNumber(v, m.unit)))
			chartText(&b, x+barMax*v/maxima[i]+4, y+14, "m", "start", chartNumber(v, ""))
		}
		y += rowHeight
	}
	height := int(y) + 20
	return chartSection{id: "agent-" + agent, title: agent + ": metrics per task",
		note:   "Turns, tokens, tool calls and bytes come from the tape and are the same on every harness. The time columns have one bar per harness, each column on its own scale.",
		body:   chartSVG(height, b.String()),
		height: height}
}

// chartWithTurns sets the turns of a total row from its round rows.
func chartWithTurns(rows []metricsRow, r metricsRow) metricsRow {
	r.turns = roundCount(rows, r)
	return r
}

// chartAgentVersus puts the agents side by side on the same tasks, one small
// chart per metric. Times are those of the harness named by harness.
func chartAgentVersus(rows, totals []metricsRow, harness string) chartSection {
	tasks, _ := chartTasks(totals)
	metrics := chartMetrics(rows)
	const columns = 3
	panelWidth := float64(chartWidth-20*(columns-1)) / columns
	labelWidth := 230.0
	panelHeight := 40 + float64(len(tasks))*14
	var b strings.Builder
	y0 := chartLegend(&b, 0, 16, agents, []string{chartAgentColors[agents[0]], chartAgentColors[agents[1]]}) + 10
	for i, m := range metrics {
		px := float64(i%columns) * (panelWidth + 20)
		py := y0 + float64(i/columns)*(panelHeight+20)
		maximum := 0.0
		for _, r := range totals {
			if harnessLabel(r) == harness {
				maximum = max(maximum, m.value(chartWithTurns(rows, r)))
			}
		}
		if maximum == 0 {
			maximum = 1
		}
		title := m.name
		if m.time {
			title += ", " + harness
		}
		chartText(&b, px, py+14, "h", "start", title)
		chartText(&b, px+panelWidth, py+14, "m", "end", "max "+chartNumber(maximum, m.unit))
		barWidth := panelWidth - labelWidth - 10
		for k, task := range tasks {
			ty := py + 30 + float64(k)*14
			chartText(&b, px, ty+9, "s", "start", task)
			for a, agent := range agents {
				r, found := chartFind(totals, task, agent, harness)
				if !found {
					continue
				}
				v := m.value(chartWithTurns(rows, r))
				chartRect(&b, px+labelWidth, ty+float64(a)*6, barWidth*v/maximum, 5, chartAgentColors[agent],
					fmt.Sprintf("%s %s %s: %s", task, agent, m.name, chartNumber(v, m.unit)))
			}
		}
	}
	rowsOfPanels := (len(metrics) + columns - 1) / columns
	height := int(y0+float64(rowsOfPanels)*(panelHeight+20)) + 10
	return chartSection{id: "agent-versus-agent", title: "femtoclaw against mimiclaw",
		note:   "The same tasks and metrics for both agents, one small chart per metric, each on its own scale. Times are those of the " + harness + " harness.",
		body:   chartSVG(height, b.String()),
		height: height}
}

// chartTokens shows the tokens per task of both agents, in and out apart.
func chartTokens(rows, totals []metricsRow) chartSection {
	tasks, network := chartTasks(totals)
	var b strings.Builder
	y := chartLegend(&b, 0, 16, agents, []string{chartAgentColors[agents[0]], chartAgentColors[agents[1]]}) + 10
	panelWidth := float64(chartWidth-chartLabelWidth-40) / 2
	headers := []string{tokenHeader(rows, "tokens in"), tokenHeader(rows, "tokens out")}
	value := []func(metricsRow) int{func(r metricsRow) int { return r.tokensIn }, func(r metricsRow) int { return r.tokensOut }}
	maxima := []int{1, 1}
	for _, r := range totals {
		maxima[0], maxima[1] = max(maxima[0], r.tokensIn), max(maxima[1], r.tokensOut)
	}
	for p := range headers {
		x := float64(chartLabelWidth) + float64(p)*(panelWidth+40)
		chartText(&b, x, y, "m", "start", headers[p])
		chartText(&b, x+panelWidth, y, "m", "end", "max "+strconv.Itoa(maxima[p]))
	}
	for _, tag := range []string{"yes", "no"} {
		y += 26
		title := "Non-network tasks"
		if tag == "yes" {
			title = "Network tasks"
		}
		chartText(&b, 0, y, "h", "start", title)
		count := 0
		for _, task := range tasks {
			if network[task] != tag {
				continue
			}
			count++
			y += 16
			chartText(&b, 0, y, "t", "start", task)
			for p := range headers {
				x := float64(chartLabelWidth) + float64(p)*(panelWidth+40)
				for a, agent := range agents {
					r, found := chartFind(totals, task, agent, harnessCReference)
					if !found {
						continue
					}
					v := value[p](r)
					chartRect(&b, x, y-10+float64(a)*6, (panelWidth-60)*float64(v)/float64(maxima[p]), 5, chartAgentColors[agent],
						fmt.Sprintf("%s %s %s: %d", task, agent, headers[p], v))
				}
			}
		}
		if count == 0 {
			y += 20
			chartText(&b, 0, y, "m", "start", "No task is tagged network "+tag+".")
		}
	}
	height := int(y) + 20
	return chartSection{id: "tokens", title: "Tokens per task",
		note:   tokenNote(rows),
		body:   chartSVG(height, b.String()),
		height: height}
}

func tokenNote(rows []metricsRow) string {
	if tokensEstimated(rows) {
		return "Estimated, not real token counts: the scripted stub has no model and puts ceil(bytes / 4) of the request body and of the reply content in each reply's usage."
	}
	return "From the usage field of each model reply."
}

// chartPage is the HTML page with every section, and the sections.
func chartPage(run string, rows []metricsRow, passes int) (string, []chartSection) {
	allTotals := totalRows(rows)
	rows = chartFirstRuns(rows)
	totals := totalRows(rows)
	timeHarness := harnessCXOldLoop
	if len(harnessLabels(totals)) > 0 && !strings.Contains(strings.Join(harnessLabels(totals), ","), harnessCXOldLoop) {
		timeHarness = harnessLabels(totals)[0]
	}
	sections := []chartSection{chartPassRate(allTotals, passes)}
	for _, agent := range agents {
		sections = append(sections, chartHarness(rows, totals, agent))
	}
	sections = append(sections, chartTokens(rows, totals))
	for _, agent := range agents {
		sections = append(sections, chartAgent(rows, totals, agent))
	}
	sections = append(sections, chartAgentVersus(rows, totals, timeHarness))
	var b strings.Builder
	fmt.Fprintf(&b, chartPageHead, html.EscapeString(run))
	fmt.Fprintf(&b, "<h1>Coding benchmark %s</h1>\n<p class=\"lead\">Per task, agent and harness, from %s.metrics.tsv. Hover a bar for its value.</p>\n<nav>", html.EscapeString(run), html.EscapeString(run))
	for _, s := range sections {
		fmt.Fprintf(&b, `<a href="#%s">%s</a> `, s.id, html.EscapeString(s.title))
	}
	b.WriteString("</nav>\n")
	for i, s := range sections {
		fmt.Fprintf(&b, "<section id=\"%s\"><h2>%s</h2><p>%s</p>%s</section>\n", s.id, html.EscapeString(s.title), html.EscapeString(s.note), s.body)
		sections[i].height = s.height + 110
	}
	b.WriteString(chartPageTail)
	return b.String(), sections
}

const chartPageHead = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Coding benchmark %s</title>
<style>
:root { color-scheme: light; --surface: #fcfcfb; --text: #0b0b0b; --muted: #52514e; --grid: #e4e3df;
  --series-1: #2a78d6; --series-2: #eb6834; --series-3: #1baf7a; --series-4: #eda100; }
@media (prefers-color-scheme: dark) { :root:not([data-theme="light"]) { color-scheme: dark; --surface: #1a1a19; --text: #f0efec; --muted: #c3c2b7; --grid: #33332f;
  --series-1: #3987e5; --series-2: #d95926; --series-3: #199e70; --series-4: #c98500; } }
:root[data-theme="dark"] { color-scheme: dark; --surface: #1a1a19; --text: #f0efec; --muted: #c3c2b7; --grid: #33332f;
  --series-1: #3987e5; --series-2: #d95926; --series-3: #199e70; --series-4: #c98500; }
body { margin: 0; padding: 16px 24px; background: var(--surface); color: var(--text); font: 14px/1.4 system-ui, sans-serif; }
h1 { font-size: 22px; margin: 0 0 4px; } h2 { font-size: 18px; margin: 0 0 4px; }
p { color: var(--muted); margin: 0 0 10px; max-width: 1100px; } nav a { color: var(--series-1); margin-right: 12px; }
section { margin: 28px 0; overflow-x: auto; }
svg text { font: 12px system-ui, sans-serif; } svg .t { fill: var(--text); } svg .m { fill: var(--muted); }
svg .s { fill: var(--text); font-size: 10px; } svg .h { fill: var(--text); font-weight: 600; font-size: 13px; }
body.solo h1, body.solo .lead, body.solo nav { display: none; } body.solo section { display: none; margin: 0; } body.solo section.shown { display: block; }
</style></head><body>
`

const chartPageTail = `<script>
const id = location.hash.slice(1);
const shown = id && document.getElementById(id);
if (shown) { document.body.classList.add("solo"); shown.classList.add("shown"); }
</script>
</body></html>
`

// chartFirstRuns keeps the rows of the first run of each task. The charts
// per task show that run, and the pass rate counts every run.
func chartFirstRuns(rows []metricsRow) []metricsRow {
	var out []metricsRow
	for _, r := range rows {
		if r.repeat <= 1 {
			out = append(out, r)
		}
	}
	return out
}
