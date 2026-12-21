-- +goose Up
CREATE TABLE instance_branding (
    id BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (id),
    service_name TEXT NOT NULL DEFAULT 'DevBand',
    logo_content_type TEXT,
    logo_bytes BYTEA,
    favicon_content_type TEXT,
    favicon_bytes BYTEA,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO instance_branding (id, service_name)
VALUES (TRUE, 'DevBand');

-- +goose Down
DROP TABLE IF EXISTS instance_branding;
