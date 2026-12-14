-- name: UpsertAlertState :one
INSERT INTO alert_states (service_id, incident_status, notified_at, updated_at)
VALUES ($1, $2, $3, $4)
ON CONFLICT (service_id) DO UPDATE
SET
    incident_status = EXCLUDED.incident_status,
    notified_at = EXCLUDED.notified_at,
    updated_at = EXCLUDED.updated_at
RETURNING *;

-- name: GetAlertStateByServiceId :one
SELECT service_id, incident_status, notified_at, updated_at
FROM alert_states
WHERE service_id = $1;

-- name: DeleteAlertState :exec
DELETE FROM alert_states
WHERE service_id = $1;
