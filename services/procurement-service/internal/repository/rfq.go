package repository

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/procurement-service/internal/procurementdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

// ErrRFQNotOpen indicates an RFQ is no longer Open for quoting or awarding.
var ErrRFQNotOpen = errors.New("rfq is not open")

// ErrNoQuotesForVendor indicates the selected vendor has no quotes on the RFQ.
var ErrNoQuotesForVendor = errors.New("no quotes found for vendor")

// RFQDetail bundles an RFQ header with its vendor quotes.
type RFQDetail struct {
	Header procurementdb.GetRFQRow
	Quotes []procurementdb.ListRFQQuotesRow
}

// AwardRFQResult returns the awarded RFQ state and newly created Draft PO ID/number.
type AwardRFQResult struct {
	RFQID      uuid.UUID
	Status     string
	RowVersion int32
	POID       uuid.UUID
	PoNo       string
	Total      pgtype.Numeric
}

// CreateRFQ inserts a new Open RFQ inside the caller's organization scope.
func (r *PurchaseOrderRepository) CreateRFQ(ctx context.Context, scope []uuid.UUID, arg procurementdb.CreateRFQParams) (procurementdb.CreateRFQRow, error) {
	var out procurementdb.CreateRFQRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateRFQ(ctx, arg)
		return e
	})
	return out, err
}

// ListRFQsWithCount lists RFQs (optionally filtered by status) and total row count.
func (r *PurchaseOrderRepository) ListRFQsWithCount(ctx context.Context, scope []uuid.UUID, arg procurementdb.ListRFQsParams) ([]procurementdb.ListRFQsRow, int64, error) {
	var rows []procurementdb.ListRFQsRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListRFQs(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountRFQs(ctx, arg.Status)
		return e
	})
	return rows, total, err
}

// GetRFQDetail returns an RFQ header together with all vendor quotes ordered by unit price.
func (r *PurchaseOrderRepository) GetRFQDetail(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (RFQDetail, error) {
	var out RFQDetail
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		h, e := q.GetRFQ(ctx, id)
		if e != nil {
			return e
		}
		quotes, e := q.ListRFQQuotes(ctx, id)
		if e != nil {
			return e
		}
		out = RFQDetail{Header: h, Quotes: quotes}
		return nil
	})
	return out, err
}

// AddRFQQuote records a vendor quotation on an Open RFQ.
func (r *PurchaseOrderRepository) AddRFQQuote(ctx context.Context, scope []uuid.UUID, arg procurementdb.CreateRFQQuoteParams) (procurementdb.CreateRFQQuoteRow, error) {
	var out procurementdb.CreateRFQQuoteRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		h, e := q.GetRFQ(ctx, arg.RfqID)
		if e != nil {
			return e
		}
		if h.Status != "Open" {
			return ErrRFQNotOpen
		}
		out, e = q.CreateRFQQuote(ctx, arg)
		return e
	})
	return out, err
}

// AwardRFQAndCreatePO marks winning quotes for a vendor and creates a Draft Purchase Order atomically.
func (r *PurchaseOrderRepository) AwardRFQAndCreatePO(
	ctx context.Context,
	scope []uuid.UUID,
	rfqID, vendorID, actor uuid.UUID,
	poNo, currencyCode string,
	orderDate pgtype.Date,
	quoteIDs []uuid.UUID,
) (AwardRFQResult, error) {
	var res AwardRFQResult
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		h, e := q.GetRFQ(ctx, rfqID)
		if e != nil {
			return e
		}
		if h.Status != "Open" {
			return ErrRFQNotOpen
		}
		allQuotes, e := q.ListRFQQuotes(ctx, rfqID)
		if e != nil {
			return e
		}
		filterSet := make(map[uuid.UUID]struct{}, len(quoteIDs))
		for _, qid := range quoteIDs {
			filterSet[qid] = struct{}{}
		}
		selected := make([]procurementdb.ListRFQQuotesRow, 0, len(allQuotes))
		for _, qt := range allQuotes {
			if qt.VendorID != vendorID {
				continue
			}
			if len(filterSet) > 0 {
				if _, ok := filterSet[qt.ID]; !ok {
					continue
				}
			}
			selected = append(selected, qt)
		}
		if len(selected) == 0 {
			return ErrNoQuotesForVendor
		}

		totalRat := new(big.Rat)
		for _, qt := range selected {
			qty := platform.NumericToRat(qt.QuotedQty)
			price := platform.NumericToRat(qt.QuotedUnitPrice)
			if qty != nil && price != nil {
				totalRat.Add(totalRat, new(big.Rat).Mul(qty, price))
			}
			if e := q.MarkRFQQuoteWinner(ctx, procurementdb.MarkRFQQuoteWinnerParams{
				ID:        qt.ID,
				UpdatedBy: &actor,
			}); e != nil {
				return e
			}
		}
		totalNum, e := platform.RatToNumeric(totalRat, 4)
		if e != nil {
			return e
		}
		if poNo == "" {
			poNo = fmt.Sprintf("PO-%s-%d", h.RfqNo, time.Now().UTC().Unix()%10000)
		}
		if currencyCode == "" {
			currencyCode = "IDR"
		}
		poRow, e := q.CreatePurchaseOrder(ctx, procurementdb.CreatePurchaseOrderParams{
			OrganizationID:        h.OrganizationID,
			PoNo:                  poNo,
			VendorID:              vendorID,
			PurchaseRequisitionID: h.PurchaseRequisitionID,
			OrderDate:             orderDate,
			CurrencyCode:          currencyCode,
			TotalAmount:           totalNum,
			CreatedBy:             actor,
		})
		if e != nil {
			return e
		}
		for idx, qt := range selected {
			if e := q.CreatePurchaseOrderLine(ctx, procurementdb.CreatePurchaseOrderLineParams{
				OrganizationID:  h.OrganizationID,
				PurchaseOrderID: poRow.ID,
				LineNo:          int32(idx + 1),
				ItemID:          qt.ItemID,
				OrderQty:        qt.QuotedQty,
				UnitPrice:       qt.QuotedUnitPrice,
				CreatedBy:       actor,
			}); e != nil {
				return e
			}
		}
		awarded, e := q.AwardRFQ(ctx, procurementdb.AwardRFQParams{
			ID:              h.ID,
			RowVersion:      h.RowVersion,
			AwardedVendorID: &vendorID,
			AwardedPoID:     &poRow.ID,
			UpdatedBy:       &actor,
		})
		if errors.Is(e, pgx.ErrNoRows) {
			return ErrRFQNotOpen
		}
		if e != nil {
			return e
		}
		res = AwardRFQResult{
			RFQID:      h.ID,
			Status:     awarded.Status,
			RowVersion: awarded.RowVersion,
			POID:       poRow.ID,
			PoNo:       poNo,
			Total:      totalNum,
		}
		return nil
	})
	return res, err
}
