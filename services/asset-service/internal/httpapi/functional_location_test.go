package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestFunctionalLocationsCRUDAndValidation(t *testing.T) {
	store := &fakeAssetStore{}
	h := newTestMux(store)

	// Invalid status rejected
	reqBad := httptest.NewRequest(http.MethodPost, "/functional-locations", strings.NewReader(`{"code":"FL-01","name":"Building A","status":"Broken"}`))
	authHeaders(reqBad, "asset:write")
	recBad := httptest.NewRecorder()
	h.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid status, got %d", recBad.Code)
	}

	// Valid create
	req := httptest.NewRequest(http.MethodPost, "/functional-locations", strings.NewReader(`{"code":"FL-HQ-01","name":"Headquarters Tower A"}`))
	authHeaders(req, "asset:write")
	req.Header.Set("Idempotency-Key", "fl-1")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create functional location expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}
	var created functionalLocationDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	if created.Code != "FL-HQ-01" || created.Status != "Active" {
		t.Fatalf("unexpected created location: %+v", created)
	}

	// List
	reqList := httptest.NewRequest(http.MethodGet, "/functional-locations", nil)
	authHeaders(reqList, "asset:read")
	reqList.Header.Set("X-Organization-Id", uuid.NewString())
	recList := httptest.NewRecorder()
	h.ServeHTTP(recList, reqList)
	if recList.Code != http.StatusOK || len(store.locs) != 1 {
		t.Fatalf("expected 200 and 1 location, got %d count=%d", recList.Code, len(store.locs))
	}
}
