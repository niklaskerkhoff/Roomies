package httpapi

import (
	"context"
	"net/http"
	"net/mail"
	"time"

	"github.com/google/uuid"

	"roomies/internal/account"
	"roomies/internal/audit"
	"roomies/internal/auth"
	"roomies/internal/config"
	"roomies/internal/http/api"
	"roomies/internal/ratelimit"
	"roomies/internal/realtime"
	"roomies/internal/store"
	"roomies/internal/store/db"
)

// Register implements POST /auth/register.
func (s *Server) Register(ctx context.Context, req api.RegisterRequestObject) (api.RegisterResponseObject, error) {
	email, err := cleanEmail(req.Body.Email)
	if err != nil {
		return nil, err
	}
	name, err := cleanText("displayName", req.Body.DisplayName, 40)
	if err != nil {
		return nil, err
	}
	if err := checkPassword(req.Body.Password, email, name); err != nil {
		return nil, err
	}
	if err := s.limitIP(ctx, ratelimit.Registrations); err != nil {
		return nil, err
	}
	hash := auth.HashPassword(req.Body.Password)
	var res api.SessionStartedJSONResponse
	err = s.store.InTx(ctx, func(q *db.Queries) error {
		if err := s.mayRegister(ctx, q, or(req.Body.InviteToken, "")); err != nil {
			return err
		}
		user, err := q.CreateUser(ctx, db.CreateUserParams{ID: store.NewID(), Email: email, PasswordHash: hash, DisplayName: name})
		if err != nil {
			return err
		}
		if err := s.audit(ctx, q, audit.Registered, user.ID, nil); err != nil {
			return err
		}
		res, err = s.startSession(ctx, q, user, req.Body.Transport)
		return err
	})
	if store.IsUniqueViolation(err) {
		return nil, newProblem(http.StatusConflict, "email_taken")
	} else if err != nil {
		return nil, err
	}
	return api.Register201JSONResponse{SessionStartedJSONResponse: res}, nil
}

// mayRegister checks the registration mode. With `invite`, new users need a valid invite
// link, except for the first one of the instance.
func (s *Server) mayRegister(ctx context.Context, q *db.Queries, inviteToken string) error {
	if s.cfg.RegistrationMode != config.RegistrationInvite {
		return nil
	}
	if inviteToken != "" {
		_, err := q.GetValidInvite(ctx, db.GetValidInviteParams{TokenHash: s.tokens.Hash(inviteToken), Now: s.now()})
		if store.IsNotFound(err) {
			return errInviteInvalid
		}
		return err
	}
	if err := q.LockRegistration(ctx); err != nil {
		return err
	}
	hasUsers, err := q.HasUsers(ctx)
	if err == nil && hasUsers {
		return newProblem(http.StatusForbidden, "registration_closed")
	}
	return err
}

// Login implements POST /auth/login. Answers and timing are the same for unknown addresses.
func (s *Server) Login(ctx context.Context, req api.LoginRequestObject) (api.LoginResponseObject, error) {
	if err := s.limitIP(ctx, ratelimit.FailedLoginsPerIP); err != nil {
		return nil, err
	}
	email := account.NormalizeEmail(req.Body.Email)
	user, err := s.store.GetUserByEmail(ctx, email)
	if err != nil && !store.IsNotFound(err) {
		return nil, err
	}
	ok, err := s.tryPassword(ctx, email, user, req.Body.Password)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, newProblem(http.StatusUnauthorized, "invalid_credentials")
	}
	if err := s.limiter.Forgive(ctx, ratelimit.FailedLoginsPerIP, ratelimit.IPKey(client(ctx).ip)); err != nil {
		return nil, err
	}
	var res api.SessionStartedJSONResponse
	err = s.store.InTx(ctx, func(q *db.Queries) error {
		if err := s.audit(ctx, q, audit.LoginSucceeded, user.ID, nil); err != nil {
			return err
		}
		res, err = s.startSession(ctx, q, user, req.Body.Transport)
		return err
	})
	if err != nil {
		return nil, err
	}
	return api.Login200JSONResponse{SessionStartedJSONResponse: res}, nil
}

// tryPassword checks a password and locks the account after too many wrong ones. The zero
// user stands for an unknown address.
func (s *Server) tryPassword(ctx context.Context, email string, user db.User, password string) (bool, error) {
	locks, err := s.limiter.TryPassword(ctx, email)
	if err != nil {
		return false, rateLimited(err)
	}
	if user.ID == uuid.Nil {
		auth.VerifyNothing(password)
	} else if ok, err := auth.VerifyPassword(user.PasswordHash, password); err != nil {
		return false, err
	} else if ok {
		return true, s.limiter.PasswordOK(ctx, email)
	}
	if err := s.audit(ctx, s.store.Queries, audit.LoginFailed, user.ID, nil); err != nil || !locks {
		return false, err
	}
	return false, s.audit(ctx, s.store.Queries, audit.AccountLocked, user.ID, nil)
}

// Logout implements POST /auth/logout.
func (s *Server) Logout(ctx context.Context, _ api.LogoutRequestObject) (api.LogoutResponseObject, error) {
	sess, err := currentSession(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := s.store.DeleteSession(ctx, db.DeleteSessionParams{ID: sess.id, UserID: sess.user.ID}); err != nil {
		return nil, err
	}
	return api.Logout204Response{Headers: api.Logout204ResponseHeaders{SetCookie: s.cookie("", -1)}}, nil
}

// GetMe implements GET /me.
func (s *Server) GetMe(ctx context.Context, _ api.GetMeRequestObject) (api.GetMeResponseObject, error) {
	sess, err := currentSession(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.store.ListUserHouseholds(ctx, db.ListUserHouseholdsParams{UserID: sess.user.ID, Now: s.now()})
	if err != nil {
		return nil, err
	}
	me := api.GetMe200JSONResponse{User: toUser(sess.user), Households: make([]api.MyHousehold, len(rows))}
	for i, r := range rows {
		me.Households[i] = api.MyHousehold{
			Id: r.ID, Name: r.Name, MembershipId: r.MembershipID, Role: api.Role(r.Role), HasCharacter: r.HasCharacter,
		}
	}
	return me, nil
}

// UpdateMe implements PATCH /me.
func (s *Server) UpdateMe(ctx context.Context, req api.UpdateMeRequestObject) (api.UpdateMeResponseObject, error) {
	sess, err := currentSession(ctx)
	if err != nil {
		return nil, err
	}
	name, err := cleanText("displayName", req.Body.DisplayName, 40)
	if err != nil {
		return nil, err
	}
	user, err := s.store.UpdateUserName(ctx, db.UpdateUserNameParams{ID: sess.user.ID, DisplayName: name})
	if err != nil {
		return nil, err
	}
	households, err := s.store.ListUserHouseholds(ctx, db.ListUserHouseholdsParams{UserID: user.ID, Now: s.now()})
	if err != nil {
		return nil, err
	}
	for _, h := range households {
		s.hub.Publish(h.ID, realtime.MemberChanged, h.MembershipID)
	}
	return api.UpdateMe200JSONResponse(toUser(user)), nil
}

// startSession signs the user in on the device of the current request.
func (s *Server) startSession(ctx context.Context, q *db.Queries, user db.User, transport *api.Transport) (api.SessionStartedJSONResponse, error) {
	kind := or(transport, api.Cookie)
	if !kind.Valid() {
		return api.SessionStartedJSONResponse{}, invalid("unknown transport")
	}
	now := s.now()
	token, hash := s.tokens.New()
	expires := now.Add(sessionLifetime)
	err := q.CreateSession(ctx, db.CreateSessionParams{
		ID: store.NewID(), UserID: user.ID, TokenHash: hash, Kind: string(kind), ExpiresAt: expires, UserAgent: client(ctx).userAgent, Now: now,
	})
	return s.sessionStarted(user, kind, token, expires), err
}

// sessionStarted hands a new session token to the client.
func (s *Server) sessionStarted(user db.User, kind api.Transport, token string, expires time.Time) api.SessionStartedJSONResponse {
	res := api.SessionStartedJSONResponse{Body: api.Session{User: toUser(user), Token: null[string](nil), ExpiresAt: expires}}
	if kind == api.Bearer {
		res.Body.Token = null(&token)
	} else {
		res.Headers.SetCookie = s.cookie(token, int(sessionLifetime.Seconds()))
	}
	return res
}

func (s *Server) cookieName() string {
	if s.cfg.SecureCookies() {
		return secureCookiePrefix + sessionCookie
	}
	return sessionCookie
}

func (s *Server) cookie(token string, maxAge int) *string {
	c := (&http.Cookie{
		Name: s.cookieName(), Value: token, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: s.cfg.SecureCookies(), SameSite: http.SameSiteLaxMode,
	}).String()
	return &c
}

func cleanEmail(email string) (string, error) {
	email = account.NormalizeEmail(email)
	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email || len(email) > 254 {
		return "", newProblem(http.StatusBadRequest, "invalid_email")
	}
	return email, nil
}

func toUser(u db.User) api.User {
	return api.User{Id: u.ID, Email: u.Email, DisplayName: u.DisplayName}
}
