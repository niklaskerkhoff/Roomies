package adminops_test

import (
	"bytes"
	"context"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"roomies/internal/adminops"
	"roomies/internal/audit"
	"roomies/internal/auth"
	"roomies/internal/store"
	"roomies/internal/store/db"
	"roomies/internal/testdb"
)

var now = time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC)

type env struct {
	t      *testing.T
	store  *store.Store
	tokens auth.Tokens
	user   db.User
}

func newEnv(t *testing.T) env {
	t.Parallel()
	st := testdb.New(t)
	user, err := st.CreateUser(t.Context(), db.CreateUserParams{ID: store.NewID(), Email: "anna@example.com", PasswordHash: "x", DisplayName: "Anna\x1b[31m"})
	if err != nil {
		t.Fatal(err)
	}
	return env{t: t, store: st, tokens: auth.NewTokens("test"), user: user}
}

func (e env) run(args ...string) (string, error) {
	var out bytes.Buffer
	base, _ := url.Parse("https://wg.example.com")
	err := adminops.Run(context.Background(), adminops.Env{Store: e.store, Tokens: e.tokens, BaseURL: base, Now: now, Out: &out}, args)
	return out.String(), err
}

func (e env) audited(action string) int {
	e.t.Helper()
	var n int
	if err := e.store.Pool().QueryRow(e.t.Context(), "SELECT count(*) FROM audit_log WHERE action = $1", action).Scan(&n); err != nil {
		e.t.Fatal(err)
	}
	return n
}

func TestResetLink(t *testing.T) {
	e := newEnv(t)
	valid := func(token string, at time.Time) bool {
		ok, err := e.store.HasValidResetToken(t.Context(), db.HasValidResetTokenParams{TokenHash: e.tokens.Hash(token), Now: at})
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	link := regexp.MustCompile(`https://wg\.example\.com/reset/(\S+)`)
	var tokens []string
	for range 2 {
		out, err := e.run("reset-link", " Anna@Example.com")
		if err != nil {
			t.Fatal(err)
		}
		m := link.FindStringSubmatch(out)
		if m == nil {
			t.Fatalf("no link in %q", out)
		}
		tokens = append(tokens, m[1])
	}
	if valid(tokens[0], now) {
		t.Error("the older link still works")
	}
	if !valid(tokens[1], now.Add(23*time.Hour)) || valid(tokens[1], now.Add(25*time.Hour)) {
		t.Error("the link must work for 24 hours")
	}
	if n := e.audited("admin_reset_link"); n != 2 {
		t.Errorf("audit entries = %d, want 2", n)
	}
	if _, err := e.run("reset-link", "nobody@example.com"); err == nil {
		t.Error("expected an error for an unknown address")
	}
}

func TestRevokeSessions(t *testing.T) {
	e := newEnv(t)
	for range 2 {
		_, hash := e.tokens.New()
		if err := e.store.CreateSession(t.Context(), db.CreateSessionParams{
			ID: store.NewID(), UserID: e.user.ID, TokenHash: hash, Kind: "cookie", ExpiresAt: now.Add(time.Hour), Now: now,
		}); err != nil {
			t.Fatal(err)
		}
	}
	out, err := e.run("revoke-sessions", "anna@example.com")
	if err != nil || !strings.Contains(out, "2 device") {
		t.Fatalf("out = %q, err = %v", out, err)
	}
	left, err := e.store.ListSessions(t.Context(), db.ListSessionsParams{UserID: e.user.ID, Now: now, CurrentID: uuid.Nil})
	if err != nil || len(left) != 0 {
		t.Errorf("sessions left = %v, err = %v", left, err)
	}
	if e.audited("admin_revoke_sessions") != 1 {
		t.Error("not recorded")
	}
}

func TestListUsers(t *testing.T) {
	e := newEnv(t)
	h, err := e.store.CreateHousehold(t.Context(), db.CreateHouseholdParams{ID: store.NewID(), Name: "Villa", Timezone: "Europe/Berlin"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.store.CreateMembership(t.Context(), db.CreateMembershipParams{
		ID: store.NewID(), HouseholdID: h.ID, UserID: e.user.ID, Role: "admin", JoinedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := audit.Log(t.Context(), e.store.Queries, now.Add(-time.Hour), audit.Entry{Action: audit.LoginSucceeded, UserID: e.user.ID}); err != nil {
		t.Fatal(err)
	}
	out, err := e.run("list-users")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"anna@example.com", "Villa", "2026-03-02 11:00"} {
		if !strings.Contains(out, want) {
			t.Errorf("%q is missing in\n%s", want, out)
		}
	}
	if strings.Contains(out, "\x1b") {
		t.Error("names must not control the terminal")
	}
	if e.audited("admin_list_users") != 1 {
		t.Error("not recorded")
	}
}

func TestUsage(t *testing.T) {
	e := newEnv(t)
	for _, args := range [][]string{nil, {"reset-link"}, {"drop-everything"}} {
		if _, err := e.run(args...); err == nil || !strings.Contains(err.Error(), "usage") {
			t.Errorf("Run(%v) = %v, want the usage", args, err)
		}
	}
}
