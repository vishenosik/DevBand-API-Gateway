-- name: CreateWikiSection :one
INSERT INTO wiki_sections (
    id, parent_id, title, sort_order, created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetWikiSectionById :one
SELECT id, parent_id, title, sort_order, created_at, updated_at, deleted_at
FROM wiki_sections
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListAllSections :many
SELECT id, parent_id, title, sort_order, created_at, updated_at, deleted_at
FROM wiki_sections
WHERE deleted_at IS NULL
ORDER BY sort_order ASC, title ASC;

-- name: UpdateWikiSection :exec
UPDATE wiki_sections
SET
    parent_id = $2,
    title = $3,
    sort_order = $4,
    updated_at = $5
WHERE id = $1 AND deleted_at IS NULL;

-- name: DeleteWikiSection :exec
UPDATE wiki_sections SET deleted_at = NOW() WHERE id = $1;

-- name: DeleteWikiSectionsByIDs :exec
UPDATE wiki_sections SET deleted_at = NOW()
WHERE id = ANY($1::uuid[]) AND deleted_at IS NULL;

-- name: MaxSortOrderByParent :one
SELECT COALESCE(MAX(sort_order), -1)::int AS max_sort_order
FROM wiki_sections
WHERE parent_id IS NOT DISTINCT FROM $1 AND deleted_at IS NULL;

-- name: CreateWikiDocument :one
INSERT INTO wiki_documents (
    id, section_id, title, content, created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetDocumentById :one
SELECT id, section_id, title, content, created_at, updated_at, deleted_at
FROM wiki_documents
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListAllDocumentSummaries :many
SELECT id, section_id, title, updated_at
FROM wiki_documents
WHERE deleted_at IS NULL
ORDER BY title ASC;

-- name: UpdateWikiDocument :exec
UPDATE wiki_documents
SET
    title = $2,
    content = $3,
    updated_at = $4
WHERE id = $1 AND deleted_at IS NULL;

-- name: DeleteWikiDocument :exec
UPDATE wiki_documents SET deleted_at = NOW() WHERE id = $1;

-- name: DeleteWikiDocumentsBySectionIDs :exec
UPDATE wiki_documents SET deleted_at = NOW()
WHERE section_id = ANY($1::uuid[]) AND deleted_at IS NULL;
