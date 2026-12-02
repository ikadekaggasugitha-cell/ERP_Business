package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/fixedasset-service/internal/fadb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (r *FixedAssetRepository) CreateAsset(ctx context.Context, scope []uuid.UUID, arg fadb.CreateFixedAssetParams) (fadb.CreateFixedAssetRow, error) {
	var out fadb.CreateFixedAssetRow
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateFixedAsset(ctx, arg)
		return e
	})
	return out, httpx.MapDBError(err, "assetNo already exists")
}

func (r *FixedAssetRepository) GetAsset(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (fadb.FaFixedAsset, error) {
	var out fadb.FaFixedAsset
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetFixedAsset(ctx, id)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("fixed asset not found")
		}
		return e
	})
	return out, err
}

func (r *FixedAssetRepository) ListAssets(ctx context.Context, scope []uuid.UUID, status *string, limit, offset int32) ([]fadb.FaFixedAsset, int64, error) {
	var rows []fadb.FaFixedAsset
	var total int64
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if total, e = q.CountFixedAssets(ctx, status); e != nil {
			return e
		}
		rows, e = q.ListFixedAssets(ctx, fadb.ListFixedAssetsParams{Status: status, Limit: limit, Offset: offset})
		return e
	})
	return rows, total, err
}

func (r *FixedAssetRepository) UpdateAssetDraft(ctx context.Context, scope []uuid.UUID, arg fadb.UpdateFixedAssetDraftParams) (int32, error) {
	var next int32
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		a, e := q.GetFixedAsset(ctx, arg.ID)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("fixed asset not found")
		}
		if e != nil {
			return e
		}
		if a.Status != "Draft" {
			return httpx.Conflict("INVALID_STATE", "only Draft fixed asset can be updated")
		}
		if platform.NumericToRat(arg.SalvageValue).Cmp(platform.NumericToRat(a.AcquisitionCost)) > 0 {
			return httpx.Unprocessable("INVALID_SALVAGE", "salvageValue cannot exceed acquisitionCost")
		}
		next, e = q.UpdateFixedAssetDraft(ctx, arg)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.Conflict("STALE_ROW_VERSION", "rowVersion mismatch")
		}
		return e
	})
	return next, httpx.MapDBError(err, "")
}

func (r *FixedAssetRepository) DeleteAssetDraft(ctx context.Context, scope []uuid.UUID, arg fadb.DeleteFixedAssetDraftParams) error {
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		a, e := q.GetFixedAsset(ctx, arg.ID)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("fixed asset not found")
		}
		if e != nil {
			return e
		}
		if a.Status != "Draft" {
			return httpx.Conflict("INVALID_STATE", "only Draft fixed asset can be deleted")
		}
		n, e := q.DeleteFixedAssetDraft(ctx, arg)
		if e != nil {
			return e
		}
		if n == 0 {
			return httpx.Conflict("STALE_ROW_VERSION", "rowVersion mismatch")
		}
		return nil
	})
	return httpx.MapDBError(err, "")
}

func (r *FixedAssetRepository) ListDepreciationEntries(ctx context.Context, scope []uuid.UUID, assetID uuid.UUID) ([]fadb.FaDepreciationEntry, error) {
	var rows []fadb.FaDepreciationEntry
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		rows, e = r.q.WithTx(tx).ListDepreciationEntriesByAsset(ctx, assetID)
		return e
	})
	return rows, err
}

func (r *FixedAssetRepository) ListTransactions(ctx context.Context, scope []uuid.UUID, assetID uuid.UUID) ([]fadb.FaAssetTransaction, error) {
	var rows []fadb.FaAssetTransaction
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		rows, e = r.q.WithTx(tx).ListAssetTransactionsByAsset(ctx, assetID)
		return e
	})
	return rows, err
}
