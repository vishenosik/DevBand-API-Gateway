-- name: UpsertTelegramChat :one
INSERT INTO telegram_chats (id, chat_id, title, chat_type, username, enabled, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (chat_id) DO UPDATE
SET
    title = EXCLUDED.title,
    chat_type = EXCLUDED.chat_type,
    username = EXCLUDED.username,
    enabled = EXCLUDED.enabled,
    updated_at = EXCLUDED.updated_at,
    deleted_at = NULL
RETURNING *;

-- name: GetTelegramChatByChatId :one
SELECT id, chat_id, title, chat_type, username, enabled, created_at, updated_at, deleted_at
FROM telegram_chats
WHERE chat_id = $1 AND deleted_at IS NULL;

-- name: GetTelegramChatById :one
SELECT id, chat_id, title, chat_type, username, enabled, created_at, updated_at, deleted_at
FROM telegram_chats
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListTelegramChats :many
SELECT id, chat_id, title, chat_type, username, enabled, created_at, updated_at, deleted_at
FROM telegram_chats
WHERE deleted_at IS NULL
ORDER BY created_at ASC;

-- name: ListEnabledTelegramChats :many
SELECT id, chat_id, title, chat_type, username, enabled, created_at, updated_at, deleted_at
FROM telegram_chats
WHERE enabled = TRUE AND deleted_at IS NULL
ORDER BY created_at ASC;

-- name: UpdateTelegramChatEnabled :one
UPDATE telegram_chats
SET enabled = $2, updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: DeleteTelegramChat :exec
UPDATE telegram_chats SET deleted_at = NOW(), enabled = FALSE, updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL;

-- name: DisableTelegramChatByChatId :exec
UPDATE telegram_chats
SET enabled = FALSE, updated_at = NOW()
WHERE chat_id = $1 AND deleted_at IS NULL;

-- name: GetTelegramTemplateByPurpose :one
SELECT id, purpose, name, body, enabled, created_at, updated_at, deleted_at
FROM telegram_templates
WHERE purpose = $1 AND deleted_at IS NULL;

-- name: ListTelegramTemplates :many
SELECT id, purpose, name, body, enabled, created_at, updated_at, deleted_at
FROM telegram_templates
WHERE deleted_at IS NULL
ORDER BY purpose ASC;

-- name: UpsertTelegramTemplate :one
INSERT INTO telegram_templates (id, purpose, name, body, enabled, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (purpose) DO UPDATE
SET
    name = EXCLUDED.name,
    body = EXCLUDED.body,
    enabled = EXCLUDED.enabled,
    updated_at = EXCLUDED.updated_at,
    deleted_at = NULL
RETURNING *;
