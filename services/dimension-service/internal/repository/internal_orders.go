package repository

import (
	"context"
	"errors"
	"math/big"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/dimension-service/internal/dimensiondb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (r *DimensionRepository) CreateInternalOrder(ctx context.Context, scope []uuid.UUID, arg dimensiondb.CreateInternalOrderParams) (dimensiondb.CreateInternalOrderRow, error) {
	var out dimensiondb.CreateInternalOrderRow
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateInternalOrder(ctx, arg)
		return httpx.MapDBError(e, "")
	})
	return out, err
}

func (r *DimensionRepository) ListInternalOrders(ctx context.Context, scope []uuid.UUID, status *string, limit, offset int32) ([]dimensiondb.ListInternalOrdersRow, int64, error) {
	var rows []dimensiondb.ListInternalOrdersRow
	var total int64
	err := r.withOrgReadTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListInternalOrders(ctx, dimensiondb.ListInternalOrdersParams{
			Limit:  limit,
			Offset: offset,
			Status: status,
		}); e != nil {
			return httpx.MapDBError(e, "")
		}
		total, e = q.CountInternalOrders(ctx, status)
		return httpx.MapDBError(e, "")
	})
	return rows, total, err
}

func (r *DimensionRepository) PostInternalOrderCost(ctx context.Context, scope []uuid.UUID, id uuid.UUID, amount pgtype.Numeric, actor uuid.UUID) (dimensiondb.AddInternalOrderActualCostRow, error) {
	var out dimensiondb.AddInternalOrderActualCostRow
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		cur, e := q.GetInternalOrder(ctx, id)
		if e != nil {
			if errors.Is(e, pgx.ErrNoRows) {
				return httpx.NotFound("internal order tidak ditemukan")
			}
			return httpx.MapDBError(e, "")
		}
		if cur.Status == "Settled" || cur.Status == "Closed" {
			return httpx.Conflict("ORDER_LOCKED", "internal order sudah di-settle atau ditutup")
		}
		budgetRat := platform.NumericToRat(cur.BudgetAmount)
		actualRat := platform.NumericToRat(cur.ActualAmount)
		deltaRat := platform.NumericToRat(amount)
		if budgetRat != nil && budgetRat.Sign() > 0 && actualRat != nil && deltaRat != nil {
			if new(big.Rat).Add(actualRat, deltaRat).Cmp(budgetRat) > 0 {
				return httpx.Unprocessable("BUDGET_EXCEEDED", "biaya aktual melebihi anggaran internal order")
			}
		}
		out, e = q.AddInternalOrderActualCost(ctx, dimensiondb.AddInternalOrderActualCostParams{
			ID:           id,
			ActualAmount: amount,
			UpdatedBy:    &actor,
		})
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.Conflict("ORDER_LOCKED", "status internal order tidak mengizinkan posting")
		}
		return httpx.MapDBError(e, "")
	})
	return out, err
}

func (r *DimensionRepository) SettleInternalOrder(ctx context.Context, scope []uuid.UUID, id, actor, corr uuid.UUID) (dimensiondb.SettleInternalOrderRow, error) {
	var out dimensiondb.SettleInternalOrderRow
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		cur, e := q.GetInternalOrder(ctx, id)
		if e != nil {
			if errors.Is(e, pgx.ErrNoRows) {
				return httpx.NotFound("internal order tidak ditemukan")
			}
			return httpx.MapDBError(e, "")
		}
		if cur.Status != "Open" && cur.Status != "Released" {
			return httpx.Conflict("ALREADY_SETTLED", "internal order sudah di-settle atau ditutup")
		}
		out, e = q.SettleInternalOrder(ctx, dimensiondb.SettleInternalOrderParams{
			ID:        id,
			UpdatedBy: &actor,
		})
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.Conflict("ALREADY_SETTLED", "status internal order berubah")
		}
		if e != nil {
			return httpx.MapDBError(e, "")
		}
		return emit(ctx, q, "InternalOrder", "dimension.internal_order.settled", out.ID, out.OrganizationID, corr, map[string]any{
			"orderNo":      out.OrderNo,
			"orderType":    out.OrderType,
			"actualAmount": platform.FormatNumeric(out.ActualAmount, 4),
		})
	})
	return out, err
}
