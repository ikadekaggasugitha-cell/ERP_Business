package dms

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
)

func TestHTTPClientArchiveRegistersUploadsAndLinks(t *testing.T) {
	var (
		mu       sync.Mutex
		calls    []string
		uploaded []byte
		linkBody map[string]any
	)
	docID := uuid.New()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		calls = append(calls, r.Method+" "+r.URL.Path)
		if r.URL.Path != "/upload" {
			if r.Header.Get("X-Permissions") != "document:write" {
				t.Errorf("missing document:write permission header")
			}
			if r.Header.Get("X-Gateway-Signature") == "" {
				t.Errorf("missing gateway signature header")
			}
		}
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/documents":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["mimeType"] != "application/pdf" || body["category"] != "Output" {
				t.Errorf("unexpected create body: %v", body)
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":         docID.String(),
				"storageKey": body["storageKey"],
				"uploadUrl":  "http://" + r.Host + "/upload",
			})
		case r.Method == http.MethodPut && r.URL.Path == "/upload":
			uploaded, _ = io.ReadAll(r.Body)
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodPost && r.URL.Path == "/attachments":
			_ = json.NewDecoder(r.Body).Decode(&linkBody)
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := &HTTPClient{baseURL: srv.URL, client: srv.Client(), secret: []byte("secret")}
	org := uuid.New()
	entity := uuid.New()
	actor := uuid.New()
	res, err := client.Archive(context.Background(), []uuid.UUID{org}, actor, ArchiveInput{
		DocumentNo:     "OUT-1",
		Title:          "Purchase Order",
		StorageKey:     "org/outputs/OUT-1.pdf",
		ChecksumSHA256: "abc",
		EntityType:     "PO",
		EntityID:       entity,
		PDF:            []byte("%PDF-1.4 test"),
	})
	if err != nil {
		t.Fatalf("Archive: %v", err)
	}
	if res.DocumentID != docID || res.StorageKey != "org/outputs/OUT-1.pdf" {
		t.Fatalf("unexpected result: %+v", res)
	}
	if string(uploaded) != "%PDF-1.4 test" {
		t.Fatalf("uploaded bytes = %q", uploaded)
	}
	if linkBody["entityType"] != "PO" || linkBody["entityId"] != entity.String() || linkBody["documentId"] != docID.String() {
		t.Fatalf("unexpected attachment link: %v", linkBody)
	}
	got := strings.Join(calls, ",")
	if got != "POST /documents,PUT /upload,POST /attachments" {
		t.Fatalf("calls = %s", got)
	}
}

func TestHTTPClientArchiveErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":"boom"}`))
	}))
	defer srv.Close()
	client := &HTTPClient{baseURL: srv.URL, client: srv.Client(), secret: []byte("secret")}
	if _, err := client.Archive(context.Background(), []uuid.UUID{uuid.New()}, uuid.New(), ArchiveInput{DocumentNo: "X"}); err == nil || !strings.Contains(err.Error(), "status 500") {
		t.Fatalf("expected status error, got %v", err)
	}
	var nilClient *HTTPClient
	if _, err := nilClient.Archive(context.Background(), []uuid.UUID{uuid.New()}, uuid.New(), ArchiveInput{}); err == nil {
		t.Fatal("expected error when document-service is not configured")
	}
	if _, err := client.Archive(context.Background(), nil, uuid.New(), ArchiveInput{}); err == nil {
		t.Fatal("expected error for empty scope")
	}
}
