-- name: CreateInvoice :one
INSERT INTO ar.ar_invoice (
    organization_id, invoice_no, customer_id, invoice_date, due_date,
    currency_code, exchange_rate, total_amount, outstanding_amount, sales_order_ref, delivery_ref, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
)
RETURNING id, invoice_date, status, row_version;

-- name: GetInvoice :one
SELECT * FROM ar.ar_invoice
WHERE id = $1 AND invoice_date = $2 AND deleted_at IS NULL;

-- name: GetInvoiceByID :one
SELECT * FROM ar.ar_invoice
WHERE id = $1 AND deleted_at IS NULL
LIMIT 1;

-- name: GetInvoiceByRef :one
SELECT * FROM ar.ar_invoice
WHERE organization_id = $1 AND deleted_at IS NULL
  AND (id::text = sqlc.arg(invoice_ref)::text OR invoice_no = sqlc.arg(invoice_ref)::text)
ORDER BY invoice_date DESC
LIMIT 1;

-- name: ListInvoices :many
SELECT id, invoice_no, customer_id, invoice_date, due_date, status,
       currency_code, exchange_rate, total_amount, outstanding_amount,
       sales_order_ref, delivery_ref, gl_journal_ref, row_version
FROM ar.ar_invoice
WHERE deleted_at IS NULL
  AND (sqlc.arg(status)::text = '' OR status = sqlc.arg(status)::text)
ORDER BY invoice_date DESC, invoice_no
LIMIT $1 OFFSET $2;

-- name: CountInvoices :one
SELECT COUNT(*)
FROM ar.ar_invoice
WHERE deleted_at IS NULL
  AND (sqlc.arg(status)::text = '' OR status = sqlc.arg(status)::text);

-- name: ListInvoicesByStatus :many
SELECT id, invoice_no, customer_id, invoice_date, due_date, status,
       currency_code, total_amount, outstanding_amount, row_version
FROM ar.ar_invoice
WHERE organization_id = $1 AND status = $2 AND deleted_at IS NULL
ORDER BY invoice_date DESC, invoice_no
LIMIT $3 OFFSET $4;

-- name: CreateInvoiceLine :exec
INSERT INTO ar.ar_invoice_line (
    organization_id, ar_invoice_id, invoice_date, line_no, account_id,
    item_id, quantity, unit_price, amount, description, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
);

-- name: ListInvoiceLines :many
SELECT id, line_no, account_id, item_id, quantity, unit_price, amount, description
FROM ar.ar_invoice_line
WHERE ar_invoice_id = $1 AND invoice_date = $2 AND deleted_at IS NULL
ORDER BY line_no;

-- name: InvoiceLineTotal :one
SELECT COALESCE(SUM(amount), 0)::numeric(20,4) AS total_amount
FROM ar.ar_invoice_line
WHERE ar_invoice_id = $1 AND invoice_date = $2 AND deleted_at IS NULL;

-- name: MarkInvoicePaid :execrows
UPDATE ar.ar_invoice
SET status = 'Paid', outstanding_amount = 0, updated_by = $4
WHERE id = $1 AND invoice_date = $2 AND status = 'Issued' AND row_version = $3 AND deleted_at IS NULL;

-- name: CreateReceiptAllocation :exec
INSERT INTO ar.ar_receipt_allocation (
    organization_id, ar_invoice_id, invoice_date, receipt_id, allocated_amount, discount_amount, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
ON CONFLICT (ar_invoice_id, receipt_id) DO NOTHING;

-- name: ApplyReceiptToInvoice :one
UPDATE ar.ar_invoice
SET outstanding_amount = GREATEST(outstanding_amount - sqlc.arg(paid_amount)::numeric(20,4), 0),
    status = CASE
        WHEN outstanding_amount - sqlc.arg(paid_amount)::numeric(20,4) <= 0 THEN 'Paid'
        ELSE 'PartiallyPaid'
    END,
    updated_by = $3
WHERE id = $1 AND invoice_date = $2 AND status IN ('Issued', 'PartiallyPaid', 'Overdue') AND deleted_at IS NULL
RETURNING id, invoice_no, customer_id, currency_code, total_amount, outstanding_amount, status;

-- name: DeleteDraftInvoice :execrows
UPDATE ar.ar_invoice
SET status = 'Cancelled', deleted_at = now(), updated_by = $4
WHERE id = $1 AND invoice_date = $2 AND status = 'Draft' AND row_version = $3 AND deleted_at IS NULL;

-- name: DeleteInvoiceLines :exec
DELETE FROM ar.ar_invoice_line
WHERE ar_invoice_id = $1 AND invoice_date = $2;

-- name: UpdateDraftInvoice :one
UPDATE ar.ar_invoice
SET customer_id = $4,
    due_date = $5,
    currency_code = $6,
    exchange_rate = $7,
    total_amount = $8,
    outstanding_amount = $8,
    sales_order_ref = $9,
    updated_by = $10
WHERE id = $1 AND invoice_date = $2 AND status IN ('Draft', 'Issued') AND outstanding_amount = total_amount AND row_version = $3 AND deleted_at IS NULL
RETURNING row_version;

-- name: WriteOffInvoice :execrows
UPDATE ar.ar_invoice
SET status = 'Cancelled', outstanding_amount = 0, updated_by = $4
WHERE id = $1 AND invoice_date = $2 AND status IN ('Issued', 'PartiallyPaid', 'Overdue') AND row_version = $3 AND deleted_at IS NULL;

-- name: InsertOutbox :exec
INSERT INTO ar.outbox (aggregate_type, aggregate_id, event_type, payload, organization_id, correlation_id)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: DrainOutbox :many
SELECT id, aggregate_type, aggregate_id, event_type, payload, organization_id, correlation_id, created_at
FROM ar.outbox
WHERE published_at IS NULL
ORDER BY created_at
LIMIT $1
FOR UPDATE SKIP LOCKED;

-- name: MarkOutboxPublished :exec
UPDATE ar.outbox SET published_at = now()
WHERE id = $1 AND created_at = $2;

-- name: MarkEventProcessed :execrows
INSERT INTO ar.processed_event (event_id, event_type)
VALUES ($1, $2)
ON CONFLICT (event_id) DO NOTHING;

-- name: UpsertMasterdataCache :exec
INSERT INTO ar.masterdata_cache (organization_id, party_id, code, name, party_type)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (organization_id, party_id) DO UPDATE
SET code = EXCLUDED.code, name = EXCLUDED.name, party_type = EXCLUDED.party_type, updated_at = now();

-- name: ListOverdueInvoicesForDunning :many
SELECT id, customer_id, invoice_no, due_date, currency_code, outstanding_amount
FROM ar.ar_invoice
WHERE deleted_at IS NULL
  AND outstanding_amount > 0
  AND due_date < sqlc.arg(as_of)::date
  AND status NOT IN ('Draft', 'Paid', 'WrittenOff', 'Void')
ORDER BY due_date ASC, invoice_no ASC;

-- name: CreateDunningRun :one
INSERT INTO ar.dunning_run (
    organization_id, run_no, run_date, status, total_notices, total_overdue_amount, created_by
) VALUES ($1, $2, $3, 'Draft', $4, $5, $6)
RETURNING id, organization_id, run_no, run_date, status, total_notices, total_overdue_amount, row_version;

-- name: CreateDunningNotice :one
INSERT INTO ar.dunning_notice (
    organization_id, dunning_run_id, customer_id, ar_invoice_id, invoice_no,
    due_date, days_overdue, dunning_level, overdue_amount, currency_code, status, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, 'Open', $11)
RETURNING id, dunning_run_id, customer_id, ar_invoice_id, invoice_no, due_date, days_overdue, dunning_level, overdue_amount, currency_code, status, row_version;

-- name: ListDunningRuns :many
SELECT id, organization_id, run_no, run_date, status, total_notices, total_overdue_amount, row_version
FROM ar.dunning_run
WHERE deleted_at IS NULL
ORDER BY run_date DESC, run_no DESC
LIMIT $1 OFFSET $2;

-- name: CountDunningRuns :one
SELECT count(*)
FROM ar.dunning_run
WHERE deleted_at IS NULL;

-- name: GetDunningRun :one
SELECT id, organization_id, run_no, run_date, status, total_notices, total_overdue_amount, row_version
FROM ar.dunning_run
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListDunningNoticesByRun :many
SELECT id, dunning_run_id, customer_id, ar_invoice_id, invoice_no, due_date, days_overdue, dunning_level, overdue_amount, currency_code, status, row_version
FROM ar.dunning_notice
WHERE dunning_run_id = $1 AND deleted_at IS NULL
ORDER BY dunning_level DESC, days_overdue DESC, invoice_no ASC;

-- name: MarkDunningRunSent :one
UPDATE ar.dunning_run
SET status = 'Sent', updated_by = $2
WHERE id = $1 AND status = 'Draft' AND deleted_at IS NULL
RETURNING row_version;

-- name: MarkDunningNoticesSent :exec
UPDATE ar.dunning_notice
SET status = 'Sent', updated_by = $2
WHERE dunning_run_id = $1 AND status = 'Open' AND deleted_at IS NULL;
