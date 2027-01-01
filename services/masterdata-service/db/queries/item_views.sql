-- name: CreateItemView :one
INSERT INTO md.item_plant_view (
    organization_id, item_id, view_scope, plant_id, sales_org_id, warehouse_id,
    mrp_type, procurement_type, lead_time_days, safety_stock, storage_group, price_group, is_active, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10, $11, $12, $13, $14
)
RETURNING id, row_version, created_at;

-- name: GetItemView :one
SELECT id, organization_id, item_id, view_scope, plant_id, sales_org_id, warehouse_id,
       mrp_type, procurement_type, lead_time_days, safety_stock, storage_group, price_group,
       is_active, row_version
FROM md.item_plant_view
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListItemViews :many
SELECT id, organization_id, item_id, view_scope, plant_id, sales_org_id, warehouse_id,
       mrp_type, procurement_type, lead_time_days, safety_stock, storage_group, price_group,
       is_active, row_version
FROM md.item_plant_view
WHERE item_id = $1 AND deleted_at IS NULL
  AND (sqlc.narg(view_scope)::text IS NULL OR view_scope = sqlc.narg(view_scope)::text)
ORDER BY view_scope, created_at;

-- name: DeleteItemView :execrows
UPDATE md.item_plant_view
SET deleted_at = now(), updated_by = $3
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL;

-- name: CreateItemVariantCharacteristic :one
INSERT INTO md.item_variant_characteristic (
    organization_id, item_id, characteristic_name, characteristic_value, is_active, created_by
) VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, row_version, created_at;

-- name: GetItemVariantCharacteristic :one
SELECT id, organization_id, item_id, characteristic_name, characteristic_value, is_active, row_version
FROM md.item_variant_characteristic
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListItemVariantCharacteristics :many
SELECT id, organization_id, item_id, characteristic_name, characteristic_value, is_active, row_version
FROM md.item_variant_characteristic
WHERE item_id = $1 AND deleted_at IS NULL
ORDER BY characteristic_name, characteristic_value;

-- name: DeleteItemVariantCharacteristic :execrows
UPDATE md.item_variant_characteristic
SET deleted_at = now(), updated_by = $3
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL;

-- name: CreateItemUOMRow :one
INSERT INTO md.item_uom (
    organization_id, item_id, uom_code, conversion_to_base, is_base, created_by
) VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, row_version, created_at;

-- name: GetItemUOMByCode :one
SELECT id, item_id, uom_code, conversion_to_base, is_base, row_version
FROM md.item_uom
WHERE item_id = $1 AND uom_code = $2 AND deleted_at IS NULL;

-- name: ClearBaseItemUOM :exec
UPDATE md.item_uom SET is_base = false
WHERE item_id = $1 AND is_base = true AND deleted_at IS NULL;
