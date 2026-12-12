// Package maintenance deletes data that is no longer needed.
package maintenance

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"roomies/internal/audit"
	"roomies/internal/store"
	"roomies/internal/store/db"
)

const interval = time.Hour

// Run cleans up once at the start and then regularly until ctx is done. idleTimeout is the
// time after which an unused session ends.
func Run(ctx context.Context, st *store.Store, idleTimeout time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err := CleanUp(ctx, st, idleTimeout, time.Now()); err != nil && ctx.Err() == nil {
			slog.Error("cleaning up failed", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// CleanUp deletes everything that has expired.
func CleanUp(ctx context.Context, st *store.Store, idleTimeout time.Duration, now time.Time) error {
	return errors.Join(
		st.DeleteExpiredSessions(ctx, db.DeleteExpiredSessionsParams{Now: now, IdleSince: now.Add(-idleTimeout)}),
		st.DeleteExpiredResetTokens(ctx, now),
		st.DeleteExpiredRateLimits(ctx, now),
		st.DeleteOldAuditEntries(ctx, now.Add(-audit.Retention)),
	)
}
