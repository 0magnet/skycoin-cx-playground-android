package main

import (
	"strings"
	"testing"
)

// TestConditionsNeedOneLabelPerRun checks the arguments of -mode conditions.
func TestConditionsNeedOneLabelPerRun(t *testing.T) {
	for _, tc := range []struct {
		runs   []string
		labels string
	}{
		{[]string{"a"}, "one"},
		{[]string{"a", "b"}, "one"},
		{[]string{"a", "b", "c", "d", "e", "f"}, "1|2|3|4|5|6"},
	} {
		c := &config{run: "name", compareRuns: tc.runs, runs: t.TempDir()}
		if err := compareConditions(c, tc.labels); err == nil || !strings.Contains(err.Error(), "-labels one label per run") {
			t.Errorf("%v %q: got %v", tc.runs, tc.labels, err)
		}
	}
	if conditionMean(nil) != 0 || conditionMean([]float64{1, 2, 6}) != 3 {
		t.Error("conditionMean")
	}
}
