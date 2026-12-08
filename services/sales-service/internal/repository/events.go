package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/sales-service/internal/salesdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
)

func (r *SalesOrderRepository) ConsumeAndCancel(ctx context.Context, orgID, eventID, soID uuid.UUID, eventType string) error {
	return r.db.WithOrgScope(ctx, []uuid.UUID{orgID}, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		n, err := qt.MarkEventProcessed(ctx, salesdb.MarkEventProcessedParams{
			EventID:   eventID,
			EventType: eventType,
		})
		if err != nil {
			return err
		}
		if n == 0 {
			return nil
		}
		_, err = qt.CancelSalesOrder(ctx, salesdb.CancelSalesOrderParams{
			ID:        soID,
			UpdatedBy: nil,
		})
		return err
	})
}

func (r *SalesOrderRepository) ConsumeAndCreateDraftSO(ctx context.Context, orgID, eventID uuid.UUID, eventType string, in CreateSOInput) error {
	return r.db.WithOrgScope(ctx, []uuid.UUID{orgID}, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		n, err := qt.MarkEventProcessed(ctx, salesdb.MarkEventProcessedParams{
			EventID:   eventID,
			EventType: eventType,
		})
		if err != nil || n == 0 {
			return err
		}
		created, err := qt.CreateSalesOrder(ctx, salesdb.CreateSalesOrderParams{
			OrganizationID: in.OrganizationID,
			SoNo:           in.SoNo,
			CustomerID:     in.CustomerID,
			OrderDate:      in.OrderDate,
			CurrencyCode:   in.CurrencyCode,
			TotalAmount:    in.TotalAmount,
			CorrelationID:  in.CorrelationID,
			CreatedBy:      in.CreatedBy,
		})
		if err != nil {
			return err
		}
		for _, l := range in.Lines {
			if err := qt.CreateSalesOrderLine(ctx, salesdb.CreateSalesOrderLineParams{
				OrganizationID: in.OrganizationID,
				SalesOrderID:   created.ID,
				LineNo:         l.LineNo,
				ItemID:         l.ItemID,
				OrderQty:       l.OrderQty,
				UnitPrice:      l.UnitPrice,
				DiscountAmount: defaultZeroNumeric(l.DiscountAmount),
				TaxAmount:      defaultZeroNumeric(l.TaxAmount),
				NetAmount:      computeDefaultNetAmount(l),
				CreatedBy:      in.CreatedBy,
			}); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *SalesOrderRepository) ConsumeAndCacheParty(ctx context.Context, orgID, eventID, partyID uuid.UUID, eventType, code, name, partyType, creditLimit string, isCreditBlocked bool) error {
	return r.db.WithOrgScope(ctx, []uuid.UUID{orgID}, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		n, err := qt.MarkEventProcessed(ctx, salesdb.MarkEventProcessedParams{
			EventID:   eventID,
			EventType: eventType,
		})
		if err != nil {
			return err
		}
		if n == 0 {
			return nil
		}
		return qt.UpsertMasterdataCache(ctx, salesdb.UpsertMasterdataCacheParams{
			OrganizationID:  orgID,
			PartyID:         partyID,
			Code:            code,
			Name:            name,
			PartyType:       partyType,
			CreditLimit:     ParseCreditLimitNum(creditLimit),
			IsCreditBlocked: isCreditBlocked,
		})
	})
}

func (r *SalesOrderRepository) DrainAndPublish(ctx context.Context, batch int32, pub *eventbus.Publisher) (int, error) {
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
					return q.MarkOutboxPublished(ctx, salesdb.MarkOutboxPublishedParams{ID: row.ID, CreatedAt: row.CreatedAt})
				},
			}
		}
		return items, nil
	})
}
