package fairness

import (
	"fmt"
	"maps"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

// Test cases are numbered like in section 6.9 of handover 001.

func until(d Day) *Day { return &d }

func away(from, to Day) []Range { return []Range{{Start: from, End: &to}} }

// flat returns members who all joined on day 0.
func flat(ids ...string) []Member {
	members := make([]Member, len(ids))
	for i, id := range ids {
		members[i] = Member{ID: id}
	}
	return members
}

func done(doer string, day Day) Completion { return Completion{DoerID: doer, Day: day} }

func every(interval int, participants ...string) []Settings {
	return []Settings{{IntervalDays: interval, Participants: participants}}
}

func weekly(completions ...Completion) Task {
	return Task{Settings: every(7), Completions: completions}
}

func sum(balances map[string]float64) float64 {
	total := 0.0
	for _, id := range slices.Sorted(maps.Keys(balances)) {
		total += balances[id]
	}
	return total
}

func near(a, b float64) bool { return math.Abs(a-b) < Epsilon }

// compute evaluates a history and asserts the zero-sum invariant after every completion.
func compute(t *testing.T, members []Member, task Task, today Day) Result {
	t.Helper()
	for _, c := range task.Completions {
		if c.Day < today {
			if s := sum(Compute(members, task, c.Day).Balances); !near(s, 0) {
				t.Fatalf("balances add up to %g on day %d", s, c.Day)
			}
		}
	}
	r := Compute(members, task, today)
	if s := sum(r.Balances); !near(s, 0) {
		t.Fatalf("balances add up to %g", s)
	}
	return r
}

func wantBalances(t *testing.T, got, want map[string]float64) {
	t.Helper()
	for id, w := range want {
		if !near(got[id], w) {
			t.Errorf("balance of %s = %.6f, want %.6f", id, got[id], w)
		}
	}
}

func wantNext(t *testing.T, got Result, want string) {
	t.Helper()
	if got.NextID != want {
		t.Errorf("next = %q, want %q (balances %v)", got.NextID, want, got.Balances)
	}
}

func Test01PlainRotation(t *testing.T) {
	members := flat("A", "B", "C", "D")
	task := weekly()
	order := ""
	for day := Day(7); day <= 7*9; day += 7 {
		next := compute(t, members, task, day).NextID
		order += next
		task.Completions = append(task.Completions, done(next, day))
	}
	if order != "ABCDABCDA" {
		t.Errorf("order = %s", order)
	}
}

func Test02Takeover(t *testing.T) {
	members := flat("A", "B", "C", "D")
	wantNext(t, compute(t, members, weekly(), 7), "A")
	r := compute(t, members, weekly(done("B", 7)), 8)
	wantNext(t, r, "A")
	wantBalances(t, r.Balances, map[string]float64{"A": -0.25, "B": 0.75, "C": -0.25, "D": -0.25})

	// Also when A had done it before and would be due again.
	r = compute(t, members, weekly(done("A", 7), done("B", 14), done("C", 21), done("D", 28), done("B", 35)), 36)
	wantNext(t, r, "A")
}

func Test03LastDoerExcluded(t *testing.T) {
	// A is away from the rotation's point of view for three turns, then does one:
	// A still owes the most, but must not be next twice in a row.
	members := flat("A", "B", "C")
	r := compute(t, members, weekly(done("B", 7), done("C", 14), done("B", 21), done("C", 28), done("A", 35)), 36)
	for _, id := range []string{"B", "C"} {
		if r.Balances["A"] >= r.Balances[id]-Epsilon {
			t.Fatalf("setup: A should have the lowest balance: %v", r.Balances)
		}
	}
	wantNext(t, r, "B") // B and C are level, B's last turn is longer ago
}

func Test04WeeklyTaskLongAbsence(t *testing.T) {
	members := flat("A", "B")
	members[0].Absences = away(1, 22)
	before := compute(t, members, weekly(done("B", 0)), 20).Balances
	after := compute(t, members, weekly(done("B", 0), done("B", 21)), 21).Balances
	wantBalances(t, map[string]float64{"A": after["A"] - before["A"], "B": after["B"] - before["B"]},
		map[string]float64{"A": -8.0 / 29, "B": 8.0 / 29})
}

func Test05MonthlyTaskSameAbsence(t *testing.T) {
	members := flat("A", "B")
	members[0].Absences = away(1, 22)
	task := Task{Settings: every(28), Completions: []Completion{done("B", 0), done("B", 21)}}
	before := compute(t, members, task, 20).Balances
	after := compute(t, members, task, 21).Balances
	wantBalances(t, map[string]float64{"A": after["A"] - before["A"], "B": after["B"] - before["B"]},
		map[string]float64{"A": -0.5, "B": 0.5})
}

func Test06Join(t *testing.T) {
	members := append(flat("A", "B", "C", "D"), Member{ID: "E", JoinedAt: 30})
	history := []Completion{done("A", 7), done("B", 14), done("C", 21), done("D", 28)}
	if b := compute(t, members, weekly(history...), 30).Balances["E"]; b != 0 {
		t.Errorf("balance on joining = %g", b)
	}
	// Window [28, 35): E was there for 5 of 7 days, the others for all 7.
	r := compute(t, members, weekly(append(history, done("A", 35))...), 35)
	if want := -5.0 / 33; !near(r.Balances["E"], want) {
		t.Errorf("balance after the first window = %g, want %g", r.Balances["E"], want)
	}
}

func Test07Leave(t *testing.T) {
	members := flat("A", "B", "C", "D")
	history := weekly(done("B", 7), done("C", 14), done("D", 21)) // A owes 0.75
	wantBalances(t, compute(t, members, history, 22).Balances, map[string]float64{"A": -0.75, "B": 0.25, "C": 0.25, "D": 0.25})

	members[0].LeftAt = until(21)
	before := compute(t, members, history, 20).Balances // A still owes 0.5
	wantBalances(t, before, map[string]float64{"A": -0.5})

	members[0].LeftAt = until(22)
	r := compute(t, members, history, 22)
	wantBalances(t, r.Balances, map[string]float64{"A": 0, "B": 0, "C": 0, "D": 0}) // 0.25 - 0.25 each
	wantNext(t, r, "B")
}

func Test07bCompletionAfterLeaving(t *testing.T) {
	// A lives there for 4 of the 7 days before the completion. A's share of that mess is
	// passed on to the remaining members, so that A's balance stays 0.
	members := flat("A", "B", "C")
	members[0].LeftAt = until(4)
	r := compute(t, members, weekly(done("B", 7)), 7)
	share := 7.0/18 + 4.0/18/2
	wantBalances(t, r.Balances, map[string]float64{"A": 0, "B": 1 - share, "C": -share})
}

func Test08EveryoneEffectivelyAbsent(t *testing.T) {
	members := flat("A", "B", "C")
	for i := range members {
		members[i].Absences = away(0, 30)
	}
	members[2].LeftAt = until(25)
	// The window [20, 29) lies completely after the grace period [0, 7).
	task := Task{Settings: every(7), CreatedDay: 20, Completions: []Completion{done("A", 29)}}
	wantBalances(t, compute(t, members, task, 29).Balances, map[string]float64{"A": 0.5, "B": -0.5, "C": 0})
}

func Test09RetroactiveAbsence(t *testing.T) {
	history := weekly(done("B", 7), done("C", 14), done("B", 35), done("C", 42))
	known := flat("A", "B", "C")
	known[0].Absences = away(14, 36)
	want := Compute(known, history, 43)

	later := flat("A", "B", "C")
	without := Compute(later, history, 43)
	later[0].Absences = away(14, 36) // entered afterwards
	got := Compute(later, history, 43)

	if !maps.Equal(got.Balances, want.Balances) || got.NextID != want.NextID {
		t.Errorf("got %v, want %v", got, want)
	}
	if got.Balances["A"] <= without.Balances["A"] {
		t.Errorf("the absence should reduce A's debt: %v, without: %v", got.Balances, without.Balances)
	}
}

func Test10SingleMember(t *testing.T) {
	members := flat("A")
	wantNext(t, compute(t, members, weekly(), 0), "A")
	r := compute(t, members, weekly(done("A", 7)), 8)
	wantNext(t, r, "A")
	wantBalances(t, r.Balances, map[string]float64{"A": 0})
}

func Test11AssigneeAbsent(t *testing.T) {
	members := flat("A", "B", "C", "D")
	members[0].Absences = away(5, 12)
	history := weekly(done("B", 7))
	wantNext(t, compute(t, members, history, 8), "C")
	wantNext(t, compute(t, members, history, 11), "C")
	wantNext(t, compute(t, members, history, 12), "A") // the end date is exclusive

	members[0].Absences = []Range{{Start: 5}} // open-ended
	wantNext(t, compute(t, members, history, 400), "C")

	for i := range members {
		members[i].Absences = away(5, 12)
	}
	wantNext(t, compute(t, members, history, 8), "")
}

func Test12ParticipantsSubset(t *testing.T) {
	members := flat("A", "B", "C", "D")
	task := Task{Settings: every(7, "A", "B")}
	for day := Day(7); day <= 70; day += 7 {
		r := compute(t, members, task, day)
		if r.NextID != "A" && r.NextID != "B" {
			t.Fatalf("day %d: next = %q", day, r.NextID)
		}
		wantBalances(t, r.Balances, map[string]float64{"C": 0, "D": 0})
		task.Completions = append(task.Completions, done(r.NextID, day))
	}
}

func Test13Undo(t *testing.T) {
	members := flat("A", "B", "C")
	want := compute(t, members, weekly(done("A", 7), done("B", 21)), 22)
	undone := Completion{DoerID: "C", Day: 14, Undone: true}
	last := Completion{DoerID: "A", Day: 22, Undone: true}
	got := compute(t, members, weekly(done("A", 7), undone, done("B", 21), last), 22)
	if !maps.Equal(got.Balances, want.Balances) || got.NextID != want.NextID {
		t.Errorf("got %v, want %v", got, want)
	}
}

// The following tests belong to section 3 of handover 002: settings only apply from the day
// of the change on.

// changed returns the task with a further version of its settings.
func changed(task Task, from Day, interval int, participants ...string) Task {
	task.Settings = append(slices.Clone(task.Settings), Settings{ValidFrom: from, IntervalDays: interval, Participants: participants})
	return task
}

func TestRemovedParticipantKeepsTheirPast(t *testing.T) {
	members := flat("A", "B", "C")
	task := weekly(done("A", 7), done("B", 14))
	before := compute(t, members, task, 20)
	after := compute(t, members, changed(task, 16, 7, "A", "B"), 20) // C stops taking part on day 16
	if !maps.Equal(after.Balances, before.Balances) {
		t.Errorf("balances changed from %v to %v", before.Balances, after.Balances)
	}
	wantNext(t, before, "C")
	wantNext(t, after, "A")

	// Window [14, 21): C counts for 2 of the 7 days, A and B for all.
	task.Completions = append(task.Completions, done("A", 21))
	r := compute(t, members, changed(task, 16, 7, "A", "B"), 21)
	wantBalances(t, r.Balances, map[string]float64{
		"A": before.Balances["A"] + 1 - 7.0/16, "B": before.Balances["B"] - 7.0/16, "C": before.Balances["C"] - 2.0/16,
	})
	// From then on C's balance is frozen, also if they take part again later.
	task.Completions = append(task.Completions, done("B", 28))
	again := changed(changed(task, 16, 7, "A", "B"), 29, 7)
	wantBalances(t, compute(t, members, again, 30).Balances, map[string]float64{"C": r.Balances["C"]})
	wantNext(t, compute(t, members, again, 30), "C")
}

func TestChangedIntervalKeepsPastGracePeriods(t *testing.T) {
	members := flat("A", "B")
	members[0].Absences = away(1, 22)
	task := weekly(done("B", 0), done("B", 21))
	before := compute(t, members, task, 25).Balances
	after := compute(t, members, changed(task, 25, 28), 25).Balances
	if !maps.Equal(after, before) {
		t.Errorf("balances changed from %v to %v", before, after)
	}

	// Later absences use the interval of their own days: [30, 50) is shorter than 28 days. In
	// the window [21, 50) A only misses day 21, which still has the old interval.
	members[0].Absences = append(members[0].Absences, Range{Start: 30, End: until(50)})
	task.Completions = append(task.Completions, done("B", 50))
	wantBalances(t, compute(t, members, changed(task, 25, 28), 50).Balances,
		map[string]float64{"A": before["A"] - 28.0/57, "B": before["B"] + 28.0/57})
}

func TestSettingsOn(t *testing.T) {
	task := changed(changed(Task{Settings: []Settings{{ValidFrom: 5, IntervalDays: 1}}}, 10, 2), 20, 3)
	for day, want := range map[Day]int{0: 1, 5: 1, 9: 1, 10: 2, 19: 2, 20: 3, 99: 3} {
		if got := task.SettingsOn(day).IntervalDays; got != want {
			t.Errorf("day %d: version %d, want %d", day, got, want)
		}
	}
}

// Whatever is changed on a day, all balances of earlier days stay as they are.
func TestSettingChangesNeverAlterThePast(t *testing.T) {
	for seed := range uint64(1000) {
		rng := rand.New(rand.NewPCG(seed, 2))
		members, task, end := randomHistory(rng)
		day := task.Settings[len(task.Settings)-1].ValidFrom + 1 + Day(rng.IntN(int(end)))
		edited := task
		edited.Settings = append(slices.Clone(task.Settings), randomSettings(rng, members, day))
		for d := Day(0); d < day; d++ {
			if got, want := Compute(members, edited, d), Compute(members, task, d); !maps.Equal(got.Balances, want.Balances) || got.NextID != want.NextID {
				t.Fatalf("seed %d: change on day %d altered day %d: %v, want %v", seed, day, d, got, want)
			}
		}
	}
}

func Test14InvariantsOfRandomHistories(t *testing.T) {
	for seed := range uint64(3000) {
		rng := rand.New(rand.NewPCG(seed, 1))
		members, task, end := randomHistory(rng)
		for today := Day(0); today <= end; today += Day(1 + rng.IntN(5)) {
			r := Compute(members, task, today)
			if s := sum(r.Balances); !near(s, 0) {
				t.Fatalf("seed %d, day %d: balances add up to %g", seed, today, s)
			}

			shuffled := slices.Clone(members)
			rng.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
			again := Compute(shuffled, task, today)
			if !maps.Equal(r.Balances, again.Balances) || r.NextID != again.NextID {
				t.Fatalf("seed %d, day %d: not deterministic: %v, %v", seed, today, r, again)
			}
			checkAssignment(t, fmt.Sprintf("seed %d, day %d", seed, today), members, task, today, r)
		}
	}
}

func randomHistory(rng *rand.Rand) (members []Member, task Task, end Day) {
	end = Day(30 + rng.IntN(150))
	day := func() Day { return Day(rng.IntN(int(end))) }
	for i := range 1 + rng.IntN(6) {
		m := Member{ID: string(rune('A' + i))}
		if i > 0 { // the first member always stays
			m.JoinedAt = day() / 2
			if rng.IntN(3) == 0 {
				m.LeftAt = until(m.JoinedAt + day())
			}
		}
		for range rng.IntN(4) {
			a := Range{Start: day()}
			if rng.IntN(6) > 0 {
				a.End = until(a.Start + 1 + Day(rng.IntN(40)))
			}
			m.Absences = append(m.Absences, a)
		}
		members = append(members, m)
	}
	task = Task{CreatedDay: day() / 4}
	for from := task.CreatedDay; len(task.Settings) == 0 || (from < end && rng.IntN(2) == 0); from += 1 + day()/2 {
		task.Settings = append(task.Settings, randomSettings(rng, members, from))
	}
	for d := task.CreatedDay + Day(rng.IntN(10)); d < end; d += Day(rng.IntN(15)) {
		var home []string
		for _, m := range members {
			if m.LivesHere(d) {
				home = append(home, m.ID)
			}
		}
		doer := home[rng.IntN(len(home))] // not necessarily a participant
		task.Completions = append(task.Completions, Completion{DoerID: doer, Day: d, Undone: rng.IntN(8) == 0})
	}
	return members, task, end
}

func randomSettings(rng *rand.Rand, members []Member, from Day) Settings {
	s := Settings{ValidFrom: from, IntervalDays: 1 + rng.IntN(30)}
	if rng.IntN(3) == 0 {
		for _, m := range members {
			if rng.IntN(2) == 0 {
				s.Participants = append(s.Participants, m.ID)
			}
		}
	}
	return s
}

func checkAssignment(t *testing.T, at string, members []Member, task Task, today Day, r Result) {
	t.Helper()
	participants := task.SettingsOn(today).Participants
	alwaysAll := !slices.ContainsFunc(task.Settings, func(s Settings) bool { return len(s.Participants) > 0 })
	lastDoer := ""
	for _, c := range task.Completions {
		if !c.Undone && c.Day <= today {
			lastDoer = c.DoerID
		}
	}
	candidates := 0
	for _, m := range members {
		candidate := m.LivesHere(today) && !m.Absent(today) &&
			(len(participants) == 0 || slices.Contains(participants, m.ID))
		if candidate {
			candidates++
		} else if m.ID == r.NextID {
			t.Fatalf("%s: %s is next but not available", at, m.ID)
		}
		if alwaysAll && m.LeftAt != nil && *m.LeftAt <= today && r.Balances[m.ID] != 0 {
			t.Fatalf("%s: %s left with balance %g", at, m.ID, r.Balances[m.ID])
		}
	}
	if (candidates == 0) != (r.NextID == "") {
		t.Fatalf("%s: %d candidates, next = %q", at, candidates, r.NextID)
	}
	if candidates > 1 && r.NextID == lastDoer {
		t.Fatalf("%s: %s is next twice in a row", at, lastDoer)
	}
}
