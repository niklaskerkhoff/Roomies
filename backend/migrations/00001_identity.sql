-- +goose Up
CREATE TABLE users (
    id            uuid PRIMARY KEY,
    email         text        NOT NULL CHECK (email = lower(email)),
    password_hash text        NOT NULL,
    display_name  text        NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX users_email_key ON users (email);

CREATE TABLE sessions (
    id         uuid PRIMARY KEY,
    user_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash bytea       NOT NULL UNIQUE,
    kind       text        NOT NULL CHECK (kind IN ('cookie', 'bearer')),
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sessions_user_idx ON sessions (user_id);

CREATE TABLE households (
    id         uuid PRIMARY KEY,
    name       text        NOT NULL,
    timezone   text        NOT NULL DEFAULT 'Europe/Berlin',
    created_at timestamptz NOT NULL DEFAULT now()
);

-- A membership covers the calendar days [joined_at, left_at) in household time.
CREATE TABLE memberships (
    id           uuid PRIMARY KEY,
    household_id uuid        NOT NULL REFERENCES households (id) ON DELETE CASCADE,
    user_id      uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role         text        NOT NULL CHECK (role IN ('admin', 'member')),
    joined_at    date        NOT NULL,
    left_at      date,
    created_at   timestamptz NOT NULL DEFAULT now(),
    CHECK (left_at IS NULL OR left_at >= joined_at),
    UNIQUE (id, household_id)
);
CREATE INDEX memberships_household_idx ON memberships (household_id);
CREATE INDEX memberships_user_idx ON memberships (user_id);
-- Someone who moved out may come back later as a new membership.
CREATE UNIQUE INDEX memberships_open_key ON memberships (household_id, user_id) WHERE left_at IS NULL;

CREATE TABLE invites (
    id           uuid PRIMARY KEY,
    household_id uuid        NOT NULL REFERENCES households (id) ON DELETE CASCADE,
    token_hash   bytea       NOT NULL UNIQUE,
    created_by   uuid        NOT NULL REFERENCES memberships (id) ON DELETE CASCADE,
    expires_at   timestamptz NOT NULL,
    max_uses     integer     NOT NULL CHECK (max_uses > 0),
    uses         integer     NOT NULL DEFAULT 0,
    created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE characters (
    id            uuid PRIMARY KEY,
    membership_id uuid        NOT NULL UNIQUE REFERENCES memberships (id) ON DELETE CASCADE,
    config        jsonb       NOT NULL,
    updated_at    timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE characters, invites, memberships, households, sessions, users;
