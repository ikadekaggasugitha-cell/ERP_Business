package repository

import (
	"context"
	"encoding/json"
	"errors"
	"math/big"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/procurement-service/internal/procurementdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

var (
	ErrERSAlreadySettled    = errors.New("purchase order sudah di-ERS")
	ErrERSNothingReceived   = errors.New("belum ada kuantitas diterima untuk ERS")
	ErrSubcontractOverIssue = errors.New("kuantitas issue melebihi kebutuhan komponen")
	ErrPOLineNotFound       = errors.New("po line tidak ditemukan pada purchase order")
	ErrZeroAllocationBasis  = errors.New("basis alokasi landed cost bernilai nol")
)

// LandedCostAllocation is the per-PO-line share of planned delivery costs.
type LandedCostAllocation struct {
	LineID uuid.UUID
	LineNo int32
	Amount *big.Rat
	Basis  *big.Rat
	Share  *big.Rat
}

// AllocateLandedCosts distributes each planned delivery cost across PO lines using
// *big.Rat. ByValue weights by order_qty * unit_price, ByQuantity by order_qty.
func AllocateLandedCosts(lines []procurementdb.ListPurchaseOrderLinesRow, costs []procurementdb.ListPlannedDeliveryCostsRow) ([]LandedCostAllocation, *big.Rat, error) {
	type basisTotals struct {
		value    *big.Rat
		quantity *big.Rat
	}
	totals := basisTotals{value: new(big.Rat), quantity: new(big.Rat)}
	type lineBasis struct {
		value    *big.Rat
		quantity *big.Rat
	}
	bases := make([]lineBasis, len(lines))
	for i, l := range lines {
		qty := platform.NumericToRat(l.OrderQty)
		price := platform.NumericToRat(l.UnitPrice)
		if qty == nil {
			qty = new(big.Rat)
		}
		if price == nil {
			price = new(big.Rat)
		}
		val := new(big.Rat).Mul(qty, price)
		bases[i] = lineBasis{value: val, quantity: qty}
		totals.value.Add(totals.value, val)
		totals.quantity.Add(totals.quantity, qty)
	}

	out := make([]LandedCostAllocation, len(lines))
	for i, l := range lines {
		out[i] = LandedCostAllocation{
			LineID: l.ID,
			LineNo: l.LineNo,
			Amount: new(big.Rat),
			Basis:  new(big.Rat),
			Share:  new(big.Rat),
		}
	}
	totalCost := new(big.Rat)
	for _, c := range costs {
		amt := platform.NumericToRat(c.Amount)
		if amt == nil {
			continue
		}
		totalCost.Add(totalCost, amt)
		var total *big.Rat
		switch c.AllocationMethod {
		case "ByQuantity":
			total = totals.quantity
		default:
			total = totals.value
		}
		if total.Sign() == 0 {
			if amt.Sign() == 0 {
				continue
			}
			return nil, nil, ErrZeroAllocationBasis
		}
		for i := range lines {
			var basis *big.Rat
			if c.AllocationMethod == "ByQuantity" {
				basis = bases[i].quantity
			} else {
				basis = bases[i].value
			}
			share := new(big.Rat).Quo(basis, total)
			alloc := new(big.Rat).Mul(amt, share)
			out[i].Amount.Add(out[i].Amount, alloc)
			out[i].Basis.Add(out[i].Basis, basis)
			out[i].Share.Add(out[i].Share, share)
		}
	}
	return out, totalCost, nil
}

func (r *PurchaseOrderRepository) CreatePIRAndEmit(ctx context.Context, scope []uuid.UUID, arg procurementdb.CreatePurchasingInfoRecordParams, ev procurementdb.InsertOutboxParams) (procurementdb.CreatePurchasingInfoRecordRow, error) {
	var created procurementdb.CreatePurchasingInfoRecordRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if created, e = q.CreatePurchasingInfoRecord(ctx, arg); e != nil {
			return e
		}
		ev.AggregateID = created.ID
		return q.InsertOutbox(ctx, ev)
	})
	return created, err
}

func (r *PurchaseOrderRepository) GetPIR(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (procurementdb.GetPurchasingInfoRecordRow, error) {
	var out procurementdb.GetPurchasingInfoRecordRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetPurchasingInfoRecord(ctx, id)
		return e
	})
	return out, err
}

func (r *PurchaseOrderRepository) ListPIRsWithCount(ctx context.Context, scope []uuid.UUID, arg procurementdb.ListPurchasingInfoRecordsParams) ([]procurementdb.ListPurchasingInfoRecordsRow, int64, error) {
	var rows []procurementdb.ListPurchasingInfoRecordsRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListPurchasingInfoRecords(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountPurchasingInfoRecords(ctx, procurementdb.CountPurchasingInfoRecordsParams{VendorID: arg.VendorID, ItemID: arg.ItemID})
		return e
	})
	return rows, total, err
}

func (r *PurchaseOrderRepository) DeletePIRAndEmit(ctx context.Context, scope []uuid.UUID, arg procurementdb.DeletePurchasingInfoRecordParams, ev procurementdb.InsertOutboxParams) (int64, error) {
	var n int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if n, e = q.DeletePurchasingInfoRecord(ctx, arg); e != nil || n == 0 {
			return e
		}
		ev.AggregateID = arg.ID
		return q.InsertOutbox(ctx, ev)
	})
	return n, err
}

func (r *PurchaseOrderRepository) CreatePlannedDeliveryCostAndEmit(ctx context.Context, scope []uuid.UUID, arg procurementdb.CreatePlannedDeliveryCostParams, ev procurementdb.InsertOutboxParams) (procurementdb.CreatePlannedDeliveryCostRow, error) {
	var created procurementdb.CreatePlannedDeliveryCostRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if _, e := q.GetPurchaseOrder(ctx, arg.PurchaseOrderID); e != nil {
			return e
		}
		var e error
		if created, e = q.CreatePlannedDeliveryCost(ctx, arg); e != nil {
			return e
		}
		ev.AggregateID = created.ID
		return q.InsertOutbox(ctx, ev)
	})
	return created, err
}

func (r *PurchaseOrderRepository) GetPlannedDeliveryCost(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (procurementdb.GetPlannedDeliveryCostRow, error) {
	var out procurementdb.GetPlannedDeliveryCostRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetPlannedDeliveryCost(ctx, id)
		return e
	})
	return out, err
}

func (r *PurchaseOrderRepository) ListPlannedDeliveryCosts(ctx context.Context, scope []uuid.UUID, poID uuid.UUID) ([]procurementdb.ListPlannedDeliveryCostsRow, error) {
	var rows []procurementdb.ListPlannedDeliveryCostsRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if _, e := q.GetPurchaseOrder(ctx, poID); e != nil {
			return e
		}
		var e error
		rows, e = q.ListPlannedDeliveryCosts(ctx, poID)
		return e
	})
	return rows, err
}

func (r *PurchaseOrderRepository) DeletePlannedDeliveryCostAndEmit(ctx context.Context, scope []uuid.UUID, arg procurementdb.DeletePlannedDeliveryCostParams, ev procurementdb.InsertOutboxParams) (int64, error) {
	var n int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if n, e = q.DeletePlannedDeliveryCost(ctx, arg); e != nil || n == 0 {
			return e
		}
		ev.AggregateID = arg.ID
		return q.InsertOutbox(ctx, ev)
	})
	return n, err
}

func (r *PurchaseOrderRepository) CreateSubcontractComponentAndEmit(ctx context.Context, scope []uuid.UUID, arg procurementdb.CreateSubcontractComponentParams, ev procurementdb.InsertOutboxParams) (procurementdb.CreateSubcontractComponentRow, error) {
	var created procurementdb.CreateSubcontractComponentRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if _, e := q.GetPurchaseOrder(ctx, arg.PurchaseOrderID); e != nil {
			return e
		}
		lines, e := q.ListPurchaseOrderLines(ctx, arg.PurchaseOrderID)
		if e != nil {
			return e
		}
		found := false
		for _, l := range lines {
			if l.ID == arg.PoLineID {
				found = true
				break
			}
		}
		if !found {
			return ErrPOLineNotFound
		}
		if created, e = q.CreateSubcontractComponent(ctx, arg); e != nil {
			return e
		}
		ev.AggregateID = created.ID
		return q.InsertOutbox(ctx, ev)
	})
	return created, err
}

func (r *PurchaseOrderRepository) GetSubcontractComponent(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (procurementdb.GetSubcontractComponentRow, error) {
	var out procurementdb.GetSubcontractComponentRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetSubcontractComponent(ctx, id)
		return e
	})
	return out, err
}

func (r *PurchaseOrderRepository) ListSubcontractComponents(ctx context.Context, scope []uuid.UUID, poID uuid.UUID) ([]procurementdb.ListSubcontractComponentsRow, error) {
	var rows []procurementdb.ListSubcontractComponentsRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if _, e := q.GetPurchaseOrder(ctx, poID); e != nil {
			return e
		}
		var e error
		rows, e = q.ListSubcontractComponents(ctx, poID)
		return e
	})
	return rows, err
}

func (r *PurchaseOrderRepository) IssueSubcontractComponentAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, qty pgtype.Numeric, actor uuid.UUID, ev procurementdb.InsertOutboxParams) (procurementdb.UpdateSubcontractComponentIssuedRow, error) {
	var out procurementdb.UpdateSubcontractComponentIssuedRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		cur, e := q.GetSubcontractComponent(ctx, id)
		if e != nil {
			return e
		}
		issued := platform.NumericToRat(cur.IssuedQty)
		required := platform.NumericToRat(cur.RequiredQty)
		delta := platform.NumericToRat(qty)
		if issued == nil || required == nil || delta == nil || delta.Sign() <= 0 {
			return ErrSubcontractOverIssue
		}
		next := new(big.Rat).Add(issued, delta)
		if next.Cmp(required) > 0 {
			return ErrSubcontractOverIssue
		}
		nextNum, e := platform.RatToNumeric(next, 4)
		if e != nil {
			return e
		}
		out, e = q.UpdateSubcontractComponentIssued(ctx, procurementdb.UpdateSubcontractComponentIssuedParams{
			ID:         cur.ID,
			RowVersion: cur.RowVersion,
			IssuedQty:  nextNum,
			UpdatedBy:  &actor,
		})
		if e != nil {
			return e
		}
		if ev.Payload == nil {
			ev.Payload, _ = json.Marshal(map[string]any{
				"id": id.String(), "componentItemId": cur.ComponentItemID.String(),
				"issuedQty": platform.FormatNumeric(nextNum, 4), "requiredQty": platform.FormatNumeric(cur.RequiredQty, 4),
			})
		}
		ev.AggregateID = id
		return q.InsertOutbox(ctx, ev)
	})
	return out, err
}

func (r *PurchaseOrderRepository) SettleERSAndEmit(ctx context.Context, scope []uuid.UUID, poID uuid.UUID, documentNo string, actor uuid.UUID, ev procurementdb.InsertOutboxParams) (procurementdb.CreateERSSettlementRow, error) {
	var created procurementdb.CreateERSSettlementRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		po, e := q.GetPurchaseOrder(ctx, poID)
		if e != nil {
			return e
		}
		if _, e = q.GetERSSettlementByPO(ctx, poID); e == nil {
			return ErrERSAlreadySettled
		} else if !errors.Is(e, pgx.ErrNoRows) {
			return e
		}
		lines, e := q.ListPurchaseOrderLines(ctx, poID)
		if e != nil {
			return e
		}
		base := new(big.Rat)
		for _, l := range lines {
			rq := platform.NumericToRat(l.ReceivedQty)
			up := platform.NumericToRat(l.UnitPrice)
			if rq == nil || up == nil || rq.Sign() <= 0 {
				continue
			}
			base.Add(base, new(big.Rat).Mul(rq, up))
		}
		if base.Sign() <= 0 {
			return ErrERSNothingReceived
		}
		costs, e := q.ListPlannedDeliveryCosts(ctx, poID)
		if e != nil {
			return e
		}
		delivery := new(big.Rat)
		for _, c := range costs {
			if amt := platform.NumericToRat(c.Amount); amt != nil {
				delivery.Add(delivery, amt)
			}
		}
		total := new(big.Rat).Add(base, delivery)
		baseNum, e := platform.RatToNumeric(base, 4)
		if e != nil {
			return e
		}
		deliveryNum, e := platform.RatToNumeric(delivery, 4)
		if e != nil {
			return e
		}
		totalNum, e := platform.RatToNumeric(total, 4)
		if e != nil {
			return e
		}
		created, e = q.CreateERSSettlement(ctx, procurementdb.CreateERSSettlementParams{
			OrganizationID:     scope[0],
			PurchaseOrderID:    poID,
			DocumentNo:         documentNo,
			BaseAmount:         baseNum,
			DeliveryCostAmount: deliveryNum,
			TotalAmount:        totalNum,
			CurrencyCode:       po.CurrencyCode,
			CreatedBy:          actor,
		})
		if e != nil {
			return e
		}
		ev.Payload, _ = json.Marshal(map[string]any{
			"id": created.ID.String(), "purchaseOrderId": poID.String(), "documentNo": documentNo,
			"baseAmount":         platform.FormatNumeric(baseNum, 4),
			"deliveryCostAmount": platform.FormatNumeric(deliveryNum, 4),
			"totalAmount":        platform.FormatNumeric(totalNum, 4),
			"currencyCode":       po.CurrencyCode,
		})
		ev.AggregateID = created.ID
		return q.InsertOutbox(ctx, ev)
	})
	return created, err
}

func (r *PurchaseOrderRepository) GetERSSettlement(ctx context.Context, scope []uuid.UUID, poID uuid.UUID) (procurementdb.GetERSSettlementByPORow, error) {
	var out procurementdb.GetERSSettlementByPORow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetERSSettlementByPO(ctx, poID)
		return e
	})
	return out, err
}
