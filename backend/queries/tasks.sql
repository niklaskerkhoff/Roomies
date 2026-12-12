-- name: ListAbsences :many
SELECT a.* FROM absences a JOIN memberships m ON m.id = a.membership_id
WHERE m.household_id = $1
ORDER BY a.start_date, a.id;

-- name: GetAbsence :one
SELECT a.* FROM absences a JOIN memberships m ON m.id = a.membership_id
WHERE a.id = $1 AND m.household_id = $2;

-- name: CreateAbsence :one
INSERT INTO absences (id, membership_id, start_date, end_date, note)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: UpdateAbsence :one
UPDATE absences SET start_date = $2, end_date = $3, note = $4 WHERE id = $1 RETURNING *;

-- name: DeleteAbsence :exec
DELETE FROM absences WHERE id = $1;

-- name: ListRooms :many
SELECT * FROM rooms WHERE household_id = $1 ORDER BY sort_order, id;

-- name: GetRoom :one
SELECT * FROM rooms WHERE id = $1 AND household_id = $2;

-- name: CreateRoom :one
INSERT INTO rooms (id, household_id, name, template, sort_order)
VALUES ($1, $2, $3, $4, (SELECT coalesce(max(sort_order), 0) + 1 FROM rooms WHERE household_id = $2))
RETURNING *;

-- name: UpdateRoom :one
UPDATE rooms SET name = $2, template = $3, sort_order = $4 WHERE id = $1 RETURNING *;

-- name: DeleteRoom :execrows
DELETE FROM rooms WHERE id = $1 AND household_id = $2;

-- name: ListTasks :many
SELECT * FROM tasks WHERE household_id = $1 AND deleted_at IS NULL ORDER BY created_at, id;

-- name: LockTask :one
SELECT * FROM tasks WHERE id = $1 AND household_id = $2 AND deleted_at IS NULL FOR UPDATE;

-- name: CreateTask :one
INSERT INTO tasks (id, household_id, room_id, title, description, kind, interval_days, effort_weight,
                   points, points_deadline_hours, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING *;

-- name: UpdateTask :one
UPDATE tasks
SET room_id = $2, title = $3, description = $4, interval_days = $5, effort_weight = $6,
    points = $7, points_deadline_hours = $8, active = $9
WHERE id = $1
RETURNING *;

-- name: DeleteTask :execrows
UPDATE tasks SET deleted_at = sqlc.arg(now)::timestamptz
WHERE id = $1 AND household_id = $2 AND deleted_at IS NULL;

-- name: ListTaskSettings :many
-- All versions of the settings of all tasks, oldest first.
SELECT s.* FROM task_settings s JOIN tasks t ON t.id = s.task_id
WHERE t.household_id = $1 AND t.deleted_at IS NULL
ORDER BY s.task_id, s.valid_from;

-- name: GetLatestTaskSettings :one
SELECT * FROM task_settings WHERE task_id = $1 ORDER BY valid_from DESC LIMIT 1;

-- name: DeleteTaskSettingsFrom :exec
DELETE FROM task_settings WHERE task_id = $1 AND valid_from >= sqlc.arg(day)::date;

-- name: CreateTaskSettings :exec
INSERT INTO task_settings (task_id, valid_from, interval_days, participant_ids) VALUES ($1, $2, $3, $4);

-- name: ListValidCompletions :many
-- All completions that count, oldest first.
SELECT c.* FROM completions c JOIN tasks t ON t.id = c.task_id
WHERE t.household_id = $1 AND t.deleted_at IS NULL AND c.undone_at IS NULL
ORDER BY c.completed_at, c.id;

-- name: CreateCompletion :one
INSERT INTO completions (id, task_id, membership_id, assignee_membership_id, completed_at, points_awarded)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: LockCompletion :one
SELECT sqlc.embed(c), t.title, t.deleted_at AS task_deleted_at
FROM completions c JOIN tasks t ON t.id = c.task_id
WHERE c.id = $1 AND t.household_id = $2
FOR UPDATE OF c;

-- name: UndoCompletion :one
UPDATE completions SET undone_at = sqlc.arg(now)::timestamptz WHERE id = $1 RETURNING *;

-- name: ListCompletions :many
-- History, newest first. `before` is the id of the last completion of the previous page.
SELECT sqlc.embed(c), t.title
FROM completions c JOIN tasks t ON t.id = c.task_id
WHERE t.household_id = $1 AND c.undone_at IS NULL
  AND (sqlc.narg(before)::uuid IS NULL
       OR (c.completed_at, c.id) < (SELECT b.completed_at, b.id FROM completions b WHERE b.id = sqlc.narg(before)))
ORDER BY c.completed_at DESC, c.id DESC
LIMIT sqlc.arg(page_size);

-- name: CountCompletionsByMember :many
SELECT c.membership_id, count(*) AS completions, sum(t.effort_weight)::numeric AS effort
FROM completions c JOIN tasks t ON t.id = c.task_id
WHERE t.household_id = $1 AND c.undone_at IS NULL
GROUP BY c.membership_id;
