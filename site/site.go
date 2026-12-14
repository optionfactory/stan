// Package site builds the archive of the reports as a static site and publishes it to walt.
package site

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"slices"
	"strings"

	"github.com/optionfactory/stan/calendar"
	"github.com/optionfactory/stan/report"
)

const topCards = 3

// File is a file of the site, at Path from its root.
type File struct {
	Path    string
	Content []byte
}

//go:embed templates
var templates embed.FS

var pages = template.Must(template.New("").
	Funcs(template.FuncMap{"startingSoonMonths": func() int { return report.StartingSoonMonths }}).
	ParseFS(templates, "templates/*.html.tmpl"))

type index struct {
	report.Frame
	Current *week
	Older   []week
}

type week struct {
	Date   calendar.Date
	Counts report.Counts
	Top    []string
}

// Build makes the whole site from the reports archived in root: the list of the reports, each
// week's page as AAAA-MM-GG/index.html, the page for a missing path, the favicon and the fonts.
// The weeks are rendered again from their report.json as pages of the site, with the fonts linked
// instead of embedded, since walt's Content-Security-Policy allows fonts from the site only, and
// with the top bar of the site.
// The files come sorted by path, so the same archive gives the same site.
func Build(root string) ([]File, error) {
	dates, err := report.Archived(root)
	if err != nil {
		return nil, err
	}
	var files []File
	view := index{Frame: report.FrameOf(report.SitePage)}
	for _, d := range dates {
		r, err := report.Load(root, d)
		if err != nil {
			return nil, err
		}
		page, err := report.RenderHTML(r, report.SitePage)
		if err != nil {
			return nil, fmt.Errorf("pagina del report del %s: %w", d, err)
		}
		files = append(files, File{Path: d.String() + "/index.html", Content: page})
		w := week{Date: d, Counts: r.Counts()}
		cards := r.Cards()
		for _, t := range cards[:min(topCards, len(cards))] {
			w.Top = append(w.Top, t.Title)
		}
		if view.Current == nil {
			view.Current = &w
		} else {
			view.Older = append(view.Older, w)
		}
	}
	for _, name := range []string{"index.html", "404.html"} {
		var out bytes.Buffer
		if err := pages.ExecuteTemplate(&out, name+".tmpl", view); err != nil {
			return nil, fmt.Errorf("pagina %s del sito non generata: %w", name, err)
		}
		files = append(files, File{Path: name, Content: out.Bytes()})
	}
	files = append(files, File{Path: report.FaviconFile, Content: report.Favicon()})
	fonts := report.FontFiles()
	err = fs.WalkDir(fonts, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := fs.ReadFile(fonts, path)
		files = append(files, File{Path: report.FontsFolder + "/" + path, Content: content})
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("font del sito non letti: %w", err)
	}
	slices.SortFunc(files, func(a, b File) int { return strings.Compare(a.Path, b.Path) })
	return files, nil
}
