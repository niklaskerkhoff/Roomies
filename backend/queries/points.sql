-- name: AddPoints :exec
INSERT INTO points_ledger (id, household_id, membership_id, delta, reason, ref_id, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: GetPoints :one
SELECT coalesce(sum(delta), 0)::bigint FROM points_ledger WHERE membership_id = $1;

-- name: ListPoints :many
-- Points of all current members.
SELECT m.id AS membership_id, coalesce(sum(l.delta), 0)::bigint AS points
FROM memberships m LEFT JOIN points_ledger l ON l.membership_id = m.id
WHERE m.household_id = $1 AND (m.left_at IS NULL OR m.left_at > sqlc.arg(today)::date)
GROUP BY m.id
ORDER BY m.joined_at, m.id;

-- name: ListLedger :many
-- Latest entries with the title of the task or voucher they belong to.
SELECT sqlc.embed(l), coalesce(t.title, v.title, '')::text AS title
FROM points_ledger l
LEFT JOIN completions c ON l.reason = 'task' AND c.id = l.ref_id
LEFT JOIN tasks t ON t.id = c.task_id
LEFT JOIN vouchers v ON l.reason IN ('purchase', 'voucher_fulfilled') AND v.id = l.ref_id
WHERE l.household_id = $1
ORDER BY l.created_at DESC, l.id DESC
LIMIT 50;

-- name: LockMembership :exec
-- Serializes purchases of one member, so that points cannot be spent twice.
SELECT 1 FROM memberships WHERE id = $1 FOR UPDATE;

-- name: ListShopItems :many
SELECT * FROM shop_items WHERE household_id = $1 ORDER BY cost, title, id;

-- name: LockShopItem :one
SELECT * FROM shop_items WHERE id = $1 AND household_id = $2 FOR UPDATE;

-- name: CreateShopItem :one
INSERT INTO shop_items (id, household_id, title, description, cost, pay_fulfiller)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: UpdateShopItem :one
UPDATE shop_items SET title = $2, description = $3, cost = $4, pay_fulfiller = $5, active = $6 WHERE id = $1 RETURNING *;

-- name: DeleteShopItem :execrows
DELETE FROM shop_items WHERE id = $1 AND household_id = $2;

-- name: CreateVoucher :one
INSERT INTO vouchers (id, household_id, shop_item_id, title, cost, pay_fulfiller, owner_membership_id, purchased_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: ListVouchers :many
-- Open vouchers of current members and recently fulfilled ones, newest first.
SELECT v.* FROM vouchers v JOIN memberships m ON m.id = v.owner_membership_id
WHERE v.household_id = $1
  AND (m.left_at IS NULL OR m.left_at > sqlc.arg(today)::date)
  AND (v.status IN ('owned', 'redeemed') OR (v.status = 'fulfilled' AND v.fulfilled_at > sqlc.arg(fulfilled_after)::timestamptz))
ORDER BY v.purchased_at DESC, v.id DESC;

-- name: LockVoucher :one
SELECT * FROM vouchers WHERE id = $1 AND household_id = $2 FOR UPDATE;

-- name: UpdateVoucher :one
UPDATE vouchers SET status = $2, redeemed_at = $3, fulfilled_by = $4, fulfilled_at = $5 WHERE id = $1 RETURNING *;
