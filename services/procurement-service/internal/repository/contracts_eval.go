package repository

import (
	"context"
	"errors"
	"math/big"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/procurement-service/internal/procurementdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

// ErrAgreementExceeded indicates consuming the requested amount exceeds target_value.
var ErrAgreementExceeded = errors.New("consumed value exceeds agreement target value")

// CreateOutlineAgreement inserts a new vendor outline agreement / contract.
func (r *PurchaseOrderRepository) CreateOutlineAgreement(ctx context.Context, scope []uuid.UUID, arg procurementdb.CreateOutlineAgreementParams) (procurementdb.CreateOutlineAgreementRow, error) {
	var out procurementdb.CreateOutlineAgreementRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateOutlineAgreement(ctx, arg)
		return e
	})
	return out, err
}

// ListOutlineAgreementsWithCount lists outline agreements with optional status filter.
func (r *PurchaseOrderRepository) ListOutlineAgreementsWithCount(ctx context.Context, scope []uuid.UUID, arg procurementdb.ListOutlineAgreementsParams) ([]procurementdb.ListOutlineAgreementsRow, int64, error) {
	var rows []procurementdb.ListOutlineAgreementsRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListOutlineAgreements(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountOutlineAgreements(ctx, arg.Status)
		return e
	})
	return rows, total, err
}

// ConsumeOutlineAgreementAmount adds draw-down spend against an Active agreement inside RLS scope.
func (r *PurchaseOrderRepository) ConsumeOutlineAgreementAmount(ctx context.Context, scope []uuid.UUID, id uuid.UUID, amount pgtype.Numeric, actor uuid.UUID) (procurementdb.ConsumeOutlineAgreementRow, error) {
	var out procurementdb.ConsumeOutlineAgreementRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		cur, e := q.GetOutlineAgreement(ctx, id)
		if e != nil {
			return e
		}
		if cur.Status != "Active" {
			return ErrRFQNotOpen
		}
		targetRat := platform.NumericToRat(cur.TargetValue)
		consumedRat := platform.NumericToRat(cur.ConsumedValue)
		deltaRat := platform.NumericToRat(amount)
		if targetRat == nil || consumedRat == nil || deltaRat == nil || deltaRat.Sign() <= 0 {
			return ErrAgreementExceeded
		}
		nextConsumed := new(big.Rat).Add(consumedRat, deltaRat)
		if nextConsumed.Cmp(targetRat) > 0 {
			return ErrAgreementExceeded
		}
		nextNum, e := platform.RatToNumeric(nextConsumed, 4)
		if e != nil {
			return e
		}
		nextStatus := "Active"
		if nextConsumed.Cmp(targetRat) == 0 {
			nextStatus = "Exhausted"
		}
		out, e = q.ConsumeOutlineAgreement(ctx, procurementdb.ConsumeOutlineAgreementParams{
			ID:            cur.ID,
			RowVersion:    cur.RowVersion,
			ConsumedValue: nextNum,
			Status:        nextStatus,
			UpdatedBy:     &actor,
		})
		return e
	})
	return out, err
}

// CreateSupplierEvaluation inserts a vendor performance evaluation score.
func (r *PurchaseOrderRepository) CreateSupplierEvaluation(ctx context.Context, scope []uuid.UUID, arg procurementdb.CreateSupplierEvaluationParams) (procurementdb.CreateSupplierEvaluationRow, error) {
	var out procurementdb.CreateSupplierEvaluationRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateSupplierEvaluation(ctx, arg)
		return e
	})
	return out, err
}

// ListSupplierEvaluationsWithCount lists vendor performance evaluations with optional vendor filter.
func (r *PurchaseOrderRepository) ListSupplierEvaluationsWithCount(ctx context.Context, scope []uuid.UUID, arg procurementdb.ListSupplierEvaluationsParams) ([]procurementdb.ListSupplierEvaluationsRow, int64, error) {
	var rows []procurementdb.ListSupplierEvaluationsRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListSupplierEvaluations(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountSupplierEvaluations(ctx, arg.VendorID)
		return e
	})
	return rows, total, err
}
