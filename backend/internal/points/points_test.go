package points

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"roomies/internal/schedule"
)

func TestDeadlineAndAward(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	created := time.Date(2026, 3, 2, 15, 30, 0, 0, time.UTC)
	due := schedule.Date(2026, 3, 9)
	hours := int32(24)
	at := func(s string) time.Time {
		v, err := time.Parse(time.RFC3339, s)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	tests := []struct {
		name  string
		hours *int32
		due   *schedule.Day
		at    string
		want  int32
	}{
		{"no deadline", nil, &due, "2030-01-01T00:00:00Z", 5},
		{"one-off in time", &hours, nil, "2026-03-03T15:30:00Z", 5},
		{"one-off too late", &hours, nil, "2026-03-03T15:30:01Z", 0},
		{"recurring before it is due", &hours, &due, "2026-03-05T12:00:00Z", 5},
		{"recurring until the end of the due day", &hours, &due, "2026-03-09T23:00:00Z", 5},
		{"recurring too late", &hours, &due, "2026-03-09T23:00:01Z", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Award(5, Deadline(tt.hours, tt.due, created, berlin), at(tt.at)); got != tt.want {
				t.Errorf("Award = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestCheckTransition(t *testing.T) {
	owner, other := uuid.New(), uuid.New()
	tests := []struct {
		from, to Status
		member   uuid.UUID
		want     error
	}{
		{Owned, Redeemed, owner, nil},
		{Owned, Cancelled, owner, nil},
		{Redeemed, Fulfilled, other, nil},
		{Owned, Redeemed, other, ErrNotAllowed},
		{Owned, Cancelled, other, ErrNotAllowed},
		{Redeemed, Fulfilled, owner, ErrNotAllowed},
		{Redeemed, Cancelled, owner, ErrStatus},
		{Redeemed, Redeemed, owner, ErrStatus},
		{Owned, Fulfilled, other, ErrStatus},
		{Fulfilled, Fulfilled, other, ErrStatus},
		{Cancelled, Redeemed, owner, ErrStatus},
		{Redeemed, Owned, owner, ErrStatus},
	}
	for _, tt := range tests {
		if err := CheckTransition(tt.from, tt.to, owner, tt.member); !errors.Is(err, tt.want) {
			t.Errorf("%s -> %s by owner=%v: %v, want %v", tt.from, tt.to, tt.member == owner, err, tt.want)
		}
	}
}
