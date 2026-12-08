package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

func TestRFQQuotesAndAwardCreatesPO(t *testing.T) {
	store := newFakePOStore()
	mux := http.NewServeMux()
	NewServer(store).Register(mux)
	handler := httpx.Middleware(mux)

	orgID := uuid.NewString()
	userID := uuid.NewString()
	vendorA := uuid.NewString()
	vendorB := uuid.NewString()
	itemID := uuid.NewString()
	rw := "procurement:read,procurement:write"

	rec := doPOReq(t, handler, http.MethodPost, "/rfqs", orgID, userID, rw, map[string]string{"Idempotency-Key": "rfq-1"}, map[string]any{
		"rfqNo": "RFQ-2026-001", "title": "Server Rack Procurement", "deadlineDate": "2026-12-31",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create RFQ expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}
	var created rfqDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &created)

	// Two vendor quotes
	for _, qt := range []map[string]any{
		{"vendorId": vendorA, "itemId": itemID, "quotedQty": "5", "quotedUnitPrice": "1200000", "leadTimeDays": 7},
		{"vendorId": vendorB, "itemId": itemID, "quotedQty": "5", "quotedUnitPrice": "1050000", "leadTimeDays": 5},
	} {
		recQ := doPOReq(t, handler, http.MethodPost, "/rfqs/"+created.ID+"/quotes", orgID, userID, rw, nil, qt)
		if recQ.Code != http.StatusCreated {
			t.Fatalf("add quote expected 201, got %d (%s)", recQ.Code, recQ.Body.String())
		}
	}

	// Award cheaper vendorB -> creates PO & transitions RFQ to Awarded
	recAward := doPOReq(t, handler, http.MethodPost, "/rfqs/"+created.ID+"/award", orgID, userID, rw, nil, map[string]any{
		"vendorId": vendorB, "poNo": "PO-FROM-RFQ-001", "currencyCode": "IDR",
	})
	if recAward.Code != http.StatusOK {
		t.Fatalf("award RFQ expected 200, got %d (%s)", recAward.Code, recAward.Body.String())
	}
	var awarded rfqDTO
	_ = json.Unmarshal(recAward.Body.Bytes(), &awarded)
	if awarded.Status != "Awarded" || awarded.AwardedPoID == "" || len(store.pos) != 1 {
		t.Fatalf("expected Awarded + Draft PO created, got %+v pos=%d", awarded, len(store.pos))
	}

	// Re-awarding an Awarded RFQ returns 409
	recRe := doPOReq(t, handler, http.MethodPost, "/rfqs/"+created.ID+"/award", orgID, userID, rw, nil, map[string]any{"vendorId": vendorA})
	if recRe.Code != http.StatusConflict {
		t.Fatalf("expected 409 re-award, got %d", recRe.Code)
	}
}
