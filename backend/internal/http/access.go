package httpapi

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"roomies/internal/http/api"
	"roomies/internal/schedule"
	"roomies/internal/store"
	"roomies/internal/store/db"
)

const (
	sessionCookie = "roomies_session"
	// Browsers accept this prefix only together with Secure, Path=/ and no Domain, so that
	// neither subdomains nor plain http can overwrite the cookie.
	secureCookiePrefix = "__Host-"

	sessionLifetime = 90 * 24 * time.Hour
	// SessionIdleTimeout is the time after which an unused session ends.
	SessionIdleTimeout = 30 * 24 * time.Hour
	// The time of the last use is not written on every request.
	sessionTouchInterval = 5 * time.Minute
)

type session struct {
	id   uuid.UUID
	kind api.Transport
	user db.User
}

type sessionKey struct{}

// currentSession returns the session placed in ctx by the authenticate middleware.
func currentSession(ctx context.Context) (session, error) {
	s, ok := ctx.Value(sessionKey{}).(session)
	if !ok {
		return session{}, errUnauthenticated
	}
	return s, nil
}

// isPublic lists the API routes that work without a session. Everything else is denied.
func isPublic(r *http.Request) bool {
	switch {
	case !strings.HasPrefix(r.URL.Path, "/api/"):
		return true
	case strings.HasPrefix(r.URL.Path, "/api/v1/auth/password-reset/"):
		return true
	case r.Method == http.MethodPost:
		return r.URL.Path == "/api/v1/auth/login" || r.URL.Path == "/api/v1/auth/register"
	case r.Method == http.MethodGet:
		return r.URL.Path == "/api/v1/config" || strings.HasPrefix(r.URL.Path, "/api/v1/invites/")
	}
	return false
}

// authenticate resolves the session from the bearer token or the cookie.
func (s *Server) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}
		kind, token := "", ""
		if t, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok {
			kind, token = "bearer", t
		} else if c, err := r.Cookie(s.cookieName()); err == nil {
			kind, token = "cookie", c.Value
		}
		if token != "" {
			now := s.now()
			row, err := s.store.GetSession(r.Context(), db.GetSessionParams{
				TokenHash: s.tokens.Hash(token), Kind: kind, Now: now, IdleSince: now.Add(-SessionIdleTimeout),
			})
			switch {
			case err == nil:
				if now.Sub(row.Session.LastUsedAt) >= sessionTouchInterval {
					if err := s.store.TouchSession(r.Context(), db.TouchSessionParams{
						ID: row.Session.ID, UserAgent: client(r.Context()).userAgent, Now: now,
					}); err != nil {
						slog.WarnContext(r.Context(), "update last use of session", "err", err)
					}
				}
				ctx := context.WithValue(r.Context(), sessionKey{}, session{id: row.Session.ID, kind: api.Transport(kind), user: row.User})
				if err := s.limitRequest(ctx); err != nil {
					handleError(w, r, err)
					return
				}
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			case !store.IsNotFound(err):
				handleError(w, r, fmt.Errorf("load session: %w", err))
				return
			}
		}
		if err := s.limitRequest(r.Context()); err != nil {
			handleError(w, r, err)
			return
		}
		if !isPublic(r) {
			writeProblem(w, errUnauthenticated)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// csrf rejects cross-origin, state-changing browser requests. Bearer tokens are never
// sent by the browser on its own, so those requests are exempt.
func (s *Server) csrf(next http.Handler) http.Handler {
	protection := http.NewCrossOriginProtection()
	if err := protection.AddTrustedOrigin(s.cfg.BaseURL.Scheme + "://" + s.cfg.BaseURL.Host); err != nil {
		panic(err) // the base URL is validated by the config package
	}
	protection.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeProblem(w, newProblem(http.StatusForbidden, "cross_origin"))
	}))
	protected := protection.Handler(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
			next.ServeHTTP(w, r)
			return
		}
		protected.ServeHTTP(w, r)
	})
}

// access is the verified relation of the current user to a household.
type access struct {
	user      db.User
	member    db.Membership
	household db.Household
	loc       *time.Location
	now       time.Time
	today     schedule.Day
}

func (a access) admin() bool { return a.member.Role == "admin" }

// access checks that the current user is an active member of the household. Every
// household-scoped handler must call it (or adminAccess) first.
func (s *Server) access(ctx context.Context, householdID uuid.UUID) (access, error) {
	sess, err := currentSession(ctx)
	if err != nil {
		return access{}, err
	}
	return s.accessFor(ctx, sess.user, householdID)
}

func (s *Server) accessFor(ctx context.Context, user db.User, householdID uuid.UUID) (access, error) {
	h, err := s.store.GetHousehold(ctx, householdID)
	if store.IsNotFound(err) {
		return access{}, errForbidden // do not reveal which households exist
	} else if err != nil {
		return access{}, err
	}
	loc, err := time.LoadLocation(h.Timezone)
	if err != nil {
		return access{}, err
	}
	now := s.now()
	today := schedule.DayOf(now, loc)
	m, err := s.store.GetActiveMembership(ctx, db.GetActiveMembershipParams{
		HouseholdID: householdID, UserID: user.ID, Today: today.Time(),
	})
	if store.IsNotFound(err) {
		return access{}, errForbidden
	} else if err != nil {
		return access{}, err
	}
	return access{user: user, member: m, household: h, loc: loc, now: now, today: today}, nil
}

func (s *Server) adminAccess(ctx context.Context, householdID uuid.UUID) (access, error) {
	a, err := s.access(ctx, householdID)
	if err == nil && !a.admin() {
		return access{}, errForbidden
	}
	return a, err
}
