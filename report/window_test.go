package report

import (
	"testing"
	"time"

	"github.com/optionfactory/stan/calendar"
)

func TestVerdictAtBoundaries(t *testing.T) {
	reportDate := calendar.NewDate(2026, time.December, 18)
	for _, c := range []struct {
		buyingStart calendar.Date
		want        Verdict
	}{
		{calendar.NewDate(2027, time.September, 19), VerdictOnTime},
		{calendar.NewDate(2027, time.September, 18), VerdictTight},
		{calendar.NewDate(2027, time.June, 18), VerdictTight},
		{calendar.NewDate(2027, time.June, 17), VerdictLate},
	} {
		w := Window{Deadline: calendar.NewDate(2028, time.January, 1), BuyingStart: c.buyingStart, DevelopmentMonths: 6}
		got, err := w.Verdict(reportDate)
		if err != nil {
			t.Fatal(err)
		}
		if got != c.want {
			t.Errorf("last useful start %s: verdict %q, want %q", w.LastUsefulStart(), got, c.want)
		}
	}
}

func TestLastUsefulStartClampsToMonthEnd(t *testing.T) {
	w := Window{Deadline: calendar.NewDate(2028, time.January, 1), BuyingStart: calendar.NewDate(2027, time.August, 31), DevelopmentMonths: 6}
	if got, want := w.LastUsefulStart(), calendar.NewDate(2027, time.February, 28); got != want {
		t.Errorf("last useful start %s, want %s", got, want)
	}
}

func TestBuyingStartAfterDeadlineIsRejected(t *testing.T) {
	w := Window{Deadline: calendar.NewDate(2027, time.June, 30), BuyingStart: calendar.NewDate(2027, time.July, 1), DevelopmentMonths: 6}
	if _, err := w.Verdict(calendar.NewDate(2026, time.December, 18)); err == nil {
		t.Error("buying start after the deadline was accepted")
	}
}
