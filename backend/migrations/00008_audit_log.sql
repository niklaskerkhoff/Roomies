-- +goose Up
-- Security relevant events, for the operator of the instance. Deleted after 180 days.
CREATE TABLE audit_log (
    id      uuid PRIMARY KEY,
    at      timestamptz NOT NULL,
    user_id uuid REFERENCES users (id) ON DELETE SET NULL, -- who did it, or whose account it is about
    action  text        NOT NULL,
    ip      inet,
    details jsonb       NOT NULL DEFAULT '{}'
);
CREATE INDEX audit_log_user_idx ON audit_log (user_id, at);
CREATE INDEX audit_log_at_idx ON audit_log (at);

-- +goose Down
DROP TABLE audit_log;
