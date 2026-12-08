package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/sales-service/internal/salesdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type SalesQuotationLineDTO struct {
	LineNo    int32  `json:"lineNo"`
	ItemID    string `json:"itemId"`
	OrderQty  string `json:"orderQty"`
	UnitPrice string `json:"unitPrice"`
}

type SalesQuotationDTO struct {
	ID             string                  `json:"id"`
	OrganizationID string                  `json:"organizationId"`
	QuotationNo    string                  `json:"quotationNo"`
	CustomerID     string                  `json:"customerId"`
	QuotationDate  string                  `json:"quotationDate"`
	ValidUntil     string                  `json:"validUntil,omitempty"`
	CurrencyCode   string                  `json:"currencyCode"`
	TotalAmount    string                  `json:"totalAmount"`
	Status         string                  `json:"status"`
	SalesOrderID   string                  `json:"salesOrderId,omitempty"`
	Lines          []SalesQuotationLineDTO `json:"lines"`
	RowVersion     int32                   `json:"rowVersion"`
}

type CreateQuotationLineInput struct {
	LineNo    int32
	ItemID    uuid.UUID
	OrderQty  pgtype.Numeric
	UnitPrice pgtype.Numeric
}

type CreateQuotationInput struct {
	OrganizationID uuid.UUID
	QuotationNo    string
	CustomerID     uuid.UUID
	QuotationDate  pgtype.Date
	ValidUntil     pgtype.Date
	CurrencyCode   string
	TotalAmount    pgtype.Numeric
	Lines          []CreateQuotationLineInput
	CreatedBy      uuid.UUID
}

func quotationToDTO(
	id, orgID uuid.UUID,
	qNo string,
	customerID uuid.UUID,
	qDate, validUntil pgtype.Date,
	currencyCode string,
	totalAmount pgtype.Numeric,
	status string,
	salesOrderID *uuid.UUID,
	rowVer int32,
	lines []salesdb.ListSalesQuotationLinesRow,
) SalesQuotationDTO {
	outLines := make([]SalesQuotationLineDTO, 0, len(lines))
	for _, l := range lines {
		outLines = append(outLines, SalesQuotationLineDTO{
			LineNo:    l.LineNo,
			ItemID:    l.ItemID.String(),
			OrderQty:  platform.FormatNumeric(l.OrderQty, 4),
			UnitPrice: platform.FormatNumeric(l.UnitPrice, 4),
		})
	}
	soIDStr := ""
	if salesOrderID != nil {
		soIDStr = salesOrderID.String()
	}
	validStr := ""
	if validUntil.Valid {
		validStr = platform.FormatDate(validUntil)
	}
	return SalesQuotationDTO{
		ID:             id.String(),
		OrganizationID: orgID.String(),
		QuotationNo:    qNo,
		CustomerID:     customerID.String(),
		QuotationDate:  platform.FormatDate(qDate),
		ValidUntil:     validStr,
		CurrencyCode:   currencyCode,
		TotalAmount:    platform.FormatNumeric(totalAmount, 4),
		Status:         status,
		SalesOrderID:   soIDStr,
		Lines:          outLines,
		RowVersion:     rowVer,
	}
}

func (r *SalesOrderRepository) CreateQuotation(ctx context.Context, scope []uuid.UUID, in CreateQuotationInput) (SalesQuotationDTO, error) {
	var out SalesQuotationDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		hdr, err := qt.CreateSalesQuotation(ctx, salesdb.CreateSalesQuotationParams{
			OrganizationID: in.OrganizationID,
			QuotationNo:    in.QuotationNo,
			CustomerID:     in.CustomerID,
			QuotationDate:  in.QuotationDate,
			ValidUntil:     in.ValidUntil,
			CurrencyCode:   in.CurrencyCode,
			TotalAmount:    in.TotalAmount,
			CreatedBy:      in.CreatedBy,
		})
		if err != nil {
			return httpx.MapDBError(err, "quotationNo sudah digunakan")
		}
		for _, l := range in.Lines {
			if err := qt.CreateSalesQuotationLine(ctx, salesdb.CreateSalesQuotationLineParams{
				OrganizationID: in.OrganizationID,
				QuotationID:    hdr.ID,
				LineNo:         l.LineNo,
				ItemID:         l.ItemID,
				OrderQty:       l.OrderQty,
				UnitPrice:      l.UnitPrice,
				CreatedBy:      in.CreatedBy,
			}); err != nil {
				return httpx.MapDBError(err, "duplikat lineNo pada quotation")
			}
		}
		lines, err := qt.ListSalesQuotationLines(ctx, hdr.ID)
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		out = quotationToDTO(
			hdr.ID, hdr.OrganizationID, hdr.QuotationNo, hdr.CustomerID,
			hdr.QuotationDate, hdr.ValidUntil, hdr.CurrencyCode, hdr.TotalAmount,
			hdr.Status, hdr.SalesOrderID, hdr.RowVersion, lines,
		)
		return nil
	})
	return out, err
}

func (r *SalesOrderRepository) ListQuotationsWithCount(ctx context.Context, scope []uuid.UUID, status *string, limit, offset int32) ([]SalesQuotationDTO, int64, error) {
	var out []SalesQuotationDTO
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		var err error
		total, err = qt.CountSalesQuotations(ctx, status)
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		rows, err := qt.ListSalesQuotations(ctx, salesdb.ListSalesQuotationsParams{
			Limit:  limit,
			Offset: offset,
			Status: status,
		})
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		out = make([]SalesQuotationDTO, 0, len(rows))
		for _, hdr := range rows {
			lines, err := qt.ListSalesQuotationLines(ctx, hdr.ID)
			if err != nil {
				return httpx.MapDBError(err, "")
			}
			out = append(out, quotationToDTO(
				hdr.ID, hdr.OrganizationID, hdr.QuotationNo, hdr.CustomerID,
				hdr.QuotationDate, hdr.ValidUntil, hdr.CurrencyCode, hdr.TotalAmount,
				hdr.Status, hdr.SalesOrderID, hdr.RowVersion, lines,
			))
		}
		return nil
	})
	return out, total, err
}

func (r *SalesOrderRepository) ConvertQuotationToOrder(
	ctx context.Context,
	scope []uuid.UUID,
	quotationID uuid.UUID,
	soNo string,
	orderDate pgtype.Date,
	actor, corrID uuid.UUID,
) (SalesQuotationDTO, SalesOrderDetail, error) {
	var qOut SalesQuotationDTO
	var soOut SalesOrderDetail

	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		q, err := qt.GetSalesQuotationForUpdate(ctx, quotationID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.NotFound("sales quotation tidak ditemukan")
			}
			return httpx.MapDBError(err, "")
		}
		if q.Status == "Converted" {
			return httpx.Conflict("ALREADY_CONVERTED", "sales quotation sudah dikonversi menjadi sales order")
		}
		qLines, err := qt.ListSalesQuotationLines(ctx, q.ID)
		if err != nil {
			return httpx.MapDBError(err, "")
		}

		finalSoNo := soNo
		if finalSoNo == "" {
			finalSoNo = "SO-" + q.QuotationNo
		}
		qRef := q.ID
		soRow, err := qt.CreateSalesOrder(ctx, salesdb.CreateSalesOrderParams{
			OrganizationID: q.OrganizationID,
			SoNo:           finalSoNo,
			CustomerID:     q.CustomerID,
			OrderDate:      orderDate,
			CurrencyCode:   q.CurrencyCode,
			TotalAmount:    q.TotalAmount,
			QuotationID:    &qRef,
			CorrelationID:  corrID,
			CreatedBy:      actor,
		})
		if err != nil {
			return httpx.MapDBError(err, "soNo sudah digunakan")
		}
		for _, ql := range qLines {
			netAmt := computeDefaultNetAmount(CreateSOLineInput{OrderQty: ql.OrderQty, UnitPrice: ql.UnitPrice})
			zeroAmt := defaultZeroNumeric(pgtype.Numeric{})
			if err := qt.CreateSalesOrderLine(ctx, salesdb.CreateSalesOrderLineParams{
				OrganizationID: q.OrganizationID,
				SalesOrderID:   soRow.ID,
				LineNo:         ql.LineNo,
				ItemID:         ql.ItemID,
				OrderQty:       ql.OrderQty,
				UnitPrice:      ql.UnitPrice,
				DiscountAmount: zeroAmt,
				TaxAmount:      zeroAmt,
				NetAmount:      netAmt,
				CreatedBy:      actor,
			}); err != nil {
				return httpx.MapDBError(err, "duplikat lineNo pada sales order")
			}
		}

		updatedQ, err := qt.MarkSalesQuotationConverted(ctx, salesdb.MarkSalesQuotationConvertedParams{
			ID:           q.ID,
			SalesOrderID: &soRow.ID,
			UpdatedBy:    &actor,
		})
		if err != nil {
			return httpx.MapDBError(err, "")
		}

		hdr, err := qt.GetSalesOrder(ctx, soRow.ID)
		if err != nil {
			return httpx.MapDBError(err, "")
		}
		soLines, err := qt.ListSalesOrderLines(ctx, soRow.ID)
		if err != nil {
			return httpx.MapDBError(err, "")
		}

		soOut = SalesOrderDetail{Header: hdr, Lines: soLines}
		qOut = quotationToDTO(
			updatedQ.ID, updatedQ.OrganizationID, updatedQ.QuotationNo, updatedQ.CustomerID,
			updatedQ.QuotationDate, updatedQ.ValidUntil, updatedQ.CurrencyCode, updatedQ.TotalAmount,
			updatedQ.Status, updatedQ.SalesOrderID, updatedQ.RowVersion, qLines,
		)
		return nil
	})

	return qOut, soOut, err
}
