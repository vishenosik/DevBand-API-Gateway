-- name: CreateCheckResult :one
INSERT INTO check_results (
    id, service_id, host_id, endpoint_id, check_run_id, url, status,
    http_status_code, response_body, latency_ms, error_message, checked_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
RETURNING *;

-- name: GetLatestCheckResultsByServiceId :many
SELECT id, service_id, host_id, endpoint_id, check_run_id, url, status,
       http_status_code, response_body, latency_ms, error_message, checked_at
FROM check_results
WHERE service_id = $1
ORDER BY checked_at DESC
LIMIT $2;

-- name: DeleteStaleCheckResults :execrows
DELETE FROM check_results
WHERE checked_at < sqlc.arg('older_than');

-- name: GetAvailabilityBuckets :many
WITH runs AS (
  SELECT
    cr.service_id,
    cr.check_run_id,
    MIN(cr.checked_at) AS checked_at,
    COUNT(*)::int AS total,
    COUNT(*) FILTER (WHERE cr.status = 'ok')::int AS ok,
    AVG(cr.latency_ms) FILTER (WHERE cr.status = 'ok' AND cr.latency_ms IS NOT NULL) AS avg_latency,
    MAX(cr.latency_ms) FILTER (WHERE cr.status = 'ok') AS max_latency
  FROM check_results cr
  WHERE cr.service_id = ANY(sqlc.arg('service_ids')::uuid[])
    AND cr.checked_at >= sqlc.arg('from_time')
    AND cr.checked_at < sqlc.arg('to_time')
  GROUP BY cr.service_id, cr.check_run_id
),
agg AS (
  SELECT
    r.service_id,
    CAST(to_timestamp(FLOOR(EXTRACT(EPOCH FROM r.checked_at) / sqlc.arg('bucket_sec')::float) * sqlc.arg('bucket_sec')::float) AS timestamptz) AS bucket_start,
    COUNT(*)::int AS run_total,
    COUNT(*) FILTER (WHERE r.ok = r.total AND r.total > 0)::int AS run_healthy,
    COUNT(*) FILTER (WHERE r.ok > 0 AND r.ok < r.total)::int AS run_degraded,
    COUNT(*) FILTER (WHERE r.ok = 0 AND r.total > 0)::int AS run_down,
    CAST(AVG(r.avg_latency) AS integer) AS latency_avg,
    CAST(MAX(r.max_latency) AS integer) AS latency_max
  FROM runs r
  GROUP BY r.service_id, bucket_start
)
SELECT
  a.service_id,
  a.bucket_start,
  a.run_total,
  a.run_healthy,
  a.run_degraded,
  a.run_down,
  b.latency_avg,
  b.latency_max
FROM agg a
LEFT JOIN agg b
  ON a.service_id = b.service_id
 AND a.bucket_start = b.bucket_start
ORDER BY a.service_id, a.bucket_start;
