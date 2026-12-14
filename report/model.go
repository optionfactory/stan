package report

import (
	"cmp"
	"slices"

	"github.com/optionfactory/stan/calendar"
	"github.com/optionfactory/stan/research"
)

// format is the version of the report.json layout. A reader of the archive refuses a
// higher one; a change that older files cannot be read with raises it.
const format = 1

// Report is what report.json holds: the fields the synthesis wrote, checked, next to the
// ones the code computed. The cards, the table, the timeline and the list of all sources
// are not stored: they follow from the themes.
type Report struct {
	Format int           `json:"format"`
	Date   calendar.Date `json:"date"`
	// PreviousDate is the date of the report the themes were compared with; zero for the first report.
	PreviousDate calendar.Date `json:"previous_date,omitzero"`
	// Indicators are those of the brief, in its order; every theme has one value per indicator, in the same order.
	Indicators []Indicator `json:"indicators"`
	Summary    string      `json:"summary"`
	// Themes are ordered by verdict and then by score, "tardi" ones included.
	Themes []Theme     `json:"themes"`
	Watch  []WatchItem `json:"watch"`
	// Note lists, in Italian, the failed searches, the dropped news, the removed sources, the discarded or
	// left out items, and a count of themes below the minimum.
	Note  []string       `json:"note"`
	Usage research.Usage `json:"usage"`
}

type Indicator struct {
	Name      string `json:"name"`
	Favorable string `json:"favorable"`
}

// Theme is a theme the synthesis drafted, with what the code computed from it.
type Theme struct {
	ThemeDraft
	LastUsefulStart calendar.Date `json:"last_useful_start"`
	Verdict         Verdict       `json:"verdict"`
	// Score is the sum of the indicator values.
	Score int `json:"score"`
	// Previous is the theme of the previous report this one continues; nil for a new theme.
	Previous *HistoryTheme `json:"previous,omitempty"`
}

func (t Theme) New() bool {
	return t.Previous == nil
}

// Draft is what the synthesis returns: its type gives the JSON schema of the call.
type Draft struct {
	Summary string       `json:"summary"`
	Themes  []ThemeDraft `json:"themes"`
	Watch   []WatchItem  `json:"watch"`
}

// RegulationStatus is the status of a theme's regulation, a stable slug like the verdict.
type RegulationStatus string

const (
	StatusProposed RegulationStatus = "proposta"
	StatusAdopted  RegulationStatus = "adottata"
	StatusApplying RegulationStatus = "in-applicazione"
	// StatusNone is a theme that does not come from a regulation, such as a call for tenders.
	StatusNone RegulationStatus = "nessuna"
)

func (s RegulationStatus) Label() string {
	switch s {
	case StatusProposed:
		return "in proposta"
	case StatusAdopted:
		return "adottata"
	case StatusApplying:
		return "in applicazione"
	case StatusNone:
		return "nessuna normativa"
	}
	return ""
}

type ThemeDraft struct {
	ID         string            `json:"id" jsonschema:"pattern=^[a-z0-9]+(-[a-z0-9]+)*$"`
	Title      string            `json:"title"`
	Status     RegulationStatus  `json:"status" jsonschema:"enum=adottata,enum=in-applicazione,enum=nessuna,enum=proposta"`
	Indicators []IndicatorValue  `json:"indicators"`
	Window     WindowEstimate    `json:"window"`
	Detail     Detail            `json:"detail"`
	Sources    []research.Source `json:"sources"`
	// Evolution is the id of the theme of the previous report this one continues, empty for none.
	// The code clears it when the previous report has no theme with that id.
	Evolution string `json:"evolution" jsonschema:"pattern=^([a-z0-9]+(-[a-z0-9]+)*)?$"`
}

type IndicatorValue struct {
	Name  string `json:"name"`
	Value int    `json:"value" jsonschema:"enum=1,enum=2,enum=3,enum=4,enum=5"`
	Label string `json:"label"`
}

// WindowEstimate is the model's estimate of a theme's development window, each part with its reason.
type WindowEstimate struct {
	Deadline    DateEstimate        `json:"deadline"`
	BuyingStart DateEstimate        `json:"buying_start"`
	Development DevelopmentEstimate `json:"development"`
}

type DateEstimate struct {
	Date    calendar.Date     `json:"date"`
	Reason  string            `json:"reason"`
	Sources []research.Source `json:"sources"`
}

// DevelopmentEstimate may have no sources: its reason usually quotes the "Tempi" section of the brief.
type DevelopmentEstimate struct {
	Months  int               `json:"months"`
	Reason  string            `json:"reason"`
	Sources []research.Source `json:"sources"`
}

func (w WindowEstimate) Window() Window {
	return Window{Deadline: w.Deadline.Date, BuyingStart: w.BuyingStart.Date, DevelopmentMonths: w.Development.Months}
}

// Detail is the theme's section of the report ("scheda"); its sources are those of the theme.
type Detail struct {
	// What says in 3-5 lines what the regulation asks or what the opportunity is, who is obliged, and its status.
	What string `json:"what"`
	// WhyUs says why it concerns the company, against the strengths and customers of the brief.
	WhyUs        string        `json:"why_us"`
	ProductIdeas []ProductIdea `json:"product_ideas"`
}

type ProductIdea struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

// WatchItem is a regulation still in proposal ("da monitorare"): it has no certain deadline and so no verdict.
type WatchItem struct {
	Title         string        `json:"title"`
	Summary       string        `json:"summary"`
	EstimatedDate calendar.Date `json:"estimated_date"`
	// Condition is what would make the date certain, such as the final vote of an act.
	Condition string            `json:"condition"`
	Sources   []research.Source `json:"sources"`
}

// BelowMinimum tells a report that came out with fewer valid themes than the synthesis is asked for:
// the run ends as partial, like one with failed searches.
func (r Report) BelowMinimum() bool {
	return len(r.Themes) < minThemes
}

// Cards are the themes the company is in time for, "in tempo" then "stretto", each by descending score.
func (r Report) Cards() []Theme {
	var cards []Theme
	for _, t := range r.Themes {
		if t.Verdict == VerdictOnTime || t.Verdict == VerdictTight {
			cards = append(cards, t)
		}
	}
	slices.SortStableFunc(cards, compareThemes)
	return cards
}

// Counts are the three numbers of the week, shown in the report masthead and in the list of the site.
type Counts struct {
	// OnTime are the cards with verdict "in tempo".
	OnTime int
	// New are the cards whose theme was not in the previous report.
	New int
	// StartingSoon are the cards whose last useful start falls within StartingSoonMonths of the report date.
	StartingSoon int
}

const StartingSoonMonths = 6

func (r Report) Counts() Counts {
	var c Counts
	soon := r.Date.AddMonths(StartingSoonMonths)
	for _, t := range r.Cards() {
		if t.Verdict == VerdictOnTime {
			c.OnTime++
		}
		if t.New() {
			c.New++
		}
		if !t.LastUsefulStart.After(soon) {
			c.StartingSoon++
		}
	}
	return c
}

// Sources are every source of the report, each URL once, in order of appearance.
func (r Report) Sources() []research.Source {
	seen := map[string]bool{}
	var all []research.Source
	add := func(sources []research.Source) {
		for _, s := range sources {
			key := normalizeURL(s.URL)
			if !seen[key] {
				seen[key] = true
				all = append(all, s)
			}
		}
	}
	for _, t := range r.Themes {
		add(t.Sources)
		add(t.Window.Deadline.Sources)
		add(t.Window.BuyingStart.Sources)
		add(t.Window.Development.Sources)
	}
	for _, w := range r.Watch {
		add(w.Sources)
	}
	return all
}

func compareThemes(a, b Theme) int {
	return cmp.Or(cmp.Compare(verdictRank(a.Verdict), verdictRank(b.Verdict)), cmp.Compare(b.Score, a.Score))
}

func verdictRank(v Verdict) int {
	switch v {
	case VerdictOnTime:
		return 0
	case VerdictTight:
		return 1
	case VerdictLate:
		return 2
	}
	return 3
}

// History is the compact extract of the previous report given to the synthesis.
type History struct {
	Date   calendar.Date  `json:"date"`
	Themes []HistoryTheme `json:"themes"`
}

type HistoryTheme struct {
	ID              string           `json:"id"`
	Title           string           `json:"title"`
	Status          RegulationStatus `json:"status"`
	Score           int              `json:"score"`
	Deadline        calendar.Date    `json:"deadline"`
	BuyingStart     calendar.Date    `json:"buying_start"`
	LastUsefulStart calendar.Date    `json:"last_useful_start"`
	Verdict         Verdict          `json:"verdict"`
}
