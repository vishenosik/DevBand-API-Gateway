-- +goose Up
CREATE TYPE telegram_chat_type AS ENUM ('private', 'group', 'supergroup', 'channel');
CREATE TYPE telegram_template_purpose AS ENUM ('status_changed');

CREATE TABLE telegram_chats (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    chat_id BIGINT NOT NULL UNIQUE,
    title VARCHAR(512),
    chat_type telegram_chat_type,
    username VARCHAR(255),
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX telegram_chats_enabled_deleted_at_idx ON telegram_chats (enabled, deleted_at);

CREATE TABLE telegram_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    purpose telegram_template_purpose NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL UNIQUE,
    body TEXT NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

INSERT INTO telegram_templates (purpose, name, body)
VALUES (
    'status_changed',
    'status_changed',
    E'{{- if .IsRecovery -}}\n✅ {{.ServiceName}}: восстановлен ({{.PreviousStatus}} → {{.Status}})\n{{- else -}}\n⚠️ {{.ServiceName}}: {{.PreviousStatus}} → {{.Status}} ({{.Severity}})\n{{- if .FailedProbes }}\nНедоступно: {{.FailedProbesList}}\n{{- end }}\n{{- if .ActiveProbe }}\nАктивная проба: {{.ActiveProbe}}\n{{- end }}\n{{- end }}\nПроверка: {{.CheckedAt.Format "2006-01-02 15:04:05 MST"}}'
);

-- +goose Down
DROP TABLE IF EXISTS telegram_templates;
DROP TABLE IF EXISTS telegram_chats;
DROP TYPE IF EXISTS telegram_template_purpose;
DROP TYPE IF EXISTS telegram_chat_type;
