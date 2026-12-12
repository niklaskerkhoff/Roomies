// Package account contains the parts of account management that do not depend on HTTP.
package account

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"

	"roomies/internal/auth"
	"roomies/internal/store"
	"roomies/internal/store/db"
)

// NormalizeEmail returns the form in which addresses are stored and compared.
func NormalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

// ResetLinkLifetime is how long a reset link works that a user asked for.
const ResetLinkLifetime = time.Hour

// NewResetToken creates a token for setting a new password. Older ones of the user stop
// working.
func NewResetToken(ctx context.Context, q *db.Queries, tokens auth.Tokens, userID uuid.UUID, now time.Time, lifetime time.Duration) (string, error) {
	if err := q.DeleteResetTokens(ctx, userID); err != nil {
		return "", err
	}
	token, hash := tokens.New()
	return token, q.CreateResetToken(ctx, db.CreateResetTokenParams{
		ID: store.NewID(), UserID: userID, TokenHash: hash, CreatedAt: now, ExpiresAt: now.Add(lifetime),
	})
}

// ResetURL returns the link that opens the page for setting a new password.
func ResetURL(base *url.URL, token string) string { return base.JoinPath("reset", token).String() }

// ResetDelivery brings a reset link to a user who forgot their password.
//
// There is none while the operator of the instance hands out the links
// (PASSWORD_RESET_DELIVERY=admin); requests are ignored then.
type ResetDelivery interface {
	DeliverReset(ctx context.Context, user db.User, url string) error
}

// EmailDelivery will send the link by mail (PASSWORD_RESET_DELIVERY=email). It is a stub:
// the configuration does not accept this value before it is implemented.
type EmailDelivery struct{}

// DeliverReset implements ResetDelivery.
func (EmailDelivery) DeliverReset(context.Context, db.User, string) error {
	return errors.New("sending e-mails is not implemented yet")
}
