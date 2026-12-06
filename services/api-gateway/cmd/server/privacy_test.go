package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sinergiinvestasiproperti/erp/services/api-gateway/internal/proxy"
)

func TestPublicDeletionRequestEndpointDisabled(t *testing.T) {
	router, err := proxy.NewRouter()
	if err != nil {
		t.Fatalf("NewRouter: %v", err)
	}
	mux := newGatewayMux(router, nil, []byte("test-secret-012345678901234567890123456789"), false, false)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/privacy/deletion-requests", strings.NewReader(`{"email":"user@sinergibusiness.com","reason":"close account"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 Not Found for disabled public deletion endpoint, got %d: %s", rec.Code, rec.Body.String())
	}
}
