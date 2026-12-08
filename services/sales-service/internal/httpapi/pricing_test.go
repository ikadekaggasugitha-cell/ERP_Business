package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/sales-service/internal/repository"
)

func TestPricingConditionsAndCreditLimitCheck(t *testing.T) {
	store := newMemSalesStore()
	router := NewRouter(store, nil)
	orgID := uuid.NewString()
	userID := uuid.NewString()
	custBlocked := uuid.New()
	itemID := uuid.NewString()

	call := func(method, path string, body any, idem, ifMatch string) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		if body != nil {
			_ = json.NewEncoder(&buf).Encode(body)
		}
		req := httptest.NewRequest(method, path, &buf)
		req.Header.Set("X-Organization-Id", orgID)
		req.Header.Set("X-User-Id", userID)
		req.Header.Set("X-Permissions", "sales:read,sales:write")
		req.Header.Set("Content-Type", "application/json")
		if idem != "" {
			req.Header.Set("Idempotency-Key", idem)
		}
		if ifMatch != "" {
			req.Header.Set("If-Match", ifMatch)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	// 1. Create Discount 10% (priority 10) and Tax 11% (priority 20)
	if rec := call(http.MethodPost, "/pricing-conditions", map[string]any{
		"code": "DISC10", "name": "Volume Discount 10%", "conditionType": "DISCOUNT_PCT", "minQty": "5", "value": "10", "priority": 10,
	}, "pc-1", ""); rec.Code != http.StatusCreated {
		t.Fatalf("create discount condition expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}
	if rec := call(http.MethodPost, "/pricing-conditions", map[string]any{
		"code": "PPN11", "name": "PPN 11%", "conditionType": "TAX_PCT", "minQty": "0", "value": "11", "priority": 20,
	}, "pc-2", ""); rec.Code != http.StatusCreated {
		t.Fatalf("create tax condition expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 2. Preview pricing: 10 * 1000 = 10000; 10% discount = 1000; 11% tax on 9000 = 990; net = 9990
	recPrev := call(http.MethodPost, "/sales-orders/price-preview", map[string]any{
		"customerId": custBlocked.String(),
		"orderDate":  "2026-12-08",
		"lines":      []map[string]any{{"lineNo": 1, "itemId": itemID, "orderQty": "10.0000", "unitPrice": "1000.0000"}},
	}, "", "")
	if recPrev.Code != http.StatusOK {
		t.Fatalf("price preview expected 200, got %d (%s)", recPrev.Code, recPrev.Body.String())
	}
	var prev repository.PricePreviewResult
	_ = json.Unmarshal(recPrev.Body.Bytes(), &prev)
	if prev.GrossTotal != "10000.0000" || prev.DiscountTotal != "1000.0000" || prev.TaxTotal != "990.0000" || prev.NetTotal != "9990.0000" {
		t.Fatalf("unexpected price preview totals: %+v", prev)
	}

	// 3. Create SO for credit-blocked customer, confirm blocked (422), then override (200)
	store.creditBlockedBy[custBlocked] = true
	recSO := call(http.MethodPost, "/sales-orders", map[string]any{
		"soNo": "SO-CR-1", "customerId": custBlocked.String(), "orderDate": "2026-12-08", "currencyCode": "IDR", "totalAmount": "9990.0000",
		"lines": []map[string]any{{"lineNo": 1, "itemId": itemID, "orderQty": "10.0000", "unitPrice": "1000.0000", "discountAmount": "1000.0000", "taxAmount": "990.0000", "netAmount": "9990.0000"}},
	}, "so-cr-1", "")
	if recSO.Code != http.StatusCreated {
		t.Fatalf("create SO expected 201, got %d (%s)", recSO.Code, recSO.Body.String())
	}
	var so soDetailResp
	_ = json.Unmarshal(recSO.Body.Bytes(), &so)

	if recBlock := call(http.MethodPost, "/sales-orders/"+so.ID+"/confirm", map[string]any{}, "conf-1", "1"); recBlock.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 CREDIT_LIMIT_EXCEEDED, got %d (%s)", recBlock.Code, recBlock.Body.String())
	}
	recOverride := call(http.MethodPost, "/sales-orders/"+so.ID+"/confirm", map[string]any{"overrideCredit": true}, "conf-2", "1")
	if recOverride.Code != http.StatusOK {
		t.Fatalf("expected 200 on credit override, got %d (%s)", recOverride.Code, recOverride.Body.String())
	}
	var confirmed soDetailResp
	_ = json.Unmarshal(recOverride.Body.Bytes(), &confirmed)
	if confirmed.CreditCheckStatus != "Override" {
		t.Fatalf("creditCheckStatus = %s, want Override", confirmed.CreditCheckStatus)
	}
}
