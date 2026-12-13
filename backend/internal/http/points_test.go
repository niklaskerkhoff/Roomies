package httpapi_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"

	"roomies/internal/http/api"
)

// points returns the balances in the order of f.members.
func (f *flat) points() []int {
	f.t.Helper()
	var p api.Points
	f.clients[0].do("GET", f.path+"/points", nil, 200, &p)
	res := make([]int, len(f.members))
	for i, m := range f.members {
		for _, b := range p.Balances {
			if b.MemberId == m {
				res[i] = b.Points
			}
		}
	}
	return res
}

func (f *flat) wantPoints(step string, want ...int) {
	f.t.Helper()
	if got := f.points(); fmt.Sprint(got) != fmt.Sprint(want) {
		f.t.Errorf("%s: points = %v, want %v", step, got, want)
	}
}

// earn gives points to a member through a one-off task.
func (f *flat) earn(member, points int) {
	f.t.Helper()
	f.complete(f.clients[member], f.createTask("Extra", obj{"kind": "one_off", "points": points}).Id)
}

func TestPointsForTasks(t *testing.T) {
	f := newFlat(t, "Anna", "Ben")
	anna, ben := f.clients[0], f.clients[1]

	oneOff := f.createTask("Altglas", obj{"kind": "one_off", "points": 2, "pointsDeadlineHours": 24})
	if got := oneOff.PointsDeadlineAt.MustGet(); !got.Equal(f.now.AddDate(0, 0, 1)) {
		t.Errorf("deadline = %v", got)
	}
	if done := f.complete(ben, oneOff.Id); done.PointsAwarded != 2 {
		t.Errorf("awarded = %d", done.PointsAwarded)
	}
	f.wantPoints("in time", 0, 2)

	late := f.createTask("Keller", obj{"kind": "one_off", "points": 5, "pointsDeadlineHours": 24})
	f.advanceDays(2)
	if done := f.complete(ben, late.Id); done.PointsAwarded != 0 {
		t.Errorf("awarded too late = %d", done.PointsAwarded)
	}
	f.wantPoints("too late", 0, 2)

	// Recurring: due on 2026-03-11 (Berlin), so points are available until the end of that day.
	weekly := f.createTask("Putzen", obj{"points": 3, "pointsDeadlineHours": 24})
	if got := weekly.PointsDeadlineAt.MustGet(); got.UTC().Format("2006-01-02T15:04") != "2026-03-11T23:00" {
		t.Errorf("recurring deadline = %v", got)
	}
	f.advanceDays(7)
	// The points go to the person who did it, not to the one who entered it.
	var done api.Completion
	ben.do("POST", f.path+"/tasks/"+weekly.Id.String()+"/complete", obj{"doerId": f.members[0]}, 201, &done)
	f.wantPoints("recurring", 3, 2)

	anna.do("POST", fmt.Sprintf("%s/completions/%s/undo", f.path, done.Id), nil, 200, nil)
	f.wantPoints("undone", 0, 2)
	var p api.Points
	anna.do("GET", f.path+"/points", nil, 200, &p)
	if len(p.Ledger) != 3 || p.Ledger[0].Delta != -3 || p.Ledger[0].Title != "Putzen" || p.Ledger[0].Reason != "task" {
		t.Errorf("ledger = %+v", p.Ledger)
	}
}

func TestShopItems(t *testing.T) {
	f := newFlat(t, "Anna", "Ben")
	anna, ben := f.clients[0], f.clients[1]
	path := f.path + "/shop"
	var item api.ShopItem
	ben.do("POST", path, obj{"title": " Einkaufen ", "cost": 5}, 201, &item)
	if item.Title != "Einkaufen" || !item.PayFulfiller || !item.Active {
		t.Errorf("item = %+v", item)
	}
	for _, body := range []obj{{"title": "", "cost": 5}, {"title": "x", "cost": 0}, {"title": "x", "cost": -3}, {"title": "x", "cost": 10001}, {"title": "x", "cost": 1, "description": strings.Repeat("x", 501)}} {
		ben.fails("POST", path, body, 400, "invalid_request")
	}

	one := path + "/" + item.Id.String()
	ben.fails("PATCH", one, obj{"cost": 1}, 403, "forbidden")
	ben.fails("DELETE", one, nil, 403, "forbidden")
	anna.do("PATCH", one, obj{"cost": 4, "active": false, "payFulfiller": false}, 200, &item)
	if item.Cost != 4 || item.Active || item.PayFulfiller || item.Title != "Einkaufen" {
		t.Errorf("patched = %+v", item)
	}
	f.earn(1, 10)
	ben.fails("POST", one+"/buy", nil, 409, "shop_item_inactive")
	anna.do("DELETE", one, nil, 204, nil)
	ben.fails("POST", one+"/buy", nil, 404, "not_found")
	anna.fails("PATCH", one, obj{"cost": 4}, 404, "not_found")
	var list []api.ShopItem
	ben.do("GET", path, nil, 200, &list)
	if len(list) != 0 {
		t.Errorf("list = %+v", list)
	}
}

func TestVouchers(t *testing.T) {
	f := newFlat(t, "Anna", "Ben", "Cem")
	anna, ben, cem := f.clients[0], f.clients[1], f.clients[2]
	var item api.ShopItem
	anna.do("POST", f.path+"/shop", obj{"title": "Einkaufen", "cost": 5}, 201, &item)
	buy := f.path + "/shop/" + item.Id.String() + "/buy"
	f.earn(1, 4)
	ben.fails("POST", buy, nil, 409, "insufficient_points")
	f.earn(1, 8)

	var v api.Voucher
	act := func(c client, action string) {
		t.Helper()
		c.do("POST", fmt.Sprintf("%s/vouchers/%s/%s", f.path, v.Id, action), nil, 200, &v)
	}
	fails := func(c client, action string, status int, code string) {
		t.Helper()
		c.fails("POST", fmt.Sprintf("%s/vouchers/%s/%s", f.path, v.Id, action), nil, status, code)
	}

	// Cancelling refunds what was paid, even if the price has changed since.
	ben.do("POST", buy, nil, 201, &v)
	f.wantPoints("bought", 0, 7, 0)
	anna.do("PATCH", f.path+"/shop/"+item.Id.String(), obj{"cost": 6}, 200, nil)
	fails(cem, "cancel", 403, "forbidden")
	fails(cem, "redeem", 403, "forbidden")
	fails(cem, "fulfill", 409, "voucher_status")
	act(ben, "cancel")
	f.wantPoints("cancelled", 0, 12, 0)
	fails(ben, "cancel", 409, "voucher_status")

	// Redeemed vouchers are open favors that anyone else can fulfill for the points.
	ben.do("POST", buy, nil, 201, &v)
	act(ben, "redeem")
	fails(ben, "cancel", 409, "voucher_status")
	fails(ben, "fulfill", 403, "forbidden")
	anna.do("DELETE", f.path+"/shop/"+item.Id.String(), nil, 204, nil) // bought vouchers stay valid
	act(cem, "fulfill")
	if v.Status != "fulfilled" || v.FulfilledBy.MustGet() != f.members[2] || v.RedeemedAt.IsNull() {
		t.Errorf("voucher = %+v", v)
	}
	fails(anna, "fulfill", 409, "voucher_status")
	f.wantPoints("fulfilled", 0, 6, 6)

	// Without payFulfiller the points are just spent.
	anna.do("POST", f.path+"/shop", obj{"title": "Film aussuchen", "cost": 2, "payFulfiller": false}, 201, &item)
	ben.do("POST", f.path+"/shop/"+item.Id.String()+"/buy", nil, 201, &v)
	act(ben, "redeem")
	act(anna, "fulfill")
	f.wantPoints("unpaid favor", 0, 4, 6)

	count := func() int {
		var list []api.Voucher
		anna.do("GET", f.path+"/vouchers", nil, 200, &list)
		return len(list)
	}
	if n := count(); n != 2 { // the cancelled one is not listed
		t.Errorf("%d vouchers listed", n)
	}
	for range 2 { // in two steps, because unused sessions end after 30 days
		f.advanceDays(16)
		for _, c := range f.clients {
			c.do("GET", "/me", nil, 200, nil)
		}
	}
	if n := count(); n != 0 {
		t.Errorf("%d old vouchers listed", n)
	}
	v.Id = uuid.New()
	fails(ben, "redeem", 404, "not_found")
}

// TestConcurrentPurchases makes sure that points cannot be spent twice.
func TestConcurrentPurchases(t *testing.T) {
	f := newFlat(t, "Anna")
	var items [2]api.ShopItem
	for i := range items {
		f.clients[0].do("POST", f.path+"/shop", obj{"title": fmt.Sprint("Gutschein ", i), "cost": 5}, 201, &items[i])
	}
	f.earn(0, 12)
	codes := make([]int, 8)
	var wg sync.WaitGroup
	for i := range codes {
		wg.Go(func() {
			req := httptest.NewRequest(http.MethodPost, "https://wg.example.com/api/v1"+f.path+"/shop/"+items[i%2].Id.String()+"/buy", nil)
			req.Header.Set("Authorization", "Bearer "+f.clients[0].token)
			rec := httptest.NewRecorder()
			f.h.ServeHTTP(rec, req)
			codes[i] = rec.Code
		})
	}
	wg.Wait()
	bought := 0
	for _, c := range codes {
		if c == http.StatusCreated {
			bought++
		} else if c != http.StatusConflict {
			t.Errorf("status %d", c)
		}
	}
	if bought != 2 {
		t.Errorf("bought %d vouchers with points for 2", bought)
	}
	f.wantPoints("after purchases", 2)
}
