-- +goose Up
CREATE TABLE settings (
    id TEXT PRIMARY KEY CHECK (id <> ''),
    data JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO settings (id, data)
VALUES ('branding', '{"service_name": "DevBand"}'::jsonb);

-- +goose Down
DROP TABLE IF EXISTS settings;
