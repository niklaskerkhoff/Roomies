package notify

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"roomies/internal/schedule"
	"roomies/internal/store/db"
	"roomies/internal/tasks"
)

const (
	checkInterval = 15 * time.Minute
	// Nobody wants to be woken up by a dirty bathroom.
	firstHour    = 8
	logRetention = 60 * 24 * time.Hour
)

// Run checks for due tasks until ctx is done.
func (s *Service) Run(ctx context.Context) {
	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()
	for {
		if err := s.CheckTasks(ctx, time.Now()); err != nil && ctx.Err() == nil {
			slog.Error("checking due tasks failed", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// CheckTasks notifies the next assignees of tasks that are due today or overdue. Calling it
// again on the same day does not repeat anything.
func (s *Service) CheckTasks(ctx context.Context, now time.Time) error {
	if err := s.store.DeleteOldNotificationLog(ctx, now.Add(-logRetention)); err != nil {
		return err
	}
	households, err := s.store.ListHouseholds(ctx)
	if err != nil {
		return err
	}
	var errs []error
	for _, h := range households {
		if err := s.checkHousehold(ctx, h, now); err != nil {
			errs = append(errs, fmt.Errorf("household %s: %w", h.ID, err))
		}
	}
	return errors.Join(errs...)
}

func (s *Service) checkHousehold(ctx context.Context, h db.Household, now time.Time) error {
	loc, err := time.LoadLocation(h.Timezone)
	if err != nil {
		return err
	}
	if now.In(loc).Hour() < firstHour {
		return nil
	}
	snap, err := tasks.Load(ctx, s.store.Queries, h, now)
	if err != nil {
		return err
	}
	members, err := s.members(ctx, h, now)
	if err != nil {
		return err
	}
	due := map[uuid.UUID]int{}
	isDue := func(t tasks.State) bool { return t.Next != nil && t.Due != nil && *t.Due <= snap.Today }
	for _, t := range snap.Tasks {
		if isDue(t) {
			due[*t.Next]++
		}
	}
	var errs []error
	for _, t := range snap.Tasks {
		if !isDue(t) {
			continue
		}
		n := Notification{
			Type: TaskDue, Params: map[string]string{"task": t.Title},
			URL: appURL(h.ID, "/tasks/"+t.ID.String()), Tag: "task-" + t.ID.String(), DueTasks: due[*t.Next],
		}
		if t.Overdue {
			n.Type = TaskOverdue
			n.Params["count"] = fmt.Sprint(int(snap.Today - *t.Due))
		}
		errs = append(errs, s.send(ctx, now, members[*t.Next].userID, dayKey(t.ID.String(), snap.Today), n))
	}
	return errors.Join(errs...)
}

func dayKey(id string, day schedule.Day) string { return id + "/" + day.String() }
