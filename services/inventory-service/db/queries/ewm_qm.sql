-- EWM/QM queries: Handling Units, Serial Numbers, Pick Waves, Special Stocks,
-- QM Certificates, CAPA 8D, Skip-Lot.

-- name: CreateHandlingUnit :one
INSERT INTO inv.handling_unit (
    organization_id, sscc, hu_type, parent_hu_id, warehouse_id, storage_bin_id,
    item_id, batch_id, quantity, status, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING id, row_version, created_at;

-- name: GetHandlingUnit :one
SELECT id, organization_id, sscc, hu_type, parent_hu_id, warehouse_id, storage_bin_id,
       item_id, batch_id, quantity, status, row_version
FROM inv.handling_unit
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListHandlingUnits :many
SELECT id, organization_id, sscc, hu_type, parent_hu_id, warehouse_id, storage_bin_id,
       item_id, batch_id, quantity, status, row_version
FROM inv.handling_unit
WHERE deleted_at IS NULL
  AND (sqlc.narg(warehouse_id)::uuid IS NULL OR warehouse_id = sqlc.narg(warehouse_id))
  AND (sqlc.narg(parent_hu_id)::uuid IS NULL OR parent_hu_id = sqlc.narg(parent_hu_id))
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountHandlingUnits :one
SELECT count(*)
FROM inv.handling_unit
WHERE deleted_at IS NULL
  AND (sqlc.narg(warehouse_id)::uuid IS NULL OR warehouse_id = sqlc.narg(warehouse_id))
  AND (sqlc.narg(parent_hu_id)::uuid IS NULL OR parent_hu_id = sqlc.narg(parent_hu_id));

-- name: ListHandlingUnitAncestorIDs :many
WITH RECURSIVE ancestors AS (
    SELECT id, parent_hu_id
    FROM inv.handling_unit
    WHERE id = sqlc.arg(hu_id)::uuid AND deleted_at IS NULL
    UNION ALL
    SELECT hu.id, hu.parent_hu_id
    FROM inv.handling_unit hu
    JOIN ancestors a ON hu.id = a.parent_hu_id
    WHERE hu.deleted_at IS NULL
)
SELECT id FROM ancestors;

-- name: ListHandlingUnitChildren :many
SELECT id, organization_id, sscc, hu_type, parent_hu_id, warehouse_id, storage_bin_id,
       item_id, batch_id, quantity, status, row_version
FROM inv.handling_unit
WHERE parent_hu_id = $1 AND deleted_at IS NULL
ORDER BY sscc;

-- name: UpdateHandlingUnitParent :one
UPDATE inv.handling_unit
SET parent_hu_id = sqlc.narg(parent_hu_id)::uuid, updated_by = $3
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL
RETURNING row_version, parent_hu_id;

-- name: CreateSerialNumber :one
INSERT INTO inv.serial_number (
    organization_id, item_id, serial_no, warehouse_id, batch_id, source_document_ref, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, status, row_version;

-- name: GetSerialNumber :one
SELECT id, organization_id, item_id, serial_no, warehouse_id, batch_id, status,
       source_document_ref, row_version
FROM inv.serial_number
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListSerialNumbers :many
SELECT id, organization_id, item_id, serial_no, warehouse_id, batch_id, status,
       source_document_ref, row_version
FROM inv.serial_number
WHERE deleted_at IS NULL
  AND (sqlc.narg(item_id)::uuid IS NULL OR item_id = sqlc.narg(item_id))
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountSerialNumbers :one
SELECT count(*)
FROM inv.serial_number
WHERE deleted_at IS NULL
  AND (sqlc.narg(item_id)::uuid IS NULL OR item_id = sqlc.narg(item_id))
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status));

-- name: TransitionSerialNumber :one
UPDATE inv.serial_number
SET status = $3, updated_by = $4
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL
RETURNING status, row_version;

-- name: CreatePickWave :one
INSERT INTO inv.pick_wave (
    organization_id, wave_no, warehouse_id, assigned_to, status, created_by
) VALUES ($1, $2, $3, $4, 'Planned', $5)
RETURNING id, status, row_version;

-- name: CreatePickWaveLine :exec
INSERT INTO inv.pick_wave_line (
    organization_id, pick_wave_id, line_no, item_id, storage_bin_id, batch_id,
    requested_qty, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: GetPickWave :one
SELECT id, organization_id, wave_no, warehouse_id, assigned_to, status, row_version
FROM inv.pick_wave
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListPickWaves :many
SELECT id, organization_id, wave_no, warehouse_id, assigned_to, status, row_version
FROM inv.pick_wave
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountPickWaves :one
SELECT count(*)
FROM inv.pick_wave
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status));

-- name: ListPickWaveLines :many
SELECT id, organization_id, pick_wave_id, line_no, item_id, storage_bin_id, batch_id,
       requested_qty, picked_qty, status, row_version
FROM inv.pick_wave_line
WHERE pick_wave_id = $1 AND deleted_at IS NULL
ORDER BY line_no;

-- name: GetPickWaveLine :one
SELECT id, organization_id, pick_wave_id, line_no, item_id, storage_bin_id, batch_id,
       requested_qty, picked_qty, status, row_version
FROM inv.pick_wave_line
WHERE id = $1 AND deleted_at IS NULL;

-- name: UpdatePickWaveLinePicked :one
UPDATE inv.pick_wave_line
SET picked_qty = $3, status = $4, updated_by = $5
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL
RETURNING picked_qty, status, row_version;

-- name: UpdatePickWaveStatus :one
UPDATE inv.pick_wave
SET status = $3, updated_by = $4
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL
RETURNING status, row_version;

-- name: CreateSpecialStockBalance :one
INSERT INTO inv.special_stock_balance (
    organization_id, special_stock_type, vendor_id, customer_id, reference_no,
    warehouse_id, item_id, quantity, status, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'Active', $9)
RETURNING id, status, row_version;

-- name: GetSpecialStockBalance :one
SELECT id, organization_id, special_stock_type, vendor_id, customer_id, reference_no,
       warehouse_id, item_id, quantity, status, row_version
FROM inv.special_stock_balance
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListSpecialStockBalances :many
SELECT id, organization_id, special_stock_type, vendor_id, customer_id, reference_no,
       warehouse_id, item_id, quantity, status, row_version
FROM inv.special_stock_balance
WHERE deleted_at IS NULL
  AND (sqlc.narg(special_stock_type)::text IS NULL OR special_stock_type = sqlc.narg(special_stock_type))
  AND (sqlc.narg(item_id)::uuid IS NULL OR item_id = sqlc.narg(item_id))
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountSpecialStockBalances :one
SELECT count(*)
FROM inv.special_stock_balance
WHERE deleted_at IS NULL
  AND (sqlc.narg(special_stock_type)::text IS NULL OR special_stock_type = sqlc.narg(special_stock_type))
  AND (sqlc.narg(item_id)::uuid IS NULL OR item_id = sqlc.narg(item_id));

-- name: IssueSpecialStockBalance :one
UPDATE inv.special_stock_balance
SET quantity = $3, status = $4, updated_by = $5
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL
RETURNING quantity, status, row_version;

-- name: CreateQMCertificate :one
INSERT INTO inv.qm_certificate (
    organization_id, certificate_no, certificate_type, inspection_lot_id, item_id,
    batch_id, vendor_id, issued_date, valid_until, notes, status, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, 'Draft', $11)
RETURNING id, status, row_version;

-- name: GetQMCertificate :one
SELECT id, organization_id, certificate_no, certificate_type, inspection_lot_id, item_id,
       batch_id, vendor_id, issued_date, valid_until, status, notes, row_version
FROM inv.qm_certificate
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListQMCertificates :many
SELECT id, organization_id, certificate_no, certificate_type, inspection_lot_id, item_id,
       batch_id, vendor_id, issued_date, valid_until, status, notes, row_version
FROM inv.qm_certificate
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))
  AND (sqlc.narg(item_id)::uuid IS NULL OR item_id = sqlc.narg(item_id))
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountQMCertificates :one
SELECT count(*)
FROM inv.qm_certificate
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))
  AND (sqlc.narg(item_id)::uuid IS NULL OR item_id = sqlc.narg(item_id));

-- name: IssueQMCertificate :one
UPDATE inv.qm_certificate
SET status = 'Issued', issued_date = COALESCE(issued_date, CURRENT_DATE), updated_by = $3
WHERE id = $1 AND row_version = $2 AND status = 'Draft' AND deleted_at IS NULL
RETURNING status, row_version, issued_date;

-- name: CreateCAPANotification :one
INSERT INTO inv.qm_capa_notification (
    organization_id, capa_no, source, source_ref, item_id, severity, status, d_step,
    problem_description, owner_id, due_date, created_by
) VALUES ($1, $2, $3, $4, $5, $6, 'Open', 1, $7, $8, $9, $10)
RETURNING id, status, d_step, row_version;

-- name: GetCAPANotification :one
SELECT id, organization_id, capa_no, source, source_ref, item_id, severity, status, d_step,
       problem_description, root_cause, corrective_action, preventive_action,
       owner_id, due_date, closed_at, row_version
FROM inv.qm_capa_notification
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListCAPANotifications :many
SELECT id, organization_id, capa_no, source, source_ref, item_id, severity, status, d_step,
       problem_description, root_cause, corrective_action, preventive_action,
       owner_id, due_date, closed_at, row_version
FROM inv.qm_capa_notification
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))
  AND (sqlc.narg(severity)::text IS NULL OR severity = sqlc.narg(severity))
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountCAPANotifications :one
SELECT count(*)
FROM inv.qm_capa_notification
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))
  AND (sqlc.narg(severity)::text IS NULL OR severity = sqlc.narg(severity));

-- name: UpdateCAPANotification :one
UPDATE inv.qm_capa_notification
SET status = sqlc.arg(status), d_step = sqlc.arg(d_step), root_cause = sqlc.narg(root_cause),
    corrective_action = sqlc.narg(corrective_action), preventive_action = sqlc.narg(preventive_action),
    owner_id = sqlc.narg(owner_id), due_date = sqlc.narg(due_date), closed_at = sqlc.narg(closed_at),
    updated_by = sqlc.narg(updated_by)
WHERE id = sqlc.arg(id) AND row_version = sqlc.arg(row_version) AND deleted_at IS NULL
RETURNING status, d_step, row_version;

-- name: GetInspectionPlanSkipLot :one
SELECT id, organization_id, code, item_id, inspection_stage, check_criteria,
       sample_size_pct, is_active, skip_lot_enabled, skip_interval, consecutive_passed, row_version
FROM inv.inspection_plan
WHERE id = $1 AND deleted_at IS NULL;

-- name: UpdateInspectionPlanSkipLotSettings :one
UPDATE inv.inspection_plan
SET skip_lot_enabled = $3, skip_interval = $4, updated_by = $5
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL
RETURNING skip_lot_enabled, skip_interval, consecutive_passed, row_version;

-- name: RecordInspectionPlanSkipLotResult :one
UPDATE inv.inspection_plan
SET consecutive_passed = CASE WHEN sqlc.arg(passed)::boolean THEN consecutive_passed + 1 ELSE 0 END
WHERE id = sqlc.arg(id) AND deleted_at IS NULL
RETURNING consecutive_passed;
