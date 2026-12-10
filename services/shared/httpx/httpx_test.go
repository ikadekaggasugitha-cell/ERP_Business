package httpx

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/sinergiinvestasiproperti/erp/services/shared/telemetry"
)

func TestDecodeJSONRejectsTrailingDataAndUnknownFields(t *testing.T) {
	var dst struct {
		Name string `json:"name"`
	}
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"ok"}{"extra":1}`))
	rec := httptest.NewRecorder()
	if err := DecodeJSON(rec, req, &dst); err == nil {
		t.Fatal("expected trailing JSON error")
	}

	req = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"unknown":1}`))
	rec = httptest.NewRecorder()
	if err := DecodeJSON(rec, req, &dst); err == nil {
		t.Fatal("expected unknown field error")
	}

	req = httptest.NewRequest(http.MethodPost, "/", strings.NewReader("   \n"))
	rec = httptest.NewRecorder()
	if err := DecodeOptionalJSON(rec, req, &dst); err != nil {
		t.Fatalf("expected nil on whitespace-only optional body, got %v", err)
	}

	req = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"ok"}{"extra":1}`))
	rec = httptest.NewRecorder()
	if err := DecodeOptionalJSON(rec, req, &dst); err == nil {
		t.Fatal("expected trailing JSON error in DecodeOptionalJSON")
	}
}

func TestWriteErrorUnwrapsAPIErrorAndMasks5xx(t *testing.T) {
	wrapped := fmt.Errorf("outer: %w", Unprocessable("GL_JOURNAL_UNBALANCED", "debit != credit"))
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	rec := httptest.NewRecorder()
	WriteError(rec, req, wrapped)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "GL_JOURNAL_UNBALANCED") {
		t.Fatalf("missing wrapped error code in %s", rec.Body.String())
	}

	rec = httptest.NewRecorder()
	WriteError(rec, req, fmt.Errorf("secret db credentials leaked"))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "secret db credentials") {
		t.Fatalf("5xx body leaked internal error: %s", rec.Body.String())
	}
}

func TestMapDBErrorSQLSTATE(t *testing.T) {
	rlsErr := &pgconn.PgError{Code: "42501", Message: "new row violates row-level security policy"}
	ae := MapDBError(rlsErr, "").(*APIError)
	if ae.Status != http.StatusNotFound {
		t.Fatalf("42501 mapped to %d, want 404", ae.Status)
	}

	dupErr := &pgconn.PgError{Code: "23505"}
	ae = MapDBError(dupErr, "duplicate journal").(*APIError)
	if ae.Status != http.StatusConflict {
		t.Fatalf("23505 mapped to %d, want 409", ae.Status)
	}
}

func TestIdemStoreNeverEvictsInFlightAndDetectsHashMismatch(t *testing.T) {
	s := &IdemStore{m: make(map[string]*idemEntry), ttl: time.Hour, max: 2}
	if res := s.ReserveWithHash("org1", "inflight", "h1"); res != ReserveAcquired {
		t.Fatalf("reserve inflight = %v", res)
	}
	_ = s.ReserveWithHash("org1", "done1", "h2")
	s.SaveWithHash("org1", "done1", "h2", http.StatusCreated, []byte(`{"id":"1"}`))
	// Inserting another entry hits max=2; evictLocked must evict done1, NOT inflight.
	if res := s.ReserveWithHash("org1", "k3", "h3"); res != ReserveAcquired {
		t.Fatalf("reserve k3 = %v", res)
	}
	if _, ok := s.m["org1|inflight"]; !ok {
		t.Fatal("in-flight key was evicted")
	}

	rec := httptest.NewRecorder()
	s.SaveWithHash("org1", "k3", "h3", http.StatusCreated, []byte(`{"id":"3"}`))
	if !s.ReplayWithHash(rec, "org1", "k3", "different-hash") {
		t.Fatal("expected ReplayWithHash to write 409 conflict on hash mismatch")
	}
	if rec.Code != http.StatusConflict {
		t.Fatalf("hash mismatch status = %d, want 409", rec.Code)
	}
}

func TestMiddlewareExtractsScopeRolesAndPermissions(t *testing.T) {
	orgA := uuid.NewString()
	sysOrg := "00000000-0000-0000-0000-000000000000"
	uid := uuid.NewString()

	var gotScope []uuid.UUID
	var hasGLApprove bool
	h := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotScope = Scope(r.Context())
		hasGLApprove = HasPermission(r.Context(), "gl.approve")
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/journal-entries", nil)
	req.Header.Set("X-Organization-Id", orgA+","+sysOrg)
	req.Header.Set("X-User-Id", uid)
	req.Header.Set("X-Roles", "FINANCE_MANAGER")
	req.Header.Set("X-Permissions", "gl.read,gl.approve")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if len(gotScope) != 2 || gotScope[0].String() != orgA || gotScope[1].String() != sysOrg {
		t.Fatalf("unexpected scope: %+v", gotScope)
	}
	if !hasGLApprove {
		t.Fatal("expected gl.approve permission to be true")
	}
}

func TestHasPermissionNormalizesDotAndColon(t *testing.T) {
	var checks [4]bool
	h := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		checks[0] = HasPermission(ctx, "gl.read")
		checks[1] = HasPermission(ctx, "reporting.read")
		checks[2] = HasPermission(ctx, "gl.approve")
		checks[3] = HasPermission(ctx, "gl.approve") && !HasPermission(ctx, "ap.approve")
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Permissions", "gl:read,reporting:read,gl:approve,ap:write")
	h.ServeHTTP(httptest.NewRecorder(), req)

	if !checks[0] || !checks[1] || !checks[2] || !checks[3] {
		t.Fatalf("permission normalization checks failed: %+v", checks)
	}
}

func TestBeginIdempotentAndSaveIDResponse(t *testing.T) {
	idem := NewIdemStore()
	scope := []uuid.UUID{uuid.New()}

	type payload struct {
		Name string `json:"name"`
	}
	var p1 payload
	req := httptest.NewRequest(http.MethodPost, "/items", strings.NewReader(`{"name":"alpha"}`))
	req.Header.Set("Idempotency-Key", "k-1")
	rec := httptest.NewRecorder()
	k, h, rel, done := BeginIdempotent(rec, req, idem, scope, &p1)
	if done || p1.Name != "alpha" {
		t.Fatalf("unexpected BeginIdempotent result done=%v name=%q", done, p1.Name)
	}
	SaveIDResponse(rec, idem, scope, k, h, http.StatusCreated, 1, map[string]string{"id": "1"})
	rel()
	if rec.Header().Get("ETag") != `"1"` {
		t.Fatalf("expected ETag \"1\", got %q", rec.Header().Get("ETag"))
	}

	// Same key + same payload replays cleanly.
	var p2 payload
	req2 := httptest.NewRequest(http.MethodPost, "/items", strings.NewReader(`{"name":"alpha"}`))
	req2.Header.Set("Idempotency-Key", "k-1")
	rec2 := httptest.NewRecorder()
	_, _, _, done2 := BeginIdempotent(rec2, req2, idem, scope, &p2)
	if !done2 || rec2.Code != http.StatusCreated || rec2.Header().Get("Idempotency-Replayed") != "true" {
		t.Fatalf("expected replay 201, got done=%v status=%d", done2, rec2.Code)
	}

	// Same key + different payload rejects with 409 conflict.
	var p3 payload
	req3 := httptest.NewRequest(http.MethodPost, "/items", strings.NewReader(`{"name":"beta"}`))
	req3.Header.Set("Idempotency-Key", "k-1")
	rec3 := httptest.NewRecorder()
	_, _, _, done3 := BeginIdempotent(rec3, req3, idem, scope, &p3)
	if !done3 || rec3.Code != http.StatusConflict {
		t.Fatalf("expected 409 conflict, got done=%v status=%d", done3, rec3.Code)
	}
}

func TestRequirePermissionEnforceRBAC(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	if err := RequirePermission(req, "gl.read"); err != nil {
		t.Fatalf("expected nil when REQUIRE_RBAC unset and no headers, got %v", err)
	}

	t.Setenv("REQUIRE_RBAC", "true")
	if err := RequirePermission(req, "gl.read"); err == nil {
		t.Fatal("expected forbidden error when REQUIRE_RBAC=true and headers absent")
	}

	// Admin roles must NOT bypass explicit permission checks (SoD invariant).
	var adminCanApprove, adminCanManageUsers bool
	h := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		adminCanApprove = HasPermission(r.Context(), "gl.approve")
		adminCanManageUsers = HasPermission(r.Context(), "user:write")
		w.WriteHeader(http.StatusOK)
	}))
	adminReq := httptest.NewRequest(http.MethodPost, "/test", nil)
	adminReq.Header.Set("X-Roles", "SYSTEM_ADMIN")
	adminReq.Header.Set("X-Permissions", "user:write,security:write")
	h.ServeHTTP(httptest.NewRecorder(), adminReq)
	if adminCanApprove {
		t.Fatal("SYSTEM_ADMIN without explicit gl.approve must NOT bypass HasPermission")
	}
	if !adminCanManageUsers {
		t.Fatal("SYSTEM_ADMIN with explicit user:write must pass HasPermission")
	}
}

func TestMetricsStatusWriterSupportsFlusherAndUnwrap(t *testing.T) {
	rec := httptest.NewRecorder()
	m := NewMetrics("test-svc")
	var flushed bool
	h := m.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
		if err := http.NewResponseController(w).Flush(); err != nil {
			t.Fatalf("Flush via ResponseController failed: %v", err)
		}
		flushed = rec.Flushed
	}))
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/stream", nil))
	if !flushed || rec.Code != http.StatusAccepted {
		t.Fatalf("unexpected flushed=%v code=%d", flushed, rec.Code)
	}
}

func TestBeginIdempotentScopesByRouteAndReplaysETag(t *testing.T) {
	idem := NewIdemStore()
	scope := []uuid.UUID{uuid.New()}

	type payload struct {
		Name string `json:"name"`
	}
	var p1 payload
	req1 := httptest.NewRequest(http.MethodPost, "/items", strings.NewReader(`{"name":"alpha"}`))
	req1.Header.Set("Idempotency-Key", "shared-key")
	rec1 := httptest.NewRecorder()
	k1, h1, rel1, done1 := BeginIdempotent(rec1, req1, idem, scope, &p1)
	if done1 {
		t.Fatal("expected first /items request not to replay")
	}
	SaveIDResponse(rec1, idem, scope, k1, h1, http.StatusCreated, 3, map[string]string{"id": "1"})
	rel1()

	// Replay on /items returns ETag "3".
	var p1Replay payload
	req1Replay := httptest.NewRequest(http.MethodPost, "/items", strings.NewReader(`{"name":"alpha"}`))
	req1Replay.Header.Set("Idempotency-Key", "shared-key")
	rec1Replay := httptest.NewRecorder()
	_, _, _, doneReplay := BeginIdempotent(rec1Replay, req1Replay, idem, scope, &p1Replay)
	if !doneReplay || rec1Replay.Header().Get("ETag") != `"3"` {
		t.Fatalf("expected replay with ETag \"3\", got done=%v etag=%q", doneReplay, rec1Replay.Header().Get("ETag"))
	}

	// Same Idempotency-Key on a DIFFERENT route (/parties) must NOT collide with /items.
	var p2 payload
	req2 := httptest.NewRequest(http.MethodPost, "/parties", strings.NewReader(`{"name":"beta"}`))
	req2.Header.Set("Idempotency-Key", "shared-key")
	rec2 := httptest.NewRecorder()
	_, _, rel2, done2 := BeginIdempotent(rec2, req2, idem, scope, &p2)
	defer rel2()
	if done2 || p2.Name != "beta" {
		t.Fatalf("expected /parties with same Idempotency-Key not to collide with /items, got done=%v", done2)
	}
}

func TestGatewayHMACAndSystemOrgMutationGuard(t *testing.T) {
	t.Setenv("REQUIRE_GATEWAY_SIGNATURE", "true")
	t.Setenv("GATEWAY_HMAC_SECRET", "unit-test-hmac-secret-32-bytes-ok")

	tenantID := uuid.New()
	var capturedScope []uuid.UUID
	var scopeErr error

	h := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedScope, scopeErr = RequireScope(r)
		if scopeErr != nil {
			WriteError(w, r, scopeErr)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))

	// 1. Unsigned request is rejected when REQUIRE_GATEWAY_SIGNATURE=true.
	req := httptest.NewRequest(http.MethodPost, "/items", nil)
	req.Header.Set("X-Organization-Id", tenantID.String())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on unsigned request, got %d", rec.Code)
	}

	// 2. Signed request with tenant + systemOrg strips systemOrg on POST.
	req = httptest.NewRequest(http.MethodPost, "/items", nil)
	req.Header.Set("X-Organization-Id", tenantID.String()+",00000000-0000-0000-0000-000000000000")
	req.Header.Set("X-Org-Scope", tenantID.String()+",00000000-0000-0000-0000-000000000000")
	req.Header.Set("X-User-Id", uuid.NewString())
	req.Header.Set("X-Roles", "FINANCE_MANAGER")
	SignGatewayRequest(req, []byte("unit-test-hmac-secret-32-bytes-ok"))
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || len(capturedScope) != 1 || capturedScope[0] != tenantID {
		t.Fatalf("expected tenant-only scope [%s], got code=%d scope=%v", tenantID, rec.Code, capturedScope)
	}

	// 3. Signed POST with systemOrg as primary active org is rejected with 403.
	req = httptest.NewRequest(http.MethodPost, "/items", nil)
	req.Header.Set("X-Organization-Id", "00000000-0000-0000-0000-000000000000")
	SignGatewayRequest(req, []byte("unit-test-hmac-secret-32-bytes-ok"))
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when systemOrg is active org on POST, got %d", rec.Code)
	}
}

func TestTieredAdminDelegationMatrix(t *testing.T) {
	if !CanDelegateTier(AdminTierSystem, AdminTierHolding) {
		t.Fatal("SYSTEM_ADMIN must be able to delegate HOLDING_ADMIN")
	}
	if !CanDelegateTier(AdminTierHolding, AdminTierSubsidiary) {
		t.Fatal("HOLDING_ADMIN must be able to delegate SUBSIDIARY_ADMIN")
	}
	if CanDelegateTier(AdminTierHolding, AdminTierSystem) || CanDelegateTier(AdminTierHolding, AdminTierHolding) {
		t.Fatal("HOLDING_ADMIN must NOT be able to delegate SYSTEM_ADMIN or peer HOLDING_ADMIN")
	}
	if !CanDelegateTier(AdminTierSubsidiary, AdminTierBranch) || !CanDelegateTier(AdminTierSubsidiary, AdminTierNone) {
		t.Fatal("SUBSIDIARY_ADMIN must be able to delegate BRANCH_ADMIN and functional roles")
	}
	if CanDelegateTier(AdminTierSubsidiary, AdminTierHolding) || CanDelegateTier(AdminTierSubsidiary, AdminTierSubsidiary) {
		t.Fatal("SUBSIDIARY_ADMIN must NOT be able to delegate HOLDING_ADMIN or peer SUBSIDIARY_ADMIN")
	}
	if !CanDelegateTier(AdminTierBranch, AdminTierNone) || CanDelegateTier(AdminTierBranch, AdminTierBranch) {
		t.Fatal("BRANCH_ADMIN must only delegate functional roles")
	}
	if CanDelegateTier(AdminTierNone, AdminTierNone) {
		t.Fatal("non-admin must not delegate roles")
	}
}

func TestSanitizeCSVCellAndWriteCSV(t *testing.T) {
	if got := SanitizeCSVCell("-125000.50"); got != "-125000.50" {
		t.Fatalf("expected valid negative decimal preserved, got %q", got)
	}
	for _, raw := range []string{"=CMD()", "+SUM(A1)", "-cmd", "@SUM(1)", "\tfoo"} {
		if got := SanitizeCSVCell(raw); !strings.HasPrefix(got, "'") {
			t.Fatalf("expected formula prefix neutralized for %q, got %q", raw, got)
		}
	}

	rec := httptest.NewRecorder()
	if err := WriteCSV(rec, "report.csv", []string{"Code", "Amount"}, [][]string{{"=evil", "-500.25"}}); err != nil {
		t.Fatalf("WriteCSV error: %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/csv") {
		t.Fatalf("unexpected content-type: %q", ct)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "'=evil,-500.25") {
		t.Fatalf("unexpected CSV body: %q", body)
	}
	if got := FirstNonEmpty("  ", "\t", "alpha", "beta"); got != "alpha" {
		t.Fatalf("FirstNonEmpty got %q, want alpha", got)
	}
	if got := FirstNonEmpty("", " "); got != "" {
		t.Fatalf("FirstNonEmpty empty got %q, want empty", got)
	}
}

func TestMiddlewareSetsDefaultDeadlineAndParsePathUUID(t *testing.T) {
	var hasDeadline bool
	mux := http.NewServeMux()
	mux.HandleFunc("GET /items/{id}", func(w http.ResponseWriter, r *http.Request) {
		_, hasDeadline = r.Context().Deadline()
		id, err := ParsePathUUID(r, "id")
		if err != nil {
			WriteError(w, r, err)
			return
		}
		WriteJSON(w, http.StatusOK, map[string]string{"id": id.String()})
	})

	h := Middleware(mux)

	req := httptest.NewRequest(http.MethodGet, "/items/11111111-1111-1111-1111-111111111111", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !hasDeadline {
		t.Fatalf("expected 200 and request deadline, got status=%d hasDeadline=%v", rec.Code, hasDeadline)
	}

	badReq := httptest.NewRequest(http.MethodGet, "/items/not-a-uuid", nil)
	badRec := httptest.NewRecorder()
	h.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid path UUID, got %d", badRec.Code)
	}
}

func TestRequireReadAndRequireWrite(t *testing.T) {
	orgID := uuid.New()
	userID := uuid.New()

	// Missing scope -> 401
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/items", nil)
	if scope, ok := RequireRead(rec, req, "ap:read"); ok || scope != nil || rec.Code != http.StatusUnauthorized {
		t.Fatalf("RequireRead missing scope: ok=%v code=%d", ok, rec.Code)
	}

	// Scope present, permission denied -> 403
	var readOK bool
	var gotScope []uuid.UUID
	hRead := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotScope, readOK = RequireRead(w, r, "ap:read")
	}))
	req = httptest.NewRequest(http.MethodGet, "/items", nil)
	req.Header.Set("X-Organization-Id", orgID.String())
	req.Header.Set("X-Permissions", "gl:read")
	rec = httptest.NewRecorder()
	hRead.ServeHTTP(rec, req)
	if readOK || rec.Code != http.StatusForbidden {
		t.Fatalf("RequireRead missing perm: ok=%v code=%d", readOK, rec.Code)
	}

	// Scope + permission -> ok
	req = httptest.NewRequest(http.MethodGet, "/items", nil)
	req.Header.Set("X-Organization-Id", orgID.String())
	req.Header.Set("X-Permissions", "ap:read")
	rec = httptest.NewRecorder()
	hRead.ServeHTTP(rec, req)
	if !readOK || len(gotScope) != 1 || gotScope[0] != orgID {
		t.Fatalf("RequireRead success: ok=%v scope=%v", readOK, gotScope)
	}

	// RequireWrite: missing user -> 401
	var writeOK bool
	var gotUser uuid.UUID
	hWrite := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotScope, gotUser, writeOK = RequireWrite(w, r, "ap:write")
	}))
	req = httptest.NewRequest(http.MethodPost, "/items", nil)
	req.Header.Set("X-Organization-Id", orgID.String())
	req.Header.Set("X-Permissions", "ap:write")
	rec = httptest.NewRecorder()
	hWrite.ServeHTTP(rec, req)
	if writeOK || rec.Code != http.StatusUnauthorized {
		t.Fatalf("RequireWrite missing user: ok=%v code=%d", writeOK, rec.Code)
	}

	// RequireWrite: missing permission -> 403
	req = httptest.NewRequest(http.MethodPost, "/items", nil)
	req.Header.Set("X-Organization-Id", orgID.String())
	req.Header.Set("X-User-Id", userID.String())
	req.Header.Set("X-Permissions", "ap:read")
	rec = httptest.NewRecorder()
	hWrite.ServeHTTP(rec, req)
	if writeOK || rec.Code != http.StatusForbidden {
		t.Fatalf("RequireWrite missing perm: ok=%v code=%d", writeOK, rec.Code)
	}

	// RequireWrite: scope + user + permission -> ok
	req = httptest.NewRequest(http.MethodPost, "/items", nil)
	req.Header.Set("X-Organization-Id", orgID.String())
	req.Header.Set("X-User-Id", userID.String())
	req.Header.Set("X-Permissions", "ap:write")
	rec = httptest.NewRecorder()
	hWrite.ServeHTTP(rec, req)
	if !writeOK || len(gotScope) != 1 || gotScope[0] != orgID || gotUser != userID {
		t.Fatalf("RequireWrite success: ok=%v scope=%v user=%s", writeOK, gotScope, gotUser)
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("boom") }

func TestBeginIdempotentOptional(t *testing.T) {
	idem := NewIdemStore()
	scope := []uuid.UUID{uuid.New()}

	// 1. Nil body + nil dst defaults to "{}" and replays cleanly.
	req := httptest.NewRequest(http.MethodPost, "/budgets/1/approve", nil)
	req.Body = nil
	req.Header.Set("Idempotency-Key", "opt-1")
	rec := httptest.NewRecorder()
	k, h, rel, done := BeginIdempotentOptional(rec, req, idem, scope, nil)
	if done {
		t.Fatalf("expected first nil-body request not done, code=%d body=%s", rec.Code, rec.Body.String())
	}
	SaveIDResponse(rec, idem, scope, k, h, http.StatusOK, 2, map[string]string{"status": "Approved"})
	rel()

	// Whitespace-only body matches "{}" hash and replays.
	req2 := httptest.NewRequest(http.MethodPost, "/budgets/1/approve", strings.NewReader("   \n\t "))
	req2.Header.Set("Idempotency-Key", "opt-1")
	rec2 := httptest.NewRecorder()
	_, _, _, done2 := BeginIdempotentOptional(rec2, req2, idem, scope, nil)
	if !done2 || rec2.Code != http.StatusOK || rec2.Header().Get("Idempotency-Replayed") != "true" {
		t.Fatalf("expected whitespace body to replay 200, got done=%v code=%d", done2, rec2.Code)
	}

	// 2. Non-empty JSON body decodes into typed dst.
	var dst struct {
		Reason string `json:"reason"`
	}
	req3 := httptest.NewRequest(http.MethodPost, "/budgets/1/close", strings.NewReader(`{"reason":"done"}`))
	req3.Header.Set("Idempotency-Key", "opt-2")
	rec3 := httptest.NewRecorder()
	_, _, rel3, done3 := BeginIdempotentOptional(rec3, req3, idem, scope, &dst)
	defer rel3()
	if done3 || dst.Reason != "done" {
		t.Fatalf("expected decoded reason=done, got done=%v reason=%q", done3, dst.Reason)
	}

	// 3. Body exceeding 1 MiB limit returns 400 (even if whitespace).
	oversized := strings.Repeat(" ", maxBodyBytes+1)
	req4 := httptest.NewRequest(http.MethodPost, "/budgets/1/close", strings.NewReader(oversized))
	rec4 := httptest.NewRecorder()
	_, _, _, done4 := BeginIdempotentOptional(rec4, req4, idem, scope, nil)
	if !done4 || rec4.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on >1MiB body, got done=%v code=%d", done4, rec4.Code)
	}

	// 4. Body read error returns 400.
	req5 := httptest.NewRequest(http.MethodPost, "/budgets/1/close", io.NopCloser(errReader{}))
	rec5 := httptest.NewRecorder()
	_, _, _, done5 := BeginIdempotentOptional(rec5, req5, idem, scope, nil)
	if !done5 || rec5.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on read error, got done=%v code=%d", done5, rec5.Code)
	}
}

func TestDefaultStringAndRawJSONOrEmptyObj(t *testing.T) {
	if got := DefaultString("", "IDR"); got != "IDR" {
		t.Fatalf("DefaultString empty = %q, want IDR", got)
	}
	if got := DefaultString("   \t ", "IDR"); got != "IDR" {
		t.Fatalf("DefaultString blank = %q, want IDR", got)
	}
	if got := DefaultString("  USD  ", "IDR"); got != "USD" {
		t.Fatalf("DefaultString trimmed = %q, want USD", got)
	}

	if got := string(RawJSONOrEmptyObj(nil)); got != "{}" {
		t.Fatalf("RawJSONOrEmptyObj(nil) = %q, want {}", got)
	}
	if got := string(RawJSONOrEmptyObj([]byte("  \n "))); got != "{}" {
		t.Fatalf("RawJSONOrEmptyObj(blank) = %q, want {}", got)
	}
	if got := string(RawJSONOrEmptyObj([]byte(`{"a":1}`))); got != `{"a":1}` {
		t.Fatalf("RawJSONOrEmptyObj(valid) = %q", got)
	}
}

func TestHealthzHandlerAndRegisterOpsRoutes(t *testing.T) {
	// HealthzHandler: healthy with deadline check
	var hadDeadline bool
	hOK := HealthzHandler(func(ctx context.Context) error {
		_, hadDeadline = ctx.Deadline()
		return nil
	})
	rec := httptest.NewRecorder()
	hOK(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "ok" || !hadDeadline {
		t.Fatalf("healthz ok: code=%d body=%q deadline=%v", rec.Code, rec.Body.String(), hadDeadline)
	}

	// HealthzHandler: db down -> 503
	hErr := HealthzHandler(func(context.Context) error { return errors.New("conn refused") })
	rec = httptest.NewRecorder()
	hErr(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "db down") {
		t.Fatalf("healthz err: code=%d body=%q", rec.Code, rec.Body.String())
	}

	// RegisterOpsRoutes: mounts /healthz, /readyz (with ping prepended), /metrics
	mux := http.NewServeMux()
	var order []string
	var extraErr error
	metrics := RegisterOpsRoutes(mux, "test-ops",
		func(context.Context) error {
			order = append(order, "ping")
			return nil
		},
		func(context.Context) error {
			order = append(order, "kafka")
			return extraErr
		},
	)
	if metrics == nil {
		t.Fatal("expected non-nil Metrics from RegisterOpsRoutes")
	}

	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "ok" {
		t.Fatalf("GET /healthz: code=%d body=%q", rec.Code, rec.Body.String())
	}

	order = nil
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if rec.Code != http.StatusOK || len(order) != 2 || order[0] != "ping" || order[1] != "kafka" {
		t.Fatalf("GET /readyz ok: code=%d order=%v body=%s", rec.Code, order, rec.Body.String())
	}

	extraErr = errors.New("broker down")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "dependency_unavailable") || strings.Contains(rec.Body.String(), "broker down") {
		t.Fatalf("GET /readyz err: code=%d body=%s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, "erp_http_requests_total") {
		t.Fatalf("GET /metrics: code=%d body=%s", rec.Code, body)
	}
	if strings.Contains(body, "# TYPE erp_http_request_duration_ms_sum counter") {
		t.Fatalf("GET /metrics must not emit duplicate counter TYPE for histogram _sum: %s", body)
	}
}

type otlpRoundTripFunc func(*http.Request) (*http.Response, error)

func (f otlpRoundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestMiddlewareExportsOTLPSpanWhenInitFromEnvSet(t *testing.T) {
	received := make(chan string, 4)
	origTransport := http.DefaultTransport
	http.DefaultTransport = otlpRoundTripFunc(func(r *http.Request) (*http.Response, error) {
		b, _ := io.ReadAll(r.Body)
		received <- string(b)
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader("{}")),
			Header:     make(http.Header),
		}, nil
	})
	defer func() { http.DefaultTransport = origTransport }()

	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://otel-collector:4318")
	tr := telemetry.InitFromEnv("gl-service-test")
	if !tr.Enabled() {
		t.Fatal("expected telemetry tracer enabled")
	}

	h := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/journal-entries", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("middleware status=%d, want 200", rec.Code)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := tr.Shutdown(ctx); err != nil {
		t.Fatalf("tracer Shutdown: %v", err)
	}
	// Reset default tracer back to no-op so subsequent tests do not export spans.
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	_ = telemetry.InitFromEnv("noop")

	select {
	case payload := <-received:
		if !strings.Contains(payload, "gl-service-test") || !strings.Contains(payload, "GET /journal-entries") {
			t.Fatalf("unexpected OTLP span payload: %s", payload)
		}
	default:
		t.Fatal("expected OTLP collector to receive exported span")
	}
}
