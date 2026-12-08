package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/hr-service/internal/repository"
)

func TestExpenseClaimSubmitApproveAndReimburse(t *testing.T) {
	store := newMemHRStore()
	h := NewRouter(store, nil)

	orgID := uuid.NewString()
	actor := uuid.NewString()

	// Seed employee first
	empReq := httptest.NewRequest(http.MethodPost, "/employees", bytes.NewBufferString(`{"employeeNo":"EMP-EX-1","fullName":"Dina Travel","hireDate":"2026-01-01"}`))
	empReq.Header.Set("X-Organization-Id", orgID)
	empReq.Header.Set("X-User-Id", actor)
	empReq.Header.Set("X-Permissions", "hr:write")
	empRec := httptest.NewRecorder()
	h.ServeHTTP(empRec, empReq)
	if empRec.Code != http.StatusCreated {
		t.Fatalf("create employee expected 201, got %d (%s)", empRec.Code, empRec.Body.String())
	}
	var emp repository.EmployeeDTO
	_ = json.Unmarshal(empRec.Body.Bytes(), &emp)

	doClaim := func(method, path, body, key string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		r.Header.Set("X-Organization-Id", orgID)
		r.Header.Set("X-User-Id", actor)
		r.Header.Set("X-Permissions", "hr:read,hr:write")
		if key != "" {
			r.Header.Set("Idempotency-Key", key)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	// Submit expense claim
	rec := doClaim(http.MethodPost, "/expense-claims", `{"claimNo":"EXP-2026-001","employeeId":"`+emp.ID.String()+`","claimDate":"2026-12-01","category":"Travel","description":"Flight JKT-SUB","amount":"1850000","currencyCode":"IDR","receiptRef":"INV-GARUDA-99"}`, "exp-1")
	if rec.Code != http.StatusCreated {
		t.Fatalf("create claim expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}
	var claim repository.ExpenseClaimDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &claim)

	// Reimburse before Approve fails 409
	if recEarly := doClaim(http.MethodPost, "/expense-claims/"+claim.ID.String()+"/reimburse", "", ""); recEarly.Code != http.StatusConflict {
		t.Fatalf("expected 409 before approve, got %d", recEarly.Code)
	}

	// Approve -> Reimburse
	if recApp := doClaim(http.MethodPost, "/expense-claims/"+claim.ID.String()+"/approve", "", ""); recApp.Code != http.StatusOK {
		t.Fatalf("approve expected 200, got %d (%s)", recApp.Code, recApp.Body.String())
	}
	recReimb := doClaim(http.MethodPost, "/expense-claims/"+claim.ID.String()+"/reimburse", "", "")
	if recReimb.Code != http.StatusOK || store.reimbursedEvs != 1 {
		t.Fatalf("reimburse expected 200 & event emitted, got %d ev=%d", recReimb.Code, store.reimbursedEvs)
	}
}
