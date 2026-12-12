//go:build dev

// Package seed creates a demo household for local development.
package seed

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/google/uuid"

	"roomies/internal/auth"
	"roomies/internal/schedule"
	"roomies/internal/store"
	"roomies/internal/store/db"
	"roomies/internal/tasks"
)

// Password is the password of all demo users. They only exist in development databases.
const Password = "roomies-demo"

// Emails of the demo users; the first one is the admin.
var Emails = []string{"anna@demo.test", "ben@demo.test", "cem@demo.test", "dana@demo.test"}

// ErrExists means that the demo household was created before.
var ErrExists = errors.New("the demo household already exists")

const historyDays = 60

var characters = []string{
	`{"skin":1,"hair":{"style":4,"color":"#c9532f"},"top":3,"bottom":0,"accessory":null}`,
	`{"skin":3,"hair":{"style":0,"color":"#2f2730"},"top":6,"bottom":1,"accessory":0}`,
	`{"skin":4,"hair":{"style":5,"color":"#2f2730"},"top":1,"bottom":3,"accessory":2}`,
	`{"skin":0,"hair":{"style":3,"color":"#e0b45c"},"top":8,"bottom":5,"accessory":4}`,
}

var rooms = []struct{ name, template string }{
	{"Küche", "kitchen"}, {"Bad", "bathroom"}, {"Wohnzimmer", "living"}, {"Flur", "hallway"}, {"Balkon", "balcony"},
}

var chores = []struct {
	room     int
	title    string
	interval int32
	effort   float64
	neglect  int // days since the last completion, to get rooms of different dirt stages
}{
	{0, "Küche putzen", 7, 2, 1},
	{0, "Müll rausbringen", 3, 0.5, 1},
	{1, "Bad putzen", 7, 2, 13},
	{2, "Wohnzimmer saugen", 10, 1, 4},
	{3, "Flur wischen", 14, 1, 15},
	{4, "Pflanzen gießen", 4, 0.5, 8},
}

// Run creates the demo data as of now.
func Run(ctx context.Context, st *store.Store, now time.Time) error {
	if _, err := st.GetUserByEmail(ctx, Emails[0]); err == nil {
		return ErrExists
	} else if !store.IsNotFound(err) {
		return err
	}
	return st.InTx(ctx, func(q *db.Queries) error { return create(ctx, q, now) })
}

func create(ctx context.Context, q *db.Queries, now time.Time) error {
	household, err := q.CreateHousehold(ctx, db.CreateHouseholdParams{ID: store.NewID(), Name: "Villa Pixel", Timezone: "Europe/Berlin"})
	if err != nil {
		return err
	}
	loc, err := time.LoadLocation(household.Timezone)
	if err != nil {
		return err
	}
	today := schedule.DayOf(now, loc)
	start := now.AddDate(0, 0, -historyDays)

	members, err := createMembers(ctx, q, household, start, loc)
	if err != nil {
		return fmt.Errorf("members: %w", err)
	}
	// Cem was away for two weeks; Dana has just left and returns in five days.
	for _, a := range []struct {
		member   uuid.UUID
		from, to schedule.Day
		note     string
	}{
		{members[2], today - 40, today - 26, "Praktikum"},
		{members[3], today - 2, today + 5, "Bei den Eltern"},
	} {
		end := a.to.Time()
		if _, err := q.CreateAbsence(ctx, db.CreateAbsenceParams{
			ID: store.NewID(), MembershipID: a.member, StartDate: a.from.Time(), EndDate: &end, Note: a.note,
		}); err != nil {
			return fmt.Errorf("absences: %w", err)
		}
	}
	if err := createChores(ctx, q, household, members, start, now); err != nil {
		return fmt.Errorf("tasks: %w", err)
	}
	if err := createShop(ctx, q, household, members, now); err != nil {
		return fmt.Errorf("shop: %w", err)
	}
	return nil
}

// createShop creates shop items, points for everybody and an open favor.
func createShop(ctx context.Context, q *db.Queries, h db.Household, members []uuid.UUID, now time.Time) error {
	for i, points := range []int32{7, 12, 4, 3} {
		if err := q.AddPoints(ctx, db.AddPointsParams{
			ID: store.NewID(), HouseholdID: h.ID, MembershipID: members[i], Delta: points, Reason: "adjustment", CreatedAt: now.AddDate(0, 0, -10),
		}); err != nil {
			return err
		}
	}
	var favor db.ShopItem
	for _, i := range []struct {
		title, description string
		cost               int32
		pay                bool
	}{
		{"Jemand kauft für mich ein", "Eine Einkaufstasche voll.", 5, true},
		{"Frühstück ans Bett", "Mit Kaffee!", 8, true},
		{"Film aussuchen", "Ohne Widerrede der anderen.", 3, false},
	} {
		item, err := q.CreateShopItem(ctx, db.CreateShopItemParams{
			ID: store.NewID(), HouseholdID: h.ID, Title: i.title, Description: i.description, Cost: i.cost, PayFulfiller: i.pay,
		})
		if err != nil {
			return err
		}
		if favor.Title == "" {
			favor = item
		}
	}
	v, err := q.CreateVoucher(ctx, db.CreateVoucherParams{
		ID: store.NewID(), HouseholdID: h.ID, ShopItemID: &favor.ID, Title: favor.Title, Cost: favor.Cost, PayFulfiller: favor.PayFulfiller,
		OwnerMembershipID: members[1], PurchasedAt: now.AddDate(0, 0, -1),
	})
	if err != nil {
		return err
	}
	if err := q.AddPoints(ctx, db.AddPointsParams{
		ID: store.NewID(), HouseholdID: h.ID, MembershipID: members[1], Delta: -favor.Cost, Reason: "purchase", RefID: &v.ID, CreatedAt: v.PurchasedAt,
	}); err != nil {
		return err
	}
	_, err = q.UpdateVoucher(ctx, db.UpdateVoucherParams{ID: v.ID, Status: "redeemed", RedeemedAt: &now})
	return err
}

func createMembers(ctx context.Context, q *db.Queries, h db.Household, joined time.Time, loc *time.Location) ([]uuid.UUID, error) {
	hash := auth.HashPassword(Password)
	ids := make([]uuid.UUID, len(Emails))
	for i, name := range []string{"Anna", "Ben", "Cem", "Dana"} {
		user, err := q.CreateUser(ctx, db.CreateUserParams{ID: store.NewID(), Email: Emails[i], PasswordHash: hash, DisplayName: name})
		if err != nil {
			return nil, err
		}
		role := "member"
		if i == 0 {
			role = "admin"
		}
		m, err := q.CreateMembership(ctx, db.CreateMembershipParams{
			ID: store.NewID(), HouseholdID: h.ID, UserID: user.ID, Role: role, JoinedAt: schedule.DayOf(joined, loc).Time(),
		})
		if err != nil {
			return nil, err
		}
		ids[i] = m.ID
		if err := q.UpsertCharacter(ctx, db.UpsertCharacterParams{ID: store.NewID(), MembershipID: m.ID, Config: []byte(characters[i])}); err != nil {
			return nil, err
		}
	}
	return ids, nil
}

// createChores creates rooms and tasks and simulates their history: usually the next
// assignee does the task, sometimes somebody takes over.
func createChores(ctx context.Context, q *db.Queries, h db.Household, members []uuid.UUID, start, now time.Time) error {
	roomIDs := make([]uuid.UUID, len(rooms))
	for i, r := range rooms {
		room, err := q.CreateRoom(ctx, db.CreateRoomParams{ID: store.NewID(), HouseholdID: h.ID, Name: r.name, Template: r.template})
		if err != nil {
			return err
		}
		roomIDs[i] = room.ID
	}
	loc, err := time.LoadLocation(h.Timezone)
	if err != nil {
		return err
	}
	createTask := func(p db.CreateTaskParams) (db.Task, error) {
		task, err := q.CreateTask(ctx, p)
		if err != nil {
			return task, err
		}
		return task, tasks.SaveSettings(ctx, q, task.ID, schedule.DayOf(p.CreatedAt, loc), p.IntervalDays, nil)
	}
	if _, err := createTask(db.CreateTaskParams{
		ID: store.NewID(), HouseholdID: h.ID, Title: "Altglas wegbringen", Description: "Die Tüten stehen im Flur.",
		Kind: "one_off", EffortWeight: 1, Points: 2, PointsDeadlineHours: ptr(int32(24)), CreatedAt: now.Add(-3 * time.Hour),
	}); err != nil {
		return err
	}
	rng := rand.New(rand.NewPCG(1, 2)) // deterministic demo data
	for _, c := range chores {
		task, err := createTask(db.CreateTaskParams{
			ID: store.NewID(), HouseholdID: h.ID, RoomID: &roomIDs[c.room], Title: c.title, Kind: "recurring",
			IntervalDays: &c.interval, EffortWeight: c.effort, CreatedAt: start,
		})
		if err != nil {
			return err
		}
		last := now.AddDate(0, 0, -c.neglect)
		for at := start.AddDate(0, 0, int(c.interval)); !at.After(last); at = at.AddDate(0, 0, int(c.interval)+rng.IntN(3)) {
			if at.AddDate(0, 0, int(c.interval)).After(last) {
				at = last
			}
			snap, err := tasks.Load(ctx, q, h, at)
			if err != nil {
				return err
			}
			state, _ := snap.Task(task.ID)
			if state.Next == nil {
				continue
			}
			doer := *state.Next
			if rng.IntN(5) == 0 {
				doer = members[rng.IntN(2)] // Anna and Ben were always at home
			}
			if _, err := q.CreateCompletion(ctx, db.CreateCompletionParams{
				ID: store.NewID(), TaskID: task.ID, MembershipID: doer, AssigneeMembershipID: state.Next, CompletedAt: at,
			}); err != nil {
				return err
			}
		}
	}
	return nil
}

func ptr[T any](v T) *T { return &v }
