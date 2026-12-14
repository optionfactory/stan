package calendar

import (
	"fmt"
	"time"
)

// Date is a calendar day, with no time and no location: two time.Time values for the same day
// compare as different when their locations differ, and a day read through another location can
// change. Its text form is YYYY-MM-DD, in JSON and in the names of the archive folders.
type Date struct {
	year  int
	month time.Month
	day   int
}

const isoDate = "2006-01-02"

func NewDate(year int, month time.Month, day int) Date {
	return DateOf(time.Date(year, month, day, 0, 0, 0, 0, time.UTC))
}

// DateOf takes the calendar day in t's own location, so today is the operator's today.
func DateOf(t time.Time) Date {
	y, m, d := t.Date()
	return Date{year: y, month: m, day: d}
}

func ParseDate(s string) (Date, error) {
	t, err := time.Parse(isoDate, s)
	if err != nil {
		return Date{}, fmt.Errorf("data %q non valida, serve il formato AAAA-MM-GG", s)
	}
	return DateOf(t), nil
}

func (d Date) IsZero() bool {
	return d == Date{}
}

func (d Date) Weekday() time.Weekday {
	return d.MidnightUTC().Weekday()
}

func (d Date) Before(o Date) bool {
	if d.year != o.year {
		return d.year < o.year
	}
	if d.month != o.month {
		return d.month < o.month
	}
	return d.day < o.day
}

func (d Date) After(o Date) bool {
	return o.Before(d)
}

func (d Date) AddDays(n int) Date {
	return NewDate(d.year, d.month, d.day+n)
}

// AddMonths clamps to the last day of the target month: 31 August minus 6 months is 28 February.
// time.AddDate would carry the overflow forward, to 3 March, moving a last useful start into the
// following month and, near the three-month boundary of "stretto", changing the verdict.
// Clamping only ever moves a date earlier.
func (d Date) AddMonths(n int) Date {
	first := time.Date(d.year, d.month+time.Month(n), 1, 0, 0, 0, 0, time.UTC)
	lastDay := first.AddDate(0, 1, -1).Day()
	return Date{year: first.Year(), month: first.Month(), day: min(d.day, lastDay)}
}

func (d Date) String() string {
	return d.MidnightUTC().Format(isoDate)
}

// MarshalText writes a missing date as an empty string, which UnmarshalText reads back
// as a missing date: report.json is read again by later runs.
func (d Date) MarshalText() ([]byte, error) {
	if d.IsZero() {
		return []byte{}, nil
	}
	return []byte(d.String()), nil
}

func (d *Date) UnmarshalText(text []byte) error {
	if len(text) == 0 {
		*d = Date{}
		return nil
	}
	parsed, err := ParseDate(string(text))
	if err != nil {
		return err
	}
	*d = parsed
	return nil
}

// MidnightUTC is the start of the day at UTC: the same day wherever it is formatted, and
// whole days apart from any other date.
func (d Date) MidnightUTC() time.Time {
	return time.Date(d.year, d.month, d.day, 0, 0, 0, 0, time.UTC)
}

// MondayOfWeek returns the Monday of the Monday-to-Sunday week containing day: day itself on a Monday,
// the Monday before from Tuesday to Sunday.
// It is the date a report is archived under.
func MondayOfWeek(day Date) Date {
	isoWeekday := int(day.Weekday())
	if isoWeekday == 0 {
		isoWeekday = 7
	}
	return day.AddDays(int(time.Monday) - isoWeekday)
}
