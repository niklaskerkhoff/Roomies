package httpapi

import (
	"bytes"
	"context"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"roomies/internal/http/api"
	"roomies/internal/points"
	"roomies/internal/realtime"
	"roomies/internal/store"
	"roomies/internal/store/db"
	"roomies/internal/tasks"
)

const undoWindow = 24 * time.Hour

// ListTasks implements GET /households/{hid}/tasks.
func (s *Server) ListTasks(ctx context.Context, req api.ListTasksRequestObject) (api.ListTasksResponseObject, error) {
	a, err := s.access(ctx, req.Hid)
	if err != nil {
		return nil, err
	}
	snap, err := tasks.Load(ctx, s.store.Queries, a.household, a.now)
	if err != nil {
		return nil, err
	}
	active, err := s.activeMembers(ctx, a)
	if err != nil {
		return nil, err
	}
	res := api.ListTasks200JSONResponse{}
	for _, t := range snap.Tasks {
		if !t.Finished() {
			res = append(res, toTask(t, snap.Loc, active))
		}
	}
	return res, nil
}

// GetTask implements GET /households/{hid}/tasks/{tid}.
func (s *Server) GetTask(ctx context.Context, req api.GetTaskRequestObject) (api.GetTaskResponseObject, error) {
	a, err := s.access(ctx, req.Hid)
	if err != nil {
		return nil, err
	}
	t, err := s.task(ctx, a, req.Tid)
	return api.GetTask200JSONResponse(t), err
}

func (s *Server) task(ctx context.Context, a access, id uuid.UUID) (api.Task, error) {
	snap, err := tasks.Load(ctx, s.store.Queries, a.household, a.now)
	if err != nil {
		return api.Task{}, err
	}
	t, ok := snap.Task(id)
	if !ok {
		return api.Task{}, errNotFound
	}
	active, err := s.activeMembers(ctx, a)
	return toTask(t, snap.Loc, active), err
}

// activeMembers returns the ids of everybody living in the household today, in order of joining.
func (s *Server) activeMembers(ctx context.Context, a access) ([]uuid.UUID, error) {
	rows, err := s.store.ListMembers(ctx, a.household.ID)
	if err != nil {
		return nil, err
	}
	var ids []uuid.UUID
	for _, r := range rows {
		if store.ActiveOn(r.Membership, a.today) {
			ids = append(ids, r.Membership.ID)
		}
	}
	return ids, nil
}

// CreateTask implements POST /households/{hid}/tasks.
func (s *Server) CreateTask(ctx context.Context, req api.CreateTaskRequestObject) (api.CreateTaskResponseObject, error) {
	a, err := s.adminAccess(ctx, req.Hid)
	if err != nil {
		return nil, err
	}
	b := req.Body
	if !b.Kind.Valid() {
		return nil, invalid("unknown kind")
	}
	t := db.Task{
		ID: store.NewID(), HouseholdID: req.Hid, RoomID: patchNull(nil, b.RoomId), Title: b.Title, Description: or(b.Description, ""),
		Kind: string(b.Kind), IntervalDays: toInt32(patchNull(nil, b.IntervalDays)), EffortWeight: or(b.EffortWeight, 1),
		Points: *toInt32(ptr(or(b.Points, 0))), PointsDeadlineHours: toInt32(patchNull(nil, b.PointsDeadlineHours)), Active: true,
	}
	if t, err = s.cleanTask(ctx, t); err != nil {
		return nil, err
	}
	err = s.store.InTx(ctx, func(q *db.Queries) error {
		if _, err := q.CreateTask(ctx, db.CreateTaskParams{
			ID: t.ID, HouseholdID: t.HouseholdID, RoomID: t.RoomID, Title: t.Title, Description: t.Description, Kind: t.Kind,
			IntervalDays: t.IntervalDays, EffortWeight: t.EffortWeight, Points: t.Points,
			PointsDeadlineHours: t.PointsDeadlineHours, CreatedAt: a.now,
		}); err != nil {
			return err
		}
		participants, err := cleanParticipants(ctx, q, req.Hid, or(b.ParticipantIds, nil))
		if err != nil {
			return err
		}
		return tasks.SaveSettings(ctx, q, t.ID, a.today, t.IntervalDays, participants)
	})
	if err != nil {
		return nil, err
	}
	s.hub.Publish(req.Hid, realtime.TaskUpdated, t.ID)
	res, err := s.task(ctx, a, t.ID)
	return api.CreateTask201JSONResponse(res), err
}

// UpdateTask implements PATCH /households/{hid}/tasks/{tid}.
func (s *Server) UpdateTask(ctx context.Context, req api.UpdateTaskRequestObject) (api.UpdateTaskResponseObject, error) {
	a, err := s.adminAccess(ctx, req.Hid)
	if err != nil {
		return nil, err
	}
	b := req.Body
	err = s.store.InTx(ctx, func(q *db.Queries) error {
		t, err := q.LockTask(ctx, db.LockTaskParams{ID: req.Tid, HouseholdID: req.Hid})
		if store.IsNotFound(err) {
			return errNotFound
		} else if err != nil {
			return err
		}
		t.RoomID = patchNull(t.RoomID, b.RoomId)
		t.Title = or(b.Title, t.Title)
		t.Description = or(b.Description, t.Description)
		if b.IntervalDays != nil {
			t.IntervalDays = toInt32(b.IntervalDays)
		}
		t.EffortWeight = or(b.EffortWeight, t.EffortWeight)
		if b.Points != nil {
			t.Points = *toInt32(b.Points)
		}
		if b.PointsDeadlineHours.IsSpecified() {
			t.PointsDeadlineHours = toInt32(patchNull(nil, b.PointsDeadlineHours))
		}
		t.Active = or(b.Active, t.Active)
		if t, err = s.cleanTask(ctx, t); err != nil {
			return err
		}
		if _, err := q.UpdateTask(ctx, db.UpdateTaskParams{
			ID: t.ID, RoomID: t.RoomID, Title: t.Title, Description: t.Description, IntervalDays: t.IntervalDays,
			EffortWeight: t.EffortWeight, Points: t.Points, PointsDeadlineHours: t.PointsDeadlineHours, Active: t.Active,
		}); err != nil {
			return err
		}
		old, err := q.GetLatestTaskSettings(ctx, t.ID)
		if err != nil {
			return err
		}
		participants := old.ParticipantIds
		if b.ParticipantIds != nil {
			if participants, err = cleanParticipants(ctx, q, req.Hid, *b.ParticipantIds); err != nil {
				return err
			}
		}
		if slices.Equal(participants, old.ParticipantIds) && or(t.IntervalDays, 0) == or(old.IntervalDays, 0) {
			return nil
		}
		return tasks.SaveSettings(ctx, q, t.ID, a.today, t.IntervalDays, participants)
	})
	if err != nil {
		return nil, err
	}
	s.hub.Publish(req.Hid, realtime.TaskUpdated, req.Tid)
	res, err := s.task(ctx, a, req.Tid)
	return api.UpdateTask200JSONResponse(res), err
}

// DeleteTask implements DELETE /households/{hid}/tasks/{tid}.
func (s *Server) DeleteTask(ctx context.Context, req api.DeleteTaskRequestObject) (api.DeleteTaskResponseObject, error) {
	a, err := s.adminAccess(ctx, req.Hid)
	if err != nil {
		return nil, err
	}
	n, err := s.store.DeleteTask(ctx, db.DeleteTaskParams{ID: req.Tid, HouseholdID: req.Hid, Now: a.now})
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, errNotFound
	}
	s.hub.Publish(req.Hid, realtime.TaskUpdated, req.Tid)
	return api.DeleteTask204Response{}, nil
}

// cleanTask validates a task before it is written.
func (s *Server) cleanTask(ctx context.Context, t db.Task) (db.Task, error) {
	var err error
	if t.Title, err = cleanText("title", t.Title, 80); err != nil {
		return t, err
	}
	t.Description = strings.TrimSpace(t.Description)
	if utf8.RuneCountInString(t.Description) > 1000 {
		return t, invalid("description must have at most 1000 characters")
	}
	if t.Kind == string(api.Recurring) {
		if t.IntervalDays == nil {
			return t, invalid("intervalDays is required for recurring tasks")
		}
		if err := inRange("intervalDays", int(*t.IntervalDays), 1, 365); err != nil {
			return t, err
		}
	} else if t.IntervalDays != nil {
		return t, invalid("one-off tasks have no intervalDays")
	}
	if !(t.EffortWeight >= 0.1 && t.EffortWeight <= 10) {
		return t, invalid("effortWeight must be between 0.1 and 10")
	}
	if err := inRange("points", int(t.Points), 0, 1000); err != nil {
		return t, err
	}
	if t.PointsDeadlineHours != nil {
		if err := inRange("pointsDeadlineHours", int(*t.PointsDeadlineHours), 1, 8760); err != nil {
			return t, err
		}
	}
	if t.RoomID != nil {
		if _, err := s.store.GetRoom(ctx, db.GetRoomParams{ID: *t.RoomID, HouseholdID: t.HouseholdID}); store.IsNotFound(err) {
			return t, invalid("unknown room")
		} else if err != nil {
			return t, err
		}
	}
	return t, nil
}

// cleanParticipants checks that all ids belong to the household and returns them sorted.
func cleanParticipants(ctx context.Context, q *db.Queries, householdID uuid.UUID, ids []uuid.UUID) ([]uuid.UUID, error) {
	for _, id := range ids {
		if _, err := q.GetMembership(ctx, db.GetMembershipParams{ID: id, HouseholdID: householdID}); store.IsNotFound(err) {
			return nil, invalid("unknown participant")
		} else if err != nil {
			return nil, err
		}
	}
	ids = slices.Clone(ids)
	slices.SortFunc(ids, func(a, b uuid.UUID) int { return bytes.Compare(a[:], b[:]) })
	return slices.Compact(ids), nil
}

// CompleteTask implements POST /households/{hid}/tasks/{tid}/complete.
func (s *Server) CompleteTask(ctx context.Context, req api.CompleteTaskRequestObject) (api.CompleteTaskResponseObject, error) {
	a, err := s.access(ctx, req.Hid)
	if err != nil {
		return nil, err
	}
	doer := a.member
	if id := req.Body.DoerId; id != nil && *id != doer.ID {
		doer, err = s.store.GetMembership(ctx, db.GetMembershipParams{ID: *id, HouseholdID: req.Hid})
		if store.IsNotFound(err) || (err == nil && !store.ActiveOn(doer, a.today)) {
			return nil, invalid("the doer is not an active member")
		} else if err != nil {
			return nil, err
		}
	}

	var task tasks.State
	var completion db.Completion
	err = s.store.InTx(ctx, func(q *db.Queries) error {
		// The lock makes concurrent completions see each other.
		if _, err := q.LockTask(ctx, db.LockTaskParams{ID: req.Tid, HouseholdID: req.Hid}); store.IsNotFound(err) {
			return errNotFound
		} else if err != nil {
			return err
		}
		snap, err := tasks.Load(ctx, q, a.household, a.now)
		if err != nil {
			return err
		}
		task, _ = snap.Task(req.Tid)
		if task.Finished() {
			return newProblem(http.StatusConflict, "already_completed")
		}
		if !task.Active {
			return newProblem(http.StatusConflict, "task_inactive")
		}
		completion, err = q.CreateCompletion(ctx, db.CreateCompletionParams{
			ID: store.NewID(), TaskID: task.ID, MembershipID: doer.ID, AssigneeMembershipID: task.Next, CompletedAt: a.now,
			PointsAwarded: points.Award(task.Points, pointsDeadline(task, a.loc), a.now),
		})
		if err != nil {
			return err
		}
		return addPoints(ctx, q, a, doer.ID, completion.PointsAwarded, points.ReasonTask, completion.ID)
	})
	if err != nil {
		return nil, err
	}
	s.hub.Publish(req.Hid, realtime.TaskCompleted, req.Tid)
	if task.Next != nil && *task.Next != a.member.ID { // they know if they entered it themselves
		s.notify.TaskCompleted(a.household, completion, task.Title)
	}
	if completion.PointsAwarded != 0 {
		s.hub.Publish(req.Hid, realtime.PointsChanged, doer.ID)
	}
	return api.CompleteTask201JSONResponse(toCompletion(completion, task.Title, a)), nil
}

// UndoCompletion implements POST /households/{hid}/completions/{cid}/undo.
func (s *Server) UndoCompletion(ctx context.Context, req api.UndoCompletionRequestObject) (api.UndoCompletionResponseObject, error) {
	a, err := s.access(ctx, req.Hid)
	if err != nil {
		return nil, err
	}
	var row db.LockCompletionRow
	err = s.store.InTx(ctx, func(q *db.Queries) error {
		var err error
		row, err = q.LockCompletion(ctx, db.LockCompletionParams{ID: req.Cid, HouseholdID: req.Hid})
		if store.IsNotFound(err) {
			return errNotFound
		} else if err != nil {
			return err
		}
		c := row.Completion
		switch {
		case c.UndoneAt != nil:
			return newProblem(http.StatusConflict, "already_undone")
		case !mayUndo(c, a):
			return errForbidden
		case a.now.Sub(c.CompletedAt) > undoWindow:
			return newProblem(http.StatusConflict, "undo_expired")
		}
		if row.Completion, err = q.UndoCompletion(ctx, db.UndoCompletionParams{ID: c.ID, Now: a.now}); err != nil {
			return err
		}
		// This may lead to a negative balance if the points have been spent already.
		return addPoints(ctx, q, a, c.MembershipID, -c.PointsAwarded, points.ReasonTask, c.ID)
	})
	if err != nil {
		return nil, err
	}
	s.hub.Publish(req.Hid, realtime.CompletionUndone, req.Cid)
	if row.Completion.PointsAwarded != 0 {
		s.hub.Publish(req.Hid, realtime.PointsChanged, row.Completion.MembershipID)
	}
	return api.UndoCompletion200JSONResponse(toCompletion(row.Completion, row.Title, a)), nil
}

func mayUndo(c db.Completion, a access) bool { return a.admin() || c.MembershipID == a.member.ID }

// ListCompletions implements GET /households/{hid}/completions.
func (s *Server) ListCompletions(ctx context.Context, req api.ListCompletionsRequestObject) (api.ListCompletionsResponseObject, error) {
	a, err := s.access(ctx, req.Hid)
	if err != nil {
		return nil, err
	}
	limit := or(req.Params.Limit, 30)
	if err := inRange("limit", limit, 1, 100); err != nil {
		return nil, err
	}
	// One extra row tells whether there is another page.
	rows, err := s.store.ListCompletions(ctx, db.ListCompletionsParams{
		HouseholdID: req.Hid, Before: req.Params.Before, PageSize: int32(limit + 1),
	})
	if err != nil {
		return nil, err
	}
	res := api.ListCompletions200JSONResponse{Items: []api.Completion{}, NextBefore: null[uuid.UUID](nil)}
	if len(rows) > limit {
		rows = rows[:limit]
		res.NextBefore.Set(rows[limit-1].Completion.ID)
	}
	for _, r := range rows {
		res.Items = append(res.Items, toCompletion(r.Completion, r.Title, a))
	}
	return res, nil
}

// GetStats implements GET /households/{hid}/stats.
func (s *Server) GetStats(ctx context.Context, req api.GetStatsRequestObject) (api.GetStatsResponseObject, error) {
	a, err := s.access(ctx, req.Hid)
	if err != nil {
		return nil, err
	}
	snap, err := tasks.Load(ctx, s.store.Queries, a.household, a.now)
	if err != nil {
		return nil, err
	}
	counts, err := s.store.CountCompletionsByMember(ctx, req.Hid)
	if err != nil {
		return nil, err
	}
	active, err := s.activeMembers(ctx, a)
	if err != nil {
		return nil, err
	}

	total := int64(0)
	byMember := map[uuid.UUID]db.CountCompletionsByMemberRow{}
	for _, c := range counts {
		total += c.Completions
		byMember[c.MembershipID] = c
	}
	res := api.GetStats200JSONResponse{Members: []api.MemberStats{}, Tasks: []api.TaskStats{}}
	for _, id := range active {
		m := api.MemberStats{MemberId: id, Completions: int(byMember[id].Completions), Effort: byMember[id].Effort}
		if total > 0 {
			m.Share = float64(m.Completions) / float64(total)
		}
		res.Members = append(res.Members, m)
	}
	for _, t := range snap.Tasks {
		if !t.Recurring() {
			continue
		}
		done := map[uuid.UUID]int{}
		for _, c := range t.Completions {
			done[c.MembershipID]++
		}
		stats := api.TaskStats{TaskId: t.ID, Title: t.Title}
		for _, id := range active {
			stats.Members = append(stats.Members, struct {
				Balance     float64   `json:"balance"`
				Completions int       `json:"completions"`
				MemberId    uuid.UUID `json:"memberId"`
			}{t.Balances[id], done[id], id})
		}
		res.Tasks = append(res.Tasks, stats)
	}
	return res, nil
}

func toTask(t tasks.State, loc *time.Location, active []uuid.UUID) api.Task {
	res := api.Task{
		Id: t.ID, RoomId: null(t.RoomID), Title: t.Title, Description: t.Description, Kind: api.TaskKind(t.Kind),
		IntervalDays: null(toInt(t.IntervalDays)), EffortWeight: t.EffortWeight, Points: int(t.Points),
		PointsDeadlineHours: null(toInt(t.PointsDeadlineHours)),
		PointsDeadlineAt:    null(pointsDeadline(t, loc)), Active: t.Active, ParticipantIds: append([]uuid.UUID{}, t.Participants...),
		CreatedAt: t.CreatedAt, LastCompletedAt: null[time.Time](nil), LastCompletedBy: null[uuid.UUID](nil),
		DueDate: null(datePtr(nil)), Overdue: t.Overdue, NextAssigneeId: null(t.Next), Balances: []api.Balance{},
	}
	if last := t.Last(); last != nil {
		res.LastCompletedAt.Set(last.CompletedAt)
		res.LastCompletedBy.Set(last.MembershipID)
	}
	if t.Due != nil {
		res.DueDate.Set(date(t.Due.Time()))
	}
	if t.Recurring() {
		for _, id := range active {
			res.Balances = append(res.Balances, api.Balance{MemberId: id, Balance: t.Balances[id]})
		}
	}
	return res
}

func pointsDeadline(t tasks.State, loc *time.Location) *time.Time {
	return points.Deadline(t.PointsDeadlineHours, t.Due, t.CreatedAt, loc)
}

func toCompletion(c db.Completion, title string, a access) api.Completion {
	return api.Completion{
		Id: c.ID, TaskId: c.TaskID, TaskTitle: title, MemberId: c.MembershipID, AssigneeId: null(c.AssigneeMembershipID),
		CompletedAt: c.CompletedAt, PointsAwarded: int(c.PointsAwarded), Undone: c.UndoneAt != nil,
		CanUndo: c.UndoneAt == nil && mayUndo(c, a) && a.now.Sub(c.CompletedAt) <= undoWindow,
	}
}

func toInt(p *int32) *int {
	if p == nil {
		return nil
	}
	v := int(*p)
	return &v
}

// toInt32 converts for the database. Out of range values become invalid (negative), so
// that validation rejects them instead of silently wrapping around.
func toInt32(p *int) *int32 {
	if p == nil {
		return nil
	}
	v := int32(-1)
	if *p >= 0 && *p <= 1<<30 {
		v = int32(*p)
	}
	return &v
}
