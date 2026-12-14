package report

import (
	"encoding/base64"
	"encoding/xml"
	"errors"
	"html"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/optionfactory/stan/calendar"
	"github.com/optionfactory/stan/research"
)

func TestWriteHTML(t *testing.T) {
	reportDate := calendar.NewDate(2026, time.December, 18)
	indicators := []Indicator{{Name: "Rischio", Favorable: "basso"}, {Name: "Concorrenza", Favorable: "poca"}, {Name: "Ampiezza del mercato", Favorable: "europeo"}}
	theme := func(id, title string, deadline, buyingStart calendar.Date, months int, values ...int) Theme {
		td := ThemeDraft{
			ID:     id,
			Title:  title,
			Status: StatusAdopted,
			Window: WindowEstimate{
				Deadline:    DateEstimate{Date: deadline, Reason: "data di applicazione", Sources: []research.Source{{Title: "EUR-Lex", URL: "https://eur-lex.europa.eu/" + id}}},
				BuyingStart: DateEstimate{Date: buyingStart, Reason: "un anno prima, come nel brief"},
				Development: DevelopmentEstimate{Months: months, Reason: "come nel brief"},
			},
			Detail:  Detail{What: "Cosa chiede.", WhyUs: "Perché ci riguarda.", ProductIdeas: []ProductIdea{{Title: "Modulo", Description: "Un modulo."}}},
			Sources: []research.Source{{Title: "Fonte " + id, URL: "https://example.eu/" + id}},
		}
		th := Theme{ThemeDraft: td, LastUsefulStart: td.Window.Window().LastUsefulStart()}
		verdict, err := td.Window.Window().Verdict(reportDate)
		if err != nil {
			t.Fatal(err)
		}
		th.Verdict = verdict
		for i, v := range values {
			th.Indicators = append(th.Indicators, IndicatorValue{Name: indicators[i].Name, Value: v, Label: "etichetta"})
			th.Score += v
		}
		return th
	}
	date := calendar.NewDate
	r := Report{
		Format:       format,
		Date:         reportDate,
		PreviousDate: reportDate.AddDays(-7),
		Indicators:   indicators,
		Summary:      "Sintesi della settimana.",
		Themes: []Theme{
			theme("ehds", "Gestionali certificati per l'EHDS", date(2029, time.March, 26), date(2028, time.March, 26), 10, 4, 5, 3),
			theme("cra", "Kit di conformità al Cyber Resilience Act", date(2027, time.December, 11), date(2027, time.June, 11), 4, 5, 5, 5),
			theme("nis2", "NIS2 <script>alert(1)</script>", date(2027, time.October, 31), date(2026, time.October, 31), 6, 3, 1, 2),
			theme("referti", "Referti di laboratorio in formato europeo", date(2031, time.March, 26), date(2029, time.September, 26), 12, 4, 4, 2),
			theme("fse", "FSE 2.0 per le strutture private", date(2028, time.June, 30), date(2027, time.June, 30), 6, 4, 4, 4),
			theme("eaa", "Accessibilità EAA dei servizi in essere", date(2030, time.June, 28), date(2026, time.June, 28), 6, 3, 2, 4),
			theme("catalogo", "Catalogo dei dati per l'uso secondario", date(2029, time.March, 26), date(2028, time.March, 26), 8, 5, 5, 4),
		},
		Watch: []WatchItem{{Title: "Foglietto illustrativo elettronico", Summary: "Riforma farmaceutica UE.", EstimatedDate: date(2028, time.December, 1), Condition: "pubblicazione in Gazzetta", Sources: []research.Source{{Title: "Commissione", URL: "https://health.ec.europa.eu/pharma"}}}},
		Note:  []string{"ricerca \"bandi\" fallita"},
		Usage: research.Usage{InputTokens: 412880, CacheReadTokens: 1906240, WebSearches: 142},
	}

	folder := t.TempDir()
	if _, err := WriteHTML(folder, r); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filepath.Join(folder, "report.html"))
	if err != nil {
		t.Fatal(err)
	}
	page := string(content)

	t.Run("every SVG is valid XML", func(t *testing.T) {
		svgs := regexp.MustCompile(`(?s)<svg.*?</svg>`).FindAllString(page, -1)
		if len(svgs) == 0 {
			t.Fatal("no SVG in the page")
		}
		for _, svg := range svgs {
			decoder := xml.NewDecoder(strings.NewReader(svg))
			for {
				_, err := decoder.Token()
				if errors.Is(err, io.EOF) {
					break
				}
				if err != nil {
					t.Fatalf("invalid XML: %v\n%s", err, svg)
				}
			}
		}
	})

	t.Run("cards come by verdict then score, none late, one dot row per indicator", func(t *testing.T) {
		cards := regexp.MustCompile(`(?s)<article class="card ([a-z-]+)" data-theme="([a-z0-9-]+)">(.*?)</article>`).FindAllStringSubmatch(page, -1)
		var ids []string
		for _, card := range cards {
			ids = append(ids, card[2])
			if card[1] == string(VerdictLate) {
				t.Errorf("card %s is %q", card[2], card[1])
			}
			rows := regexp.MustCompile(`(?s)<svg class="dots".*?</svg><span><span class="name">([^<]*)</span>`).FindAllStringSubmatch(card[3], -1)
			var names []string
			for _, row := range rows {
				names = append(names, row[1])
			}
			if want := []string{"Rischio", "Concorrenza", "Ampiezza del mercato"}; !slices.Equal(names, want) {
				t.Errorf("card %s has rows %q, want %q", card[2], names, want)
			}
		}
		if want := []string{"catalogo", "ehds", "referti", "cra", "fse"}; !slices.Equal(ids, want) {
			t.Errorf("cards %q, want %q", ids, want)
		}
		fse := cards[4][3]
		if filled := strings.Count(fse, `r="5"`); filled != 12 {
			t.Errorf("card fse has %d filled dots, want 12 (4+4+4)", filled)
		}
	})

	t.Run("timeline bars go from the last useful start to the deadline", func(t *testing.T) {
		var svg struct {
			Years []struct {
				Class string `xml:"class,attr"`
				X     string `xml:"x,attr"`
				Text  string `xml:",chardata"`
			} `xml:"text"`
			Bars []struct {
				Theme string `xml:"data-theme,attr"`
				Rects []struct {
					Class string `xml:"class,attr"`
					X     string `xml:"x,attr"`
					Width string `xml:"width,attr"`
				} `xml:"rect"`
				Label []string `xml:"text>tspan"`
			} `xml:"g"`
		}
		figure := regexp.MustCompile(`(?s)<figure class="timeline">\s*(<svg.*?</svg>)`).FindStringSubmatch(page)
		if figure == nil {
			t.Fatal("no timeline")
		}
		if err := xml.Unmarshal([]byte(figure[1]), &svg); err != nil {
			t.Fatal(err)
		}
		// The positions along the time axis are percentages of the width.
		percent := func(attribute string) float64 {
			value, err := strconv.ParseFloat(strings.TrimSuffix(attribute, "%"), 64)
			if err != nil || !strings.HasSuffix(attribute, "%") {
				t.Fatalf("%q is not a percentage", attribute)
			}
			return value
		}
		// Every 1 January is a grid line with its year: the scale is read from the first and the last.
		var yearX []float64
		var years []int
		for _, text := range svg.Years {
			if text.Class == "axis" {
				year, _ := strconv.Atoi(text.Text)
				years = append(years, year)
				yearX = append(yearX, percent(text.X))
			}
		}
		first := calendar.NewDate(years[0], time.January, 1)
		pixelsPerDay := (yearX[len(yearX)-1] - yearX[0]) / daysBetween(first, calendar.NewDate(years[len(years)-1], time.January, 1))
		x := func(d calendar.Date) float64 { return yearX[0] + daysBetween(first, d)*pixelsPerDay }

		if len(svg.Bars) != len(r.Themes) {
			t.Fatalf("%d bars, want one per theme (%d)", len(svg.Bars), len(r.Themes))
		}
		for _, bar := range svg.Bars {
			i := slices.IndexFunc(r.Themes, func(th Theme) bool { return th.ID == bar.Theme })
			th := r.Themes[i]
			var start, width float64
			for _, rect := range bar.Rects {
				if rect.Class != "ground" {
					start, width = percent(rect.X), percent(rect.Width)
				}
			}
			if from := x(th.LastUsefulStart); math.Abs(start-from) > 0.1 {
				t.Errorf("bar %s starts at %.2f%%, its last useful start %s is at %.2f%%", th.ID, start, th.LastUsefulStart, from)
			}
			if to := x(th.Window.Deadline.Date); math.Abs(start+width-to) > 0.1 {
				t.Errorf("bar %s ends at %.2f%%, its deadline %s is at %.2f%%", th.ID, start+width, th.Window.Deadline.Date, to)
			}
			if want := numericDate(th.LastUsefulStart) + " – " + numericDate(th.Window.Deadline.Date); !slices.Contains(bar.Label, want) {
				t.Errorf("bar %s is labelled %q, want the dates %q", th.ID, bar.Label, want)
			}
		}
	})

	t.Run("the archived page has no link into the site and carries its favicon", func(t *testing.T) {
		if strings.Contains(page, "/logout") || strings.Contains(page, `href="/"`) {
			t.Error("the archived page links into the site, where a file opened on its own leads nowhere")
		}
		icon := regexp.MustCompile(`<link rel="icon" type="image/svg\+xml" href="([^"]*)">`).FindStringSubmatch(page)
		if want := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(Favicon()); icon == nil || html.UnescapeString(icon[1]) != want {
			t.Error("the archived page does not embed the favicon as a data: address")
		}
	})

	t.Run("an estimated date to monitor is written as month and year", func(t *testing.T) {
		if !strings.Contains(page, `<time datetime="2028-12">dicembre 2028</time>`) || strings.Contains(page, "01/12/2028") {
			t.Error("the estimated date of the item to monitor is not written as \"dicembre 2028\"")
		}
	})

	t.Run("text written by the model is escaped", func(t *testing.T) {
		if strings.Contains(page, "<script") {
			t.Error("a <script> from a theme title reached the page as markup")
		}
		if !strings.Contains(page, "NIS2 &lt;script&gt;") {
			t.Error("the theme title with <script> is not in the page, escaped")
		}
	})

	t.Run("a first report with no cards, nothing to monitor and no note says so", func(t *testing.T) {
		empty := Report{Date: reportDate, Indicators: indicators, Themes: []Theme{r.Themes[2], r.Themes[5]}}
		folder := t.TempDir()
		if _, err := WriteHTML(folder, empty); err != nil {
			t.Fatal(err)
		}
		content, err := os.ReadFile(filepath.Join(folder, "report.html"))
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"Primo report", "Nessun tema ha una finestra ancora aperta", "Nessuna normativa da monitorare", "Nessuna ricerca fallita"} {
			if !strings.Contains(string(content), want) {
				t.Errorf("the page does not say %q", want)
			}
		}
	})
}

func TestFaviconIsThePinkMarkOfTheMasthead(t *testing.T) {
	var svg struct {
		Paths []struct {
			Fill string `xml:"fill,attr"`
		} `xml:"g>path"`
	}
	if err := xml.Unmarshal(Favicon(), &svg); err != nil {
		t.Fatal(err)
	}
	if len(svg.Paths) != 2 {
		t.Fatalf("%d paths, want the two braces", len(svg.Paths))
	}
	for _, path := range svg.Paths {
		if path.Fill != "#EC4899" {
			t.Errorf("a brace is filled with %q, want #EC4899", path.Fill)
		}
	}
	if !strings.Contains(string(FrameOf(StandalonePage).Stylesheet), "--mark: #EC4899;") {
		t.Error("the mark of the masthead is not in the colour of the favicon")
	}
}
