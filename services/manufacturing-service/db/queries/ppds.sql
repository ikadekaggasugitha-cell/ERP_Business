-- PP/DS queries: MTO work orders, co-products, repetitive backflush,
-- finite capacity schedules.

-- name: CreateMTOWorkOrder :one
INSERT INTO mfg.work_order (
    organization_id, wo_no, product_item_id, bom_id, planned_qty, sales_order_ref,
    order_type, sales_order_id, sales_order_line_id, pegged_customer_id, backflush,
    correlation_id, created_by
) VALUES ($1, $2, $3, $4, $5, $6, 'MTO', $7, $8, $9, $10, $11, $12)
RETURNING id, status, row_version;

-- name: GetMTOWorkOrder :one
SELECT id, organization_id, wo_no, product_item_id, bom_id, planned_qty, produced_qty, status,
       sales_order_ref, order_type, sales_order_id, sales_order_line_id, pegged_customer_id,
       backflush, scheduled_start, scheduled_end, row_version
FROM mfg.work_order
WHERE id = $1 AND deleted_at IS NULL;

-- name: ScheduleWorkOrder :one
UPDATE mfg.work_order
SET scheduled_start = sqlc.arg(scheduled_start), scheduled_end = sqlc.arg(scheduled_end),
    updated_by = sqlc.arg(updated_by)
WHERE id = sqlc.arg(id) AND row_version = sqlc.arg(row_version) AND deleted_at IS NULL
RETURNING id, scheduled_start, scheduled_end, row_version;

-- name: CreateBomCoProduct :one
INSERT INTO mfg.bom_co_product (
    organization_id, bom_id, item_id, co_product_type, quantity, uom, cost_share_pct, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id, row_version;

-- name: ListBomCoProducts :many
SELECT id, organization_id, bom_id, item_id, co_product_type, quantity, uom, cost_share_pct, row_version
FROM mfg.bom_co_product
WHERE bom_id = $1 AND deleted_at IS NULL
ORDER BY item_id;

-- name: SumBomCoProductShare :one
SELECT COALESCE(SUM(cost_share_pct), 0)::numeric(9,4) AS total_share
FROM mfg.bom_co_product
WHERE bom_id = $1 AND deleted_at IS NULL;

-- name: CreateRepetitiveOrder :one
INSERT INTO mfg.repetitive_order (
    organization_id, rep_no, product_item_id, bom_id, work_center_id, planned_qty,
    backflush, start_date, end_date, correlation_id, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING id, status, row_version;

-- name: GetRepetitiveOrder :one
SELECT id, organization_id, rep_no, product_item_id, bom_id, work_center_id, planned_qty,
       produced_qty, backflush, start_date, end_date, status, correlation_id, row_version
FROM mfg.repetitive_order
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListRepetitiveOrders :many
SELECT id, organization_id, rep_no, product_item_id, bom_id, work_center_id, planned_qty,
       produced_qty, backflush, start_date, end_date, status, correlation_id, row_version
FROM mfg.repetitive_order
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountRepetitiveOrders :one
SELECT count(*)
FROM mfg.repetitive_order
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status));

-- name: BackflushRepetitiveOrder :one
UPDATE mfg.repetitive_order
SET produced_qty = produced_qty + sqlc.arg(qty),
    status = CASE WHEN produced_qty + sqlc.arg(qty) >= planned_qty THEN 'Completed' ELSE 'InProduction' END,
    updated_by = sqlc.arg(updated_by)
WHERE id = sqlc.arg(id) AND row_version = sqlc.arg(row_version)
  AND status IN ('Planned', 'Released', 'InProduction') AND deleted_at IS NULL
  AND produced_qty + sqlc.arg(qty) <= planned_qty
RETURNING id, produced_qty, status, row_version;

-- name: GetWorkCenterByID :one
SELECT id, organization_id, code, name, capacity_hours_per_day, hourly_rate, is_active, row_version
FROM mfg.work_center
WHERE id = $1 AND deleted_at IS NULL;

-- name: CreateCapacitySchedule :one
INSERT INTO mfg.capacity_schedule (
    organization_id, work_center_id, work_order_id, operation_name, step_no,
    start_time, end_time, required_hours, sequence, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING id, row_version;

-- name: ListCapacitySchedules :many
SELECT id, organization_id, work_center_id, work_order_id, operation_name, step_no,
       start_time, end_time, required_hours, sequence, row_version
FROM mfg.capacity_schedule
WHERE work_center_id = $1 AND deleted_at IS NULL
ORDER BY start_time, sequence
LIMIT $2 OFFSET $3;

-- name: CountCapacitySchedules :one
SELECT count(*)
FROM mfg.capacity_schedule
WHERE work_center_id = $1 AND deleted_at IS NULL;

-- name: ListBusyCapacityWindows :many
SELECT start_time, end_time
FROM mfg.capacity_schedule
WHERE work_center_id = $1 AND deleted_at IS NULL AND end_time > $2
ORDER BY start_time;
