-- name: ListShoppingItems :many
-- Open items and those checked after `checked_after`.
SELECT * FROM shopping_items
WHERE household_id = $1 AND (checked_at IS NULL OR checked_at > sqlc.arg(checked_after)::timestamptz)
ORDER BY checked_at DESC NULLS FIRST, added_at, id;

-- name: ListShoppingSuggestions :many
-- Names of formerly bought items that are not on the list, most recent first.
SELECT (array_agg(s.name ORDER BY s.checked_at DESC))[1]::text AS name
FROM shopping_items s
WHERE s.household_id = $1 AND s.checked_at IS NOT NULL
  AND NOT EXISTS (
      SELECT 1 FROM shopping_items o
      WHERE o.household_id = s.household_id AND o.checked_at IS NULL AND lower(o.name) = lower(s.name))
GROUP BY lower(s.name)
ORDER BY max(s.checked_at) DESC
LIMIT 12;

-- name: CreateShoppingItem :one
INSERT INTO shopping_items (id, household_id, name, quantity, added_by, added_at)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: LockShoppingItem :one
SELECT * FROM shopping_items WHERE id = $1 AND household_id = $2 FOR UPDATE;

-- name: UpdateShoppingItem :one
UPDATE shopping_items SET name = $2, quantity = $3, checked_by = $4, checked_at = $5 WHERE id = $1 RETURNING *;

-- name: DeleteShoppingItem :execrows
DELETE FROM shopping_items WHERE id = $1 AND household_id = $2;
