package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/sales-service/internal/salesdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

// SalesReturnDTO serializes a Sales Return / RMA / Credit or Debit Memo.
type SalesReturnDTO struct {
	ID             string `json:"id"`
	OrganizationID string `json:"organizationId"`
	RmaNo          string `json:"rmaNo"`
	SalesOrderID   string `json:"salesOrderId,omitempty"`
	CustomerID     string `json:"customerId"`
	ReturnType     string `json:"returnType"`
	Reason         string `json:"reason"`
	TaxInvoiceNo   string `json:"taxInvoiceNo,omitempty"`
	TotalAmount    string `json:"totalAmount"`
	CurrencyCode   string `json:"currencyCode"`
	Status         string `json:"status"`
	CreatedBy      string `json:"createdBy"`
	RowVersion     int32  `json:"rowVersion"`
}

func salesReturnToDTO(r salesdb.CreateSalesReturnRow) SalesReturnDTO {
	dto := SalesReturnDTO{
		ID:             r.ID.String(),
		OrganizationID: r.OrganizationID.String(),
		RmaNo:          r.RmaNo,
		CustomerID:     r.CustomerID.String(),
		ReturnType:     r.ReturnType,
		Reason:         r.Reason,
		TotalAmount:    platform.FormatNumeric(r.TotalAmount, 4),
		CurrencyCode:   r.CurrencyCode,
		Status:         r.Status,
		CreatedBy:      r.CreatedBy.String(),
		RowVersion:     r.RowVersion,
	}
	if r.SalesOrderID != nil {
		dto.SalesOrderID = r.SalesOrderID.String()
	}
	if r.TaxInvoiceNo != nil {
		dto.TaxInvoiceNo = *r.TaxInvoiceNo
	}
	return dto
}

func (r *SalesOrderRepository) CreateSalesReturn(ctx context.Context, scope []uuid.UUID, arg salesdb.CreateSalesReturnParams) (SalesReturnDTO, error) {
	var out SalesReturnDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		row, e := r.q.WithTx(tx).CreateSalesReturn(ctx, arg)
		if e != nil {
			return httpx.MapDBError(e, "sales return gagal dibuat")
		}
		out = salesReturnToDTO(row)
		return nil
	})
	return out, err
}

func (r *SalesOrderRepository) GetSalesReturn(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (SalesReturnDTO, error) {
	var out SalesReturnDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		row, e := r.q.WithTx(tx).GetSalesReturn(ctx, id)
		if e != nil {
			if errors.Is(e, pgx.ErrNoRows) {
				return httpx.NotFound("sales return tidak ditemukan")
			}
			return httpx.MapDBError(e, "")
		}
		out = salesReturnToDTO(salesdb.CreateSalesReturnRow(row))
		return nil
	})
	return out, err
}

func (r *SalesOrderRepository) ListSalesReturns(ctx context.Context, scope []uuid.UUID, status *string, limit, offset int32) ([]SalesReturnDTO, int64, error) {
	var items []SalesReturnDTO
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		rows, e := q.ListSalesReturns(ctx, salesdb.ListSalesReturnsParams{Limit: limit, Offset: offset, Status: status})
		if e != nil {
			return httpx.MapDBError(e, "")
		}
		total, e = q.CountSalesReturns(ctx, status)
		if e != nil {
			return httpx.MapDBError(e, "")
		}
		items = make([]SalesReturnDTO, 0, len(rows))
		for _, row := range rows {
			items = append(items, salesReturnToDTO(salesdb.CreateSalesReturnRow(row)))
		}
		return nil
	})
	return items, total, err
}

func (r *SalesOrderRepository) TransitionSalesReturn(ctx context.Context, scope []uuid.UUID, id uuid.UUID, fromStatus, toStatus string, actor uuid.UUID) (SalesReturnDTO, error) {
	var out SalesReturnDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		row, e := r.q.WithTx(tx).TransitionSalesReturnStatus(ctx, salesdb.TransitionSalesReturnStatusParams{
			ID:        id,
			Status:    fromStatus,
			Status_2:  toStatus,
			UpdatedBy: &actor,
		})
		if e != nil {
			if errors.Is(e, pgx.ErrNoRows) {
				return httpx.Conflict("INVALID_STATE", "sales return tidak ditemukan atau status tidak valid")
			}
			return httpx.MapDBError(e, "")
		}
		out = salesReturnToDTO(salesdb.CreateSalesReturnRow(row))
		return nil
	})
	return out, err
}
