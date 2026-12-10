package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/ap-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

func TestAPPaymentRunLifecycle(t *testing.T) {
	st := &stubStore{}
	mux := http.NewServeMux()
	NewServer(st).Register(mux)
	h := httpx.Middleware(mux)

	org := uuid.NewString()
	maker := uuid.NewString()
	approver := uuid.NewString()
	callAs := func(actor, method, path string, body any, idem, ifMatch string) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		if body != nil {
			_ = json.NewEncoder(&buf).Encode(body)
		}
		req := httptest.NewRequest(method, path, &buf)
		req.Header.Set("X-Organization-Id", org)
		req.Header.Set("X-User-Id", actor)
		req.Header.Set("X-Permissions", "ap:read,ap:write,ap:approve")
		if idem != "" {
			req.Header.Set("Idempotency-Key", idem)
		}
		if ifMatch != "" {
			req.Header.Set("If-Match", ifMatch)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	// 1. Create Proposal
	rec := callAs(maker, http.MethodPost, "/payment-runs", map[string]any{"runNo": "F110-1", "dueDateCutoff": "2026-12-15"}, "pr-1", "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("create payment run expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}
	var run repository.PaymentRunDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &run)
	if run.Status != "Proposal" || len(run.Items) != 1 || run.InvoiceCount != 1 {
		t.Fatalf("unexpected proposal: %+v", run)
	}

	// 2. Toggle item off & back on
	recTog := callAs(maker, http.MethodPatch, "/payment-runs/"+run.ID+"/items/"+run.Items[0].ID, map[string]any{"selected": false}, "", "")
	if recTog.Code != http.StatusOK {
		t.Fatalf("toggle off expected 200, got %d", recTog.Code)
	}
	_ = json.Unmarshal(recTog.Body.Bytes(), &run)
	if run.InvoiceCount != 0 || run.TotalAmount != "0.0000" {
		t.Fatalf("expected 0 count after deselect, got %+v", run)
	}

	recTogOn := callAs(maker, http.MethodPatch, "/payment-runs/"+run.ID+"/items/"+run.Items[0].ID, map[string]any{"selected": true}, "", "")
	if recTogOn.Code != http.StatusOK {
		t.Fatalf("toggle on expected 200, got %d", recTogOn.Code)
	}
	_ = json.Unmarshal(recTogOn.Body.Bytes(), &run)

	// 3a. SoD: maker cannot approve own payment run -> 403 SOD_VIOLATION
	recSelfApp := callAs(maker, http.MethodPost, "/payment-runs/"+run.ID+"/approve", map[string]any{}, "pr-self", "3")
	if recSelfApp.Code != http.StatusForbidden {
		t.Fatalf("self-approve expected 403 SoD, got %d (%s)", recSelfApp.Code, recSelfApp.Body.String())
	}

	// 3b. Distinct approver approves -> 200, then Execute -> 200, then Export BI-FAST CSV -> 200
	recApp := callAs(approver, http.MethodPost, "/payment-runs/"+run.ID+"/approve", map[string]any{}, "pr-app", "3")
	if recApp.Code != http.StatusOK {
		t.Fatalf("approve expected 200, got %d (%s)", recApp.Code, recApp.Body.String())
	}
	_ = json.Unmarshal(recApp.Body.Bytes(), &run)
	if run.Status != "Approved" {
		t.Fatalf("expected Approved, got %s", run.Status)
	}

	recExec := callAs(approver, http.MethodPost, "/payment-runs/"+run.ID+"/execute", map[string]any{}, "pr-exec", "4")
	if recExec.Code != http.StatusOK {
		t.Fatalf("execute expected 200, got %d (%s)", recExec.Code, recExec.Body.String())
	}
	_ = json.Unmarshal(recExec.Body.Bytes(), &run)
	if run.Status != "Executed" {
		t.Fatalf("expected Executed, got %s", run.Status)
	}

	recCsv := callAs(approver, http.MethodGet, "/payment-runs/"+run.ID+"/export-bank", nil, "", "")
	if recCsv.Code != http.StatusOK || !strings.Contains(recCsv.Header().Get("Content-Type"), "text/csv") {
		t.Fatalf("export-bank expected 200 CSV, got %d %s", recCsv.Code, recCsv.Header().Get("Content-Type"))
	}
	csvBody := recCsv.Body.String()
	if !strings.Contains(csvBody, "RunNo,VendorID,InvoiceNo") || !strings.Contains(csvBody, "F110-1") || !strings.Contains(csvBody, "BILL-100") {
		t.Fatalf("unexpected CSV content: %s", csvBody)
	}
}
