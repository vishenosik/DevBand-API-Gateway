-- name: CreateDutyMember :one
INSERT INTO duty_members (
    id, display_name, telegram_username, role, enabled, created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetDutyMemberById :one
SELECT id, display_name, telegram_username, role, enabled, created_at, updated_at, deleted_at
FROM duty_members
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListDutyMembers :many
SELECT id, display_name, telegram_username, role, enabled, created_at, updated_at, deleted_at
FROM duty_members
WHERE deleted_at IS NULL
ORDER BY role ASC, display_name ASC;

-- name: UpdateDutyMember :one
UPDATE duty_members
SET
    display_name = $2,
    telegram_username = $3,
    role = $4,
    enabled = $5,
    updated_at = $6
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: DeleteDutyMember :exec
UPDATE duty_members SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL;

-- name: UpsertDutyEntry :one
INSERT INTO duty_entries (id, member_id, on_date, kind, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (member_id, on_date, kind) DO UPDATE
SET
    updated_at = EXCLUDED.updated_at
RETURNING *;

-- name: DeleteDutyEntry :exec
DELETE FROM duty_entries WHERE id = $1;

-- name: ListDutyEntriesByDateRange :many
SELECT e.id, e.member_id, e.on_date, e.kind, e.created_at, e.updated_at
FROM duty_entries e
INNER JOIN duty_members m ON m.id = e.member_id AND m.deleted_at IS NULL
WHERE e.on_date >= sqlc.arg('from_date') AND e.on_date <= sqlc.arg('to_date')
ORDER BY e.on_date ASC, m.role ASC, m.display_name ASC;

-- name: ListDutyEntriesByMemberAndDateRange :many
SELECT id, member_id, on_date, kind, created_at, updated_at
FROM duty_entries
WHERE member_id = sqlc.arg('member_id')
  AND on_date >= sqlc.arg('from_date')
  AND on_date <= sqlc.arg('to_date')
ORDER BY on_date ASC;

-- name: GetDutyEntryByDateAndRole :one
SELECT e.id, e.member_id, e.on_date, e.kind, e.created_at, e.updated_at
FROM duty_entries e
INNER JOIN duty_members m ON m.id = e.member_id AND m.deleted_at IS NULL
WHERE e.on_date = sqlc.arg('on_date')
  AND e.kind = 'duty'
  AND m.role = sqlc.arg('role')
LIMIT 1;

-- name: DeleteDutyByDateAndRole :exec
DELETE FROM duty_entries e
USING duty_members m
WHERE e.member_id = m.id
  AND e.on_date = sqlc.arg('on_date')
  AND e.kind = 'duty'
  AND m.role = sqlc.arg('role')
  AND m.deleted_at IS NULL;

-- name: DeleteDutyEntriesByMemberKindAndDateRange :exec
DELETE FROM duty_entries
WHERE member_id = sqlc.arg('member_id')
  AND kind = sqlc.arg('kind')
  AND on_date >= sqlc.arg('from_date')
  AND on_date <= sqlc.arg('to_date');

-- name: DeleteDutyEntriesByMemberId :exec
DELETE FROM duty_entries WHERE member_id = $1;

-- name: UpsertDutyHoliday :one
INSERT INTO duty_holidays (on_date, name, created_at, updated_at)
VALUES ($1, $2, $3, $4)
ON CONFLICT (on_date) DO UPDATE
SET
    name = EXCLUDED.name,
    updated_at = EXCLUDED.updated_at
RETURNING *;

-- name: DeleteDutyHoliday :exec
DELETE FROM duty_holidays WHERE on_date = $1;

-- name: ListDutyHolidaysByDateRange :many
SELECT on_date, name, created_at, updated_at
FROM duty_holidays
WHERE on_date >= sqlc.arg('from_date') AND on_date <= sqlc.arg('to_date')
ORDER BY on_date ASC;

-- name: GetDutyHolidayByDate :one
SELECT on_date, name, created_at, updated_at
FROM duty_holidays
WHERE on_date = $1;
