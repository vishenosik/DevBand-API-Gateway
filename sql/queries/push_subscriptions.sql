-- name: UpsertPushSubscription :one
INSERT INTO push_subscriptions (id, endpoint, p256dh, auth, user_agent, notify_subscription_id, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (endpoint) DO UPDATE
SET
    p256dh = EXCLUDED.p256dh,
    auth = EXCLUDED.auth,
    user_agent = EXCLUDED.user_agent,
    notify_subscription_id = COALESCE(EXCLUDED.notify_subscription_id, push_subscriptions.notify_subscription_id),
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

-- name: SetPushNotifySubscriptionID :exec
UPDATE push_subscriptions
SET
    notify_subscription_id = $2,
    updated_at = now()
WHERE endpoint = $1;
