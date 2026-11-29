package repository

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/sales-service/internal/salesdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

// DeliveryDetail aggregates a delivery header with its delivered lines.
type DeliveryDetail struct {
	Header salesdb.GetDeliveryRow
	Lines  []salesdb.ListDeliveryLinesRow
}

// CreateDeliveryInput posts a full delivery for a Confirmed sales order.
type CreateDeliveryInput struct {
	SalesOrderID  uuid.UUID
	RowVersion    int32
	DeliveryNo    string
	WarehouseID   uuid.UUID
	DeliveryDate  pgtype.Date
	CorrelationID uuid.UUID
	UpdatedBy     uuid.UUID
}

func (r *SalesOrderRepository) CreateDelivery(ctx context.Context, scope []uuid.UUID, in CreateDeliveryInput) (DeliveryDetail, error) {
	var out DeliveryDetail
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		hdr, err := qt.GetSalesOrder(ctx, in.SalesOrderID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.NotFound("sales order tidak ditemukan")
			}
			return httpx.MapDBError(err, "")
		}
		if hdr.Status != "Confirmed" {
			return httpx.Conflict("INVALID_STATE", "hanya sales order berstatus Confirmed yang dapat dikirim")
		}
		if hdr.RowVersion != in.RowVersion {
			return httpx.Conflict("VERSION_CONFLICT", "rowVersion tidak cocok")
		}
		lines, err := qt.ListSalesOrderLines(ctx, in.SalesOrderID)
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		if len(lines) == 0 {
			return httpx.Unprocessable("EMPTY_LINES", "sales order tidak memiliki baris untuk dikirim")
		}

		if _, err := qt.MarkSalesOrderDelivered(ctx, salesdb.MarkSalesOrderDeliveredParams{
			ID:         in.SalesOrderID,
			RowVersion: in.RowVersion,
			UpdatedBy:  &in.UpdatedBy,
		}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.Conflict("VERSION_CONFLICT", "sales order gagal diperbarui menjadi Delivered")
			}
			return httpx.MapDBError(err, "")
		}
		if err := qt.MarkSOLinesDelivered(ctx, salesdb.MarkSOLinesDeliveredParams{
			SalesOrderID: in.SalesOrderID,
			UpdatedBy:    &in.UpdatedBy,
		}); err != nil {
			return httpx.MapDBError(err, "")
		}

		delNo := in.DeliveryNo
		if delNo == "" {
			delNo = "DO-" + hdr.SoNo
		}
		whID := in.WarehouseID
		if whID == uuid.Nil {
			whID = hdr.OrganizationID
		}
		delDate := in.DeliveryDate
		if !delDate.Valid {
			now := time.Now().UTC()
			delDate = pgtype.Date{Time: time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC), Valid: true}
		}
		dRow, err := qt.CreateDelivery(ctx, salesdb.CreateDeliveryParams{
			OrganizationID: hdr.OrganizationID,
			DeliveryNo:     delNo,
			SalesOrderID:   in.SalesOrderID,
			WarehouseID:    whID,
			DeliveryDate:   delDate,
			CorrelationID:  in.CorrelationID,
			CreatedBy:      in.UpdatedBy,
		})
		if err != nil {
			return httpx.MapDBError(err, "deliveryNo sudah digunakan")
		}
		for _, l := range lines {
			if err := qt.CreateDeliveryLine(ctx, salesdb.CreateDeliveryLineParams{
				OrganizationID: hdr.OrganizationID,
				DeliveryID:     dRow.ID,
				SoLineID:       l.ID,
				LineNo:         l.LineNo,
				ItemID:         l.ItemID,
				DeliveredQty:   l.OrderQty,
				CreatedBy:      in.UpdatedBy,
			}); err != nil {
				return httpx.MapDBError(err, "duplikat lineNo pada delivery")
			}
		}

		payload, err := json.Marshal(map[string]any{
			"deliveryId":   dRow.ID.String(),
			"deliveryNo":   dRow.DeliveryNo,
			"salesOrderId": in.SalesOrderID.String(),
			"soNo":         hdr.SoNo,
			"customerId":   hdr.CustomerID.String(),
			"warehouseId":  whID.String(),
			"status":       "Delivered",
		})
		if err != nil {
			return err
		}
		if err := qt.InsertOutbox(ctx, salesdb.InsertOutboxParams{
			AggregateType:  "delivery",
			AggregateID:    dRow.ID,
			EventType:      "sales.delivery.completed",
			Payload:        payload,
			OrganizationID: hdr.OrganizationID,
			CorrelationID:  in.CorrelationID,
		}); err != nil {
			return httpx.MapDBError(err, "")
		}

		dHdr, err := qt.GetDelivery(ctx, dRow.ID)
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		dLines, err := qt.ListDeliveryLines(ctx, dRow.ID)
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		out = DeliveryDetail{Header: dHdr, Lines: dLines}
		return nil
	})
	return out, err
}

func (r *SalesOrderRepository) GetDelivery(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (DeliveryDetail, error) {
	var out DeliveryDetail
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		hdr, err := qt.GetDelivery(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.NotFound("delivery tidak ditemukan")
			}
			return httpx.MapDBError(err, "")
		}
		lines, err := qt.ListDeliveryLines(ctx, id)
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		out = DeliveryDetail{Header: hdr, Lines: lines}
		return nil
	})
	return out, err
}

func (r *SalesOrderRepository) ListDeliveriesWithCount(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]salesdb.ListDeliveriesRow, int64, error) {
	var items []salesdb.ListDeliveriesRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		var err error
		total, err = qt.CountDeliveries(ctx)
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		items, err = qt.ListDeliveries(ctx, salesdb.ListDeliveriesParams{
			Limit:  limit,
			Offset: offset,
		})
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		return nil
	})
	return items, total, err
}
