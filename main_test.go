package main

import (
	"testing"

	"github.com/optionfactory/stan/report"
)

func TestExitCode(t *testing.T) {
	full := report.Report{Themes: make([]report.Theme, 8)}
	belowMinimum := report.Report{Themes: make([]report.Theme, 4)}
	if got := exitCode(full, true, true); got != 3 {
		t.Errorf("failed research and unpublished site: exit code %d, want 3", got)
	}
	if got := exitCode(full, true, false); got != 2 {
		t.Errorf("failed research only: exit code %d, want 2", got)
	}
	if got := exitCode(belowMinimum, false, false); got != 2 {
		t.Errorf("report below the minimum of themes: exit code %d, want 2", got)
	}
	if got := exitCode(belowMinimum, false, true); got != 3 {
		t.Errorf("report below the minimum and unpublished site: exit code %d, want 3", got)
	}
}
