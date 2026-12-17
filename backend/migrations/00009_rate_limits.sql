-- +goose Up
-- Counters of package ratelimit. Expired rows are deleted regularly.
CREATE TABLE rate_limits (
    key          text PRIMARY KEY,
    count        integer     NOT NULL,
    expires_at   timestamptz NOT NULL, -- the count starts over afterwards
    locked_until timestamptz
);
CREATE INDEX rate_limits_expires_idx ON rate_limits (expires_at);

-- +goose Down
DROP TABLE rate_limits;
