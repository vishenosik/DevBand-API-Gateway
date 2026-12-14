-- name: CreateService :one
INSERT INTO services (
    id, name, description, enabled, ping_timeout_ms, poll_interval_sec, group_id,
    alerts_muted, alerts_muted_until, alert_after_failures, created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
RETURNING *;

-- name: GetServiceById :one
SELECT id, name, description, enabled, ping_timeout_ms, poll_interval_sec, created_at, updated_at, deleted_at, group_id,
       alerts_muted, alerts_muted_until, alert_after_failures
FROM services
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetServiceByName :one
SELECT id, name, description, enabled, ping_timeout_ms, poll_interval_sec, created_at, updated_at, deleted_at, group_id,
       alerts_muted, alerts_muted_until, alert_after_failures
FROM services
WHERE name = $1 AND deleted_at IS NULL
ORDER BY created_at DESC
LIMIT 1;

-- name: CountAliveServices :one
SELECT COUNT(*) FROM services WHERE deleted_at IS NULL;

-- name: GetAllServices :many
SELECT id, name, description, enabled, ping_timeout_ms, poll_interval_sec, created_at, updated_at, deleted_at, group_id,
       alerts_muted, alerts_muted_until, alert_after_failures
FROM services
WHERE deleted_at IS NULL
ORDER BY created_at DESC;

-- name: GetAllEnabledServices :many
SELECT id, name, description, enabled, ping_timeout_ms, poll_interval_sec, created_at, updated_at, deleted_at, group_id,
       alerts_muted, alerts_muted_until, alert_after_failures
FROM services
WHERE deleted_at IS NULL AND enabled = TRUE
ORDER BY created_at DESC;

-- name: GetServicesByGroupId :many
SELECT id, name, description, enabled, ping_timeout_ms, poll_interval_sec, created_at, updated_at, deleted_at, group_id,
       alerts_muted, alerts_muted_until, alert_after_failures
FROM services
WHERE deleted_at IS NULL AND group_id = $1
ORDER BY created_at DESC;

-- name: UpdateService :exec
UPDATE services
SET
    name = $2,
    description = $3,
    enabled = $4,
    ping_timeout_ms = $5,
    poll_interval_sec = $6,
    group_id = $7,
    alerts_muted = $8,
    alerts_muted_until = $9,
    alert_after_failures = $10,
    updated_at = $11
WHERE id = $1 AND deleted_at IS NULL;

-- name: ClearServiceGroupID :exec
UPDATE services
SET group_id = NULL, updated_at = NOW()
WHERE group_id = $1 AND deleted_at IS NULL;

-- name: DeleteService :exec
UPDATE services SET deleted_at = NOW() WHERE id = $1;
