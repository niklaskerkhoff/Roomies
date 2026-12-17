// Package ratelimit slows down guessing and flooding. The counters are stored in Postgres,
// so they survive restarts.
package ratelimit

import (
	"context"
	"encoding/hex"
	"fmt"
	"net/netip"
	"time"

	"roomies/internal/auth"
	"roomies/internal/store"
	"roomies/internal/store/db"
)

// Limit is a maximum number of attempts within a window that starts with the first one.
type Limit struct {
	name   string
	max    int32
	window time.Duration
}

// All limits of the application.
var (
	FailedLoginsPerIP = Limit{"login", 20, 15 * time.Minute}
	Registrations     = Limit{"register", 5, time.Hour}
	ResetRequests     = Limit{"reset-request", 10, 15 * time.Minute}
	ResetPage         = Limit{"reset", 10, 15 * time.Minute}
	InviteLookups     = Limit{"invite", 10, 15 * time.Minute}
	InviteAccepts     = Limit{"invite-accept", 10, 15 * time.Minute}
	APIRequests       = Limit{"api", 300, time.Minute}
)

// Wrong passwords per account: the first lock lasts one minute, each further failure
// doubles it.
const (
	accountFailures = 5
	accountWindow   = 15 * time.Minute
	firstLock       = time.Minute
	maxLock         = 15 * time.Minute
)

// Exceeded is the error for a refused attempt.
type Exceeded struct{ RetryAfter time.Duration }

func (e *Exceeded) Error() string {
	return fmt.Sprintf("too many attempts, retry after %s", e.RetryAfter)
}

// Limiter counts attempts.
type Limiter struct {
	store  *store.Store
	tokens auth.Tokens
	now    func() time.Time
}

// New returns a Limiter. Account names are only stored as keyed hashes.
func New(st *store.Store, tokens auth.Tokens, now func() time.Time) *Limiter {
	return &Limiter{store: st, tokens: tokens, now: now}
}

// Hit counts an attempt and returns *Exceeded if there were too many.
func (l *Limiter) Hit(ctx context.Context, limit Limit, key string) error {
	now := l.now()
	row, err := l.store.CountAttempt(ctx, db.CountAttemptParams{Key: limit.key(key), WindowEnd: now.Add(limit.window), Now: now})
	if err != nil {
		return fmt.Errorf("count attempt: %w", err)
	}
	if row.Count > limit.max {
		return &Exceeded{RetryAfter: row.ExpiresAt.Sub(now)}
	}
	return nil
}

// Forgive takes back one attempt, for limits that only count failures.
func (l *Limiter) Forgive(ctx context.Context, limit Limit, key string) error {
	return l.store.UncountAttempt(ctx, limit.key(key))
}

func (l Limit) key(key string) string { return l.name + ":" + key }

// TryPassword must be called before a password is checked. It counts the attempt as a
// failure, so that parallel attempts cannot slip through; call PasswordOK if the password was
// right. It returns *Exceeded while the account is locked, and whether this attempt locks
// the account unless it succeeds. Unknown accounts are treated like existing ones.
func (l *Limiter) TryPassword(ctx context.Context, email string) (locks bool, err error) {
	key, now := l.accountKey(email), l.now()
	err = l.store.InTx(ctx, func(q *db.Queries) error {
		if err := q.AddRateLimit(ctx, db.AddRateLimitParams{Key: key, ExpiresAt: now.Add(accountWindow)}); err != nil {
			return err
		}
		row, err := q.LockRateLimit(ctx, key)
		if err != nil {
			return err
		}
		if row.LockedUntil != nil && row.LockedUntil.After(now) {
			return &Exceeded{RetryAfter: row.LockedUntil.Sub(now)}
		}
		if !row.ExpiresAt.After(now) {
			row.Count, row.ExpiresAt = 0, now.Add(accountWindow)
		}
		row.Count++
		row.LockedUntil = nil
		if d := lockDuration(row.Count); d > 0 {
			until := now.Add(d)
			locks, row.LockedUntil, row.ExpiresAt = true, &until, until.Add(accountWindow)
		}
		return q.UpdateRateLimit(ctx, db.UpdateRateLimitParams(row))
	})
	return locks, err
}

// PasswordOK forgets the failures of an account.
func (l *Limiter) PasswordOK(ctx context.Context, email string) error {
	return l.store.DeleteRateLimit(ctx, l.accountKey(email))
}

func (l *Limiter) accountKey(email string) string {
	return "account:" + hex.EncodeToString(l.tokens.Hash("account:"+email))
}

// lockDuration returns how long an account is locked after the given number of failures.
func lockDuration(failures int32) time.Duration {
	if failures < accountFailures {
		return 0
	}
	d := firstLock
	for range failures - accountFailures {
		if d *= 2; d >= maxLock {
			return maxLock
		}
	}
	return d
}

// IPKey returns the key for a client address. An IPv6 client usually has a whole /64
// network at its disposal, so that counts as one.
func IPKey(ip netip.Addr) string {
	if ip = ip.Unmap(); ip.Is6() {
		return netip.PrefixFrom(ip.WithZone(""), 64).Masked().String()
	}
	return ip.String() // "invalid IP" for all unknown ones
}
