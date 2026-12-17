package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/oapi-codegen/nullable"

	"roomies/internal/account"
	"roomies/internal/audit"
	"roomies/internal/auth"
	"roomies/internal/http/api"
	"roomies/internal/realtime"
	"roomies/internal/store"
	"roomies/internal/store/db"
)

// reauthenticate checks the password of a signed-in user before a sensitive change. Wrong
// ones count like failed logins, so that a stolen session does not help to guess it.
func (s *Server) reauthenticate(ctx context.Context, user db.User, password string) error {
	ok, err := s.tryPassword(ctx, user.Email, user, password)
	if err == nil && !ok {
		// Not 401: the session itself is still fine.
		return newProblem(http.StatusForbidden, "wrong_password")
	}
	return err
}

// checkPassword applies the password policy.
func checkPassword(password, email, displayName string) error {
	err := auth.CheckPassword(password, email, displayName)
	if violation := auth.PolicyError(""); errors.As(err, &violation) {
		return newProblem(http.StatusBadRequest, string(violation))
	}
	return err
}

// ChangePassword implements POST /me/password.
func (s *Server) ChangePassword(ctx context.Context, req api.ChangePasswordRequestObject) (api.ChangePasswordResponseObject, error) {
	sess, err := currentSession(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.reauthenticate(ctx, sess.user, req.Body.CurrentPassword); err != nil {
		return nil, err
	}
	if err := checkPassword(req.Body.NewPassword, sess.user.Email, sess.user.DisplayName); err != nil {
		return nil, err
	}
	hash := auth.HashPassword(req.Body.NewPassword)
	token, tokenHash := s.tokens.New()
	now := s.now()
	expires := now.Add(sessionLifetime)
	err = s.store.InTx(ctx, func(q *db.Queries) error {
		if err := q.UpdatePassword(ctx, db.UpdatePasswordParams{ID: sess.user.ID, PasswordHash: hash}); err != nil {
			return err
		}
		if _, err := q.DeleteOtherSessions(ctx, db.DeleteOtherSessionsParams{UserID: sess.user.ID, Keep: sess.id}); err != nil {
			return err
		}
		if err := q.DeleteResetTokens(ctx, sess.user.ID); err != nil {
			return err
		}
		if err := s.audit(ctx, q, audit.PasswordChanged, sess.user.ID, nil); err != nil {
			return err
		}
		return q.RenewSession(ctx, db.RenewSessionParams{ID: sess.id, TokenHash: tokenHash, ExpiresAt: expires, Now: now})
	})
	if err != nil {
		return nil, err
	}
	return api.ChangePassword200JSONResponse{SessionStartedJSONResponse: s.sessionStarted(sess.user, sess.kind, token, expires)}, nil
}

// ChangeEmail implements POST /me/email.
func (s *Server) ChangeEmail(ctx context.Context, req api.ChangeEmailRequestObject) (api.ChangeEmailResponseObject, error) {
	sess, err := currentSession(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.reauthenticate(ctx, sess.user, req.Body.CurrentPassword); err != nil {
		return nil, err
	}
	email, err := cleanEmail(req.Body.Email)
	if err != nil {
		return nil, err
	}
	var user db.User
	err = s.store.InTx(ctx, func(q *db.Queries) error {
		if user, err = q.UpdateEmail(ctx, db.UpdateEmailParams{ID: sess.user.ID, Email: email}); err != nil {
			return err
		}
		if err := s.audit(ctx, q, audit.EmailChanged, user.ID, nil); err != nil {
			return err
		}
		return q.DeleteResetTokens(ctx, user.ID) // sent to the old address
	})
	if store.IsUniqueViolation(err) {
		return nil, newProblem(http.StatusConflict, "email_taken")
	} else if err != nil {
		return nil, err
	}
	return api.ChangeEmail200JSONResponse(toUser(user)), nil
}

// DeleteAccount implements POST /me/delete.
func (s *Server) DeleteAccount(ctx context.Context, req api.DeleteAccountRequestObject) (api.DeleteAccountResponseObject, error) {
	sess, err := currentSession(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.reauthenticate(ctx, sess.user, req.Body.CurrentPassword); err != nil {
		return nil, err
	}
	var households []uuid.UUID
	err = s.store.InTx(ctx, func(q *db.Queries) error {
		if households, err = account.Delete(ctx, q, sess.user.ID, s.now()); err != nil {
			return err
		}
		return s.audit(ctx, q, audit.AccountDeleted, sess.user.ID, nil)
	})
	if errors.Is(err, account.ErrSoleAdmin) {
		return nil, newProblem(http.StatusConflict, "sole_admin")
	} else if err != nil {
		return nil, err
	}
	for _, hid := range households {
		s.hub.Publish(hid, realtime.MemberChanged, hid)
		s.hub.Publish(hid, realtime.PointsChanged, hid)
	}
	return api.DeleteAccount204Response{Headers: api.DeleteAccount204ResponseHeaders{SetCookie: s.cookie("", -1)}}, nil
}

// ListSessions implements GET /me/sessions.
func (s *Server) ListSessions(ctx context.Context, _ api.ListSessionsRequestObject) (api.ListSessionsResponseObject, error) {
	sess, err := currentSession(ctx)
	if err != nil {
		return nil, err
	}
	now := s.now()
	rows, err := s.store.ListSessions(ctx, db.ListSessionsParams{UserID: sess.user.ID, Now: now, IdleSince: now.Add(-SessionIdleTimeout), CurrentID: sess.id})
	if err != nil {
		return nil, err
	}
	res := make(api.ListSessions200JSONResponse, len(rows))
	for i, r := range rows {
		browser, platform, _ := strings.Cut(r.UserAgent, agentSeparator)
		res[i] = api.Device{
			Id: r.ID, Browser: browser, Platform: platform, CreatedAt: r.CreatedAt, LastUsedAt: r.LastUsedAt, Current: r.ID == sess.id,
		}
	}
	return res, nil
}

// RevokeSession implements DELETE /me/sessions/{sessionId}.
func (s *Server) RevokeSession(ctx context.Context, req api.RevokeSessionRequestObject) (api.RevokeSessionResponseObject, error) {
	sess, err := currentSession(ctx)
	if err != nil {
		return nil, err
	}
	n, err := s.store.DeleteSession(ctx, db.DeleteSessionParams{ID: req.SessionId, UserID: sess.user.ID})
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, errNotFound
	}
	return api.RevokeSession204Response{}, nil
}

// RevokeOtherSessions implements DELETE /me/sessions.
func (s *Server) RevokeOtherSessions(ctx context.Context, _ api.RevokeOtherSessionsRequestObject) (api.RevokeOtherSessionsResponseObject, error) {
	sess, err := currentSession(ctx)
	if err != nil {
		return nil, err
	}
	err = s.store.InTx(ctx, func(q *db.Queries) error {
		n, err := q.DeleteOtherSessions(ctx, db.DeleteOtherSessionsParams{UserID: sess.user.ID, Keep: sess.id})
		if err != nil {
			return err
		}
		return s.audit(ctx, q, audit.OtherSessionsRevoked, sess.user.ID, map[string]any{"count": n})
	})
	if err != nil {
		return nil, err
	}
	return api.RevokeOtherSessions204Response{}, nil
}

// ExportMyData implements GET /me/export.
func (s *Server) ExportMyData(ctx context.Context, _ api.ExportMyDataRequestObject) (api.ExportMyDataResponseObject, error) {
	sess, err := currentSession(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.store.ListUserMemberships(ctx, sess.user.ID)
	if err != nil {
		return nil, err
	}
	now := s.now()
	data := api.MyData{
		ExportedAt:  now,
		User:        api.ProfileData{Email: sess.user.Email, DisplayName: sess.user.DisplayName, CreatedAt: sess.user.CreatedAt},
		Memberships: make([]api.MembershipData, len(rows)),
	}
	for i, r := range rows {
		if data.Memberships[i], err = s.exportMembership(ctx, r); err != nil {
			return nil, err
		}
	}
	name := `attachment; filename="roomies-` + now.Format(time.DateOnly) + `.json"`
	return api.ExportMyData200JSONResponse{Body: data, Headers: api.ExportMyData200ResponseHeaders{ContentDisposition: &name}}, nil
}

func (s *Server) exportMembership(ctx context.Context, r db.ListUserMembershipsRow) (api.MembershipData, error) {
	m := r.Membership
	data := api.MembershipData{
		Household: r.Household.Name, Role: api.Role(m.Role), JoinedAt: date(m.JoinedAt), LeftAt: null(datePtr(m.LeftAt)),
		Character: nullable.NewNullNullable[api.CharacterConfig](), Completions: []api.CompletionData{}, Absences: []api.AbsenceData{},
		Points: []api.PointsData{}, Vouchers: []api.VoucherData{}, ShoppingItems: []api.ShoppingItemData{},
	}
	if r.Character != nil {
		var c api.CharacterConfig
		if err := json.Unmarshal(r.Character, &c); err != nil {
			return data, err
		}
		data.Character.Set(c)
	}
	completions, err := s.store.ExportCompletions(ctx, m.ID)
	if err != nil {
		return data, err
	}
	for _, c := range completions {
		data.Completions = append(data.Completions, api.CompletionData{
			Task: c.Title, CompletedAt: c.CompletedAt, PointsAwarded: int(c.PointsAwarded), Undone: c.Undone,
		})
	}
	absences, err := s.store.ExportAbsences(ctx, m.ID)
	if err != nil {
		return data, err
	}
	for _, a := range absences {
		data.Absences = append(data.Absences, api.AbsenceData{StartDate: date(a.StartDate), EndDate: null(datePtr(a.EndDate)), Note: a.Note})
	}
	points, err := s.store.ExportPoints(ctx, m.ID)
	if err != nil {
		return data, err
	}
	for _, p := range points {
		data.Points = append(data.Points, api.PointsData{Delta: int(p.Delta), Reason: p.Reason, Title: p.Title, CreatedAt: p.CreatedAt})
	}
	vouchers, err := s.store.ExportVouchers(ctx, m.ID)
	if err != nil {
		return data, err
	}
	for _, v := range vouchers {
		data.Vouchers = append(data.Vouchers, api.VoucherData{Title: v.Title, Cost: int(v.Cost), Status: v.Status, PurchasedAt: v.PurchasedAt})
	}
	items, err := s.store.ExportShoppingItems(ctx, m.ID)
	if err != nil {
		return data, err
	}
	for _, i := range items {
		data.ShoppingItems = append(data.ShoppingItems, api.ShoppingItemData{Name: i.Name, Quantity: null(i.Quantity), AddedAt: i.AddedAt})
	}
	return data, nil
}
