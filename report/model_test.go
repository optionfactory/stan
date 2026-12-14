package report

import (
	"testing"
	"time"

	"github.com/optionfactory/stan/calendar"
)

func TestCountsCoverOnlyTheCards(t *testing.T) {
	date := calendar.NewDate
	theme := func(verdict Verdict, lastUsefulStart calendar.Date, previous *HistoryTheme) Theme {
		return Theme{Verdict: verdict, LastUsefulStart: lastUsefulStart, Previous: previous}
	}
	seenBefore := &HistoryTheme{ID: "already-there"}
	r := Report{
		Date: date(2026, time.December, 18),
		Themes: []Theme{
			theme(VerdictOnTime, date(2027, time.June, 18), nil),
			theme(VerdictTight, date(2027, time.January, 10), seenBefore),
			theme(VerdictOnTime, date(2027, time.June, 19), seenBefore),
			theme(VerdictLate, date(2026, time.October, 1), nil),
		},
	}

	got := r.Counts()

	if want := (Counts{OnTime: 2, New: 1, StartingSoon: 2}); got != want {
		t.Errorf("counts %+v, want %+v", got, want)
	}
}
