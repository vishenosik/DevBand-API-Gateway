-- +goose Up
CREATE TYPE service_status AS ENUM ('healthy', 'degraded', 'down', 'unknown');
CREATE TYPE check_status AS ENUM ('ok', 'timeout', 'error');

CREATE TABLE service_states (
    service_id UUID PRIMARY KEY REFERENCES services (id) ON DELETE CASCADE,
    status service_status NOT NULL DEFAULT 'unknown',
    last_check_at TIMESTAMPTZ,
    last_success_at TIMESTAMPTZ,
    last_failure_at TIMESTAMPTZ,
    active_host_id UUID REFERENCES hosts (id) ON DELETE SET NULL,
    active_endpoint_id UUID REFERENCES endpoints (id) ON DELETE SET NULL,
    consecutive_failures INTEGER NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE check_results (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    service_id UUID NOT NULL REFERENCES services (id) ON DELETE CASCADE,
    host_id UUID NOT NULL REFERENCES hosts (id) ON DELETE CASCADE,
    endpoint_id UUID NOT NULL REFERENCES endpoints (id) ON DELETE CASCADE,
    check_run_id UUID NOT NULL,
    url VARCHAR(1024) NOT NULL,
    status check_status NOT NULL,
    http_status_code INTEGER,
    response_body TEXT,
    latency_ms INTEGER,
    error_message TEXT,
    checked_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX check_results_service_id_checked_at_idx ON check_results (service_id, checked_at DESC);
CREATE INDEX check_results_service_id_check_run_id_idx ON check_results (service_id, check_run_id);
CREATE INDEX check_results_host_id_endpoint_id_checked_at_idx ON check_results (host_id, endpoint_id, checked_at DESC);

-- +goose Down
DROP TABLE IF EXISTS check_results;
DROP TABLE IF EXISTS service_states;
DROP TYPE IF EXISTS check_status;
DROP TYPE IF EXISTS service_status;
