package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestMaintenanceNotificationsAndConvertToWO(t *testing.T) {
	store := &fakeMaintenanceStore{}
	h := newTestMux(store)

	// Report notification
	req := httptest.NewRequest(http.MethodPost, "/maintenance-notifications", strings.NewReader(`{
		"notifNo":"NTF-2026-001",
		"assetRef":"`+uuid.NewString()+`",
		"priority":"Critical",
		"symptom":"Compressor oil pressure drop"
	}`))
	authHeaders(req, "maintenance:write")
	req.Header.Set("Idempotency-Key", "ntf-1")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	var created notificationDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &created)

	// Convert to Corrective WO
	reqConv := httptest.NewRequest(http.MethodPost, "/maintenance-notifications/"+created.ID.String()+"/convert-wo", nil)
	authHeaders(reqConv, "maintenance:write")
	recConv := httptest.NewRecorder()
	h.ServeHTTP(recConv, reqConv)
	if recConv.Code != http.StatusOK || store.convertedWOs != 1 {
		t.Fatalf("expected 200 and convertedWOs=1, got %d: %s", recConv.Code, recConv.Body.String())
	}
	var conv map[string]any
	_ = json.Unmarshal(recConv.Body.Bytes(), &conv)
	if conv["status"] != "Converted" || conv["woNo"] != "MWO-NTF-2026-001" {
		t.Fatalf("unexpected conversion response: %v", conv)
	}

	// Re-converting fails with 409
	reqRe := httptest.NewRequest(http.MethodPost, "/maintenance-notifications/"+created.ID.String()+"/convert-wo", nil)
	authHeaders(reqRe, "maintenance:write")
	recRe := httptest.NewRecorder()
	h.ServeHTTP(recRe, reqRe)
	if recRe.Code != http.StatusConflict {
		t.Fatalf("expected 409 on double convert, got %d", recRe.Code)
	}
}
