-- +goose Up
CREATE TABLE push_subscriptions (
    id         uuid PRIMARY KEY,
    user_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind       text        NOT NULL CHECK (kind IN ('webpush', 'expo')),
    endpoint   text        NOT NULL UNIQUE, -- identifies the device
    payload    jsonb       NOT NULL,        -- everything needed for sending, depends on the kind
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX push_subscriptions_user_idx ON push_subscriptions (user_id);

-- Notifications are on unless they are listed here.
CREATE TABLE disabled_notifications (
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    type    text NOT NULL,
    PRIMARY KEY (user_id, type)
);

-- Remembers what was sent, so that nobody is told twice.
CREATE TABLE notification_log (
    user_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    type       text        NOT NULL,
    dedupe_key text        NOT NULL,
    sent_at    timestamptz NOT NULL,
    PRIMARY KEY (user_id, type, dedupe_key)
);
CREATE INDEX notification_log_sent_idx ON notification_log (sent_at);

-- +goose Down
DROP TABLE notification_log, disabled_notifications, push_subscriptions;
