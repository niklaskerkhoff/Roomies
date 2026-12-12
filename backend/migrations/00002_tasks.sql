-- +goose Up
CREATE TABLE absences (
    id            uuid PRIMARY KEY,
    membership_id uuid        NOT NULL REFERENCES memberships (id) ON DELETE CASCADE,
    start_date    date        NOT NULL,
    end_date      date, -- exclusive, NULL is open-ended
    note          text        NOT NULL DEFAULT '',
    created_at    timestamptz NOT NULL DEFAULT now(),
    CHECK (end_date IS NULL OR end_date > start_date)
);
CREATE INDEX absences_membership_idx ON absences (membership_id);

CREATE TABLE rooms (
    id           uuid PRIMARY KEY,
    household_id uuid        NOT NULL REFERENCES households (id) ON DELETE CASCADE,
    name         text        NOT NULL,
    template     text        NOT NULL CHECK (template IN
                 ('kitchen', 'bathroom', 'living', 'hallway', 'bedroom', 'balcony', 'generic')),
    sort_order   integer     NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (id, household_id)
);
CREATE INDEX rooms_household_idx ON rooms (household_id);

CREATE TABLE tasks (
    id                    uuid PRIMARY KEY,
    household_id          uuid        NOT NULL REFERENCES households (id) ON DELETE CASCADE,
    room_id               uuid,
    title                 text        NOT NULL,
    description           text        NOT NULL DEFAULT '',
    kind                  text        NOT NULL CHECK (kind IN ('recurring', 'one_off')),
    interval_days         integer     CHECK (interval_days > 0),
    effort_weight         numeric     NOT NULL DEFAULT 1 CHECK (effort_weight > 0),
    points                integer     NOT NULL DEFAULT 0 CHECK (points >= 0),
    points_deadline_hours integer     CHECK (points_deadline_hours > 0),
    active                boolean     NOT NULL DEFAULT true,
    created_at            timestamptz NOT NULL,
    deleted_at            timestamptz, -- deleted tasks stay for the history and the points ledger
    CHECK ((kind = 'recurring') = (interval_days IS NOT NULL)),
    FOREIGN KEY (room_id, household_id) REFERENCES rooms (id, household_id) ON DELETE SET NULL (room_id)
);
CREATE INDEX tasks_household_idx ON tasks (household_id);

-- No rows for a task means that all members take part.
CREATE TABLE task_participants (
    task_id       uuid NOT NULL REFERENCES tasks (id) ON DELETE CASCADE,
    membership_id uuid NOT NULL REFERENCES memberships (id) ON DELETE CASCADE,
    PRIMARY KEY (task_id, membership_id)
);

CREATE TABLE completions (
    id                     uuid PRIMARY KEY,
    task_id                uuid        NOT NULL REFERENCES tasks (id) ON DELETE CASCADE,
    membership_id          uuid        NOT NULL REFERENCES memberships (id),
    assignee_membership_id uuid        REFERENCES memberships (id),
    completed_at           timestamptz NOT NULL,
    points_awarded         integer     NOT NULL DEFAULT 0,
    undone_at              timestamptz
);
CREATE INDEX completions_task_idx ON completions (task_id, completed_at);

-- +goose Down
DROP TABLE completions, task_participants, tasks, rooms, absences;
