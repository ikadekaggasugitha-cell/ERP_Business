package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/manufacturing-service/internal/manufacturingdb"
)

// CreateWorkCenter creates a manufacturing work center inside the caller's org scope.
func (r *WorkOrderRepository) CreateWorkCenter(ctx context.Context, scope []uuid.UUID, arg manufacturingdb.CreateWorkCenterParams) (manufacturingdb.CreateWorkCenterRow, error) {
	var out manufacturingdb.CreateWorkCenterRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateWorkCenter(ctx, arg)
		return e
	})
	return out, err
}

// ListWorkCentersWithCount returns paginated work centers and total row count.
func (r *WorkOrderRepository) ListWorkCentersWithCount(ctx context.Context, scope []uuid.UUID, arg manufacturingdb.ListWorkCentersParams) ([]manufacturingdb.ListWorkCentersRow, int64, error) {
	var rows []manufacturingdb.ListWorkCentersRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListWorkCenters(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountWorkCenters(ctx)
		return e
	})
	return rows, total, err
}

// DeleteWorkCenter soft-deletes a work center by ID.
func (r *WorkOrderRepository) DeleteWorkCenter(ctx context.Context, scope []uuid.UUID, id, actor uuid.UUID) (int64, error) {
	var affected int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		affected, e = r.q.WithTx(tx).SoftDeleteWorkCenter(ctx, manufacturingdb.SoftDeleteWorkCenterParams{
			ID:        id,
			UpdatedBy: &actor,
		})
		return e
	})
	return affected, err
}

// CreateRoutingStep inserts a routing operation step for a BOM.
func (r *WorkOrderRepository) CreateRoutingStep(ctx context.Context, scope []uuid.UUID, arg manufacturingdb.CreateRoutingStepParams) (manufacturingdb.CreateRoutingStepRow, error) {
	var out manufacturingdb.CreateRoutingStepRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateRoutingStep(ctx, arg)
		return e
	})
	return out, err
}

// ListRoutingStepsWithCount lists routing steps (optionally filtered by bomId) and total count.
func (r *WorkOrderRepository) ListRoutingStepsWithCount(ctx context.Context, scope []uuid.UUID, arg manufacturingdb.ListRoutingStepsParams) ([]manufacturingdb.ListRoutingStepsRow, int64, error) {
	var rows []manufacturingdb.ListRoutingStepsRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListRoutingSteps(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountRoutingSteps(ctx, arg.BomID)
		return e
	})
	return rows, total, err
}

// DeleteRoutingStep soft-deletes a routing step by ID.
func (r *WorkOrderRepository) DeleteRoutingStep(ctx context.Context, scope []uuid.UUID, id, actor uuid.UUID) (int64, error) {
	var affected int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		affected, e = r.q.WithTx(tx).SoftDeleteRoutingStep(ctx, manufacturingdb.SoftDeleteRoutingStepParams{
			ID:        id,
			UpdatedBy: &actor,
		})
		return e
	})
	return affected, err
}
