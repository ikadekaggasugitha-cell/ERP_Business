-- name: CreateGRIRClearing :one
INSERT INTO gl.gr_ir_clearing (
    organization_id, goods_receipt_id, goods_receipt_ref, po_ref, vendor_id,
    currency_code, exchange_rate, receipt_amount, cleared_amount, remaining_amount,
    receipt_date, journal_entry_id, status, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14
)
RETURNING *;

-- name: GetGRIRClearing :one
SELECT * FROM gl.gr_ir_clearing
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetGRIRClearingForUpdate :one
SELECT * FROM gl.gr_ir_clearing
WHERE id = $1 AND deleted_at IS NULL
FOR UPDATE;

-- name: GetGRIRClearingByRef :one
SELECT * FROM gl.gr_ir_clearing
WHERE organization_id = $1 AND goods_receipt_ref = $2 AND deleted_at IS NULL;

-- name: GetGRIRClearingByRefForUpdate :one
SELECT * FROM gl.gr_ir_clearing
WHERE organization_id = $1 AND goods_receipt_ref = $2 AND deleted_at IS NULL
FOR UPDATE;

-- name: ListGRIRClearings :many
SELECT *
FROM gl.gr_ir_clearing
WHERE deleted_at IS NULL
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('vendor_id')::uuid IS NULL OR vendor_id = sqlc.narg('vendor_id'))
  AND (sqlc.narg('gr_ref')::text IS NULL OR goods_receipt_ref ILIKE '%' || sqlc.narg('gr_ref') || '%')
  AND (sqlc.narg('po_ref')::text IS NULL OR COALESCE(po_ref, '') ILIKE '%' || sqlc.narg('po_ref') || '%')
ORDER BY receipt_date DESC, created_at DESC, id
LIMIT $1 OFFSET $2;

-- name: CountGRIRClearings :one
SELECT count(*)::bigint AS total
FROM gl.gr_ir_clearing
WHERE deleted_at IS NULL
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('vendor_id')::uuid IS NULL OR vendor_id = sqlc.narg('vendor_id'))
  AND (sqlc.narg('gr_ref')::text IS NULL OR goods_receipt_ref ILIKE '%' || sqlc.narg('gr_ref') || '%')
  AND (sqlc.narg('po_ref')::text IS NULL OR COALESCE(po_ref, '') ILIKE '%' || sqlc.narg('po_ref') || '%');

-- name: UpdateGRIRClearingAmounts :execrows
UPDATE gl.gr_ir_clearing
SET cleared_amount = $2,
    remaining_amount = $3,
    status = $4,
    updated_by = $5
WHERE id = $1 AND row_version = $6 AND deleted_at IS NULL;

-- name: CreateOpenItem :one
INSERT INTO gl.open_item (
    organization_id, account_id, source_module, source_document_id, source_document_ref,
    side, journal_entry_id, line_no, currency_code, exchange_rate,
    original_amount, remaining_amount, original_functional_amount, remaining_functional_amount,
    business_partner_id, due_date, status, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18
)
RETURNING *;

-- name: GetOpenItem :one
SELECT * FROM gl.open_item
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetOpenItemForUpdate :one
SELECT * FROM gl.open_item
WHERE id = $1 AND deleted_at IS NULL
FOR UPDATE;

-- name: GetOpenItemByModuleRef :one
SELECT * FROM gl.open_item
WHERE organization_id = $1 AND source_module = $2 AND side = $3
  AND deleted_at IS NULL
  AND (source_document_ref = $4 OR source_document_id::text = $4)
ORDER BY created_at, id
LIMIT 1;

-- name: GetOpenItemBySourceForUpdate :one
SELECT * FROM gl.open_item
WHERE organization_id = $1 AND source_module = $2 AND source_document_ref = $3
  AND side = $4 AND deleted_at IS NULL
ORDER BY created_at, id
LIMIT 1
FOR UPDATE;

-- name: ListOpenItems :many
SELECT *
FROM gl.open_item
WHERE deleted_at IS NULL
  AND (sqlc.narg('account_id')::uuid IS NULL OR account_id = sqlc.narg('account_id'))
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('source_module')::text IS NULL OR source_module = sqlc.narg('source_module'))
  AND (sqlc.narg('source_document_ref')::text IS NULL OR source_document_ref = sqlc.narg('source_document_ref'))
ORDER BY created_at DESC, id
LIMIT $1 OFFSET $2;

-- name: CountOpenItems :one
SELECT count(*)::bigint AS total
FROM gl.open_item
WHERE deleted_at IS NULL
  AND (sqlc.narg('account_id')::uuid IS NULL OR account_id = sqlc.narg('account_id'))
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('source_module')::text IS NULL OR source_module = sqlc.narg('source_module'))
  AND (sqlc.narg('source_document_ref')::text IS NULL OR source_document_ref = sqlc.narg('source_document_ref'));

-- name: UpdateOpenItemAfterClearing :execrows
UPDATE gl.open_item
SET remaining_amount = $2,
    remaining_functional_amount = $3,
    status = $4,
    updated_by = $5
WHERE id = $1 AND row_version = $6 AND deleted_at IS NULL;

-- name: CreateClearingDocument :one
INSERT INTO gl.clearing_document (
    organization_id, open_item_id, gr_ir_clearing_id, clearing_type, clearing_date,
    source_document_ref, journal_entry_id, fx_journal_entry_id,
    clearing_amount, discount_amount, functional_amount, remaining_amount,
    fx_gain_loss_amount, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14
)
RETURNING *;

-- name: ListClearingDocumentsByOpenItem :many
SELECT *
FROM gl.clearing_document
WHERE open_item_id = $1 AND deleted_at IS NULL
ORDER BY clearing_date DESC, created_at DESC, id;
