package httpapi_test

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"maps"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"roomies/internal/http/api"
	"roomies/internal/notify"
)

// inbox records notifications instead of sending them.
type inbox struct {
	mu   sync.Mutex
	sent map[uuid.UUID][]notify.Notification
}

func (i *inbox) Notify(_ context.Context, userID uuid.UUID, n notify.Notification) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.sent == nil {
		i.sent = map[uuid.UUID][]notify.Notification{}
	}
	i.sent[userID] = append(i.sent[userID], n)
	return nil
}

// pushFlat is a flat whose members all have subscribed.
type pushFlat struct {
	*flat
	inbox *inbox
	users []uuid.UUID
}

func newPushFlat(t *testing.T, names ...string) *pushFlat {
	f := &pushFlat{flat: newFlat(t, names...)}
	f.inbox = f.env.inbox
	for _, c := range f.clients {
		var me api.Me
		c.do("GET", "/me", nil, 200, &me)
		f.users = append(f.users, me.User.Id)
		c.do("POST", "/push/subscriptions", subscription(t, "https://push.example.com/"+me.User.Id.String()), 204, nil)
	}
	return f
}

func subscription(t *testing.T, endpoint string) obj {
	t.Helper()
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	encode := base64.RawURLEncoding.EncodeToString
	return obj{"kind": "webpush", "endpoint": endpoint, "keys": obj{"p256dh": encode(key.PublicKey().Bytes()), "auth": encode(make([]byte, 16))}}
}

// received returns "type parameters" of everything a member got since the last call.
func (f *pushFlat) received(member int) []string {
	f.t.Helper()
	f.notify.Wait()
	f.inbox.mu.Lock()
	defer f.inbox.mu.Unlock()
	var res []string
	for _, n := range f.inbox.sent[f.users[member]] {
		s := string(n.Type)
		for _, k := range slices.Sorted(maps.Keys(n.Params)) {
			s += fmt.Sprintf(" %s=%s", k, n.Params[k])
		}
		res = append(res, s)
	}
	delete(f.inbox.sent, f.users[member])
	return res
}

func (f *pushFlat) wantReceived(step string, member int, want ...string) {
	f.t.Helper()
	if got := f.received(member); !slices.Equal(got, want) {
		f.t.Errorf("%s: member %d received %q, want %q", step, member, got, want)
	}
}

func (f *pushFlat) checkTasks() {
	f.t.Helper()
	if err := f.notify.CheckTasks(context.Background(), f.now); err != nil {
		f.t.Fatal(err)
	}
}

func TestTaskNotifications(t *testing.T) {
	f := newPushFlat(t, "Anna", "Ben")
	task := f.createTask("Putzen", nil) // due in 7 days, Anna is next
	f.createTask("Altglas", obj{"kind": "one_off"})

	f.advanceDays(6)
	f.checkTasks()
	f.wantReceived("not due yet", 0)

	f.advanceDays(1)
	morning := f.now
	f.now = time.Date(2026, 3, 9, 6, 59, 0, 0, time.UTC) // 07:59 in Berlin
	f.checkTasks()
	f.wantReceived("too early", 0)
	f.now = morning
	f.checkTasks()
	f.checkTasks()
	f.wantReceived("due today, only once", 0, "task_due task=Putzen")

	f.advanceDays(1)
	f.checkTasks()
	f.checkTasks()
	f.wantReceived("overdue", 0, "task_overdue count=1 task=Putzen")
	f.advanceDays(1)
	f.checkTasks()
	f.wantReceived("overdue the next day", 0, "task_overdue count=2 task=Putzen")

	// A takeover is news for the assignee, unless they entered it themselves.
	done := f.complete(f.clients[1], task.Id)
	f.wantReceived("takeover", 0, "task_taken_over member=Ben task=Putzen")
	f.clients[1].do("POST", fmt.Sprintf("%s/completions/%s/undo", f.path, done.Id), nil, 200, nil)
	f.clients[0].do("POST", f.path+"/tasks/"+task.Id.String()+"/complete", obj{"doerId": f.members[1]}, 201, nil)
	f.wantReceived("entered by the assignee", 0)
	f.complete(f.clients[0], task.Id) // Anna is still next
	f.wantReceived("own turn", 0)
	f.wantReceived("never concerned", 1)
}

func TestVoucherNotifications(t *testing.T) {
	f := newPushFlat(t, "Anna", "Ben", "Cem")
	var item api.ShopItem
	f.clients[0].do("POST", f.path+"/shop", obj{"title": "Einkaufen", "cost": 5}, 201, &item)
	f.earn(1, 5)
	f.clients[2].do("PUT", "/push/preferences", obj{"disabled": []string{"voucher_redeemed"}}, 200, nil)

	var v api.Voucher
	f.clients[1].do("POST", f.path+"/shop/"+item.Id.String()+"/buy", nil, 201, &v)
	path := f.path + "/vouchers/" + v.Id.String()
	f.clients[1].do("POST", path+"/redeem", nil, 200, nil)
	f.wantReceived("favor", 0, "voucher_redeemed member=Ben voucher=Einkaufen")
	f.wantReceived("own favor", 1)
	f.wantReceived("disabled", 2)
	f.clients[2].do("POST", path+"/fulfill", nil, 200, nil)
	f.wantReceived("fulfilled", 0)
	f.wantReceived("fulfilled", 1, "voucher_fulfilled member=Cem voucher=Einkaufen")
}

func TestPushSubscriptions(t *testing.T) {
	f := newPushFlat(t, "Anna", "Ben")
	anna, ben := f.clients[0], f.clients[1]

	var cfg api.PushConfig
	anna.do("GET", "/push/config", nil, 200, &cfg)
	if !cfg.PublicKey.IsNull() {
		t.Errorf("config = %+v", cfg)
	}
	f.anonymous().fails("GET", "/push/config", nil, 401, "unauthenticated")
	anna.fails("POST", "/push/subscriptions", subscription(t, "http://localhost/x"), 400, "invalid_request")

	// When Ben signs in on Anna's device, it belongs to Ben.
	device := "https://push.example.com/" + f.users[0].String()
	ben.do("POST", "/push/subscriptions", subscription(t, device), 204, nil)
	f.createTask("Putzen", obj{"intervalDays": 1})
	f.advanceDays(1)
	f.checkTasks()
	f.wantReceived("without a device", 0)

	// Only the owner can remove it.
	anna.do("DELETE", "/push/subscriptions", obj{"endpoint": device}, 204, nil)
	subs := func() int {
		rows, err := f.store.ListPushSubscriptions(context.Background(), listPush(f.users[1]))
		if err != nil {
			t.Fatal(err)
		}
		return len(rows)
	}
	if n := subs(); n != 2 {
		t.Errorf("Ben has %d devices, want 2", n)
	}
	ben.do("DELETE", "/push/subscriptions", obj{"endpoint": device}, 204, nil)
	if n := subs(); n != 1 {
		t.Errorf("Ben has %d devices, want 1", n)
	}
}

func TestNotificationPreferences(t *testing.T) {
	c := newEnv(t).register("Anna")
	var p api.NotificationPreferences
	c.do("GET", "/push/preferences", nil, 200, &p)
	if p.Disabled == nil || len(p.Disabled) != 0 {
		t.Errorf("default = %+v", p)
	}
	c.do("PUT", "/push/preferences", obj{"disabled": []string{"task_overdue", "task_due", "task_due"}}, 200, &p)
	if !slices.Equal(p.Disabled, []api.NotificationType{"task_due", "task_overdue"}) {
		t.Errorf("saved = %+v", p)
	}
	c.fails("PUT", "/push/preferences", obj{"disabled": []string{"spam"}}, 400, "invalid_request")
	c.do("GET", "/push/preferences", nil, 200, &p)
	if len(p.Disabled) != 2 {
		t.Errorf("after a failed change = %+v", p)
	}
}

func TestDueTaskCount(t *testing.T) {
	f := newPushFlat(t, "Anna")
	f.createTask("Putzen", nil)
	f.createTask("Wischen", nil)
	f.advanceDays(7)
	f.createTask("Später", nil)
	f.checkTasks()
	f.notify.Wait()
	got := f.inbox.sent[f.users[0]]
	if len(got) != 2 || got[0].DueTasks != 2 || got[1].DueTasks != 2 {
		t.Errorf("notifications = %+v, want 2 with 2 due tasks each", got)
	}
}
