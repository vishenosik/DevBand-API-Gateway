-- +goose Up
ALTER TABLE endpoints
    ADD COLUMN expected_http_status_codes INTEGER[] NOT NULL DEFAULT '{200}';

ALTER TABLE endpoints
    ADD CONSTRAINT endpoints_expected_http_status_codes_not_empty
    CHECK (cardinality(expected_http_status_codes) > 0);

-- +goose Down
ALTER TABLE endpoints
    DROP CONSTRAINT IF EXISTS endpoints_expected_http_status_codes_not_empty;

ALTER TABLE endpoints
    DROP COLUMN IF EXISTS expected_http_status_codes;
