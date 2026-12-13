package httpapi_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"roomies/internal/config"
	httpapi "roomies/internal/http"
	"roomies/internal/http/api"
	"roomies/internal/notify"
	"roomies/internal/store"
	"roomies/internal/store/db"
	"roomies/internal/testdb"
)

func TestMain(m *testing.M) {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn})))
	os.Exit(m.Run())
}

const (
	testPassword = "lampe-kaktus-7"
	testSecret   = "test"
)

// env is an API server on a fresh database with a controllable clock.
type env struct {
	t      *testing.T
	store  *store.Store
	server *httpapi.Server
	h      http.Handler
	now    time.Time
	inbox  *inbox
	notify *notify.Service
	ips    int
}

func newEnv(t *testing.T) *env { return newEnvWith(t, func(*httpapi.Deps) {}) }

// newEnvWith lets a test change the dependencies of the server.
func newEnvWith(t *testing.T, change func(d *httpapi.Deps)) *env {
	t.Helper()
	t.Parallel()
	base, _ := url.Parse("https://wg.example.com")
	e := &env{t: t, store: testdb.New(t), now: time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC), inbox: &inbox{}}
	e.notify = notify.NewService(e.store, e.inbox)
	t.Cleanup(e.notify.Wait)
	deps := httpapi.Deps{
		Config: config.Config{BaseURL: base, SessionSecret: testSecret},
		Store:  e.store,
		Notify: e.notify,
		Now:    func() time.Time { return e.now },

		PingInterval: 50 * time.Millisecond,
	}
	change(&deps)
	e.server = httpapi.New(deps)
	e.h = e.server.Handler()
	return e
}

func listPush(user uuid.UUID) db.ListPushSubscriptionsParams {
	return db.ListPushSubscriptionsParams{UserID: user, Kind: notify.KindWebPush}
}

func (e *env) advanceDays(n int) { e.now = e.now.AddDate(0, 0, n) }

// client performs requests as one user (bearer token) or anonymously.
type client struct {
	e     *env
	token string
	ip    string
}

// anonymous returns a client with an address of its own, so that tests do not run into limits.
func (e *env) anonymous() client {
	e.ips++
	return client{e: e, ip: fmt.Sprintf("198.18.%d.%d", e.ips/256, e.ips%256)}
}

func (e *env) register(name string) client {
	e.t.Helper()
	var s api.Session
	c := e.anonymous()
	c.do("POST", "/auth/register", map[string]any{
		"email": strings.ToLower(name) + "@example.com", "password": testPassword, "displayName": name, "transport": "bearer",
	}, 201, &s)
	c.token = s.Token.MustGet()
	return c
}

// send sends a request to /api/v1.
func (c client) send(method, path string, body any) *httptest.ResponseRecorder {
	c.e.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			c.e.t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, "https://wg.example.com/api/v1"+path, &buf)
	req.RemoteAddr = c.ip + ":1234"
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (iPhone; CPU iPhone OS 18_5 like Mac OS X) Version/18.5 Mobile/15E148 Safari/604.1")
	rec := httptest.NewRecorder()
	c.e.h.ServeHTTP(rec, req)
	return rec
}

// do sends a request, expects a status and decodes the response into out (may be nil).
func (c client) do(method, path string, body any, wantStatus int, out any) {
	c.e.t.Helper()
	rec := c.send(method, path, body)
	if rec.Code != wantStatus {
		c.e.t.Fatalf("%s %s = %d, want %d: %s", method, path, rec.Code, wantStatus, rec.Body)
	}
	if out != nil {
		if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
			c.e.t.Fatalf("%s %s: decode %s: %v", method, path, rec.Body, err)
		}
	}
}

// fails expects a problem with the given status and code.
func (c client) fails(method, path string, body any, status int, code string) {
	c.e.t.Helper()
	var p api.Problem
	c.do(method, path, body, status, &p)
	if p.Code != code {
		c.e.t.Fatalf("%s %s: code = %q, want %q", method, path, p.Code, code)
	}
}

// flat is a household with an admin and further members who joined on the same day.
type flat struct {
	*env
	id      uuid.UUID
	path    string // "/households/{id}"
	clients []client
	members []uuid.UUID // membership ids, parallel to clients
}

type obj = map[string]any

func newFlat(t *testing.T, names ...string) *flat {
	t.Helper()
	f := &flat{env: newEnv(t)}
	admin := f.register(names[0])
	var h api.Household
	admin.do("POST", "/households", obj{"name": "WG"}, 201, &h)
	f.id, f.path = h.Id, "/households/"+h.Id.String()
	f.clients, f.members = []client{admin}, []uuid.UUID{h.Members[0].Id}
	for _, n := range names[1:] {
		f.join(n)
	}
	return f
}

// join registers a user and lets them accept a new invite.
func (f *flat) join(name string) client {
	f.t.Helper()
	var inv api.Invite
	f.clients[0].do("POST", f.path+"/invites", obj{}, 201, &inv)
	c := f.register(name)
	var h api.Household
	c.do("POST", "/invites/"+inv.Token+"/accept", nil, 201, &h)
	f.clients = append(f.clients, c)
	f.members = append(f.members, h.Members[len(h.Members)-1].Id)
	return c
}

// login signs in on another device.
func (e *env) login(email, password string) client {
	e.t.Helper()
	var s api.Session
	c := e.anonymous()
	c.do("POST", "/auth/login", obj{"email": email, "password": password, "transport": "bearer"}, 200, &s)
	c.token = s.Token.MustGet()
	return c
}
