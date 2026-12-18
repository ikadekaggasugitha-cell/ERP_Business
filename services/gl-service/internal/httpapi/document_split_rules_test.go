package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/gl-service/internal/gldb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

type splitRuleMemStore struct {
	fakeStore
	rules map[uuid.UUID]gldb.GetDocumentSplitRuleRow
}

func newSplitRuleMemStore() *splitRuleMemStore {
	return &splitRuleMemStore{rules: make(map[uuid.UUID]gldb.GetDocumentSplitRuleRow)}
}

func (s *splitRuleMemStore) CreateDocumentSplitRule(_ context.Context, _ []uuid.UUID, in gldb.CreateDocumentSplitRuleParams) (gldb.CreateDocumentSplitRuleRow, error) {
	row := gldb.GetDocumentSplitRuleRow{
		ID: uuid.New(), OrganizationID: in.OrganizationID, AccountID: in.AccountID,
		ClearingAccountID: in.ClearingAccountID, IsActive: in.IsActive, RowVersion: 1,
	}
	s.rules[row.ID] = row
	return gldb.CreateDocumentSplitRuleRow{
		ID: row.ID, OrganizationID: row.OrganizationID, AccountID: row.AccountID,
		ClearingAccountID: row.ClearingAccountID, IsActive: row.IsActive, RowVersion: row.RowVersion,
	}, nil
}

func (s *splitRuleMemStore) GetDocumentSplitRule(_ context.Context, _ []uuid.UUID, id uuid.UUID) (gldb.GetDocumentSplitRuleRow, error) {
	row, ok := s.rules[id]
	if !ok {
		return gldb.GetDocumentSplitRuleRow{}, pgx.ErrNoRows
	}
	return row, nil
}

func (s *splitRuleMemStore) ListDocumentSplitRules(_ context.Context, _ []uuid.UUID, _, _ int32) ([]gldb.ListDocumentSplitRulesRow, int64, error) {
	out := make([]gldb.ListDocumentSplitRulesRow, 0, len(s.rules))
	for _, r := range s.rules {
		out = append(out, gldb.ListDocumentSplitRulesRow{
			ID: r.ID, OrganizationID: r.OrganizationID, AccountID: r.AccountID,
			ClearingAccountID: r.ClearingAccountID, IsActive: r.IsActive, RowVersion: r.RowVersion,
		})
	}
	return out, int64(len(out)), nil
}

func (s *splitRuleMemStore) UpdateDocumentSplitRule(_ context.Context, _ []uuid.UUID, in gldb.UpdateDocumentSplitRuleParams) (int64, error) {
	row, ok := s.rules[in.ID]
	if !ok || row.RowVersion != in.RowVersion {
		return 0, nil
	}
	row.ClearingAccountID = in.ClearingAccountID
	row.IsActive = in.IsActive
	row.RowVersion++
	s.rules[in.ID] = row
	return 1, nil
}

func (s *splitRuleMemStore) SoftDeleteDocumentSplitRule(_ context.Context, _ []uuid.UUID, in gldb.SoftDeleteDocumentSplitRuleParams) (int64, error) {
	row, ok := s.rules[in.ID]
	if !ok || row.RowVersion != in.RowVersion {
		return 0, nil
	}
	delete(s.rules, in.ID)
	return 1, nil
}

func newSplitRuleServer() (*splitRuleMemStore, http.Handler) {
	st := newSplitRuleMemStore()
	mux := http.NewServeMux()
	NewServer(st).Register(mux)
	return st, httpx.Middleware(mux)
}

func splitRuleReq(method, path, body string, perms string, ifMatch string) *http.Request {
	var req *http.Request
	if body == "" {
		req = httptest.NewRequest(method, path, nil)
	} else {
		req = httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("X-Organization-Id", uuid.NewString())
	req.Header.Set("X-User-Id", uuid.NewString())
	if perms != "" {
		req.Header.Set("X-Permissions", perms)
	}
	if ifMatch != "" {
		req.Header.Set("If-Match", ifMatch)
	}
	return req
}

func TestDocumentSplitRuleCRUD(t *testing.T) {
	_, h := newSplitRuleServer()
	accountID := uuid.NewString()
	clearingID := uuid.NewString()
	newClearingID := uuid.NewString()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, splitRuleReq(http.MethodPost, "/document-split-rules",
		`{"accountId":"`+accountID+`","clearingAccountId":"`+clearingID+`"}`, "gl.create", ""))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	var created documentSplitRuleDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if created.AccountID != accountID || created.ClearingAccountID != clearingID || !created.IsActive || created.RowVersion != 1 {
		t.Fatalf("unexpected created rule: %+v", created)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, splitRuleReq(http.MethodGet, "/document-split-rules", "", "gl.read", ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("list status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var listResp struct {
		Data []documentSplitRuleDTO `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listResp); err != nil || len(listResp.Data) != 1 {
		t.Fatalf("unexpected list response: %s (err=%v)", rec.Body.String(), err)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, splitRuleReq(http.MethodGet, "/document-split-rules/"+created.ID, "", "gl.read", ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("get status = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, splitRuleReq(http.MethodPut, "/document-split-rules/"+created.ID,
		`{"clearingAccountId":"`+newClearingID+`","isActive":false}`, "gl.update", "1"))
	if rec.Code != http.StatusOK {
		t.Fatalf("update status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var updated documentSplitRuleDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &updated)
	if updated.ClearingAccountID != newClearingID || updated.IsActive || updated.RowVersion != 2 {
		t.Fatalf("unexpected updated rule: %+v", updated)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, splitRuleReq(http.MethodPut, "/document-split-rules/"+created.ID,
		`{"clearingAccountId":"`+newClearingID+`","isActive":true}`, "gl.update", "1"))
	if rec.Code != http.StatusConflict {
		t.Fatalf("stale update status = %d, want 409: %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, splitRuleReq(http.MethodDelete, "/document-split-rules/"+created.ID, "", "gl.update", "2"))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, want 204: %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, splitRuleReq(http.MethodGet, "/document-split-rules/"+created.ID, "", "gl.read", ""))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("get deleted status = %d, want 404: %s", rec.Code, rec.Body.String())
	}
}

func TestDocumentSplitRuleValidation(t *testing.T) {
	_, h := newSplitRuleServer()
	sameID := uuid.NewString()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, splitRuleReq(http.MethodPost, "/document-split-rules",
		`{"accountId":"`+sameID+`","clearingAccountId":"`+sameID+`"}`, "gl.create", ""))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("same account status = %d, want 400: %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, splitRuleReq(http.MethodPost, "/document-split-rules",
		`{"accountId":"not-a-uuid","clearingAccountId":"`+uuid.NewString()+`"}`, "gl.create", ""))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid uuid status = %d, want 400: %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, splitRuleReq(http.MethodPost, "/document-split-rules",
		`{"accountId":"`+uuid.NewString()+`","clearingAccountId":"`+uuid.NewString()+`"}`, "gl.read", ""))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("missing permission status = %d, want 403: %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, splitRuleReq(http.MethodPut, "/document-split-rules/"+uuid.NewString(),
		`{"clearingAccountId":"`+uuid.NewString()+`"}`, "gl.update", "1"))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("update missing status = %d, want 404: %s", rec.Code, rec.Body.String())
	}
}
