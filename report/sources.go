package report

import (
	"fmt"
	"log/slog"
	"net/url"
	"strings"

	"github.com/optionfactory/stan/research"
)

// verifiedURLs are the normalised URLs the search and fetch tools returned during the research.
type verifiedURLs map[string]bool

func verifiedURLsOf(in Input) verifiedURLs {
	verified := verifiedURLs{}
	for _, n := range in.News {
		for _, u := range n.URLs {
			verified[normalizeURL(u)] = true
		}
	}
	for _, r := range in.Radar {
		for _, u := range r.URLs {
			verified[normalizeURL(u)] = true
		}
	}
	return verified
}

// normalizeURL makes http and https, a trailing slash and the case of the host count as the same.
// Anything else, query and fragment included, must match exactly.
func normalizeURL(raw string) string {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return raw
	}
	key := strings.ToLower(u.Host) + strings.TrimSuffix(u.EscapedPath(), "/")
	if u.RawQuery != "" {
		key += "?" + u.RawQuery
	}
	if u.Fragment != "" {
		key += "#" + u.EscapedFragment()
	}
	return key
}

// keep returns the sources whose URL the tools returned. Each source removed is logged and
// gets a line for the note in removed; from says, in Italian, whose source it was ("dal tema ...").
func (v verifiedURLs) keep(sources []research.Source, from string, removed *[]string) []research.Source {
	var kept []research.Source
	for _, s := range sources {
		if v[normalizeURL(s.URL)] {
			kept = append(kept, s)
			continue
		}
		slog.Warn("source removed: its URL is not among those the research tools returned", "from", from, "url", s.URL)
		*removed = append(*removed, fmt.Sprintf("fonte %q tolta %s: l'indirizzo %s non è tra quelli restituiti dalle ricerche", s.Title, from, s.URL))
	}
	return kept
}
