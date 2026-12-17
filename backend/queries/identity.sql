-- name: CreateUser :one
INSERT INTO users (id, email, password_hash, display_name)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1 AND deleted_at IS NULL;

-- name: UpdateUserName :one
UPDATE users SET display_name = $2 WHERE id = $1 RETURNING *;

-- name: HasUsers :one
SELECT EXISTS (SELECT 1 FROM users WHERE deleted_at IS NULL);

-- name: LockRegistration :exec
-- Serializes registrations of an instance without users: only one person can be the first.
SELECT pg_advisory_xact_lock(7066634);

-- name: CreateSession :exec
INSERT INTO sessions (id, user_id, token_hash, kind, expires_at, created_at, last_used_at, user_agent)
VALUES ($1, $2, $3, $4, $5, sqlc.arg(now), sqlc.arg(now), $6);

-- name: GetSession :one
SELECT sqlc.embed(s), sqlc.embed(u)
FROM sessions s JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1 AND s.kind = $2
  AND s.expires_at > sqlc.arg(now) AND s.last_used_at > sqlc.arg(idle_since);

-- name: SessionExists :one
SELECT EXISTS (SELECT 1 FROM sessions WHERE id = $1 AND expires_at > sqlc.arg(now) AND last_used_at > sqlc.arg(idle_since));

-- name: ListSessions :many
SELECT * FROM sessions
WHERE user_id = $1 AND expires_at > sqlc.arg(now) AND last_used_at > sqlc.arg(idle_since)
ORDER BY (id = sqlc.arg(current_id)) DESC, last_used_at DESC, id DESC;

-- name: TouchSession :exec
UPDATE sessions SET last_used_at = sqlc.arg(now), user_agent = $2 WHERE id = $1;

-- name: RenewSession :exec
UPDATE sessions SET token_hash = $2, expires_at = $3, last_used_at = sqlc.arg(now) WHERE id = $1;

-- name: DeleteSession :execrows
DELETE FROM sessions WHERE id = $1 AND user_id = $2;

-- name: DeleteOtherSessions :execrows
DELETE FROM sessions WHERE user_id = $1 AND id <> sqlc.arg(keep);

-- name: DeleteUserSessions :execrows
DELETE FROM sessions WHERE user_id = $1;

-- name: DeleteExpiredSessions :exec
DELETE FROM sessions WHERE expires_at <= sqlc.arg(now) OR last_used_at <= sqlc.arg(idle_since);

-- name: CreateHousehold :one
INSERT INTO households (id, name, timezone) VALUES ($1, $2, $3) RETURNING *;

-- name: GetHousehold :one
SELECT * FROM households WHERE id = $1;

-- name: ListHouseholds :many
SELECT * FROM households ORDER BY id;

-- name: LockHousehold :one
SELECT * FROM households WHERE id = $1 FOR UPDATE;

-- name: UpdateHousehold :one
UPDATE households SET name = $2, timezone = $3 WHERE id = $1 RETURNING *;

-- name: CreateMembership :one
INSERT INTO memberships (id, household_id, user_id, role, joined_at)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetMembership :one
SELECT * FROM memberships WHERE id = $1 AND household_id = $2;

-- name: GetActiveMembership :one
SELECT * FROM memberships
WHERE household_id = $1 AND user_id = $2
  AND joined_at <= sqlc.arg(today)::date AND (left_at IS NULL OR left_at > sqlc.arg(today)::date);

-- name: ListMembers :many
SELECT sqlc.embed(m), u.display_name, c.config AS character
FROM memberships m
JOIN users u ON u.id = m.user_id
LEFT JOIN characters c ON c.membership_id = m.id
WHERE m.household_id = $1
ORDER BY m.joined_at, m.id;

-- name: ListUserHouseholds :many
SELECT h.id, h.name, m.id AS membership_id, m.role,
       EXISTS (SELECT 1 FROM characters c WHERE c.membership_id = m.id) AS has_character
FROM memberships m
JOIN households h ON h.id = m.household_id
WHERE m.user_id = $1
  AND m.joined_at <= (sqlc.arg(now)::timestamptz AT TIME ZONE h.timezone)::date
  AND (m.left_at IS NULL OR m.left_at > (sqlc.arg(now)::timestamptz AT TIME ZONE h.timezone)::date)
ORDER BY m.joined_at, m.id;

-- name: UpdateMembership :one
UPDATE memberships SET role = $2, left_at = $3 WHERE id = $1 RETURNING *;

-- name: HasLaterMembership :one
SELECT EXISTS (
    SELECT 1 FROM memberships later JOIN memberships m
      ON m.household_id = later.household_id AND m.user_id = later.user_id
    WHERE m.id = $1 AND later.id > m.id
);

-- name: CountPermanentAdmins :one
SELECT count(*) FROM memberships WHERE household_id = $1 AND role = 'admin' AND left_at IS NULL;

-- name: CreateInvite :exec
INSERT INTO invites (id, household_id, token_hash, created_by, expires_at, max_uses)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: GetValidInvite :one
-- Invites end together with the rights of the admin who created them.
SELECT i.household_id, h.name AS household_name
FROM invites i JOIN households h ON h.id = i.household_id JOIN memberships m ON m.id = i.created_by
WHERE i.token_hash = $1 AND i.expires_at > sqlc.arg(now) AND i.uses < i.max_uses AND m.role = 'admin'
  AND (m.left_at IS NULL OR m.left_at > (sqlc.arg(now)::timestamptz AT TIME ZONE h.timezone)::date);

-- name: UseInvite :one
UPDATE invites i SET uses = i.uses + 1
FROM households h, memberships m
WHERE i.token_hash = $1 AND i.expires_at > sqlc.arg(now) AND i.uses < i.max_uses
  AND h.id = i.household_id AND m.id = i.created_by AND m.role = 'admin'
  AND (m.left_at IS NULL OR m.left_at > (sqlc.arg(now)::timestamptz AT TIME ZONE h.timezone)::date)
RETURNING i.household_id;

-- name: GetCharacter :one
SELECT c.config FROM characters c JOIN memberships m ON m.id = c.membership_id
WHERE m.id = $1 AND m.household_id = $2;

-- name: UpsertCharacter :exec
INSERT INTO characters (id, membership_id, config) VALUES ($1, $2, $3)
ON CONFLICT (membership_id) DO UPDATE SET config = excluded.config, updated_at = now();
