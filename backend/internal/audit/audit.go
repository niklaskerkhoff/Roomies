// Package audit records security relevant events for the operator of the instance.
package audit

import (
	"context"
	"encoding/json"
	"net/netip"
	"time"

	"github.com/google/uuid"

	"roomies/internal/store"
	"roomies/internal/store/db"
)

// Retention is how long entries are kept.
const Retention = 180 * 24 * time.Hour

// Action names what happened.
type Action string

// All recorded actions.
const (
	Registered             Action = "registered"
	LoginSucceeded         Action = "login"
	LoginFailed            Action = "login_failed"
	AccountLocked          Action = "account_locked"
	OtherSessionsRevoked   Action = "other_sessions_revoked"
	PasswordChanged        Action = "password_changed"
	PasswordResetRequested Action = "password_reset_requested"
	PasswordResetUsed      Action = "password_reset_used"
	EmailChanged           Action = "email_changed"
	AccountDeleted         Action = "account_deleted"
	RoleChanged            Action = "role_changed"
	MoveOutChanged         Action = "move_out_changed"
)

// Entry is one event.
type Entry struct {
	Action Action
	// UserID is who did it, or whose account it is about. Zero if unknown.
	UserID uuid.UUID
	// IP is the address of the client, invalid if there is none (command line).
	IP netip.Addr
	// Details must not contain secrets, e-mail addresses or names.
	Details map[string]any
}

// Log stores an event. Use the Queries of the transaction that makes the change.
func Log(ctx context.Context, q *db.Queries, now time.Time, e Entry) error {
	if e.Details == nil {
		e.Details = map[string]any{}
	}
	details, err := json.Marshal(e.Details)
	if err != nil {
		return err
	}
	p := db.AddAuditEntryParams{ID: store.NewID(), At: now, Action: string(e.Action), Details: details}
	if e.UserID != uuid.Nil {
		p.UserID = &e.UserID
	}
	if e.IP.IsValid() {
		p.Ip = &e.IP
	}
	return q.AddAuditEntry(ctx, p)
}
