package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/document-service/internal/dmsdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type DocumentRepository struct {
	db *platform.DB
	q  *dmsdb.Queries
}

func NewDocumentRepository(db *platform.DB) *DocumentRepository {
	var q *dmsdb.Queries
	if db != nil && db.Pool != nil {
		q = dmsdb.New(db.Pool)
	}
	return &DocumentRepository{db: db, q: q}
}

func (r *DocumentRepository) CreateDocumentAndEmit(
	ctx context.Context,
	scope []uuid.UUID,
	docArg dmsdb.CreateDocumentParams,
	verArg dmsdb.CreateDocumentVersionParams,
	ev dmsdb.InsertOutboxParams,
) (dmsdb.CreateDocumentRow, error) {
	var out dmsdb.CreateDocumentRow
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if out, e = q.CreateDocument(ctx, docArg); e != nil {
			return e
		}
		verArg.DocumentID = out.ID
		verArg.OrganizationID = out.OrganizationID
		if _, e = q.CreateDocumentVersion(ctx, verArg); e != nil {
			return e
		}
		ev.AggregateID = out.ID
		return q.InsertOutbox(ctx, ev)
	})
	return out, err
}

func (r *DocumentRepository) GetDocument(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (dmsdb.GetDocumentRow, error) {
	var out dmsdb.GetDocumentRow
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetDocument(ctx, id)
		return e
	})
	return out, err
}

func (r *DocumentRepository) ListDocuments(ctx context.Context, scope []uuid.UUID, arg dmsdb.ListDocumentsParams) ([]dmsdb.ListDocumentsRow, int64, error) {
	var rows []dmsdb.ListDocumentsRow
	var total int64
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListDocuments(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountDocuments(ctx, arg.Category)
		return e
	})
	return rows, total, err
}

func (r *DocumentRepository) ListDocumentVersions(ctx context.Context, scope []uuid.UUID, docID uuid.UUID) ([]dmsdb.ListDocumentVersionsRow, error) {
	var out []dmsdb.ListDocumentVersionsRow
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if _, e := q.GetDocument(ctx, docID); e != nil {
			return e
		}
		var e error
		out, e = q.ListDocumentVersions(ctx, docID)
		return e
	})
	return out, err
}

func (r *DocumentRepository) AddVersionAndEmit(
	ctx context.Context,
	scope []uuid.UUID,
	bump dmsdb.BumpDocumentVersionParams,
	verArg dmsdb.CreateDocumentVersionParams,
	ev dmsdb.InsertOutboxParams,
) (dmsdb.CreateDocumentVersionRow, error) {
	var out dmsdb.CreateDocumentVersionRow
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		b, e := q.BumpDocumentVersion(ctx, bump)
		if e != nil {
			return e
		}
		verArg.VersionNo = b.CurrentVersion
		if out, e = q.CreateDocumentVersion(ctx, verArg); e != nil {
			return e
		}
		return q.InsertOutbox(ctx, ev)
	})
	return out, err
}

func (r *DocumentRepository) ArchiveDocumentAndEmit(ctx context.Context, scope []uuid.UUID, arg dmsdb.ArchiveDocumentParams, ev dmsdb.InsertOutboxParams) (int64, error) {
	var n int64
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if n, e = q.ArchiveDocument(ctx, arg); e != nil {
			return e
		}
		if n == 1 {
			return q.InsertOutbox(ctx, ev)
		}
		return nil
	})
	return n, err
}

func (r *DocumentRepository) CreateAttachmentLink(ctx context.Context, scope []uuid.UUID, arg dmsdb.CreateAttachmentLinkParams) (dmsdb.CreateAttachmentLinkRow, error) {
	var out dmsdb.CreateAttachmentLinkRow
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if _, e := q.GetDocument(ctx, arg.DocumentID); e != nil {
			return e
		}
		var e error
		out, e = q.CreateAttachmentLink(ctx, arg)
		return e
	})
	return out, err
}

func (r *DocumentRepository) ListAttachmentLinks(ctx context.Context, scope []uuid.UUID, arg dmsdb.ListAttachmentLinksParams) ([]dmsdb.ListAttachmentLinksRow, int64, error) {
	var rows []dmsdb.ListAttachmentLinksRow
	var total int64
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListAttachmentLinks(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountAttachmentLinks(ctx, dmsdb.CountAttachmentLinksParams{
			EntityType: arg.EntityType,
			EntityID:   arg.EntityID,
		})
		return e
	})
	return rows, total, err
}

func (r *DocumentRepository) DeleteAttachmentLink(ctx context.Context, scope []uuid.UUID, arg dmsdb.DeleteAttachmentLinkParams) (int64, error) {
	var n int64
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		n, e = r.q.WithTx(tx).DeleteAttachmentLink(ctx, arg)
		return e
	})
	return n, err
}

func (r *DocumentRepository) DrainAndPublish(ctx context.Context, batch int32, pub *eventbus.Publisher) (int, error) {
	return eventbus.DrainOutbox(ctx, r.db.Pool, pub, func(ctx context.Context, tx pgx.Tx) ([]eventbus.OutboxItem, error) {
		q := r.q.WithTx(tx)
		rows, err := q.DrainOutbox(ctx, batch)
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
					return q.MarkOutboxPublished(ctx, dmsdb.MarkOutboxPublishedParams{ID: row.ID, CreatedAt: row.CreatedAt})
				},
			}
		}
		return items, nil
	})
}
