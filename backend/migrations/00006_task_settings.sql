-- +goose Up
-- The settings that decide about the fairness of a task, with the calendar day in household
-- time from which on they apply. A version ends where the next one begins. Changing a task
-- adds a version, so that it never alters balances of the past.
CREATE TABLE task_settings (
    task_id         uuid    NOT NULL REFERENCES tasks (id) ON DELETE CASCADE,
    valid_from      date    NOT NULL,
    interval_days   integer CHECK (interval_days > 0), -- NULL for one-off tasks
    participant_ids uuid[]  NOT NULL,                  -- memberships; empty means that all members take part
    PRIMARY KEY (task_id, valid_from)
);

INSERT INTO task_settings (task_id, valid_from, interval_days, participant_ids)
SELECT t.id, (t.created_at AT TIME ZONE h.timezone)::date, t.interval_days,
       ARRAY(SELECT p.membership_id FROM task_participants p WHERE p.task_id = t.id ORDER BY p.membership_id)
FROM tasks t JOIN households h ON h.id = t.household_id;

DROP TABLE task_participants;
COMMENT ON COLUMN tasks.interval_days IS 'Current value, see task_settings for the history';

-- +goose Down
CREATE TABLE task_participants (
    task_id       uuid NOT NULL REFERENCES tasks (id) ON DELETE CASCADE,
    membership_id uuid NOT NULL REFERENCES memberships (id) ON DELETE CASCADE,
    PRIMARY KEY (task_id, membership_id)
);
INSERT INTO task_participants (task_id, membership_id)
SELECT s.task_id, unnest(s.participant_ids)
FROM task_settings s
WHERE s.valid_from = (SELECT max(valid_from) FROM task_settings WHERE task_id = s.task_id);
DROP TABLE task_settings;
COMMENT ON COLUMN tasks.interval_days IS NULL;
