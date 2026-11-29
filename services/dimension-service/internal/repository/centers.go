package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/dimension-service/internal/dimensiondb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

// ---------------- Cost Center ----------------

func (r *DimensionRepository) CreateCostCenter(ctx context.Context, scope []uuid.UUID, arg dimensiondb.CreateCostCenterParams, corr uuid.UUID) (dimensiondb.CreateCostCenterRow, error) {
	var out dimensiondb.CreateCostCenterRow
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if out, e = q.CreateCostCenter(ctx, arg); e != nil {
			return e
		}
		return emit(ctx, q, "CostCenter", "dimension.cost_center.upserted", out.ID, arg.OrganizationID, corr,
			map[string]any{"code": arg.Code, "name": arg.Name, "status": arg.Status})
	})
	if err != nil {
		return out, httpx.MapDBError(err, "cost center with this code already exists in organization")
	}
	return out, nil
}

func (r *DimensionRepository) GetCostCenter(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (dimensiondb.CcCostCenter, error) {
	var out dimensiondb.CcCostCenter
	err := r.withOrgReadTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetCostCenter(ctx, id)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("cost center not found")
		}
		return e
	})
	return out, err
}

func (r *DimensionRepository) ListCostCenters(ctx context.Context, scope []uuid.UUID, status *string, limit, offset int32) ([]dimensiondb.CcCostCenter, int64, error) {
	var rows []dimensiondb.CcCostCenter
	var total int64
	err := r.withOrgReadTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if total, e = q.CountCostCenters(ctx, status); e != nil {
			return e
		}
		rows, e = q.ListCostCenters(ctx, dimensiondb.ListCostCentersParams{Status: status, Limit: limit, Offset: offset})
		return e
	})
	return rows, total, err
}

func (r *DimensionRepository) UpdateCostCenter(ctx context.Context, scope []uuid.UUID, arg dimensiondb.UpdateCostCenterParams, corr uuid.UUID) (int32, error) {
	var ver int32
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if arg.ParentID != nil {
			cur := *arg.ParentID
			for depth := 0; depth < 32; depth++ {
				if cur == arg.ID {
					return httpx.BadRequest("parentId creates a cost center hierarchy cycle")
				}
				p, pe := q.GetCostCenter(ctx, cur)
				if pe != nil {
					if errors.Is(pe, pgx.ErrNoRows) {
						return httpx.BadRequest("parentId cost center not found")
					}
					return pe
				}
				if p.ParentID == nil {
					break
				}
				cur = *p.ParentID
			}
		}
		var e error
		ver, e = q.UpdateCostCenter(ctx, arg)
		if errors.Is(e, pgx.ErrNoRows) {
			return staleOrNotFound("cost center")
		}
		if e != nil {
			return e
		}
		return emit(ctx, q, "CostCenter", "dimension.cost_center.upserted", arg.ID, scope[0], corr,
			map[string]any{"name": arg.Name, "status": arg.Status})
	})
	if err != nil {
		return 0, httpx.MapDBError(err, "")
	}
	return ver, nil
}

func (r *DimensionRepository) DeleteCostCenter(ctx context.Context, scope []uuid.UUID, arg dimensiondb.DeleteCostCenterParams) error {
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		var childCount, ruleCount int64
		if e := tx.QueryRow(ctx, "SELECT COUNT(*) FROM cc.cost_center WHERE parent_id = $1 AND deleted_at IS NULL", arg.ID).Scan(&childCount); e != nil {
			return e
		}
		if childCount > 0 {
			return httpx.Conflict("HAS_CHILDREN", "cannot delete cost center with active child cost centers")
		}
		if e := tx.QueryRow(ctx, "SELECT COUNT(*) FROM cc.cost_allocation_rule WHERE source_cost_center_id = $1 AND deleted_at IS NULL", arg.ID).Scan(&ruleCount); e != nil {
			return e
		}
		if ruleCount > 0 {
			return httpx.Conflict("HAS_CHILDREN", "cannot delete cost center referenced by active allocation rules")
		}
		n, e := r.q.WithTx(tx).DeleteCostCenter(ctx, arg)
		if e != nil {
			return e
		}
		if n == 0 {
			return staleOrNotFound("cost center")
		}
		return nil
	})
	if err != nil {
		return httpx.MapDBError(err, "")
	}
	return nil
}

// ---------------- Profit Center ----------------

func (r *DimensionRepository) CreateProfitCenter(ctx context.Context, scope []uuid.UUID, arg dimensiondb.CreateProfitCenterParams, corr uuid.UUID) (dimensiondb.CreateProfitCenterRow, error) {
	var out dimensiondb.CreateProfitCenterRow
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if out, e = q.CreateProfitCenter(ctx, arg); e != nil {
			return e
		}
		return emit(ctx, q, "ProfitCenter", "dimension.profit_center.upserted", out.ID, arg.OrganizationID, corr,
			map[string]any{"code": arg.Code, "name": arg.Name, "status": arg.Status})
	})
	if err != nil {
		return out, httpx.MapDBError(err, "profit center with this code already exists in organization")
	}
	return out, nil
}

func (r *DimensionRepository) GetProfitCenter(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (dimensiondb.PcProfitCenter, error) {
	var out dimensiondb.PcProfitCenter
	err := r.withOrgReadTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetProfitCenter(ctx, id)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("profit center not found")
		}
		return e
	})
	return out, err
}

func (r *DimensionRepository) ListProfitCenters(ctx context.Context, scope []uuid.UUID, status *string, limit, offset int32) ([]dimensiondb.PcProfitCenter, int64, error) {
	var rows []dimensiondb.PcProfitCenter
	var total int64
	err := r.withOrgReadTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if total, e = q.CountProfitCenters(ctx, status); e != nil {
			return e
		}
		rows, e = q.ListProfitCenters(ctx, dimensiondb.ListProfitCentersParams{Status: status, Limit: limit, Offset: offset})
		return e
	})
	return rows, total, err
}

func (r *DimensionRepository) UpdateProfitCenter(ctx context.Context, scope []uuid.UUID, arg dimensiondb.UpdateProfitCenterParams, corr uuid.UUID) (int32, error) {
	var ver int32
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if arg.ParentID != nil {
			cur := *arg.ParentID
			for depth := 0; depth < 32; depth++ {
				if cur == arg.ID {
					return httpx.BadRequest("parentId creates a profit center hierarchy cycle")
				}
				p, pe := q.GetProfitCenter(ctx, cur)
				if pe != nil {
					if errors.Is(pe, pgx.ErrNoRows) {
						return httpx.BadRequest("parentId profit center not found")
					}
					return pe
				}
				if p.ParentID == nil {
					break
				}
				cur = *p.ParentID
			}
		}
		var e error
		ver, e = q.UpdateProfitCenter(ctx, arg)
		if errors.Is(e, pgx.ErrNoRows) {
			return staleOrNotFound("profit center")
		}
		if e != nil {
			return e
		}
		return emit(ctx, q, "ProfitCenter", "dimension.profit_center.upserted", arg.ID, scope[0], corr,
			map[string]any{"name": arg.Name, "status": arg.Status})
	})
	if err != nil {
		return 0, httpx.MapDBError(err, "")
	}
	return ver, nil
}

func (r *DimensionRepository) DeleteProfitCenter(ctx context.Context, scope []uuid.UUID, arg dimensiondb.DeleteProfitCenterParams) error {
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		var childCount int64
		if e := tx.QueryRow(ctx, "SELECT COUNT(*) FROM pc.profit_center WHERE parent_id = $1 AND deleted_at IS NULL", arg.ID).Scan(&childCount); e != nil {
			return e
		}
		if childCount > 0 {
			return httpx.Conflict("HAS_CHILDREN", "cannot delete profit center with active child profit centers")
		}
		n, e := r.q.WithTx(tx).DeleteProfitCenter(ctx, arg)
		if e != nil {
			return e
		}
		if n == 0 {
			return staleOrNotFound("profit center")
		}
		return nil
	})
	if err != nil {
		return httpx.MapDBError(err, "")
	}
	return nil
}

// ---------------- Assignments ----------------

func (r *DimensionRepository) CreateCostCenterAssignment(ctx context.Context, scope []uuid.UUID, arg dimensiondb.CreateCostCenterAssignmentParams) (dimensiondb.CreateCostCenterAssignmentRow, error) {
	var out dimensiondb.CreateCostCenterAssignmentRow
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateCostCenterAssignment(ctx, arg)
		return e
	})
	if err != nil {
		return out, httpx.MapDBError(err, "cost center assignment conflict")
	}
	return out, nil
}

func (r *DimensionRepository) ListCostCenterAssignments(ctx context.Context, scope []uuid.UUID, costCenterID *uuid.UUID, limit, offset int32) ([]dimensiondb.CcCostCenterAssignment, int64, error) {
	var rows []dimensiondb.CcCostCenterAssignment
	var total int64
	err := r.withOrgReadTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if total, e = q.CountCostCenterAssignments(ctx, costCenterID); e != nil {
			return e
		}
		rows, e = q.ListCostCenterAssignments(ctx, dimensiondb.ListCostCenterAssignmentsParams{
			CostCenterID: costCenterID, Limit: limit, Offset: offset,
		})
		return e
	})
	return rows, total, err
}

func (r *DimensionRepository) DeleteCostCenterAssignment(ctx context.Context, scope []uuid.UUID, arg dimensiondb.DeleteCostCenterAssignmentParams) error {
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		n, e := r.q.WithTx(tx).DeleteCostCenterAssignment(ctx, arg)
		if e != nil {
			return e
		}
		if n == 0 {
			return staleOrNotFound("cost center assignment")
		}
		return nil
	})
	return httpx.MapDBError(err, "")
}

func (r *DimensionRepository) CreateProfitCenterAssignment(ctx context.Context, scope []uuid.UUID, arg dimensiondb.CreateProfitCenterAssignmentParams) (dimensiondb.CreateProfitCenterAssignmentRow, error) {
	var out dimensiondb.CreateProfitCenterAssignmentRow
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateProfitCenterAssignment(ctx, arg)
		return e
	})
	if err != nil {
		return out, httpx.MapDBError(err, "profit center assignment conflict")
	}
	return out, nil
}

func (r *DimensionRepository) ListProfitCenterAssignments(ctx context.Context, scope []uuid.UUID, profitCenterID *uuid.UUID, limit, offset int32) ([]dimensiondb.PcProfitCenterAssignment, int64, error) {
	var rows []dimensiondb.PcProfitCenterAssignment
	var total int64
	err := r.withOrgReadTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if total, e = q.CountProfitCenterAssignments(ctx, profitCenterID); e != nil {
			return e
		}
		rows, e = q.ListProfitCenterAssignments(ctx, dimensiondb.ListProfitCenterAssignmentsParams{
			ProfitCenterID: profitCenterID, Limit: limit, Offset: offset,
		})
		return e
	})
	return rows, total, err
}

func (r *DimensionRepository) DeleteProfitCenterAssignment(ctx context.Context, scope []uuid.UUID, arg dimensiondb.DeleteProfitCenterAssignmentParams) error {
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		n, e := r.q.WithTx(tx).DeleteProfitCenterAssignment(ctx, arg)
		if e != nil {
			return e
		}
		if n == 0 {
			return staleOrNotFound("profit center assignment")
		}
		return nil
	})
	return httpx.MapDBError(err, "")
}
