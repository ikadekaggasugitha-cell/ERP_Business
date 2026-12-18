-- name: ListActiveDocumentSplitRules :many
SELECT account_id, clearing_account_id
FROM gl.document_split_rule
WHERE organization_id = $1 AND is_active = TRUE AND deleted_at IS NULL
ORDER BY account_id;

-- name: ListDocumentSplitRules :many
SELECT id, organization_id, account_id, clearing_account_id, is_active, row_version
FROM gl.document_split_rule
WHERE deleted_at IS NULL
ORDER BY account_id
LIMIT $1 OFFSET $2;

-- name: CountDocumentSplitRules :one
SELECT count(*)::bigint AS total
FROM gl.document_split_rule
WHERE deleted_at IS NULL;

-- name: GetDocumentSplitRule :one
SELECT id, organization_id, account_id, clearing_account_id, is_active, row_version
FROM gl.document_split_rule
WHERE id = $1 AND deleted_at IS NULL;

-- name: CreateDocumentSplitRule :one
INSERT INTO gl.document_split_rule (
    organization_id, account_id, clearing_account_id, is_active, created_by
) VALUES (
    $1, $2, $3, $4, $5
)
RETURNING id, organization_id, account_id, clearing_account_id, is_active, row_version;

-- name: UpdateDocumentSplitRule :execrows
UPDATE gl.document_split_rule
SET clearing_account_id = $2,
    is_active = $3,
    updated_by = $4
WHERE id = $1 AND row_version = $5 AND deleted_at IS NULL;

-- name: SoftDeleteDocumentSplitRule :execrows
UPDATE gl.document_split_rule
SET deleted_at = now(),
    updated_by = $3
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL;
