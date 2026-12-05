package main

import (
	"strings"
	"testing"
)

func gridText(g *terminalGrid, cols, rows int) string {
	visual, _, _ := g.visualRows(cols, rows)
	lines := make([]string, len(visual))
	for i, line := range visual {
		lines[i] = cellsText(line)
	}
	return strings.Join(lines, "|")
}

func TestFunctionalTerminalGridCodesAndWrap(t *testing.T) {
	g := newTerminalGrid()
	var traced []string
	g.traceLine = func(line string) { traced = append(traced, line) }
	g.Write([]byte("\x1b[1m\x1b[32myou>\x1b[0m "))
	if got := gridText(g, 20, 5); got != "you> " {
		t.Fatalf("prompt %q", got)
	}
	visual, _, _ := g.visualRows(20, 5)
	if visual[0][0].color != terminalColors[32] || visual[0][4].color != fg {
		t.Fatalf("colors %v", visual[0])
	}
	g.typedSet([]rune("hi"))
	if got := gridText(g, 20, 5); got != "you> hi" {
		t.Fatalf("typed %q", got)
	}
	if line := g.typedSubmit(); line != "hi\n" {
		t.Fatalf("submitted %q", line)
	}
	g.Write([]byte("0123456789abcdef\n\xc3\xa9t\xc3"))
	g.Write([]byte("\xa9\n"))
	if got := gridText(g, 10, 5); got != "you> hi|0123456789|abcdef|été|" {
		t.Fatalf("wrapped %q", got)
	}
	if got := gridText(g, 10, 2); got != "été|" {
		t.Fatalf("last rows %q", got)
	}
	g.Write([]byte("abc\x1b[2J\x1b[Hnew"))
	if got := gridText(g, 10, 5); got != "new" {
		t.Fatalf("cleared %q", got)
	}
	if strings.Join(traced, "|") != "you> hi|0123456789abcdef|été" {
		t.Fatalf("traced %q", traced)
	}
}

func TestFunctionalTerminalWarningFilter(t *testing.T) {
	var out strings.Builder
	f := &terminalWarningFilter{out: &out}
	f.Write([]byte("warning: object model grew\nerror: main.cx:1 bad"))
	f.Write([]byte(" thing\nwarning: x\n"))
	if out.String() != "error: main.cx:1 bad thing\n" {
		t.Fatalf("passed %q", out.String())
	}
}
