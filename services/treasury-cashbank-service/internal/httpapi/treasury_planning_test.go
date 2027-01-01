package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
	"github.com/sinergiinvestasiproperti/erp/services/treasury-cashbank-service/internal/treasurydb"
)

func TestTreasuryCashForecastLoansAndHedges(t *testing.T) {
	store := &fakeTreasuryStore{}
	mux := http.NewServeMux()
	NewServer(store).Register(mux)
	h := httpx.Middleware(mux)

	withKey := func(perms, key string) map[string]string {
		hdrs := authHeaders(perms)
		if key != "" {
			hdrs["Idempotency-Key"] = key
		}
		return hdrs
	}
	write := "treasury:read,treasury:write"

	// RBAC: read cannot create forecast line
	rr := doReq(t, h, http.MethodPost, "/cash-forecast-lines", map[string]any{
		"sourceType": "PO", "sourceRef": "PO-1", "direction": "Outflow",
		"amount": "100", "expectedDate": "2026-02-01",
	}, withKey("treasury:read", "cfl-denied"))
	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without treasury:write, got %d", rr.Code)
	}

	// Validation: non-positive amount rejected
	rr = doReq(t, h, http.MethodPost, "/cash-forecast-lines", map[string]any{
		"sourceType": "PO", "sourceRef": "PO-BAD", "direction": "Outflow",
		"amount": "0", "expectedDate": "2026-02-01",
	}, withKey(write, "cfl-bad"))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on zero amount, got %d (%s)", rr.Code, rr.Body.String())
	}

	expected := time.Now().UTC().AddDate(0, 0, 10).Format("2006-01-02")
	rr = doReq(t, h, http.MethodPost, "/cash-forecast-lines", map[string]any{
		"sourceType": "PO", "sourceRef": "PO-1001", "direction": "Outflow",
		"amount": "1500.00", "currencyCode": "idr", "expectedDate": expected,
		"description": "open PO supplier",
	}, withKey(write, "cfl-1"))
	if rr.Code != http.StatusCreated {
		t.Fatalf("create forecast line expected 201, got %d (%s)", rr.Code, rr.Body.String())
	}
	var line cashForecastLineDTO
	_ = json.Unmarshal(rr.Body.Bytes(), &line)
	if line.Amount != "1500.0000" || line.CurrencyCode != "IDR" || line.Status != "Open" || line.RowVersion != 1 {
		t.Fatalf("unexpected forecast line: %+v", line)
	}

	rr = doReq(t, h, http.MethodGet, "/cash-forecast-lines?sourceType=PO&status=Open", nil, authHeaders("treasury:read"))
	if rr.Code != http.StatusOK {
		t.Fatalf("list forecast lines expected 200, got %d", rr.Code)
	}
	rr = doReq(t, h, http.MethodGet, "/cash-forecast-lines/"+line.ID.String(), nil, authHeaders("treasury:read"))
	if rr.Code != http.StatusOK {
		t.Fatalf("get forecast line expected 200, got %d", rr.Code)
	}

	// Update requires If-Match
	updateBody := map[string]any{
		"direction": "Outflow", "amount": "1600.00", "currencyCode": "IDR",
		"expectedDate": expected, "status": "Settled", "description": "settled",
	}
	rr = doReq(t, h, http.MethodPut, "/cash-forecast-lines/"+line.ID.String(), updateBody, authHeaders(write))
	if rr.Code != http.StatusPreconditionRequired {
		t.Fatalf("expected 428 without If-Match, got %d", rr.Code)
	}
	updHdrs := authHeaders(write)
	updHdrs["If-Match"] = "1"
	rr = doReq(t, h, http.MethodPut, "/cash-forecast-lines/"+line.ID.String(), updateBody, updHdrs)
	if rr.Code != http.StatusOK {
		t.Fatalf("update forecast line expected 200, got %d (%s)", rr.Code, rr.Body.String())
	}
	var updated struct {
		RowVersion int32 `json:"rowVersion"`
	}
	_ = json.Unmarshal(rr.Body.Bytes(), &updated)
	if updated.RowVersion != 2 || store.forecastLines[0].Status != "Settled" {
		t.Fatalf("unexpected updated rowVersion/status: %+v %+v", updated, store.forecastLines[0])
	}

	rr = doReq(t, h, http.MethodDelete, "/cash-forecast-lines/"+line.ID.String(), nil, authHeaders(write))
	if rr.Code != http.StatusPreconditionRequired {
		t.Fatalf("expected 428 on delete without If-Match, got %d", rr.Code)
	}
	delStale := authHeaders(write)
	delStale["If-Match"] = "1"
	rr = doReq(t, h, http.MethodDelete, "/cash-forecast-lines/"+line.ID.String(), nil, delStale)
	if rr.Code != http.StatusConflict {
		t.Fatalf("expected 409 on stale delete, got %d", rr.Code)
	}
	delOK := authHeaders(write)
	delOK["If-Match"] = "2"
	rr = doReq(t, h, http.MethodDelete, "/cash-forecast-lines/"+line.ID.String(), nil, delOK)
	if rr.Code != http.StatusNoContent {
		t.Fatalf("delete forecast line expected 204, got %d (%s)", rr.Code, rr.Body.String())
	}

	// Loan contracts: date validation
	rr = doReq(t, h, http.MethodPost, "/loan-contracts", map[string]any{
		"loanNo": "LN-BAD", "lenderName": "Bank", "principalAmount": "1000",
		"termMonths": 12, "startDate": "2027-01-01", "maturityDate": "2026-01-01",
	}, withKey(write, "loan-bad"))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when maturityDate before startDate, got %d", rr.Code)
	}
	rr = doReq(t, h, http.MethodPost, "/loan-contracts", map[string]any{
		"loanNo": "LN-001", "lenderName": "Bank Mandiri", "principalAmount": "500000000",
		"currencyCode": "IDR", "interestRate": "8.5", "termMonths": 24,
		"startDate": "2026-01-01", "maturityDate": "2028-01-01", "paymentFrequency": "Monthly",
	}, withKey(write, "loan-1"))
	if rr.Code != http.StatusCreated {
		t.Fatalf("create loan expected 201, got %d (%s)", rr.Code, rr.Body.String())
	}
	var loan loanContractDTO
	_ = json.Unmarshal(rr.Body.Bytes(), &loan)
	if loan.PrincipalAmount != "500000000.0000" || loan.InterestRate != "8.5000" || loan.Status != "Active" {
		t.Fatalf("unexpected loan: %+v", loan)
	}
	rr = doReq(t, h, http.MethodGet, "/loan-contracts?status=Active", nil, authHeaders("treasury:read"))
	if rr.Code != http.StatusOK {
		t.Fatalf("list loans expected 200, got %d", rr.Code)
	}
	rr = doReq(t, h, http.MethodGet, "/loan-contracts/"+loan.ID.String(), nil, authHeaders("treasury:read"))
	if rr.Code != http.StatusOK {
		t.Fatalf("get loan expected 200, got %d", rr.Code)
	}
	loanUpd := authHeaders(write)
	loanUpd["If-Match"] = "1"
	rr = doReq(t, h, http.MethodPut, "/loan-contracts/"+loan.ID.String(), map[string]any{
		"lenderName": "Bank Mandiri", "principalAmount": "500000000", "currencyCode": "IDR",
		"interestRate": "8.5", "termMonths": 24, "startDate": "2026-01-01",
		"maturityDate": "2028-01-01", "paymentFrequency": "Monthly", "status": "Closed",
	}, loanUpd)
	if rr.Code != http.StatusOK {
		t.Fatalf("update loan expected 200, got %d (%s)", rr.Code, rr.Body.String())
	}
	loanDel := authHeaders(write)
	loanDel["If-Match"] = "2"
	rr = doReq(t, h, http.MethodDelete, "/loan-contracts/"+loan.ID.String(), nil, loanDel)
	if rr.Code != http.StatusNoContent {
		t.Fatalf("delete loan expected 204, got %d (%s)", rr.Code, rr.Body.String())
	}

	// FX hedge contracts
	rr = doReq(t, h, http.MethodPost, "/fx-hedge-contracts", map[string]any{
		"hedgeNo": "FX-BAD", "hedgeType": "Bogus", "currencyPair": "USD/IDR",
		"notionalAmount": "1000", "contractedRate": "15000", "settlementDate": "2026-09-30",
		"counterparty": "Bank BCA",
	}, withKey(write, "fx-bad"))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid hedgeType, got %d", rr.Code)
	}
	rr = doReq(t, h, http.MethodPost, "/fx-hedge-contracts", map[string]any{
		"hedgeNo": "FX-001", "hedgeType": "Forward", "currencyPair": "usd/idr",
		"notionalAmount": "100000", "contractedRate": "15500.5",
		"settlementDate": "2026-09-30", "counterparty": "Bank BCA",
	}, withKey(write, "fx-1"))
	if rr.Code != http.StatusCreated {
		t.Fatalf("create hedge expected 201, got %d (%s)", rr.Code, rr.Body.String())
	}
	var hedge fxHedgeContractDTO
	_ = json.Unmarshal(rr.Body.Bytes(), &hedge)
	if hedge.CurrencyPair != "USD/IDR" || hedge.ContractedRate != "15500.500000" || hedge.Status != "Active" {
		t.Fatalf("unexpected hedge: %+v", hedge)
	}
	rr = doReq(t, h, http.MethodGet, "/fx-hedge-contracts/"+hedge.ID.String(), nil, authHeaders("treasury:read"))
	if rr.Code != http.StatusOK {
		t.Fatalf("get hedge expected 200, got %d", rr.Code)
	}
	hedgeUpd := authHeaders(write)
	hedgeUpd["If-Match"] = "1"
	rr = doReq(t, h, http.MethodPut, "/fx-hedge-contracts/"+hedge.ID.String(), map[string]any{
		"hedgeType": "Forward", "currencyPair": "USD/IDR", "notionalAmount": "100000",
		"contractedRate": "15500.5", "settlementDate": "2026-09-30",
		"counterparty": "Bank BCA", "status": "Settled",
	}, hedgeUpd)
	if rr.Code != http.StatusOK {
		t.Fatalf("update hedge expected 200, got %d (%s)", rr.Code, rr.Body.String())
	}
	rr = doReq(t, h, http.MethodGet, "/fx-hedge-contracts?status=Settled", nil, authHeaders("treasury:read"))
	if rr.Code != http.StatusOK {
		t.Fatalf("list hedges expected 200, got %d", rr.Code)
	}
	hedgeDel := authHeaders(write)
	hedgeDel["If-Match"] = "2"
	rr = doReq(t, h, http.MethodDelete, "/fx-hedge-contracts/"+hedge.ID.String(), nil, hedgeDel)
	if rr.Code != http.StatusNoContent {
		t.Fatalf("delete hedge expected 204, got %d (%s)", rr.Code, rr.Body.String())
	}

	// /cash-forecast combines open forecast lines and pending payments
	arAmt, _ := platform.ParseNumeric("500.0000")
	arDate, _ := platform.ParseDate(time.Now().UTC().AddDate(0, 0, 5).Format("2006-01-02"))
	store.openLines = []treasurydb.ListOpenCashForecastLinesRow{{
		ID: uuid.New(), SourceType: "AR", SourceRef: "AR-001", Direction: "Inflow",
		Amount: arAmt, CurrencyCode: "IDR", ExpectedDate: arDate, Status: "Open", RowVersion: 1,
	}}
	payAmt, _ := platform.ParseNumeric("100.0000")
	payDate, _ := platform.ParseDate(time.Now().UTC().AddDate(0, 0, 20).Format("2006-01-02"))
	store.paymentsOverride = []treasurydb.ListPaymentsRow{{
		ID: uuid.New(), PaymentNo: "PAY-FC", PaymentType: "Outgoing",
		BankAccountID: uuid.MustParse("10000000-0000-0000-0000-000000000101"),
		Amount:        payAmt, PaymentDate: payDate, Status: "Draft", RowVersion: 1,
	}}
	rr = doReq(t, h, http.MethodGet, "/cash-forecast", nil, authHeaders("treasury:read"))
	if rr.Code != http.StatusOK {
		t.Fatalf("cash forecast expected 200, got %d (%s)", rr.Code, rr.Body.String())
	}
	var fc cashForecastResult
	_ = json.Unmarshal(rr.Body.Bytes(), &fc)
	if fc.LineCount != 1 || fc.PaymentCount != 1 || len(fc.Currencies) != 1 {
		t.Fatalf("unexpected cash forecast summary: %+v", fc)
	}
	idr := fc.Currencies[0]
	if idr.CurrencyCode != "IDR" || idr.Days30.Inflow != "500.0000" || idr.Days30.Outflow != "100.0000" || idr.Days30.Net != "400.0000" {
		t.Fatalf("unexpected IDR forecast: %+v", idr)
	}
	if idr.BySource["AR"].Inflow != "500.0000" || idr.BySource["PAYMENT"].Outflow != "100.0000" {
		t.Fatalf("unexpected bySource: %+v", idr.BySource)
	}

	// 3 events per resource family: created + updated + deleted
	if len(store.planningEvents) != 9 {
		t.Fatalf("expected 9 treasury planning events, got %d", len(store.planningEvents))
	}
	if store.planningEvents[0].EventType != "treasury.cash_forecast_line.created" ||
		store.planningEvents[8].EventType != "treasury.fx_hedge_contract.deleted" {
		t.Fatalf("unexpected event sequence: %+v", store.planningEvents)
	}
}

func TestBuildCashForecastBucketsAndSources(t *testing.T) {
	asOf := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	date := func(s string) time.Time {
		d, err := time.Parse("2006-01-02", s)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	line := func(source, direction, amt, ccy, d string) treasurydb.ListOpenCashForecastLinesRow {
		n, _ := platform.ParseNumeric(amt)
		return treasurydb.ListOpenCashForecastLinesRow{
			ID: uuid.New(), SourceType: source, SourceRef: source + "-" + d, Direction: direction,
			Amount: n, CurrencyCode: ccy, ExpectedDate: timeToPgDate(date(d)), Status: "Open", RowVersion: 1,
		}
	}
	lines := []treasurydb.ListOpenCashForecastLinesRow{
		line("PO", "Outflow", "1000", "IDR", "2026-01-20"), // days30
		line("AR", "Inflow", "2500", "IDR", "2026-02-20"),  // days60
		line("SO", "Inflow", "3000", "IDR", "2026-04-15"),  // beyond90
		line("AP", "Outflow", "200", "USD", "2026-01-10"),  // days30 USD
	}
	bankID := uuid.New()
	draftAmt, _ := platform.ParseNumeric("500")
	settledAmt, _ := platform.ParseNumeric("999")
	payments := []treasurydb.ListPaymentsRow{
		{ID: uuid.New(), PaymentType: "Incoming", BankAccountID: bankID, Amount: draftAmt,
			PaymentDate: timeToPgDate(date("2026-03-01")), Status: "Draft", RowVersion: 1},
		{ID: uuid.New(), PaymentType: "Outgoing", BankAccountID: bankID, Amount: settledAmt,
			PaymentDate: timeToPgDate(date("2026-01-05")), Status: "Settled", RowVersion: 2},
	}
	res := buildCashForecast(asOf, lines, payments, map[uuid.UUID]string{bankID: "IDR"})
	if res.AsOfDate != "2026-01-01" || res.LineCount != 4 || res.PaymentCount != 1 {
		t.Fatalf("unexpected header: %+v", res)
	}
	if len(res.Currencies) != 2 || res.Currencies[0].CurrencyCode != "IDR" || res.Currencies[1].CurrencyCode != "USD" {
		t.Fatalf("expected sorted IDR, USD currencies: %+v", res.Currencies)
	}
	idr := res.Currencies[0]
	if idr.Days30.Outflow != "1000.0000" || idr.Days30.Net != "-1000.0000" || idr.Days30.Inflow != "0.0000" {
		t.Fatalf("unexpected IDR days30: %+v", idr.Days30)
	}
	if idr.Days60.Inflow != "3000.0000" || idr.Days60.Net != "3000.0000" {
		t.Fatalf("unexpected IDR days60: %+v", idr.Days60)
	}
	if idr.Beyond90.Inflow != "3000.0000" {
		t.Fatalf("unexpected IDR beyond90: %+v", idr.Beyond90)
	}
	if idr.Total.Inflow != "6000.0000" || idr.Total.Outflow != "1000.0000" || idr.Total.Net != "5000.0000" {
		t.Fatalf("unexpected IDR total: %+v", idr.Total)
	}
	if idr.BySource["PAYMENT"].Inflow != "500.0000" || idr.BySource["PO"].Outflow != "1000.0000" ||
		idr.BySource["AR"].Inflow != "2500.0000" || idr.BySource["SO"].Inflow != "3000.0000" {
		t.Fatalf("unexpected IDR bySource: %+v", idr.BySource)
	}
	usd := res.Currencies[1]
	if usd.Days30.Outflow != "200.0000" || usd.Total.Net != "-200.0000" {
		t.Fatalf("unexpected USD forecast: %+v", usd)
	}
}

func timeToPgDate(t time.Time) pgtype.Date {
	return pgtype.Date{Time: t, Valid: true}
}
