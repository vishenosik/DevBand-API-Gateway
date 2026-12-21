-- name: GetInstanceBranding :one
SELECT
    id,
    service_name,
    logo_content_type,
    logo_bytes,
    favicon_content_type,
    favicon_bytes,
    created_at,
    updated_at
FROM instance_branding
WHERE id = TRUE;

-- name: UpsertInstanceBranding :one
INSERT INTO instance_branding (
    id,
    service_name,
    logo_content_type,
    logo_bytes,
    favicon_content_type,
    favicon_bytes,
    created_at,
    updated_at
)
VALUES (
    TRUE,
    $1,
    $2,
    $3,
    $4,
    $5,
    NOW(),
    NOW()
)
ON CONFLICT (id) DO UPDATE
SET
    service_name = EXCLUDED.service_name,
    logo_content_type = EXCLUDED.logo_content_type,
    logo_bytes = EXCLUDED.logo_bytes,
    favicon_content_type = EXCLUDED.favicon_content_type,
    favicon_bytes = EXCLUDED.favicon_bytes,
    updated_at = NOW()
RETURNING
    id,
    service_name,
    logo_content_type,
    logo_bytes,
    favicon_content_type,
    favicon_bytes,
    created_at,
    updated_at;
