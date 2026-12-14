package report

import (
	"bytes"
	"embed"
	"encoding/base64"
	"fmt"
	"html/template"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	textTemplate "text/template"
	"time"
	"unicode/utf8"

	"github.com/optionfactory/stan/calendar"
	"github.com/optionfactory/stan/research"
)

// HTMLFile is the name of the page in the folder of each report, next to its report.json.
const HTMLFile = "report.html"

// The colours the code writes into the SVGs; the stylesheet in the template holds the same tokens.
const (
	favorableColour   = "#1A47B0"
	middleColour      = "#8A9096"
	unfavorableColour = "#C2441A"
	secondaryInk      = "#4A5258"
	// markColour is the colour of the {} mark, in the masthead and in the favicon.
	markColour = "#EC4899"
)

// timelineWidth is the width of the timeline on the printed page, the narrowest it is drawn at:
// the labels are laid out for it, and a wider screen only spreads the dates further apart.
const (
	timelineWidth = 654
	timelineTop   = 28
	timelineRow   = 48
)

//go:embed templates
var templates embed.FS

var pageTemplate = template.Must(template.New("report.html.tmpl").
	Funcs(template.FuncMap{"numeric": numericDate, "inc": func(i int) int { return i + 1 }}).
	ParseFS(templates, "templates/report.html.tmpl"))

// PageKind is where a page in the style of the report is read: it decides where the page takes
// its fonts and its favicon from, and whether it has the top bar of the site.
type PageKind int

const (
	// StandalonePage is a file read on its own, as the archived report.html: the fonts and the
	// favicon are in the page as data: addresses, so it loads nothing, and there is no top bar,
	// whose links would lead nowhere.
	StandalonePage PageKind = iota
	// SitePage is a page of the site: the fonts are the files of [FontFiles] under /[FontsFolder]/,
	// the favicon is /[FaviconFile], and the top bar links to the list of the reports and to the
	// logout of walt.
	SitePage
)

// FontsFolder is the folder, from the root of a site, where a [SitePage] finds the fonts.
const FontsFolder = "fonts"

// FaviconFile is the path, from the root of a site, where a [SitePage] finds [Favicon].
const FaviconFile = "favicon.svg"

var fonts = []struct{ family, file, weight string }{
	{"Space Grotesk", "space-grotesk-latin.woff2", "500"},
	{"Inter", "inter-latin.woff2", "100 900"},
	{"JetBrains Mono", "jetbrains-mono-latin.woff2", "400 800"},
}

var favicon = func() []byte {
	var out bytes.Buffer
	if err := textTemplate.Must(textTemplate.ParseFS(templates, "templates/favicon.svg.tmpl")).Execute(&out, markColour); err != nil {
		panic(err)
	}
	return out.Bytes()
}()

// Favicon is the {} mark in its colour, as an SVG file.
func Favicon() []byte {
	return slices.Clone(favicon)
}

var frames = [...]Frame{
	StandalonePage: {
		Stylesheet: stylesheetWith(StandalonePage),
		Favicon:    template.URL("data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(favicon)),
	},
	SitePage: {
		Stylesheet: stylesheetWith(SitePage),
		Favicon:    "/" + FaviconFile,
		Bar:        siteBar(),
	},
}

// Frame is what a page in the style of the report has around its content: other pages in that
// style take it from here, so that there is one stylesheet and one top bar to change.
type Frame struct {
	Stylesheet template.CSS
	Favicon    template.URL
	// Bar is the top bar of the site, empty in a [StandalonePage].
	Bar template.HTML
}

// FrameOf is the frame of a page of the given kind.
func FrameOf(kind PageKind) Frame {
	return frames[kind]
}

func siteBar() template.HTML {
	var out bytes.Buffer
	if err := pageTemplate.ExecuteTemplate(&out, "bar", "/"+FaviconFile); err != nil {
		panic(err)
	}
	return template.HTML(out.String())
}

// FontFiles holds the fonts of the stylesheet and their licence, to serve under [FontsFolder].
func FontFiles() fs.FS {
	files, err := fs.Sub(templates, "templates/fonts")
	if err != nil {
		panic(err)
	}
	return files
}

// WriteHTML renders the report as a [StandalonePage] into folder/report.html, readable by its
// owner only, and returns that path: folder is the one [Save] returns, so the page sits next to its
// report.json.
func WriteHTML(folder string, r Report) (string, error) {
	content, err := RenderHTML(r, StandalonePage)
	if err != nil {
		return "", err
	}
	path := filepath.Join(folder, HTMLFile)
	if err := os.WriteFile(path, content, 0o600); err != nil {
		return "", fmt.Errorf("report %s non scritto: %w", path, err)
	}
	return path, nil
}

// RenderHTML renders the page of the report as a page of the given kind.
func RenderHTML(r Report, kind PageKind) ([]byte, error) {
	var out bytes.Buffer
	if err := pageTemplate.Execute(&out, pageOf(r, FrameOf(kind))); err != nil {
		return nil, fmt.Errorf("report HTML non generato: %w", err)
	}
	return out.Bytes(), nil
}

type page struct {
	Report
	Frame
	Title     string
	Numbers   []number
	Evolution evolution
	Cards     []themeView
	Timeline  timeline
	// Themes are the cards, then the "tardi" themes by last useful start: the order of the table and the schede.
	Themes     []themeView
	AllSources []research.Source
	UsageLine  string
}

type number struct {
	Value     int
	Label     string
	NeedsLook bool
}

type evolution struct {
	Heading string
	Text    string
}

type themeView struct {
	Theme
	Rows    []dotRow
	History string
	// Cited are the sources of the theme followed by those of its window, numbered in the scheda from 1.
	Cited            []research.Source
	DeadlineCites    []int
	BuyingCites      []int
	DevelopmentCites []int
	IdeasNote        string
}

type dotRow struct {
	Name   string
	Label  string
	Value  int
	Colour string
	Dots   []dot
}

type dot struct {
	X      int
	Filled bool
}

// timeline holds the horizontal positions as percentages of the width of the SVG, and the
// vertical ones and the lengths of the labels in pixels: on a wide screen the timeline stretches
// with the column, while its text keeps the size it has on paper.
type timeline struct {
	MinWidth   int
	Height     int
	RowsBottom int
	Years      []yearMark
	ReportX    float64
	CaptionY   int
	Rows       []timelineBar
	DateLabel  string
}

type yearMark struct {
	X    float64
	Year int
}

type timelineBar struct {
	Theme
	Label         string
	X             float64
	BarY          int
	TickTop       int
	TickBottom    int
	LabelY        int
	Width         float64
	BuyingX       float64
	ShowBuying    bool
	LabelX        float64
	LabelAnchor   string
	VerdictColour string
	// The background of the label goes from LabelX moved by BackShift pixels, for BackWidth pixels.
	BackShift float64
	BackWidth float64
	BackY     int
}

func pageOf(r Report, frame Frame) page {
	cards := r.Cards()
	var late []Theme
	for _, t := range r.Themes {
		if t.Verdict == VerdictLate {
			late = append(late, t)
		}
	}
	slices.SortStableFunc(late, func(a, b Theme) int { return compareDates(a.LastUsefulStart, b.LastUsefulStart) })

	p := page{
		Report:     r,
		Frame:      frame,
		Title:      "Stan, report " + articled("del", r.Date),
		Numbers:    numbersOf(r),
		Evolution:  evolutionOf(r),
		Timeline:   timelineOf(r),
		AllSources: r.Sources(),
		UsageLine:  usageLine(r.Usage),
	}
	for _, t := range cards {
		v := viewOf(t, r.Indicators)
		p.Cards = append(p.Cards, v)
		p.Themes = append(p.Themes, v)
	}
	for _, t := range late {
		p.Themes = append(p.Themes, viewOf(t, r.Indicators))
	}
	return p
}

func numbersOf(r Report) []number {
	c := r.Counts()
	freshLabel := "nuove questa settimana"
	if c.New == 1 {
		freshLabel = "nuova questa settimana"
	}
	return []number{
		{Value: c.OnTime, Label: "opportunità in tempo"},
		{Value: c.New, Label: freshLabel},
		{Value: c.StartingSoon, Label: fmt.Sprintf("da avviare entro %d mesi", StartingSoonMonths), NeedsLook: c.StartingSoon > 0},
	}
}

func evolutionOf(r Report) evolution {
	if r.PreviousDate.IsZero() {
		return evolution{
			Heading: "Primo report",
			Text:    "Non c'è un report precedente con cui confrontare i temi: questa settimana sono tutti nuovi.",
		}
	}
	var fresh, changed []string
	for _, t := range r.Themes {
		switch {
		case t.New():
			fresh = append(fresh, quoted(t.Title))
		case t.Previous.Verdict != t.Verdict:
			changed = append(changed, fmt.Sprintf("%s passa da %s a %s", quoted(t.Title), t.Previous.Verdict.Label(), t.Verdict.Label()))
		}
	}
	var sentences []string
	switch len(fresh) {
	case 0:
		sentences = append(sentences, "Nessun tema nuovo.")
	case 1:
		sentences = append(sentences, "Un tema è nuovo: "+fresh[0]+".")
	default:
		sentences = append(sentences, fmt.Sprintf("%d temi sono nuovi: %s.", len(fresh), joinedItalian(fresh)))
	}
	if len(changed) == 0 {
		sentences = append(sentences, "Nessun tema già presente ha cambiato verdetto.")
	} else {
		sentences = append(sentences, capitalized(strings.Join(changed, "; "))+".")
	}
	return evolution{
		Heading: "Evoluzione " + articled("dal", r.PreviousDate),
		Text:    strings.Join(sentences, " "),
	}
}

func viewOf(t Theme, indicators []Indicator) themeView {
	v := themeView{Theme: t, History: "nuovo"}
	if t.Previous != nil {
		v.History = fmt.Sprintf("nel report precedente: %s, %d punti", t.Previous.Verdict.Label(), t.Previous.Score)
	}
	for i, iv := range t.Indicators {
		name := iv.Name
		if i < len(indicators) {
			name = indicators[i].Name
		}
		row := dotRow{Name: name, Label: iv.Label, Value: iv.Value, Colour: dotColour(iv.Value)}
		for d := range 5 {
			row.Dots = append(row.Dots, dot{X: 5 + d*14, Filled: d < iv.Value})
		}
		v.Rows = append(v.Rows, row)
	}
	index := map[string]int{}
	cite := func(sources []research.Source) []int {
		var cites []int
		for _, s := range sources {
			key := normalizeURL(s.URL)
			if _, ok := index[key]; !ok {
				v.Cited = append(v.Cited, s)
				index[key] = len(v.Cited)
			}
			if !slices.Contains(cites, index[key]) {
				cites = append(cites, index[key])
			}
		}
		return cites
	}
	cite(t.Sources)
	v.DeadlineCites = cite(t.Window.Deadline.Sources)
	v.BuyingCites = cite(t.Window.BuyingStart.Sources)
	v.DevelopmentCites = cite(t.Window.Development.Sources)
	switch {
	case t.Verdict == VerdictLate && len(t.Detail.ProductIdeas) == 0:
		v.IdeasNote = "Nessuna idea di prodotto: è tardi e le fonti non mostrano domanda da chi arriva in ritardo."
	case t.Verdict == VerdictLate:
		v.IdeasNote = "Solo per la domanda di chi arriva in ritardo."
	case len(t.Detail.ProductIdeas) == 0:
		v.IdeasNote = "Nessuna idea di prodotto."
	}
	return v
}

func dotColour(value int) string {
	if value >= 4 {
		return favorableColour
	}
	if value == 3 {
		return middleColour
	}
	return unfavorableColour
}

func verdictColour(v Verdict) string {
	switch v {
	case VerdictOnTime:
		return favorableColour
	case VerdictTight:
		return unfavorableColour
	}
	return secondaryInk
}

// timelineOf lays out one bar per theme with a verdict, from its last useful start to its deadline.
// The labels are placed for [timelineWidth], the width on the printed page; the timeline can only be
// wider than that, and there a label has more room. The axis starts at the earliest last useful start, or at the report date if that comes first,
// but not more than a year before the report date, and ends five years after it.
func timelineOf(r Report) timeline {
	themes := slices.Clone(r.Themes)
	slices.SortStableFunc(themes, func(a, b Theme) int { return compareDates(a.LastUsefulStart, b.LastUsefulStart) })
	start := r.Date
	if len(themes) > 0 && themes[0].LastUsefulStart.Before(start) {
		start = themes[0].LastUsefulStart
	}
	if earliest := r.Date.AddMonths(-12); start.Before(earliest) {
		start = earliest
	}
	end := r.Date.AddMonths(60)
	span := daysBetween(start, end)
	x := func(d calendar.Date) float64 {
		return daysBetween(start, d) / span * timelineWidth
	}
	percent := func(px float64) float64 {
		return math.Round(px/timelineWidth*100*100) / 100
	}

	rowsBottom := timelineTop + len(themes)*timelineRow - 8
	tl := timeline{
		MinWidth:   timelineWidth,
		RowsBottom: rowsBottom,
		CaptionY:   rowsBottom + 14,
		Height:     rowsBottom + 18,
		ReportX:    percent(x(r.Date)),
		DateLabel:  numericDate(r.Date),
	}
	for year := start.MidnightUTC().Year() + 1; year <= end.MidnightUTC().Year(); year++ {
		tl.Years = append(tl.Years, yearMark{X: percent(x(calendar.NewDate(year, time.January, 1))), Year: year})
	}
	for i, t := range themes {
		y := timelineTop + i*timelineRow
		bar := timelineBar{
			Theme:         t,
			Label:         t.Title,
			BarY:          y + 18,
			TickTop:       y + 14,
			TickBottom:    y + 30,
			LabelY:        y + 12,
			BackY:         y,
			VerdictColour: verdictColour(t.Verdict),
		}
		// Bars running off an edge go a little past it, so their rounded end is not drawn inside.
		x0 := max(x(t.LastUsefulStart), -6)
		x1 := min(x(t.Window.Deadline.Date), timelineWidth+6)
		bar.X, bar.Width = percent(x0), percent(max(x1-x0, 0))
		if buying := t.Window.BuyingStart.Date; !buying.Before(start) && !buying.After(end) {
			bar.BuyingX, bar.ShowBuying = percent(x(buying)), true
		}
		// SVG text does not wrap: the label width is estimated from the average advance of the
		// fonts at 12px, and a title too long for the line is cut, as the table holds it whole.
		fixed := 8 + float64(utf8.RuneCountInString(t.Verdict.Label()))*6.3 + 8 + 23*7.2
		room := int((timelineWidth - 2 - fixed) / 6.6)
		if utf8.RuneCountInString(bar.Label) > room {
			bar.Label = string([]rune(bar.Label)[:room-1]) + "…"
		}
		width := float64(utf8.RuneCountInString(bar.Label))*6.6 + fixed
		labelX := max(x0, 0)
		bar.BackWidth = math.Round(width) + 6
		if labelX+width <= timelineWidth-2 {
			bar.LabelX, bar.LabelAnchor, bar.BackShift = percent(labelX), "start", -3
		} else {
			bar.LabelX, bar.LabelAnchor, bar.BackShift = percent(min(timelineWidth-2, max(x1, width))), "end", -bar.BackWidth+3
		}
		tl.Rows = append(tl.Rows, bar)
	}
	return tl
}

func daysBetween(a, b calendar.Date) float64 {
	return b.MidnightUTC().Sub(a.MidnightUTC()).Hours() / 24
}

func compareDates(a, b calendar.Date) int {
	switch {
	case a.Before(b):
		return -1
	case a.After(b):
		return 1
	}
	return 0
}

func numericDate(d calendar.Date) string {
	if d.IsZero() {
		return ""
	}
	return d.MidnightUTC().Format("02/01/2006")
}

// articled joins an Italian preposition to a written-out date, eliding it before
// the days read with a leading vowel: "del 4 dicembre", "dell'11 dicembre".
func articled(preposition string, d calendar.Date) string {
	switch d.MidnightUTC().Day() {
	case 1, 8, 11:
		return preposition + "l'" + d.Italian()
	}
	return preposition + " " + d.Italian()
}

func quoted(s string) string {
	return "“" + s + "”"
}

func capitalized(s string) string {
	first, size := utf8.DecodeRuneInString(s)
	return strings.ToUpper(string(first)) + s[size:]
}

func joinedItalian(items []string) string {
	if len(items) < 2 {
		return strings.Join(items, "")
	}
	return strings.Join(items[:len(items)-1], ", ") + " e " + items[len(items)-1]
}

func usageLine(u research.Usage) string {
	return fmt.Sprintf("Uso della settimana: %s token in ingresso, %s letti dalla cache e %s scritti in cache, %s in uscita; %s ricerche e %s letture web.",
		grouped(u.InputTokens), grouped(u.CacheReadTokens), grouped(u.CacheWriteTokens), grouped(u.OutputTokens),
		grouped(u.WebSearches), grouped(u.WebFetches))
}

// grouped writes n with the Italian thousands separator, as "1.906.240".
func grouped(n int64) string {
	digits := strconv.FormatInt(n, 10)
	var b strings.Builder
	for i, c := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	return b.String()
}

// stylesheetWith declares the three fonts, taken from where a page of the kind finds them, and
// the colour of the mark, then the rules of style.css.
func stylesheetWith(kind PageKind) template.CSS {
	var b strings.Builder
	for _, f := range fonts {
		address := "/" + FontsFolder + "/" + f.file
		if kind == StandalonePage {
			content, err := templates.ReadFile("templates/fonts/" + f.file)
			if err != nil {
				panic(err)
			}
			address = "data:font/woff2;base64," + base64.StdEncoding.EncodeToString(content)
		}
		fmt.Fprintf(&b, "@font-face { font-family: %q; src: url(%s) format(\"woff2\"); font-weight: %s; font-display: swap; }\n",
			f.family, address, f.weight)
	}
	fmt.Fprintf(&b, ":root { --mark: %s; }\n", markColour)
	rules, err := templates.ReadFile("templates/style.css")
	if err != nil {
		panic(err)
	}
	b.Write(rules)
	return template.CSS(b.String())
}
