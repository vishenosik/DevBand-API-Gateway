-- +goose Up
CREATE TABLE service_groups (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX service_groups_name_alive_uidx ON service_groups (name) WHERE deleted_at IS NULL;

ALTER TABLE services ADD COLUMN group_id UUID REFERENCES service_groups (id) ON DELETE SET NULL;
CREATE INDEX services_group_id_alive_idx ON services (group_id) WHERE deleted_at IS NULL AND group_id IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS services_group_id_alive_idx;
ALTER TABLE services DROP COLUMN IF EXISTS group_id;
DROP TABLE IF EXISTS service_groups;
