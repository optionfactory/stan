package report

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/optionfactory/stan/calendar"
)

const reportFile = "report.json"

// Save writes the report to root/AAAA-MM-GG/report.json, readable by its owner only, and
// returns that folder. A run repeated in the same week overwrites it.
func Save(root string, r Report) (string, error) {
	folder := filepath.Join(root, r.Date.String())
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return "", fmt.Errorf("cartella del report %s non creata: %w", folder, err)
	}
	content, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "", err
	}
	path := filepath.Join(folder, reportFile)
	if err := os.WriteFile(path, append(content, '\n'), 0o600); err != nil {
		return "", fmt.Errorf("report %s non scritto: %w", path, err)
	}
	return folder, nil
}

// LoadHistory returns the extract of the most recent report in root dated before date,
// nil when there is none.
func LoadHistory(root string, date calendar.Date) (*History, error) {
	dates, err := Archived(root)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(dates, func(d calendar.Date) bool { return d.Before(date) })
	if i < 0 {
		return nil, nil
	}
	previous, err := Load(root, dates[i])
	if err != nil {
		return nil, err
	}
	h := History{Date: previous.Date}
	for _, t := range previous.Themes {
		h.Themes = append(h.Themes, HistoryTheme{
			ID:              t.ID,
			Title:           t.Title,
			Status:          t.Status,
			Score:           t.Score,
			Deadline:        t.Window.Deadline.Date,
			BuyingStart:     t.Window.BuyingStart.Date,
			LastUsefulStart: t.LastUsefulStart,
			Verdict:         t.Verdict,
		})
	}
	return &h, nil
}

// Archived returns the dates of the reports in root, the most recent first. Folders not named
// after a date, or without a report.json, are not reports.
func Archived(root string) ([]calendar.Date, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, fmt.Errorf("archivio dei report %s non leggibile: %w", root, err)
	}
	var dates []calendar.Date
	for _, e := range entries {
		date, err := calendar.ParseDate(e.Name())
		if err != nil || !e.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(root, e.Name(), reportFile)); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		dates = append(dates, date)
	}
	slices.SortFunc(dates, func(a, b calendar.Date) int { return compareDates(b, a) })
	return dates, nil
}

// Load reads the report.json of the report of date in root.
func Load(root string, date calendar.Date) (Report, error) {
	path := filepath.Join(root, date.String(), reportFile)
	content, err := os.ReadFile(path)
	if err != nil {
		return Report{}, fmt.Errorf("report %s non leggibile: %w", path, err)
	}
	var r Report
	if err := json.Unmarshal(content, &r); err != nil {
		return Report{}, fmt.Errorf("report %s non leggibile: %w", path, err)
	}
	if r.Format > format {
		return Report{}, fmt.Errorf("il report %s è scritto nel formato %d, più recente di quello che questa versione di stan sa leggere (%d)", path, r.Format, format)
	}
	return r, nil
}
