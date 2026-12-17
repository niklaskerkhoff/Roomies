package account

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"roomies/internal/points"
	"roomies/internal/schedule"
	"roomies/internal/store"
	"roomies/internal/store/db"
)

// FormerMemberName is the display name of deleted accounts.
const FormerMemberName = "Ehemaliges Mitglied"

// ErrSoleAdmin means that a household with other members would lose its last admin.
var ErrSoleAdmin = errors.New("the user is the only admin of a household")

// Delete moves the user out of all households and removes everything personal. The
// anonymized user stays, so that the history of the households remains complete.
// Households without any other member are deleted. It must run in a transaction and
// returns the households the user moved out of.
func Delete(ctx context.Context, q *db.Queries, userID uuid.UUID, now time.Time) (movedOut []uuid.UUID, err error) {
	rows, err := q.ListUserMemberships(ctx, userID)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		loc, err := time.LoadLocation(r.Household.Timezone)
		if err != nil {
			return nil, err
		}
		today := schedule.DayOf(now, loc)
		if store.ActiveOn(r.Membership, today) {
			deleted, err := moveOut(ctx, q, r.Membership, today)
			if err != nil {
				return nil, err
			}
			if deleted {
				continue
			}
			movedOut = append(movedOut, r.Household.ID)
		}
		if err := forfeitPoints(ctx, q, r.Membership, now); err != nil {
			return nil, err
		}
	}

	for _, remove := range []func(context.Context, uuid.UUID) error{
		q.DeleteUserCharacters, q.ClearAbsenceNotes, q.DeletePushSubscriptions, q.ClearDisabledNotifications,
		q.DeleteNotificationLog, q.DeleteResetTokens,
	} {
		if err := remove(ctx, userID); err != nil {
			return nil, err
		}
	}
	if _, err := q.DeleteUserSessions(ctx, userID); err != nil {
		return nil, err
	}
	return movedOut, q.AnonymizeUser(ctx, db.AnonymizeUserParams{
		ID: userID, Email: "deleted-" + uuid.NewString() + "@invalid", DisplayName: FormerMemberName, Now: now,
	})
}

// moveOut ends the membership today, or deletes the household if nobody else lives there.
func moveOut(ctx context.Context, q *db.Queries, m db.Membership, today schedule.Day) (householdDeleted bool, err error) {
	// Serializes membership changes, so that two admins cannot leave at the same time.
	if _, err := q.LockHousehold(ctx, m.HouseholdID); err != nil {
		return false, err
	}
	members, err := q.ListMembers(ctx, m.HouseholdID)
	if err != nil {
		return false, err
	}
	others, admins := 0, 0
	for _, r := range members {
		o := r.Membership
		if o.ID == m.ID || !store.ActiveOn(o, today) {
			continue
		}
		others++
		if o.Role == "admin" && o.LeftAt == nil {
			admins++
		}
	}
	switch {
	case others == 0:
		return true, q.DeleteHousehold(ctx, m.HouseholdID)
	case admins == 0:
		return false, ErrSoleAdmin
	}
	return false, q.EndMembership(ctx, db.EndMembershipParams{ID: m.ID, Today: today.Time()})
}

func forfeitPoints(ctx context.Context, q *db.Queries, m db.Membership, now time.Time) error {
	balance, err := q.GetPoints(ctx, m.ID)
	if err != nil || balance == 0 {
		return err
	}
	return q.AddPoints(ctx, db.AddPointsParams{
		ID: store.NewID(), HouseholdID: m.HouseholdID, MembershipID: m.ID, Delta: int32(-balance),
		Reason: points.ReasonAdjustment, CreatedAt: now,
	})
}
