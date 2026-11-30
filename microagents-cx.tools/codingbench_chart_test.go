package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestGridPagesKeepsCategoriesWhole(t *testing.T) {
	var rows []gridRow
	for category, count := range map[string]int{"write-program": 5, "fix-bug": 6, "run-and-debug": 4, "organize-files": 5, "report": 3} {
		for i := 0; i < count; i++ {
			rows = append(rows, gridRow{task: category, category: category})
		}
	}
	pages := gridPages(rows, 16)
	if len(pages) != 2 || len(pages[0]) != 15 || len(pages[1]) != 8 {
		t.Fatalf("pages of %d rows: got %d pages", len(rows), len(pages))
	}
	if pages[0][0].category != "write-program" || pages[1][0].category != "organize-files" {
		t.Fatalf("pages out of category order: %s, %s", pages[0][0].category, pages[1][0].category)
	}
}

func TestPassChartBarsShareOneScale(t *testing.T) {
	svg, _ := passChartSVG("t", "n", []passGroup{
		{label: "all", bars: []passBar{{label: "femtoclaw", agent: "femtoclaw", solved: 22, total: 31}}},
		{label: "hard", bars: []passBar{{label: "femtoclaw", agent: "femtoclaw", solved: 0, total: 3}}},
	})
	for _, want := range []string{"22 of 31 · 71%", "0 of 3 · 0%", chartShades["femtoclaw"].solved, chartShades["femtoclaw"].unsolved} {
		if !strings.Contains(svg, want) {
			t.Errorf("chart lacks %q", want)
		}
	}
	unit := (figureWidth - 300.0 - 200) / 31
	if !strings.Contains(svg, fmt.Sprintf(`width="%.1f"`, unit*3)) {
		t.Errorf("the 3 task bar is not 3 of 31 units of %.1f wide", unit)
	}
}
