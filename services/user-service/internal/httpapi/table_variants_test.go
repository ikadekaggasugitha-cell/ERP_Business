package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

func newTableVariantTestRouter(store *fakeUserStore) http.Handler {
	mux := http.NewServeMux()
	NewServer(store).Register(mux)
	return httpx.Middleware(mux)
}

func doTableVariantReq(t *testing.T, h http.Handler, method, path string, body any, hdrs map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	for k, v := range hdrs {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestTableVariantCRUBAndRBAC(t *testing.T) {
	store := &fakeUserStore{}
	h := newTableVariantTestRouter(store)

	// RBAC: missing user:read is denied.
	if rr := doTableVariantReq(t, h, http.MethodGet, "/table-variants?tableKey=erp.parties", nil, userHeaders("user:write")); rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without user:read, got %d", rr.Code)
	}

	writeHdrs := userHeaders("user:read,user:write")
	writeHdrs["Idempotency-Key"] = "create-view-1"
	createBody := map[string]any{
		"tableKey":  "erp.parties",
		"name":      "Customer Credit",
		"filters":   map[string]any{"partyType": "customer"},
		"columns":   []string{"code", "name", "creditLimit"},
		"sort":      []string{"name"},
		"isDefault": true,
	}
	rr := doTableVariantReq(t, h, http.MethodPost, "/table-variants", createBody, writeHdrs)
	if rr.Code != http.StatusCreated {
		t.Fatalf("expected 201 on create, got %d body=%s", rr.Code, rr.Body.String())
	}
	var created map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	id, _ := created["id"].(string)
	if id == "" || created["isDefault"] != true {
		t.Fatalf("unexpected create response: %s", rr.Body.String())
	}

	// Idempotent replay returns the stored response without a second insert.
	replay := doTableVariantReq(t, h, http.MethodPost, "/table-variants", createBody, writeHdrs)
	if replay.Code != http.StatusCreated || replay.Body.String() != rr.Body.String() || len(store.variants) != 1 {
		t.Fatalf("expected identical idempotent replay, got %d %s (rows=%d)", replay.Code, replay.Body.String(), len(store.variants))
	}

	// Second default variant clears the previous default for the same user+table.
	delete(writeHdrs, "Idempotency-Key")
	writeHdrs["Idempotency-Key"] = "create-view-2"
	second := doTableVariantReq(t, h, http.MethodPost, "/table-variants", map[string]any{
		"tableKey":  "erp.parties",
		"name":      "Vendor View",
		"filters":   map[string]any{"partyType": "vendor"},
		"columns":   []string{"code", "name"},
		"isDefault": true,
	}, writeHdrs)
	if second.Code != http.StatusCreated {
		t.Fatalf("expected 201 on second create, got %d body=%s", second.Code, second.Body.String())
	}
	if store.variants[0].IsDefault || !store.variants[1].IsDefault {
		t.Fatalf("expected only newest variant to be default, got %+v", store.variants)
	}

	// List is scoped by actor and tableKey.
	if rr := doTableVariantReq(t, h, http.MethodGet, "/table-variants?tableKey=erp.items", nil, writeHdrs); rr.Code != http.StatusOK || !bytes.Contains(rr.Body.Bytes(), []byte(`"data":[]`)) {
		t.Fatalf("expected empty list for other tableKey, got %d %s", rr.Code, rr.Body.String())
	}
	rrList := doTableVariantReq(t, h, http.MethodGet, "/table-variants?tableKey=erp.parties", nil, writeHdrs)
	if rrList.Code != http.StatusOK {
		t.Fatalf("expected 200 list, got %d %s", rrList.Code, rrList.Body.String())
	}
	var listResp struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal(rrList.Body.Bytes(), &listResp); err != nil || len(listResp.Data) != 2 {
		t.Fatalf("expected 2 variants, got err=%v body=%s", err, rrList.Body.String())
	}

	// Invalid JSON shape rejected.
	badHdrs := userHeaders("user:read,user:write")
	badHdrs["Idempotency-Key"] = "create-view-bad"
	if rr := doTableVariantReq(t, h, http.MethodPost, "/table-variants", map[string]any{
		"tableKey": "erp.parties", "name": "Bad", "filters": []string{"not-object"},
	}, badHdrs); rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on non-object filters, got %d", rr.Code)
	}

	// Update requires If-Match and matching row_version (clearing the default bumped it).
	updateHdrs := userHeaders("user:read,user:write")
	updateHdrs["If-Match"] = `"` + strconv.Itoa(int(store.variants[0].RowVersion)) + `"`
	updateBody := map[string]any{"name": "Customer Credit v2", "filters": map[string]any{"partyType": "both"}, "columns": []string{"code"}, "isDefault": false}
	rrUpdate := doTableVariantReq(t, h, http.MethodPut, "/table-variants/"+id, updateBody, updateHdrs)
	if rrUpdate.Code != http.StatusOK {
		t.Fatalf("expected 200 update, got %d body=%s", rrUpdate.Code, rrUpdate.Body.String())
	}
	if store.variants[0].Name != "Customer Credit v2" || store.variants[0].RowVersion != 3 {
		t.Fatalf("unexpected stored variant after update: %+v", store.variants[0])
	}
	stale := doTableVariantReq(t, h, http.MethodPut, "/table-variants/"+id, updateBody, updateHdrs)
	if stale.Code != http.StatusConflict {
		t.Fatalf("expected 409 on stale update, got %d body=%s", stale.Code, stale.Body.String())
	}

	// Delete: stale version conflicts, fresh If-Match removes it.
	deleteHdrs := userHeaders("user:read,user:write")
	deleteHdrs["If-Match"] = `"2"`
	if rr := doTableVariantReq(t, h, http.MethodDelete, "/table-variants/"+id, nil, deleteHdrs); rr.Code != http.StatusConflict {
		t.Fatalf("expected 409 on stale delete, got %d body=%s", rr.Code, rr.Body.String())
	}
	deleteHdrs["If-Match"] = `"3"`
	if rr := doTableVariantReq(t, h, http.MethodDelete, "/table-variants/"+id, nil, deleteHdrs); rr.Code != http.StatusNoContent {
		t.Fatalf("expected 204 on delete, got %d body=%s", rr.Code, rr.Body.String())
	}
	if _, err := store.GetTableVariant(context.Background(), []uuid.UUID{uuid.MustParse("00000000-0000-0000-0000-000000000001")}, uuid.MustParse("00000000-0000-0000-0000-000000000010"), uuid.MustParse(id)); err != pgx.ErrNoRows {
		t.Fatalf("expected deleted variant to be gone, got %v", err)
	}
}
