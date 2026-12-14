-- name: CreateHost :one
INSERT INTO hosts (id, service_id, value, sort_order, enabled, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetHostById :one
SELECT h.id, h.service_id, h.value, h.sort_order, h.enabled, h.created_at, h.updated_at, h.deleted_at,
       s.id AS s_id, s.name AS s_name, s.description AS s_description, s.enabled AS s_enabled,
       s.ping_timeout_ms AS s_ping_timeout_ms, s.poll_interval_sec AS s_poll_interval_sec,
       s.created_at AS s_created_at, s.updated_at AS s_updated_at, s.deleted_at AS s_deleted_at
FROM hosts h
JOIN services s ON h.service_id = s.id
WHERE h.id = $1 AND h.deleted_at IS NULL AND s.deleted_at IS NULL;

-- name: GetHostsByServiceId :many
SELECT id, service_id, value, sort_order, enabled, created_at, updated_at, deleted_at
FROM hosts
WHERE service_id = $1 AND deleted_at IS NULL
ORDER BY sort_order ASC, created_at ASC;

-- name: GetAllHosts :many
SELECT h.id, h.service_id, h.value, h.sort_order, h.enabled, h.created_at, h.updated_at, h.deleted_at,
       s.id AS s_id, s.name AS s_name, s.description AS s_description, s.enabled AS s_enabled,
       s.ping_timeout_ms AS s_ping_timeout_ms, s.poll_interval_sec AS s_poll_interval_sec,
       s.created_at AS s_created_at, s.updated_at AS s_updated_at, s.deleted_at AS s_deleted_at
FROM hosts h
JOIN services s ON h.service_id = s.id
WHERE h.deleted_at IS NULL AND s.deleted_at IS NULL
ORDER BY h.service_id ASC, h.sort_order ASC, h.created_at ASC;

-- name: UpdateHost :exec
UPDATE hosts
SET value = $2, sort_order = $3, enabled = $4, updated_at = $5
WHERE id = $1 AND deleted_at IS NULL;

-- name: DeleteHost :exec
UPDATE hosts SET deleted_at = NOW() WHERE id = $1;
