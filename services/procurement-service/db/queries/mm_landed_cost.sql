-- MM & Landed Cost queries: PIR, planned delivery costs, subcontract components, ERS.

-- name: CreatePurchasingInfoRecord :one
INSERT INTO pr.purchasing_info_record (
    organization_id, info_record_no, vendor_id, item_id, unit_price, currency_code,
    min_order_qty, lead_time_days, valid_from, valid_to, is_active, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
RETURNING id, row_version, created_at;

-- name: GetPurchasingInfoRecord :one
SELECT id, organization_id, info_record_no, vendor_id, item_id, unit_price, currency_code,
       min_order_qty, lead_time_days, valid_from, valid_to, is_active, row_version
FROM pr.purchasing_info_record
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListPurchasingInfoRecords :many
SELECT id, organization_id, info_record_no, vendor_id, item_id, unit_price, currency_code,
       min_order_qty, lead_time_days, valid_from, valid_to, is_active, row_version
FROM pr.purchasing_info_record
WHERE deleted_at IS NULL
  AND (sqlc.narg(vendor_id)::uuid IS NULL OR vendor_id = sqlc.narg(vendor_id))
  AND (sqlc.narg(item_id)::uuid IS NULL OR item_id = sqlc.narg(item_id))
ORDER BY created_at DESC, info_record_no DESC
LIMIT $1 OFFSET $2;

-- name: CountPurchasingInfoRecords :one
SELECT count(*)
FROM pr.purchasing_info_record
WHERE deleted_at IS NULL
  AND (sqlc.narg(vendor_id)::uuid IS NULL OR vendor_id = sqlc.narg(vendor_id))
  AND (sqlc.narg(item_id)::uuid IS NULL OR item_id = sqlc.narg(item_id));

-- name: DeletePurchasingInfoRecord :execrows
UPDATE pr.purchasing_info_record
SET deleted_at = now(), updated_by = $3
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL;

-- name: CreatePlannedDeliveryCost :one
INSERT INTO po.planned_delivery_cost (
    organization_id, purchase_order_id, cost_type, description, amount,
    allocation_method, currency_code, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id, row_version, created_at;

-- name: GetPlannedDeliveryCost :one
SELECT id, organization_id, purchase_order_id, cost_type, description, amount,
       allocation_method, currency_code, row_version
FROM po.planned_delivery_cost
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListPlannedDeliveryCosts :many
SELECT id, organization_id, purchase_order_id, cost_type, description, amount,
       allocation_method, currency_code, row_version
FROM po.planned_delivery_cost
WHERE purchase_order_id = $1 AND deleted_at IS NULL
ORDER BY created_at;

-- name: DeletePlannedDeliveryCost :execrows
UPDATE po.planned_delivery_cost
SET deleted_at = now(), updated_by = $3
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL;

-- name: CreateSubcontractComponent :one
INSERT INTO po.subcontract_component (
    organization_id, purchase_order_id, po_line_id, component_item_id,
    required_qty, issued_qty, created_by
) VALUES ($1, $2, $3, $4, $5, 0, $6)
RETURNING id, row_version, created_at;

-- name: GetSubcontractComponent :one
SELECT id, organization_id, purchase_order_id, po_line_id, component_item_id,
       required_qty, issued_qty, row_version
FROM po.subcontract_component
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListSubcontractComponents :many
SELECT id, organization_id, purchase_order_id, po_line_id, component_item_id,
       required_qty, issued_qty, row_version
FROM po.subcontract_component
WHERE purchase_order_id = $1 AND deleted_at IS NULL
ORDER BY created_at;

-- name: UpdateSubcontractComponentIssued :one
UPDATE po.subcontract_component
SET issued_qty = $3, updated_by = $4
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL
RETURNING issued_qty, row_version;

-- name: CreateERSSettlement :one
INSERT INTO po.ers_settlement (
    organization_id, purchase_order_id, document_no, base_amount,
    delivery_cost_amount, total_amount, currency_code, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id, document_no, base_amount, delivery_cost_amount, total_amount, currency_code, created_at;

-- name: GetERSSettlementByPO :one
SELECT id, organization_id, purchase_order_id, document_no, base_amount,
       delivery_cost_amount, total_amount, currency_code, created_at
FROM po.ers_settlement
WHERE purchase_order_id = $1;
