-- name: UpdatePassword :exec
UPDATE users SET password_hash = $2 WHERE id = $1;

-- name: UpdateEmail :one
UPDATE users SET email = $2, email_verified_at = NULL WHERE id = $1 RETURNING *;

-- name: CreateResetToken :exec
INSERT INTO password_reset_tokens (id, user_id, token_hash, created_at, expires_at)
VALUES ($1, $2, $3, $4, $5);

-- name: DeleteResetTokens :exec
DELETE FROM password_reset_tokens WHERE user_id = $1;

-- name: DeleteExpiredResetTokens :exec
DELETE FROM password_reset_tokens WHERE expires_at <= sqlc.arg(now);

-- name: HasValidResetToken :one
SELECT EXISTS (
    SELECT 1 FROM password_reset_tokens WHERE token_hash = $1 AND used_at IS NULL AND expires_at > sqlc.arg(now)
);

-- name: LockValidResetToken :one
SELECT sqlc.embed(t), sqlc.embed(u)
FROM password_reset_tokens t JOIN users u ON u.id = t.user_id
WHERE t.token_hash = $1 AND t.used_at IS NULL AND t.expires_at > sqlc.arg(now)
FOR UPDATE;

-- name: UseResetToken :exec
UPDATE password_reset_tokens SET used_at = sqlc.arg(now)::timestamptz WHERE id = $1;

-- name: ListUserMemberships :many
-- All memberships including former ones, in a fixed order for locking.
SELECT sqlc.embed(m), sqlc.embed(h), c.config AS character
FROM memberships m
JOIN households h ON h.id = m.household_id
LEFT JOIN characters c ON c.membership_id = m.id
WHERE m.user_id = $1
ORDER BY m.household_id, m.id;

-- name: DeleteHousehold :exec
DELETE FROM households WHERE id = $1;

-- name: EndMembership :exec
UPDATE memberships SET left_at = sqlc.arg(today)::date WHERE id = $1;

-- name: ClearAbsenceNotes :exec
UPDATE absences SET note = '' WHERE note <> '' AND membership_id IN (SELECT id FROM memberships WHERE user_id = $1);

-- name: DeleteUserCharacters :exec
DELETE FROM characters WHERE membership_id IN (SELECT id FROM memberships WHERE user_id = $1);

-- name: DeletePushSubscriptions :exec
DELETE FROM push_subscriptions WHERE user_id = $1;

-- name: DeleteNotificationLog :exec
DELETE FROM notification_log WHERE user_id = $1;

-- name: AnonymizeUser :exec
UPDATE users
SET email = $2, display_name = $3, password_hash = '', email_verified_at = NULL, deleted_at = sqlc.arg(now)::timestamptz
WHERE id = $1;

-- name: ExportCompletions :many
SELECT t.title, c.completed_at, c.points_awarded, (c.undone_at IS NOT NULL)::boolean AS undone
FROM completions c JOIN tasks t ON t.id = c.task_id
WHERE c.membership_id = $1
ORDER BY c.completed_at, c.id;

-- name: ExportAbsences :many
SELECT * FROM absences WHERE membership_id = $1 ORDER BY start_date, id;

-- name: ExportPoints :many
SELECT l.delta, l.reason, l.created_at, coalesce(t.title, v.title, '')::text AS title
FROM points_ledger l
LEFT JOIN completions c ON l.reason = 'task' AND c.id = l.ref_id
LEFT JOIN tasks t ON t.id = c.task_id
LEFT JOIN vouchers v ON l.reason IN ('purchase', 'voucher_fulfilled') AND v.id = l.ref_id
WHERE l.membership_id = $1
ORDER BY l.created_at, l.id;

-- name: ExportVouchers :many
SELECT * FROM vouchers WHERE owner_membership_id = $1 ORDER BY purchased_at, id;

-- name: ExportShoppingItems :many
SELECT * FROM shopping_items WHERE added_by = $1 ORDER BY added_at, id;
