package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestAssetEquipmentBOM(t *testing.T) {
	store := &fakeAssetStore{}
	h := newTestMux(store)
	parentID := uuid.NewString()
	compID := uuid.NewString()

	// RBAC: read cannot write
	reqDenied := httptest.NewRequest(http.MethodPost, "/equipment-boms", strings.NewReader(`{"parentAssetId":"`+parentID+`","bomNo":"BOM-1"}`))
	authHeaders(reqDenied, "asset:read")
	recDenied := httptest.NewRecorder()
	h.ServeHTTP(recDenied, reqDenied)
	if recDenied.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without asset:write, got %d", recDenied.Code)
	}

	// Validation: line with no component rejected
	reqBad := httptest.NewRequest(http.MethodPost, "/equipment-boms", strings.NewReader(`{"parentAssetId":"`+parentID+`","bomNo":"BOM-1","lines":[{"lineNo":1,"quantity":"1"}]}`))
	authHeaders(reqBad, "asset:write")
	recBad := httptest.NewRecorder()
	h.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for line without component, got %d (%s)", recBad.Code, recBad.Body.String())
	}

	// Valid create with two lines
	body := `{"parentAssetId":"` + parentID + `","bomNo":"BOM-PUMP-01","description":"Pump assembly","lines":[` +
		`{"lineNo":1,"componentAssetId":"` + compID + `","quantity":"2","uom":"pcs"},` +
		`{"lineNo":2,"componentItemId":"` + uuid.NewString() + `","quantity":"4.5"}]}`
	req := httptest.NewRequest(http.MethodPost, "/equipment-boms", strings.NewReader(body))
	authHeaders(req, "asset:write")
	req.Header.Set("Idempotency-Key", "bom-1")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create BOM expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}
	var created equipmentBOMDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	if created.BomNo != "BOM-PUMP-01" || created.Status != "Active" || created.RowVersion != 1 {
		t.Fatalf("unexpected created BOM: %+v", created)
	}

	// Get with lines
	reqGet := httptest.NewRequest(http.MethodGet, "/equipment-boms/"+created.ID.String(), nil)
	authHeaders(reqGet, "asset:read")
	recGet := httptest.NewRecorder()
	h.ServeHTTP(recGet, reqGet)
	if recGet.Code != http.StatusOK {
		t.Fatalf("get BOM expected 200, got %d (%s)", recGet.Code, recGet.Body.String())
	}
	var detail equipmentBOMDTO
	_ = json.Unmarshal(recGet.Body.Bytes(), &detail)
	if len(detail.Lines) != 2 || detail.Lines[0].Quantity != "2.0000" || detail.Lines[1].Uom != "PCS" {
		t.Fatalf("unexpected BOM lines: %+v", detail.Lines)
	}

	// Update requires If-Match
	reqNoMatch := httptest.NewRequest(http.MethodPut, "/equipment-boms/"+created.ID.String(), strings.NewReader(`{"status":"Inactive"}`))
	authHeaders(reqNoMatch, "asset:write")
	recNoMatch := httptest.NewRecorder()
	h.ServeHTTP(recNoMatch, reqNoMatch)
	if recNoMatch.Code != http.StatusPreconditionRequired {
		t.Fatalf("expected 428 without If-Match, got %d", recNoMatch.Code)
	}
	reqUpd := httptest.NewRequest(http.MethodPut, "/equipment-boms/"+created.ID.String(), strings.NewReader(`{"status":"Inactive"}`))
	authHeaders(reqUpd, "asset:write")
	reqUpd.Header.Set("If-Match", "1")
	recUpd := httptest.NewRecorder()
	h.ServeHTTP(recUpd, reqUpd)
	if recUpd.Code != http.StatusOK {
		t.Fatalf("update BOM expected 200, got %d (%s)", recUpd.Code, recUpd.Body.String())
	}

	// List filtered by parent
	reqList := httptest.NewRequest(http.MethodGet, "/equipment-boms?parentAssetId="+parentID+"&status=Inactive", nil)
	authHeaders(reqList, "asset:read")
	recList := httptest.NewRecorder()
	h.ServeHTTP(recList, reqList)
	if recList.Code != http.StatusOK {
		t.Fatalf("list BOMs expected 200, got %d", recList.Code)
	}

	// Delete with stale version conflicts, current version deletes
	reqDel := httptest.NewRequest(http.MethodDelete, "/equipment-boms/"+created.ID.String(), nil)
	authHeaders(reqDel, "asset:write")
	reqDel.Header.Set("If-Match", "1")
	recDel := httptest.NewRecorder()
	h.ServeHTTP(recDel, reqDel)
	if recDel.Code != http.StatusConflict {
		t.Fatalf("expected 409 for stale delete, got %d", recDel.Code)
	}
	reqDel2 := httptest.NewRequest(http.MethodDelete, "/equipment-boms/"+created.ID.String(), nil)
	authHeaders(reqDel2, "asset:write")
	reqDel2.Header.Set("If-Match", "2")
	recDel2 := httptest.NewRecorder()
	h.ServeHTTP(recDel2, reqDel2)
	if recDel2.Code != http.StatusNoContent {
		t.Fatalf("expected 204 delete, got %d (%s)", recDel2.Code, recDel2.Body.String())
	}

	// 3 events: created, updated, deleted
	if len(store.outbox) != 3 {
		t.Fatalf("expected 3 outbox events, got %d", len(store.outbox))
	}
	if store.outbox[0].EventType != "asset.equipment_bom.created" || store.outbox[2].EventType != "asset.equipment_bom.deleted" {
		t.Fatalf("unexpected event types: %+v", store.outbox)
	}
}
