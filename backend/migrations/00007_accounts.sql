-- +goose Up
ALTER TABLE users
    ADD COLUMN email_verified_at timestamptz, -- not used yet, there is no mail delivery
    ADD COLUMN deleted_at        timestamptz; -- anonymized, the row only keeps the history of households consistent

ALTER TABLE sessions
    ADD COLUMN last_used_at timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN user_agent   text        NOT NULL DEFAULT ''; -- shortened, e.g. "Safari on iPhone"

-- Whoever is signed out no longer gets notifications on that device.
ALTER TABLE push_subscriptions ADD COLUMN session_id uuid REFERENCES sessions (id) ON DELETE CASCADE;
CREATE INDEX push_subscriptions_session_idx ON push_subscriptions (session_id);

CREATE TABLE password_reset_tokens (
    id         uuid PRIMARY KEY,
    user_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash bytea       NOT NULL UNIQUE,
    created_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    used_at    timestamptz
);
CREATE INDEX password_reset_tokens_user_idx ON password_reset_tokens (user_id);

-- Memberships are only deleted together with their household. Without the cascade, the
-- history of the members prevents that.
ALTER TABLE completions DROP CONSTRAINT completions_membership_id_fkey,
    ADD CONSTRAINT completions_membership_id_fkey FOREIGN KEY (membership_id) REFERENCES memberships (id) ON DELETE CASCADE;
ALTER TABLE completions DROP CONSTRAINT completions_assignee_membership_id_fkey,
    ADD CONSTRAINT completions_assignee_membership_id_fkey FOREIGN KEY (assignee_membership_id) REFERENCES memberships (id) ON DELETE CASCADE;
ALTER TABLE shopping_items DROP CONSTRAINT shopping_items_added_by_fkey,
    ADD CONSTRAINT shopping_items_added_by_fkey FOREIGN KEY (added_by) REFERENCES memberships (id) ON DELETE CASCADE;
ALTER TABLE shopping_items DROP CONSTRAINT shopping_items_checked_by_fkey,
    ADD CONSTRAINT shopping_items_checked_by_fkey FOREIGN KEY (checked_by) REFERENCES memberships (id) ON DELETE CASCADE;
ALTER TABLE points_ledger DROP CONSTRAINT points_ledger_membership_id_fkey,
    ADD CONSTRAINT points_ledger_membership_id_fkey FOREIGN KEY (membership_id) REFERENCES memberships (id) ON DELETE CASCADE;
ALTER TABLE vouchers DROP CONSTRAINT vouchers_owner_membership_id_fkey,
    ADD CONSTRAINT vouchers_owner_membership_id_fkey FOREIGN KEY (owner_membership_id) REFERENCES memberships (id) ON DELETE CASCADE;
ALTER TABLE vouchers DROP CONSTRAINT vouchers_fulfilled_by_fkey,
    ADD CONSTRAINT vouchers_fulfilled_by_fkey FOREIGN KEY (fulfilled_by) REFERENCES memberships (id) ON DELETE CASCADE;

-- +goose Down
ALTER TABLE completions DROP CONSTRAINT completions_membership_id_fkey,
    ADD CONSTRAINT completions_membership_id_fkey FOREIGN KEY (membership_id) REFERENCES memberships (id);
ALTER TABLE completions DROP CONSTRAINT completions_assignee_membership_id_fkey,
    ADD CONSTRAINT completions_assignee_membership_id_fkey FOREIGN KEY (assignee_membership_id) REFERENCES memberships (id);
ALTER TABLE shopping_items DROP CONSTRAINT shopping_items_added_by_fkey,
    ADD CONSTRAINT shopping_items_added_by_fkey FOREIGN KEY (added_by) REFERENCES memberships (id);
ALTER TABLE shopping_items DROP CONSTRAINT shopping_items_checked_by_fkey,
    ADD CONSTRAINT shopping_items_checked_by_fkey FOREIGN KEY (checked_by) REFERENCES memberships (id);
ALTER TABLE points_ledger DROP CONSTRAINT points_ledger_membership_id_fkey,
    ADD CONSTRAINT points_ledger_membership_id_fkey FOREIGN KEY (membership_id) REFERENCES memberships (id);
ALTER TABLE vouchers DROP CONSTRAINT vouchers_owner_membership_id_fkey,
    ADD CONSTRAINT vouchers_owner_membership_id_fkey FOREIGN KEY (owner_membership_id) REFERENCES memberships (id);
ALTER TABLE vouchers DROP CONSTRAINT vouchers_fulfilled_by_fkey,
    ADD CONSTRAINT vouchers_fulfilled_by_fkey FOREIGN KEY (fulfilled_by) REFERENCES memberships (id);
DROP TABLE password_reset_tokens;
ALTER TABLE push_subscriptions DROP COLUMN session_id;
ALTER TABLE sessions DROP COLUMN user_agent, DROP COLUMN last_used_at;
ALTER TABLE users DROP COLUMN deleted_at, DROP COLUMN email_verified_at;
