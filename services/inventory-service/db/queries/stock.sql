-- sqlc queries for inventory-service (warehouses, stock_balance, stock_movement, stock_reservation, outbox, cache).

-- name: CreateWarehouse :one
INSERT INTO inv.warehouse (organization_id, code, name, organization_ref_id, created_by)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, code, name, organization_ref_id, row_version;

-- name: GetWarehouse :one
SELECT id, organization_id, code, name, organization_ref_id, row_version
FROM inv.warehouse
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListWarehouses :many
SELECT id, organization_id, code, name, organization_ref_id, row_version
FROM inv.warehouse
WHERE deleted_at IS NULL
ORDER BY code
LIMIT $1 OFFSET $2;

-- name: CountWarehouses :one
SELECT count(*)
FROM inv.warehouse
WHERE deleted_at IS NULL;

-- name: GetDefaultWarehouse :one
SELECT id, organization_id, code, name, organization_ref_id, row_version
FROM inv.warehouse
WHERE deleted_at IS NULL
ORDER BY created_at
LIMIT 1;

-- name: LockStockBalanceForItemWarehouse :one
SELECT id, organization_id, warehouse_id, item_id, on_hand_qty, reserved_qty, available_qty, avg_cost, row_version
FROM inv.stock_balance
WHERE organization_id = $1 AND warehouse_id = $2 AND item_id = $3 AND deleted_at IS NULL
FOR UPDATE;

-- name: LockBestStockBalanceForItem :one
SELECT id, organization_id, warehouse_id, item_id, on_hand_qty, reserved_qty, available_qty, avg_cost, row_version
FROM inv.stock_balance
WHERE organization_id = $1 AND item_id = $2 AND deleted_at IS NULL
ORDER BY (on_hand_qty - reserved_qty) DESC
LIMIT 1
FOR UPDATE;

-- name: UpsertReceiptBalance :one
INSERT INTO inv.stock_balance (
    organization_id, warehouse_id, item_id, on_hand_qty, reserved_qty, avg_cost, created_by
) VALUES ($1, $2, $3, $4, 0, $5, $6)
ON CONFLICT (organization_id, warehouse_id, item_id) DO UPDATE
SET on_hand_qty = inv.stock_balance.on_hand_qty + EXCLUDED.on_hand_qty,
    avg_cost = CASE
        WHEN EXCLUDED.avg_cost > 0 AND (inv.stock_balance.on_hand_qty + EXCLUDED.on_hand_qty) > 0
            THEN ROUND(((inv.stock_balance.on_hand_qty * inv.stock_balance.avg_cost) + (EXCLUDED.on_hand_qty * EXCLUDED.avg_cost)) / (inv.stock_balance.on_hand_qty + EXCLUDED.on_hand_qty), 4)
        WHEN EXCLUDED.avg_cost > 0 THEN EXCLUDED.avg_cost
        ELSE inv.stock_balance.avg_cost
    END,
    updated_by = $6
RETURNING id, warehouse_id, item_id, on_hand_qty, reserved_qty, available_qty, avg_cost, row_version;

-- name: ReserveStockBalance :one
UPDATE inv.stock_balance
SET reserved_qty = reserved_qty + $2,
    updated_by = $3
WHERE id = $1
  AND (on_hand_qty - reserved_qty) >= $2
  AND deleted_at IS NULL
RETURNING row_version;

-- name: ReleaseStockBalance :one
UPDATE inv.stock_balance
SET reserved_qty = GREATEST(reserved_qty - $2, 0),
    updated_by = $3
WHERE id = $1 AND deleted_at IS NULL
RETURNING row_version;

-- name: ConsumeReservedStockBalance :one
UPDATE inv.stock_balance
SET on_hand_qty = on_hand_qty - $2,
    reserved_qty = GREATEST(reserved_qty - $2, 0),
    updated_by = $3
WHERE id = $1 AND on_hand_qty >= $2 AND deleted_at IS NULL
RETURNING row_version;

-- name: DeductAvailableStockBalance :one
UPDATE inv.stock_balance
SET on_hand_qty = on_hand_qty - $2,
    updated_by = $3
WHERE id = $1
  AND (on_hand_qty - reserved_qty) >= $2
  AND deleted_at IS NULL
RETURNING row_version;

-- name: ListStockBalances :many
SELECT id, organization_id, warehouse_id, item_id, on_hand_qty, reserved_qty, available_qty, avg_cost, row_version
FROM inv.stock_balance
WHERE deleted_at IS NULL
  AND (sqlc.narg(warehouse_id)::uuid IS NULL OR warehouse_id = sqlc.narg(warehouse_id))
  AND (sqlc.narg(item_id)::uuid IS NULL OR item_id = sqlc.narg(item_id))
ORDER BY warehouse_id, item_id
LIMIT $1 OFFSET $2;

-- name: CountStockBalances :one
SELECT count(*)
FROM inv.stock_balance
WHERE deleted_at IS NULL
  AND (sqlc.narg(warehouse_id)::uuid IS NULL OR warehouse_id = sqlc.narg(warehouse_id))
  AND (sqlc.narg(item_id)::uuid IS NULL OR item_id = sqlc.narg(item_id));

-- name: CreateStockMovement :one
INSERT INTO inv.stock_movement (
    organization_id, movement_date, warehouse_id, item_id, movement_type,
    quantity, source_document_ref, correlation_id, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING id, movement_date, row_version;

-- name: GetStockMovement :one
SELECT id, organization_id, movement_date, warehouse_id, item_id, movement_type, quantity, source_document_ref, correlation_id, row_version
FROM inv.stock_movement
WHERE id = $1 AND movement_date = $2 AND deleted_at IS NULL;

-- name: ListStockMovements :many
SELECT id, organization_id, movement_date, warehouse_id, item_id, movement_type, quantity, source_document_ref, correlation_id, row_version
FROM inv.stock_movement
WHERE deleted_at IS NULL
  AND (sqlc.narg(warehouse_id)::uuid IS NULL OR warehouse_id = sqlc.narg(warehouse_id))
  AND (sqlc.narg(item_id)::uuid IS NULL OR item_id = sqlc.narg(item_id))
ORDER BY movement_date DESC, created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountStockMovements :one
SELECT count(*)
FROM inv.stock_movement
WHERE deleted_at IS NULL
  AND (sqlc.narg(warehouse_id)::uuid IS NULL OR warehouse_id = sqlc.narg(warehouse_id))
  AND (sqlc.narg(item_id)::uuid IS NULL OR item_id = sqlc.narg(item_id));

-- name: CreateReservation :one
INSERT INTO inv.stock_reservation (
    organization_id, item_id, warehouse_id, reserved_qty, sales_order_ref, created_by
) VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, status, row_version;

-- name: ReleaseReservation :one
UPDATE inv.stock_reservation
SET status = 'Released', updated_by = $3
WHERE id = $1 AND status = 'Reserved' AND row_version = $2 AND deleted_at IS NULL
RETURNING row_version;

-- name: IssueReservation :one
UPDATE inv.stock_reservation
SET status = 'Consumed', updated_by = $3
WHERE id = $1 AND status = 'Reserved' AND row_version = $2 AND deleted_at IS NULL
RETURNING row_version;

-- name: GetReservation :one
SELECT id, organization_id, item_id, warehouse_id, reserved_qty, sales_order_ref, status, row_version
FROM inv.stock_reservation
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListReservations :many
SELECT id, organization_id, item_id, warehouse_id, reserved_qty, sales_order_ref, status, row_version
FROM inv.stock_reservation
WHERE deleted_at IS NULL
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountReservations :one
SELECT count(*)
FROM inv.stock_reservation
WHERE deleted_at IS NULL;

-- name: InsertOutbox :exec
INSERT INTO inv.outbox (aggregate_type, aggregate_id, event_type, payload, organization_id, correlation_id)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: DrainOutbox :many
SELECT id, aggregate_type, aggregate_id, event_type, payload, organization_id, correlation_id, created_at
FROM inv.outbox
WHERE published_at IS NULL
ORDER BY created_at
LIMIT $1
FOR UPDATE SKIP LOCKED;

-- name: MarkOutboxPublished :exec
UPDATE inv.outbox SET published_at = now()
WHERE id = $1 AND created_at = $2;

-- name: MarkEventProcessed :execrows
INSERT INTO inv.processed_event (event_id, event_type)
VALUES ($1, $2)
ON CONFLICT (event_id) DO NOTHING;

-- name: UpsertMasterdataCache :exec
INSERT INTO inv.masterdata_cache (organization_id, party_id, code, name, party_type)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (organization_id, party_id) DO UPDATE
SET code = EXCLUDED.code, name = EXCLUDED.name, party_type = EXCLUDED.party_type, updated_at = now();

-- name: CreatePhysicalCount :one
INSERT INTO inv.physical_count (
    organization_id, count_no, warehouse_id, count_date, status, notes, created_by
) VALUES ($1, $2, $3, $4, 'Draft', $5, $6)
RETURNING id, status, row_version;

-- name: GetPhysicalCount :one
SELECT id, organization_id, count_no, warehouse_id, count_date, status, notes, created_by, row_version
FROM inv.physical_count
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListPhysicalCounts :many
SELECT id, organization_id, count_no, warehouse_id, count_date, status, notes, row_version
FROM inv.physical_count
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))
ORDER BY count_date DESC, created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountPhysicalCounts :one
SELECT count(*)
FROM inv.physical_count
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status));

-- name: ListBalancesByWarehouseForSnapshot :many
SELECT item_id, on_hand_qty
FROM inv.stock_balance
WHERE organization_id = $1 AND warehouse_id = $2 AND deleted_at IS NULL
ORDER BY item_id;

-- name: CreatePhysicalCountLine :exec
INSERT INTO inv.physical_count_line (
    organization_id, physical_count_id, item_id, system_qty, counted_qty, variance_qty, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (physical_count_id, item_id) DO NOTHING;

-- name: ListPhysicalCountLines :many
SELECT id, organization_id, physical_count_id, item_id, system_qty, counted_qty, variance_qty, row_version
FROM inv.physical_count_line
WHERE physical_count_id = $1 AND deleted_at IS NULL
ORDER BY item_id;

-- name: UpdatePhysicalCountLine :one
UPDATE inv.physical_count_line
SET counted_qty = $2,
    variance_qty = $3,
    updated_by = $4
WHERE physical_count_id = $1 AND item_id = $5 AND deleted_at IS NULL
RETURNING id;

-- name: MarkPhysicalCountStatus :one
UPDATE inv.physical_count
SET status = $3,
    updated_by = $4
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL
RETURNING status, row_version;

-- name: CreateStorageBin :one
INSERT INTO inv.storage_bin (
    organization_id, warehouse_id, code, zone, aisle, rack, bin_level, max_capacity, is_active, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING id, warehouse_id, code, zone, aisle, rack, bin_level, max_capacity, is_active, row_version;

-- name: ListStorageBins :many
SELECT id, organization_id, warehouse_id, code, zone, aisle, rack, bin_level, max_capacity, is_active, row_version
FROM inv.storage_bin
WHERE deleted_at IS NULL
  AND (sqlc.narg(warehouse_id)::uuid IS NULL OR warehouse_id = sqlc.narg(warehouse_id))
ORDER BY code ASC
LIMIT $1 OFFSET $2;

-- name: CountStorageBins :one
SELECT count(*) FROM inv.storage_bin
WHERE deleted_at IS NULL
  AND (sqlc.narg(warehouse_id)::uuid IS NULL OR warehouse_id = sqlc.narg(warehouse_id));

-- name: CreateStockBatch :one
INSERT INTO inv.stock_batch (
    organization_id, warehouse_id, storage_bin_id, item_id, batch_no, serial_no,
    manufacture_date, expiry_date, on_hand_qty, quarantine_qty, status, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
RETURNING id, warehouse_id, storage_bin_id, item_id, batch_no, serial_no, manufacture_date, expiry_date, on_hand_qty, quarantine_qty, status, row_version;

-- name: ListStockBatches :many
SELECT id, organization_id, warehouse_id, storage_bin_id, item_id, batch_no, serial_no,
       manufacture_date, expiry_date, on_hand_qty, quarantine_qty, status, row_version
FROM inv.stock_batch
WHERE deleted_at IS NULL
  AND (sqlc.narg(warehouse_id)::uuid IS NULL OR warehouse_id = sqlc.narg(warehouse_id))
  AND (sqlc.narg(item_id)::uuid IS NULL OR item_id = sqlc.narg(item_id))
ORDER BY expiry_date ASC NULLS LAST, created_at ASC
LIMIT $1 OFFSET $2;

-- name: CountStockBatches :one
SELECT count(*) FROM inv.stock_batch
WHERE deleted_at IS NULL
  AND (sqlc.narg(warehouse_id)::uuid IS NULL OR warehouse_id = sqlc.narg(warehouse_id))
  AND (sqlc.narg(item_id)::uuid IS NULL OR item_id = sqlc.narg(item_id));

-- name: ListPickableBatchesFEFO :many
SELECT id, warehouse_id, storage_bin_id, item_id, batch_no, expiry_date, on_hand_qty
FROM inv.stock_batch
WHERE organization_id = $1 AND warehouse_id = $2 AND item_id = $3
  AND status = 'Unrestricted' AND on_hand_qty > 0 AND deleted_at IS NULL
ORDER BY expiry_date ASC NULLS LAST, created_at ASC;

-- name: ListPickableBatchesFIFO :many
SELECT id, warehouse_id, storage_bin_id, item_id, batch_no, expiry_date, on_hand_qty
FROM inv.stock_batch
WHERE organization_id = $1 AND warehouse_id = $2 AND item_id = $3
  AND status = 'Unrestricted' AND on_hand_qty > 0 AND deleted_at IS NULL
ORDER BY created_at ASC, batch_no ASC;

-- name: UpdateStockBatchRelease :exec
UPDATE inv.stock_batch
SET on_hand_qty = on_hand_qty + $2,
    quarantine_qty = GREATEST(quarantine_qty - $3, 0),
    status = $4,
    updated_by = $5
WHERE id = $1 AND deleted_at IS NULL;

-- name: CreateInspectionPlan :one
INSERT INTO inv.inspection_plan (
    organization_id, code, item_id, inspection_stage, check_criteria, sample_size_pct, is_active, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id, code, item_id, inspection_stage, check_criteria, sample_size_pct, is_active, row_version;

-- name: ListInspectionPlans :many
SELECT id, organization_id, code, item_id, inspection_stage, check_criteria, sample_size_pct, is_active,
       skip_lot_enabled, skip_interval, consecutive_passed, row_version
FROM inv.inspection_plan
WHERE deleted_at IS NULL
ORDER BY code ASC
LIMIT $1 OFFSET $2;

-- name: CountInspectionPlans :one
SELECT count(*) FROM inv.inspection_plan WHERE deleted_at IS NULL;

-- name: CreateInspectionLot :one
INSERT INTO inv.inspection_lot (
    organization_id, lot_no, inspection_plan_id, warehouse_id, item_id, batch_id,
    source_document_ref, inspected_qty, status, usage_decision, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'Open', 'Pending', $9)
RETURNING id, lot_no, inspection_plan_id, warehouse_id, item_id, batch_id, source_document_ref,
          inspected_qty, passed_qty, rejected_qty, status, usage_decision, capa_notes, row_version;

-- name: GetInspectionLot :one
SELECT id, organization_id, lot_no, inspection_plan_id, warehouse_id, item_id, batch_id, source_document_ref,
       inspected_qty, passed_qty, rejected_qty, status, usage_decision, capa_notes, decided_by, decided_at, row_version
FROM inv.inspection_lot
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListInspectionLots :many
SELECT id, organization_id, lot_no, inspection_plan_id, warehouse_id, item_id, batch_id, source_document_ref,
       inspected_qty, passed_qty, rejected_qty, status, usage_decision, capa_notes, decided_by, decided_at, row_version
FROM inv.inspection_lot
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountInspectionLots :one
SELECT count(*) FROM inv.inspection_lot
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status));

-- name: RecordInspectionDecision :one
UPDATE inv.inspection_lot
SET passed_qty = $2,
    rejected_qty = $3,
    status = $4,
    usage_decision = $5,
    capa_notes = $6,
    decided_by = $7,
    decided_at = now(),
    updated_by = $7
WHERE id = $1 AND usage_decision = 'Pending' AND deleted_at IS NULL
RETURNING id, lot_no, warehouse_id, item_id, batch_id, inspected_qty, passed_qty, rejected_qty, status, usage_decision, capa_notes, row_version;
