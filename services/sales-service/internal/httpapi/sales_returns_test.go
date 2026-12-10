package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
)

func TestSalesReturnsSoDAndAatpCheck(t *testing.T) {
	store := newMemSalesStore()
	h := NewRouter(store, nil)

	orgID := uuid.NewString()
	makerID := uuid.NewString()
	checkerID := uuid.NewString()
	custID := uuid.NewString()
	itemID := uuid.NewString()

	call := func(method, path, userID string, body any, perms string) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		if body != nil {
			_ = json.NewEncoder(&buf).Encode(body)
		}
		req := httptest.NewRequest(method, path, &buf)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Organization-Id", orgID)
		req.Header.Set("X-User-Id", userID)
		req.Header.Set("X-Permissions", perms)
		req.Header.Set("Idempotency-Key", uuid.NewString())
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	// 1. Create RMA by maker -> maker cannot approve (403 SOD_VIOLATION) -> checker approves (200) -> complete (200)
	recRma := call(http.MethodPost, "/sales-returns", makerID, map[string]any{
		"rmaNo": "RMA-2612-01", "customerId": custID, "returnType": "CreditMemo",
		"reason": "Damaged in transit", "taxInvoiceNo": "010.000-26.00000001", "totalAmount": "250000",
	}, "sales:read,sales:write")
	if recRma.Code != http.StatusCreated {
		t.Fatalf("create RMA expected 201, got %d (%s)", recRma.Code, recRma.Body.String())
	}
	var rma struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	_ = json.Unmarshal(recRma.Body.Bytes(), &rma)

	recSelfApp := call(http.MethodPost, "/sales-returns/"+rma.ID+"/approve", makerID, nil, "sales:write")
	if recSelfApp.Code != http.StatusForbidden {
		t.Fatalf("self-approve RMA expected 403 SoD, got %d (%s)", recSelfApp.Code, recSelfApp.Body.String())
	}

	recCheckerApp := call(http.MethodPost, "/sales-returns/"+rma.ID+"/approve", checkerID, nil, "sales:write")
	if recCheckerApp.Code != http.StatusOK {
		t.Fatalf("checker approve expected 200, got %d (%s)", recCheckerApp.Code, recCheckerApp.Body.String())
	}
	recComp := call(http.MethodPost, "/sales-returns/"+rma.ID+"/complete", checkerID, nil, "sales:write")
	if recComp.Code != http.StatusOK {
		t.Fatalf("complete RMA expected 200, got %d", recComp.Code)
	}

	// 2. aATP Backorder Check across 2 Draft SOs competing for 10 units of itemID (SO-1 wants 6 -> FullATP, SO-2 wants 8 -> PartialATP alloc 4 backorder 4)
	call(http.MethodPost, "/sales-orders", makerID, map[string]any{
		"soNo": "SO-ATP-1", "customerId": custID, "orderDate": "2026-12-01", "currencyCode": "IDR", "totalAmount": "600",
		"lines": []map[string]any{{"lineNo": 1, "itemId": itemID, "orderQty": "6", "unitPrice": "100"}},
	}, "sales:write")
	call(http.MethodPost, "/sales-orders", makerID, map[string]any{
		"soNo": "SO-ATP-2", "customerId": custID, "orderDate": "2026-12-02", "currencyCode": "IDR", "totalAmount": "800",
		"lines": []map[string]any{{"lineNo": 1, "itemId": itemID, "orderQty": "8", "unitPrice": "100"}},
	}, "sales:write")

	recAtp := call(http.MethodPost, "/sales-orders/aatp-check", makerID, map[string]any{
		"availableStock": map[string]string{itemID: "10"},
	}, "sales:read")
	if recAtp.Code != http.StatusOK {
		t.Fatalf("aatp-check expected 200, got %d (%s)", recAtp.Code, recAtp.Body.String())
	}
	var atp struct {
		EvaluatedOrders int              `json:"evaluatedOrders"`
		BackorderOrders int              `json:"backorderOrders"`
		Data            []map[string]any `json:"data"`
	}
	_ = json.Unmarshal(recAtp.Body.Bytes(), &atp)
	if atp.EvaluatedOrders != 2 || atp.BackorderOrders != 1 {
		t.Fatalf("unexpected aATP counts: %+v", atp)
	}
	if atp.Data[0]["atpStatus"] != "FullATP" || atp.Data[1]["atpStatus"] != "PartialATP" || atp.Data[1]["backorderQty"] != "4.0000" {
		t.Fatalf("unexpected aATP allocation: %+v", atp.Data)
	}
}
