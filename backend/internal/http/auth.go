package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"roomies/internal/auth"
	"roomies/internal/http/api"
	"roomies/internal/realtime"
	"roomies/internal/store"
	"roomies/internal/store/db"
)

const sessionLifetime = 90 * 24 * time.Hour

// Register implements POST /auth/register.
func (s *Server) Register(ctx context.Context, req api.RegisterRequestObject) (api.RegisterResponseObject, error) {
	email := normalizeEmail(req.Body.Email)
	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email || len(email) > 254 {
		return nil, newProblem(http.StatusBadRequest, "invalid_email")
	}
	if n := utf8.RuneCountInString(req.Body.Password); n < 10 || n > 200 {
		return nil, newProblem(http.StatusBadRequest, "invalid_password")
	}
	name, err := cleanText("displayName", req.Body.DisplayName, 40)
	if err != nil {
		return nil, err
	}
	user, err := s.store.CreateUser(ctx, db.CreateUserParams{
		ID: store.NewID(), Email: email, PasswordHash: auth.HashPassword(req.Body.Password), DisplayName: name,
	})
	if store.IsUniqueViolation(err) {
		return nil, newProblem(http.StatusConflict, "email_taken")
	} else if err != nil {
		return nil, err
	}
	res, err := s.startSession(ctx, user, req.Body.Transport)
	if err != nil {
		return nil, err
	}
	return api.Register201JSONResponse{SessionStartedJSONResponse: res}, nil
}

// Login implements POST /auth/login.
func (s *Server) Login(ctx context.Context, req api.LoginRequestObject) (api.LoginResponseObject, error) {
	wrong := newProblem(http.StatusUnauthorized, "invalid_credentials")
	user, err := s.store.GetUserByEmail(ctx, normalizeEmail(req.Body.Email))
	if store.IsNotFound(err) {
		auth.VerifyNothing(req.Body.Password)
		return nil, wrong
	} else if err != nil {
		return nil, err
	}
	if ok, err := auth.VerifyPassword(user.PasswordHash, req.Body.Password); err != nil {
		return nil, err
	} else if !ok {
		return nil, wrong
	}
	res, err := s.startSession(ctx, user, req.Body.Transport)
	if err != nil {
		return nil, err
	}
	return api.Login200JSONResponse{SessionStartedJSONResponse: res}, nil
}

// Logout implements POST /auth/logout.
func (s *Server) Logout(ctx context.Context, _ api.LogoutRequestObject) (api.LogoutResponseObject, error) {
	sess, err := currentSession(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.store.DeleteSession(ctx, sess.id); err != nil {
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

func (s *Server) startSession(ctx context.Context, user db.User, transport *api.Transport) (api.SessionStartedJSONResponse, error) {
	kind := or(transport, api.Cookie)
	if !kind.Valid() {
		return api.SessionStartedJSONResponse{}, invalid("unknown transport")
	}
	now := s.now()
	if err := s.store.DeleteExpiredSessions(ctx, now); err != nil {
		slog.WarnContext(ctx, "delete expired sessions", "err", err)
	}
	token, hash := s.tokens.New()
	expires := now.Add(sessionLifetime)
	if err := s.store.CreateSession(ctx, db.CreateSessionParams{
		ID: store.NewID(), UserID: user.ID, TokenHash: hash, Kind: string(kind), ExpiresAt: expires,
	}); err != nil {
		return api.SessionStartedJSONResponse{}, err
	}
	res := api.SessionStartedJSONResponse{Body: api.Session{User: toUser(user), Token: null[string](nil), ExpiresAt: expires}}
	if kind == api.Bearer {
		res.Body.Token = null(&token)
	} else {
		res.Headers.SetCookie = s.cookie(token, int(sessionLifetime.Seconds()))
	}
	return res, nil
}

func (s *Server) cookie(token string, maxAge int) *string {
	c := (&http.Cookie{
		Name: sessionCookie, Value: token, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: s.cfg.SecureCookies(), SameSite: http.SameSiteLaxMode,
	}).String()
	return &c
}

func normalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

func toUser(u db.User) api.User {
	return api.User{Id: u.ID, Email: u.Email, DisplayName: u.DisplayName}
}
