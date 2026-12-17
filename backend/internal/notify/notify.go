// Package notify tells users about things that concern them, even if the app is closed.
// It decides who gets what and when; delivery is the job of a Notifier.
package notify

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"

	"roomies/internal/schedule"
	"roomies/internal/store"
	"roomies/internal/store/db"
)

// Type is the kind of a notification. Users can switch off each of them.
type Type string

// All notification types.
const (
	TaskDue          Type = "task_due"
	TaskOverdue      Type = "task_overdue"
	TaskTakenOver    Type = "task_taken_over"
	VoucherRedeemed  Type = "voucher_redeemed"
	VoucherFulfilled Type = "voucher_fulfilled"
)

// Notification carries a type and its parameters instead of text: the client translates it.
type Notification struct {
	Type   Type              `json:"type"`
	Params map[string]string `json:"params"`
	// URL is the path to open in the app.
	URL string `json:"url"`
	// Tag identifies the subject; a newer notification replaces one with the same tag.
	Tag string `json:"tag"`
	// DueTasks is the number on the app icon: the tasks of the user in this household that
	// are due or overdue. Only set for notifications about them.
	DueTasks int `json:"dueTasks,omitempty"`
}

// Notifier delivers notifications to the devices of a user.
type Notifier interface {
	Notify(ctx context.Context, userID uuid.UUID, n Notification) error
}

// Disabled is a Notifier that does nothing. It is used without VAPID keys.
type Disabled struct{}

// Notify implements Notifier.
func (Disabled) Notify(context.Context, uuid.UUID, Notification) error { return nil }

const sendTimeout = 30 * time.Second

// Service creates notifications from events and from due tasks.
type Service struct {
	store    *store.Store
	notifier Notifier
	pending  sync.WaitGroup
}

// NewService creates a Service.
func NewService(st *store.Store, notifier Notifier) *Service {
	return &Service{store: st, notifier: notifier}
}

// Wait blocks until all notifications triggered by events have been handled.
func (s *Service) Wait() { s.pending.Wait() }

// background runs f without making the caller wait for push services.
func (s *Service) background(f func(ctx context.Context) error) {
	s.pending.Go(func() {
		ctx, cancel := context.WithTimeout(context.Background(), sendTimeout)
		defer cancel()
		if err := f(ctx); err != nil {
			slog.Error("notification failed", "err", err)
		}
	})
}

// send delivers a notification unless the user disabled it or already got one with the
// same key. A failed delivery is not repeated.
func (s *Service) send(ctx context.Context, now time.Time, userID uuid.UUID, key string, n Notification) error {
	wanted, err := s.store.WantsNotification(ctx, db.WantsNotificationParams{UserID: userID, Type: string(n.Type)})
	if err != nil || !wanted {
		return err
	}
	created, err := s.store.LogNotification(ctx, db.LogNotificationParams{UserID: userID, Type: string(n.Type), DedupeKey: key, SentAt: now})
	if err != nil || created == 0 {
		return err
	}
	return s.notifier.Notify(ctx, userID, n)
}

// TaskCompleted tells the assignee that somebody else did their task.
func (s *Service) TaskCompleted(household db.Household, c db.Completion, title string) {
	if c.AssigneeMembershipID == nil || *c.AssigneeMembershipID == c.MembershipID {
		return
	}
	s.background(func(ctx context.Context) error {
		members, err := s.members(ctx, household, c.CompletedAt)
		if err != nil {
			return err
		}
		assignee, ok := members[*c.AssigneeMembershipID]
		if !ok {
			return nil
		}
		return s.send(ctx, c.CompletedAt, assignee.userID, c.ID.String(), Notification{
			Type: TaskTakenOver, Params: map[string]string{"task": title, "member": members[c.MembershipID].name},
			URL: appURL(household.ID, "/tasks/"+c.TaskID.String()), Tag: "task-" + c.TaskID.String(),
		})
	})
}

// VoucherChanged tells the others about a favor, or the owner that it has been done.
func (s *Service) VoucherChanged(household db.Household, v db.Voucher, now time.Time) {
	if v.Status != "redeemed" && v.Status != "fulfilled" {
		return
	}
	s.background(func(ctx context.Context) error {
		members, err := s.members(ctx, household, now)
		if err != nil {
			return err
		}
		n := Notification{URL: appURL(household.ID, "/shop"), Tag: "voucher-" + v.ID.String()}
		if v.Status == "fulfilled" {
			owner, ok := members[v.OwnerMembershipID]
			if !ok {
				return nil
			}
			n.Type = VoucherFulfilled
			n.Params = map[string]string{"voucher": v.Title, "member": members[*v.FulfilledBy].name}
			return s.send(ctx, now, owner.userID, v.ID.String(), n)
		}
		n.Type = VoucherRedeemed
		n.Params = map[string]string{"voucher": v.Title, "member": members[v.OwnerMembershipID].name}
		for id, m := range members {
			if id == v.OwnerMembershipID {
				continue
			}
			if err := s.send(ctx, now, m.userID, v.ID.String(), n); err != nil {
				slog.Error("notification failed", "type", n.Type, "err", err)
			}
		}
		return nil
	})
}

type member struct {
	userID uuid.UUID
	name   string
}

// members returns everybody who lives in the household at the moment, by membership.
func (s *Service) members(ctx context.Context, household db.Household, now time.Time) (map[uuid.UUID]member, error) {
	loc, err := time.LoadLocation(household.Timezone)
	if err != nil {
		return nil, err
	}
	rows, err := s.store.ListMembers(ctx, household.ID)
	if err != nil {
		return nil, err
	}
	today := schedule.DayOf(now, loc)
	res := map[uuid.UUID]member{}
	for _, r := range rows {
		m := r.Membership
		if store.ActiveOn(m, today) {
			res[m.ID] = member{userID: m.UserID, name: r.DisplayName}
		}
	}
	return res, nil
}

// appURL returns a path that opens the app in the right household.
func appURL(household uuid.UUID, path string) string { return "/h/" + household.String() + path }
