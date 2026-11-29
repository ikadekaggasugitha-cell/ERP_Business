// Package repository owns treasury_db transactions (bank accounts,
// payments, bank statement lines, reconciliation, outbox, processed_event).
package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
	"github.com/sinergiinvestasiproperti/erp/services/treasury-cashbank-service/internal/treasurydb"
)

type PaymentRepository struct {
	db *platform.DB
	q  *treasurydb.Queries
}

func NewPaymentRepository(db *platform.DB) *PaymentRepository {
	return &PaymentRepository{db: db, q: treasurydb.New(db.Pool)}
}

// ConsumeAndSchedulePayment idempotently schedules a Draft payment from an
// inbound event (ap.invoice.recorded / payroll.run.completed) inside one tx.
func (r *PaymentRepository) ConsumeAndSchedulePayment(
	ctx context.Context, scope []uuid.UUID,
	evMark treasurydb.MarkEventProcessedParams,
	glClear, sysActor uuid.UUID,
	pay treasurydb.CreatePaymentParams,
) (bool, uuid.UUID, error) {
	var created bool
	var out uuid.UUID
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		n, err := q.MarkEventProcessed(ctx, evMark)
		if err != nil {
			return err
		}
		if n == 0 {
			return nil
		}
		bankID, err := q.EnsureSystemBankAccount(ctx, treasurydb.EnsureSystemBankAccountParams{
			OrganizationID: scope[0],
			GlAccountID:    glClear,
			CreatedBy:      sysActor,
		})
		if err != nil {
			return err
		}
		pay.BankAccountID = bankID
		row, err := q.CreatePayment(ctx, pay)
		if err != nil {
			return err
		}
		if pay.ExternalRef != nil && *pay.ExternalRef != "" {
			if err := q.CreatePaymentAllocation(ctx, treasurydb.CreatePaymentAllocationParams{
				OrganizationID:    pay.OrganizationID,
				PaymentID:         row.ID,
				TargetDocumentRef: *pay.ExternalRef,
				AllocatedAmount:   pay.Amount,
				CreatedBy:         sysActor,
			}); err != nil {
				return err
			}
		}
		created = true
		out = row.ID
		return nil
	})
	return created, out, err
}

func (r *PaymentRepository) CreatePayment(ctx context.Context, scope []uuid.UUID, arg treasurydb.CreatePaymentParams, allocs []treasurydb.CreatePaymentAllocationParams) (treasurydb.CreatePaymentRow, error) {
	var out treasurydb.CreatePaymentRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if _, err := q.GetBankAccount(ctx, arg.BankAccountID); err != nil {
			return err
		}
		var e error
		if out, e = q.CreatePayment(ctx, arg); e != nil {
			return e
		}
		for _, a := range allocs {
			a.PaymentID = out.ID
			a.OrganizationID = arg.OrganizationID
			a.CreatedBy = arg.CreatedBy
			if e = q.CreatePaymentAllocation(ctx, a); e != nil {
				return e
			}
		}
		return nil
	})
	return out, err
}

func (r *PaymentRepository) GetWithAllocations(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (treasurydb.TrsPayment, []treasurydb.ListPaymentAllocationsRow, error) {
	var p treasurydb.TrsPayment
	var allocs []treasurydb.ListPaymentAllocationsRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if p, e = q.GetPayment(ctx, id); e != nil {
			return e
		}
		allocs, e = q.ListPaymentAllocations(ctx, id)
		return e
	})
	return p, allocs, err
}

func (r *PaymentRepository) ListWithCount(ctx context.Context, scope []uuid.UUID, arg treasurydb.ListPaymentsParams) ([]treasurydb.ListPaymentsRow, int64, error) {
	var rows []treasurydb.ListPaymentsRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListPayments(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountPayments(ctx, treasurydb.CountPaymentsParams{
			Status:        arg.Status,
			BankAccountID: arg.BankAccountID,
		})
		return e
	})
	return rows, total, err
}

func (r *PaymentRepository) UpdateDraft(ctx context.Context, scope []uuid.UUID, arg treasurydb.UpdateDraftPaymentParams, allocs []treasurydb.CreatePaymentAllocationParams) (int32, error) {
	var ver int32
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if _, err := q.GetBankAccount(ctx, arg.BankAccountID); err != nil {
			return err
		}
		var e error
		ver, e = q.UpdateDraftPayment(ctx, arg)
		if e != nil {
			return e
		}
		if allocs != nil {
			if e = q.DeletePaymentAllocations(ctx, arg.ID); e != nil {
				return e
			}
			actor := uuid.Nil
			if arg.UpdatedBy != nil {
				actor = *arg.UpdatedBy
			}
			for _, a := range allocs {
				a.PaymentID = arg.ID
				a.OrganizationID = scope[0]
				a.CreatedBy = actor
				if e = q.CreatePaymentAllocation(ctx, a); e != nil {
					return e
				}
			}
		}
		return nil
	})
	return ver, err
}

func (r *PaymentRepository) DeleteDraft(ctx context.Context, scope []uuid.UUID, arg treasurydb.DeleteDraftPaymentParams) (int64, error) {
	var n int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		n, e = r.q.WithTx(tx).DeleteDraftPayment(ctx, arg)
		return e
	})
	return n, err
}

// SettleAndEmit transitions Draft->Settled (optimistic-locked) AND writes
// treasury.payment.settled + cashbank.payment.settled outbox events in one tx.
func (r *PaymentRepository) SettleAndEmit(
	ctx context.Context, scope []uuid.UUID,
	settle treasurydb.SettlePaymentParams, events ...treasurydb.InsertOutboxParams,
) (int32, error) {
	var ver int32
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if ver, e = q.SettlePayment(ctx, settle); e != nil {
			return e
		}
		for _, ev := range events {
			if e = q.InsertOutbox(ctx, ev); e != nil {
				return e
			}
		}
		return nil
	})
	return ver, err
}

// DrainAndPublish relays unpublished outbox rows to Kafka inside one DB tx
// using FOR UPDATE SKIP LOCKED so concurrent replicas never double-publish.
func (r *PaymentRepository) DrainAndPublish(ctx context.Context, limit int32, pub *eventbus.Publisher) (int, error) {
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
					return q.MarkOutboxPublished(ctx, treasurydb.MarkOutboxPublishedParams{ID: row.ID, CreatedAt: row.CreatedAt})
				},
			}
		}
		return items, nil
	})
}
