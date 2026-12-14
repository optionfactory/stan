package research

import (
	"context"
	"sync"

	"github.com/optionfactory/stan/brief"
	"github.com/optionfactory/stan/calendar"
)

// RadarResult is the outcome of the call for one point of "Normative da seguire" or of
// "Ricerche per scoprire temi nuovi". Err is set when the call failed; URLs and Usage are
// filled in anyway.
type RadarResult struct {
	Topic     string
	Discovery bool
	Items     []RegulatoryItem
	URLs      []string
	Usage     Usage
	Err       error
}

// Radar runs one call per point of "Normative da seguire" and one per point of "Ricerche
// per scoprire temi nuovi", and returns the results in that order. A failed call does not
// stop the others.
func (r *Researcher) Radar(ctx context.Context, b brief.Brief, reportDate calendar.Date) []RadarResult {
	system := render("radar.md", b)
	results := make([]RadarResult, len(b.Regulations)+len(b.Discovery))
	var wg sync.WaitGroup
	for i, topic := range b.Regulations {
		wg.Go(func() {
			task := render("regulation-task.md", struct {
				Topic      string
				ReportDate calendar.Date
			}{topic, reportDate})
			results[i] = r.searchRegulations(ctx, "radar: "+topic, system, task, topic, false)
		})
	}
	for i, topic := range b.Discovery {
		wg.Go(func() {
			task := render("discovery-task.md", struct {
				Topic                string
				ReportDate, From, To calendar.Date
				Followed             []string
			}{topic, reportDate, reportDate.AddMonths(24), reportDate.AddMonths(60), b.Regulations})
			results[len(b.Regulations)+i] = r.searchRegulations(ctx, "discovery: "+topic, system, task, topic, true)
		})
	}
	wg.Wait()
	return results
}

func (r *Researcher) searchRegulations(ctx context.Context, name, system, task, topic string, discovery bool) RadarResult {
	var findings radarFindings
	urls, usage, err := r.call(ctx, call{
		name:   name,
		system: system,
		task:   task,
		schema: outputSchema(&radarFindings{}),
	}, &findings)
	result := RadarResult{Topic: topic, Discovery: discovery, URLs: urls, Usage: usage, Err: err}
	if err == nil {
		result.Items = findings.Items
	}
	return result
}
