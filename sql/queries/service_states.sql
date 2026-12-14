-- name: UpsertServiceState :exec
INSERT INTO service_states (
    service_id, status, last_check_at, last_success_at, last_failure_at,
    active_host_id, active_endpoint_id, consecutive_failures, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (service_id) DO UPDATE SET
    status = EXCLUDED.status,
    last_check_at = EXCLUDED.last_check_at,
    last_success_at = EXCLUDED.last_success_at,
    last_failure_at = EXCLUDED.last_failure_at,
    active_host_id = EXCLUDED.active_host_id,
    active_endpoint_id = EXCLUDED.active_endpoint_id,
    consecutive_failures = EXCLUDED.consecutive_failures,
    updated_at = EXCLUDED.updated_at;

-- name: GetServiceStateByServiceId :one
SELECT service_id, status, last_check_at, last_success_at, last_failure_at,
       active_host_id, active_endpoint_id, consecutive_failures, updated_at
FROM service_states
WHERE service_id = $1;

-- name: GetAllServiceStates :many
SELECT service_id, status, last_check_at, last_success_at, last_failure_at,
       active_host_id, active_endpoint_id, consecutive_failures, updated_at
FROM service_states;
