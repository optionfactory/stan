package brief

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
)

type Brief struct {
	WhoWeAre    string
	Strengths   string
	Interests   string
	Timing      string
	News        []string
	Regulations []string
	Discovery   []string
	Indicators  []Indicator
}

type Indicator struct {
	Name      string
	Favorable string
}

const (
	whoWeAre    = "Chi siamo"
	strengths   = "Punti di forza"
	interests   = "Cosa ci interessa"
	timing      = "Tempi"
	news        = "Notizie da cercare"
	regulations = "Normative da seguire"
	discovery   = "Ricerche per scoprire temi nuovi"
	indicators  = "Indicatori delle card"
)

var sections = []struct {
	title string
	list  bool
	write string
}{
	{whoWeAre, false, "chi è l'azienda, cosa fa e per quali clienti"},
	{strengths, false, "cosa l'azienda sa fare meglio: competenze, certificazioni, integrazioni già attive"},
	{interests, false, "che tipo di opportunità cercare e quali escludere"},
	{timing, false, "quanto serve per portare un prodotto sul mercato e quanto prima di una scadenza i clienti iniziano a comprare"},
	{news, true, `i settori o i temi di cui cercare le notizie della settimana, uno per punto, ogni punto su una riga che comincia con "- "`},
	{regulations, true, `le normative da seguire, una per punto, ogni punto su una riga che comincia con "- "`},
	{discovery, true, `le ricerche per scoprire scadenze e obblighi nuovi, una per punto, ogni punto su una riga che comincia con "- "`},
	{indicators, true, `gli indicatori delle card, uno per punto, nella forma "- Nome: favorevole se ...", ad esempio "- Rischio: favorevole se basso"`},
}

const developmentWindow = "Finestra di sviluppo"

var comments = regexp.MustCompile(`(?s)<!--.*?-->`)

func Load(path string) (Brief, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return Brief{}, fmt.Errorf("brief %s non leggibile: %w", path, err)
	}
	b, err := parse(string(content))
	if err != nil {
		return Brief{}, fmt.Errorf("il brief %s va corretto:\n%w", path, err)
	}
	return b, nil
}

func parse(text string) (Brief, error) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = comments.ReplaceAllString(text, "")
	var problems []error
	if strings.Contains(text, "<!--") {
		problems = append(problems, errors.New(`un commento che si apre con "<!--" non è chiuso: chiudilo con "-->"`))
	}

	bodies := map[string][]string{}
	var current string
	ignoring := false
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") && !strings.HasPrefix(trimmed, "##") {
			written := strings.TrimSpace(strings.TrimPrefix(trimmed, "#"))
			title, known := canonicalTitle(written)
			_, duplicate := bodies[title]
			switch {
			case !known:
				allowed := make([]string, len(sections))
				for i, s := range sections {
					allowed[i] = fmt.Sprintf("%q", "# "+s.title)
				}
				problems = append(problems, fmt.Errorf(
					"il titolo %q non è una sezione del brief: se è un errore di battitura correggilo, altrimenti sposta il testo in una di queste sezioni: %s",
					"# "+written, strings.Join(allowed, ", ")))
				ignoring = true
			case duplicate:
				problems = append(problems, fmt.Errorf("la sezione %q compare due volte: riunisci il testo sotto un solo titolo", "# "+title))
				ignoring = true
			default:
				current = title
				bodies[title] = []string{}
				ignoring = false
			}
			continue
		}
		if ignoring {
			continue
		}
		if current == "" {
			if trimmed != "" {
				problems = append(problems, fmt.Errorf("c'è del testo prima del primo titolo (%q): spostalo dentro una sezione", trimmed))
				ignoring = true
			}
			continue
		}
		bodies[current] = append(bodies[current], line)
	}

	var b Brief
	for _, s := range sections {
		lines, present := bodies[s.title]
		if !present {
			problems = append(problems, fmt.Errorf("manca la sezione %q: aggiungila e scrivici %s", "# "+s.title, s.write))
			continue
		}
		if s.list {
			items, listProblems := parseList(s.title, lines)
			problems = append(problems, listProblems...)
			if len(items) == 0 && len(listProblems) == 0 {
				problems = append(problems, fmt.Errorf("la sezione %q è vuota: scrivici %s", "# "+s.title, s.write))
			}
			switch s.title {
			case news:
				b.News = items
			case regulations:
				b.Regulations = items
			case discovery:
				b.Discovery = items
			case indicators:
				var indicatorProblems []error
				b.Indicators, indicatorProblems = parseIndicators(items)
				problems = append(problems, indicatorProblems...)
			}
			continue
		}
		prose := strings.TrimSpace(strings.Join(lines, "\n"))
		if prose == "" {
			problems = append(problems, fmt.Errorf("la sezione %q è vuota: scrivici %s", "# "+s.title, s.write))
		}
		switch s.title {
		case whoWeAre:
			b.WhoWeAre = prose
		case strengths:
			b.Strengths = prose
		case interests:
			b.Interests = prose
		case timing:
			b.Timing = prose
		}
	}
	if len(problems) > 0 {
		return Brief{}, errors.Join(problems...)
	}
	return b, nil
}

func canonicalTitle(written string) (string, bool) {
	normalized := strings.ToLower(strings.Join(strings.Fields(written), " "))
	for _, s := range sections {
		if strings.ToLower(s.title) == normalized {
			return s.title, true
		}
	}
	return written, false
}

func parseList(title string, lines []string) ([]string, []error) {
	var items []string
	var problems []error
	for _, line := range lines {
		line = strings.TrimRight(line, " \t")
		switch {
		case line == "":
		case line == "-" || line == "*":
			problems = append(problems, fmt.Errorf("nella sezione %q c'è un punto vuoto: scrivi il testo dopo \"- \" oppure togli la riga", "# "+title))
		case strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* "):
			items = append(items, strings.TrimSpace(line[2:]))
		case (line[0] == ' ' || line[0] == '\t') && len(items) > 0:
			items[len(items)-1] += " " + strings.TrimSpace(line)
		default:
			problems = append(problems, fmt.Errorf("nella sezione %q la riga %q non fa parte dell'elenco: comincia ogni punto con \"- \"", "# "+title, strings.TrimSpace(line)))
		}
	}
	return items, problems
}

func parseIndicators(items []string) ([]Indicator, []error) {
	var parsed []Indicator
	var problems []error
	seen := map[string]bool{}
	for _, item := range items {
		name, favorable, found := strings.Cut(item, ":")
		name = strings.TrimSpace(name)
		favorable = strings.TrimSpace(favorable)
		switch {
		case strings.EqualFold(name, developmentWindow):
			problems = append(problems, fmt.Errorf("nella sezione %q togli %q: la finestra di sviluppo la calcola il programma dalle date di ogni tema e la mostra su ogni card, quindi non è un indicatore da votare", "# "+indicators, name))
		case !found:
			problems = append(problems, fmt.Errorf("nella sezione %q il punto %q non ha i due punti: scrivilo come \"Nome: favorevole se ...\", ad esempio \"Rischio: favorevole se basso\"", "# "+indicators, item))
		case name == "" || favorable == "":
			problems = append(problems, fmt.Errorf("nella sezione %q il punto %q ha il nome o la descrizione vuota: scrivilo come \"Nome: favorevole se ...\"", "# "+indicators, item))
		case seen[strings.ToLower(name)]:
			problems = append(problems, fmt.Errorf("nella sezione %q l'indicatore %q compare due volte: tienine uno solo", "# "+indicators, name))
		default:
			seen[strings.ToLower(name)] = true
			parsed = append(parsed, Indicator{Name: name, Favorable: favorable})
		}
	}
	return parsed, problems
}
