-- +goose Up
ALTER TABLE services DROP CONSTRAINT IF EXISTS services_name_key;

CREATE INDEX IF NOT EXISTS services_name_alive_idx ON services (name) WHERE deleted_at IS NULL;

-- +goose Down
DROP INDEX IF EXISTS services_name_alive_idx;

ALTER TABLE services ADD CONSTRAINT services_name_key UNIQUE (name);
