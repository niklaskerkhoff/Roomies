// Package points contains the rules for effort points and vouchers. It is pure; the
// balance of a member is the sum of their ledger entries.
package points

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"roomies/internal/schedule"
)

// Reasons of ledger entries.
const (
	ReasonTask             = "task"
	ReasonPurchase         = "purchase"
	ReasonVoucherFulfilled = "voucher_fulfilled"
	ReasonAdjustment       = "adjustment"
)

// Deadline returns until when a completion earns points, nil for no limit. The time runs
// from the beginning of the due day in the household timezone, for tasks without a due
// day (one-off tasks) from their creation.
func Deadline(hours *int32, due *schedule.Day, createdAt time.Time, loc *time.Location) *time.Time {
	if hours == nil {
		return nil
	}
	start := createdAt
	if due != nil {
		start = due.Start(loc)
	}
	deadline := start.Add(time.Duration(*hours) * time.Hour)
	return &deadline
}

// Award returns the points earned by completing a task at the given time.
func Award(points int32, deadline *time.Time, at time.Time) int32 {
	if deadline != nil && at.After(*deadline) {
		return 0
	}
	return points
}

// Status of a voucher.
type Status string

// A voucher is owned after the purchase. Its owner redeems it to ask for the favor, or
// cancels it. Somebody else fulfills it.
const (
	Owned     Status = "owned"
	Redeemed  Status = "redeemed"
	Fulfilled Status = "fulfilled"
	Cancelled Status = "cancelled"
)

// Errors of voucher transitions.
var (
	ErrNotAllowed = errors.New("not allowed for this member")
	ErrStatus     = errors.New("not possible in this status")
)

var transitions = map[Status]struct {
	from    Status
	byOwner bool
}{
	Redeemed:  {Owned, true},
	Cancelled: {Owned, true},
	Fulfilled: {Redeemed, false},
}

// CheckTransition reports whether member may move a voucher from one status to another.
func CheckTransition(from, to Status, owner, member uuid.UUID) error {
	t, ok := transitions[to]
	switch {
	case !ok:
		return ErrStatus
	case t.byOwner != (owner == member):
		return ErrNotAllowed
	case t.from != from:
		return ErrStatus
	}
	return nil
}
