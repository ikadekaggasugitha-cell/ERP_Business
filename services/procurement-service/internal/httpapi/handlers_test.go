package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/procurement-service/internal/procurementdb"
	"github.com/sinergiinvestasiproperti/erp/services/procurement-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type fakePOStore struct {
	pos        map[uuid.UUID]procurementdb.GetPurchaseOrderRow
	poLines    map[uuid.UUID][]procurementdb.ListPurchaseOrderLinesRow
	grs        map[uuid.UUID]procurementdb.GetGoodsReceiptRow
	grLines    map[uuid.UUID][]procurementdb.ListGoodsReceiptLinesRow
	prs        map[uuid.UUID]procurementdb.GetPurchaseRequisitionRow
	prLines    map[uuid.UUID][]procurementdb.ListPurchaseRequisitionLinesRow
	rfqs       map[uuid.UUID]procurementdb.GetRFQRow
	rfqQuotes  map[uuid.UUID][]procurementdb.ListRFQQuotesRow
	agreements map[uuid.UUID]procurementdb.ListOutlineAgreementsRow
	evals      []procurementdb.ListSupplierEvaluationsRow
	outbox     []procurementdb.InsertOutboxParams
	pirs       map[uuid.UUID]procurementdb.GetPurchasingInfoRecordRow
	costs      map[uuid.UUID]procurementdb.GetPlannedDeliveryCostRow
	subs       map[uuid.UUID]procurementdb.GetSubcontractComponentRow
	ersByPO    map[uuid.UUID]procurementdb.GetERSSettlementByPORow
}

func newFakePOStore() *fakePOStore {
	return &fakePOStore{
		pos:        make(map[uuid.UUID]procurementdb.GetPurchaseOrderRow),
		poLines:    make(map[uuid.UUID][]procurementdb.ListPurchaseOrderLinesRow),
		grs:        make(map[uuid.UUID]procurementdb.GetGoodsReceiptRow),
		grLines:    make(map[uuid.UUID][]procurementdb.ListGoodsReceiptLinesRow),
		prs:        make(map[uuid.UUID]procurementdb.GetPurchaseRequisitionRow),
		prLines:    make(map[uuid.UUID][]procurementdb.ListPurchaseRequisitionLinesRow),
		rfqs:       make(map[uuid.UUID]procurementdb.GetRFQRow),
		rfqQuotes:  make(map[uuid.UUID][]procurementdb.ListRFQQuotesRow),
		agreements: make(map[uuid.UUID]procurementdb.ListOutlineAgreementsRow),
	}
}

func (f *fakePOStore) CreateWithLines(_ context.Context, _ []uuid.UUID, po procurementdb.CreatePurchaseOrderParams, lines []procurementdb.CreatePurchaseOrderLineParams) (procurementdb.CreatePurchaseOrderRow, error) {
	id := uuid.New()
	f.pos[id] = procurementdb.GetPurchaseOrderRow{
		ID:                    id,
		OrganizationID:        po.OrganizationID,
		PoNo:                  po.PoNo,
		VendorID:              po.VendorID,
		PurchaseRequisitionID: po.PurchaseRequisitionID,
		OrderDate:             po.OrderDate,
		CurrencyCode:          po.CurrencyCode,
		ExchangeRate:          po.ExchangeRate,
		TotalAmount:           po.TotalAmount,
		Status:                "Draft",
		CreatedBy:             po.CreatedBy,
		RowVersion:            1,
	}
	stored := make([]procurementdb.ListPurchaseOrderLinesRow, 0, len(lines))
	for _, l := range lines {
		stored = append(stored, procurementdb.ListPurchaseOrderLinesRow{
			ID:              uuid.New(),
			OrganizationID:  l.OrganizationID,
			PurchaseOrderID: id,
			LineNo:          l.LineNo,
			ItemID:          l.ItemID,
			OrderQty:        l.OrderQty,
			UnitPrice:       l.UnitPrice,
			RowVersion:      1,
		})
	}
	f.poLines[id] = stored
	return procurementdb.CreatePurchaseOrderRow{ID: id, Status: "Draft", RowVersion: 1}, nil
}

func (f *fakePOStore) GetByID(_ context.Context, _ []uuid.UUID, id uuid.UUID) (repository.PurchaseOrderDetail, error) {
	h, ok := f.pos[id]
	if !ok {
		return repository.PurchaseOrderDetail{}, pgx.ErrNoRows
	}
	return repository.PurchaseOrderDetail{Header: h, Lines: f.poLines[id]}, nil
}

func (f *fakePOStore) ListWithCount(_ context.Context, _ []uuid.UUID, arg procurementdb.ListPurchaseOrdersParams) ([]procurementdb.ListPurchaseOrdersRow, int64, error) {
	out := make([]procurementdb.ListPurchaseOrdersRow, 0, len(f.pos))
	for _, h := range f.pos {
		if arg.Status != nil && h.Status != *arg.Status {
			continue
		}
		out = append(out, procurementdb.ListPurchaseOrdersRow{
			ID:                    h.ID,
			OrganizationID:        h.OrganizationID,
			PoNo:                  h.PoNo,
			VendorID:              h.VendorID,
			PurchaseRequisitionID: h.PurchaseRequisitionID,
			OrderDate:             h.OrderDate,
			CurrencyCode:          h.CurrencyCode,
			TotalAmount:           h.TotalAmount,
			Status:                h.Status,
			RowVersion:            h.RowVersion,
		})
	}
	return out, int64(len(out)), nil
}

func (f *fakePOStore) UpdateDraftWithLines(_ context.Context, _ []uuid.UUID, arg procurementdb.UpdateDraftPurchaseOrderParams, lines []procurementdb.CreatePurchaseOrderLineParams) (int32, int64, error) {
	h, ok := f.pos[arg.ID]
	if !ok || h.Status != "Draft" || h.RowVersion != arg.RowVersion {
		return 0, 0, nil
	}
	h.VendorID = arg.VendorID
	h.PurchaseRequisitionID = arg.PurchaseRequisitionID
	h.OrderDate = arg.OrderDate
	h.CurrencyCode = arg.CurrencyCode
	h.ExchangeRate = arg.ExchangeRate
	h.TotalAmount = arg.TotalAmount
	h.UpdatedBy = arg.UpdatedBy
	h.RowVersion++
	f.pos[arg.ID] = h
	stored := make([]procurementdb.ListPurchaseOrderLinesRow, 0, len(lines))
	for _, l := range lines {
		stored = append(stored, procurementdb.ListPurchaseOrderLinesRow{
			ID:              uuid.New(),
			OrganizationID:  l.OrganizationID,
			PurchaseOrderID: arg.ID,
			LineNo:          l.LineNo,
			ItemID:          l.ItemID,
			OrderQty:        l.OrderQty,
			UnitPrice:       l.UnitPrice,
			RowVersion:      1,
		})
	}
	f.poLines[arg.ID] = stored
	return h.RowVersion, 1, nil
}

func (f *fakePOStore) DeleteDraft(_ context.Context, _ []uuid.UUID, arg procurementdb.SoftDeleteDraftPurchaseOrderParams) (int64, error) {
	h, ok := f.pos[arg.ID]
	if !ok || h.Status != "Draft" || h.RowVersion != arg.RowVersion {
		return 0, nil
	}
	delete(f.pos, arg.ID)
	delete(f.poLines, arg.ID)
	return 1, nil
}

func (f *fakePOStore) ApproveAndEmit(_ context.Context, _ []uuid.UUID, arg procurementdb.ApprovePurchaseOrderParams, ev procurementdb.InsertOutboxParams) (int32, int64, error) {
	h, ok := f.pos[arg.ID]
	if !ok || h.Status != "Draft" || h.RowVersion != arg.RowVersion {
		return 0, 0, nil
	}
	h.Status = "Approved"
	h.UpdatedBy = arg.UpdatedBy
	h.RowVersion++
	f.pos[arg.ID] = h
	f.outbox = append(f.outbox, ev)
	return h.RowVersion, 1, nil
}

func (f *fakePOStore) ReceiveAndEmit(_ context.Context, _ []uuid.UUID, arg procurementdb.ReceivePurchaseOrderParams, grArg procurementdb.CreateGoodsReceiptParams, buildOutbox repository.OutboxPayloadFunc) (int32, procurementdb.CreateGoodsReceiptRow, int64, error) {
	h, ok := f.pos[arg.ID]
	if !ok || h.Status != "Approved" || h.RowVersion != arg.RowVersion {
		return 0, procurementdb.CreateGoodsReceiptRow{}, 0, nil
	}
	h.Status = "Received"
	h.UpdatedBy = arg.UpdatedBy
	h.RowVersion++
	f.pos[arg.ID] = h

	grID := uuid.New()
	grHeader := procurementdb.GetGoodsReceiptRow{
		ID:              grID,
		OrganizationID:  grArg.OrganizationID,
		GrNo:            grArg.GrNo,
		PurchaseOrderID: grArg.PurchaseOrderID,
		WarehouseID:     grArg.WarehouseID,
		ReceiptDate:     grArg.ReceiptDate,
		Status:          grArg.Status,
		CorrelationID:   grArg.CorrelationID,
		RowVersion:      1,
	}
	f.grs[grID] = grHeader
	lines := f.poLines[arg.ID]
	grLines := make([]procurementdb.ListGoodsReceiptLinesRow, 0, len(lines))
	for i := range lines {
		lines[i].ReceivedQty = lines[i].OrderQty
		grLines = append(grLines, procurementdb.ListGoodsReceiptLinesRow{
			ID:             uuid.New(),
			OrganizationID: grArg.OrganizationID,
			GoodsReceiptID: grID,
			PoLineID:       lines[i].ID,
			LineNo:         lines[i].LineNo,
			ReceivedQty:    lines[i].OrderQty,
			RowVersion:     1,
		})
	}
	f.poLines[arg.ID] = lines
	f.grLines[grID] = grLines

	grCreated := procurementdb.CreateGoodsReceiptRow{
		ID:         grID,
		GrNo:       grArg.GrNo,
		Status:     grArg.Status,
		RowVersion: 1,
	}
	ev, err := buildOutbox(lines, grCreated)
	if err != nil {
		return 0, procurementdb.CreateGoodsReceiptRow{}, 0, err
	}
	f.outbox = append(f.outbox, ev)
	return h.RowVersion, grCreated, 1, nil
}

func (f *fakePOStore) GetGoodsReceipt(_ context.Context, _ []uuid.UUID, id uuid.UUID) (repository.GoodsReceiptDetail, error) {
	h, ok := f.grs[id]
	if !ok {
		return repository.GoodsReceiptDetail{}, pgx.ErrNoRows
	}
	return repository.GoodsReceiptDetail{Header: h, Lines: f.grLines[id]}, nil
}

func (f *fakePOStore) ListGoodsReceiptsWithCount(_ context.Context, _ []uuid.UUID, _ procurementdb.ListGoodsReceiptsParams) ([]procurementdb.ListGoodsReceiptsRow, int64, error) {
	out := make([]procurementdb.ListGoodsReceiptsRow, 0, len(f.grs))
	for _, g := range f.grs {
		out = append(out, procurementdb.ListGoodsReceiptsRow{
			ID:              g.ID,
			OrganizationID:  g.OrganizationID,
			GrNo:            g.GrNo,
			PurchaseOrderID: g.PurchaseOrderID,
			WarehouseID:     g.WarehouseID,
			ReceiptDate:     g.ReceiptDate,
			Status:          g.Status,
			CorrelationID:   g.CorrelationID,
			RowVersion:      g.RowVersion,
		})
	}
	return out, int64(len(out)), nil
}

func (f *fakePOStore) CreateRequisitionWithLines(_ context.Context, _ []uuid.UUID, pr procurementdb.CreatePurchaseRequisitionParams, lines []procurementdb.CreatePurchaseRequisitionLineParams) (procurementdb.CreatePurchaseRequisitionRow, error) {
	id := uuid.New()
	f.prs[id] = procurementdb.GetPurchaseRequisitionRow{
		ID:             id,
		OrganizationID: pr.OrganizationID,
		PrNo:           pr.PrNo,
		RequesterID:    pr.RequesterID,
		Status:         "Draft",
		WorkflowRef:    pr.WorkflowRef,
		NeededDate:     pr.NeededDate,
		CreatedBy:      pr.CreatedBy,
		RowVersion:     1,
	}
	stored := make([]procurementdb.ListPurchaseRequisitionLinesRow, 0, len(lines))
	for _, l := range lines {
		stored = append(stored, procurementdb.ListPurchaseRequisitionLinesRow{
			ID:                    uuid.New(),
			OrganizationID:        l.OrganizationID,
			PurchaseRequisitionID: id,
			LineNo:                l.LineNo,
			ItemID:                l.ItemID,
			RequestQty:            l.RequestQty,
			NeededDate:            l.NeededDate,
			RowVersion:            1,
		})
	}
	f.prLines[id] = stored
	return procurementdb.CreatePurchaseRequisitionRow{ID: id, Status: "Draft", RowVersion: 1}, nil
}

func (f *fakePOStore) GetRequisition(_ context.Context, _ []uuid.UUID, id uuid.UUID) (repository.PurchaseRequisitionDetail, error) {
	h, ok := f.prs[id]
	if !ok {
		return repository.PurchaseRequisitionDetail{}, pgx.ErrNoRows
	}
	return repository.PurchaseRequisitionDetail{Header: h, Lines: f.prLines[id]}, nil
}

func (f *fakePOStore) ListRequisitionsWithCount(_ context.Context, _ []uuid.UUID, _ procurementdb.ListPurchaseRequisitionsParams) ([]procurementdb.ListPurchaseRequisitionsRow, int64, error) {
	out := make([]procurementdb.ListPurchaseRequisitionsRow, 0, len(f.prs))
	for _, h := range f.prs {
		out = append(out, procurementdb.ListPurchaseRequisitionsRow{
			ID:             h.ID,
			OrganizationID: h.OrganizationID,
			PrNo:           h.PrNo,
			RequesterID:    h.RequesterID,
			Status:         h.Status,
			WorkflowRef:    h.WorkflowRef,
			NeededDate:     h.NeededDate,
			RowVersion:     h.RowVersion,
		})
	}
	return out, int64(len(out)), nil
}

func (f *fakePOStore) TransitionRequisition(_ context.Context, _ []uuid.UUID, arg procurementdb.TransitionPurchaseRequisitionParams) (procurementdb.TransitionPurchaseRequisitionRow, int64, error) {
	h, ok := f.prs[arg.ID]
	if !ok || h.Status != arg.Status_2 || h.RowVersion != arg.RowVersion {
		return procurementdb.TransitionPurchaseRequisitionRow{}, 0, nil
	}
	h.Status = arg.Status
	h.UpdatedBy = arg.UpdatedBy
	h.RowVersion++
	f.prs[arg.ID] = h
	return procurementdb.TransitionPurchaseRequisitionRow{Status: h.Status, RowVersion: h.RowVersion}, 1, nil
}

func (f *fakePOStore) CreateRFQ(_ context.Context, _ []uuid.UUID, arg procurementdb.CreateRFQParams) (procurementdb.CreateRFQRow, error) {
	id := uuid.New()
	f.rfqs[id] = procurementdb.GetRFQRow{
		ID:                    id,
		OrganizationID:        arg.OrganizationID,
		RfqNo:                 arg.RfqNo,
		PurchaseRequisitionID: arg.PurchaseRequisitionID,
		Title:                 arg.Title,
		DeadlineDate:          arg.DeadlineDate,
		Status:                "Open",
		CreatedBy:             arg.CreatedBy,
		RowVersion:            1,
	}
	return procurementdb.CreateRFQRow{ID: id, Status: "Open", RowVersion: 1}, nil
}

func (f *fakePOStore) ListRFQsWithCount(_ context.Context, _ []uuid.UUID, arg procurementdb.ListRFQsParams) ([]procurementdb.ListRFQsRow, int64, error) {
	out := make([]procurementdb.ListRFQsRow, 0, len(f.rfqs))
	for _, r := range f.rfqs {
		if arg.Status != nil && r.Status != *arg.Status {
			continue
		}
		out = append(out, procurementdb.ListRFQsRow{
			ID:                    r.ID,
			OrganizationID:        r.OrganizationID,
			RfqNo:                 r.RfqNo,
			PurchaseRequisitionID: r.PurchaseRequisitionID,
			Title:                 r.Title,
			DeadlineDate:          r.DeadlineDate,
			Status:                r.Status,
			AwardedVendorID:       r.AwardedVendorID,
			AwardedPoID:           r.AwardedPoID,
			RowVersion:            r.RowVersion,
		})
	}
	return out, int64(len(out)), nil
}

func (f *fakePOStore) GetRFQDetail(_ context.Context, _ []uuid.UUID, id uuid.UUID) (repository.RFQDetail, error) {
	h, ok := f.rfqs[id]
	if !ok {
		return repository.RFQDetail{}, pgx.ErrNoRows
	}
	return repository.RFQDetail{Header: h, Quotes: f.rfqQuotes[id]}, nil
}

func (f *fakePOStore) AddRFQQuote(_ context.Context, _ []uuid.UUID, arg procurementdb.CreateRFQQuoteParams) (procurementdb.CreateRFQQuoteRow, error) {
	h, ok := f.rfqs[arg.RfqID]
	if !ok {
		return procurementdb.CreateRFQQuoteRow{}, pgx.ErrNoRows
	}
	if h.Status != "Open" {
		return procurementdb.CreateRFQQuoteRow{}, repository.ErrRFQNotOpen
	}
	id := uuid.New()
	f.rfqQuotes[arg.RfqID] = append(f.rfqQuotes[arg.RfqID], procurementdb.ListRFQQuotesRow{
		ID:              id,
		OrganizationID:  arg.OrganizationID,
		RfqID:           arg.RfqID,
		VendorID:        arg.VendorID,
		ItemID:          arg.ItemID,
		QuotedQty:       arg.QuotedQty,
		QuotedUnitPrice: arg.QuotedUnitPrice,
		LeadTimeDays:    arg.LeadTimeDays,
		Notes:           arg.Notes,
		IsWinner:        false,
		RowVersion:      1,
	})
	return procurementdb.CreateRFQQuoteRow{ID: id, IsWinner: false, RowVersion: 1}, nil
}

func (f *fakePOStore) AwardRFQAndCreatePO(_ context.Context, scope []uuid.UUID, rfqID, vendorID, actor uuid.UUID, poNo, currencyCode string, orderDate pgtype.Date, _ []uuid.UUID) (repository.AwardRFQResult, error) {
	h, ok := f.rfqs[rfqID]
	if !ok {
		return repository.AwardRFQResult{}, pgx.ErrNoRows
	}
	if h.Status != "Open" {
		return repository.AwardRFQResult{}, repository.ErrRFQNotOpen
	}
	quotes := f.rfqQuotes[rfqID]
	var lines []procurementdb.CreatePurchaseOrderLineParams
	for i := range quotes {
		if quotes[i].VendorID == vendorID {
			quotes[i].IsWinner = true
			lines = append(lines, procurementdb.CreatePurchaseOrderLineParams{
				OrganizationID: scope[0],
				LineNo:         int32(len(lines) + 1),
				ItemID:         quotes[i].ItemID,
				OrderQty:       quotes[i].QuotedQty,
				UnitPrice:      quotes[i].QuotedUnitPrice,
				CreatedBy:      actor,
			})
		}
	}
	if len(lines) == 0 {
		return repository.AwardRFQResult{}, repository.ErrNoQuotesForVendor
	}
	f.rfqQuotes[rfqID] = quotes
	if poNo == "" {
		poNo = "PO-" + h.RfqNo
	}
	total, _ := platform.ParseNumeric("0")
	poRow, _ := f.CreateWithLines(context.Background(), scope, procurementdb.CreatePurchaseOrderParams{
		OrganizationID:        h.OrganizationID,
		PoNo:                  poNo,
		VendorID:              vendorID,
		PurchaseRequisitionID: h.PurchaseRequisitionID,
		OrderDate:             orderDate,
		CurrencyCode:          currencyCode,
		TotalAmount:           total,
		CreatedBy:             actor,
	}, lines)
	h.Status = "Awarded"
	h.AwardedVendorID = &vendorID
	h.AwardedPoID = &poRow.ID
	h.RowVersion++
	f.rfqs[rfqID] = h
	return repository.AwardRFQResult{
		RFQID:      rfqID,
		Status:     h.Status,
		RowVersion: h.RowVersion,
		POID:       poRow.ID,
		PoNo:       poNo,
		Total:      total,
	}, nil
}

func (f *fakePOStore) CreateOutlineAgreement(_ context.Context, _ []uuid.UUID, arg procurementdb.CreateOutlineAgreementParams) (procurementdb.CreateOutlineAgreementRow, error) {
	id := uuid.New()
	zero, _ := platform.ParseNumeric("0.0000")
	row := procurementdb.ListOutlineAgreementsRow{
		ID: id, OrganizationID: arg.OrganizationID, AgreementNo: arg.AgreementNo, VendorID: arg.VendorID,
		AgreementType: arg.AgreementType, ValidFrom: arg.ValidFrom, ValidTo: arg.ValidTo,
		TargetValue: arg.TargetValue, ConsumedValue: zero, CurrencyCode: arg.CurrencyCode,
		Status: "Active", RowVersion: 1,
	}
	f.agreements[id] = row
	return procurementdb.CreateOutlineAgreementRow(row), nil
}

func (f *fakePOStore) ListOutlineAgreementsWithCount(_ context.Context, _ []uuid.UUID, arg procurementdb.ListOutlineAgreementsParams) ([]procurementdb.ListOutlineAgreementsRow, int64, error) {
	out := make([]procurementdb.ListOutlineAgreementsRow, 0, len(f.agreements))
	for _, a := range f.agreements {
		if arg.Status != nil && a.Status != *arg.Status {
			continue
		}
		out = append(out, a)
	}
	return out, int64(len(out)), nil
}

func (f *fakePOStore) ConsumeOutlineAgreementAmount(_ context.Context, _ []uuid.UUID, id uuid.UUID, amount pgtype.Numeric, _ uuid.UUID) (procurementdb.ConsumeOutlineAgreementRow, error) {
	a, ok := f.agreements[id]
	if !ok {
		return procurementdb.ConsumeOutlineAgreementRow{}, pgx.ErrNoRows
	}
	tRat := platform.NumericToRat(a.TargetValue)
	cRat := platform.NumericToRat(a.ConsumedValue)
	dRat := platform.NumericToRat(amount)
	next := new(big.Rat).Add(cRat, dRat)
	if next.Cmp(tRat) > 0 {
		return procurementdb.ConsumeOutlineAgreementRow{}, repository.ErrAgreementExceeded
	}
	a.ConsumedValue, _ = platform.RatToNumeric(next, 4)
	if next.Cmp(tRat) == 0 {
		a.Status = "Exhausted"
	}
	a.RowVersion++
	f.agreements[id] = a
	return procurementdb.ConsumeOutlineAgreementRow(a), nil
}

func (f *fakePOStore) CreateSupplierEvaluation(_ context.Context, _ []uuid.UUID, arg procurementdb.CreateSupplierEvaluationParams) (procurementdb.CreateSupplierEvaluationRow, error) {
	id := uuid.New()
	row := procurementdb.ListSupplierEvaluationsRow{
		ID: id, OrganizationID: arg.OrganizationID, VendorID: arg.VendorID, EvalPeriod: arg.EvalPeriod,
		OtdScore: arg.OtdScore, QualityScore: arg.QualityScore, PriceScore: arg.PriceScore,
		OverallScore: arg.OverallScore, Notes: arg.Notes, RowVersion: 1,
	}
	f.evals = append(f.evals, row)
	return procurementdb.CreateSupplierEvaluationRow(row), nil
}

func (f *fakePOStore) ListSupplierEvaluationsWithCount(_ context.Context, _ []uuid.UUID, arg procurementdb.ListSupplierEvaluationsParams) ([]procurementdb.ListSupplierEvaluationsRow, int64, error) {
	out := make([]procurementdb.ListSupplierEvaluationsRow, 0, len(f.evals))
	for _, e := range f.evals {
		if arg.VendorID != nil && e.VendorID != *arg.VendorID {
			continue
		}
		out = append(out, e)
	}
	return out, int64(len(out)), nil
}

func doPOReq(t *testing.T, handler http.Handler, method, path, orgID, userID, perms string, headers map[string]string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("X-Organization-Id", orgID)
	req.Header.Set("X-User-Id", userID)
	if perms != "" {
		req.Header.Set("X-Permissions", perms)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestProcurementPOLifecycleGRPRAndValidation(t *testing.T) {
	store := newFakePOStore()
	mux := http.NewServeMux()
	NewServer(store).Register(mux)
	handler := httpx.Middleware(mux)

	orgID := uuid.NewString()
	userID := uuid.NewString()
	approverID := uuid.NewString()
	vendorID := uuid.NewString()
	itemID := uuid.NewString()
	readPerm := "procurement:read"
	rwPerms := "procurement:read,procurement:write"
	approvePerms := "procurement:read,procurement:approve"

	// 1. RBAC rejection when missing procurement:write
	rec := doPOReq(t, handler, http.MethodPost, "/purchase-orders", orgID, userID, readPerm, nil, map[string]any{})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for missing procurement:write, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 2. Decimal mismatch rejected (3 * 300 != 900.0001)
	badBody := map[string]any{
		"poNo": "PO-BAD", "vendorId": vendorID, "orderDate": "2026-03-15", "currencyCode": "IDR", "totalAmount": "900.0001",
		"lines": []map[string]any{{"lineNo": 1, "itemId": itemID, "orderQty": "3", "unitPrice": "300.0000"}},
	}
	rec = doPOReq(t, handler, http.MethodPost, "/purchase-orders", orgID, userID, rwPerms, map[string]string{"Idempotency-Key": "k-bad"}, badBody)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 TOTAL_MISMATCH, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 2b. Non-positive exchangeRate rejected with 400.
	badRateBody := map[string]any{
		"poNo": "PO-BAD-RATE", "vendorId": vendorID, "orderDate": "2026-03-15", "currencyCode": "USD", "exchangeRate": "0", "totalAmount": "900.0000",
		"lines": []map[string]any{{"lineNo": 1, "itemId": itemID, "orderQty": "3", "unitPrice": "300.0000"}},
	}
	rec = doPOReq(t, handler, http.MethodPost, "/purchase-orders", orgID, userID, rwPerms, map[string]string{"Idempotency-Key": "k-bad-rate"}, badRateBody)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on zero exchangeRate, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 3. Create PO with idempotency replay + GET detail + PUT Draft + Approve + Receive (empty body)
	poBody := map[string]any{
		"poNo": "PO-001", "vendorId": vendorID, "orderDate": "2026-03-15", "currencyCode": "USD", "exchangeRate": "15500.25", "totalAmount": "900.0000",
		"lines": []map[string]any{{"lineNo": 1, "itemId": itemID, "orderQty": "3", "unitPrice": "300.0000"}},
	}
	rec = doPOReq(t, handler, http.MethodPost, "/purchase-orders", orgID, userID, rwPerms, map[string]string{"Idempotency-Key": "k-po1"}, poBody)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create PO expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}
	var created poDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	if created.ExchangeRate != "15500.25000000" {
		t.Fatalf("expected exchangeRate echoed on create, got %+v", created)
	}

	// Replay with same Idempotency-Key returns same ID without duplicating
	recReplay := doPOReq(t, handler, http.MethodPost, "/purchase-orders", orgID, userID, rwPerms, map[string]string{"Idempotency-Key": "k-po1"}, poBody)
	if recReplay.Code != http.StatusCreated || len(store.pos) != 1 {
		t.Fatalf("idempotency replay failed: code=%d count=%d", recReplay.Code, len(store.pos))
	}

	// Update Draft PO with If-Match: 1 -> rowVersion becomes 2
	updBody := map[string]any{
		"poNo": "PO-001", "vendorId": vendorID, "orderDate": "2026-03-16", "currencyCode": "USD", "exchangeRate": "15500.25", "totalAmount": "1200.0000",
		"lines": []map[string]any{{"lineNo": 1, "itemId": itemID, "orderQty": "4", "unitPrice": "300.0000"}},
	}
	rec = doPOReq(t, handler, http.MethodPut, "/purchase-orders/"+created.ID, orgID, userID, rwPerms, map[string]string{"If-Match": "1"}, updBody)
	if rec.Code != http.StatusOK {
		t.Fatalf("update PO expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}

	// Approve without procurement:approve fails 403; self-approve by creator fails 403 SoD;
	// stale Approve with If-Match: 1 fails 409; valid Approve by distinct approver with If-Match: 2 succeeds (rowVersion=3)
	recNoPerm := doPOReq(t, handler, http.MethodPost, "/purchase-orders/"+created.ID+"/approve", orgID, approverID, rwPerms, map[string]string{"If-Match": "2"}, nil)
	if recNoPerm.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without procurement:approve, got %d", recNoPerm.Code)
	}
	recSelf := doPOReq(t, handler, http.MethodPost, "/purchase-orders/"+created.ID+"/approve", orgID, userID, approvePerms, map[string]string{"If-Match": "2"}, nil)
	if recSelf.Code != http.StatusForbidden {
		t.Fatalf("expected 403 SOD_VIOLATION on self-approve, got %d (%s)", recSelf.Code, recSelf.Body.String())
	}
	recStale := doPOReq(t, handler, http.MethodPost, "/purchase-orders/"+created.ID+"/approve", orgID, approverID, approvePerms, map[string]string{"If-Match": "1"}, nil)
	if recStale.Code != http.StatusConflict {
		t.Fatalf("expected 409 stale If-Match, got %d", recStale.Code)
	}
	rec = doPOReq(t, handler, http.MethodPost, "/purchase-orders/"+created.ID+"/approve", orgID, approverID, approvePerms, map[string]string{"If-Match": "2"}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("approve PO expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}

	// Receive PO with empty body (matches deploy/smoke-test.sh!) and If-Match: 3
	rec = doPOReq(t, handler, http.MethodPost, "/purchase-orders/"+created.ID+"/receive", orgID, userID, rwPerms, map[string]string{"If-Match": "3"}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("receive PO expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}
	var received poDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &received)
	if received.Status != "Received" || received.GrID == "" || len(store.grs) != 1 {
		t.Fatalf("expected Received status + GR record, got %+v grCount=%d", received, len(store.grs))
	}
	if len(store.outbox) != 2 || store.outbox[0].EventType != "procurement.po.approved" || store.outbox[1].EventType != "procurement.goods.received" {
		t.Fatalf("unexpected outbox events: %+v", store.outbox)
	}
	var grPayload map[string]any
	_ = json.Unmarshal(store.outbox[1].Payload, &grPayload)
	if grPayload["exchangeRate"] != "15500.25000000" {
		t.Fatalf("expected exchangeRate in goods.received payload, got %+v", grPayload)
	}

	// GET GR & LIST PO with status filter
	rec = doPOReq(t, handler, http.MethodGet, "/goods-receipts/"+received.GrID, orgID, userID, readPerm, nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("get GR expected 200, got %d", rec.Code)
	}
	rec = doPOReq(t, handler, http.MethodGet, "/purchase-orders?status=Received", orgID, userID, readPerm, nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list PO expected 200, got %d", rec.Code)
	}

	// 4. Draft Delete PO + PR lifecycle
	rec = doPOReq(t, handler, http.MethodPost, "/purchase-orders", orgID, userID, rwPerms, map[string]string{"Idempotency-Key": "k-po2"}, poBody)
	var po2 poDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &po2)
	rec = doPOReq(t, handler, http.MethodDelete, "/purchase-orders/"+po2.ID, orgID, userID, rwPerms, map[string]string{"If-Match": "1"}, nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete draft PO expected 204, got %d (%s)", rec.Code, rec.Body.String())
	}

	prBody := map[string]any{
		"prNo": "PR-001", "neededDate": time.Now().UTC().Format("2006-01-02"),
		"lines": []map[string]any{{"lineNo": 1, "itemId": itemID, "requestQty": "5"}},
	}
	rec = doPOReq(t, handler, http.MethodPost, "/purchase-requisitions", orgID, userID, rwPerms, map[string]string{"Idempotency-Key": "k-pr1"}, prBody)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create PR expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}
	var pr prDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &pr)
	rec = doPOReq(t, handler, http.MethodPost, "/purchase-requisitions/"+pr.ID+"/submit", orgID, userID, rwPerms, map[string]string{"If-Match": "1"}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("submit PR expected 200, got %d", rec.Code)
	}
	rec = doPOReq(t, handler, http.MethodPost, "/purchase-requisitions/"+pr.ID+"/approve", orgID, approverID, approvePerms, map[string]string{"If-Match": "2"}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("approve PR expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}
}
