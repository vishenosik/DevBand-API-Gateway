-- name: CreateEndpoint :one
INSERT INTO endpoints (id, service_id, name, path, enabled, expected_http_status_codes, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetEndpointById :one
SELECT e.id, e.service_id, e.name, e.path, e.enabled, e.expected_http_status_codes, e.created_at, e.updated_at, e.deleted_at,
       s.id AS s_id, s.name AS s_name, s.description AS s_description, s.enabled AS s_enabled,
       s.ping_timeout_ms AS s_ping_timeout_ms, s.poll_interval_sec AS s_poll_interval_sec,
       s.created_at AS s_created_at, s.updated_at AS s_updated_at, s.deleted_at AS s_deleted_at
FROM endpoints e
JOIN services s ON e.service_id = s.id
WHERE e.id = $1 AND e.deleted_at IS NULL AND s.deleted_at IS NULL;

-- name: GetEndpointsByServiceId :many
SELECT id, service_id, name, path, enabled, created_at, updated_at, deleted_at, expected_http_status_codes
FROM endpoints
WHERE service_id = $1 AND deleted_at IS NULL
ORDER BY created_at ASC;

-- name: GetAllEndpoints :many
SELECT e.id, e.service_id, e.name, e.path, e.enabled, e.expected_http_status_codes, e.created_at, e.updated_at, e.deleted_at,
       s.id AS s_id, s.name AS s_name, s.description AS s_description, s.enabled AS s_enabled,
       s.ping_timeout_ms AS s_ping_timeout_ms, s.poll_interval_sec AS s_poll_interval_sec,
       s.created_at AS s_created_at, s.updated_at AS s_updated_at, s.deleted_at AS s_deleted_at
FROM endpoints e
JOIN services s ON e.service_id = s.id
WHERE e.deleted_at IS NULL AND s.deleted_at IS NULL
ORDER BY e.created_at DESC;

-- name: UpdateEndpoint :exec
UPDATE endpoints
SET name = $2, path = $3, enabled = $4, expected_http_status_codes = $5, updated_at = $6
WHERE id = $1 AND deleted_at IS NULL;

-- name: DeleteEndpoint :exec
UPDATE endpoints SET deleted_at = NOW() WHERE id = $1;
