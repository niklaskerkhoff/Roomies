// Package adminops contains the commands with which the operator helps users as long as
// Roomies cannot send e-mails.
//
// It is temporary. To remove it, delete this package and cmd/server/admin.go.
package adminops

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"roomies/internal/account"
	"roomies/internal/audit"
	"roomies/internal/auth"
	"roomies/internal/store"
	"roomies/internal/store/db"
)

// ResetLinkLifetime is longer than for links by mail, because they are passed on by hand.
const ResetLinkLifetime = 24 * time.Hour

// Recorded actions.
const (
	actionResetLink      audit.Action = "admin_reset_link"
	actionRevokeSessions audit.Action = "admin_revoke_sessions"
	actionListUsers      audit.Action = "admin_list_users"
)

const usage = `usage:
  server admin reset-link <email>       print a link for setting a new password, valid 24 hours
  server admin revoke-sessions <email>  sign a user out on all devices
  server admin list-users               list all accounts`

// Env is what the commands work with.
type Env struct {
	Store   *store.Store
	Tokens  auth.Tokens
	BaseURL *url.URL
	Now     time.Time
	Out     io.Writer
}

// Run executes one command.
func Run(ctx context.Context, env Env, args []string) error {
	switch {
	case len(args) == 2 && args[0] == "reset-link":
		return env.resetLink(ctx, args[1])
	case len(args) == 2 && args[0] == "revoke-sessions":
		return env.revokeSessions(ctx, args[1])
	case len(args) == 1 && args[0] == "list-users":
		return env.listUsers(ctx)
	}
	return errors.New(usage)
}

func (e Env) user(ctx context.Context, email string) (db.User, error) {
	user, err := e.Store.GetUserByEmail(ctx, account.NormalizeEmail(email))
	if store.IsNotFound(err) {
		return db.User{}, fmt.Errorf("there is no account with the address %q", email)
	}
	return user, err
}

func (e Env) resetLink(ctx context.Context, email string) error {
	user, err := e.user(ctx, email)
	if err != nil {
		return err
	}
	var token string
	err = e.Store.InTx(ctx, func(q *db.Queries) error {
		if token, err = account.NewResetToken(ctx, q, e.Tokens, user.ID, e.Now, ResetLinkLifetime); err != nil {
			return err
		}
		return e.log(ctx, q, actionResetLink, user.ID, nil)
	})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(e.Out, "Link for %s, works once and until %s:\n%s\n",
		user.Email, e.Now.Add(ResetLinkLifetime).UTC().Format("2006-01-02 15:04 MST"), account.ResetURL(e.BaseURL, token))
	return err
}

func (e Env) revokeSessions(ctx context.Context, email string) error {
	user, err := e.user(ctx, email)
	if err != nil {
		return err
	}
	var n int64
	err = e.Store.InTx(ctx, func(q *db.Queries) error {
		if n, err = q.DeleteUserSessions(ctx, user.ID); err != nil {
			return err
		}
		return e.log(ctx, q, actionRevokeSessions, user.ID, map[string]any{"count": n})
	})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(e.Out, "Signed %s out on %d device(s).\n", user.Email, n)
	return err
}

// The query lives here and not in queries/, so that the package can be removed as a whole.
const listUsersSQL = `
SELECT u.email, u.display_name, u.created_at,
       (SELECT max(a.at) FROM audit_log a WHERE a.user_id = u.id AND a.action = ANY ($1)),
       ARRAY (
           SELECT h.name FROM memberships m JOIN households h ON h.id = m.household_id
           WHERE m.user_id = u.id AND (m.left_at IS NULL OR m.left_at > ($2::timestamptz AT TIME ZONE h.timezone)::date)
           ORDER BY m.joined_at, m.id
       )
FROM users u
WHERE u.deleted_at IS NULL
ORDER BY u.created_at, u.id`

func (e Env) listUsers(ctx context.Context) error {
	if err := e.log(ctx, e.Store.Queries, actionListUsers, uuid.Nil, nil); err != nil {
		return err
	}
	logins := []string{string(audit.LoginSucceeded), string(audit.Registered), string(audit.PasswordResetUsed)}
	rows, err := e.Store.Pool().Query(ctx, listUsersSQL, logins, e.Now)
	if err != nil {
		return err
	}
	w := tabwriter.NewWriter(e.Out, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(w, "EMAIL\tNAME\tCREATED\tLAST LOGIN\tHOUSEHOLDS")
	var (
		email, name string
		created     time.Time
		last        *time.Time
		households  []string
	)
	_, err = pgx.ForEachRow(rows, []any{&email, &name, &created, &last, &households}, func() error {
		login := "-"
		if last != nil {
			login = last.UTC().Format("2006-01-02 15:04")
		}
		_, err := fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n",
			printable(email), printable(name), created.UTC().Format(time.DateOnly), login, printable(strings.Join(households, ", ")))
		return err
	})
	if err != nil {
		return err
	}
	return w.Flush()
}

func (e Env) log(ctx context.Context, q *db.Queries, action audit.Action, user uuid.UUID, details map[string]any) error {
	return audit.Log(ctx, q, e.Now, audit.Entry{Action: action, UserID: user, Details: details})
}

// printable keeps names chosen by users from controlling the terminal or the table.
func printable(s string) string {
	return strings.Map(func(r rune) rune {
		if r < ' ' || (r >= 0x7f && r < 0xa0) {
			return -1
		}
		return r
	}, s)
}
