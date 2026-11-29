// Package repository provides RLS-enforced Cost Center, Profit Center,
// Allocation Rule persistence and the transactional outbox relay.
package repository

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/dimension-service/internal/dimensiondb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type DimensionRepository struct {
	db *platform.DB
	q  *dimensiondb.Queries
}

func NewDimensionRepository(db *platform.DB) *DimensionRepository {
	var q *dimensiondb.Queries
	if db != nil && db.Pool != nil {
		q = dimensiondb.New(db.Pool)
	}
	return &DimensionRepository{db: db, q: q}
}

// withOrgTx fails closed on an empty tenant scope and runs fn inside a tenant-only write RLS tx.
func (r *DimensionRepository) withOrgTx(ctx context.Context, scope []uuid.UUID, fn func(pgx.Tx) error) error {
	if len(scope) == 0 {
		return errors.New("org scope must not be empty")
	}
	return r.db.WithTenantWriteScope(ctx, scope, fn)
}

// withOrgReadTx includes platform.SystemOrgID in the RLS read scope so global seeded dimensions remain visible.
func (r *DimensionRepository) withOrgReadTx(ctx context.Context, scope []uuid.UUID, fn func(pgx.Tx) error) error {
	if len(scope) == 0 {
		return errors.New("org scope must not be empty")
	}
	return r.db.WithOrgReadScope(ctx, scope, fn)
}

func emit(ctx context.Context, q *dimensiondb.Queries, aggType, eventType string, id, org, corr uuid.UUID, payload map[string]any) error {
	payload["id"] = id.String()
	payload["organizationId"] = org.String()
	b, _ := json.Marshal(payload)
	return q.InsertOutbox(ctx, dimensiondb.InsertOutboxParams{
		AggregateType: aggType, AggregateID: id, EventType: eventType,
		Payload: b, OrganizationID: org, CorrelationID: corr,
	})
}

func staleOrNotFound(what string) error {
	return httpx.Conflict("STALE_ROW_VERSION", "rowVersion basi atau "+what+" tidak ditemukan")
}

// DrainAndPublish drains cc.outbox under FOR UPDATE SKIP LOCKED inside a tx.
// Partial publish failures commit already-published rows (never roll back the batch).
func (r *DimensionRepository) DrainAndPublish(ctx context.Context, limit int32, pub *eventbus.Publisher) (int, error) {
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
					return q.MarkOutboxPublished(ctx, dimensiondb.MarkOutboxPublishedParams{ID: row.ID, CreatedAt: row.CreatedAt})
				},
			}
		}
		return items, nil
	})
}
