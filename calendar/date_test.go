package calendar

import (
	"encoding/json"
	"testing"
	"time"
)

func TestMondayOfWeek(t *testing.T) {
	monday := NewDate(2026, time.December, 14)
	for _, day := range []Date{
		monday,
		NewDate(2026, time.December, 16),
		NewDate(2026, time.December, 20),
	} {
		if got := MondayOfWeek(day); got != monday {
			t.Errorf("MondayOfWeek(%s, %s) = %s, want %s", day, day.Weekday(), got, monday)
		}
	}
}

func TestMissingDateSurvivesJSON(t *testing.T) {
	encoded, err := json.Marshal(Date{})
	if err != nil {
		t.Fatal(err)
	}
	var decoded Date
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("%s does not read back: %v", encoded, err)
	}
	if !decoded.IsZero() {
		t.Errorf("decoded %s, want a missing date", decoded)
	}
}
