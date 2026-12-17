package httpapi_test

import (
	"fmt"
	"maps"
	"math"
	"testing"

	"github.com/google/uuid"

	"roomies/internal/http/api"
)

// createTask creates a weekly task as admin unless overridden by extra.
func (f *flat) createTask(title string, extra obj) api.Task {
	f.t.Helper()
	body := obj{"title": title, "kind": "recurring", "intervalDays": 7}
	for k, v := range extra {
		body[k] = v
	}
	if body["kind"] == "one_off" {
		delete(body, "intervalDays")
	}
	var task api.Task
	f.clients[0].do("POST", f.path+"/tasks", body, 201, &task)
	return task
}

func (f *flat) task(id uuid.UUID) api.Task {
	f.t.Helper()
	var task api.Task
	f.clients[0].do("GET", f.path+"/tasks/"+id.String(), nil, 200, &task)
	return task
}

func (f *flat) complete(c client, id uuid.UUID) api.Completion {
	f.t.Helper()
	var done api.Completion
	c.do("POST", f.path+"/tasks/"+id.String()+"/complete", obj{}, 201, &done)
	return done
}

func TestTaskLifecycle(t *testing.T) {
	f := newFlat(t, "Anna", "Ben")
	anna, ben := f.clients[0], f.clients[1]
	var room api.Room
	anna.do("POST", f.path+"/rooms", obj{"name": "Küche", "template": "kitchen"}, 201, &room)

	task := f.createTask("Putzen", obj{"roomId": room.Id, "effortWeight": 2.5, "description": " Herd nicht vergessen "})
	if task.DueDate.MustGet().String() != "2026-03-09" || task.Overdue || task.NextAssigneeId.MustGet() != f.members[0] {
		t.Errorf("new task = %+v", task)
	}
	if task.EffortWeight != 2.5 || task.Description != "Herd nicht vergessen" || task.RoomId.MustGet() != room.Id {
		t.Errorf("new task = %+v", task)
	}

	f.advanceDays(7)
	if f.task(task.Id).Overdue {
		t.Error("overdue on the due day")
	}
	f.advanceDays(1)
	if !f.task(task.Id).Overdue {
		t.Error("not overdue the day after")
	}

	// Ben takes over Anna's turn: Anna stays next.
	done := f.complete(ben, task.Id)
	if done.MemberId != f.members[1] || done.AssigneeId.MustGet() != f.members[0] || !done.CanUndo {
		t.Errorf("completion = %+v", done)
	}
	got := f.task(task.Id)
	if got.NextAssigneeId.MustGet() != f.members[0] || got.DueDate.MustGet().String() != "2026-03-17" || got.Overdue {
		t.Errorf("after takeover = %+v", got)
	}
	if b := got.Balances; len(b) != 2 || b[0].Balance != -0.5 || b[1].Balance != 0.5 {
		t.Errorf("balances = %+v", b)
	}

	// Undo restores the previous state.
	anna.do("POST", fmt.Sprintf("%s/completions/%s/undo", f.path, done.Id), nil, 200, &done)
	if !done.Undone || done.CanUndo || !f.task(task.Id).Overdue {
		t.Errorf("after undo: %+v", done)
	}
	anna.fails("POST", fmt.Sprintf("%s/completions/%s/undo", f.path, done.Id), nil, 409, "already_undone")

	// Entering it for somebody else.
	anna.do("POST", f.path+"/tasks/"+task.Id.String()+"/complete", obj{"doerId": f.members[1]}, 201, &done)
	if done.MemberId != f.members[1] {
		t.Errorf("doer = %v", done.MemberId)
	}
	anna.fails("POST", f.path+"/tasks/"+task.Id.String()+"/complete", obj{"doerId": uuid.New()}, 400, "invalid_request")

	// Inactive tasks rest; deleted tasks are gone but stay in the history.
	anna.do("PATCH", f.path+"/tasks/"+task.Id.String(), obj{"active": false, "roomId": nil, "intervalDays": 3}, 200, &got)
	if got.Active || !got.DueDate.IsNull() || !got.NextAssigneeId.IsNull() || !got.RoomId.IsNull() || got.IntervalDays.MustGet() != 3 {
		t.Errorf("patched task = %+v", got)
	}
	ben.fails("POST", f.path+"/tasks/"+task.Id.String()+"/complete", obj{}, 409, "task_inactive")
	anna.do("DELETE", f.path+"/tasks/"+task.Id.String(), nil, 204, nil)
	anna.fails("GET", f.path+"/tasks/"+task.Id.String(), nil, 404, "not_found")
	var page api.CompletionPage
	ben.do("GET", f.path+"/completions", nil, 200, &page)
	if len(page.Items) != 1 || page.Items[0].TaskTitle != "Putzen" {
		t.Errorf("history = %+v", page)
	}
}

func TestOneOffTask(t *testing.T) {
	f := newFlat(t, "Anna", "Ben")
	task := f.createTask("Altglas", obj{"kind": "one_off"})
	if !task.DueDate.IsNull() || !task.NextAssigneeId.IsNull() || len(task.Balances) != 0 {
		t.Errorf("one-off task = %+v", task)
	}
	count := func() int {
		var list []api.Task
		f.clients[1].do("GET", f.path+"/tasks", nil, 200, &list)
		return len(list)
	}
	done := f.complete(f.clients[1], task.Id)
	if count() != 0 {
		t.Error("completed one-off task is still listed")
	}
	f.clients[0].fails("POST", f.path+"/tasks/"+task.Id.String()+"/complete", obj{}, 409, "already_completed")
	f.clients[1].do("POST", fmt.Sprintf("%s/completions/%s/undo", f.path, done.Id), nil, 200, nil)
	if count() != 1 {
		t.Error("undone one-off task is not listed")
	}
}

func TestUndoRules(t *testing.T) {
	f := newFlat(t, "Anna", "Ben", "Cem")
	task := f.createTask("Putzen", nil)
	done := f.complete(f.clients[1], task.Id)
	undo := fmt.Sprintf("%s/completions/%s/undo", f.path, done.Id)
	f.clients[2].fails("POST", undo, nil, 403, "forbidden")
	f.clients[2].fails("POST", fmt.Sprintf("%s/completions/%s/undo", f.path, uuid.New()), nil, 404, "not_found")
	f.advanceDays(2)
	f.clients[1].fails("POST", undo, nil, 409, "undo_expired")
}

func TestTaskValidation(t *testing.T) {
	f := newFlat(t, "Anna", "Ben")
	other := newHouseholdOf(f, "Eve")
	var me api.Me
	other.do("GET", "/me", nil, 200, &me)
	var foreignRoom api.Room
	other.do("POST", "/households/"+me.Households[0].Id.String()+"/rooms", obj{"name": "Bad", "template": "bathroom"}, 201, &foreignRoom)

	for name, body := range map[string]obj{
		"no title":            {"title": " ", "kind": "recurring", "intervalDays": 7},
		"no interval":         {"title": "x", "kind": "recurring"},
		"zero interval":       {"title": "x", "kind": "recurring", "intervalDays": 0},
		"huge interval":       {"title": "x", "kind": "recurring", "intervalDays": 1 << 40},
		"one-off interval":    {"title": "x", "kind": "one_off", "intervalDays": 7},
		"unknown kind":        {"title": "x", "kind": "sometimes"},
		"zero effort":         {"title": "x", "kind": "one_off", "effortWeight": 0},
		"negative points":     {"title": "x", "kind": "one_off", "points": -1},
		"zero deadline":       {"title": "x", "kind": "one_off", "pointsDeadlineHours": 0},
		"foreign room":        {"title": "x", "kind": "one_off", "roomId": foreignRoom.Id},
		"foreign participant": {"title": "x", "kind": "one_off", "participantIds": []any{me.Households[0].MembershipId}},
	} {
		t.Log(name)
		f.clients[0].fails("POST", f.path+"/tasks", body, 400, "invalid_request")
	}
	f.clients[1].fails("POST", f.path+"/tasks", obj{"title": "x", "kind": "one_off"}, 403, "forbidden")

	task := f.createTask("Putzen", nil)
	path := f.path + "/tasks/" + task.Id.String()
	f.clients[1].fails("PATCH", path, obj{"title": "x"}, 403, "forbidden")
	f.clients[1].fails("DELETE", path, nil, 403, "forbidden")
	f.clients[0].fails("DELETE", f.path+"/tasks/"+uuid.NewString(), nil, 404, "not_found")
	// A task of another household is not reachable through the own one.
	other.fails("GET", "/households/"+me.Households[0].Id.String()+"/tasks/"+task.Id.String(), nil, 404, "not_found")
}

// Changing a task must not change what happened before (handover 002, section 3).
func TestSettingChangesKeepBalances(t *testing.T) {
	f := newFlat(t, "Anna", "Ben", "Cem")
	task := f.createTask("Bad putzen", nil)
	path := f.path + "/tasks/" + task.Id.String()
	balances := func() map[uuid.UUID]float64 {
		f.clients[0].do("GET", path, nil, 200, &task)
		res := map[uuid.UUID]float64{}
		for _, b := range task.Balances {
			res[b.MemberId] = b.Balance
		}
		return res
	}
	f.clients[0].do("POST", f.path+"/absences", obj{"startDate": "2026-03-02", "endDate": "2026-03-20", "memberId": f.members[2]}, 201, nil)
	f.advanceDays(14)
	f.complete(f.clients[0], task.Id)
	f.advanceDays(1)
	before := balances()

	// The grace period of Cem's absence must not grow to 30 days, nor may Cem's share vanish.
	// The second change on the same day replaces the first one.
	f.clients[0].do("PATCH", path, obj{"intervalDays": 30, "participantIds": []any{f.members[2]}}, 200, nil)
	f.clients[0].do("PATCH", path, obj{"participantIds": []any{f.members[0], f.members[1]}}, 200, nil)
	if after := balances(); !maps.Equal(before, after) {
		t.Errorf("balances changed from %v to %v", before, after)
	}
	if task.IntervalDays.MustGet() != 30 || len(task.ParticipantIds) != 2 {
		t.Errorf("task = %+v", task)
	}

	f.advanceDays(7)
	f.complete(f.clients[1], task.Id)
	if after := balances(); after[f.members[2]] != before[f.members[2]] || after[f.members[1]] <= before[f.members[1]] {
		t.Errorf("after the next completion: %v, before: %v", after, before)
	}
}

func TestParticipants(t *testing.T) {
	f := newFlat(t, "Anna", "Ben", "Cem")
	task := f.createTask("Katzenklo", obj{"participantIds": []any{f.members[1], f.members[2]}})
	if len(task.ParticipantIds) != 2 || task.NextAssigneeId.MustGet() != f.members[1] {
		t.Errorf("task = %+v", task)
	}
	f.clients[0].do("PATCH", f.path+"/tasks/"+task.Id.String(), obj{"participantIds": []any{}}, 200, &task)
	if len(task.ParticipantIds) != 0 || task.NextAssigneeId.MustGet() != f.members[0] {
		t.Errorf("task = %+v", task)
	}
}

func TestRooms(t *testing.T) {
	f := newFlat(t, "Anna", "Ben")
	anna, ben := f.clients[0], f.clients[1]
	var kitchen, bath api.Room
	anna.do("POST", f.path+"/rooms", obj{"name": "Küche", "template": "kitchen"}, 201, &kitchen)
	anna.do("POST", f.path+"/rooms", obj{"name": "Bad", "template": "bathroom"}, 201, &bath)
	anna.do("PATCH", f.path+"/rooms/"+bath.Id.String(), obj{"sortOrder": 0, "name": "Oberes Bad"}, 200, nil)
	var rooms []api.Room
	ben.do("GET", f.path+"/rooms", nil, 200, &rooms)
	if len(rooms) != 2 || rooms[0].Name != "Oberes Bad" || rooms[1].Id != kitchen.Id {
		t.Errorf("rooms = %+v", rooms)
	}

	task := f.createTask("Putzen", obj{"roomId": kitchen.Id})
	anna.do("DELETE", f.path+"/rooms/"+kitchen.Id.String(), nil, 204, nil)
	if !f.task(task.Id).RoomId.IsNull() {
		t.Error("task still refers to the deleted room")
	}
	anna.fails("DELETE", f.path+"/rooms/"+kitchen.Id.String(), nil, 404, "not_found")
	anna.fails("POST", f.path+"/rooms", obj{"name": "x", "template": "dungeon"}, 400, "invalid_request")
	ben.fails("POST", f.path+"/rooms", obj{"name": "x", "template": "living"}, 403, "forbidden")
	ben.fails("PATCH", f.path+"/rooms/"+bath.Id.String(), obj{}, 403, "forbidden")
	ben.fails("DELETE", f.path+"/rooms/"+bath.Id.String(), nil, 403, "forbidden")
}

func TestAbsences(t *testing.T) {
	f := newFlat(t, "Anna", "Ben")
	anna, ben := f.clients[0], f.clients[1]
	task := f.createTask("Putzen", nil)

	var away api.Absence
	ben.fails("POST", f.path+"/absences", obj{"startDate": "2026-03-02", "endDate": "2026-03-02"}, 400, "invalid_request")
	ben.fails("POST", f.path+"/absences", obj{"startDate": "2026-03-02", "memberId": f.members[0]}, 403, "forbidden")
	anna.do("POST", f.path+"/absences", obj{"startDate": "2026-03-02", "endDate": "2026-03-04", "note": "Oma"}, 201, &away)

	overview := func() api.Household {
		var h api.Household
		ben.do("GET", f.path, nil, 200, &h)
		return h
	}
	if a := overview().Members[0].Absence; a.IsNull() || a.MustGet().Note != "Oma" {
		t.Errorf("current absence = %+v", a)
	}
	if f.task(task.Id).NextAssigneeId.MustGet() != f.members[1] {
		t.Error("the absent member is still assigned")
	}
	f.advanceDays(2) // day of return
	if !overview().Members[0].Absence.IsNull() || f.task(task.Id).NextAssigneeId.MustGet() != f.members[0] {
		t.Error("still absent on the day of return")
	}

	path := f.path + "/absences/" + away.Id.String()
	ben.fails("PATCH", path, obj{"note": "x"}, 403, "forbidden")
	ben.fails("DELETE", path, nil, 403, "forbidden")
	anna.do("PATCH", path, obj{"endDate": nil}, 200, &away)
	if !away.EndDate.IsNull() || away.Note != "Oma" || overview().Members[0].Absence.IsNull() {
		t.Errorf("open-ended absence = %+v", away)
	}

	// If absences overlap, the one that ends last tells when somebody is back.
	var short api.Absence
	anna.do("POST", f.path+"/absences", obj{"startDate": "2026-03-03", "endDate": "2026-03-06"}, 201, &short)
	for _, end := range []any{nil, "2026-03-05", "2026-03-20"} {
		anna.do("PATCH", path, obj{"endDate": end}, 200, &away)
		want := away.Id
		if end == "2026-03-05" {
			want = short.Id
		}
		if got := overview().Members[0].Absence.MustGet().Id; got != want {
			t.Errorf("end %v: the wrong absence is shown", end)
		}
	}
	anna.do("DELETE", f.path+"/absences/"+short.Id.String(), nil, 204, nil)

	// Admins may enter absences for others.
	var bens api.Absence
	anna.do("POST", f.path+"/absences", obj{"startDate": "2026-03-04", "memberId": f.members[1]}, 201, &bens)
	if !f.task(task.Id).NextAssigneeId.IsNull() {
		t.Error("somebody is assigned although everybody is away")
	}
	ben.do("DELETE", f.path+"/absences/"+bens.Id.String(), nil, 204, nil)
	var list []api.Absence
	ben.do("GET", f.path+"/absences", nil, 200, &list)
	if len(list) != 1 {
		t.Errorf("absences = %+v", list)
	}
	ben.fails("DELETE", f.path+"/absences/"+bens.Id.String(), nil, 404, "not_found")
}

func TestHistoryPagination(t *testing.T) {
	f := newFlat(t, "Anna")
	task := f.createTask("Putzen", nil)
	var want []uuid.UUID
	for range 5 {
		want = append([]uuid.UUID{f.complete(f.clients[0], task.Id).Id}, want...) // all at the same instant
	}
	var got []uuid.UUID
	query := "?limit=2"
	for pages := 0; pages < 5; pages++ {
		var page api.CompletionPage
		f.clients[0].do("GET", f.path+"/completions"+query, nil, 200, &page)
		for _, c := range page.Items {
			got = append(got, c.Id)
		}
		if page.NextBefore.IsNull() {
			break
		}
		query = "?limit=2&before=" + page.NextBefore.MustGet().String()
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("history = %v, want %v", got, want)
	}
	f.clients[0].fails("GET", f.path+"/completions?limit=1000", nil, 400, "invalid_request")
}

func TestStats(t *testing.T) {
	f := newFlat(t, "Anna", "Ben")
	cleaning := f.createTask("Putzen", obj{"effortWeight": 2})
	glass := f.createTask("Altglas", obj{"kind": "one_off", "effortWeight": 0.5})
	f.complete(f.clients[0], cleaning.Id)
	f.complete(f.clients[1], cleaning.Id)
	f.complete(f.clients[0], glass.Id)

	var s api.Stats
	f.clients[1].do("GET", f.path+"/stats", nil, 200, &s)
	if len(s.Members) != 2 || s.Members[0].Completions != 2 || s.Members[0].Effort != 2.5 || math.Abs(s.Members[0].Share-2.0/3) > 1e-9 {
		t.Errorf("member stats = %+v", s.Members)
	}
	if len(s.Tasks) != 1 || s.Tasks[0].Members[1].Completions != 1 || s.Tasks[0].Members[1].Balance != 0 {
		t.Errorf("task stats = %+v", s.Tasks)
	}
}
