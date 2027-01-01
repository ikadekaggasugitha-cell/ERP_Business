package httpapi

import (
	"context"
	"encoding/json"
	"math/big"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/procurement-service/internal/procurementdb"
	"github.com/sinergiinvestasiproperti/erp/services/procurement-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (f *fakePOStore) CreatePIRAndEmit(_ context.Context, _ []uuid.UUID, arg procurementdb.CreatePurchasingInfoRecordParams, ev procurementdb.InsertOutboxParams) (procurementdb.CreatePurchasingInfoRecordRow, error) {
	if f.pirs == nil {
		f.pirs = make(map[uuid.UUID]procurementdb.GetPurchasingInfoRecordRow)
	}
	id := uuid.New()
	f.pirs[id] = procurementdb.GetPurchasingInfoRecordRow{
		ID: id, OrganizationID: arg.OrganizationID, InfoRecordNo: arg.InfoRecordNo,
		VendorID: arg.VendorID, ItemID: arg.ItemID, UnitPrice: arg.UnitPrice,
		CurrencyCode: arg.CurrencyCode, MinOrderQty: arg.MinOrderQty, LeadTimeDays: arg.LeadTimeDays,
		ValidFrom: arg.ValidFrom, ValidTo: arg.ValidTo, IsActive: arg.IsActive, RowVersion: 1,
	}
	f.outbox = append(f.outbox, ev)
	return procurementdb.CreatePurchasingInfoRecordRow{ID: id, RowVersion: 1}, nil
}

func (f *fakePOStore) GetPIR(_ context.Context, _ []uuid.UUID, id uuid.UUID) (procurementdb.GetPurchasingInfoRecordRow, error) {
	r, ok := f.pirs[id]
	if !ok {
		return procurementdb.GetPurchasingInfoRecordRow{}, pgx.ErrNoRows
	}
	return r, nil
}

func (f *fakePOStore) ListPIRsWithCount(_ context.Context, _ []uuid.UUID, arg procurementdb.ListPurchasingInfoRecordsParams) ([]procurementdb.ListPurchasingInfoRecordsRow, int64, error) {
	out := make([]procurementdb.ListPurchasingInfoRecordsRow, 0)
	for _, r := range f.pirs {
		if arg.VendorID != nil && r.VendorID != *arg.VendorID {
			continue
		}
		if arg.ItemID != nil && r.ItemID != *arg.ItemID {
			continue
		}
		out = append(out, procurementdb.ListPurchasingInfoRecordsRow(r))
	}
	return out, int64(len(out)), nil
}

func (f *fakePOStore) DeletePIRAndEmit(_ context.Context, _ []uuid.UUID, arg procurementdb.DeletePurchasingInfoRecordParams, ev procurementdb.InsertOutboxParams) (int64, error) {
	r, ok := f.pirs[arg.ID]
	if !ok || r.RowVersion != arg.RowVersion {
		return 0, nil
	}
	delete(f.pirs, arg.ID)
	f.outbox = append(f.outbox, ev)
	return 1, nil
}

func (f *fakePOStore) CreatePlannedDeliveryCostAndEmit(_ context.Context, _ []uuid.UUID, arg procurementdb.CreatePlannedDeliveryCostParams, ev procurementdb.InsertOutboxParams) (procurementdb.CreatePlannedDeliveryCostRow, error) {
	if _, ok := f.pos[arg.PurchaseOrderID]; !ok {
		return procurementdb.CreatePlannedDeliveryCostRow{}, pgx.ErrNoRows
	}
	if f.costs == nil {
		f.costs = make(map[uuid.UUID]procurementdb.GetPlannedDeliveryCostRow)
	}
	id := uuid.New()
	f.costs[id] = procurementdb.GetPlannedDeliveryCostRow{
		ID: id, OrganizationID: arg.OrganizationID, PurchaseOrderID: arg.PurchaseOrderID,
		CostType: arg.CostType, Description: arg.Description, Amount: arg.Amount,
		AllocationMethod: arg.AllocationMethod, CurrencyCode: arg.CurrencyCode, RowVersion: 1,
	}
	f.outbox = append(f.outbox, ev)
	return procurementdb.CreatePlannedDeliveryCostRow{ID: id, RowVersion: 1}, nil
}

func (f *fakePOStore) GetPlannedDeliveryCost(_ context.Context, _ []uuid.UUID, id uuid.UUID) (procurementdb.GetPlannedDeliveryCostRow, error) {
	r, ok := f.costs[id]
	if !ok {
		return procurementdb.GetPlannedDeliveryCostRow{}, pgx.ErrNoRows
	}
	return r, nil
}

func (f *fakePOStore) ListPlannedDeliveryCosts(_ context.Context, _ []uuid.UUID, poID uuid.UUID) ([]procurementdb.ListPlannedDeliveryCostsRow, error) {
	if _, ok := f.pos[poID]; !ok {
		return nil, pgx.ErrNoRows
	}
	out := make([]procurementdb.ListPlannedDeliveryCostsRow, 0)
	for _, c := range f.costs {
		if c.PurchaseOrderID != poID {
			continue
		}
		out = append(out, procurementdb.ListPlannedDeliveryCostsRow(c))
	}
	return out, nil
}

func (f *fakePOStore) DeletePlannedDeliveryCostAndEmit(_ context.Context, _ []uuid.UUID, arg procurementdb.DeletePlannedDeliveryCostParams, ev procurementdb.InsertOutboxParams) (int64, error) {
	r, ok := f.costs[arg.ID]
	if !ok || r.RowVersion != arg.RowVersion {
		return 0, nil
	}
	delete(f.costs, arg.ID)
	f.outbox = append(f.outbox, ev)
	return 1, nil
}

func (f *fakePOStore) CreateSubcontractComponentAndEmit(_ context.Context, _ []uuid.UUID, arg procurementdb.CreateSubcontractComponentParams, ev procurementdb.InsertOutboxParams) (procurementdb.CreateSubcontractComponentRow, error) {
	if _, ok := f.pos[arg.PurchaseOrderID]; !ok {
		return procurementdb.CreateSubcontractComponentRow{}, pgx.ErrNoRows
	}
	found := false
	for _, l := range f.poLines[arg.PurchaseOrderID] {
		if l.ID == arg.PoLineID {
			found = true
			break
		}
	}
	if !found {
		return procurementdb.CreateSubcontractComponentRow{}, pgx.ErrNoRows
	}
	if f.subs == nil {
		f.subs = make(map[uuid.UUID]procurementdb.GetSubcontractComponentRow)
	}
	id := uuid.New()
	zero, _ := platform.ParseNumeric("0")
	f.subs[id] = procurementdb.GetSubcontractComponentRow{
		ID: id, OrganizationID: arg.OrganizationID, PurchaseOrderID: arg.PurchaseOrderID,
		PoLineID: arg.PoLineID, ComponentItemID: arg.ComponentItemID,
		RequiredQty: arg.RequiredQty, IssuedQty: zero, RowVersion: 1,
	}
	f.outbox = append(f.outbox, ev)
	return procurementdb.CreateSubcontractComponentRow{ID: id, RowVersion: 1}, nil
}

func (f *fakePOStore) GetSubcontractComponent(_ context.Context, _ []uuid.UUID, id uuid.UUID) (procurementdb.GetSubcontractComponentRow, error) {
	r, ok := f.subs[id]
	if !ok {
		return procurementdb.GetSubcontractComponentRow{}, pgx.ErrNoRows
	}
	return r, nil
}

func (f *fakePOStore) ListSubcontractComponents(_ context.Context, _ []uuid.UUID, poID uuid.UUID) ([]procurementdb.ListSubcontractComponentsRow, error) {
	if _, ok := f.pos[poID]; !ok {
		return nil, pgx.ErrNoRows
	}
	out := make([]procurementdb.ListSubcontractComponentsRow, 0)
	for _, s := range f.subs {
		if s.PurchaseOrderID != poID {
			continue
		}
		out = append(out, procurementdb.ListSubcontractComponentsRow(s))
	}
	return out, nil
}

func (f *fakePOStore) IssueSubcontractComponentAndEmit(_ context.Context, _ []uuid.UUID, id uuid.UUID, qty pgtype.Numeric, _ uuid.UUID, ev procurementdb.InsertOutboxParams) (procurementdb.UpdateSubcontractComponentIssuedRow, error) {
	cur, ok := f.subs[id]
	if !ok {
		return procurementdb.UpdateSubcontractComponentIssuedRow{}, pgx.ErrNoRows
	}
	issued := platform.NumericToRat(cur.IssuedQty)
	required := platform.NumericToRat(cur.RequiredQty)
	delta := platform.NumericToRat(qty)
	next := new(big.Rat).Add(issued, delta)
	if next.Cmp(required) > 0 {
		return procurementdb.UpdateSubcontractComponentIssuedRow{}, repository.ErrSubcontractOverIssue
	}
	nextNum, _ := platform.RatToNumeric(next, 4)
	cur.IssuedQty = nextNum
	cur.RowVersion++
	f.subs[id] = cur
	f.outbox = append(f.outbox, ev)
	return procurementdb.UpdateSubcontractComponentIssuedRow{IssuedQty: nextNum, RowVersion: cur.RowVersion}, nil
}

func (f *fakePOStore) SettleERSAndEmit(_ context.Context, _ []uuid.UUID, poID uuid.UUID, documentNo string, _ uuid.UUID, ev procurementdb.InsertOutboxParams) (procurementdb.CreateERSSettlementRow, error) {
	po, ok := f.pos[poID]
	if !ok {
		return procurementdb.CreateERSSettlementRow{}, pgx.ErrNoRows
	}
	if _, exists := f.ersByPO[poID]; exists {
		return procurementdb.CreateERSSettlementRow{}, repository.ErrERSAlreadySettled
	}
	base := new(big.Rat)
	for _, l := range f.poLines[poID] {
		rq := platform.NumericToRat(l.ReceivedQty)
		up := platform.NumericToRat(l.UnitPrice)
		base.Add(base, new(big.Rat).Mul(rq, up))
	}
	if base.Sign() <= 0 {
		return procurementdb.CreateERSSettlementRow{}, repository.ErrERSNothingReceived
	}
	delivery := new(big.Rat)
	for _, c := range f.costs {
		if c.PurchaseOrderID == poID {
			delivery.Add(delivery, platform.NumericToRat(c.Amount))
		}
	}
	total := new(big.Rat).Add(base, delivery)
	baseNum, _ := platform.RatToNumeric(base, 4)
	delLevel, _ := platform.RatToNumeric(delivery, 4)
	totalNum, _ := platform.RatToNumeric(total, 4)
	if f.ersByPO == nil {
		f.ersByPO = make(map[uuid.UUID]procurementdb.GetERSSettlementByPORow)
	}
	id := uuid.New()
	f.ersByPO[poID] = procurementdb.GetERSSettlementByPORow{
		ID: id, OrganizationID: po.OrganizationID, PurchaseOrderID: poID,
		DocumentNo: documentNo, BaseAmount: baseNum, DeliveryCostAmount: delLevel,
		TotalAmount: totalNum, CurrencyCode: po.CurrencyCode,
	}
	f.outbox = append(f.outbox, ev)
	return procurementdb.CreateERSSettlementRow{
		ID: id, DocumentNo: documentNo, BaseAmount: baseNum,
		DeliveryCostAmount: delLevel, TotalAmount: totalNum, CurrencyCode: po.CurrencyCode,
	}, nil
}

func (f *fakePOStore) GetERSSettlement(_ context.Context, _ []uuid.UUID, poID uuid.UUID) (procurementdb.GetERSSettlementByPORow, error) {
	r, ok := f.ersByPO[poID]
	if !ok {
		return procurementdb.GetERSSettlementByPORow{}, pgx.ErrNoRows
	}
	return r, nil
}

func TestProcurementPIRLandedCostSubcontractERS(t *testing.T) {
	store := newFakePOStore()
	mux := http.NewServeMux()
	NewServer(store).Register(mux)
	h := httpx.Middleware(mux)

	orgID := uuid.NewString()
	userID := uuid.NewString()
	vendorID := uuid.NewString()
	itemID := uuid.NewString()
	compItemID := uuid.NewString()
	rw := "procurement:read,procurement:write"
	ro := "procurement:read"

	// PIR validation and lifecycle
	if rr := doPOReq(t, h, http.MethodPost, "/purchasing-info-records", orgID, userID, ro, nil,
		map[string]any{"infoRecordNo": "PIR-1", "vendorId": vendorID, "itemId": itemID, "validFrom": "2026-01-01"}); rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without procurement:write, got %d", rr.Code)
	}
	if rr := doPOReq(t, h, http.MethodPost, "/purchasing-info-records", orgID, userID, rw, map[string]string{"Idempotency-Key": "pir-bad"},
		map[string]any{"infoRecordNo": "PIR-1", "vendorId": vendorID, "itemId": itemID, "unitPrice": "-5", "validFrom": "2026-01-01"}); rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 negative unitPrice, got %d", rr.Code)
	}
	rrPIR := doPOReq(t, h, http.MethodPost, "/purchasing-info-records", orgID, userID, rw, map[string]string{"Idempotency-Key": "pir-1"},
		map[string]any{
			"infoRecordNo": "PIR-1", "vendorId": vendorID, "itemId": itemID,
			"unitPrice": "1250.5", "minOrderQty": "10", "leadTimeDays": 7, "validFrom": "2026-01-01", "validTo": "2026-12-31",
		})
	if rrPIR.Code != http.StatusCreated {
		t.Fatalf("create PIR expected 201, got %d body=%s", rrPIR.Code, rrPIR.Body.String())
	}
	var pirBody map[string]any
	_ = json.Unmarshal(rrPIR.Body.Bytes(), &pirBody)
	pirID := pirBody["id"].(string)
	if rr := doPOReq(t, h, http.MethodGet, "/purchasing-info-records/"+pirID, orgID, userID, ro, nil, nil); rr.Code != http.StatusOK {
		t.Fatalf("get PIR expected 200, got %d", rr.Code)
	}
	if rr := doPOReq(t, h, http.MethodGet, "/purchasing-info-records?vendorId="+vendorID, orgID, userID, ro, nil, nil); rr.Code != http.StatusOK {
		t.Fatalf("list PIR expected 200, got %d", rr.Code)
	}
	if rr := doPOReq(t, h, http.MethodDelete, "/purchasing-info-records/"+pirID, orgID, userID, rw, nil, nil); rr.Code != http.StatusPreconditionRequired {
		t.Fatalf("delete PIR without If-Match expected 428, got %d", rr.Code)
	}
	if rr := doPOReq(t, h, http.MethodDelete, "/purchasing-info-records/"+pirID, orgID, userID, rw, map[string]string{"If-Match": "1"}, nil); rr.Code != http.StatusNoContent {
		t.Fatalf("delete PIR expected 204, got %d body=%s", rr.Code, rr.Body.String())
	}

	// Create PO with 2 lines: 10 x 100 and 5 x 200 -> total value 2000
	rrPO := doPOReq(t, h, http.MethodPost, "/purchase-orders", orgID, userID, rw, map[string]string{"Idempotency-Key": "po-w8"},
		map[string]any{
			"poNo": "PO-W8-1", "vendorId": vendorID, "orderDate": "2026-01-10", "currencyCode": "IDR", "totalAmount": "2000.0000",
			"lines": []map[string]any{
				{"lineNo": 1, "itemId": itemID, "orderQty": "10", "unitPrice": "100"},
				{"lineNo": 2, "itemId": itemID, "orderQty": "5", "unitPrice": "200"},
			},
		})
	if rrPO.Code != http.StatusCreated {
		t.Fatalf("create PO expected 201, got %d body=%s", rrPO.Code, rrPO.Body.String())
	}
	var poBody poDTO
	_ = json.Unmarshal(rrPO.Body.Bytes(), &poBody)
	poID := poBody.ID
	lines := store.poLines[uuid.MustParse(poID)]
	if len(lines) != 2 {
		t.Fatalf("expected 2 PO lines, got %d", len(lines))
	}

	// Planned delivery cost + landed cost allocation ByValue 200 -> 100/100
	rrCost := doPOReq(t, h, http.MethodPost, "/purchase-orders/"+poID+"/delivery-costs", orgID, userID, rw, map[string]string{"Idempotency-Key": "cost-1"},
		map[string]any{"costType": "Freight", "description": "Sea freight", "amount": "200", "allocationMethod": "ByValue"})
	if rrCost.Code != http.StatusCreated {
		t.Fatalf("create delivery cost expected 201, got %d body=%s", rrCost.Code, rrCost.Body.String())
	}
	var costBody map[string]any
	_ = json.Unmarshal(rrCost.Body.Bytes(), &costBody)
	costID := costBody["id"].(string)
	if rr := doPOReq(t, h, http.MethodPost, "/purchase-orders/"+poID+"/delivery-costs", orgID, userID, rw, nil,
		map[string]any{"costType": "Bogus", "amount": "1"}); rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 invalid costType, got %d", rr.Code)
	}
	rrAlloc := doPOReq(t, h, http.MethodGet, "/purchase-orders/"+poID+"/landed-costs", orgID, userID, ro, nil, nil)
	if rrAlloc.Code != http.StatusOK {
		t.Fatalf("landed costs expected 200, got %d body=%s", rrAlloc.Code, rrAlloc.Body.String())
	}
	var allocBody struct {
		TotalDeliveryCost string `json:"totalDeliveryCost"`
		Lines             []struct {
			LineNo          int32  `json:"lineNo"`
			AllocatedAmount string `json:"allocatedAmount"`
		} `json:"lines"`
	}
	_ = json.Unmarshal(rrAlloc.Body.Bytes(), &allocBody)
	if allocBody.TotalDeliveryCost != "200.0000" || len(allocBody.Lines) != 2 || allocBody.Lines[0].AllocatedAmount != "100.0000" {
		t.Fatalf("unexpected allocation: %s", rrAlloc.Body.String())
	}
	if rr := doPOReq(t, h, http.MethodDelete, "/purchase-orders/"+poID+"/delivery-costs/"+costID, orgID, userID, rw, map[string]string{"If-Match": "1"}, nil); rr.Code != http.StatusNoContent {
		t.Fatalf("delete delivery cost expected 204, got %d body=%s", rr.Code, rr.Body.String())
	}

	// Subcontract component: create, issue partial, over-issue rejected
	rrSub := doPOReq(t, h, http.MethodPost, "/purchase-orders/"+poID+"/subcontract-components", orgID, userID, rw, map[string]string{"Idempotency-Key": "sub-1"},
		map[string]any{"poLineId": lines[0].ID.String(), "componentItemId": compItemID, "requiredQty": "10"})
	if rrSub.Code != http.StatusCreated {
		t.Fatalf("create subcontract component expected 201, got %d body=%s", rrSub.Code, rrSub.Body.String())
	}
	var subBody map[string]any
	_ = json.Unmarshal(rrSub.Body.Bytes(), &subBody)
	subID := subBody["id"].(string)
	if rr := doPOReq(t, h, http.MethodPost, "/purchase-orders/"+poID+"/subcontract-components/"+subID+"/issue", orgID, userID, rw, map[string]string{"If-Match": "1"},
		map[string]any{"qty": "4"}); rr.Code != http.StatusOK {
		t.Fatalf("issue component expected 200, got %d body=%s", rr.Code, rr.Body.String())
	}
	if rr := doPOReq(t, h, http.MethodPost, "/purchase-orders/"+poID+"/subcontract-components/"+subID+"/issue", orgID, userID, rw, map[string]string{"If-Match": "2"},
		map[string]any{"qty": "7"}); rr.Code != http.StatusUnprocessableEntity {
		t.Fatalf("over-issue expected 422, got %d body=%s", rr.Code, rr.Body.String())
	}
	if rr := doPOReq(t, h, http.MethodGet, "/purchase-orders/"+poID+"/subcontract-components", orgID, userID, ro, nil, nil); rr.Code != http.StatusOK {
		t.Fatalf("list subcontract expected 200, got %d", rr.Code)
	}

	// ERS: receive 4 units of line 1 (4*100=400) and 2 units of line 2 (2*200=400) -> base 800
	recv := func(s string) pgtype.Numeric { n, _ := platform.ParseNumeric(s); return n }
	store.poLines[uuid.MustParse(poID)][0].ReceivedQty = recv("4")
	store.poLines[uuid.MustParse(poID)][1].ReceivedQty = recv("2")
	// Re-add delivery cost 200 times 2? add one cost 50 for ERS
	store.costs = map[uuid.UUID]procurementdb.GetPlannedDeliveryCostRow{}
	rrCost2 := doPOReq(t, h, http.MethodPost, "/purchase-orders/"+poID+"/delivery-costs", orgID, userID, rw, map[string]string{"Idempotency-Key": "cost-2"},
		map[string]any{"costType": "Insurance", "amount": "50", "allocationMethod": "ByValue"})
	if rrCost2.Code != http.StatusCreated {
		t.Fatalf("create second delivery cost expected 201, got %d", rrCost2.Code)
	}
	rrERS := doPOReq(t, h, http.MethodPost, "/purchase-orders/"+poID+"/ers-settle", orgID, userID, rw, map[string]string{"Idempotency-Key": "ers-1"},
		map[string]any{"documentNo": "ERS-0001"})
	if rrERS.Code != http.StatusCreated {
		t.Fatalf("ERS settle expected 201, got %d body=%s", rrERS.Code, rrERS.Body.String())
	}
	var ersBody map[string]any
	_ = json.Unmarshal(rrERS.Body.Bytes(), &ersBody)
	if ersBody["baseAmount"] != "800.0000" || ersBody["deliveryCostAmount"] != "50.0000" || ersBody["totalAmount"] != "850.0000" {
		t.Fatalf("unexpected ERS amounts: %s", rrERS.Body.String())
	}
	if rr := doPOReq(t, h, http.MethodPost, "/purchase-orders/"+poID+"/ers-settle", orgID, userID, rw, map[string]string{"Idempotency-Key": "ers-2"},
		map[string]any{"documentNo": "ERS-0002"}); rr.Code != http.StatusConflict {
		t.Fatalf("duplicate ERS expected 409, got %d body=%s", rr.Code, rr.Body.String())
	}
	if rr := doPOReq(t, h, http.MethodGet, "/purchase-orders/"+poID+"/ers-settlement", orgID, userID, ro, nil, nil); rr.Code != http.StatusOK {
		t.Fatalf("get ERS expected 200, got %d", rr.Code)
	}
}
