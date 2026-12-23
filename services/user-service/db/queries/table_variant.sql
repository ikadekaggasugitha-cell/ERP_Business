-- name: ListTableVariants :many
SELECT id, organization_id, user_ref, table_key, name, filters, columns, sort, is_default,
       created_at, created_by, updated_at, updated_by, deleted_at, row_version
FROM usr.table_variant
WHERE organization_id = $1
  AND user_ref = $2
  AND deleted_at IS NULL
  AND (sqlc.narg(table_key)::text IS NULL OR table_key = sqlc.narg(table_key)::text)
ORDER BY table_key, is_default DESC, name;

-- name: GetTableVariant :one
SELECT id, organization_id, user_ref, table_key, name, filters, columns, sort, is_default,
       created_at, created_by, updated_at, updated_by, deleted_at, row_version
FROM usr.table_variant
WHERE id = $1 AND organization_id = $2 AND user_ref = $3 AND deleted_at IS NULL;

-- name: ClearDefaultTableVariants :exec
UPDATE usr.table_variant
SET is_default = false, updated_by = $4
WHERE organization_id = $1 AND user_ref = $2 AND table_key = $3
  AND is_default = true AND deleted_at IS NULL
  AND (sqlc.narg(exclude_id)::uuid IS NULL OR id <> sqlc.narg(exclude_id)::uuid);

-- name: CreateTableVariant :one
INSERT INTO usr.table_variant (
    organization_id, user_ref, table_key, name, filters, columns, sort, is_default, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
)
RETURNING id, organization_id, user_ref, table_key, name, filters, columns, sort, is_default,
          created_at, created_by, updated_at, updated_by, deleted_at, row_version;

-- name: UpdateTableVariant :one
UPDATE usr.table_variant
SET name = $4, filters = $5, columns = $6, sort = $7, is_default = $8, updated_by = $9
WHERE id = $1 AND organization_id = $2 AND user_ref = $3
  AND row_version = $10 AND deleted_at IS NULL
RETURNING id, organization_id, user_ref, table_key, name, filters, columns, sort, is_default,
          created_at, created_by, updated_at, updated_by, deleted_at, row_version;

-- name: DeleteTableVariant :execrows
UPDATE usr.table_variant
SET deleted_at = now(), updated_by = $5
WHERE id = $1 AND organization_id = $2 AND user_ref = $3
  AND row_version = $4 AND deleted_at IS NULL;
