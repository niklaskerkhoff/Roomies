package httpapi_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"roomies/internal/audit"
	"roomies/internal/maintenance"
)

// audited returns the recorded actions in order.
func (e *env) audited() []string {
	e.t.Helper()
	rows, err := e.store.Pool().Query(e.t.Context(), "SELECT action FROM audit_log ORDER BY id")
	if err != nil {
		e.t.Fatal(err)
	}
	actions, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		e.t.Fatal(err)
	}
	return actions
}

func TestAuditLog(t *testing.T) {
	f := newFlat(t, "Anna", "Ben", "Cem")
	anna, ben, cem := f.clients[0], f.clients[1], f.clients[2]
	start := len(f.audited()) // registrations

	f.anonymous().fails("POST", "/auth/login", obj{"email": "anna@example.com", "password": "falsch-geraten"}, 401, "invalid_credentials")
	f.anonymous().fails("POST", "/auth/login", obj{"email": "nobody@example.com", "password": "falsch-geraten"}, 401, "invalid_credentials")
	f.login("anna@example.com", testPassword)
	anna.do("DELETE", "/me/sessions", nil, 204, nil)
	f.anonymous().do("POST", "/auth/password-reset/request", obj{"email": "anna@example.com"}, 202, nil)
	anna.do("POST", "/me/email", obj{"currentPassword": testPassword, "email": "anna2@example.com"}, 200, nil)
	anna.do("PATCH", f.path+"/members/"+f.members[1].String(), obj{"role": "admin"}, 200, nil)
	anna.do("PATCH", f.path+"/members/"+f.members[2].String(), obj{"leftAt": "2026-03-10"}, 200, nil)
	anna.do("PATCH", f.path+"/members/"+f.members[2].String(), obj{"leftAt": "2026-03-10"}, 200, nil) // no change
	ben.do("POST", "/me/password", obj{"currentPassword": testPassword, "newPassword": "stuhl-fenster-9"}, 200, nil)
	cem.do("POST", "/me/delete", obj{"currentPassword": testPassword}, 204, nil)

	want := []string{
		"login_failed", "login_failed", "login", "other_sessions_revoked", "password_reset_requested", "email_changed",
		"role_changed", "move_out_changed", "password_changed", "account_deleted",
	}
	if got := f.audited()[start:]; !slices.Equal(got, want) {
		t.Errorf("actions = %v\nwant %v", got, want)
	}

	var all string
	if err := f.store.Pool().QueryRow(t.Context(), "SELECT string_agg(details::text || host(ip), ' ') FROM audit_log").Scan(&all); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(all, "192.0.2.1") { // the address httptest uses
		t.Error("the client address is missing")
	}
	for _, secret := range []string{"@", testPassword, "stuhl", "Anna", "Ben"} {
		if strings.Contains(all, secret) {
			t.Errorf("the details contain %q", secret)
		}
	}

	// Entries are kept for 180 days.
	for _, tt := range []struct {
		days int
		kept bool
	}{{179, true}, {181, false}} {
		if err := maintenance.CleanUp(t.Context(), f.store, time.Hour, f.now.Add(time.Duration(tt.days)*24*time.Hour)); err != nil {
			t.Fatal(err)
		}
		if kept := len(f.audited()) > 0; kept != tt.kept {
			t.Errorf("after %d days: kept = %v (retention %v)", tt.days, kept, audit.Retention)
		}
	}
}
