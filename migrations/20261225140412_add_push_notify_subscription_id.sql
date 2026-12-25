-- +goose Up
ALTER TABLE push_subscriptions
    ADD COLUMN notify_subscription_id UUID;

CREATE UNIQUE INDEX push_subscriptions_notify_subscription_id_idx
    ON push_subscriptions (notify_subscription_id)
    WHERE notify_subscription_id IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS push_subscriptions_notify_subscription_id_idx;
ALTER TABLE push_subscriptions
    DROP COLUMN IF EXISTS notify_subscription_id;
