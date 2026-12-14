package site

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/optionfactory/stan/calendar"
	"github.com/optionfactory/stan/report"
)

func TestBuildListsTheWeeksNewestFirstAndLinksTheFontsAndTheFavicon(t *testing.T) {
	root := t.TempDir()
	older, newer := calendar.NewDate(2026, time.December, 11), calendar.NewDate(2026, time.December, 18)
	for _, d := range []calendar.Date{older, newer} {
		folder, err := report.Save(root, report.Report{Format: 1, Date: d})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := report.WriteHTML(folder, report.Report{Format: 1, Date: d}); err != nil {
			t.Fatal(err)
		}
	}
	for _, folder := range []string{"bozze", "2026-12-04"} {
		if err := os.Mkdir(filepath.Join(root, folder), 0o700); err != nil {
			t.Fatal(err)
		}
	}

	files, err := Build(root)

	if err != nil {
		t.Fatal(err)
	}
	site := map[string]string{}
	var paths []string
	for _, f := range files {
		site[f.Path] = string(f.Content)
		paths = append(paths, f.Path)
	}
	want := []string{
		"2026-12-11/index.html", "2026-12-18/index.html", "404.html", "favicon.svg",
		"fonts/OFL.txt", "fonts/inter-latin.woff2", "fonts/jetbrains-mono-latin.woff2", "fonts/space-grotesk-latin.woff2",
		"index.html",
	}
	if !slices.Equal(paths, want) {
		t.Fatalf("paths %q, want %q", paths, want)
	}
	for _, path := range []string{"2026-12-11/index.html", "2026-12-18/index.html", "404.html", "index.html"} {
		if strings.Contains(site[path], "url(data:") || !strings.Contains(site[path], "url(/fonts/inter-latin.woff2)") {
			t.Errorf("%s does not take its fonts from /fonts/", path)
		}
	}
	archived, err := os.ReadFile(filepath.Join(root, newer.String(), report.HTMLFile))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(archived), "url(data:font/woff2;base64,") {
		t.Error("the archived report.html no longer embeds its fonts")
	}
	index := site["index.html"]
	newerAt, olderAt := strings.Index(index, `href="2026-12-18/"`), strings.Index(index, `href="2026-12-11/"`)
	if newerAt < 0 || olderAt < 0 || newerAt > olderAt {
		t.Errorf("index links at %d (newer) and %d (older), want both with the newer first", newerAt, olderAt)
	}
	for _, path := range []string{"2026-12-18/index.html", "404.html", "index.html"} {
		if !strings.Contains(site[path], `<a class="sign-out" href="/logout">`) || !strings.Contains(site[path], `<link rel="icon" type="image/svg+xml" href="/favicon.svg">`) {
			t.Errorf("%s lacks the top bar with the logout, or the favicon of the site", path)
		}
		if strings.Contains(site[path], `<span class="mark">{}</span>Stan`) {
			t.Errorf("%s repeats the mark of the top bar in its masthead", path)
		}
	}
	if string(site["favicon.svg"]) != string(report.Favicon()) {
		t.Error("favicon.svg is not the favicon of the report")
	}
	if strings.Contains(string(archived), "/logout") {
		t.Error("the archived report.html links to the logout of the site")
	}
	if !strings.Contains(string(archived), `<span class="mark">{}</span>Stan`) {
		t.Error("the archived report.html, which has no top bar, lacks the mark in its masthead")
	}
	if !strings.Contains(site["404.html"], `href="/"`) {
		t.Error("404.html does not link to the index")
	}
}
