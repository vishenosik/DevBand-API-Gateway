-- +goose NO TRANSACTION

-- +goose Up
ALTER TYPE telegram_template_purpose ADD VALUE IF NOT EXISTS 'duty_reminder';

CREATE TYPE duty_member_role AS ENUM ('dev', 'qa');
CREATE TYPE duty_entry_kind AS ENUM ('duty', 'vacation');

CREATE TABLE duty_members (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  display_name VARCHAR(255) NOT NULL,
  telegram_username VARCHAR(64),
  role duty_member_role NOT NULL,
  enabled BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  deleted_at TIMESTAMPTZ
);

CREATE TABLE duty_entries (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  member_id UUID NOT NULL REFERENCES duty_members(id),
  on_date DATE NOT NULL,
  kind duty_entry_kind NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (member_id, on_date, kind)
);
CREATE INDEX duty_entries_on_date_idx ON duty_entries (on_date);

CREATE TABLE duty_holidays (
  on_date DATE PRIMARY KEY,
  name VARCHAR(255) NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO telegram_templates (purpose, name, body)
VALUES (
    'duty_reminder',
    'duty_reminder',
    E'🔔 Дежурство на {{.DateLabel}}\n{{range .Assignments}}\n• {{.RoleLabel}}: {{.TelegramMention}} ({{.DisplayName}})\n{{- end}}'
)
ON CONFLICT (purpose) DO NOTHING;

INSERT INTO duty_members (display_name, telegram_username, role, enabled)
VALUES
    ('Карпов Максим Андреевич', NULL, 'dev', TRUE),
    ('Кузнецов Никита Александрович', NULL, 'dev', TRUE),
    ('Санталов Никита Александрович', NULL, 'qa', TRUE);

-- +goose Down
DELETE FROM telegram_templates WHERE purpose = 'duty_reminder';

DROP TABLE IF EXISTS duty_entries;
DROP TABLE IF EXISTS duty_holidays;
DROP TABLE IF EXISTS duty_members;
DROP TYPE IF EXISTS duty_entry_kind;
DROP TYPE IF EXISTS duty_member_role;
