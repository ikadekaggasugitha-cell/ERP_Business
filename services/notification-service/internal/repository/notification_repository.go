package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/notification-service/internal/ntfdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type NotificationRepository struct {
	db *platform.DB
	q  *ntfdb.Queries
}

func NewNotificationRepository(db *platform.DB) *NotificationRepository {
	var q *ntfdb.Queries
	if db != nil && db.Pool != nil {
		q = ntfdb.New(db.Pool)
	}
	return &NotificationRepository{db: db, q: q}
}

func (r *NotificationRepository) CreateTemplate(ctx context.Context, scope []uuid.UUID, arg ntfdb.CreateTemplateParams) (ntfdb.CreateTemplateRow, error) {
	var out ntfdb.CreateTemplateRow
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateTemplate(ctx, arg)
		return e
	})
	return out, err
}

func (r *NotificationRepository) GetTemplateByCodeChannel(ctx context.Context, scope []uuid.UUID, code, channel string) (ntfdb.GetTemplateByCodeChannelRow, error) {
	var out ntfdb.GetTemplateByCodeChannelRow
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetTemplateByCodeChannel(ctx, ntfdb.GetTemplateByCodeChannelParams{Code: code, Channel: channel})
		return e
	})
	return out, err
}

func (r *NotificationRepository) ListTemplates(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]ntfdb.ListTemplatesRow, int64, error) {
	var rows []ntfdb.ListTemplatesRow
	var total int64
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListTemplates(ctx, ntfdb.ListTemplatesParams{Limit: limit, Offset: offset}); e != nil {
			return e
		}
		total, e = q.CountTemplates(ctx)
		return e
	})
	return rows, total, err
}

func (r *NotificationRepository) CreateMessageAndEmit(ctx context.Context, scope []uuid.UUID, arg ntfdb.CreateMessageParams, ev ntfdb.InsertOutboxParams) (ntfdb.CreateMessageRow, error) {
	var out ntfdb.CreateMessageRow
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if out, e = q.CreateMessage(ctx, arg); e != nil {
			return e
		}
		ev.AggregateID = out.ID
		return q.InsertOutbox(ctx, ev)
	})
	return out, err
}

func (r *NotificationRepository) ListMessages(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]ntfdb.ListMessagesRow, int64, error) {
	var rows []ntfdb.ListMessagesRow
	var total int64
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListMessages(ctx, ntfdb.ListMessagesParams{Limit: limit, Offset: offset}); e != nil {
			return e
		}
		total, e = q.CountMessages(ctx)
		return e
	})
	return rows, total, err
}

func (r *NotificationRepository) CreateWebhookEndpoint(ctx context.Context, scope []uuid.UUID, arg ntfdb.CreateWebhookEndpointParams) (ntfdb.CreateWebhookEndpointRow, error) {
	var out ntfdb.CreateWebhookEndpointRow
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateWebhookEndpoint(ctx, arg)
		return e
	})
	return out, err
}

func (r *NotificationRepository) GetWebhookEndpoint(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (ntfdb.GetWebhookEndpointRow, error) {
	var out ntfdb.GetWebhookEndpointRow
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetWebhookEndpoint(ctx, id)
		return e
	})
	return out, err
}

func (r *NotificationRepository) ListWebhookEndpoints(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]ntfdb.ListWebhookEndpointsRow, int64, error) {
	var rows []ntfdb.ListWebhookEndpointsRow
	var total int64
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListWebhookEndpoints(ctx, ntfdb.ListWebhookEndpointsParams{Limit: limit, Offset: offset}); e != nil {
			return e
		}
		total, e = q.CountWebhookEndpoints(ctx)
		return e
	})
	return rows, total, err
}

func (r *NotificationRepository) UpdateWebhookEndpoint(ctx context.Context, scope []uuid.UUID, arg ntfdb.UpdateWebhookEndpointParams) (int32, error) {
	var ver int32
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		ver, e = r.q.WithTx(tx).UpdateWebhookEndpoint(ctx, arg)
		return e
	})
	return ver, err
}

func (r *NotificationRepository) DeleteWebhookEndpoint(ctx context.Context, scope []uuid.UUID, arg ntfdb.DeleteWebhookEndpointParams) (int64, error) {
	var n int64
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		n, e = r.q.WithTx(tx).DeleteWebhookEndpoint(ctx, arg)
		return e
	})
	return n, err
}

func (r *NotificationRepository) GetWebhookDelivery(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (ntfdb.GetWebhookDeliveryRow, error) {
	var out ntfdb.GetWebhookDeliveryRow
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetWebhookDelivery(ctx, id)
		return e
	})
	return out, err
}

func (r *NotificationRepository) ListWebhookDeliveries(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]ntfdb.ListWebhookDeliveriesRow, int64, error) {
	var rows []ntfdb.ListWebhookDeliveriesRow
	var total int64
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListWebhookDeliveries(ctx, ntfdb.ListWebhookDeliveriesParams{Limit: limit, Offset: offset}); e != nil {
			return e
		}
		total, e = q.CountWebhookDeliveries(ctx)
		return e
	})
	return rows, total, err
}

func (r *NotificationRepository) UpdateWebhookDeliveryAttemptAndEmit(ctx context.Context, scope []uuid.UUID, arg ntfdb.UpdateWebhookDeliveryAttemptParams, ev *ntfdb.InsertOutboxParams) (int32, error) {
	var ver int32
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if ver, e = q.UpdateWebhookDeliveryAttempt(ctx, arg); e != nil {
			return e
		}
		if ev != nil {
			return q.InsertOutbox(ctx, *ev)
		}
		return nil
	})
	return ver, err
}

func (r *NotificationRepository) RecordInboundWebhookAndEmit(ctx context.Context, scope []uuid.UUID, arg ntfdb.RecordInboundWebhookLogParams, ev ntfdb.InsertOutboxParams) (ntfdb.RecordInboundWebhookLogRow, error) {
	var out ntfdb.RecordInboundWebhookLogRow
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if out, e = q.RecordInboundWebhookLog(ctx, arg); e != nil {
			return e
		}
		ev.AggregateID = out.ID
		return q.InsertOutbox(ctx, ev)
	})
	return out, err
}

func (r *NotificationRepository) DrainAndPublish(ctx context.Context, batch int32, pub *eventbus.Publisher) (int, error) {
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
					return q.MarkOutboxPublished(ctx, ntfdb.MarkOutboxPublishedParams{ID: row.ID, CreatedAt: row.CreatedAt})
				},
			}
		}
		return items, nil
	})
}
