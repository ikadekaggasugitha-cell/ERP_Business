package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/sinergiinvestasiproperti/erp/services/api-gateway/internal/proxy"
	"github.com/sinergiinvestasiproperti/erp/services/api-gateway/internal/sse"
)

func TestResolveDynamicUser_DoesNotFabricateViewerWhenRolesCatalogFails(t *testing.T) {
	userSvc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": "11111111-1111-1111-1111-111111111111",
			"organizationId": "` + defaultOrgID + `",
			"username": "admin.ho",
			"email": "admin.ho@sinergi.example.com",
			"fullName": "Admin Utama Head Office",
			"status": "Active",
			"roles": [
				{
					"organizationRefId": "` + defaultOrgID + `",
					"roleId": "22222222-2222-2222-2222-222222222222"
				}
			]
		}`))
	}))
	defer userSvc.Close()

	secSvc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "security-service temporarily unavailable", http.StatusServiceUnavailable)
	}))
	defer secSvc.Close()

	t.Setenv("USER_SERVICE_URL", userSvc.URL)
	t.Setenv("SECURITY_SERVICE_URL", secSvc.URL)

	dyn, ok := resolveDynamicUser(context.Background(), "admin.ho", []byte("test-secret"), "")
	if ok {
		t.Fatalf("expected resolveDynamicUser to return ok=false when security-service fails for user with assigned roles, got roles=%v", dyn.Roles)
	}
}

func TestLoginSessionCookieFitsUnder4KBForDualRoleAdmin(t *testing.T) {
	t.Setenv("USER_SERVICE_URL", "")
	t.Setenv("SECURITY_SERVICE_URL", "")

	router, err := proxy.NewRouter()
	if err != nil {
		t.Fatalf("NewRouter: %v", err)
	}
	mux := newGatewayMux(router, sse.NewHub(), []byte("test-gateway-secret"), true, false)

	loginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"username":"admin.finance","password":"dev"}`))
	loginReq.Header.Set("Content-Type", "application/json")
	loginRec := httptest.NewRecorder()
	mux.ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusOK {
		t.Fatalf("login failed: %d %s", loginRec.Code, loginRec.Body.String())
	}

	var sessCookie *http.Cookie
	for _, c := range loginRec.Result().Cookies() {
		if c.Name == sessionCookie {
			sessCookie = c
			break
		}
	}
	if sessCookie == nil {
		t.Fatalf("expected %s cookie on login response", sessionCookie)
	}
	if totalLen := len(sessCookie.Name) + len(sessCookie.Value); totalLen >= 3500 {
		t.Fatalf("session cookie too large for browser RFC 6265 limit: got %d bytes, want < 3500", totalLen)
	}

	meReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	meReq.AddCookie(sessCookie)
	meRec := httptest.NewRecorder()
	mux.ServeHTTP(meRec, meReq)
	if meRec.Code != http.StatusOK {
		t.Fatalf("/auth/me with cookie failed: %d %s", meRec.Code, meRec.Body.String())
	}

	var meBody struct {
		User struct {
			Roles       []string `json:"roles"`
			Permissions []string `json:"permissions"`
		} `json:"user"`
	}
	if err := json.Unmarshal(meRec.Body.Bytes(), &meBody); err != nil {
		t.Fatalf("decode /auth/me: %v", err)
	}
	for _, wantPerm := range []string{"org:write", "user:write", "gl:read", "reporting:read"} {
		if !slices.Contains(meBody.User.Permissions, wantPerm) {
			t.Fatalf("expected expanded /auth/me permissions to contain %q, got %v", wantPerm, meBody.User.Permissions)
		}
	}
}
