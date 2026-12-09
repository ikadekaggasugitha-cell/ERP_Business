-- name: CreateCostCenter :one
INSERT INTO cc.cost_center (organization_id, code, name, description, parent_id, owner_ref, status, effective_from, effective_to, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING id, row_version;

-- name: GetCostCenter :one
SELECT * FROM cc.cost_center WHERE id = $1 AND deleted_at IS NULL;

-- name: ListCostCenters :many
SELECT * FROM cc.cost_center
WHERE deleted_at IS NULL
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text)
ORDER BY code
LIMIT $1 OFFSET $2;

-- name: CountCostCenters :one
SELECT COUNT(*) FROM cc.cost_center
WHERE deleted_at IS NULL
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text);

-- name: UpdateCostCenter :one
UPDATE cc.cost_center
SET name = $3, description = $4, parent_id = $5, owner_ref = $6, status = $7,
    effective_from = $8, effective_to = $9, updated_by = $10
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL
RETURNING row_version;

-- name: DeleteCostCenter :execrows
UPDATE cc.cost_center SET deleted_at = now(), updated_by = $3
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL;

-- name: CreateProfitCenter :one
INSERT INTO pc.profit_center (organization_id, code, name, parent_id, status, effective_from, effective_to, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id, row_version;

-- name: GetProfitCenter :one
SELECT * FROM pc.profit_center WHERE id = $1 AND deleted_at IS NULL;

-- name: ListProfitCenters :many
SELECT * FROM pc.profit_center
WHERE deleted_at IS NULL
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text)
ORDER BY code
LIMIT $1 OFFSET $2;

-- name: CountProfitCenters :one
SELECT COUNT(*) FROM pc.profit_center
WHERE deleted_at IS NULL
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text);

-- name: UpdateProfitCenter :one
UPDATE pc.profit_center
SET name = $3, parent_id = $4, status = $5, effective_from = $6, effective_to = $7, updated_by = $8
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL
RETURNING row_version;

-- name: DeleteProfitCenter :execrows
UPDATE pc.profit_center SET deleted_at = now(), updated_by = $3
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL;

-- name: CreateAllocationRule :one
INSERT INTO cc.cost_allocation_rule (organization_id, source_cost_center_id, name, allocation_basis, targets, is_active, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, row_version;

-- name: GetAllocationRule :one
SELECT * FROM cc.cost_allocation_rule WHERE id = $1 AND deleted_at IS NULL;

-- name: ListAllocationRules :many
SELECT * FROM cc.cost_allocation_rule
WHERE deleted_at IS NULL
ORDER BY created_at
LIMIT $1 OFFSET $2;

-- name: CountAllocationRules :one
SELECT COUNT(*) FROM cc.cost_allocation_rule WHERE deleted_at IS NULL;

-- name: UpdateAllocationRule :one
UPDATE cc.cost_allocation_rule
SET name = $3, allocation_basis = $4, targets = $5, is_active = $6, updated_by = $7
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL
RETURNING row_version;

-- name: DeleteAllocationRule :execrows
UPDATE cc.cost_allocation_rule SET deleted_at = now(), updated_by = $3
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL;

-- name: CreateCostCenterAssignment :one
INSERT INTO cc.cost_center_assignment (organization_id, cost_center_id, organization_ref, created_by)
VALUES ($1, $2, $3, $4)
ON CONFLICT (cost_center_id, organization_ref) DO UPDATE
SET deleted_at = NULL, updated_by = EXCLUDED.created_by
RETURNING id, row_version;

-- name: ListCostCenterAssignments :many
SELECT * FROM cc.cost_center_assignment
WHERE deleted_at IS NULL
  AND (sqlc.narg('cost_center_id')::uuid IS NULL OR cost_center_id = sqlc.narg('cost_center_id')::uuid)
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountCostCenterAssignments :one
SELECT COUNT(*) FROM cc.cost_center_assignment
WHERE deleted_at IS NULL
  AND (sqlc.narg('cost_center_id')::uuid IS NULL OR cost_center_id = sqlc.narg('cost_center_id')::uuid);

-- name: DeleteCostCenterAssignment :execrows
UPDATE cc.cost_center_assignment SET deleted_at = now(), updated_by = $3
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL;

-- name: CreateProfitCenterAssignment :one
INSERT INTO pc.profit_center_assignment (organization_id, profit_center_id, organization_ref, created_by)
VALUES ($1, $2, $3, $4)
ON CONFLICT (profit_center_id, organization_ref) DO UPDATE
SET deleted_at = NULL, updated_by = EXCLUDED.created_by
RETURNING id, row_version;

-- name: ListProfitCenterAssignments :many
SELECT * FROM pc.profit_center_assignment
WHERE deleted_at IS NULL
  AND (sqlc.narg('profit_center_id')::uuid IS NULL OR profit_center_id = sqlc.narg('profit_center_id')::uuid)
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountProfitCenterAssignments :one
SELECT COUNT(*) FROM pc.profit_center_assignment
WHERE deleted_at IS NULL
  AND (sqlc.narg('profit_center_id')::uuid IS NULL OR profit_center_id = sqlc.narg('profit_center_id')::uuid);

-- name: DeleteProfitCenterAssignment :execrows
UPDATE pc.profit_center_assignment SET deleted_at = now(), updated_by = $3
WHERE id = $1 AND row_version = $2 AND deleted_at IS NULL;

-- name: InsertOutbox :exec
INSERT INTO cc.outbox (aggregate_type, aggregate_id, event_type, payload, organization_id, correlation_id)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: DrainOutbox :many
SELECT id, aggregate_type, aggregate_id, event_type, payload, organization_id, correlation_id, created_at
FROM cc.outbox
WHERE published_at IS NULL
ORDER BY created_at
LIMIT $1
FOR UPDATE SKIP LOCKED;

-- name: MarkOutboxPublished :exec
UPDATE cc.outbox SET published_at = now()
WHERE id = $1 AND created_at = $2;

-- name: CreateInternalOrder :one
INSERT INTO cc.internal_order (
    organization_id, order_no, name, order_type, responsible_cost_center_id, budget_amount, actual_amount, status, created_by
) VALUES ($1, $2, $3, $4, $5, $6, 0, 'Open', $7)
RETURNING id, organization_id, order_no, name, order_type, responsible_cost_center_id, budget_amount, actual_amount, status, row_version;

-- name: GetInternalOrder :one
SELECT id, organization_id, order_no, name, order_type, responsible_cost_center_id, budget_amount, actual_amount, status, row_version
FROM cc.internal_order
WHERE id = $1 AND deleted_at IS NULL;

-- name: ListInternalOrders :many
SELECT id, organization_id, order_no, name, order_type, responsible_cost_center_id, budget_amount, actual_amount, status, row_version
FROM cc.internal_order
WHERE deleted_at IS NULL
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
ORDER BY created_at DESC, order_no DESC
LIMIT $1 OFFSET $2;

-- name: CountInternalOrders :one
SELECT count(*)
FROM cc.internal_order
WHERE deleted_at IS NULL
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'));

-- name: AddInternalOrderActualCost :one
UPDATE cc.internal_order
SET actual_amount = actual_amount + $2,
    status = CASE WHEN status = 'Open' THEN 'Released' ELSE status END,
    updated_by = $3
WHERE id = $1 AND status IN ('Open', 'Released') AND deleted_at IS NULL
RETURNING id, organization_id, order_no, name, order_type, responsible_cost_center_id, budget_amount, actual_amount, status, row_version;

-- name: SettleInternalOrder :one
UPDATE cc.internal_order
SET status = 'Settled',
    updated_by = $2
WHERE id = $1 AND status IN ('Open', 'Released') AND deleted_at IS NULL
RETURNING id, organization_id, order_no, name, order_type, responsible_cost_center_id, budget_amount, actual_amount, status, row_version;

