-- name: UpsertPushSubscription :exec
-- A device belongs to the user who signed in on it last.
INSERT INTO push_subscriptions (id, user_id, session_id, kind, endpoint, payload)
VALUES ($1, $2, sqlc.arg(session_id)::uuid, $3, $4, $5)
ON CONFLICT (endpoint) DO UPDATE
SET user_id = excluded.user_id, session_id = excluded.session_id, kind = excluded.kind, payload = excluded.payload;

-- name: DeletePushSubscription :exec
DELETE FROM push_subscriptions WHERE endpoint = $1 AND user_id = $2;

-- name: ListPushSubscriptions :many
SELECT * FROM push_subscriptions WHERE user_id = $1 AND kind = $2 ORDER BY id;

-- name: ListDisabledNotifications :many
SELECT type FROM disabled_notifications WHERE user_id = $1 ORDER BY type;

-- name: ClearDisabledNotifications :exec
DELETE FROM disabled_notifications WHERE user_id = $1;

-- name: DisableNotification :exec
INSERT INTO disabled_notifications (user_id, type) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: WantsNotification :one
-- Whether a user has a device and did not disable this type.
SELECT (EXISTS (SELECT 1 FROM push_subscriptions s WHERE s.user_id = $1)
   AND NOT EXISTS (SELECT 1 FROM disabled_notifications d WHERE d.user_id = $1 AND d.type = $2))::boolean AS wanted;

-- name: LogNotification :execrows
-- Returns 0 if the notification was sent before.
INSERT INTO notification_log (user_id, type, dedupe_key, sent_at) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING;

-- name: DeleteOldNotificationLog :exec
DELETE FROM notification_log WHERE sent_at < sqlc.arg(before);
