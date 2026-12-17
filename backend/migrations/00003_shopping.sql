-- +goose Up
CREATE TABLE shopping_items (
    id           uuid PRIMARY KEY,
    household_id uuid        NOT NULL REFERENCES households (id) ON DELETE CASCADE,
    name         text        NOT NULL,
    quantity     text,
    added_by     uuid        NOT NULL REFERENCES memberships (id),
    added_at     timestamptz NOT NULL,
    checked_by   uuid        REFERENCES memberships (id),
    checked_at   timestamptz,
    CHECK ((checked_by IS NULL) = (checked_at IS NULL))
);
CREATE INDEX shopping_items_household_idx ON shopping_items (household_id);

-- +goose Down
DROP TABLE shopping_items;
