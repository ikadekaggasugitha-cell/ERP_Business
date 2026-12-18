-- name: ListAccountDeterminations :many
SELECT id, organization_id, chart_of_accounts_id, transaction_key, valuation_class, movement_type,
       plant_id, account_assignment_group, account_id, is_active, row_version
FROM coa.account_determination_matrix
WHERE deleted_at IS NULL
  AND (sqlc.narg('chart_of_accounts_id')::uuid IS NULL OR chart_of_accounts_id = sqlc.narg('chart_of_accounts_id'))
  AND (sqlc.narg('transaction_key')::text IS NULL OR transaction_key = sqlc.narg('transaction_key'))
ORDER BY transaction_key, valuation_class NULLS FIRST, movement_type NULLS FIRST,
         plant_id NULLS FIRST, account_assignment_group NULLS FIRST, id
LIMIT $1 OFFSET $2;

-- name: CountAccountDeterminations :one
SELECT COUNT(*)
FROM coa.account_determination_matrix
WHERE deleted_at IS NULL
  AND (sqlc.narg('chart_of_accounts_id')::uuid IS NULL OR chart_of_accounts_id = sqlc.narg('chart_of_accounts_id'))
  AND (sqlc.narg('transaction_key')::text IS NULL OR transaction_key = sqlc.narg('transaction_key'));

-- name: GetAccountDetermination :one
SELECT id, organization_id, chart_of_accounts_id, transaction_key, valuation_class, movement_type,
       plant_id, account_assignment_group, account_id, is_active, row_version
FROM coa.account_determination_matrix
WHERE id = $1 AND deleted_at IS NULL;

-- name: CreateAccountDetermination :one
INSERT INTO coa.account_determination_matrix (
    organization_id, chart_of_accounts_id, transaction_key, valuation_class,
    movement_type, plant_id, account_assignment_group, account_id, is_active, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING id, organization_id, chart_of_accounts_id, transaction_key, valuation_class, movement_type,
          plant_id, account_assignment_group, account_id, is_active, row_version;

-- name: UpdateAccountDetermination :execrows
UPDATE coa.account_determination_matrix
SET transaction_key = $2,
    valuation_class = $3,
    movement_type = $4,
    plant_id = $5,
    account_assignment_group = $6,
    account_id = $7,
    is_active = $8,
    updated_by = $9
WHERE id = $1 AND row_version = $10 AND deleted_at IS NULL;

-- name: SoftDeleteAccountDetermination :execrows
UPDATE coa.account_determination_matrix
SET deleted_at = now(), updated_by = $3
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL;

-- name: ResolveAccountDetermination :one
-- Most specific rule wins; wildcards (NULL dimensions) match any value for that dimension.
-- Specificity weights follow the OBYC/VKOA key order: valuation class > movement type > plant
-- > account assignment group; ties break deterministically by id.
SELECT id, organization_id, chart_of_accounts_id, transaction_key, valuation_class, movement_type,
       plant_id, account_assignment_group, account_id, is_active, row_version
FROM coa.account_determination_matrix
WHERE chart_of_accounts_id = $1
  AND transaction_key = $2
  AND is_active = true
  AND deleted_at IS NULL
  AND (valuation_class IS NULL OR valuation_class = sqlc.narg('valuation_class')::text)
  AND (movement_type IS NULL OR movement_type = sqlc.narg('movement_type')::text)
  AND (plant_id IS NULL OR plant_id = sqlc.narg('plant_id')::uuid)
  AND (account_assignment_group IS NULL OR account_assignment_group = sqlc.narg('account_assignment_group')::text)
ORDER BY
    ((CASE WHEN valuation_class IS NOT NULL THEN 8 ELSE 0 END) +
     (CASE WHEN movement_type IS NOT NULL THEN 4 ELSE 0 END) +
     (CASE WHEN plant_id IS NOT NULL THEN 2 ELSE 0 END) +
     (CASE WHEN account_assignment_group IS NOT NULL THEN 1 ELSE 0 END)) DESC,
    id
LIMIT 1;
