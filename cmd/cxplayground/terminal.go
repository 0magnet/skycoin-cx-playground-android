package main

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"io"
	"log"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/0magnet/gio/f32"
	"github.com/0magnet/gio/io/event"
	"github.com/0magnet/gio/io/key"
	"github.com/0magnet/gio/io/pointer"
	"github.com/0magnet/gio/layout"
	"github.com/0magnet/gio/op"
	"github.com/0magnet/gio/op/clip"
	"github.com/0magnet/gio/op/paint"
	"github.com/0magnet/gio/widget"

	"github.com/skycoin/skycoin-cx-playground-android/modelbackend"
)

// terminalKind marks an app that runs in the terminal view: a character
// grid that shows what the program prints, with the ANSI codes cx-tui
// writes, and hands each typed line to the program's terminal input.
const terminalKind = "terminal"

// terminalCell is one character of the grid and its color.
type terminalCell struct {
	character rune
	color     color.NRGBA
}

// The colors of the SGR codes the terminal view knows.
var terminalColors = map[int]color.NRGBA{
	31: {R: 0xf9, G: 0x26, B: 0x72, A: 0xff},
	32: {R: 0xa6, G: 0xe2, B: 0x2e, A: 0xff},
	33: {R: 0xe6, G: 0xdb, B: 0x74, A: 0xff},
	34: {R: 0x66, G: 0xd9, B: 0xef, A: 0xff},
	35: {R: 0xae, G: 0x81, B: 0xff, A: 0xff},
	36: {R: 0x66, G: 0xd9, B: 0xef, A: 0xff},
	37: fg,
}

// terminalGrid holds the lines a program printed, the cursor, and the line
// being typed. The lines keep their full length, and the view wraps them
// to its width when it draws.
type terminalGrid struct {
	mu         sync.Mutex
	lines      [][]terminalCell
	row, col   int
	color      color.NRGBA
	escape     []byte // an escape sequence still arriving
	partial    []byte // a UTF-8 character still arriving
	typed      []rune // the line being typed, shown at the cursor
	rows       int    // rows of the view at the last draw, for cursor moves
	traceLine  func(line string)
	invalidate func() // asks for a redraw after output, nil in tests
}

func newTerminalGrid() *terminalGrid {
	return &terminalGrid{lines: [][]terminalCell{nil}, color: fg}
}

// Write takes program output.
func (g *terminalGrid) Write(p []byte) (int, error) {
	g.mu.Lock()
	for _, b := range p {
		g.writeByte(b)
	}
	g.mu.Unlock()
	if g.invalidate != nil {
		g.invalidate()
	}
	return len(p), nil
}

func (g *terminalGrid) writeByte(b byte) {
	if len(g.escape) > 0 {
		g.escape = append(g.escape, b)
		if len(g.escape) == 2 && b != '[' {
			g.escape = nil
		} else if len(g.escape) > 2 && b >= 0x40 && b <= 0x7e {
			g.escapeApply(string(g.escape[2:len(g.escape)-1]), b)
			g.escape = nil
		} else if len(g.escape) > 32 {
			g.escape = nil
		}
		return
	}
	switch {
	case b == 0x1b:
		g.escape = []byte{b}
		return
	case b == '\n':
		g.lineEnd()
		return
	case b == '\r':
		g.col = 0
		return
	case b == '\b':
		g.col = max(g.col-1, 0)
		return
	case b == '\t':
		for g.put(' '); g.col%8 != 0; {
			g.put(' ')
		}
		return
	case b < 0x20:
		return
	}
	g.partial = append(g.partial, b)
	if !utf8.FullRune(g.partial) {
		return
	}
	r, _ := utf8.DecodeRune(g.partial)
	g.partial = g.partial[:0]
	g.put(r)
}

// put writes r at the cursor and moves the cursor right.
func (g *terminalGrid) put(r rune) {
	line := g.lines[g.row]
	for len(line) < g.col {
		line = append(line, terminalCell{character: ' ', color: fg})
	}
	cell := terminalCell{character: r, color: g.color}
	if g.col < len(line) {
		line[g.col] = cell
	} else {
		line = append(line, cell)
	}
	g.lines[g.row] = line
	g.col++
}

// lineEnd moves the cursor to the start of the next line.
func (g *terminalGrid) lineEnd() {
	if g.traceLine != nil {
		g.traceLine(cellsText(g.lines[g.row]))
	}
	g.row++
	g.col = 0
	if g.row == len(g.lines) {
		g.lines = append(g.lines, nil)
	}
}

// escapeApply runs a CSI sequence: clear (J), cursor position (H), erase
// to the end of the line (K) and colors (m). Others are ignored.
func (g *terminalGrid) escapeApply(parameters string, final byte) {
	numbers := []int{}
	for _, p := range strings.Split(parameters, ";") {
		n, _ := strconv.Atoi(p)
		numbers = append(numbers, n)
	}
	switch final {
	case 'J':
		if numbers[0] == 2 || numbers[0] == 3 {
			g.lines, g.row, g.col = [][]terminalCell{nil}, 0, 0
		}
	case 'H':
		top := max(len(g.lines)-max(g.rows, 1), 0)
		row, col := 1, 1
		if len(numbers) > 0 && numbers[0] > 0 {
			row = numbers[0]
		}
		if len(numbers) > 1 && numbers[1] > 0 {
			col = numbers[1]
		}
		g.row, g.col = top+row-1, col-1
		for g.row >= len(g.lines) {
			g.lines = append(g.lines, nil)
		}
	case 'K':
		if g.col < len(g.lines[g.row]) {
			g.lines[g.row] = g.lines[g.row][:g.col]
		}
	case 'm':
		for _, n := range numbers {
			switch {
			case n == 0:
				g.color = fg
			case n == 2:
				g.color = dim
			case terminalColors[n] != (color.NRGBA{}):
				g.color = terminalColors[n]
			}
		}
	}
}

// typedSubmit ends the typed line: it is shown as typed and returned with
// its new line for the program's input.
func (g *terminalGrid) typedSubmit() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	line := string(g.typed)
	saved := g.color
	g.color = fg
	for _, r := range g.typed {
		g.put(r)
	}
	g.color = saved
	g.lineEnd()
	g.typed = nil
	return line + "\n"
}

// typedSet replaces the line being typed.
func (g *terminalGrid) typedSet(typed []rune) {
	g.mu.Lock()
	g.typed = append([]rune(nil), typed...)
	g.mu.Unlock()
}

// visualRows wraps the lines to cols, the typed line at the cursor, and
// returns the last rows of them and the row and column of the cursor in
// them, -1 when it is above.
func (g *terminalGrid) visualRows(cols, rows int) (out [][]terminalCell, cursorRow, cursorCol int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.rows = rows
	cols = max(cols, 1)
	cursorRow = -1
	for i, line := range g.lines {
		if i == g.row {
			line = append(append([]terminalCell(nil), line[:min(g.col, len(line))]...), cellsTyped(g.typed)...)
			if g.col < len(g.lines[i]) {
				line = append(line, g.lines[i][g.col+len(g.typed):]...)
			}
			at := g.col + len(g.typed)
			cursorRow, cursorCol = len(out)+at/cols, at%cols
		}
		if len(line) == 0 {
			out = append(out, nil)
			continue
		}
		for start := 0; start < len(line); start += cols {
			out = append(out, line[start:min(start+cols, len(line))])
		}
		if i == g.row && cursorRow >= len(out) {
			out = append(out, nil)
		}
	}
	if skip := len(out) - rows; skip > 0 {
		out = out[skip:]
		cursorRow -= skip
	}
	return out, cursorRow, cursorCol
}

func cellsTyped(typed []rune) []terminalCell {
	cells := make([]terminalCell, len(typed))
	for i, r := range typed {
		cells[i] = terminalCell{character: r, color: fg}
	}
	return cells
}

func cellsText(cells []terminalCell) string {
	var b strings.Builder
	for _, c := range cells {
		b.WriteRune(c.character)
	}
	return b.String()
}

// terminalInput is the program's terminal input: the typed lines, until the
// view closes it.
type terminalInput struct {
	reader *io.PipeReader
	writer *io.PipeWriter
}

func newTerminalInput() *terminalInput {
	r, w := io.Pipe()
	return &terminalInput{reader: r, writer: w}
}

// send hands a line to the program without blocking the UI.
func (t *terminalInput) send(line string) {
	go t.writer.Write([]byte(line))
}

func (t *terminalInput) close() { t.writer.Close() }

// terminalSession is the terminal view of a running terminal app.
type terminalSession struct {
	grid   *terminalGrid
	input  *terminalInput
	cancel context.CancelFunc
	tag    int // event tag
	edit   []rune
	shown  bool // the soft keyboard was asked for
}

// terminalSessionStart makes the grid, the input and the model request
// function of a run of a terminal app with settings.
func terminalSessionStart(settings modelbackend.Settings, trace *tracer, invalidate func()) (*terminalSession, func(body string) (int32, string)) {
	ctx, cancel := context.WithCancel(context.Background())
	s := &terminalSession{grid: newTerminalGrid(), input: newTerminalInput(), cancel: cancel}
	s.grid.invalidate = invalidate
	if trace != nil {
		s.grid.traceLine = func(line string) { trace.printf("term %s", line) }
	}
	request := func(body string) (int32, string) {
		trace.printf("model request bytes=%d", len(body))
		status, reply, err := modelbackend.Request(ctx, settings, []byte(body))
		if err != nil {
			log.Printf("cxplayground: model request failed: %v", err)
			fmt.Fprintf(s.grid, "\x1b[31mmodel request failed: %v\x1b[0m\n", err)
			invalidate()
			return 0, ""
		}
		trace.printf("model reply status=%d bytes=%d", status, len(reply))
		return int32(status), string(reply)
	}
	return s, request
}

// stop ends the program's input and any model request in flight.
func (s *terminalSession) stop() {
	s.input.close()
	s.cancel()
}

// terminalBackendArgument is the ++backend argument of a terminal app, the
// URL the agents record on their tape for each model request.
func terminalBackendArgument(settings modelbackend.Settings) string {
	if settings.Provider == modelbackend.ProviderBackend {
		return "++backend=" + strings.TrimSuffix(settings.Endpoint(), "/v1/messages")
	}
	if u, err := url.Parse(settings.Endpoint()); err == nil {
		return "++backend=" + u.Scheme + "://" + u.Host
	}
	return "++backend=" + settings.Endpoint()
}

// layoutTerminal draws the grid, sends typed text to the line being typed
// and a finished line to the program.
func (u *ui) layoutTerminal(gtx layout.Context, running bool) layout.Dimensions {
	s := u.term
	size := gtx.Constraints.Max
	cell := u.measureCell(gtx)
	tag := &s.tag
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, tag)
	if running && !gtx.Focused(tag) {
		gtx.Execute(key.FocusCmd{Tag: tag})
	}
	if running && !s.shown {
		s.shown = true
		gtx.Execute(key.SoftKeyboardCmd{Show: true})
	}
	for {
		ev, ok := gtx.Event(
			pointer.Filter{Target: tag, Kinds: pointer.Press},
			key.FocusFilter{Target: tag},
			key.Filter{Focus: tag, Name: key.NameDeleteBackward},
			key.Filter{Focus: tag, Name: key.NameReturn},
			key.Filter{Focus: tag, Name: key.NameEnter},
		)
		if !ok {
			break
		}
		switch e := ev.(type) {
		case pointer.Event:
			gtx.Execute(key.FocusCmd{Tag: tag})
			gtx.Execute(key.SoftKeyboardCmd{Show: true})
		case key.EditEvent:
			u.terminalEdit(gtx, tag, e.Range, e.Text, running)
		case key.Event:
			if e.State != key.Press {
				break
			}
			switch e.Name {
			case key.NameDeleteBackward:
				n := len(s.edit)
				u.terminalEdit(gtx, tag, key.Range{Start: max(n-1, 0), End: n}, "", running)
			case key.NameReturn, key.NameEnter:
				u.terminalEdit(gtx, tag, key.Range{Start: len(s.edit), End: len(s.edit)}, "\n", running)
			}
		}
	}
	cols, rows := 80, 24
	if cell.X > 0 && cell.Y > 0 {
		cols, rows = max(int(float32(size.X)/cell.X), 1), max(int(float32(size.Y)/cell.Y), 1)
	}
	visual, cursorRow, cursorCol := s.grid.visualRows(cols, rows)
	for r, line := range visual {
		for start := 0; start < len(line); {
			end := start
			for end < len(line) && line[end].color == line[start].color {
				end++
			}
			u.terminalText(gtx, line[start:end], f32.Pt(float32(start)*cell.X, float32(r)*cell.Y))
			start = end
		}
	}
	if running && cursorRow >= 0 {
		x, y := int(float32(cursorCol)*cell.X), int(float32(cursorRow)*cell.Y)
		block := color.NRGBA{R: link.R, G: link.G, B: link.B, A: 0x90}
		paint.FillShape(gtx.Ops, block, clip.Rect(image.Rect(x, y, x+max(int(cell.X), 2), y+int(cell.Y))).Op())
	}
	return layout.Dimensions{Size: size}
}

// terminalText draws cells of one color at p.
func (u *ui) terminalText(gtx layout.Context, cells []terminalCell, p f32.Point) {
	t := op.Offset(image.Pt(int(p.X), int(p.Y))).Push(gtx.Ops)
	m := op.Record(gtx.Ops)
	paint.ColorOp{Color: cells[0].color}.Add(gtx.Ops)
	mat := m.Stop()
	g := gtx
	g.Constraints = layout.Constraints{Max: image.Pt(1<<20, 1<<20)}
	widget.Label{MaxLines: 1}.Layout(g, u.th.Shaper, mono, textSize, cellsText(cells), mat)
	t.Pop()
}

// terminalEdit applies an IME edit to the line being typed, as applyEdit
// does for a program canvas, and sends the line at a new line.
func (u *ui) terminalEdit(gtx layout.Context, tag event.Tag, r key.Range, text string, running bool) {
	s := u.term
	old := s.edit
	start, end := min(r.Start, r.End), max(r.Start, r.End)
	start, end = min(max(start, 0), len(old)), min(max(end, 0), len(old))
	next := append(append(append([]rune{}, old[:start]...), []rune(text)...), old[end:]...)
	for {
		i := slices.Index(next, '\n')
		if i < 0 {
			break
		}
		s.grid.typedSet(next[:i])
		line := s.grid.typedSubmit()
		if running {
			s.input.send(line)
		}
		u.trace.printf("terminal line bytes=%d", len(line))
		next = next[i+1:]
	}
	s.edit = next
	s.grid.typedSet(next)
	n := len(next)
	gtx.Execute(key.SnippetCmd{Tag: tag, Snippet: key.Snippet{Range: key.Range{End: n}, Text: string(next)}})
	gtx.Execute(key.SelectionCmd{Tag: tag, Range: key.Range{Start: n, End: n}, Caret: key.Caret{}})
	u.w.Invalidate()
}

// terminalWarningFilter passes the compiler's standard error to the grid
// without its "warning: " lines, such as the object model growth notes,
// which would fill the terminal of every run.
type terminalWarningFilter struct {
	out     io.Writer
	pending []byte
}

func (f *terminalWarningFilter) Write(p []byte) (int, error) {
	f.pending = append(f.pending, p...)
	for {
		i := bytes.IndexByte(f.pending, '\n')
		if i < 0 {
			return len(p), nil
		}
		line := f.pending[:i+1]
		if !bytes.HasPrefix(line, []byte("warning: ")) {
			f.out.Write(line)
		}
		f.pending = f.pending[i+1:]
	}
}
