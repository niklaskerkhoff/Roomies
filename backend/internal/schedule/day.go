// Package schedule contains calendar day arithmetic and due date rules. It is pure.
package schedule

import "time"

// Day is a calendar day, counted in days since 1970-01-01. Which instant belongs to
// which day depends on the household timezone, see DayOf.
type Day int

const secondsPerDay = 24 * 60 * 60

// DayOf returns the calendar day of t in loc.
func DayOf(t time.Time, loc *time.Location) Day {
	y, m, d := t.In(loc).Date()
	return Date(y, m, d)
}

// Date returns the Day of a calendar date.
func Date(year int, month time.Month, day int) Day {
	// UTC midnights are exact multiples of a day, also before 1970.
	return Day(time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Unix() / secondsPerDay)
}

// FromTime converts a date value (as stored in the database) that carries no timezone.
func FromTime(t time.Time) Day { return DayOf(t, t.Location()) }

// Time returns the day as midnight UTC, the representation used for date columns.
func (d Day) Time() time.Time { return time.Unix(int64(d)*secondsPerDay, 0).UTC() }

// Start returns the instant at which the day begins in loc.
func (d Day) Start(loc *time.Location) time.Time {
	y, m, day := d.Time().Date()
	return time.Date(y, m, day, 0, 0, 0, 0, loc)
}

func (d Day) String() string { return d.Time().Format(time.DateOnly) }
