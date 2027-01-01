package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestMaintenanceMeasuringPoints(t *testing.T) {
	store := &fakeMaintenanceStore{}
	h := newTestMux(store)
	assetID := uuid.NewString()

	post := func(path, body, perms, key string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		authHeaders(req, perms)
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	// Validation & RBAC
	if rec := post("/measuring-points", `{"code":"MP-1","name":"Engine Hours","assetRef":"`+assetID+`"}`, "maintenance:read", ""); rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without write, got %d", rec.Code)
	}
	if rec := post("/measuring-points", `{"code":"MP-1","name":"Engine Hours","assetRef":"`+assetID+`","pointType":"Bogus"}`, "maintenance:write", ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 invalid pointType, got %d", rec.Code)
	}

	rec := post("/measuring-points", `{"code":"MP-1","name":"Engine Hours","assetRef":"`+assetID+`","pointType":"MachineHours"}`, "maintenance:write", "mp-1")
	if rec.Code != http.StatusCreated {
		t.Fatalf("create measuring point expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}
	var point struct {
		ID           string `json:"id"`
		Unit         string `json:"unit"`
		CurrentValue string `json:"currentValue"`
		RowVersion   int32  `json:"rowVersion"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &point)
	if point.Unit != "h" || point.CurrentValue != "0.0000" || point.RowVersion != 1 {
		t.Fatalf("unexpected point: %+v", point)
	}

	// First reading 120.5 -> delta 120.5
	rec = post("/measuring-points/"+point.ID+"/readings", `{"readingValue":"120.5000","readingAt":"2026-01-10T08:00:00Z","notes":"shift 1"}`, "maintenance:write", "rd-1")
	if rec.Code != http.StatusCreated {
		t.Fatalf("record reading expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}
	var rd struct {
		ReadingValue string `json:"readingValue"`
		DeltaValue   string `json:"deltaValue"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &rd)
	if rd.ReadingValue != "120.5000" || rd.DeltaValue != "120.5000" {
		t.Fatalf("unexpected reading: %+v", rd)
	}
	// Decrease rejected 422
	if rec := post("/measuring-points/"+point.ID+"/readings", `{"readingValue":"100"}`, "maintenance:write", ""); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("decreasing reading expected 422, got %d (%s)", rec.Code, rec.Body.String())
	}
	// Second reading 200 -> delta 79.5
	rec = post("/measuring-points/"+point.ID+"/readings", `{"readingValue":"200"}`, "maintenance:write", "rd-2")
	if rec.Code != http.StatusCreated {
		t.Fatalf("record reading 2 expected 201, got %d", rec.Code)
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &rd)
	if rd.DeltaValue != "79.5000" {
		t.Fatalf("expected delta 79.5000, got %+v", rd)
	}

	req := httptest.NewRequest(http.MethodGet, "/measuring-points/"+point.ID, nil)
	authHeaders(req, "maintenance:read")
	recGet := httptest.NewRecorder()
	h.ServeHTTP(recGet, req)
	_ = json.Unmarshal(recGet.Body.Bytes(), &point)
	if point.CurrentValue != "200.0000" || point.RowVersion != 3 {
		t.Fatalf("expected point current 200.0000 v3, got %+v", point)
	}

	req = httptest.NewRequest(http.MethodGet, "/measuring-points?assetRef="+assetID, nil)
	authHeaders(req, "maintenance:read")
	recList := httptest.NewRecorder()
	h.ServeHTTP(recList, req)
	if recList.Code != http.StatusOK {
		t.Fatalf("list measuring points expected 200, got %d", recList.Code)
	}
	req = httptest.NewRequest(http.MethodGet, "/measuring-points/"+point.ID+"/readings", nil)
	authHeaders(req, "maintenance:read")
	recRead := httptest.NewRecorder()
	h.ServeHTTP(recRead, req)
	if recRead.Code != http.StatusOK {
		t.Fatalf("list readings expected 200, got %d", recRead.Code)
	}
	if len(store.outbox) != 3 {
		t.Fatalf("expected 3 outbox events (1 point + 2 readings), got %d", len(store.outbox))
	}
	if store.outbox[2].EventType != "maintenance.measurement_reading.recorded" {
		t.Fatalf("unexpected event type %s", store.outbox[2].EventType)
	}
}
