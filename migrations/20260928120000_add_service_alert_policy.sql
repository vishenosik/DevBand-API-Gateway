-- +goose Up
ALTER TABLE services
    ADD COLUMN alerts_muted BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN alerts_muted_until TIMESTAMPTZ,
    ADD COLUMN alert_after_failures INTEGER NOT NULL DEFAULT 1;

ALTER TABLE services
    ADD CONSTRAINT services_alert_after_failures_check CHECK (alert_after_failures >= 1);

CREATE TABLE alert_states (
    service_id UUID PRIMARY KEY REFERENCES services (id) ON DELETE CASCADE,
    incident_status TEXT,
    notified_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE IF EXISTS alert_states;

ALTER TABLE services
    DROP CONSTRAINT IF EXISTS services_alert_after_failures_check;

ALTER TABLE services
    DROP COLUMN IF EXISTS alert_after_failures,
    DROP COLUMN IF EXISTS alerts_muted_until,
    DROP COLUMN IF EXISTS alerts_muted;
