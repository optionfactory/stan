package report

import (
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/optionfactory/stan/brief"
)

const (
	minThemes = 6
	maxThemes = 10
)

// assemble checks the synthesis output and computes the rest of the report from it.
// A theme still in proposal, with an indicator value missing, repeated, unknown or out of
// range, with incoherent dates, or left without verified sources is discarded and noted;
// so is a watch item without sources. Past [maxThemes] valid themes the last in card order
// are left out. Only a draft with no valid theme is rejected.
func assemble(d Draft, in Input) (Report, error) {
	r := Report{
		Format:  format,
		Date:    in.Date,
		Summary: d.Summary,
		Note:    researchNote(in),
	}
	for _, i := range in.Brief.Indicators {
		r.Indicators = append(r.Indicators, Indicator{Name: i.Name, Favorable: i.Favorable})
	}
	if in.History != nil {
		r.PreviousDate = in.History.Date
	}

	var themes []Theme
	for _, td := range d.Themes {
		if td.Status == StatusProposed {
			slog.Warn("theme discarded: its regulation is still in proposal", "theme", td.Title)
			r.Note = append(r.Note, fmt.Sprintf("tema %q scartato: la sua normativa è ancora in proposta, senza una scadenza certa", td.Title))
			continue
		}
		indicators, err := orderedIndicators(td.Indicators, in.Brief.Indicators)
		if err != nil {
			slog.Warn("theme discarded: invalid indicator values", "theme", td.Title, "error", err)
			r.Note = append(r.Note, fmt.Sprintf("tema %q scartato: %v", td.Title, err))
			continue
		}
		td.Indicators = indicators
		window := td.Window.Window()
		verdict, err := window.Verdict(in.Date)
		if err != nil {
			slog.Warn("theme discarded: invalid development window", "theme", td.Title, "error", err)
			r.Note = append(r.Note, fmt.Sprintf("tema %q scartato: %v", td.Title, err))
			continue
		}
		t := Theme{ThemeDraft: td, LastUsefulStart: window.LastUsefulStart(), Verdict: verdict}
		for _, v := range indicators {
			t.Score += v.Value
		}
		themes = append(themes, t)
	}

	verified := verifiedURLsOf(in)
	previous := map[string]*HistoryTheme{}
	if in.History != nil {
		for _, h := range in.History.Themes {
			previous[h.ID] = &h
		}
	}
	ids := map[string]bool{}
	// Kept by theme id and noted only for the themes that stay, after the cap below.
	removedSources := map[string][]string{}
	for _, t := range themes {
		// A discarded item gets one line in the note, not one per source removed.
		var removed []string
		theme := fmt.Sprintf("tema %q", t.Title)
		t.Sources = verified.keep(t.Sources, "dal "+theme, &removed)
		t.Window.Deadline.Sources = verified.keep(t.Window.Deadline.Sources, "dalla scadenza del "+theme, &removed)
		t.Window.BuyingStart.Sources = verified.keep(t.Window.BuyingStart.Sources, "dall'inizio acquisti del "+theme, &removed)
		t.Window.Development.Sources = verified.keep(t.Window.Development.Sources, "dal tempo di sviluppo del "+theme, &removed)
		if len(t.Sources) == 0 {
			slog.Warn("theme discarded: no verified source left", "theme", t.Title)
			r.Note = append(r.Note, fmt.Sprintf("tema %q scartato: nessuna delle sue fonti è tra quelle restituite dalle ricerche", t.Title))
			continue
		}
		if t.Evolution != "" {
			t.Previous = previous[t.Evolution]
			if t.Previous == nil {
				slog.Warn("evolution cites an id not in the previous report: theme marked as new", "theme", t.Title, "evolution", t.Evolution)
				t.Evolution = ""
			}
		}
		// Ids are anchors in the page and keys in the history, so two themes cannot share one.
		id := t.ID
		for n := 2; ids[t.ID]; n++ {
			t.ID = fmt.Sprintf("%s-%d", id, n)
		}
		ids[t.ID] = true
		removedSources[t.ID] = removed
		r.Themes = append(r.Themes, t)
	}
	slices.SortStableFunc(r.Themes, compareThemes)
	if len(r.Themes) == 0 {
		return Report{}, fmt.Errorf("il risultato della sintesi è stato respinto: nessuno dei suoi %d temi è valido", len(d.Themes))
	}
	if len(r.Themes) > maxThemes {
		for _, t := range r.Themes[maxThemes:] {
			slog.Warn("theme left out: more valid themes than the maximum", "theme", t.Title, "max", maxThemes)
			r.Note = append(r.Note, fmt.Sprintf("tema %q lasciato fuori: la sintesi ha dato più di %d temi validi e questo è tra gli ultimi per verdetto e punteggio", t.Title, maxThemes))
		}
		r.Themes = r.Themes[:maxThemes]
	}
	for _, t := range r.Themes {
		r.Note = append(r.Note, removedSources[t.ID]...)
	}
	if r.BelowMinimum() {
		slog.Warn("fewer valid themes than the minimum", "themes", len(r.Themes), "min", minThemes)
		r.Note = append(r.Note, fmt.Sprintf("solo %d temi validi questa settimana, ne servirebbero almeno %d", len(r.Themes), minThemes))
	}

	for _, w := range d.Watch {
		var removed []string
		w.Sources = verified.keep(w.Sources, fmt.Sprintf("dalla voce da monitorare %q", w.Title), &removed)
		if len(w.Sources) == 0 {
			slog.Warn("watch item discarded: no verified source left", "item", w.Title)
			r.Note = append(r.Note, fmt.Sprintf("voce da monitorare %q scartata: nessuna delle sue fonti è tra quelle restituite dalle ricerche", w.Title))
			continue
		}
		r.Note = append(r.Note, removed...)
		r.Watch = append(r.Watch, w)
	}
	return r, nil
}

// orderedIndicators returns one value per indicator of the brief, in its order and with its names.
// Its error lists every problem on one line, as the note of the report has one line per theme.
func orderedIndicators(values []IndicatorValue, indicators []brief.Indicator) ([]IndicatorValue, error) {
	byName := map[string]IndicatorValue{}
	var problems []string
	for _, v := range values {
		key := strings.ToLower(strings.TrimSpace(v.Name))
		if _, repeated := byName[key]; repeated {
			problems = append(problems, fmt.Sprintf("l'indicatore %q ha più di un valore", v.Name))
		}
		byName[key] = v
	}
	var ordered []IndicatorValue
	for _, i := range indicators {
		key := strings.ToLower(i.Name)
		v, found := byName[key]
		delete(byName, key)
		if !found {
			problems = append(problems, fmt.Sprintf("manca il valore dell'indicatore %q", i.Name))
			continue
		}
		if v.Value < 1 || v.Value > 5 {
			problems = append(problems, fmt.Sprintf("l'indicatore %q ha valore %d, deve essere tra 1 e 5", i.Name, v.Value))
			continue
		}
		v.Name = i.Name
		ordered = append(ordered, v)
	}
	for _, v := range byName {
		problems = append(problems, fmt.Sprintf("l'indicatore %q non è tra quelli del brief", v.Name))
	}
	if len(problems) > 0 {
		return nil, errors.New(strings.Join(problems, "; "))
	}
	return ordered, nil
}

// researchNote lists, in Italian, the research calls that failed and the news they dropped.
func researchNote(in Input) []string {
	var note []string
	for _, n := range in.News {
		if n.Err != nil {
			note = append(note, fmt.Sprintf("ricerca delle notizie su %q non riuscita: %v", n.Topic, n.Err))
		}
		note = append(note, n.Dropped...)
	}
	for _, r := range in.Radar {
		if r.Err == nil {
			continue
		}
		kind := "ricerca sulla normativa"
		if r.Discovery {
			kind = "ricerca di temi nuovi"
		}
		note = append(note, fmt.Sprintf("%s %q non riuscita: %v", kind, r.Topic, r.Err))
	}
	return note
}
