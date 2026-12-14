package research

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/optionfactory/stan/brief"
	"github.com/optionfactory/stan/calendar"
)

// NewsResult is the outcome of the call for one point of "Notizie da cercare". Err is
// set when the call failed; URLs and Usage are filled in anyway.
type NewsResult struct {
	Topic string
	Items []NewsItem
	// Dropped says, in Italian, which items were discarded and why, for the closing note.
	Dropped []string
	URLs    []string
	Usage   Usage
	Err     error
}

// News runs one call per point of "Notizie da cercare", for the news published in the
// week before the report date, Monday to Sunday, and returns the results in the order of the brief.
// A failed call does not stop the others.
func (r *Researcher) News(ctx context.Context, b brief.Brief, reportDate calendar.Date) []NewsResult {
	system := render("news.md", b)
	results := make([]NewsResult, len(b.News))
	var wg sync.WaitGroup
	for i, topic := range b.News {
		wg.Go(func() {
			results[i] = r.searchNews(ctx, system, topic, reportDate)
		})
	}
	wg.Wait()
	return results
}

func (r *Researcher) searchNews(ctx context.Context, system, topic string, reportDate calendar.Date) NewsResult {
	from, to := reportDate.AddDays(-7), reportDate.AddDays(-1)
	task := render("news-task.md", struct {
		Topic                string
		ReportDate, From, To calendar.Date
	}{topic, reportDate, from, to})
	var findings newsFindings
	urls, usage, err := r.call(ctx, call{
		name:   "news: " + topic,
		system: system,
		task:   task,
		schema: outputSchema(&newsFindings{}),
	}, &findings)
	result := NewsResult{Topic: topic, URLs: urls, Usage: usage, Err: err}
	if err != nil {
		return result
	}
	for _, item := range findings.Items {
		if item.PublishedOn.Before(from) || item.PublishedOn.After(to) {
			slog.Warn("news item published outside the interval dropped",
				"topic", topic, "title", item.Title, "published_on", item.PublishedOn, "from", from, "to", to)
			result.Dropped = append(result.Dropped, fmt.Sprintf(
				"notizia %q scartata: pubblicata il giorno %s, fuori dall'intervallo che va dal giorno %s al giorno %s",
				item.Title, item.PublishedOn.Italian(), from.Italian(), to.Italian()))
			continue
		}
		result.Items = append(result.Items, item)
	}
	return result
}
