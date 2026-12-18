// Package repository implements gl-service persistence with strict PostgreSQL RLS scope
// enforcement, atomic outbox writes, account balance accumulation, and idempotent event ingest.
package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/gl-service/internal/gldb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type JournalRepository struct {
	db *platform.DB
}

func NewJournalRepository(db *platform.DB) *JournalRepository {
	return &JournalRepository{db: db}
}

func (r *JournalRepository) CreateEntryWithLines(
	ctx context.Context,
	scope []uuid.UUID,
	entry gldb.CreateJournalEntryParams,
	lines []gldb.CreateJournalLineParams,
) (gldb.CreateJournalEntryRow, error) {
	var out gldb.CreateJournalEntryRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := gldb.New(tx)
		row, err := q.CreateJournalEntry(ctx, entry)
		if err != nil {
			return err
		}
		rules, err := loadSplitRules(ctx, q, entry.OrganizationID)
		if err != nil {
			return err
		}
		split, err := splitLines(lines, rules)
		if err != nil {
			return err
		}
		for _, l := range split {
			l.JournalEntryID = row.ID
			l.PostingDate = row.PostingDate
			if err := q.CreateJournalLine(ctx, l); err != nil {
				return err
			}
		}
		out = row
		return nil
	})
	return out, err
}

func (r *JournalRepository) GetByID(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (gldb.GlJournalEntry, []gldb.ListJournalLinesRow, error) {
	var out gldb.GlJournalEntry
	var lines []gldb.ListJournalLinesRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := gldb.New(tx)
		row, err := q.GetJournalEntryByID(ctx, id)
		if err != nil {
			return err
		}
		ls, err := q.ListJournalLines(ctx, gldb.ListJournalLinesParams{
			JournalEntryID: row.ID,
			PostingDate:    row.PostingDate,
		})
		if err != nil {
			return err
		}
		out = row
		lines = ls
		return nil
	})
	return out, lines, err
}

func (r *JournalRepository) ListWithCount(ctx context.Context, scope []uuid.UUID, p gldb.ListJournalEntriesParams) ([]gldb.ListJournalEntriesRow, int64, error) {
	var out []gldb.ListJournalEntriesRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := gldb.New(tx)
		var err error
		out, err = q.ListJournalEntries(ctx, p)
		if err != nil {
			return err
		}
		total, err = q.CountJournalEntries(ctx)
		return err
	})
	return out, total, err
}

func (r *JournalRepository) UpdateDraftEntry(
	ctx context.Context,
	scope []uuid.UUID,
	hdr gldb.UpdateJournalEntryDraftParams,
	lines []gldb.CreateJournalLineParams,
) (int64, error) {
	var n int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := gldb.New(tx)
		var err error
		n, err = q.UpdateJournalEntryDraft(ctx, hdr)
		if err != nil || n == 0 {
			return err
		}
		if len(lines) > 0 {
			entryRow, err := q.GetJournalEntryByID(ctx, hdr.ID)
			if err != nil {
				return err
			}
			rules, err := loadSplitRules(ctx, q, entryRow.OrganizationID)
			if err != nil {
				return err
			}
			split, err := splitLines(lines, rules)
			if err != nil {
				return err
			}
			if err := q.DeleteJournalLines(ctx, gldb.DeleteJournalLinesParams{
				JournalEntryID: hdr.ID,
				PostingDate:    hdr.PostingDate,
			}); err != nil {
				return err
			}
			for _, l := range split {
				l.JournalEntryID = hdr.ID
				l.PostingDate = hdr.PostingDate
				if err := q.CreateJournalLine(ctx, l); err != nil {
					return err
				}
			}
		} else {
			if err := q.RecalculateJournalLinesFunctionalAmount(ctx, gldb.RecalculateJournalLinesFunctionalAmountParams{
				JournalEntryID: hdr.ID,
				PostingDate:    hdr.PostingDate,
				UpdatedBy:      hdr.UpdatedBy,
				ExchangeRate:   hdr.ExchangeRate,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	return n, err
}

func (r *JournalRepository) SoftDeleteDraft(ctx context.Context, scope []uuid.UUID, p gldb.SoftDeleteJournalEntryParams) (int64, error) {
	var n int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var err error
		n, err = gldb.New(tx).SoftDeleteJournalEntry(ctx, p)
		return err
	})
	return n, err
}

func (r *JournalRepository) Totals(ctx context.Context, scope []uuid.UUID, p gldb.JournalEntryTotalsParams) (gldb.JournalEntryTotalsRow, error) {
	var out gldb.JournalEntryTotalsRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var err error
		out, err = gldb.New(tx).JournalEntryTotals(ctx, p)
		return err
	})
	return out, err
}

// DrainAndPublish runs inside a DB transaction holding FOR UPDATE SKIP LOCKED locks
// until Kafka Publish succeeds and published_at is marked.
func (r *JournalRepository) DrainAndPublish(ctx context.Context, limit int32, pub *eventbus.Publisher) (int, error) {
	return eventbus.DrainOutbox(ctx, r.db.Pool, pub, func(ctx context.Context, tx pgx.Tx) ([]eventbus.OutboxItem, error) {
		q := gldb.New(tx)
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
					return q.MarkOutboxPublished(ctx, gldb.MarkOutboxPublishedParams{ID: row.ID, CreatedAt: row.CreatedAt})
				},
			}
		}
		return items, nil
	})
}
