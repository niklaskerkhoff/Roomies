// Package tasks loads the task history of a household and derives the current state of
// every task (due date, next assignee, balances) from it.
package tasks

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"roomies/internal/fairness"
	"roomies/internal/schedule"
	"roomies/internal/store/db"
)

// Snapshot is the state of all tasks of a household at one point in time.
type Snapshot struct {
	Household db.Household
	Loc       *time.Location
	Now       time.Time
	Today     schedule.Day
	Tasks     []State

	members []fairness.Member
}

// State is a task with everything derived from its history.
type State struct {
	db.Task
	Participants []uuid.UUID     // current ones, empty means all
	Completions  []db.Completion // valid ones, oldest first
	Due          *schedule.Day   // nil for one-off and inactive tasks
	Overdue      bool
	Next         *uuid.UUID // nil if nobody is available or the task has no rotation
	Balances     map[uuid.UUID]float64
}

// Last returns the most recent completion or nil.
func (s State) Last() *db.Completion {
	if len(s.Completions) == 0 {
		return nil
	}
	return &s.Completions[len(s.Completions)-1]
}

// Recurring reports whether the task takes part in the rotation.
func (s State) Recurring() bool { return s.Kind == "recurring" }

// Finished reports whether this is a one-off task that has been done.
func (s State) Finished() bool { return !s.Recurring() && len(s.Completions) > 0 }

// Load computes the snapshot of a household.
func Load(ctx context.Context, q *db.Queries, household db.Household, now time.Time) (*Snapshot, error) {
	loc, err := time.LoadLocation(household.Timezone)
	if err != nil {
		return nil, err
	}
	snap := &Snapshot{Household: household, Loc: loc, Now: now, Today: schedule.DayOf(now, loc)}

	members, err := q.ListMembers(ctx, household.ID)
	if err != nil {
		return nil, fmt.Errorf("list members: %w", err)
	}
	absences, err := q.ListAbsences(ctx, household.ID)
	if err != nil {
		return nil, fmt.Errorf("list absences: %w", err)
	}
	rows, err := q.ListTasks(ctx, household.ID)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	settings, err := q.ListTaskSettings(ctx, household.ID)
	if err != nil {
		return nil, fmt.Errorf("list settings: %w", err)
	}
	completions, err := q.ListValidCompletions(ctx, household.ID)
	if err != nil {
		return nil, fmt.Errorf("list completions: %w", err)
	}

	byMember := map[uuid.UUID][]fairness.Range{}
	for _, a := range absences {
		byMember[a.MembershipID] = append(byMember[a.MembershipID],
			fairness.Range{Start: schedule.FromTime(a.StartDate), End: dayPtr(a.EndDate)})
	}
	for _, row := range members {
		m := row.Membership
		snap.members = append(snap.members, fairness.Member{
			ID: m.ID.String(), JoinedAt: schedule.FromTime(m.JoinedAt), LeftAt: dayPtr(m.LeftAt), Absences: byMember[m.ID],
		})
	}

	settingsOf := map[uuid.UUID][]db.TaskSetting{}
	for _, s := range settings {
		settingsOf[s.TaskID] = append(settingsOf[s.TaskID], s)
	}
	completionsOf := map[uuid.UUID][]db.Completion{}
	for _, c := range completions {
		completionsOf[c.TaskID] = append(completionsOf[c.TaskID], c)
	}
	for _, t := range rows {
		snap.Tasks = append(snap.Tasks, snap.state(t, settingsOf[t.ID], completionsOf[t.ID]))
	}
	return snap, nil
}

// Task returns the state of one task.
func (s *Snapshot) Task(id uuid.UUID) (State, bool) {
	for _, t := range s.Tasks {
		if t.ID == id {
			return t, true
		}
	}
	return State{}, false
}

// state derives the state of a task. Every task has at least one version of its settings.
func (s *Snapshot) state(t db.Task, settings []db.TaskSetting, completions []db.Completion) State {
	state := State{Task: t, Participants: settings[len(settings)-1].ParticipantIds, Completions: completions}
	if !state.Recurring() {
		return state
	}
	task := fairness.Task{CreatedDay: schedule.DayOf(t.CreatedAt, s.Loc)}
	for _, v := range settings {
		version := fairness.Settings{ValidFrom: schedule.FromTime(v.ValidFrom), IntervalDays: int(*v.IntervalDays)}
		for _, id := range v.ParticipantIds {
			version.Participants = append(version.Participants, id.String())
		}
		task.Settings = append(task.Settings, version)
	}
	for _, c := range completions {
		task.Completions = append(task.Completions, fairness.Completion{
			DoerID: c.MembershipID.String(), Day: schedule.DayOf(c.CompletedAt, s.Loc),
		})
	}
	result := fairness.Compute(s.members, task, s.Today)

	state.Balances = make(map[uuid.UUID]float64, len(result.Balances))
	for id, balance := range result.Balances {
		state.Balances[uuid.MustParse(id)] = balance
	}
	if !t.Active {
		return state
	}
	if result.NextID != "" {
		next := uuid.MustParse(result.NextID)
		state.Next = &next
	}
	var lastDone *schedule.Day
	if n := len(task.Completions); n > 0 {
		lastDone = &task.Completions[n-1].Day
	}
	due := schedule.Due(task.CreatedDay, lastDone, int(*t.IntervalDays))
	state.Due = &due
	state.Overdue = schedule.Overdue(due, s.Today)
	return state
}

// SaveSettings stores the settings of a task that influence fairness. They apply from the
// given day on and replace an earlier change of the same day.
func SaveSettings(ctx context.Context, q *db.Queries, taskID uuid.UUID, from schedule.Day, intervalDays *int32, participants []uuid.UUID) error {
	// Later versions can exist if the timezone of the household was changed.
	if err := q.DeleteTaskSettingsFrom(ctx, db.DeleteTaskSettingsFromParams{TaskID: taskID, Day: from.Time()}); err != nil {
		return err
	}
	return q.CreateTaskSettings(ctx, db.CreateTaskSettingsParams{
		TaskID: taskID, ValidFrom: from.Time(), IntervalDays: intervalDays, ParticipantIds: append([]uuid.UUID{}, participants...),
	})
}

func dayPtr(t *time.Time) *schedule.Day {
	if t == nil {
		return nil
	}
	d := schedule.FromTime(*t)
	return &d
}
