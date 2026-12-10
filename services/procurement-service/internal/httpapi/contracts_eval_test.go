package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

func TestOutlineAgreementsAndSupplierEvaluation(t *testing.T) {
	store := newFakePOStore()
	mux := http.NewServeMux()
	NewServer(store).Register(mux)
	h := httpx.Middleware(mux)

	orgID := uuid.NewString()
	userID := uuid.NewString()
	vendorID := uuid.NewString()
	rw := "procurement:read,procurement:write"

	doReq := func(method, path string, body any, idem string) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		if body != nil {
			_ = json.NewEncoder(&buf).Encode(body)
		}
		req := httptest.NewRequest(method, path, &buf)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Organization-Id", orgID)
		req.Header.Set("X-User-Id", userID)
		req.Header.Set("X-Permissions", rw)
		if idem != "" {
			req.Header.Set("Idempotency-Key", idem)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	// Create Outline Agreement
	recAg := doReq(http.MethodPost, "/outline-agreements", map[string]any{
		"agreementNo": "OA-2026-01", "vendorId": vendorID, "agreementType": "Contract",
		"validFrom": "2026-01-01", "validTo": "2026-12-31", "targetValue": "1000000", "currencyCode": "IDR",
	}, "oa-1")
	if recAg.Code != http.StatusCreated {
		t.Fatalf("create agreement expected 201, got %d (%s)", recAg.Code, recAg.Body.String())
	}
	var ag outlineAgreementDTO
	_ = json.Unmarshal(recAg.Body.Bytes(), &ag)

	// Consume 600k -> Active, Remaining 400k
	recCon := doReq(http.MethodPost, "/outline-agreements/"+ag.ID+"/consume", map[string]any{"amount": "600000"}, "")
	if recCon.Code != http.StatusOK {
		t.Fatalf("consume expected 200, got %d (%s)", recCon.Code, recCon.Body.String())
	}
	// Over-consume 500k -> 422 AGREEMENT_EXCEEDED
	recOver := doReq(http.MethodPost, "/outline-agreements/"+ag.ID+"/consume", map[string]any{"amount": "500000"}, "")
	if recOver.Code != http.StatusUnprocessableEntity {
		t.Fatalf("over-consume expected 422, got %d (%s)", recOver.Code, recOver.Body.String())
	}

	// Supplier Evaluation: 90*0.4 + 80*0.35 + 100*0.25 = 36 + 28 + 25 = 89.00 (Grade A)
	recEv := doReq(http.MethodPost, "/supplier-evaluations", map[string]any{
		"vendorId": vendorID, "evalPeriod": "2026-Q4",
		"otdScore": "90", "qualityScore": "80", "priceScore": "100",
	}, "ev-1")
	if recEv.Code != http.StatusCreated {
		t.Fatalf("eval expected 201, got %d (%s)", recEv.Code, recEv.Body.String())
	}
	var ev supplierEvalDTO
	_ = json.Unmarshal(recEv.Body.Bytes(), &ev)
	if ev.OverallScore != "89.00" || ev.Grade != "A" {
		t.Fatalf("unexpected score/grade: %+v", ev)
	}
}
