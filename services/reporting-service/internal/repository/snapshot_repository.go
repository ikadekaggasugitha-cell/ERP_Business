// Package repository is the Reporting (CQRS read model) data-access layer.
package repository

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/reporting-service/internal/reportingdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

// GLAccountDelta carries one posted GL journal line delta to accumulate into rpt.gl_balance_snapshot.
type GLAccountDelta struct {
	OrganizationID uuid.UUID
	FiscalPeriodID uuid.UUID
	AccountID      *uuid.UUID
	AccountCode    string
	ClosingBalance pgtype.Numeric
}

type SnapshotRepository struct {
	db *platform.DB
	q  *reportingdb.Queries
}

func NewSnapshotRepository(db *platform.DB) *SnapshotRepository {
	return &SnapshotRepository{db: db, q: reportingdb.New(db.Pool)}
}

func (r *SnapshotRepository) ConsumeGL(
	ctx context.Context, scope []uuid.UUID,
	mark reportingdb.MarkEventProcessedParams,
	accountDeltas []GLAccountDelta,
) (applied bool, err error) {
	err = r.db.WithOrgScope(ctx, platform.ScopeWithSystemOrg(scope), func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		n, e := q.MarkEventProcessed(ctx, mark)
		if e != nil || n == 0 {
			return e
		}
		for _, delta := range accountDeltas {
			code := strings.TrimSpace(delta.AccountCode)
			if code == "" && delta.AccountID != nil {
				cached, ce := q.GetCOACacheCode(ctx, reportingdb.GetCOACacheCodeParams{
					OrganizationID: delta.OrganizationID,
					AccountID:      *delta.AccountID,
				})
				if ce == nil && strings.TrimSpace(cached) != "" {
					code = strings.TrimSpace(cached)
				} else if ce != nil && !errors.Is(ce, pgx.ErrNoRows) {
					return ce
				} else {
					code = "ACCT:" + delta.AccountID.String()
				}
			}
			if code == "" {
				continue
			}
			if len(code) > 50 {
				code = code[:50]
			}
			if _, e = q.AccumulateGLBalanceSnapshot(ctx, reportingdb.AccumulateGLBalanceSnapshotParams{
				OrganizationID: delta.OrganizationID,
				FiscalPeriodID: delta.FiscalPeriodID,
				AccountCode:    code,
				ClosingBalance: delta.ClosingBalance,
			}); e != nil {
				return e
			}
		}
		applied = true
		return nil
	})
	return applied, err
}

func (r *SnapshotRepository) ConsumeCOAAccount(
	ctx context.Context, scope []uuid.UUID,
	mark reportingdb.MarkEventProcessedParams,
	up reportingdb.UpsertCOACacheParams,
) (applied bool, err error) {
	err = r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		n, e := q.MarkEventProcessed(ctx, mark)
		if e != nil || n == 0 {
			return e
		}
		if e = q.UpsertCOACache(ctx, up); e != nil {
			return e
		}
		placeholder := "ACCT:" + up.AccountID.String()
		if len(placeholder) > 50 {
			placeholder = placeholder[:50]
		}
		if e = q.MergePlaceholderGLBalanceSnapshots(ctx, reportingdb.MergePlaceholderGLBalanceSnapshotsParams{
			OrganizationID: up.OrganizationID,
			NewAccountCode: up.AccountCode,
			OldAccountCode: placeholder,
		}); e != nil {
			return e
		}
		if e = q.DeletePlaceholderGLBalanceSnapshots(ctx, reportingdb.DeletePlaceholderGLBalanceSnapshotsParams{
			OrganizationID: up.OrganizationID,
			OldAccountCode: placeholder,
		}); e != nil {
			return e
		}
		applied = true
		return nil
	})
	return applied, err
}

func (r *SnapshotRepository) ConsumeSalesSummary(
	ctx context.Context, scope []uuid.UUID,
	mark reportingdb.MarkEventProcessedParams,
	up reportingdb.UpsertSalesSummaryParams,
) (applied bool, err error) {
	err = r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		n, e := q.MarkEventProcessed(ctx, mark)
		if e != nil || n == 0 {
			return e
		}
		if _, e = q.UpsertSalesSummary(ctx, up); e != nil {
			return e
		}
		if mUp, merr := initialMarginFromSales(up); merr == nil {
			if _, e = q.UpsertMarginAnalysis(ctx, mUp); e != nil {
				return e
			}
		}
		applied = true
		return nil
	})
	return applied, err
}

func (r *SnapshotRepository) ConsumeInventoryPosition(
	ctx context.Context, scope []uuid.UUID,
	mark reportingdb.MarkEventProcessedParams,
	ups ...reportingdb.UpsertInventoryPositionParams,
) (applied bool, err error) {
	err = r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		n, e := q.MarkEventProcessed(ctx, mark)
		if e != nil || n == 0 {
			return e
		}
		for _, up := range ups {
			if _, e = q.UpsertInventoryPosition(ctx, up); e != nil {
				return e
			}
		}
		applied = true
		return nil
	})
	return applied, err
}

func (r *SnapshotRepository) ListGLWithCount(ctx context.Context, scope []uuid.UUID, arg reportingdb.ListGLBalanceSnapshotsParams) ([]reportingdb.ListGLBalanceSnapshotsRow, int64, error) {
	var out []reportingdb.ListGLBalanceSnapshotsRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		out, e = q.ListGLBalanceSnapshots(ctx, arg)
		if e != nil {
			return e
		}
		total, e = q.CountGLBalanceSnapshots(ctx)
		return e
	})
	return out, total, err
}

func (r *SnapshotRepository) ListSalesWithCount(ctx context.Context, scope []uuid.UUID, arg reportingdb.ListSalesSummariesParams) ([]reportingdb.RptSalesSummary, int64, error) {
	var out []reportingdb.RptSalesSummary
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		out, e = q.ListSalesSummaries(ctx, arg)
		if e != nil {
			return e
		}
		total, e = q.CountSalesSummaries(ctx)
		return e
	})
	return out, total, err
}

func (r *SnapshotRepository) ListInventoryWithCount(ctx context.Context, scope []uuid.UUID, arg reportingdb.ListInventoryPositionsParams) ([]reportingdb.RptInventoryPosition, int64, error) {
	var out []reportingdb.RptInventoryPosition
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		out, e = q.ListInventoryPositions(ctx, arg)
		if e != nil {
			return e
		}
		total, e = q.CountInventoryPositions(ctx)
		return e
	})
	return out, total, err
}

func (r *SnapshotRepository) ListMarginAnalysisWithCount(
	ctx context.Context,
	scope []uuid.UUID,
	listArg reportingdb.ListMarginAnalysisParams,
	countArg reportingdb.CountMarginAnalysisParams,
) ([]reportingdb.RptMarginAnalysis, int64, error) {
	var out []reportingdb.RptMarginAnalysis
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		out, e = q.ListMarginAnalysis(ctx, listArg)
		if e != nil {
			return e
		}
		total, e = q.CountMarginAnalysis(ctx, countArg)
		return e
	})
	return out, total, err
}

func initialMarginFromSales(up reportingdb.UpsertSalesSummaryParams) (reportingdb.UpsertMarginAnalysisParams, error) {
	zero, err := platform.ParseNumeric("0.0000")
	if err != nil {
		return reportingdb.UpsertMarginAnalysisParams{}, err
	}
	pct, _ := platform.ParseNumeric("100.00")
	return reportingdb.UpsertMarginAnalysisParams{
		OrganizationID:   up.OrganizationID,
		PeriodYear:       up.PeriodYear,
		PeriodMonth:      up.PeriodMonth,
		ProfitCenterCode: "DEFAULT",
		CustomerID:       up.CustomerID,
		ItemCode:         "ALL",
		RevenueAmount:    up.TotalSalesAmount,
		CogsAmount:       zero,
		FreightCost:      zero,
		GrossMargin:      up.TotalSalesAmount,
		MarginPct:        pct,
	}, nil
}

func (r *SnapshotRepository) UpsertMarginAnalysis(ctx context.Context, scope []uuid.UUID, arg reportingdb.UpsertMarginAnalysisParams) (reportingdb.UpsertMarginAnalysisRow, error) {
	var out reportingdb.UpsertMarginAnalysisRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).UpsertMarginAnalysis(ctx, arg)
		return e
	})
	return out, err
}

func (r *SnapshotRepository) ConsumeMarginAnalysis(
	ctx context.Context, scope []uuid.UUID,
	mark reportingdb.MarkEventProcessedParams,
	up reportingdb.UpsertMarginAnalysisParams,
) (applied bool, err error) {
	err = r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		n, e := q.MarkEventProcessed(ctx, mark)
		if e != nil || n == 0 {
			return e
		}
		if _, e = q.UpsertMarginAnalysis(ctx, up); e != nil {
			return e
		}
		applied = true
		return nil
	})
	return applied, err
}
