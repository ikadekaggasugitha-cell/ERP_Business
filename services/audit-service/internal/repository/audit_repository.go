// Package repository wraps sqlc-generated auditdb queries with the
// PostgreSQL RLS scope boundary (platform.DB.WithOrgScope).
package repository

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/audit-service/internal/auditdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

// GenesisHash returns the deterministic SHA-256 anchor for the first entry in an org audit chain.
func GenesisHash() string {
	sum := sha256.Sum256([]byte("erp-audit-genesis"))
	return hex.EncodeToString(sum[:])
}

// ComputeRowHash computes the tamper-evident SHA-256 chain link for one audit_log entry.
func ComputeRowHash(prevHash string, id uuid.UUID, occurredAt time.Time, orgID uuid.UUID, action, entityType string, corrID uuid.UUID) string {
	h := sha256.New()
	h.Write([]byte(strings.TrimSpace(prevHash)))
	h.Write([]byte("|"))
	h.Write([]byte(id.String()))
	h.Write([]byte("|"))
	h.Write([]byte(occurredAt.UTC().Format(time.RFC3339Nano)))
	h.Write([]byte("|"))
	h.Write([]byte(orgID.String()))
	h.Write([]byte("|"))
	h.Write([]byte(action))
	h.Write([]byte("|"))
	h.Write([]byte(entityType))
	h.Write([]byte("|"))
	h.Write([]byte(corrID.String()))
	return hex.EncodeToString(h.Sum(nil))
}

// AuditRepository provides RLS-enforced read and append operations over audit_db.
type AuditRepository struct {
	db *platform.DB
	q  *auditdb.Queries
}

// NewAuditRepository constructs an AuditRepository bound to the given pool.
func NewAuditRepository(db *platform.DB) *AuditRepository {
	return &AuditRepository{db: db, q: auditdb.New(db.Pool)}
}

// Get retrieves a single audit_log entry by composite PK (id, occurred_at).
func (r *AuditRepository) Get(ctx context.Context, scope []uuid.UUID, id uuid.UUID, occurredAt pgtype.Timestamptz) (auditdb.AuditAuditLog, error) {
	var out auditdb.AuditAuditLog
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var err error
		out, err = r.q.WithTx(tx).GetAuditLog(ctx, auditdb.GetAuditLogParams{ID: id, OccurredAt: occurredAt})
		return err
	})
	return out, err
}

// GetByID retrieves the latest audit_log entry matching id inside the caller's scope.
func (r *AuditRepository) GetByID(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (auditdb.AuditAuditLog, error) {
	var out auditdb.AuditAuditLog
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var err error
		out, err = r.q.WithTx(tx).GetAuditLogByID(ctx, id)
		return err
	})
	return out, err
}

// List returns recent audit entries within the caller's RLS scope.
func (r *AuditRepository) List(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]auditdb.ListAuditLogsRow, error) {
	var out []auditdb.ListAuditLogsRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var err error
		out, err = r.q.WithTx(tx).ListAuditLogs(ctx, auditdb.ListAuditLogsParams{Limit: limit, Offset: offset})
		return err
	})
	return out, err
}

// ListFilter defines optional predicates and pagination for listing audit logs.
type ListFilter struct {
	EntityType    string
	Action        string
	From          pgtype.Timestamptz
	To            pgtype.Timestamptz
	EntityID      *uuid.UUID
	CorrelationID *uuid.UUID
	Limit         int32
	Offset        int32
}

// ListFiltered returns paginated audit entries plus the exact total count inside one RLS tx.
func (r *AuditRepository) ListFiltered(ctx context.Context, scope []uuid.UUID, filter ListFilter) ([]auditdb.ListAuditLogsFilteredRow, int64, error) {
	var items []auditdb.ListAuditLogsFilteredRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var err error
		total, err = q.CountAuditLogsFiltered(ctx, auditdb.CountAuditLogsFilteredParams{
			EntityType:    filter.EntityType,
			Action:        filter.Action,
			FromTs:        filter.From,
			ToTs:          filter.To,
			EntityID:      filter.EntityID,
			CorrelationID: filter.CorrelationID,
		})
		if err != nil {
			return err
		}
		items, err = q.ListAuditLogsFiltered(ctx, auditdb.ListAuditLogsFilteredParams{
			Limit:         filter.Limit,
			Offset:        filter.Offset,
			EntityType:    filter.EntityType,
			Action:        filter.Action,
			FromTs:        filter.From,
			ToTs:          filter.To,
			EntityID:      filter.EntityID,
			CorrelationID: filter.CorrelationID,
		})
		return err
	})
	return items, total, err
}

// ListByEntity returns recent audit entries for one org and entity_type.
func (r *AuditRepository) ListByEntity(ctx context.Context, scope []uuid.UUID, orgID uuid.UUID, entityType string, limit, offset int32) ([]auditdb.ListAuditLogsByEntityRow, error) {
	var out []auditdb.ListAuditLogsByEntityRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var err error
		out, err = r.q.WithTx(tx).ListAuditLogsByEntity(ctx, auditdb.ListAuditLogsByEntityParams{
			OrganizationID: orgID,
			EntityType:     entityType,
			Limit:          limit,
			Offset:         offset,
		})
		return err
	})
	return out, err
}

// Record appends one entry to the immutable audit_log partition table with persisted hash chain.
func (r *AuditRepository) Record(ctx context.Context, scope []uuid.UUID, arg auditdb.RecordAuditLogParams) (auditdb.RecordAuditLogRow, error) {
	var out auditdb.RecordAuditLogRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var err error
		out, err = r.appendChained(ctx, tx, r.q.WithTx(tx), arg)
		return err
	})
	return out, err
}

// RecordFromEvent atomically de-duplicates by event_id and appends an audit_log row.
// Returns (true, nil) if already processed, (false, nil) on fresh append.
func (r *AuditRepository) RecordFromEvent(ctx context.Context, scope []uuid.UUID, proc auditdb.MarkEventProcessedParams, entry auditdb.RecordAuditLogParams) (bool, error) {
	alreadyProcessed := false
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		n, err := q.MarkEventProcessed(ctx, proc)
		if err != nil {
			return err
		}
		if n == 0 {
			alreadyProcessed = true
			return nil
		}
		_, err = r.appendChained(ctx, tx, q, entry)
		return err
	})
	return alreadyProcessed, err
}

func (r *AuditRepository) appendChained(ctx context.Context, tx pgx.Tx, q *auditdb.Queries, arg auditdb.RecordAuditLogParams) (auditdb.RecordAuditLogRow, error) {
	if arg.ID == uuid.Nil {
		arg.ID = uuid.New()
	}
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtext($1))", arg.OrganizationID.String()); err != nil {
		return auditdb.RecordAuditLogRow{}, err
	}
	prevHash := GenesisHash()
	latest, err := q.GetLatestAuditRowHash(ctx, arg.OrganizationID)
	if err == nil && latest != nil {
		if trimmed := strings.TrimSpace(*latest); trimmed != "" {
			prevHash = trimmed
		}
	} else if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return auditdb.RecordAuditLogRow{}, err
	}
	occ := arg.OccurredAt.Time.UTC()
	if occ.IsZero() {
		occ = time.Now().UTC()
		arg.OccurredAt = pgtype.Timestamptz{Time: occ, Valid: true}
	}
	rowHash := ComputeRowHash(prevHash, arg.ID, occ, arg.OrganizationID, arg.Action, arg.EntityType, arg.CorrelationID)
	arg.PrevHash = &prevHash
	arg.RowHash = &rowHash
	return q.RecordAuditLog(ctx, arg)
}

// MarkEventProcessed records event_id in the technical processed_event ledger.
func (r *AuditRepository) MarkEventProcessed(ctx context.Context, arg auditdb.MarkEventProcessedParams) (int64, error) {
	return r.q.MarkEventProcessed(ctx, arg)
}
