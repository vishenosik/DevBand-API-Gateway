-- name: GetSetting :one
SELECT
    id,
    data,
    created_at,
    updated_at
FROM settings
WHERE id = $1;

-- name: UpsertSetting :one
INSERT INTO settings (
    id,
    data,
    created_at,
    updated_at
)
VALUES (
    $1,
    $2,
    NOW(),
    NOW()
)
ON CONFLICT (id) DO UPDATE
SET
    data = EXCLUDED.data,
    updated_at = NOW()
RETURNING
    id,
    data,
    created_at,
    updated_at;
