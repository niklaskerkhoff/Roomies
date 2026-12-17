package schedule

import (
	"testing"
	"time"
)

func TestDayOfUsesHouseholdTimezone(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		instant string
		want    string
	}{
		{"2026-01-31T22:59:59Z", "2026-01-31"},
		{"2026-01-31T23:00:00Z", "2026-02-01"}, // winter, UTC+1
		{"2026-07-01T21:59:59Z", "2026-07-01"},
		{"2026-07-01T22:00:00Z", "2026-07-02"}, // summer, UTC+2
	}
	for _, tt := range tests {
		at, _ := time.Parse(time.RFC3339, tt.instant)
		d := DayOf(at, berlin)
		if d.String() != tt.want {
			t.Errorf("DayOf(%s) = %s, want %s", tt.instant, d, tt.want)
		}
		if start := d.Start(berlin); at.Before(start) || !at.Before((d + 1).Start(berlin)) {
			t.Errorf("%s is outside of its own day starting %s", at, start)
		}
	}
}

func TestDayRoundTripAcrossDST(t *testing.T) {
	first := Date(2026, time.March, 28)
	for i, want := range []string{"2026-03-28", "2026-03-29", "2026-03-30"} {
		d := first + Day(i)
		if d.String() != want || FromTime(d.Time()) != d {
			t.Errorf("day %d = %s, want %s", i, d, want)
		}
	}
}
