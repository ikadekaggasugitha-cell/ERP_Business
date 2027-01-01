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

func TestARCreditManagement(t *testing.T) {
	st := &stubStore{openAR: "400.0000"}
	mux := http.NewServeMux()
	NewServer(st).Register(mux)
	h := httpx.Middleware(mux)

	org := uuid.NewString()
	user := uuid.NewString()
	customer := uuid.NewString()
	call := func(method, path string, body any, perms, ifMatch string) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		if body != nil {
			_ = json.NewEncoder(&buf).Encode(body)
		}
		req := httptest.NewRequest(method, path, &buf)
		req.Header.Set("X-Organization-Id", org)
		req.Header.Set("X-User-Id", user)
		req.Header.Set("X-Permissions", perms)
		if ifMatch != "" {
			req.Header.Set("If-Match", ifMatch)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	rw := "ar:read,ar:write"

	// Credit account: validation, create, duplicate, list, get, update
	if rec := call(http.MethodPost, "/credit-accounts", map[string]any{
		"customerId": customer, "creditLimit": "-5",
	}, rw, ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("negative credit limit expected 400, got %d", rec.Code)
	}
	if rec := call(http.MethodPost, "/credit-accounts", map[string]any{
		"customerId": customer, "creditLimit": "1000", "riskCategory": "Bogus",
	}, rw, ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid risk category expected 400, got %d", rec.Code)
	}
	recCreate := call(http.MethodPost, "/credit-accounts", map[string]any{
		"customerId": customer, "creditControlArea": "ID01", "creditLimit": "1000", "currencyCode": "IDR", "riskCategory": "Medium",
	}, rw, "")
	if recCreate.Code != http.StatusCreated {
		t.Fatalf("create credit account expected 201, got %d body=%s", recCreate.Code, recCreate.Body.String())
	}
	var acc struct {
		ID          string `json:"id"`
		CreditLimit string `json:"creditLimit"`
		RowVersion  int32  `json:"rowVersion"`
		Status      string `json:"status"`
	}
	_ = json.Unmarshal(recCreate.Body.Bytes(), &acc)
	if acc.CreditLimit != "1000.0000" || acc.Status != "Active" || acc.RowVersion != 1 {
		t.Fatalf("unexpected credit account: %+v", acc)
	}
	if rec := call(http.MethodPost, "/credit-accounts", map[string]any{
		"customerId": customer, "creditControlArea": "ID01", "creditLimit": "1000",
	}, rw, ""); rec.Code != http.StatusConflict {
		t.Fatalf("duplicate credit account expected 409, got %d body=%s", rec.Code, rec.Body.String())
	}
	if rec := call(http.MethodGet, "/credit-accounts?customerId="+customer, nil, "ar:read", ""); rec.Code != http.StatusOK {
		t.Fatalf("list credit accounts expected 200, got %d", rec.Code)
	}
	if rec := call(http.MethodGet, "/credit-accounts/"+acc.ID, nil, "ar:read", ""); rec.Code != http.StatusOK {
		t.Fatalf("get credit account expected 200, got %d", rec.Code)
	}
	if rec := call(http.MethodPut, "/credit-accounts/"+acc.ID, map[string]any{
		"creditLimit": "2000", "riskCategory": "High", "status": "Active",
	}, rw, ""); rec.Code != http.StatusPreconditionRequired {
		t.Fatalf("update account without If-Match expected 428, got %d", rec.Code)
	}
	recUpd := call(http.MethodPut, "/credit-accounts/"+acc.ID, map[string]any{
		"creditLimit": "2000", "riskCategory": "High", "status": "Active",
	}, rw, `"1"`)
	if recUpd.Code != http.StatusOK {
		t.Fatalf("update credit account expected 200, got %d body=%s", recUpd.Code, recUpd.Body.String())
	}

	// Blocked document + exposure + release requiring credit:release
	docID := uuid.NewString()
	recDoc := call(http.MethodPost, "/credit-blocked-documents", map[string]any{
		"customerId": customer, "creditControlArea": "ID01", "documentType": "SalesOrder",
		"documentId": docID, "documentNo": "SO-2026-777", "exposureAmount": "300", "blockReason": "Credit limit exceeded",
	}, rw, "")
	if recDoc.Code != http.StatusCreated {
		t.Fatalf("create blocked doc expected 201, got %d body=%s", recDoc.Code, recDoc.Body.String())
	}
	var doc struct {
		ID         string `json:"id"`
		Status     string `json:"status"`
		RowVersion int32  `json:"rowVersion"`
	}
	_ = json.Unmarshal(recDoc.Body.Bytes(), &doc)
	if doc.Status != "Blocked" || doc.RowVersion != 1 {
		t.Fatalf("unexpected blocked doc: %+v", doc)
	}
	recExp := call(http.MethodGet, "/credit-accounts/"+acc.ID+"/exposure", nil, "ar:read", "")
	if recExp.Code != http.StatusOK {
		t.Fatalf("exposure expected 200, got %d body=%s", recExp.Code, recExp.Body.String())
	}
	var exp struct {
		OpenAR          string `json:"openAr"`
		BlockedExposure string `json:"blockedExposure"`
		TotalExposure   string `json:"totalExposure"`
		AvailableCredit string `json:"availableCredit"`
	}
	_ = json.Unmarshal(recExp.Body.Bytes(), &exp)
	if exp.OpenAR != "400.0000" || exp.BlockedExposure != "300.0000" || exp.TotalExposure != "700.0000" || exp.AvailableCredit != "1300.0000" {
		t.Fatalf("unexpected exposure: %+v", exp)
	}
	if rec := call(http.MethodGet, "/credit-blocked-documents?status=Blocked", nil, "ar:read", ""); rec.Code != http.StatusOK {
		t.Fatalf("list blocked docs expected 200, got %d", rec.Code)
	}
	if rec := call(http.MethodPost, "/credit-blocked-documents/"+doc.ID+"/release", nil, rw, `"1"`); rec.Code != http.StatusForbidden {
		t.Fatalf("release without credit:release expected 403, got %d", rec.Code)
	}
	recRel := call(http.MethodPost, "/credit-blocked-documents/"+doc.ID+"/release", nil, "credit:release", `"1"`)
	if recRel.Code != http.StatusOK {
		t.Fatalf("release expected 200, got %d body=%s", recRel.Code, recRel.Body.String())
	}
	var rel struct {
		Status     string `json:"status"`
		RowVersion int32  `json:"rowVersion"`
	}
	_ = json.Unmarshal(recRel.Body.Bytes(), &rel)
	if rel.Status != "Released" || rel.RowVersion != 2 {
		t.Fatalf("unexpected release result: %+v", rel)
	}
	if rec := call(http.MethodPost, "/credit-blocked-documents/"+doc.ID+"/release", nil, "credit:release", `"2"`); rec.Code != http.StatusConflict {
		t.Fatalf("re-release expected 409, got %d", rec.Code)
	}
}
