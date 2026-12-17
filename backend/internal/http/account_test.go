package httpapi_test

import (
	"context"
	"encoding/json"
	"math"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"roomies/internal/account"
	"roomies/internal/auth"
	"roomies/internal/config"
	httpapi "roomies/internal/http"
	"roomies/internal/http/api"
	"roomies/internal/maintenance"
	"roomies/internal/store/db"
)

const newPassword = "tasse-fenster-3"

func TestChangePassword(t *testing.T) {
	e := newEnv(t)
	phone := e.register("Anna")
	laptop := e.login("anna@example.com", testPassword)

	change := func(current, next string) obj { return obj{"currentPassword": current, "newPassword": next} }
	phone.fails("POST", "/me/password", change("falsch", newPassword), 403, "wrong_password")
	phone.fails("POST", "/me/password", change(testPassword, "kurz"), 400, "password_too_short")
	phone.fails("POST", "/me/password", change(testPassword, "Password123"), 400, "password_too_common")
	e.anonymous().fails("POST", "/me/password", change(testPassword, newPassword), 401, "unauthenticated")
	laptop.do("GET", "/me", nil, 200, nil)

	var s api.Session
	phone.do("POST", "/me/password", change(testPassword, newPassword), 200, &s)
	laptop.fails("GET", "/me", nil, 401, "unauthenticated")
	phone.fails("GET", "/me", nil, 401, "unauthenticated") // the old token is void
	phone.token = s.Token.MustGet()
	phone.do("GET", "/me", nil, 200, nil)

	e.anonymous().fails("POST", "/auth/login", obj{"email": "anna@example.com", "password": testPassword}, 401, "invalid_credentials")
	e.login("anna@example.com", newPassword)
}

func TestChangeEmail(t *testing.T) {
	e := newEnv(t)
	anna := e.register("Anna")
	e.register("Ben")
	change := func(password, email string) obj { return obj{"currentPassword": password, "email": email} }
	anna.fails("POST", "/me/email", change("falsch", "neu@example.com"), 403, "wrong_password")
	anna.fails("POST", "/me/email", change(testPassword, "neu"), 400, "invalid_email")
	anna.fails("POST", "/me/email", change(testPassword, "BEN@example.com"), 409, "email_taken")

	var u api.User
	anna.do("POST", "/me/email", change(testPassword, " Neu@Example.com"), 200, &u)
	if u.Email != "neu@example.com" {
		t.Errorf("user = %+v", u)
	}
	e.anonymous().fails("POST", "/auth/login", obj{"email": "anna@example.com", "password": testPassword}, 401, "invalid_credentials")
	e.login("neu@example.com", testPassword)
}

func TestSessions(t *testing.T) {
	e := newEnv(t)
	phone := e.register("Anna")
	ben := e.register("Ben")
	e.now = e.now.Add(time.Hour)
	laptop, tablet := e.login("anna@example.com", testPassword), e.login("anna@example.com", testPassword)

	list := func(c client) []api.Device {
		var devices []api.Device
		c.do("GET", "/me/sessions", nil, 200, &devices)
		return devices
	}
	devices := list(phone)
	if len(devices) != 3 || !devices[0].Current || devices[1].Current || devices[2].Current || !devices[0].LastUsedAt.Equal(e.now) {
		t.Fatalf("devices = %+v", devices)
	}
	if d := devices[0]; d.Browser != "Safari" || d.Platform != "iPhone" || !d.CreatedAt.Equal(e.now.Add(-time.Hour)) {
		t.Errorf("phone = %+v", d)
	}

	// The last use is only written every 5 minutes.
	before := e.now
	e.now = e.now.Add(4 * time.Minute)
	if d := list(phone)[0]; !d.LastUsedAt.Equal(before) {
		t.Errorf("last used at %s, want %s", d.LastUsedAt, before)
	}
	e.now = e.now.Add(time.Minute)
	phone.do("GET", "/me", nil, 200, nil)
	if d := list(phone)[0]; !d.Current || !d.LastUsedAt.Equal(e.now) {
		t.Errorf("last used at %s, want %s", d.LastUsedAt, e.now)
	}

	laptopID := ""
	for _, d := range list(laptop) {
		if d.Current {
			laptopID = d.Id.String()
		}
	}
	ben.fails("DELETE", "/me/sessions/"+laptopID, nil, 404, "not_found")
	phone.do("DELETE", "/me/sessions/"+laptopID, nil, 204, nil)
	laptop.fails("GET", "/me", nil, 401, "unauthenticated")
	tablet.do("GET", "/me", nil, 200, nil)
	phone.do("DELETE", "/me/sessions", nil, 204, nil)
	tablet.fails("GET", "/me", nil, 401, "unauthenticated")
	if n := len(list(phone)); n != 1 {
		t.Errorf("%d devices left", n)
	}
	ben.do("GET", "/me", nil, 200, nil)
}

// A revoked device gets neither notifications nor live updates any more.
func TestRevokedSessionIsCutOff(t *testing.T) {
	f := newFlat(t, "Anna")
	phone := f.clients[0]
	laptop := f.login("anna@example.com", testPassword)
	laptop.do("POST", "/push/subscriptions", subscription(t, "https://push.example.com/laptop"), 204, nil)
	phone.do("POST", "/push/subscriptions", subscription(t, "https://push.example.com/phone"), 204, nil)

	srv := httptest.NewServer(f.h)
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	conn, res, err := websocket.Dial(ctx, srv.URL+"/api/v1/ws?household="+f.id.String(), &websocket.DialOptions{
		HTTPHeader: map[string][]string{"Authorization": {"Bearer " + laptop.token}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.CloseNow() }()
	if res.Body != nil {
		defer func() { _ = res.Body.Close() }()
	}

	phone.do("DELETE", "/me/sessions", nil, 204, nil)
	if _, _, err := conn.Read(ctx); websocket.CloseStatus(err) != websocket.StatusPolicyViolation {
		t.Errorf("websocket: %v", err)
	}
	var me api.Me
	phone.do("GET", "/me", nil, 200, &me)
	subs, err := f.store.ListPushSubscriptions(ctx, listPush(me.User.Id))
	if err != nil || len(subs) != 1 || subs[0].Endpoint != "https://push.example.com/phone" {
		t.Errorf("subscriptions = %+v, %v", subs, err)
	}
}

func TestRegistrationMode(t *testing.T) {
	e := newEnvWith(t, func(d *httpapi.Deps) { d.Config.RegistrationMode = config.RegistrationInvite })
	mode := func() string {
		var c api.PublicConfig
		e.anonymous().do("GET", "/config", nil, 200, &c)
		return string(c.RegistrationMode)
	}
	if mode() != "open" {
		t.Error("the first user cannot register")
	}
	anna := e.register("Anna")
	if mode() != "invite" {
		t.Error("registration is still open")
	}
	body := obj{"email": "ben@example.com", "password": testPassword, "displayName": "Ben"}
	e.anonymous().fails("POST", "/auth/register", body, 403, "registration_closed")
	body["inviteToken"] = "wrong"
	e.anonymous().fails("POST", "/auth/register", body, 404, "invite_invalid")
	// Known addresses are not revealed without an invite.
	body["email"] = "anna@example.com"
	e.anonymous().fails("POST", "/auth/register", body, 404, "invite_invalid")

	var h api.Household
	anna.do("POST", "/households", obj{"name": "WG"}, 201, &h)
	var inv api.Invite
	anna.do("POST", "/households/"+h.Id.String()+"/invites", obj{}, 201, &inv)
	body["email"], body["inviteToken"] = "ben@example.com", inv.Token
	e.anonymous().do("POST", "/auth/register", body, 201, nil)
	e.login("ben@example.com", testPassword).do("POST", "/invites/"+inv.Token+"/accept", nil, 201, nil)
}

func (e *env) resetLink(t *testing.T, email string, lifetime time.Duration) string {
	t.Helper()
	ctx := context.Background()
	user, err := e.store.GetUserByEmail(ctx, email)
	if err != nil {
		t.Fatal(err)
	}
	token, err := account.NewResetToken(ctx, e.store.Queries, auth.NewTokens(testSecret), user.ID, e.now, lifetime)
	if err != nil {
		t.Fatal(err)
	}
	return "/auth/password-reset/" + token
}

func TestPasswordReset(t *testing.T) {
	e := newEnv(t)
	phone := e.register("Anna")
	a := e.anonymous()
	password := func(p string) obj { return obj{"password": p, "transport": "bearer"} }

	expired := e.resetLink(t, "anna@example.com", time.Hour)
	a.do("GET", expired, nil, 204, nil)
	e.now = e.now.Add(time.Hour)
	a.fails("GET", expired, nil, 404, "reset_invalid")
	a.fails("POST", expired, password(newPassword), 404, "reset_invalid")

	old := e.resetLink(t, "anna@example.com", time.Hour)
	link := e.resetLink(t, "anna@example.com", time.Hour)
	a.fails("GET", old, nil, 404, "reset_invalid") // replaced by the newer one
	a.fails("GET", "/auth/password-reset/nonsense", nil, 404, "reset_invalid")

	a.fails("POST", link, password("kurz"), 400, "password_too_short")
	phone.do("GET", "/me", nil, 200, nil)
	var s api.Session
	a.do("POST", link, password(newPassword), 200, &s)
	client{e: e, token: s.Token.MustGet()}.do("GET", "/me", nil, 200, nil)
	phone.fails("GET", "/me", nil, 401, "unauthenticated")
	e.login("anna@example.com", newPassword)

	a.fails("GET", link, nil, 404, "reset_invalid") // single use
	a.fails("POST", link, password(testPassword), 404, "reset_invalid")
}

// deliveries records reset links instead of sending them.
type deliveries chan string

func (d deliveries) DeliverReset(_ context.Context, user db.User, url string) error {
	d <- user.Email + " " + url
	return nil
}

func TestPasswordResetRequest(t *testing.T) {
	t.Run("admin", func(t *testing.T) {
		e := newEnv(t)
		e.register("Anna")
		link := e.resetLink(t, "anna@example.com", time.Hour)
		for _, email := range []string{"anna@example.com", "nobody@example.com", "nonsense"} {
			e.anonymous().do("POST", "/auth/password-reset/request", obj{"email": email}, 202, nil)
		}
		e.anonymous().do("GET", link, nil, 204, nil) // strangers cannot invalidate the operator's link
		var c api.PublicConfig
		e.anonymous().do("GET", "/config", nil, 200, &c)
		if c.PasswordReset != "admin" || c.RegistrationMode != "open" {
			t.Errorf("config = %+v", c)
		}
	})
	t.Run("email", func(t *testing.T) {
		sent := make(deliveries, 10)
		e := newEnvWith(t, func(d *httpapi.Deps) { d.Reset = sent })
		e.register("Anna")
		var c api.PublicConfig
		e.anonymous().do("GET", "/config", nil, 200, &c)
		if c.PasswordReset != "email" {
			t.Errorf("config = %+v", c)
		}
		e.anonymous().do("POST", "/auth/password-reset/request", obj{"email": "nobody@example.com"}, 202, nil)
		e.anonymous().do("POST", "/auth/password-reset/request", obj{"email": " Anna@example.com"}, 202, nil)
		select {
		case got := <-sent:
			token, ok := strings.CutPrefix(got, "anna@example.com https://wg.example.com/reset/")
			if !ok {
				t.Fatalf("sent %q", got)
			}
			e.anonymous().do("GET", "/auth/password-reset/"+token, nil, 204, nil)
		case <-time.After(5 * time.Second):
			t.Fatal("nothing was sent")
		}
	})
}

func TestDeleteAccount(t *testing.T) {
	f := newFlat(t, "Anna", "Ben", "Cem")
	anna, ben, cem := f.clients[0], f.clients[1], f.clients[2]
	path := f.path + "/members/" + f.members[1].String()
	ben.do("PUT", path+"/character", obj{"skin": 2, "hair": obj{"style": 3, "color": "#7a4b2a"}, "top": 5, "bottom": 1, "accessory": nil}, 200, nil)
	ben.do("POST", f.path+"/absences", obj{"startDate": "2026-02-01", "endDate": "2026-02-03", "note": "Krankenhaus"}, 201, nil)
	ben.do("POST", "/push/subscriptions", subscription(t, "https://push.example.com/ben"), 204, nil)
	ben.do("POST", f.path+"/shopping", obj{"name": "Milch"}, 201, nil)
	task := f.createTask("Bad putzen", obj{"points": 5})
	f.advanceDays(7)
	f.complete(ben, task.Id)
	var me api.Me
	ben.do("GET", "/me", nil, 200, &me)

	password := func(p string) obj { return obj{"currentPassword": p} }
	ben.fails("POST", "/me/delete", password("falsch"), 403, "wrong_password")
	anna.fails("POST", "/me/delete", password(testPassword), 409, "sole_admin")
	anna.do("GET", f.path, nil, 200, nil) // nothing has happened

	ben.do("POST", "/me/delete", password(testPassword), 204, nil)
	ben.fails("GET", "/me", nil, 401, "unauthenticated")
	f.anonymous().fails("POST", "/auth/login", obj{"email": "ben@example.com", "password": testPassword}, 401, "invalid_credentials")

	var h api.Household
	anna.do("GET", f.path, nil, 200, &h)
	if m := h.Members[1]; m.DisplayName != "Ehemaliges Mitglied" || m.Active || !m.Character.IsNull() || m.LeftAt.MustGet().String() != "2026-03-09" {
		t.Errorf("member = %+v", m)
	}
	// Ben's balance (2/3) is shared by the others, as after moving out.
	task = f.task(task.Id)
	if len(task.Balances) != 2 || math.Abs(task.Balances[0].Balance) > 1e-9 || math.Abs(task.Balances[1].Balance) > 1e-9 {
		t.Errorf("balances = %+v", task.Balances)
	}
	var points api.Points
	anna.do("GET", f.path+"/points", nil, 200, &points)
	if l := points.Ledger[0]; l.Delta != -5 || l.Reason != "adjustment" || l.MemberId != f.members[1] {
		t.Errorf("ledger = %+v", points.Ledger)
	}
	var absences []api.Absence
	anna.do("GET", f.path+"/absences", nil, 200, &absences)
	if len(absences) != 1 || absences[0].Note != "" {
		t.Errorf("absences = %+v", absences)
	}
	ctx := context.Background()
	if subs, err := f.store.ListPushSubscriptions(ctx, listPush(me.User.Id)); err != nil || len(subs) != 0 {
		t.Errorf("subscriptions = %v, %v", subs, err)
	}

	// The address is free again.
	f.register("Ben")

	// Once there is another admin, Anna may go, too.
	anna.do("PATCH", f.path+"/members/"+f.members[2].String(), obj{"role": "admin"}, 200, nil)
	anna.do("POST", "/me/delete", password(testPassword), 204, nil)
	cem.do("GET", f.path, nil, 200, nil)
	// Cem is the last one: the household disappears with them.
	cem.do("POST", "/me/delete", password(testPassword), 204, nil)
	if households, err := f.store.ListHouseholds(ctx); err != nil || len(households) != 0 {
		t.Errorf("households = %v, %v", households, err)
	}
}

func TestExport(t *testing.T) {
	f := newFlat(t, "Anna", "Ben")
	ben := f.clients[1]
	ben.do("PUT", f.path+"/members/"+f.members[1].String()+"/character",
		obj{"skin": 2, "hair": obj{"style": 3, "color": "#7a4b2a"}, "top": 5, "bottom": 1, "accessory": nil}, 200, nil)
	ben.do("POST", f.path+"/absences", obj{"startDate": "2026-02-01", "note": "Urlaub"}, 201, nil)
	ben.do("POST", f.path+"/shopping", obj{"name": "Milch", "quantity": "2 l"}, 201, nil)
	f.clients[0].do("POST", f.path+"/shopping", obj{"name": "Annas Brot"}, 201, nil)
	task := f.createTask("Bad putzen", obj{"points": 5})
	f.complete(ben, task.Id)
	var item api.ShopItem
	ben.do("POST", f.path+"/shop", obj{"title": "Film", "cost": 2}, 201, &item)
	ben.do("POST", f.path+"/shop/"+item.Id.String()+"/buy", nil, 201, nil)

	f.anonymous().fails("GET", "/me/export", nil, 401, "unauthenticated")
	rec := ben.send("GET", "/me/export", nil)
	if got := rec.Header().Get("Content-Disposition"); rec.Code != 200 || got != `attachment; filename="roomies-2026-03-02.json"` {
		t.Errorf("%d, disposition = %q", rec.Code, got)
	}
	if strings.Contains(rec.Body.String(), "Anna") {
		t.Errorf("contains data of others: %s", rec.Body)
	}
	var data api.MyData
	if err := json.Unmarshal(rec.Body.Bytes(), &data); err != nil {
		t.Fatal(err)
	}
	m := data.Memberships[0]
	if data.User.Email != "ben@example.com" || m.Household != "WG" || m.Character.MustGet().Skin != 2 || len(m.Absences) != 1 ||
		len(m.Completions) != 1 || len(m.Points) != 2 || len(m.Vouchers) != 1 || len(m.ShoppingItems) != 1 {
		t.Errorf("export = %s", rec.Body)
	}
}

func TestCleanUp(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	phone := e.register("Anna")
	link := e.resetLink(t, "anna@example.com", time.Hour)
	if err := maintenance.CleanUp(ctx, e.store, httpapi.SessionIdleTimeout, e.now); err != nil {
		t.Fatal(err)
	}
	phone.do("GET", "/me", nil, 200, nil)
	e.anonymous().do("GET", link, nil, 204, nil)

	var me api.Me
	phone.do("GET", "/me", nil, 200, &me)
	if err := maintenance.CleanUp(ctx, e.store, httpapi.SessionIdleTimeout, e.now.Add(31*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	// Both are gone, even for the clock of the server, which still stands at the old time.
	phone.fails("GET", "/me", nil, 401, "unauthenticated")
	e.anonymous().fails("GET", link, nil, 404, "reset_invalid")
}
