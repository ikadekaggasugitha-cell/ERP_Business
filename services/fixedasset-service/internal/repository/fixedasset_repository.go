// Package repository implements RLS-enforced Fixed Asset, Depreciation, and
// Asset Transaction persistence with exact *big.Rat math and transactional outbox.
package repository

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/fixedasset-service/internal/fadb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type FixedAssetRepository struct {
	db *platform.DB
	q  *fadb.Queries
}

func NewFixedAssetRepository(db *platform.DB) *FixedAssetRepository {
	var q *fadb.Queries
	if db != nil && db.Pool != nil {
		q = fadb.New(db.Pool)
	}
	return &FixedAssetRepository{db: db, q: q}
}

func (r *FixedAssetRepository) withOrgTx(ctx context.Context, scope []uuid.UUID, fn func(pgx.Tx) error) error {
	if len(scope) == 0 {
		return errors.New("org scope must not be empty")
	}
	return r.db.WithOrgScope(ctx, platform.ScopeWithSystemOrg(scope), fn)
}

func (r *FixedAssetRepository) withTenantWriteTx(ctx context.Context, scope []uuid.UUID, fn func(pgx.Tx) error) error {
	if len(scope) == 0 {
		return errors.New("org scope must not be empty")
	}
	return r.db.WithTenantWriteScope(ctx, scope, fn)
}


func emit(ctx context.Context, q *fadb.Queries, aggType, eventType string, id, org, corr uuid.UUID, payload map[string]any) error {
	payload["id"] = id.String()
	payload["organizationId"] = org.String()
	b, _ := json.Marshal(payload)
	return q.InsertOutbox(ctx, fadb.InsertOutboxParams{
		AggregateType: aggType, AggregateID: id, EventType: eventType,
		Payload: b, OrganizationID: org, CorrelationID: corr,
	})
}

func (r *FixedAssetRepository) CreateCategory(ctx context.Context, scope []uuid.UUID, arg fadb.CreateAssetCategoryParams) (fadb.CreateAssetCategoryRow, error) {
	var out fadb.CreateAssetCategoryRow
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateAssetCategory(ctx, arg)
		return e
	})
	return out, httpx.MapDBError(err, "asset category code already exists")
}

func (r *FixedAssetRepository) GetCategory(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (fadb.FaAssetCategory, error) {
	var out fadb.FaAssetCategory
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetAssetCategory(ctx, id)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("asset category not found")
		}
		return e
	})
	return out, err
}

func (r *FixedAssetRepository) ListCategories(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]fadb.FaAssetCategory, int64, error) {
	var rows []fadb.FaAssetCategory
	var total int64
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if total, e = q.CountAssetCategories(ctx); e != nil {
			return e
		}
		rows, e = q.ListAssetCategories(ctx, fadb.ListAssetCategoriesParams{Limit: limit, Offset: offset})
		return e
	})
	return rows, total, err
}

func (r *FixedAssetRepository) UpdateCategory(ctx context.Context, scope []uuid.UUID, arg fadb.UpdateAssetCategoryParams) (int32, error) {
	var next int32
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		cur, e := q.GetAssetCategory(ctx, arg.ID)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("asset category not found")
		}
		if e != nil {
			return e
		}
		if cur.OrganizationID == platform.SystemOrgID {
			return httpx.Forbidden("system reference data cannot be modified")
		}
		next, e = q.UpdateAssetCategory(ctx, arg)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.Conflict("STALE_ROW_VERSION", "rowVersion mismatch")
		}
		return e
	})
	return next, httpx.MapDBError(err, "")
}

func (r *FixedAssetRepository) DeleteCategory(ctx context.Context, scope []uuid.UUID, arg fadb.DeleteAssetCategoryParams) error {
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		cur, e := q.GetAssetCategory(ctx, arg.ID)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("asset category not found")
		}
		if e != nil {
			return e
		}
		if cur.OrganizationID == platform.SystemOrgID {
			return httpx.Forbidden("system reference data cannot be modified")
		}
		n, e := q.DeleteAssetCategory(ctx, arg)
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

func (r *FixedAssetRepository) DrainAndPublish(ctx context.Context, limit int32, pub *eventbus.Publisher) (int, error) {
	return eventbus.DrainOutbox(ctx, r.db.Pool, pub, func(ctx context.Context, tx pgx.Tx) ([]eventbus.OutboxItem, error) {
		q := r.q.WithTx(tx)
		rows, err := q.DrainOutbox(ctx, limit)
		if err != nil {
			return nil, err
		}
		items := make([]eventbus.OutboxItem, len(rows))
		for i, row := range rows {
			items[i] = eventbus.OutboxItem{
				Envelope: eventbus.Envelope{
					EventID:        row.ID.String(),
					EventType:      row.EventType,
					AggregateType:  row.AggregateType,
					AggregateID:    row.AggregateID.String(),
					OccurredAt:     row.CreatedAt.Time,
					CorrelationID:  row.CorrelationID.String(),
					OrganizationID: row.OrganizationID.String(),
					SchemaVersion:  "v1",
					Data:           row.Payload,
				},
				Mark: func(ctx context.Context) error {
					return q.MarkOutboxPublished(ctx, fadb.MarkOutboxPublishedParams{ID: row.ID, CreatedAt: row.CreatedAt})
				},
			}
		}
		return items, nil
	})
}

// ConsumeCapExAsset idempotently registers a Draft fixed asset from AP/Procurement CapEx events.
func (r *FixedAssetRepository) ConsumeCapExAsset(
	ctx context.Context, scope []uuid.UUID,
	mark fadb.MarkEventProcessedParams,
	asset fadb.CreateFixedAssetParams,
) (bool, error) {
	var created bool
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		n, e := q.MarkEventProcessed(ctx, mark)
		if e != nil || n == 0 {
			return e
		}
		if asset.AssetCategoryID == uuid.Nil {
			cats, e := q.ListAssetCategories(ctx, fadb.ListAssetCategoriesParams{Limit: 1, Offset: 0})
			if e != nil {
				return e
			}
			if len(cats) == 0 {
				return nil
			}
			asset.AssetCategoryID = cats[0].ID
			if asset.UsefulLifeMonths <= 0 && cats[0].DefaultUsefulLifeMonths != nil && *cats[0].DefaultUsefulLifeMonths > 0 {
				asset.UsefulLifeMonths = *cats[0].DefaultUsefulLifeMonths
			}
			if asset.DepreciationMethod == "" && cats[0].DefaultDepreciationMethod != "" {
				asset.DepreciationMethod = cats[0].DefaultDepreciationMethod
			}
		}
		if _, e := q.CreateFixedAsset(ctx, asset); e != nil {
			return e
		}
		created = true
		return nil
	})
	return created, err
}
