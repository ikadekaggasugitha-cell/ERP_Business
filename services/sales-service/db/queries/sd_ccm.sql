-- SD/CCM queries: condition contracts, billing plans, drop-ship attributes.

-- name: CreateConditionContract :one
INSERT INTO so.condition_contract (
    organization_id, contract_no, name, customer_id, condition_type, item_id,
    rate_pct, valid_from, valid_to, settlement_basis, currency_code, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
RETURNING id, status, row_version;

-- name: GetConditionContract :one
SELECT id, organization_id, contract_no, name, customer_id, condition_type, item_id,
       rate_pct, valid_from, valid_to, settlement_basis, settled_base_amount,
       settled_amount, currency_code, status, settled_at, row_version
FROM so.condition_contract
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListConditionContracts :many
SELECT id, organization_id, contract_no, name, customer_id, condition_type, item_id,
       rate_pct, valid_from, valid_to, settlement_basis, settled_base_amount,
       settled_amount, currency_code, status, settled_at, row_version
FROM so.condition_contract
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))
  AND (sqlc.narg(customer_id)::uuid IS NULL OR customer_id = sqlc.narg(customer_id))
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountConditionContracts :one
SELECT count(*)
FROM so.condition_contract
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))
  AND (sqlc.narg(customer_id)::uuid IS NULL OR customer_id = sqlc.narg(customer_id));

-- name: SettleConditionContract :one
UPDATE so.condition_contract
SET settled_base_amount = sqlc.arg(settled_base_amount),
    settled_amount = sqlc.arg(settled_amount),
    status = 'Settled',
    settled_at = now(),
    updated_by = sqlc.arg(updated_by)
WHERE id = sqlc.arg(id) AND row_version = sqlc.arg(row_version)
  AND status = 'Active' AND deleted_at IS NULL
RETURNING id, status, settled_base_amount, settled_amount, settled_at, row_version;

-- name: UpdateSalesOrderDropShip :one
UPDATE so.sales_order
SET order_type = $2, ship_to_customer_id = $3, vendor_id = $4, updated_by = $5
WHERE id = $1 AND row_version = $6 AND status = 'Draft' AND deleted_at IS NULL
RETURNING id, order_type, ship_to_customer_id, vendor_id, row_version;

-- name: CreateBillingPlan :one
INSERT INTO so.billing_plan (
    organization_id, plan_no, sales_order_id, customer_id, total_amount,
    installment_count, frequency, start_date, end_date, currency_code, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING id, status, row_version;

-- name: GetBillingPlan :one
SELECT id, organization_id, plan_no, sales_order_id, customer_id, total_amount,
       installment_count, frequency, start_date, end_date, currency_code, status, row_version
FROM so.billing_plan
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListBillingPlans :many
SELECT id, organization_id, plan_no, sales_order_id, customer_id, total_amount,
       installment_count, frequency, start_date, end_date, currency_code, status, row_version
FROM so.billing_plan
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountBillingPlans :one
SELECT count(*)
FROM so.billing_plan
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status));

-- name: CancelBillingPlan :one
UPDATE so.billing_plan
SET status = 'Cancelled', updated_by = $3
WHERE id = $1 AND row_version = $2 AND status = 'Active' AND deleted_at IS NULL
RETURNING id, status, row_version;
