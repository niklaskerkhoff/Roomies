package store

import (
	"roomies/internal/schedule"
	"roomies/internal/store/db"
)

// ActiveOn reports whether the membership covers the day: joined_at <= d < left_at.
func ActiveOn(m db.Membership, d schedule.Day) bool {
	return schedule.FromTime(m.JoinedAt) <= d && (m.LeftAt == nil || d < schedule.FromTime(*m.LeftAt))
}
