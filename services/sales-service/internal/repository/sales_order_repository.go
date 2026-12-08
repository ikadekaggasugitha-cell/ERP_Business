package repository

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/sales-service/internal/salesdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

// SalesOrderDetail aggregates a sales order header with its ordered lines.
type SalesOrderDetail struct {
	Header salesdb.GetSalesOrderRow
	Lines  []salesdb.ListSalesOrderLinesRow
}

// CreateSOLineInput carries validated fixed-point line fields for SO creation/update.
type CreateSOLineInput struct {
	LineNo         int32
	ItemID         uuid.UUID
	OrderQty       pgtype.Numeric
	UnitPrice      pgtype.Numeric
	DiscountAmount pgtype.Numeric
	TaxAmount      pgtype.Numeric
	NetAmount      pgtype.Numeric
}

// CreateSOInput creates a Draft sales order header and its lines atomically.
type CreateSOInput struct {
	OrganizationID uuid.UUID
	SoNo           string
	CustomerID     uuid.UUID
	OrderDate      pgtype.Date
	CurrencyCode   string
	TotalAmount    pgtype.Numeric
	QuotationID    *uuid.UUID
	Lines          []CreateSOLineInput
	CorrelationID  uuid.UUID
	CreatedBy      uuid.UUID
}

// UpdateDraftSOInput updates a Draft sales order header and replaces its lines.
type UpdateDraftSOInput struct {
	ID           uuid.UUID
	RowVersion   int32
	CustomerID   uuid.UUID
	OrderDate    pgtype.Date
	CurrencyCode string
	TotalAmount  pgtype.Numeric
	Lines        []CreateSOLineInput
	UpdatedBy    uuid.UUID
}

// SalesOrderRepository persists sales orders, deliveries, outbox events, and caches.
type SalesOrderRepository struct {
	db *platform.DB
	q  *salesdb.Queries
}

func NewSalesOrderRepository(db *platform.DB) *SalesOrderRepository {
	var q *salesdb.Queries
	if db != nil && db.Pool != nil {
		q = salesdb.New(db.Pool)
	}
	return &SalesOrderRepository{db: db, q: q}
}

func (r *SalesOrderRepository) CreateWithLines(ctx context.Context, scope []uuid.UUID, in CreateSOInput) (SalesOrderDetail, error) {
	var out SalesOrderDetail
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		row, err := qt.CreateSalesOrder(ctx, salesdb.CreateSalesOrderParams{
			OrganizationID: in.OrganizationID,
			SoNo:           in.SoNo,
			CustomerID:     in.CustomerID,
			OrderDate:      in.OrderDate,
			CurrencyCode:   in.CurrencyCode,
			TotalAmount:    in.TotalAmount,
			QuotationID:    in.QuotationID,
			CorrelationID:  in.CorrelationID,
			CreatedBy:      in.CreatedBy,
		})
		if err != nil {
			return httpx.MapDBError(err, "soNo sudah digunakan")
		}
		for _, l := range in.Lines {
			if err := qt.CreateSalesOrderLine(ctx, salesdb.CreateSalesOrderLineParams{
				OrganizationID: in.OrganizationID,
				SalesOrderID:   row.ID,
				LineNo:         l.LineNo,
				ItemID:         l.ItemID,
				OrderQty:       l.OrderQty,
				UnitPrice:      l.UnitPrice,
				DiscountAmount: defaultZeroNumeric(l.DiscountAmount),
				TaxAmount:      defaultZeroNumeric(l.TaxAmount),
				NetAmount:      computeDefaultNetAmount(l),
				CreatedBy:      in.CreatedBy,
			}); err != nil {
				return httpx.MapDBError(err, "duplikat lineNo pada sales order")
			}
		}
		hdr, err := qt.GetSalesOrder(ctx, row.ID)
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		lines, err := qt.ListSalesOrderLines(ctx, row.ID)
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		out = SalesOrderDetail{Header: hdr, Lines: lines}
		return nil
	})
	return out, err
}

func (r *SalesOrderRepository) GetByID(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (SalesOrderDetail, error) {
	var out SalesOrderDetail
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		hdr, err := qt.GetSalesOrder(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.NotFound("sales order tidak ditemukan")
			}
			return httpx.MapDBError(err, "")
		}
		lines, err := qt.ListSalesOrderLines(ctx, id)
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		out = SalesOrderDetail{Header: hdr, Lines: lines}
		return nil
	})
	return out, err
}

func (r *SalesOrderRepository) ListWithCount(ctx context.Context, scope []uuid.UUID, status *string, limit, offset int32) ([]salesdb.ListSalesOrdersRow, int64, error) {
	var items []salesdb.ListSalesOrdersRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		var err error
		total, err = qt.CountSalesOrders(ctx, status)
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		items, err = qt.ListSalesOrders(ctx, salesdb.ListSalesOrdersParams{
			Limit:  limit,
			Offset: offset,
			Status: status,
		})
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		return nil
	})
	return items, total, err
}

func (r *SalesOrderRepository) UpdateDraftWithLines(ctx context.Context, scope []uuid.UUID, in UpdateDraftSOInput) (SalesOrderDetail, error) {
	var out SalesOrderDetail
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		cur, err := qt.GetSalesOrder(ctx, in.ID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.NotFound("sales order tidak ditemukan")
			}
			return httpx.MapDBError(err, "")
		}
		if cur.Status != "Draft" {
			return httpx.Conflict("INVALID_STATE", "hanya sales order berstatus Draft yang dapat diubah")
		}
		if cur.RowVersion != in.RowVersion {
			return httpx.Conflict("VERSION_CONFLICT", "rowVersion tidak cocok (data sudah diubah)")
		}
		updBy := in.UpdatedBy
		if _, err := qt.UpdateDraftSalesOrder(ctx, salesdb.UpdateDraftSalesOrderParams{
			ID:           in.ID,
			RowVersion:   in.RowVersion,
			CustomerID:   in.CustomerID,
			OrderDate:    in.OrderDate,
			CurrencyCode: in.CurrencyCode,
			TotalAmount:  in.TotalAmount,
			UpdatedBy:    &updBy,
		}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.Conflict("VERSION_CONFLICT", "sales order berubah saat diperbarui")
			}
			return httpx.MapDBError(err, "")
		}
		if err := qt.DeleteSalesOrderLines(ctx, in.ID); err != nil {
			return httpx.MapDBError(err, "")
		}
		for _, l := range in.Lines {
			if err := qt.CreateSalesOrderLine(ctx, salesdb.CreateSalesOrderLineParams{
				OrganizationID: cur.OrganizationID,
				SalesOrderID:   in.ID,
				LineNo:         l.LineNo,
				ItemID:         l.ItemID,
				OrderQty:       l.OrderQty,
				UnitPrice:      l.UnitPrice,
				DiscountAmount: defaultZeroNumeric(l.DiscountAmount),
				TaxAmount:      defaultZeroNumeric(l.TaxAmount),
				NetAmount:      computeDefaultNetAmount(l),
				CreatedBy:      in.UpdatedBy,
			}); err != nil {
				return httpx.MapDBError(err, "duplikat lineNo pada sales order")
			}
		}
		hdr, err := qt.GetSalesOrder(ctx, in.ID)
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		lines, err := qt.ListSalesOrderLines(ctx, in.ID)
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		out = SalesOrderDetail{Header: hdr, Lines: lines}
		return nil
	})
	return out, err
}

func (r *SalesOrderRepository) DeleteDraft(ctx context.Context, scope []uuid.UUID, id uuid.UUID, version int32, updatedBy uuid.UUID) error {
	return r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		cur, err := qt.GetSalesOrder(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.NotFound("sales order tidak ditemukan")
			}
			return httpx.MapDBError(err, "")
		}
		if cur.Status != "Draft" {
			return httpx.Conflict("INVALID_STATE", "hanya sales order berstatus Draft yang dapat dihapus")
		}
		if cur.RowVersion != version {
			return httpx.Conflict("VERSION_CONFLICT", "rowVersion tidak cocok")
		}
		n, err := qt.SoftDeleteDraftSalesOrder(ctx, salesdb.SoftDeleteDraftSalesOrderParams{
			ID:         id,
			RowVersion: version,
			UpdatedBy:  &updatedBy,
		})
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		if n == 0 {
			return httpx.Conflict("VERSION_CONFLICT", "sales order gagal dihapus karena perubahan paralel")
		}
		return nil
	})
}

type confirmedSOLinePayload struct {
	LineNo    int32  `json:"lineNo"`
	ItemID    string `json:"itemId"`
	OrderQty  string `json:"orderQty"`
	UnitPrice string `json:"unitPrice"`
}

func (r *SalesOrderRepository) ConfirmAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, version int32, warehouseID *uuid.UUID, updatedBy, corrID uuid.UUID) (SalesOrderDetail, error) {
	return r.ConfirmAndEmitWithCredit(ctx, scope, id, version, warehouseID, false, updatedBy, corrID)
}

func (r *SalesOrderRepository) ConfirmAndEmitWithCredit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, version int32, warehouseID *uuid.UUID, overrideCredit bool, updatedBy, corrID uuid.UUID) (SalesOrderDetail, error) {
	var out SalesOrderDetail
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		hdr, err := qt.GetSalesOrder(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.NotFound("sales order tidak ditemukan")
			}
			return httpx.MapDBError(err, "")
		}
		if hdr.Status != "Draft" {
			return httpx.Conflict("INVALID_STATE", "hanya sales order berstatus Draft yang dapat dikonfirmasi")
		}
		if hdr.RowVersion != version {
			return httpx.Conflict("VERSION_CONFLICT", "rowVersion tidak cocok")
		}
		lines, err := qt.ListSalesOrderLines(ctx, id)
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		if len(lines) == 0 {
			return httpx.Unprocessable("EMPTY_LINES", "sales order wajib memiliki minimal satu baris item sebelum dikonfirmasi")
		}
		creditStatus, err := checkCustomerCreditTx(ctx, qt, hdr.OrganizationID, hdr.CustomerID, hdr.ID, hdr.TotalAmount, overrideCredit)
		if err != nil {
			return err
		}
		newVer, err := qt.ConfirmSalesOrder(ctx, salesdb.ConfirmSalesOrderParams{
			ID:                id,
			RowVersion:        version,
			UpdatedBy:         &updatedBy,
			CreditCheckStatus: creditStatus,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.Conflict("VERSION_CONFLICT", "sales order gagal dikonfirmasi karena perubahan paralel")
			}
			return httpx.MapDBError(err, "")
		}
		hdr.Status = "Confirmed"
		hdr.CreditCheckStatus = creditStatus
		hdr.RowVersion = newVer

		evLines := make([]confirmedSOLinePayload, 0, len(lines))
		for _, l := range lines {
			evLines = append(evLines, confirmedSOLinePayload{
				LineNo:    l.LineNo,
				ItemID:    l.ItemID.String(),
				OrderQty:  platform.FormatNumeric(l.OrderQty, 4),
				UnitPrice: platform.FormatNumeric(l.UnitPrice, 4),
			})
		}
		payloadMap := map[string]any{
			"soNo":         hdr.SoNo,
			"customerId":   hdr.CustomerID.String(),
			"orderDate":    platform.FormatDate(hdr.OrderDate),
			"currencyCode": hdr.CurrencyCode,
			"totalAmount":  platform.FormatNumeric(hdr.TotalAmount, 4),
			"status":       "Confirmed",
			"lines":        evLines,
		}
		if warehouseID != nil && *warehouseID != uuid.Nil {
			payloadMap["warehouseId"] = warehouseID.String()
		}
		payload, err := json.Marshal(payloadMap)
		if err != nil {
			return err
		}
		if err := qt.InsertOutbox(ctx, salesdb.InsertOutboxParams{
			AggregateType:  "sales_order",
			AggregateID:    id,
			EventType:      "sales.order.confirmed",
			Payload:        payload,
			OrganizationID: hdr.OrganizationID,
			CorrelationID:  corrID,
		}); err != nil {
			return httpx.MapDBError(err, "")
		}
		out = SalesOrderDetail{Header: hdr, Lines: lines}
		return nil
	})
	return out, err
}
