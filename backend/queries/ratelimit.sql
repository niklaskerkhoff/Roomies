-- name: CountAttempt :one
INSERT INTO rate_limits AS l (key, count, expires_at)
VALUES ($1, 1, sqlc.arg(window_end))
ON CONFLICT (key) DO UPDATE SET
    count      = CASE WHEN l.expires_at <= sqlc.arg(now)::timestamptz THEN 1 ELSE l.count + 1 END,
    expires_at = CASE WHEN l.expires_at <= sqlc.arg(now)::timestamptz THEN excluded.expires_at ELSE l.expires_at END
RETURNING count, expires_at;

-- name: UncountAttempt :exec
UPDATE rate_limits SET count = count - 1 WHERE key = $1 AND count > 0;

-- name: AddRateLimit :exec
INSERT INTO rate_limits (key, count, expires_at) VALUES ($1, 0, $2) ON CONFLICT (key) DO NOTHING;

-- name: LockRateLimit :one
SELECT * FROM rate_limits WHERE key = $1 FOR UPDATE;

-- name: UpdateRateLimit :exec
UPDATE rate_limits SET count = $2, expires_at = $3, locked_until = $4 WHERE key = $1;

-- name: DeleteRateLimit :exec
DELETE FROM rate_limits WHERE key = $1;

-- name: DeleteExpiredRateLimits :exec
DELETE FROM rate_limits WHERE expires_at <= sqlc.arg(now);
