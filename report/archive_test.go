package report

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/optionfactory/stan/calendar"
)

func TestPreviousReportIsTheLatestBeforeTheReportDate(t *testing.T) {
	root := t.TempDir()
	for _, day := range []int{4, 11, 18} {
		date := calendar.NewDate(2026, time.December, day)
		theme := Theme{
			ThemeDraft:      ThemeDraft{ID: date.String(), Window: WindowEstimate{Deadline: DateEstimate{Date: date}, BuyingStart: DateEstimate{Date: date}}},
			LastUsefulStart: date,
		}
		if _, err := Save(root, Report{Format: format, Date: date, Themes: []Theme{theme}}); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(root, "2026-12-17"), 0o700); err != nil {
		t.Fatal(err)
	}

	h, err := LoadHistory(root, calendar.NewDate(2026, time.December, 18))

	if err != nil {
		t.Fatal(err)
	}
	if want := calendar.NewDate(2026, time.December, 11); h == nil || h.Date != want || h.Themes[0].ID != want.String() {
		t.Errorf("history %+v, want the report of %s", h, want)
	}
}
