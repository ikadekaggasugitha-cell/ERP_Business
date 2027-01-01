-- Treasury planning: cash flow forecast lines, loan contracts, FX hedge contracts.

-- name: CreateCashForecastLine :one
INSERT INTO trs.cash_forecast_line (
    organization_id, source_type, source_ref, direction, amount,
    currency_code, expected_date, status, description, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING id, source_type, source_ref, direction, amount, currency_code,
          expected_date, status, description, row_version;

-- name: GetCashForecastLine :one
SELECT id, organization_id, source_type, source_ref, direction, amount,
       currency_code, expected_date, status, description, row_version
FROM trs.cash_forecast_line
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListCashForecastLines :many
SELECT id, organization_id, source_type, source_ref, direction, amount,
       currency_code, expected_date, status, description, row_version
FROM trs.cash_forecast_line
WHERE deleted_at IS NULL
  AND (sqlc.narg('source_type')::varchar IS NULL OR source_type = sqlc.narg('source_type'))
  AND (sqlc.narg('status')::varchar IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('direction')::varchar IS NULL OR direction = sqlc.narg('direction'))
ORDER BY expected_date, source_ref
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: CountCashForecastLines :one
SELECT count(*)
FROM trs.cash_forecast_line
WHERE deleted_at IS NULL
  AND (sqlc.narg('source_type')::varchar IS NULL OR source_type = sqlc.narg('source_type'))
  AND (sqlc.narg('status')::varchar IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('direction')::varchar IS NULL OR direction = sqlc.narg('direction'));

-- name: ListOpenCashForecastLines :many
SELECT id, organization_id, source_type, source_ref, direction, amount,
       currency_code, expected_date, status, description, row_version
FROM trs.cash_forecast_line
WHERE deleted_at IS NULL AND status = 'Open'
ORDER BY expected_date, source_ref;

-- name: UpdateCashForecastLine :one
UPDATE trs.cash_forecast_line
SET direction = sqlc.arg('direction'),
    amount = sqlc.arg('amount'),
    currency_code = sqlc.arg('currency_code'),
    expected_date = sqlc.arg('expected_date'),
    status = sqlc.arg('status'),
    description = sqlc.arg('description'),
    updated_by = sqlc.arg('updated_by')
WHERE id = sqlc.arg('id')
  AND row_version = sqlc.arg('row_version')
  AND deleted_at IS NULL
RETURNING row_version;

-- name: SoftDeleteCashForecastLine :execrows
UPDATE trs.cash_forecast_line
SET deleted_at = now(), updated_by = sqlc.arg('updated_by')
WHERE id = sqlc.arg('id')
  AND row_version = sqlc.arg('row_version')
  AND deleted_at IS NULL;

-- name: CreateLoanContract :one
INSERT INTO trs.loan_contract (
    organization_id, loan_no, lender_name, principal_amount, currency_code,
    interest_rate, term_months, start_date, maturity_date, payment_frequency,
    status, notes, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
RETURNING id, loan_no, lender_name, principal_amount, currency_code,
          interest_rate, term_months, start_date, maturity_date,
          payment_frequency, status, notes, row_version;

-- name: GetLoanContract :one
SELECT id, organization_id, loan_no, lender_name, principal_amount, currency_code,
       interest_rate, term_months, start_date, maturity_date, payment_frequency,
       status, notes, row_version
FROM trs.loan_contract
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListLoanContracts :many
SELECT id, organization_id, loan_no, lender_name, principal_amount, currency_code,
       interest_rate, term_months, start_date, maturity_date, payment_frequency,
       status, notes, row_version
FROM trs.loan_contract
WHERE deleted_at IS NULL
  AND (sqlc.narg('status')::varchar IS NULL OR status = sqlc.narg('status'))
ORDER BY start_date DESC, loan_no
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: CountLoanContracts :one
SELECT count(*)
FROM trs.loan_contract
WHERE deleted_at IS NULL
  AND (sqlc.narg('status')::varchar IS NULL OR status = sqlc.narg('status'));

-- name: UpdateLoanContract :one
UPDATE trs.loan_contract
SET lender_name = sqlc.arg('lender_name'),
    principal_amount = sqlc.arg('principal_amount'),
    currency_code = sqlc.arg('currency_code'),
    interest_rate = sqlc.arg('interest_rate'),
    term_months = sqlc.arg('term_months'),
    start_date = sqlc.arg('start_date'),
    maturity_date = sqlc.arg('maturity_date'),
    payment_frequency = sqlc.arg('payment_frequency'),
    status = sqlc.arg('status'),
    notes = sqlc.arg('notes'),
    updated_by = sqlc.arg('updated_by')
WHERE id = sqlc.arg('id')
  AND row_version = sqlc.arg('row_version')
  AND deleted_at IS NULL
RETURNING row_version;

-- name: SoftDeleteLoanContract :execrows
UPDATE trs.loan_contract
SET deleted_at = now(), updated_by = sqlc.arg('updated_by')
WHERE id = sqlc.arg('id')
  AND row_version = sqlc.arg('row_version')
  AND deleted_at IS NULL;

-- name: CreateFxHedgeContract :one
INSERT INTO trs.fx_hedge_contract (
    organization_id, hedge_no, hedge_type, currency_pair, notional_amount,
    contracted_rate, settlement_date, counterparty, status, notes, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING id, hedge_no, hedge_type, currency_pair, notional_amount,
          contracted_rate, settlement_date, counterparty, status, notes, row_version;

-- name: GetFxHedgeContract :one
SELECT id, organization_id, hedge_no, hedge_type, currency_pair, notional_amount,
       contracted_rate, settlement_date, counterparty, status, notes, row_version
FROM trs.fx_hedge_contract
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListFxHedgeContracts :many
SELECT id, organization_id, hedge_no, hedge_type, currency_pair, notional_amount,
       contracted_rate, settlement_date, counterparty, status, notes, row_version
FROM trs.fx_hedge_contract
WHERE deleted_at IS NULL
  AND (sqlc.narg('status')::varchar IS NULL OR status = sqlc.narg('status'))
ORDER BY settlement_date, hedge_no
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: CountFxHedgeContracts :one
SELECT count(*)
FROM trs.fx_hedge_contract
WHERE deleted_at IS NULL
  AND (sqlc.narg('status')::varchar IS NULL OR status = sqlc.narg('status'));

-- name: UpdateFxHedgeContract :one
UPDATE trs.fx_hedge_contract
SET hedge_type = sqlc.arg('hedge_type'),
    currency_pair = sqlc.arg('currency_pair'),
    notional_amount = sqlc.arg('notional_amount'),
    contracted_rate = sqlc.arg('contracted_rate'),
    settlement_date = sqlc.arg('settlement_date'),
    counterparty = sqlc.arg('counterparty'),
    status = sqlc.arg('status'),
    notes = sqlc.arg('notes'),
    updated_by = sqlc.arg('updated_by')
WHERE id = sqlc.arg('id')
  AND row_version = sqlc.arg('row_version')
  AND deleted_at IS NULL
RETURNING row_version;

-- name: SoftDeleteFxHedgeContract :execrows
UPDATE trs.fx_hedge_contract
SET deleted_at = now(), updated_by = sqlc.arg('updated_by')
WHERE id = sqlc.arg('id')
  AND row_version = sqlc.arg('row_version')
  AND deleted_at IS NULL;
