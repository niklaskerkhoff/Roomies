package httpapi

import (
	"context"
	"encoding/json"

	"roomies/internal/http/api"
	"roomies/internal/notify"
	"roomies/internal/store"
	"roomies/internal/store/db"
)

// GetPushConfig implements GET /push/config.
func (s *Server) GetPushConfig(context.Context, api.GetPushConfigRequestObject) (api.GetPushConfigResponseObject, error) {
	res := api.GetPushConfig200JSONResponse{PublicKey: null[string](nil)}
	if s.cfg.VAPIDPublicKey != "" {
		res.PublicKey.Set(s.cfg.VAPIDPublicKey)
	}
	return res, nil
}

// SubscribePush implements POST /push/subscriptions.
func (s *Server) SubscribePush(ctx context.Context, req api.SubscribePushRequestObject) (api.SubscribePushResponseObject, error) {
	sess, err := currentSession(ctx)
	if err != nil {
		return nil, err
	}
	b := req.Body
	if !b.Kind.Valid() {
		return nil, invalid("unknown kind")
	}
	sub := notify.Subscription{Endpoint: b.Endpoint, P256dh: b.Keys.P256dh, Auth: b.Keys.Auth}
	if err := sub.Validate(); err != nil {
		return nil, invalid(err.Error())
	}
	payload, err := json.Marshal(sub)
	if err != nil {
		return nil, err
	}
	err = s.store.UpsertPushSubscription(ctx, db.UpsertPushSubscriptionParams{
		ID: store.NewID(), UserID: sess.user.ID, SessionID: sess.id, Kind: notify.KindWebPush, Endpoint: sub.Endpoint, Payload: payload,
	})
	return api.SubscribePush204Response{}, err
}

// UnsubscribePush implements DELETE /push/subscriptions.
func (s *Server) UnsubscribePush(ctx context.Context, req api.UnsubscribePushRequestObject) (api.UnsubscribePushResponseObject, error) {
	sess, err := currentSession(ctx)
	if err != nil {
		return nil, err
	}
	err = s.store.DeletePushSubscription(ctx, db.DeletePushSubscriptionParams{Endpoint: req.Body.Endpoint, UserID: sess.user.ID})
	return api.UnsubscribePush204Response{}, err
}

// GetNotificationPreferences implements GET /push/preferences.
func (s *Server) GetNotificationPreferences(ctx context.Context, _ api.GetNotificationPreferencesRequestObject) (api.GetNotificationPreferencesResponseObject, error) {
	sess, err := currentSession(ctx)
	if err != nil {
		return nil, err
	}
	p, err := notificationPreferences(ctx, s.store.Queries, sess)
	return api.GetNotificationPreferences200JSONResponse(p), err
}

// SetNotificationPreferences implements PUT /push/preferences.
func (s *Server) SetNotificationPreferences(ctx context.Context, req api.SetNotificationPreferencesRequestObject) (api.SetNotificationPreferencesResponseObject, error) {
	sess, err := currentSession(ctx)
	if err != nil {
		return nil, err
	}
	var p api.NotificationPreferences
	err = s.store.InTx(ctx, func(q *db.Queries) error {
		if err := q.ClearDisabledNotifications(ctx, sess.user.ID); err != nil {
			return err
		}
		for _, t := range req.Body.Disabled {
			if !t.Valid() {
				return invalid("unknown notification type")
			}
			if err := q.DisableNotification(ctx, db.DisableNotificationParams{UserID: sess.user.ID, Type: string(t)}); err != nil {
				return err
			}
		}
		p, err = notificationPreferences(ctx, q, sess)
		return err
	})
	return api.SetNotificationPreferences200JSONResponse(p), err
}

func notificationPreferences(ctx context.Context, q *db.Queries, sess session) (api.NotificationPreferences, error) {
	rows, err := q.ListDisabledNotifications(ctx, sess.user.ID)
	p := api.NotificationPreferences{Disabled: make([]api.NotificationType, len(rows))}
	for i, t := range rows {
		p.Disabled[i] = api.NotificationType(t)
	}
	return p, err
}
