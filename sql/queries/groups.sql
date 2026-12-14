-- name: CreateGroup :one
INSERT INTO service_groups (
    id, name, description, created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetGroupById :one
SELECT id, name, description, created_at, updated_at, deleted_at
FROM service_groups
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetGroupByName :one
SELECT id, name, description, created_at, updated_at, deleted_at
FROM service_groups
WHERE name = $1 AND deleted_at IS NULL;

-- name: GetAllGroups :many
SELECT id, name, description, created_at, updated_at, deleted_at
FROM service_groups
WHERE deleted_at IS NULL
ORDER BY created_at DESC;

-- name: UpdateGroup :exec
UPDATE service_groups
SET
    name = $2,
    description = $3,
    updated_at = $4
WHERE id = $1 AND deleted_at IS NULL;

-- name: DeleteGroup :exec
UPDATE service_groups SET deleted_at = NOW() WHERE id = $1;
