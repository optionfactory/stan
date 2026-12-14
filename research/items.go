package research

import (
	"encoding/json"
	"reflect"

	"github.com/invopop/jsonschema"

	"github.com/optionfactory/stan/calendar"
)

type Source struct {
	Title string `json:"title"`
	URL   string `json:"url" jsonschema:"format=uri"`
}

type OpportunityType string

const (
	OpportunityRegulation OpportunityType = "normativa"
	OpportunityGrant      OpportunityType = "bando"
	OpportunityTender     OpportunityType = "gara"
	OpportunityMarket     OpportunityType = "mercato"
	OpportunityOther      OpportunityType = "altro"
)

type RelevantDate struct {
	Date        calendar.Date `json:"date"`
	Description string        `json:"description"`
}

type NewsItem struct {
	Title     string `json:"title"`
	Summary   string `json:"summary"`
	Relevance string `json:"relevance"`
	Sector    string `json:"sector"`
	// PublishedOn is the publication date of the main source; the code drops an item
	// published outside the news interval.
	PublishedOn     calendar.Date   `json:"published_on"`
	RelevantDates   []RelevantDate  `json:"relevant_dates"`
	Sources         []Source        `json:"sources"`
	OpportunityType OpportunityType `json:"opportunity_type" jsonschema:"enum=normativa,enum=bando,enum=gara,enum=mercato,enum=altro"`
}

// RegulationStatus is a stable slug, like the verdict.
type RegulationStatus string

const (
	// StatusProposed is a regulation not yet adopted: its deadlines are not certain.
	StatusProposed RegulationStatus = "proposta"
	// StatusAdopted is a regulation adopted and published whose main obligations do not apply yet.
	StatusAdopted RegulationStatus = "adottata"
	// StatusApplying is a regulation whose main obligations already apply, possibly with later phases.
	StatusApplying RegulationStatus = "in-applicazione"
)

type Deadline struct {
	Date        calendar.Date `json:"date"`
	Description string        `json:"description"`
	// Certain is true when an adopted act sets the date, false when it is an estimate.
	Certain bool `json:"certain"`
}

type RegulatoryItem struct {
	Title string `json:"title"`
	// Reference is the official identifier of the act, empty when it has none yet.
	Reference string           `json:"reference"`
	Summary   string           `json:"summary"`
	Obliged   string           `json:"obliged"`
	Status    RegulationStatus `json:"status" jsonschema:"enum=proposta,enum=adottata,enum=in-applicazione"`
	// StatusDetail says where the act stands and, for a proposal, what would make its dates certain.
	StatusDetail   string     `json:"status_detail"`
	Deadlines      []Deadline `json:"deadlines"`
	BuyingSignals  []string   `json:"buying_signals"`
	Opportunities  []string   `json:"opportunities"`
	PrimarySources []Source   `json:"primary_sources"`
	OtherSources   []Source   `json:"other_sources"`
}

type newsFindings struct {
	Items []NewsItem `json:"items"`
}

type radarFindings struct {
	Items []RegulatoryItem `json:"items"`
}

// outputSchema derives the JSON schema of v's type with the reflector the SDK uses for
// struct pointers, but as a map: given a struct pointer, the SDK would also parse the
// first text block of every response, which with web search is a preamble.
func outputSchema(v any) map[string]any {
	reflector := jsonschema.Reflector{
		DoNotReference: true,
		Mapper: func(t reflect.Type) *jsonschema.Schema {
			if t == reflect.TypeFor[calendar.Date]() {
				return &jsonschema.Schema{Type: "string", Format: "date"}
			}
			return nil
		},
	}
	raw, err := json.Marshal(reflector.Reflect(v))
	if err != nil {
		panic(err)
	}
	var schema map[string]any
	if err := json.Unmarshal(raw, &schema); err != nil {
		panic(err)
	}
	delete(schema, "$schema")
	delete(schema, "$id")
	return schema
}
