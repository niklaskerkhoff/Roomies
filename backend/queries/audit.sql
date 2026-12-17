-- name: AddAuditEntry :exec
INSERT INTO audit_log (id, at, user_id, action, ip, details) VALUES ($1, $2, $3, $4, $5, $6);

-- name: DeleteOldAuditEntries :exec
DELETE FROM audit_log WHERE at < sqlc.arg(before);
