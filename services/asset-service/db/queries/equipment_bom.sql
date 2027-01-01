-- Equipment BOM.

-- name: CreateEquipmentBOM :one
INSERT INTO ast.equipment_bom (
    organization_id, parent_asset_id, bom_no, description, status, created_by
) VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, parent_asset_id, bom_no, description, status, row_version;

-- name: CreateEquipmentBOMLine :exec
INSERT INTO ast.equipment_bom_line (
    organization_id, bom_id, line_no, component_asset_id, component_item_id,
    quantity, uom, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: GetEquipmentBOM :one
SELECT id, organization_id, parent_asset_id, bom_no, description, status, row_version
FROM ast.equipment_bom
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListEquipmentBOMLines :many
SELECT id, organization_id, bom_id, line_no, component_asset_id, component_item_id,
       quantity, uom, row_version
FROM ast.equipment_bom_line
WHERE bom_id = $1 AND deleted_at IS NULL
ORDER BY line_no;

-- name: ListEquipmentBOMs :many
SELECT id, organization_id, parent_asset_id, bom_no, description, status, row_version
FROM ast.equipment_bom
WHERE deleted_at IS NULL
  AND (sqlc.narg('parent_asset_id')::uuid IS NULL OR parent_asset_id = sqlc.narg('parent_asset_id'))
  AND (sqlc.narg('status')::varchar IS NULL OR status = sqlc.narg('status'))
ORDER BY bom_no
LIMIT $1 OFFSET $2;

-- name: CountEquipmentBOMs :one
SELECT count(*) FROM ast.equipment_bom
WHERE deleted_at IS NULL
  AND (sqlc.narg('parent_asset_id')::uuid IS NULL OR parent_asset_id = sqlc.narg('parent_asset_id'))
  AND (sqlc.narg('status')::varchar IS NULL OR status = sqlc.narg('status'));

-- name: UpdateEquipmentBOM :one
UPDATE ast.equipment_bom
SET description = $3, status = $4, updated_by = $5
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL
RETURNING row_version;

-- name: SoftDeleteEquipmentBOM :execrows
UPDATE ast.equipment_bom
SET deleted_at = now(), updated_by = $3
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL;
