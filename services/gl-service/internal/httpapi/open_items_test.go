package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/gl-service/internal/gldb"
	"github.com/sinergiinvestasiproperti/erp/services/gl-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type clearingStore struct {
	fakeStore
	openItems      []gldb.GlOpenItem
	grirs          []gldb.GlGrIrClearing
	clearResult    repository.ClearOpenItemResult
	grClearResult  repository.ClearOpenItemResult
	clearErr       error
	grClearErr     error
	listItemsErr   error
	listGRRErr     error
	clearCalls     int
	grClearCalls   int
	lastOpenParams gldb.ListOpenItemsParams
	lastGRParams   gldb.ListGRIRClearingsParams
	lastClear      repository.ClearOpenItemParams
	lastGRClear    repository.ClearGRIRClearingParams
	clearOrgScopes [][]uuid.UUID
	clearGRScopes  [][]uuid.UUID
}

func (s *clearingStore) ListOpenItems(_ context.Context, _ []uuid.UUID, p gldb.ListOpenItemsParams) ([]gldb.GlOpenItem, int64, error) {
	s.lastOpenParams = p
	if s.listItemsErr != nil {
		return nil, 0, s.listItemsErr
	}
	return s.openItems, int64(len(s.openItems)), nil
}

func (s *clearingStore) ClearOpenItem(_ context.Context, scope []uuid.UUID, in repository.ClearOpenItemParams) (repository.ClearOpenItemResult, error) {
	s.clearCalls++
	s.lastClear = in
	s.clearOrgScopes = append(s.clearOrgScopes, scope)
	if s.clearErr != nil {
		return repository.ClearOpenItemResult{}, s.clearErr
	}
	return s.clearResult, nil
}

func (s *clearingStore) ListGRIRClearings(_ context.Context, _ []uuid.UUID, p gldb.ListGRIRClearingsParams) ([]gldb.GlGrIrClearing, int64, error) {
	s.lastGRParams = p
	if s.listGRRErr != nil {
		return nil, 0, s.listGRRErr
	}
	return s.grirs, int64(len(s.grirs)), nil
}

func (s *clearingStore) ClearGRIRClearing(_ context.Context, scope []uuid.UUID, in repository.ClearGRIRClearingParams) (repository.ClearOpenItemResult, error) {
	s.grClearCalls++
	s.lastGRClear = in
	s.clearGRScopes = append(s.clearGRScopes, scope)
	if s.grClearErr != nil {
		return repository.ClearOpenItemResult{}, s.grClearErr
	}
	return s.grClearResult, nil
}

func newClearingServer(st *clearingStore) http.Handler {
	mux := http.NewServeMux()
	NewServer(st).Register(mux)
	return httpx.Middleware(mux)
}

func clearingReq(method, path, body, perms, ifMatch, idem string) *http.Request {
	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, rd)
	req.Header.Set("X-Organization-Id", "11111111-1111-1111-1111-111111111111")
	req.Header.Set("X-User-Id", uuid.NewString())
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if perms != "" {
		req.Header.Set("X-Permissions", perms)
	}
	if ifMatch != "" {
		req.Header.Set("If-Match", ifMatch)
	}
	if idem != "" {
		req.Header.Set("Idempotency-Key", idem)
	}
	return req
}

func clearingNumeric(t *testing.T, raw string) pgtype.Numeric {
	t.Helper()
	n, err := platform.ParseNumeric(raw)
	if err != nil {
		t.Fatalf("ParseNumeric(%q): %v", raw, err)
	}
	return n
}

func clearingDate(t *testing.T, raw string) pgtype.Date {
	t.Helper()
	d, err := platform.ParseDate(raw)
	if err != nil {
		t.Fatalf("ParseDate(%q): %v", raw, err)
	}
	return d
}

func clearingErrCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error body: %v (%s)", err, rec.Body.String())
	}
	return body.Error.Code
}

func TestListOpenItemsAndGRIRClearings(t *testing.T) {
	orgID := uuid.New()
	accountID := uuid.New()
	docID := uuid.New()
	jeID := uuid.New()
	partnerID := uuid.New()
	lineNo := int32(2)
	item := gldb.GlOpenItem{
		ID:                        uuid.New(),
		OrganizationID:            orgID,
		AccountID:                 accountID,
		SourceModule:              "AP",
		SourceDocumentID:          &docID,
		SourceDocumentRef:         "PI-001",
		Side:                      "Credit",
		JournalEntryID:            &jeID,
		LineNo:                    &lineNo,
		CurrencyCode:              "USD",
		ExchangeRate:              clearingNumeric(t, "15000.00000000"),
		OriginalAmount:            clearingNumeric(t, "100.0000"),
		RemainingAmount:           clearingNumeric(t, "60.0000"),
		OriginalFunctionalAmount:  clearingNumeric(t, "1500000.0000"),
		RemainingFunctionalAmount: clearingNumeric(t, "900000.0000"),
		BusinessPartnerID:         &partnerID,
		DueDate:                   clearingDate(t, "2026-03-31"),
		Status:                    "PartiallyCleared",
		RowVersion:                3,
	}
	vendorID := uuid.New()
	grID := uuid.New()
	grJE := uuid.New()
	poRef := "PO-2026-001"
	grir := gldb.GlGrIrClearing{
		ID:              uuid.New(),
		OrganizationID:  orgID,
		GoodsReceiptID:  &grID,
		GoodsReceiptRef: "GR-2026-001",
		PoRef:           &poRef,
		VendorID:        &vendorID,
		CurrencyCode:    "USD",
		ExchangeRate:    clearingNumeric(t, "15500.00000000"),
		ReceiptAmount:   clearingNumeric(t, "100.0000"),
		ClearedAmount:   clearingNumeric(t, "40.0000"),
		RemainingAmount: clearingNumeric(t, "60.0000"),
		ReceiptDate:     clearingDate(t, "2026-03-01"),
		JournalEntryID:  &grJE,
		Status:          "PartiallyCleared",
		RowVersion:      2,
	}

	st := &clearingStore{openItems: []gldb.GlOpenItem{item}, grirs: []gldb.GlGrIrClearing{grir}}
	h := newClearingServer(st)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, clearingReq(http.MethodGet,
		"/open-items?accountId="+accountID.String()+"&status=PartiallyCleared&sourceModule=AP&sourceDocumentRef=PI-001&page=2&size=10",
		"", "gl.read", "", ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("list open items status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var openResp struct {
		Data []openItemDTO  `json:"data"`
		Page httpx.PageMeta `json:"page"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &openResp); err != nil {
		t.Fatalf("decode open items response: %v", err)
	}
	if len(openResp.Data) != 1 || openResp.Page.Number != 2 || openResp.Page.Size != 10 || openResp.Page.TotalElements != 1 {
		t.Fatalf("unexpected open items envelope: %+v", openResp)
	}
	got := openResp.Data[0]
	if got.ID != item.ID.String() || got.AccountID != accountID.String() ||
		got.SourceDocumentID == nil || *got.SourceDocumentID != docID.String() ||
		got.JournalEntryID == nil || *got.JournalEntryID != jeID.String() ||
		got.LineNo == nil || *got.LineNo != lineNo ||
		got.ExchangeRate != "15000.00000000" ||
		got.OriginalAmount != "100.0000" || got.RemainingAmount != "60.0000" ||
		got.OriginalFunctionalAmount != "1500000.0000" || got.RemainingFunctionalAmount != "900000.0000" ||
		got.BusinessPartnerID == nil || *got.BusinessPartnerID != partnerID.String() ||
		got.DueDate == nil || *got.DueDate != "2026-03-31" ||
		got.Status != "PartiallyCleared" || got.RowVersion != 3 {
		t.Fatalf("unexpected open item DTO: %+v", got)
	}
	p := st.lastOpenParams
	if p.AccountID == nil || *p.AccountID != accountID || p.Status == nil || *p.Status != "PartiallyCleared" ||
		p.SourceModule == nil || *p.SourceModule != "AP" ||
		p.SourceDocumentRef == nil || *p.SourceDocumentRef != "PI-001" ||
		p.Limit != 10 || p.Offset != 10 {
		t.Fatalf("unexpected list open items params: %+v", p)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, clearingReq(http.MethodGet, "/open-items?accountId=not-uuid", "", "gl.read", "", ""))
	if rec.Code != http.StatusBadRequest || clearingErrCode(t, rec) != "VALIDATION_ERROR" {
		t.Fatalf("invalid accountId status = %d body=%s, want 400", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, clearingReq(http.MethodGet, "/open-items", "", "gl.update", "", ""))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("list open items missing permission status = %d, want 403", rec.Code)
	}

	noOrg := clearingReq(http.MethodGet, "/open-items", "", "gl.read", "", "")
	noOrg.Header.Del("X-Organization-Id")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, noOrg)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("list open items missing scope status = %d, want 401", rec.Code)
	}

	st.listItemsErr = &pgconn.PgError{Code: "42501", Message: "rls"}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, clearingReq(http.MethodGet, "/open-items", "", "gl.read", "", ""))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("list open items RLS error status = %d, want 404: %s", rec.Code, rec.Body.String())
	}
	st.listItemsErr = nil

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, clearingReq(http.MethodGet,
		"/gr-ir-clearing?status=PartiallyCleared&vendorId="+vendorID.String()+"&grRef=GR-2026&poRef=PO-2026&page=1&size=5",
		"", "gl.read", "", ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("list gr-ir clearing status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var grResp struct {
		Data []grIrClearingDTO `json:"data"`
		Page httpx.PageMeta    `json:"page"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &grResp); err != nil {
		t.Fatalf("decode gr-ir clearing response: %v", err)
	}
	if len(grResp.Data) != 1 || grResp.Page.TotalElements != 1 {
		t.Fatalf("unexpected gr-ir envelope: %+v", grResp)
	}
	g := grResp.Data[0]
	if g.ID != grir.ID.String() || g.GoodsReceiptID == nil || *g.GoodsReceiptID != grID.String() ||
		g.GoodsReceiptRef != "GR-2026-001" || g.PoRef == nil || *g.PoRef != poRef ||
		g.VendorID == nil || *g.VendorID != vendorID.String() ||
		g.ExchangeRate != "15500.00000000" || g.ReceiptAmount != "100.0000" ||
		g.ClearedAmount != "40.0000" || g.RemainingAmount != "60.0000" ||
		g.ReceiptDate != "2026-03-01" || g.Status != "PartiallyCleared" || g.RowVersion != 2 {
		t.Fatalf("unexpected gr-ir DTO: %+v", g)
	}
	gp := st.lastGRParams
	if gp.VendorID == nil || *gp.VendorID != vendorID || gp.Status == nil || *gp.Status != "PartiallyCleared" ||
		gp.GrRef == nil || *gp.GrRef != "GR-2026" || gp.PoRef == nil || *gp.PoRef != "PO-2026" ||
		gp.Limit != 5 || gp.Offset != 0 {
		t.Fatalf("unexpected list gr-ir params: %+v", gp)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, clearingReq(http.MethodGet, "/gr-ir-clearing?vendorId=bad", "", "gl.read", "", ""))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid vendorId status = %d, want 400", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, clearingReq(http.MethodGet, "/gr-ir-clearing", "", "gl.update", "", ""))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("list gr-ir missing permission status = %d, want 403", rec.Code)
	}

	st.listGRRErr = &pgconn.PgError{Code: "42501", Message: "rls"}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, clearingReq(http.MethodGet, "/gr-ir-clearing", "", "gl.read", "", ""))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("list gr-ir RLS error status = %d, want 404: %s", rec.Code, rec.Body.String())
	}
}

func TestClearOpenItemPartialResidualReplayAndValidation(t *testing.T) {
	openID := uuid.New()
	orgID := uuid.New()
	accountID := uuid.New()
	origJE := uuid.New()
	journalID := uuid.New()
	offsetID := uuid.New()
	clrDocID := uuid.New()
	clrNo := "CLR-001"
	journalNo := "CLR-ABC"

	partial := gldb.GlOpenItem{
		ID:                        openID,
		OrganizationID:            orgID,
		AccountID:                 accountID,
		SourceModule:              "AP",
		SourceDocumentRef:         "PI-001",
		Side:                      "Credit",
		JournalEntryID:            &origJE,
		CurrencyCode:              "USD",
		ExchangeRate:              clearingNumeric(t, "15000.00000000"),
		OriginalAmount:            clearingNumeric(t, "100.0000"),
		RemainingAmount:           clearingNumeric(t, "60.0000"),
		OriginalFunctionalAmount:  clearingNumeric(t, "1500000.0000"),
		RemainingFunctionalAmount: clearingNumeric(t, "900000.0000"),
		Status:                    "PartiallyCleared",
		RowVersion:                2,
	}
	docPartial := gldb.GlClearingDocument{
		ID:                clrDocID,
		OrganizationID:    orgID,
		OpenItemID:        openID,
		ClearingType:      "MANUAL",
		ClearingDate:      clearingDate(t, "2026-03-15"),
		SourceDocumentRef: &clrNo,
		JournalEntryID:    &journalID,
		ClearingAmount:    clearingNumeric(t, "40.0000"),
		FunctionalAmount:  clearingNumeric(t, "600000.0000"),
		RemainingAmount:   clearingNumeric(t, "60.0000"),
		RowVersion:        1,
	}
	je := gldb.GlJournalEntry{ID: journalID, JournalNo: journalNo, Status: "Posted"}

	st := &clearingStore{clearResult: repository.ClearOpenItemResult{
		OpenItem: partial, ClearingDocument: docPartial, JournalEntry: je,
	}}
	h := newClearingServer(st)

	url := "/open-items/" + openID.String() + "/clear"
	body := `{"clearingDate":"2026-03-15","amount":"40.0000","offsetAccountId":"` + offsetID.String() + `","description":"cicilan pertama"}`
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, clearingReq(http.MethodPost, url, body, "gl.create", "1", "clear-1"))
	if rec.Code != http.StatusOK {
		t.Fatalf("clear open item status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if etag := rec.Header().Get("ETag"); etag != `"2"` {
		t.Fatalf("ETag = %q, want %q", etag, `"2"`)
	}
	var resp clearingResultDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode clear response: %v", err)
	}
	if resp.OpenItem.ID != openID.String() || resp.OpenItem.Status != "PartiallyCleared" ||
		resp.OpenItem.RemainingAmount != "60.0000" || resp.OpenItem.RowVersion != 2 ||
		resp.ClearingDocument.ClearingType != "MANUAL" || resp.ClearingDocument.ClearingDate != "2026-03-15" ||
		resp.ClearingDocument.ClearingAmount != "40.0000" || resp.ClearingDocument.FunctionalAmount != "600000.0000" ||
		resp.ClearingDocument.RemainingAmount != "60.0000" ||
		resp.JournalEntryID != journalID.String() || resp.JournalNo != journalNo || resp.RowVersion != 2 {
		t.Fatalf("unexpected clear response: %+v", resp)
	}
	if st.clearCalls != 1 {
		t.Fatalf("clear calls = %d, want 1", st.clearCalls)
	}
	in := st.lastClear
	if in.OrganizationID == uuid.Nil || in.OpenItemID != openID || in.RowVersion != 1 ||
		in.OffsetAccountID != offsetID || in.Amount == nil || in.Amount.Cmp(big.NewRat(40, 1)) != 0 ||
		platform.FormatDate(in.ClearingDate) != "2026-03-15" || in.Description != "cicilan pertama" ||
		in.Actor == uuid.Nil || in.CorrelationID == uuid.Nil {
		t.Fatalf("unexpected ClearOpenItemParams: %+v", in)
	}
	if len(st.clearOrgScopes) != 1 || len(st.clearOrgScopes[0]) != 1 || st.clearOrgScopes[0][0] != in.OrganizationID {
		t.Fatalf("unexpected scope passed to repo: %+v (org=%s)", st.clearOrgScopes, in.OrganizationID)
	}

	// Idempotent replay must return the stored body without another repository call.
	recReplay := httptest.NewRecorder()
	h.ServeHTTP(recReplay, clearingReq(http.MethodPost, url, body, "gl.create", "1", "clear-1"))
	if recReplay.Code != http.StatusOK || recReplay.Body.String() != rec.Body.String() || recReplay.Header().Get("ETag") != `"2"` {
		t.Fatalf("idempotent replay = %d etag=%q body=%s", recReplay.Code, recReplay.Header().Get("ETag"), recReplay.Body.String())
	}
	if st.clearCalls != 1 {
		t.Fatalf("repo called again on replay: calls=%d", st.clearCalls)
	}

	// Reusing the key with a different payload must conflict.
	recReuse := httptest.NewRecorder()
	h.ServeHTTP(recReuse, clearingReq(http.MethodPost, url,
		`{"clearingDate":"2026-03-15","amount":"50.0000","offsetAccountId":"`+offsetID.String()+`","description":"cicilan pertama"}`,
		"gl.create", "1", "clear-1"))
	if recReuse.Code != http.StatusConflict || clearingErrCode(t, recReuse) != "IDEMPOTENCY_KEY_REUSED" {
		t.Fatalf("idempotency reuse status = %d body=%s, want 409 IDEMPOTENCY_KEY_REUSED", recReuse.Code, recReuse.Body.String())
	}
	if st.clearCalls != 1 {
		t.Fatalf("repo called on idempotency mismatch: calls=%d", st.clearCalls)
	}

	// Residual full clear: omit amount so repository defaults to remaining amount.
	fullItem := partial
	fullItem.RemainingAmount = clearingNumeric(t, "0.0000")
	fullItem.RemainingFunctionalAmount = clearingNumeric(t, "0.0000")
	fullItem.Status = "Cleared"
	fullItem.RowVersion = 3
	fullDoc := docPartial
	fullDoc.ClearingAmount = clearingNumeric(t, "60.0000")
	fullDoc.FunctionalAmount = clearingNumeric(t, "900000.0000")
	fullDoc.RemainingAmount = clearingNumeric(t, "0.0000")
	st.clearResult = repository.ClearOpenItemResult{OpenItem: fullItem, ClearingDocument: fullDoc, JournalEntry: je}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, clearingReq(http.MethodPost, url,
		`{"clearingDate":"2026-03-16","offsetAccountId":"`+offsetID.String()+`"}`,
		"gl.create", "2", "clear-2"))
	if rec.Code != http.StatusOK || rec.Header().Get("ETag") != `"3"` {
		t.Fatalf("residual clear = %d etag=%q body=%s", rec.Code, rec.Header().Get("ETag"), rec.Body.String())
	}
	var fullResp clearingResultDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &fullResp); err != nil {
		t.Fatalf("decode residual response: %v", err)
	}
	if fullResp.OpenItem.Status != "Cleared" || fullResp.OpenItem.RemainingAmount != "0.0000" ||
		fullResp.OpenItem.RowVersion != 3 || fullResp.RowVersion != 3 {
		t.Fatalf("unexpected residual response: %+v", fullResp)
	}
	if st.clearCalls != 2 || st.lastClear.Amount != nil {
		t.Fatalf("expected default remaining amount (nil), calls=%d amount=%v", st.clearCalls, st.lastClear.Amount)
	}

	// Validation / preconditions must not reach the repository.
	validationCases := []struct {
		name    string
		path    string
		body    string
		ifMatch string
		want    int
	}{
		{"missing if-match", url, body, "", http.StatusPreconditionRequired},
		{"bad if-match", url, body, "abc", http.StatusBadRequest},
		{"invalid path uuid", "/open-items/not-uuid/clear", body, "3", http.StatusBadRequest},
		{"invalid date", url, `{"clearingDate":"15-03-2026","offsetAccountId":"` + offsetID.String() + `"}`, "3", http.StatusBadRequest},
		{"invalid offset uuid", url, `{"clearingDate":"2026-03-15","offsetAccountId":"not-uuid"}`, "3", http.StatusBadRequest},
		{"zero offset uuid", url, `{"clearingDate":"2026-03-15","offsetAccountId":"00000000-0000-0000-0000-000000000000"}`, "3", http.StatusBadRequest},
		{"invalid amount", url, `{"clearingDate":"2026-03-15","amount":"abc","offsetAccountId":"` + offsetID.String() + `"}`, "3", http.StatusBadRequest},
		{"zero amount", url, `{"clearingDate":"2026-03-15","amount":"0","offsetAccountId":"` + offsetID.String() + `"}`, "3", http.StatusBadRequest},
		{"negative amount", url, `{"clearingDate":"2026-03-15","amount":"-1.0000","offsetAccountId":"` + offsetID.String() + `"}`, "3", http.StatusBadRequest},
		{"unknown field", url, `{"clearingDate":"2026-03-15","offsetAccountId":"` + offsetID.String() + `","bogus":1}`, "3", http.StatusBadRequest},
	}
	for _, tc := range validationCases {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRecorder()
			h.ServeHTTP(r, clearingReq(http.MethodPost, tc.path, tc.body, "gl.create", tc.ifMatch, ""))
			if r.Code != tc.want {
				t.Fatalf("status = %d, want %d: %s", r.Code, tc.want, r.Body.String())
			}
		})
	}
	if st.clearCalls != 2 {
		t.Fatalf("validation unexpectedly reached repository: calls=%d", st.clearCalls)
	}

	// Permission checks: gl.read refused, gl:write accepted.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, clearingReq(http.MethodPost, url, body, "gl.read", "3", ""))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("clear with gl.read status = %d, want 403", rec.Code)
	}
	noOrg := clearingReq(http.MethodPost, url, body, "gl.create", "3", "")
	noOrg.Header.Del("X-Organization-Id")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, noOrg)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("clear without scope status = %d, want 401", rec.Code)
	}
	if st.clearCalls != 2 {
		t.Fatalf("rejected requests reached repository: calls=%d", st.clearCalls)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, clearingReq(http.MethodPost, url, body, "gl:write", "3", "clear-3"))
	if rec.Code != http.StatusOK || st.clearCalls != 3 {
		t.Fatalf("gl:write clear status = %d calls=%d, want 200/3: %s", rec.Code, st.clearCalls, rec.Body.String())
	}

	errorCases := []struct {
		name string
		err  error
		want int
		code string
	}{
		{"stale", httpx.Conflict("STALE_ROW_VERSION", "rowVersion open item basi"), http.StatusConflict, "STALE_ROW_VERSION"},
		{"over-clear", httpx.Unprocessable("OPEN_ITEM_OVER_CLEARED", "amount melebihi sisa open item"), http.StatusUnprocessableEntity, "OPEN_ITEM_OVER_CLEARED"},
		{"not found", httpx.NotFound("open item tidak ditemukan"), http.StatusNotFound, "RESOURCE_NOT_FOUND"},
		{"rls", &pgconn.PgError{Code: "42501", Message: "rls"}, http.StatusNotFound, "RESOURCE_NOT_FOUND"},
		{"internal", errors.New("db down"), http.StatusInternalServerError, "INTERNAL_ERROR"},
	}
	for _, tc := range errorCases {
		t.Run(tc.name, func(t *testing.T) {
			st.clearErr = tc.err
			r := httptest.NewRecorder()
			h.ServeHTTP(r, clearingReq(http.MethodPost, url, body, "gl.create", "3", ""))
			if r.Code != tc.want || clearingErrCode(t, r) != tc.code {
				t.Fatalf("status/code = %d/%s, want %d/%s: %s", r.Code, clearingErrCode(t, r), tc.want, tc.code, r.Body.String())
			}
		})
	}
}

func TestClearGRIRClearing(t *testing.T) {
	grID := uuid.New()
	orgID := uuid.New()
	openID := uuid.New()
	offsetID := uuid.New()
	journalID := uuid.New()
	docID := uuid.New()
	grRef := "GR-2026-001"
	journalNo := "MR11-XYZ"
	poRef := "PO-2026-001"

	updatedGr := gldb.GlGrIrClearing{
		ID:              grID,
		OrganizationID:  orgID,
		GoodsReceiptRef: grRef,
		PoRef:           &poRef,
		CurrencyCode:    "USD",
		ExchangeRate:    clearingNumeric(t, "15500.00000000"),
		ReceiptAmount:   clearingNumeric(t, "100.0000"),
		ClearedAmount:   clearingNumeric(t, "100.0000"),
		RemainingAmount: clearingNumeric(t, "0.0000"),
		ReceiptDate:     clearingDate(t, "2026-03-01"),
		Status:          "WrittenOff",
		RowVersion:      3,
	}
	updatedItem := gldb.GlOpenItem{
		ID:                        openID,
		OrganizationID:            orgID,
		AccountID:                 uuid.New(),
		SourceModule:              "GRIR",
		SourceDocumentRef:         grRef,
		Side:                      "Credit",
		CurrencyCode:              "USD",
		ExchangeRate:              clearingNumeric(t, "15500.00000000"),
		OriginalAmount:            clearingNumeric(t, "100.0000"),
		RemainingAmount:           clearingNumeric(t, "75.0000"),
		OriginalFunctionalAmount:  clearingNumeric(t, "1550000.0000"),
		RemainingFunctionalAmount: clearingNumeric(t, "1162500.0000"),
		Status:                    "PartiallyCleared",
		RowVersion:                4,
	}
	doc := gldb.GlClearingDocument{
		ID:               docID,
		OrganizationID:   orgID,
		OpenItemID:       openID,
		GrIrClearingID:   &grID,
		ClearingType:     "GRIR_WRITEOFF",
		ClearingDate:     clearingDate(t, "2026-03-20"),
		JournalEntryID:   &journalID,
		ClearingAmount:   clearingNumeric(t, "25.0000"),
		FunctionalAmount: clearingNumeric(t, "387500.0000"),
		RemainingAmount:  clearingNumeric(t, "75.0000"),
		RowVersion:       1,
	}
	je := gldb.GlJournalEntry{ID: journalID, JournalNo: journalNo, Status: "Posted"}

	st := &clearingStore{grClearResult: repository.ClearOpenItemResult{
		OpenItem: updatedItem, GrIrClearing: &updatedGr, ClearingDocument: doc, JournalEntry: je,
	}}
	h := newClearingServer(st)

	url := "/gr-ir-clearing/" + grID.String() + "/clear"
	body := `{"clearingDate":"2026-03-20","amount":"25.0000","offsetAccountId":"` + offsetID.String() + `","description":"write-off sisa"}`
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, clearingReq(http.MethodPost, url, body, "gl.create", "2", "gr-clear-1"))
	if rec.Code != http.StatusOK {
		t.Fatalf("clear gr-ir status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if etag := rec.Header().Get("ETag"); etag != `"3"` {
		t.Fatalf("ETag = %q, want %q (GR/IR rowVersion)", etag, `"3"`)
	}
	var resp clearingResultDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode gr-ir clear response: %v", err)
	}
	if resp.GrIrClearing == nil || resp.GrIrClearing.ID != grID.String() ||
		resp.GrIrClearing.Status != "WrittenOff" || resp.GrIrClearing.RemainingAmount != "0.0000" ||
		resp.GrIrClearing.RowVersion != 3 ||
		resp.ClearingDocument.ClearingType != "GRIR_WRITEOFF" || resp.ClearingDocument.ClearingDate != "2026-03-20" ||
		resp.ClearingDocument.GrIrClearingID == nil || *resp.ClearingDocument.GrIrClearingID != grID.String() ||
		resp.OpenItem.ID != openID.String() || resp.JournalNo != journalNo || resp.RowVersion != 3 {
		t.Fatalf("unexpected gr-ir clear response: %+v", resp)
	}
	in := st.lastGRClear
	if st.grClearCalls != 1 || in.OrganizationID == uuid.Nil || in.GrIrClearingID != grID ||
		in.RowVersion != 2 || in.OffsetAccountID != offsetID ||
		in.Amount == nil || in.Amount.Cmp(big.NewRat(25, 1)) != 0 ||
		platform.FormatDate(in.ClearingDate) != "2026-03-20" || in.Description != "write-off sisa" ||
		in.Actor == uuid.Nil || in.CorrelationID == uuid.Nil {
		t.Fatalf("unexpected ClearGRIRClearingParams: calls=%d %+v", st.grClearCalls, in)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, clearingReq(http.MethodPost, url, body, "gl.create", "2", "gr-clear-1"))
	if rec.Code != http.StatusOK || st.grClearCalls != 1 {
		t.Fatalf("gr-ir replay status = %d calls=%d, want 200/1", rec.Code, st.grClearCalls)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, clearingReq(http.MethodPost, url, body, "gl.read", "2", ""))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("gr-ir clear with gl.read status = %d, want 403", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, clearingReq(http.MethodPost, "/gr-ir-clearing/not-uuid/clear", body, "gl.create", "2", ""))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("gr-ir clear invalid id status = %d, want 400", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, clearingReq(http.MethodPost, url, body, "gl.create", "", ""))
	if rec.Code != http.StatusPreconditionRequired {
		t.Fatalf("gr-ir clear missing If-Match status = %d, want 428", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, clearingReq(http.MethodPost, url, body, "gl:write", "2", "gr-clear-2"))
	if rec.Code != http.StatusOK || st.grClearCalls != 2 {
		t.Fatalf("gr-ir gl:write clear status = %d calls=%d, want 200/2: %s", rec.Code, st.grClearCalls, rec.Body.String())
	}

	for _, tc := range []struct {
		name string
		err  error
		want int
		code string
	}{
		{"stale", httpx.Conflict("STALE_ROW_VERSION", "rowVersion gr-ir clearing basi"), http.StatusConflict, "STALE_ROW_VERSION"},
		{"over-clear", httpx.Unprocessable("OPEN_ITEM_OVER_CLEARED", "amount melebihi sisa open item"), http.StatusUnprocessableEntity, "OPEN_ITEM_OVER_CLEARED"},
		{"not found", httpx.NotFound("gr-ir clearing tidak ditemukan"), http.StatusNotFound, "RESOURCE_NOT_FOUND"},
		{"rls", &pgconn.PgError{Code: "42501", Message: "rls"}, http.StatusNotFound, "RESOURCE_NOT_FOUND"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st.grClearErr = tc.err
			r := httptest.NewRecorder()
			h.ServeHTTP(r, clearingReq(http.MethodPost, url, body, "gl.create", "2", ""))
			if r.Code != tc.want || clearingErrCode(t, r) != tc.code {
				t.Fatalf("status/code = %d/%s, want %d/%s: %s", r.Code, clearingErrCode(t, r), tc.want, tc.code, r.Body.String())
			}
		})
	}
}
