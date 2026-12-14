-- name: UpsertPushSubscription :one
INSERT INTO push_subscriptions (id, endpoint, p256dh, auth, user_agent, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (endpoint) DO UPDATE
SET
    p256dh = EXCLUDED.p256dh,
    auth = EXCLUDED.auth,
    user_agent = EXCLUDED.user_agent,
    updated_at = EXCLUDED.updated_at
RETURNING *;

-- name: DeletePushSubscriptionByEndpoint :exec
DELETE FROM push_subscriptions
WHERE endpoint = $1;

-- name: ListPushSubscriptions :many
SELECT *
FROM push_subscriptions
ORDER BY created_at ASC;

-- name: GetPushSubscriptionByEndpoint :one
SELECT *
FROM push_subscriptions
WHERE endpoint = $1;
