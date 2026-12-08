package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/ar-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

func TestDunningLevelAndEndpoints(t *testing.T) {
	if repository.ComputeDunningLevel(15) != 1 || repository.ComputeDunningLevel(45) != 2 || repository.ComputeDunningLevel(90) != 3 {
		t.Fatal("dunning levels mismatch")
	}
	st := &stubStore{}
	mux := http.NewServeMux()
	NewServer(st).Register(mux)
	h := httpx.Middleware(mux)

	org := uuid.NewString()
	user := uuid.NewString()
	call := func(method, path string, body any, idem string) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		if body != nil {
			_ = json.NewEncoder(&buf).Encode(body)
		}
		req := httptest.NewRequest(method, path, &buf)
		req.Header.Set("X-Organization-Id", org)
		req.Header.Set("X-User-Id", user)
		req.Header.Set("X-Permissions", "ar:read,ar:write")
		if idem != "" {
			req.Header.Set("Idempotency-Key", idem)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	rec := call(http.MethodPost, "/dunning-runs", map[string]any{"runNo": "DUN-1", "runDate": "2026-12-08"}, "d-1")
	if rec.Code != http.StatusCreated {
		t.Fatalf("create dunning run expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}
	var run repository.DunningRunDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &run)
	if run.TotalNotices != 1 || len(run.Notices) != 1 || run.Notices[0].DunningLevel != 3 {
		t.Fatalf("unexpected dunning run: %+v", run)
	}

	if recList := call(http.MethodGet, "/dunning-runs", nil, ""); recList.Code != http.StatusOK {
		t.Fatalf("list dunning runs expected 200, got %d", recList.Code)
	}

	recSend := call(http.MethodPost, "/dunning-runs/"+run.ID+"/send", map[string]any{}, "d-send")
	if recSend.Code != http.StatusOK {
		t.Fatalf("send dunning run expected 200, got %d (%s)", recSend.Code, recSend.Body.String())
	}
	var sent repository.DunningRunDTO
	_ = json.Unmarshal(recSend.Body.Bytes(), &sent)
	if sent.Status != "Sent" {
		t.Fatalf("expected status Sent, got %s", sent.Status)
	}
}
