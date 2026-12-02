// Package repository provides RLS-enforced Language, Translation and Locale
// Format persistence plus the transactional outbox relay.
package repository

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/localization-service/internal/localizationdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

var systemOrgID = platform.SystemOrgID

type LocalizationRepository struct {
	db *platform.DB
	q  *localizationdb.Queries
}

func NewLocalizationRepository(db *platform.DB) *LocalizationRepository {
	var q *localizationdb.Queries
	if db != nil && db.Pool != nil {
		q = localizationdb.New(db.Pool)
	}
	return &LocalizationRepository{db: db, q: q}
}

// ScopeWithSystemOrg returns a copy of scope that includes the global system
// organization (seeded languages/locale formats) when scope is non-empty.
func ScopeWithSystemOrg(scope []uuid.UUID) []uuid.UUID {
	return platform.ScopeWithSystemOrg(scope)
}

// withOrgTx fails closed on an empty scope, then runs fn under RLS scope+system org.
func (r *LocalizationRepository) withOrgTx(ctx context.Context, scope []uuid.UUID, fn func(pgx.Tx) error) error {
	if len(scope) == 0 {
		return errors.New("org scope must not be empty")
	}
	return r.db.WithOrgScope(ctx, ScopeWithSystemOrg(scope), fn)
}

func (r *LocalizationRepository) withTenantWriteTx(ctx context.Context, scope []uuid.UUID, fn func(pgx.Tx) error) error {
	if len(scope) == 0 {
		return errors.New("org scope must not be empty")
	}
	return r.db.WithTenantWriteScope(ctx, scope, fn)
}


func emit(ctx context.Context, q *localizationdb.Queries, aggType, eventType string, id, org, corr uuid.UUID, payload map[string]any) error {
	payload["id"] = id.String()
	payload["organizationId"] = org.String()
	b, _ := json.Marshal(payload)
	return q.InsertOutbox(ctx, localizationdb.InsertOutboxParams{
		AggregateType: aggType, AggregateID: id, EventType: eventType,
		Payload: b, OrganizationID: org, CorrelationID: corr,
	})
}

func stale(what string) error {
	return httpx.Conflict("STALE_ROW_VERSION", "rowVersion basi atau "+what+" tidak ditemukan")
}

// ---------------- Language ----------------

func (r *LocalizationRepository) CreateLanguage(ctx context.Context, scope []uuid.UUID, arg localizationdb.CreateLanguageParams, corr uuid.UUID) (localizationdb.CreateLanguageRow, error) {
	var out localizationdb.CreateLanguageRow
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if out, e = q.CreateLanguage(ctx, arg); e != nil {
			return e
		}
		if arg.IsFallback {
			if e = q.ClearFallbackExcept(ctx, localizationdb.ClearFallbackExceptParams{ID: out.ID, OrganizationID: arg.OrganizationID}); e != nil {
				return e
			}
		}
		return emit(ctx, q, "Language", "localization.language.updated", out.ID, arg.OrganizationID, corr,
			map[string]any{"code": arg.Code, "isFallback": arg.IsFallback, "isActive": arg.IsActive})
	})
	if err != nil {
		return out, httpx.MapDBError(err, "language with this code already exists in organization")
	}
	return out, nil
}

func (r *LocalizationRepository) GetLanguage(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (localizationdb.LocLanguage, error) {
	var out localizationdb.LocLanguage
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetLanguage(ctx, id)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("language not found")
		}
		return e
	})
	return out, err
}

func (r *LocalizationRepository) ListLanguages(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]localizationdb.LocLanguage, int64, error) {
	var rows []localizationdb.LocLanguage
	var total int64
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if total, e = q.CountLanguages(ctx); e != nil {
			return e
		}
		rows, e = q.ListLanguages(ctx, localizationdb.ListLanguagesParams{Limit: limit, Offset: offset})
		return e
	})
	return rows, total, err
}

func (r *LocalizationRepository) UpdateLanguage(ctx context.Context, scope []uuid.UUID, arg localizationdb.UpdateLanguageParams, corr uuid.UUID) (int32, error) {
	var ver int32
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		cur, e := q.GetLanguage(ctx, arg.ID)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("language not found")
		}
		if e != nil {
			return e
		}
		if cur.OrganizationID == systemOrgID {
			return httpx.Forbidden("system language cannot be modified")
		}
		ver, e = q.UpdateLanguage(ctx, arg)
		if errors.Is(e, pgx.ErrNoRows) {
			return stale("language")
		}
		if e != nil {
			return e
		}
		if arg.IsFallback {
			if e = q.ClearFallbackExcept(ctx, localizationdb.ClearFallbackExceptParams{ID: arg.ID, OrganizationID: scope[0]}); e != nil {
				return e
			}
		}
		return emit(ctx, q, "Language", "localization.language.updated", arg.ID, scope[0], corr,
			map[string]any{"isFallback": arg.IsFallback, "isActive": arg.IsActive})
	})
	if err != nil {
		return 0, httpx.MapDBError(err, "")
	}
	return ver, nil
}

func (r *LocalizationRepository) DeleteLanguage(ctx context.Context, scope []uuid.UUID, arg localizationdb.DeleteLanguageParams, corr uuid.UUID) error {
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		cur, e := q.GetLanguage(ctx, arg.ID)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("language not found")
		}
		if e != nil {
			return e
		}
		if cur.OrganizationID == systemOrgID {
			return httpx.Forbidden("system language cannot be deleted")
		}
		if cur.IsFallback {
			return httpx.Conflict("FALLBACK_LANGUAGE_LOCKED", "fallback language cannot be deleted")
		}
		n, e := q.DeleteLanguage(ctx, arg)
		if e != nil {
			return e
		}
		if n == 0 {
			return stale("language")
		}
		return emit(ctx, q, "Language", "localization.language.updated", arg.ID, scope[0], corr, map[string]any{"deleted": true})
	})
	return httpx.MapDBError(err, "")
}

// DrainAndPublish drains loc.outbox under FOR UPDATE SKIP LOCKED inside a tx.
// Partial publish failures commit already-published rows (never roll back the batch).
func (r *LocalizationRepository) DrainAndPublish(ctx context.Context, limit int32, pub *eventbus.Publisher) (int, error) {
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
					return q.MarkOutboxPublished(ctx, localizationdb.MarkOutboxPublishedParams{ID: row.ID, CreatedAt: row.CreatedAt})
				},
			}
		}
		return items, nil
	})
}
