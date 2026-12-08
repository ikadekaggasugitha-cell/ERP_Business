package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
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
	user := uuid.NewString()
	call := func(method, path string, body any, idem, ifMatch string) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		if body != nil {
			_ = json.NewEncoder(&buf).Encode(body)
		}
		req := httptest.NewRequest(method, path, &buf)
		req.Header.Set("X-Organization-Id", org)
		req.Header.Set("X-User-Id", user)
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
	rec := call(http.MethodPost, "/payment-runs", map[string]any{"runNo": "F110-1", "dueDateCutoff": "2026-12-15"}, "pr-1", "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("create payment run expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}
	var run repository.PaymentRunDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &run)
	if run.Status != "Proposal" || len(run.Items) != 1 || run.InvoiceCount != 1 {
		t.Fatalf("unexpected proposal: %+v", run)
	}

	// 2. Toggle item off & back on
	recTog := call(http.MethodPatch, "/payment-runs/"+run.ID+"/items/"+run.Items[0].ID, map[string]any{"selected": false}, "", "")
	if recTog.Code != http.StatusOK {
		t.Fatalf("toggle off expected 200, got %d", recTog.Code)
	}
	_ = json.Unmarshal(recTog.Body.Bytes(), &run)
	if run.InvoiceCount != 0 || run.TotalAmount != "0.0000" {
		t.Fatalf("expected 0 count after deselect, got %+v", run)
	}

	recTogOn := call(http.MethodPatch, "/payment-runs/"+run.ID+"/items/"+run.Items[0].ID, map[string]any{"selected": true}, "", "")
	if recTogOn.Code != http.StatusOK {
		t.Fatalf("toggle on expected 200, got %d", recTogOn.Code)
	}
	_ = json.Unmarshal(recTogOn.Body.Bytes(), &run)

	// 3. Approve then Execute
	recApp := call(http.MethodPost, "/payment-runs/"+run.ID+"/approve", map[string]any{}, "pr-app", "3")
	if recApp.Code != http.StatusOK {
		t.Fatalf("approve expected 200, got %d (%s)", recApp.Code, recApp.Body.String())
	}
	_ = json.Unmarshal(recApp.Body.Bytes(), &run)
	if run.Status != "Approved" {
		t.Fatalf("expected Approved, got %s", run.Status)
	}

	recExec := call(http.MethodPost, "/payment-runs/"+run.ID+"/execute", map[string]any{}, "pr-exec", "4")
	if recExec.Code != http.StatusOK {
		t.Fatalf("execute expected 200, got %d (%s)", recExec.Code, recExec.Body.String())
	}
	_ = json.Unmarshal(recExec.Body.Bytes(), &run)
	if run.Status != "Executed" {
		t.Fatalf("expected Executed, got %s", run.Status)
	}
}
