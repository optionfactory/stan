package report

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/optionfactory/stan/brief"
	"github.com/optionfactory/stan/calendar"
	"github.com/optionfactory/stan/research"
)

func TestAssemble(t *testing.T) {
	reportDate := calendar.NewDate(2026, time.December, 18)
	onTime := calendar.NewDate(2028, time.January, 1)
	tight := calendar.NewDate(2027, time.August, 1)
	late := calendar.NewDate(2027, time.March, 1)
	theme := func(id string, buyingStart calendar.Date, value int, urls ...string) ThemeDraft {
		var sources []research.Source
		for _, u := range urls {
			sources = append(sources, research.Source{Title: u, URL: u})
		}
		return ThemeDraft{
			ID:     id,
			Title:  id,
			Status: StatusAdopted,
			Indicators: []IndicatorValue{
				{Name: "Concorrenza", Value: value, Label: "x"},
				{Name: "Rischio", Value: value, Label: "x"},
			},
			Window: WindowEstimate{
				Deadline:    DateEstimate{Date: calendar.NewDate(2029, time.January, 1)},
				BuyingStart: DateEstimate{Date: buyingStart},
				Development: DevelopmentEstimate{Months: 6},
			},
			Sources: sources,
		}
	}
	input := Input{
		Brief: brief.Brief{Indicators: []brief.Indicator{{Name: "Rischio", Favorable: "basso"}, {Name: "Concorrenza", Favorable: "poca"}}},
		Date:  reportDate,
		News:  []research.NewsResult{{Topic: "farmacie", URLs: []string{"https://www.example.it/ok"}}},
		History: &History{Date: reportDate.AddDays(-7), Themes: []HistoryTheme{
			{ID: "fse", Title: "Fascicolo Sanitario Elettronico", Score: 7},
		}},
	}
	ok := "http://WWW.example.it/ok/"
	draft := Draft{Themes: []ThemeDraft{
		theme("a", onTime, 3, ok),
		theme("b", tight, 5, ok),
		theme("c", onTime, 4, ok),
		theme("d", late, 5, ok),
		theme("e", tight, 2, ok),
		theme("f", onTime, 1, ok),
		theme("g", late, 4, ok),
	}}

	t.Run("a theme with buying start after its deadline is discarded and noted", func(t *testing.T) {
		d := Draft{Themes: slices.Clone(draft.Themes)}
		d.Themes[2] = theme("c", calendar.NewDate(2030, time.January, 1), 4, ok)
		r, err := assemble(d, input)
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Themes) != 6 || slices.ContainsFunc(r.Themes, func(th Theme) bool { return th.ID == "c" }) {
			t.Errorf("%d themes after the check, want the 6 other than c", len(r.Themes))
		}
		if len(r.Note) != 1 || !strings.Contains(r.Note[0], `tema "c" scartato`) || !strings.Contains(r.Note[0], "dopo la scadenza") {
			t.Errorf("note %q, want one line on the discarded theme", r.Note)
		}
		if r.BelowMinimum() {
			t.Error("6 valid themes flagged as below the minimum")
		}
	})

	t.Run("4 valid themes come out flagged as below the minimum", func(t *testing.T) {
		r, err := assemble(Draft{Themes: draft.Themes[:4]}, input)
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Themes) != 4 || !r.BelowMinimum() {
			t.Errorf("%d themes, below the minimum %v", len(r.Themes), r.BelowMinimum())
		}
		if !slices.ContainsFunc(r.Note, func(n string) bool { return strings.Contains(n, "solo 4 temi validi") }) {
			t.Errorf("note %q does not say there are only 4 themes", r.Note)
		}
	})

	t.Run("11 valid themes become 10, the last in card order noted as left out", func(t *testing.T) {
		d := Draft{Themes: []ThemeDraft{theme("last", late, 1, ok)}}
		for _, id := range []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j"} {
			d.Themes = append(d.Themes, theme(id, onTime, 3, ok))
		}
		r, err := assemble(d, input)
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Themes) != 10 || slices.ContainsFunc(r.Themes, func(th Theme) bool { return th.ID == "last" }) {
			t.Errorf("%d themes, want 10 without the late one", len(r.Themes))
		}
		if len(r.Note) != 1 || !strings.Contains(r.Note[0], `tema "last" lasciato fuori`) {
			t.Errorf("note %q, want one line on the theme left out", r.Note)
		}
	})

	t.Run("a draft with no valid theme is rejected", func(t *testing.T) {
		if _, err := assemble(Draft{Themes: []ThemeDraft{theme("a", onTime, 6, ok)}}, input); err == nil {
			t.Error("a draft whose only theme has a value of 6 accepted")
		}
	})

	t.Run("an evolution citing an id absent from the history becomes new", func(t *testing.T) {
		d := Draft{Themes: slices.Clone(draft.Themes)}
		d.Themes[0].Evolution = "fse"
		d.Themes[1].Evolution = "made-up"
		r, err := assemble(d, input)
		if err != nil {
			t.Fatal(err)
		}
		for _, th := range r.Themes {
			switch th.ID {
			case "a":
				if th.New() || th.Previous.Score != 7 {
					t.Errorf("theme continuing fse: %+v", th.Previous)
				}
			case "b":
				if !th.New() || th.Evolution != "" {
					t.Errorf("theme citing an unknown id is not new: evolution %q", th.Evolution)
				}
			}
		}
	})

	t.Run("unverified sources are removed and items left without sources discarded", func(t *testing.T) {
		d := Draft{Themes: slices.Clone(draft.Themes)}
		d.Themes[0] = theme("a", onTime, 3, ok, "https://www.example.it/invented")
		d.Themes[1] = theme("b", tight, 5, "https://www.example.it/invented")
		d.Watch = []WatchItem{{Title: "proposta", Sources: []research.Source{{URL: "https://other.example.it/"}}}}
		r, err := assemble(d, input)
		if err != nil {
			t.Fatal(err)
		}
		ids := []string{}
		for _, th := range r.Themes {
			ids = append(ids, th.ID)
			if th.ID == "a" && len(th.Sources) != 1 {
				t.Errorf("theme a sources %v, want only the verified one", th.Sources)
			}
		}
		if slices.Contains(ids, "b") || !slices.Contains(ids, "a") || len(r.Watch) != 0 {
			t.Errorf("themes %v and watch %v after the check", ids, r.Watch)
		}
		if len(r.Note) != 3 {
			t.Errorf("note %q, want a removed source, a discarded theme and a discarded watch item", r.Note)
		}
	})

	t.Run("cards are sorted by verdict then score, none late", func(t *testing.T) {
		r, err := assemble(draft, input)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, c := range r.Cards() {
			got = append(got, c.ID)
		}
		if want := []string{"c", "a", "f", "b", "e"}; !slices.Equal(got, want) {
			t.Errorf("cards %v, want %v", got, want)
		}
	})
}
