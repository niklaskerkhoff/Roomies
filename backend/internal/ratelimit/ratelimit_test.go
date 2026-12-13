package ratelimit

import (
	"errors"
	"net/netip"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"roomies/internal/auth"
	"roomies/internal/testdb"
)

type env struct {
	*Limiter
	t   *testing.T
	now time.Time
}

func newEnv(t *testing.T) *env {
	t.Parallel()
	e := &env{t: t, now: time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC)}
	e.Limiter = New(testdb.New(t), auth.NewTokens("test"), func() time.Time { return e.now })
	return e
}

// wait returns the waiting time of a refused attempt, 0 if it was allowed.
func (e *env) wait(err error) time.Duration {
	e.t.Helper()
	if exceeded := (*Exceeded)(nil); errors.As(err, &exceeded) {
		return exceeded.RetryAfter
	} else if err != nil {
		e.t.Fatal(err)
	}
	return 0
}

func (e *env) password(email string) time.Duration {
	e.t.Helper()
	_, err := e.TryPassword(e.t.Context(), email)
	return e.wait(err)
}

func TestHit(t *testing.T) {
	e := newEnv(t)
	limit := Limit{"test", 3, 10 * time.Minute}
	hit := func(key string) time.Duration { return e.wait(e.Hit(t.Context(), limit, key)) }
	for i := range 3 {
		if hit("a") != 0 {
			t.Fatalf("attempt %d was refused", i+1)
		}
		e.now = e.now.Add(time.Minute)
	}
	if got := hit("a"); got != 7*time.Minute {
		t.Errorf("wait = %v, want the rest of the window", got)
	}
	if hit("b") != 0 {
		t.Error("keys must not influence each other")
	}
	e.now = e.now.Add(7 * time.Minute)
	if hit("a") != 0 {
		t.Error("the window is over")
	}
}

func TestForgive(t *testing.T) {
	e := newEnv(t)
	limit := Limit{"test", 1, time.Minute}
	for range 5 {
		if e.wait(e.Hit(t.Context(), limit, "a")) != 0 {
			t.Fatal("forgiven attempts must not count")
		}
		if err := e.Forgive(t.Context(), limit, "a"); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAccountLock(t *testing.T) {
	e := newEnv(t)
	for range 5 {
		if e.password("a") != 0 {
			t.Fatal("five attempts are allowed")
		}
	}
	// Every further failure doubles the lock.
	for _, want := range []time.Duration{1, 2, 4, 8, 15, 15} {
		want *= time.Minute
		if got := e.password("a"); got != want {
			t.Fatalf("locked for %v, want %v", got, want)
		}
		e.now = e.now.Add(want)
		if got := e.password("a"); got != 0 {
			t.Fatalf("still locked for %v", got)
		}
	}
	if e.password("b") != 0 {
		t.Error("other accounts must not be locked")
	}
	if err := e.PasswordOK(t.Context(), "a"); err != nil {
		t.Fatal(err)
	}
	for range 5 {
		if e.password("a") != 0 {
			t.Fatal("a success must reset the counter")
		}
	}
}

func TestAccountFailuresExpire(t *testing.T) {
	e := newEnv(t)
	for range 4 {
		e.password("a")
	}
	e.now = e.now.Add(accountWindow)
	for range 5 {
		if e.password("a") != 0 {
			t.Fatal("old failures must not count")
		}
	}
	if e.password("a") == 0 {
		t.Error("expected a lock")
	}
}

func TestParallelAttempts(t *testing.T) {
	e := newEnv(t)
	var allowed atomic.Int32
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if _, err := e.TryPassword(t.Context(), "a"); err == nil {
				allowed.Add(1)
			}
		})
	}
	wg.Wait()
	if n := allowed.Load(); n != accountFailures {
		t.Errorf("%d parallel attempts were allowed, want %d", n, accountFailures)
	}
}

func TestIPKey(t *testing.T) {
	for in, want := range map[string]string{
		"192.0.2.1":              "192.0.2.1",
		"::ffff:192.0.2.1":       "192.0.2.1",
		"2001:db8:1:2:3:4:5:6":   "2001:db8:1:2::/64",
		"2001:db8:1:2:ffff::1%e": "2001:db8:1:2::/64",
	} {
		if got := IPKey(netip.MustParseAddr(in)); got != want {
			t.Errorf("IPKey(%s) = %s, want %s", in, got, want)
		}
	}
}
