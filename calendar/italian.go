package calendar

import "fmt"

var italianMonths = [...]string{
	"gennaio", "febbraio", "marzo", "aprile", "maggio", "giugno",
	"luglio", "agosto", "settembre", "ottobre", "novembre", "dicembre",
}

// Italian writes the date out in Italian, as "5 dicembre 2026".
func (d Date) Italian() string {
	return fmt.Sprintf("%d %s %d", d.day, italianMonths[d.month-1], d.year)
}

// ItalianMonth writes the month and year of the date in Italian, as "dicembre 2026": for a date
// estimated with no real precision on the day.
func (d Date) ItalianMonth() string {
	return fmt.Sprintf("%s %d", italianMonths[d.month-1], d.year)
}

// YearMonth is the month of the date in the form of the datetime attribute of HTML, as "2026-12".
func (d Date) YearMonth() string {
	return d.MidnightUTC().Format("2006-01")
}
