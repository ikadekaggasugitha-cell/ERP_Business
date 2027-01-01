-- FSCM Credit queries: credit accounts & blocked documents.

-- name: CreateCreditAccount :one
INSERT INTO ar.credit_account (
    organization_id, customer_id, credit_control_area, credit_limit,
    currency_code, risk_category, status, created_by
) VALUES ($1, $2, $3, $4, $5, $6, 'Active', $7)
RETURNING id, status, row_version;

-- name: GetCreditAccount :one
SELECT id, organization_id, customer_id, credit_control_area, credit_limit,
       currency_code, risk_category, status, row_version
FROM ar.credit_account
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetCreditAccountByCustomer :one
SELECT id, organization_id, customer_id, credit_control_area, credit_limit,
       currency_code, risk_category, status, row_version
FROM ar.credit_account
WHERE customer_id = $1 AND credit_control_area = $2 AND deleted_at IS NULL;

-- name: ListCreditAccounts :many
SELECT id, organization_id, customer_id, credit_control_area, credit_limit,
       currency_code, risk_category, status, row_version
FROM ar.credit_account
WHERE deleted_at IS NULL
  AND (sqlc.narg(customer_id)::uuid IS NULL OR customer_id = sqlc.narg(customer_id))
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountCreditAccounts :one
SELECT count(*)
FROM ar.credit_account
WHERE deleted_at IS NULL
  AND (sqlc.narg(customer_id)::uuid IS NULL OR customer_id = sqlc.narg(customer_id))
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status));

-- name: UpdateCreditAccount :one
UPDATE ar.credit_account
SET credit_limit = sqlc.arg(credit_limit), risk_category = sqlc.arg(risk_category),
    status = sqlc.arg(status), updated_by = sqlc.arg(updated_by)
WHERE id = sqlc.arg(id) AND row_version = sqlc.arg(row_version) AND deleted_at IS NULL
RETURNING id, credit_limit, risk_category, status, row_version;

-- name: GetCustomerOpenAR :one
SELECT COALESCE(SUM(outstanding_amount), 0)::numeric(20,4)::text AS open_ar
FROM ar.ar_invoice
WHERE customer_id = $1 AND deleted_at IS NULL
  AND status NOT IN ('Draft', 'Paid', 'WrittenOff', 'Void');

-- name: GetCustomerBlockedExposure :one
SELECT COALESCE(SUM(exposure_amount), 0)::numeric(20,4)::text AS blocked_exposure
FROM ar.credit_blocked_document
WHERE customer_id = $1 AND deleted_at IS NULL AND status = 'Blocked';

-- name: CreateCreditBlockedDocument :one
INSERT INTO ar.credit_blocked_document (
    organization_id, credit_control_area, customer_id, source_service, document_type,
    document_id, document_no, exposure_amount, currency_code, block_reason, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING id, status, row_version;

-- name: GetCreditBlockedDocument :one
SELECT id, organization_id, credit_control_area, customer_id, source_service,
       document_type, document_id, document_no, exposure_amount, currency_code,
       block_reason, status, released_by, released_at, row_version
FROM ar.credit_blocked_document
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListCreditBlockedDocuments :many
SELECT id, organization_id, credit_control_area, customer_id, source_service,
       document_type, document_id, document_no, exposure_amount, currency_code,
       block_reason, status, released_by, released_at, row_version
FROM ar.credit_blocked_document
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))
  AND (sqlc.narg(customer_id)::uuid IS NULL OR customer_id = sqlc.narg(customer_id))
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountCreditBlockedDocuments :one
SELECT count(*)
FROM ar.credit_blocked_document
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))
  AND (sqlc.narg(customer_id)::uuid IS NULL OR customer_id = sqlc.narg(customer_id));

-- name: ReleaseCreditBlockedDocument :one
UPDATE ar.credit_blocked_document
SET status = 'Released', released_by = $3, released_at = now(), updated_by = $3
WHERE id = $1 AND row_version = $2 AND status = 'Blocked' AND deleted_at IS NULL
RETURNING id, status, released_by, released_at, row_version;
