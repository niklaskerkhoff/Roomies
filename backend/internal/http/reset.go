package httpapi

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"roomies/internal/account"
	"roomies/internal/audit"
	"roomies/internal/auth"
	"roomies/internal/config"
	"roomies/internal/http/api"
	"roomies/internal/ratelimit"
	"roomies/internal/store"
	"roomies/internal/store/db"
)

const resetDeliveryTimeout = time.Minute

var errResetInvalid = newProblem(http.StatusNotFound, "reset_invalid")

// GetConfig implements GET /config.
func (s *Server) GetConfig(ctx context.Context, _ api.GetConfigRequestObject) (api.GetConfigResponseObject, error) {
	res := api.GetConfig200JSONResponse{RegistrationMode: api.PublicConfigRegistrationModeOpen, PasswordReset: api.PublicConfigPasswordResetAdmin}
	if s.reset != nil {
		res.PasswordReset = api.PublicConfigPasswordResetEmail
	}
	if s.cfg.RegistrationMode == config.RegistrationInvite {
		hasUsers, err := s.store.HasUsers(ctx)
		if err != nil {
			return nil, err
		}
		if hasUsers {
			res.RegistrationMode = api.PublicConfigRegistrationModeInvite
		}
	}
	return res, nil
}

// RequestPasswordReset implements POST /auth/password-reset/request. Neither the response
// nor its timing reveal whether the address is known.
func (s *Server) RequestPasswordReset(ctx context.Context, req api.RequestPasswordResetRequestObject) (api.RequestPasswordResetResponseObject, error) {
	if err := s.limitIP(ctx, ratelimit.ResetRequests); err != nil {
		return nil, err
	}
	user, err := s.store.GetUserByEmail(ctx, account.NormalizeEmail(req.Body.Email))
	known := err == nil
	if !known && !store.IsNotFound(err) {
		return nil, err
	}
	if err := s.audit(ctx, s.store.Queries, audit.PasswordResetRequested, user.ID, nil); err != nil {
		return nil, err
	}
	if known && s.reset != nil {
		go func() {
			ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), resetDeliveryTimeout)
			defer cancel()
			if err := s.deliverReset(ctx, user); err != nil {
				slog.ErrorContext(ctx, "delivering a password reset failed", "err", err)
			}
		}()
	}
	return api.RequestPasswordReset202Response{}, nil
}

func (s *Server) deliverReset(ctx context.Context, user db.User) error {
	var token string
	err := s.store.InTx(ctx, func(q *db.Queries) (err error) {
		token, err = account.NewResetToken(ctx, q, s.tokens, user.ID, s.now(), account.ResetLinkLifetime)
		return err
	})
	if err != nil {
		return fmt.Errorf("create token: %w", err)
	}
	return s.reset.DeliverReset(ctx, user, account.ResetURL(s.cfg.BaseURL, token))
}

// CheckPasswordReset implements GET /auth/password-reset/{token}.
func (s *Server) CheckPasswordReset(ctx context.Context, req api.CheckPasswordResetRequestObject) (api.CheckPasswordResetResponseObject, error) {
	if err := s.limitIP(ctx, ratelimit.ResetPage); err != nil {
		return nil, err
	}
	valid, err := s.store.HasValidResetToken(ctx, db.HasValidResetTokenParams{TokenHash: s.tokens.Hash(req.Token), Now: s.now()})
	if err != nil {
		return nil, err
	}
	if !valid {
		return nil, errResetInvalid
	}
	return api.CheckPasswordReset204Response{}, nil
}

// ResetPassword implements POST /auth/password-reset/{token}.
func (s *Server) ResetPassword(ctx context.Context, req api.ResetPasswordRequestObject) (api.ResetPasswordResponseObject, error) {
	if err := s.limitIP(ctx, ratelimit.ResetPage); err != nil {
		return nil, err
	}
	var user db.User
	var res api.SessionStartedJSONResponse
	err := s.store.InTx(ctx, func(q *db.Queries) error {
		row, err := q.LockValidResetToken(ctx, db.LockValidResetTokenParams{TokenHash: s.tokens.Hash(req.Token), Now: s.now()})
		if store.IsNotFound(err) {
			return errResetInvalid
		} else if err != nil {
			return err
		}
		user = row.User
		if err := checkPassword(req.Body.Password, user.Email, user.DisplayName); err != nil {
			return err // the link stays usable
		}
		if err := q.UseResetToken(ctx, db.UseResetTokenParams{ID: row.PasswordResetToken.ID, Now: s.now()}); err != nil {
			return err
		}
		if err := q.UpdatePassword(ctx, db.UpdatePasswordParams{ID: user.ID, PasswordHash: auth.HashPassword(req.Body.Password)}); err != nil {
			return err
		}
		if _, err := q.DeleteUserSessions(ctx, user.ID); err != nil {
			return err
		}
		if err := s.audit(ctx, q, audit.PasswordResetUsed, user.ID, nil); err != nil {
			return err
		}
		res, err = s.startSession(ctx, q, user, req.Body.Transport)
		return err
	})
	if err != nil {
		return nil, err
	}
	// Whoever was locked out because of a forgotten password can sign in again.
	if err := s.limiter.PasswordOK(ctx, user.Email); err != nil {
		return nil, err
	}
	return api.ResetPassword200JSONResponse{SessionStartedJSONResponse: res}, nil
}
