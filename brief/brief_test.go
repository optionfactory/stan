package brief

import (
	"os"
	"slices"
	"strings"
	"testing"
)

func TestLoadExample(t *testing.T) {
	b, err := Load("../brief.example.md")
	if err != nil {
		t.Fatal(err)
	}
	if len(b.News) != 7 || len(b.Regulations) != 9 || len(b.Discovery) != 4 {
		t.Errorf("searches = %d news, %d regulations, %d discovery", len(b.News), len(b.Regulations), len(b.Discovery))
	}
	wantFirst := "Dati sanitari: European Health Data Space (Regolamento UE 2025/327), Fascicolo Sanitario Elettronico 2.0 e i suoi decreti attuativi"
	if b.Regulations[0] != wantFirst {
		t.Errorf("an indented line should continue the item, got %q", b.Regulations[0])
	}
	var names []string
	for _, i := range b.Indicators {
		names = append(names, i.Name)
	}
	wantNames := []string{"Rischio", "Concorrenza", "Scalabilità dei profitti", "Aderenza alle competenze",
		"Leva delle certificazioni", "Investimento e tempo", "Ampiezza del mercato"}
	if !slices.Equal(names, wantNames) {
		t.Errorf("indicators = %v", names)
	}
	if b.Indicators[0].Favorable != "favorevole se basso" {
		t.Errorf("favorable = %q", b.Indicators[0].Favorable)
	}
	if !strings.HasPrefix(b.Timing, "Per portare un prodotto") {
		t.Errorf("timing = %q", b.Timing)
	}
}

func TestParseRejects(t *testing.T) {
	content, err := os.ReadFile("../brief.example.md")
	if err != nil {
		t.Fatal(err)
	}
	example := string(content)
	cases := []struct {
		name    string
		text    string
		wantErr string
	}{
		{"missing section", strings.Replace(example, "# Tempi", "", 1), `manca la sezione "# Tempi"`},
		{"unknown heading", strings.Replace(example, "# Punti di forza", "# Punti forti", 1), `"# Punti forti"`},
		{"development window as indicator", example + "- Finestra di sviluppo: favorevole se ampia\n", "Finestra di sviluppo"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parse(tc.text)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %v, want one containing %q", err, tc.wantErr)
			}
		})
	}
}
