package report

import (
	"errors"
	"fmt"

	"github.com/optionfactory/stan/calendar"
)

// Verdict says how a theme's last useful start date compares to the report date.
// The JSON value is a stable slug; [Verdict.Label] gives the Italian text shown in the report.
// The zero value means no verdict, as for a regulation still in proposal.
type Verdict string

const (
	VerdictOnTime Verdict = "in-tempo"
	VerdictTight  Verdict = "stretto"
	VerdictLate   Verdict = "tardi"
)

func (v Verdict) Label() string {
	switch v {
	case VerdictOnTime:
		return "in tempo"
	case VerdictTight:
		return "stretto"
	case VerdictLate:
		return "tardi"
	}
	return ""
}

const tightMonths = 3

type Window struct {
	Deadline          calendar.Date `json:"deadline"`
	BuyingStart       calendar.Date `json:"buying_start"`
	DevelopmentMonths int           `json:"development_months"`
}

func (w Window) Validate() error {
	if w.Deadline.IsZero() {
		return errors.New("manca la scadenza")
	}
	if w.BuyingStart.IsZero() {
		return errors.New("manca l'inizio acquisti")
	}
	if w.DevelopmentMonths <= 0 {
		return fmt.Errorf("tempo di sviluppo di %d mesi non valido, deve essere almeno 1", w.DevelopmentMonths)
	}
	if w.BuyingStart.After(w.Deadline) {
		return fmt.Errorf("inizio acquisti %s dopo la scadenza %s", w.BuyingStart, w.Deadline)
	}
	return nil
}

func (w Window) LastUsefulStart() calendar.Date {
	return w.BuyingStart.AddMonths(-w.DevelopmentMonths)
}

// Verdict is "tardi" if the last useful start is before the report date, "stretto" from the report date
// up to and including the same day 3 months later, "in tempo" after that.
func (w Window) Verdict(reportDate calendar.Date) (Verdict, error) {
	if err := w.Validate(); err != nil {
		return "", err
	}
	lastUsefulStart := w.LastUsefulStart()
	if lastUsefulStart.Before(reportDate) {
		return VerdictLate, nil
	}
	if lastUsefulStart.After(reportDate.AddMonths(tightMonths)) {
		return VerdictOnTime, nil
	}
	return VerdictTight, nil
}
