// Package fairness decides who is next for a recurring task.
//
// It is pure and deterministic: the result is a function of the complete history of a
// task, nothing is stored. Facts that become known later (a forgotten absence, an undone
// completion) therefore act as if they had been known from the start. Changed settings of
// the task, in contrast, only apply from the day of the change on.
//
// Every completion is worth one unit. The doer is credited with it and everybody who was
// present while the mess accumulated is debited with a share, so the balances of all
// members always add up to zero. Whoever has the lowest balance is next.
package fairness

import (
	"cmp"
	"math"
	"slices"

	"roomies/internal/schedule"
)

// Day is a calendar day in the household timezone.
type Day = schedule.Day

// Epsilon is the tolerance for comparing balances.
const Epsilon = 1e-9

// Range is the half-open range of days [Start, End). A nil End means open-ended.
type Range struct {
	Start Day
	End   *Day
}

// Contains reports whether d lies in the range.
func (r Range) Contains(d Day) bool { return r.Start <= d && (r.End == nil || d < *r.End) }

// Member is one membership. Somebody who moves out and back in has two of them.
type Member struct {
	ID       string
	JoinedAt Day
	LeftAt   *Day // first day the member no longer lives here
	Absences []Range
}

// LivesHere reports whether the membership covers day d.
func (m Member) LivesHere(d Day) bool { return Range{Start: m.JoinedAt, End: m.LeftAt}.Contains(d) }

// Absent reports whether the member is actually away on day d.
func (m Member) Absent(d Day) bool {
	return slices.ContainsFunc(m.Absences, func(a Range) bool { return a.Contains(d) })
}

// Completion records that a member did the task.
type Completion struct {
	DoerID string
	Day    Day
	Undone bool
}

// Settings are the settings of a task from a day on, until the next version takes over.
type Settings struct {
	ValidFrom    Day
	IntervalDays int
	Participants []string // ids of the members taking part; empty means all
}

// Task is a recurring task with its completions in chronological order.
type Task struct {
	CreatedDay  Day
	Settings    []Settings // at least one, ordered by ValidFrom
	Completions []Completion
}

// SettingsOn returns the settings valid on day d. The first version also covers all days
// before it.
func (t Task) SettingsOn(d Day) Settings {
	for _, s := range slices.Backward(t.Settings) {
		if s.ValidFrom <= d {
			return s
		}
	}
	return t.Settings[0]
}

// Result is the state of a task on a given day.
type Result struct {
	// Balances of all members by id: positive means ahead, negative means owing.
	Balances map[string]float64
	// NextID is the member to do the task next, empty if there is no candidate.
	NextID string
}

// Compute evaluates the history of a task up to and including today.
func Compute(members []Member, task Task, today Day) Result {
	e := newEngine(members, task)
	last := task.CreatedDay
	for _, c := range e.completions {
		if c.Day > today {
			break
		}
		e.settleLeaversUntil(c.Day)
		e.complete(c, last)
		last = c.Day
	}
	e.settleLeaversUntil(today)
	return Result{Balances: e.balances, NextID: e.next(today)}
}

type engine struct {
	task        Task
	members     []Member // ordered by id, so that sums do not depend on the input order
	leavers     []Member // members with an end date, ordered by it
	completions []Completion
	balances    map[string]float64
}

func newEngine(members []Member, task Task) *engine {
	e := &engine{task: task, members: slices.Clone(members), balances: make(map[string]float64, len(members))}
	slices.SortFunc(e.members, func(a, b Member) int { return cmp.Compare(a.ID, b.ID) })
	for _, m := range e.members {
		e.balances[m.ID] = 0
		if m.LeftAt != nil {
			e.leavers = append(e.leavers, m)
		}
	}
	slices.SortStableFunc(e.leavers, func(a, b Member) int { return cmp.Compare(*a.LeftAt, *b.LeftAt) })
	for _, c := range task.Completions {
		if !c.Undone {
			e.completions = append(e.completions, c)
		}
	}
	return e
}

// eligible reports whether the member lives here and takes part in the task on day d.
func (e *engine) eligible(m Member, d Day) bool {
	if !m.LivesHere(d) {
		return false
	}
	participants := e.task.SettingsOn(d).Participants
	return len(participants) == 0 || slices.Contains(participants, m.ID)
}

// present reports whether the member counts as contributing to the mess on day d. The
// first IntervalDays of an absence still count: the member could have done the task
// before leaving and did contribute to the current mess.
func (e *engine) present(m Member, d Day) bool {
	if !e.eligible(m, d) {
		return false
	}
	grace := Day(e.task.SettingsOn(d).IntervalDays)
	for _, a := range m.Absences {
		if a.Contains(d) && d >= a.Start+grace {
			return false
		}
	}
	return true
}

// complete books one completion of the mess that accumulated since the previous one.
func (e *engine) complete(c Completion, previous Day) {
	from, to := previous, c.Day
	if from >= to {
		from, to = c.Day, c.Day+1 // completed twice on one day
	}
	presence := make(map[string]int, len(e.members))
	total := 0
	for _, m := range e.members {
		for d := from; d < to; d++ {
			if e.present(m, d) {
				presence[m.ID]++
				total++
			}
		}
	}

	if total > 0 {
		for id, days := range presence {
			e.balances[id] -= float64(days) / float64(total)
		}
	} else if ids := e.eligibleIDs(c.Day); len(ids) > 0 {
		e.share(-1, ids)
	} else {
		return // nobody to share with: the completion stays neutral
	}
	e.balances[c.DoerID]++
	e.redistributeLeavers(c.Day)
}

// settleLeaversUntil hands over the balances of everybody who left up to day d, each on
// the day they left.
func (e *engine) settleLeaversUntil(d Day) {
	for _, m := range e.leavers {
		if *m.LeftAt <= d {
			e.handOver(m, *m.LeftAt)
		}
	}
}

// redistributeLeavers passes on debt that a leaver got from a completion after they left
// (they still lived here for a part of the window).
func (e *engine) redistributeLeavers(d Day) {
	for _, m := range e.leavers {
		if *m.LeftAt <= d {
			e.handOver(m, d)
		}
	}
}

// handOver splits the balance of a leaver among the members eligible on day d. Without
// any eligible member the balance is kept until there is one.
func (e *engine) handOver(m Member, d Day) {
	balance := e.balances[m.ID]
	if balance == 0 {
		return
	}
	if ids := e.eligibleIDs(d); len(ids) > 0 {
		e.balances[m.ID] = 0
		e.share(balance, ids)
	}
}

func (e *engine) eligibleIDs(d Day) []string {
	var ids []string
	for _, m := range e.members {
		if e.eligible(m, d) {
			ids = append(ids, m.ID)
		}
	}
	return ids
}

// share adds amount to the balances in equal parts.
func (e *engine) share(amount float64, ids []string) {
	for _, id := range ids {
		e.balances[id] += amount / float64(len(ids))
	}
}

func (e *engine) next(today Day) string {
	var candidates []Member
	for _, m := range e.members {
		if e.eligible(m, today) && !m.Absent(today) {
			candidates = append(candidates, m)
		}
	}
	lastDone := map[string]Day{}
	lastDoer := ""
	for _, c := range e.completions {
		if c.Day <= today {
			lastDone[c.DoerID] = c.Day
			lastDoer = c.DoerID
		}
	}
	if len(candidates) > 1 {
		candidates = slices.DeleteFunc(candidates, func(m Member) bool { return m.ID == lastDoer })
	}
	if len(candidates) == 0 {
		return ""
	}
	lastDoneOf := func(m Member) Day {
		if d, ok := lastDone[m.ID]; ok {
			return d
		}
		return math.MinInt
	}
	return slices.MinFunc(candidates, func(a, b Member) int {
		return cmp.Or(
			compareBalances(e.balances[a.ID], e.balances[b.ID]),
			cmp.Compare(lastDoneOf(a), lastDoneOf(b)),
			cmp.Compare(a.JoinedAt, b.JoinedAt),
			cmp.Compare(a.ID, b.ID),
		)
	}).ID
}

func compareBalances(a, b float64) int {
	if math.Abs(a-b) < Epsilon {
		return 0
	}
	return cmp.Compare(a, b)
}
