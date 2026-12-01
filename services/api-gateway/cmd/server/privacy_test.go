package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPublicDeletionRequestAcceptsValidEmail(t *testing.T) {
	mux := newGatewayMux(nil, nil, []byte("test-secret-012345678901234567890123456789"), false, false)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/privacy/deletion-requests", strings.NewReader(`{"email":"user@sinergibusiness.com","reason":"close account"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("expected 202 Accepted, got %d: %s", rec.Code, rec.Body.String())
	}
	var out struct {
		Ticket string `json:"ticket"`
		Status string `json:"status"`
		Email  string `json:"email"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if !strings.HasPrefix(out.Ticket, "DSR-") || out.Status != "RECEIVED" || out.Email != "user@sinergibusiness.com" {
		t.Fatalf("unexpected response: %+v", out)
	}
}

func TestPublicDeletionRequestRejectsInvalidEmail(t *testing.T) {
	mux := newGatewayMux(nil, nil, []byte("test-secret-012345678901234567890123456789"), false, false)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/privacy/deletion-requests", strings.NewReader(`{"email":"not-an-email"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request, got %d: %s", rec.Code, rec.Body.String())
	}
}
