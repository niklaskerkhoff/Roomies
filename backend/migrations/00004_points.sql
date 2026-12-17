-- +goose Up
CREATE TABLE points_ledger (
    id            uuid PRIMARY KEY,
    household_id  uuid        NOT NULL REFERENCES households (id) ON DELETE CASCADE,
    membership_id uuid        NOT NULL REFERENCES memberships (id),
    delta         integer     NOT NULL CHECK (delta <> 0),
    reason        text        NOT NULL CHECK (reason IN ('task', 'purchase', 'voucher_fulfilled', 'adjustment')),
    ref_id        uuid, -- completion for 'task', voucher for 'purchase' and 'voucher_fulfilled'
    created_at    timestamptz NOT NULL
);
CREATE INDEX points_ledger_membership_idx ON points_ledger (membership_id);
CREATE INDEX points_ledger_household_idx ON points_ledger (household_id, created_at DESC);

CREATE TABLE shop_items (
    id            uuid PRIMARY KEY,
    household_id  uuid        NOT NULL REFERENCES households (id) ON DELETE CASCADE,
    title         text        NOT NULL,
    description   text        NOT NULL DEFAULT '',
    cost          integer     NOT NULL CHECK (cost > 0),
    pay_fulfiller boolean     NOT NULL DEFAULT true,
    active        boolean     NOT NULL DEFAULT true,
    created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX shop_items_household_idx ON shop_items (household_id);

-- Title, cost and pay_fulfiller are copied on purchase: later changes of the shop item
-- must not change what somebody already paid for.
CREATE TABLE vouchers (
    id                  uuid PRIMARY KEY,
    household_id        uuid        NOT NULL REFERENCES households (id) ON DELETE CASCADE,
    shop_item_id        uuid        REFERENCES shop_items (id) ON DELETE SET NULL,
    title               text        NOT NULL,
    cost                integer     NOT NULL,
    pay_fulfiller       boolean     NOT NULL,
    owner_membership_id uuid        NOT NULL REFERENCES memberships (id),
    purchased_at        timestamptz NOT NULL,
    status              text        NOT NULL DEFAULT 'owned' CHECK (status IN ('owned', 'redeemed', 'fulfilled', 'cancelled')),
    redeemed_at         timestamptz,
    fulfilled_by        uuid        REFERENCES memberships (id),
    fulfilled_at        timestamptz,
    CHECK ((status = 'fulfilled') = (fulfilled_by IS NOT NULL))
);
CREATE INDEX vouchers_household_idx ON vouchers (household_id);

-- +goose Down
DROP TABLE vouchers, shop_items, points_ledger;
