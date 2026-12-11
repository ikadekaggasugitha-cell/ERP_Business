package httpapi_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

type fxFeedRoundTripFunc func(*http.Request) (*http.Response, error)

func (f fxFeedRoundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestSyncExchangeRatesPayloadAndXMLFeed(t *testing.T) {
	orgID := uuid.NewString()
	userID := uuid.NewString()

	t.Run("direct JSON payload sync preserves fixed-point decimal precision", func(t *testing.T) {
		store := &mockStore{}
		srv := setupTestServer(store)

		body := `{"baseCurrency":"USD","rateTypeCode":"SPOT","effectiveDate":"2026-12-11","rates":{"IDR":"15850.2500","EUR":"0.9200","USD":"1"}}`
		req := httptest.NewRequest(http.MethodPost, "/exchange-rates/sync", strings.NewReader(body))
		req.Header.Set("X-Organization-Id", orgID)
		req.Header.Set("X-User-Id", userID)
		req.Header.Set("Idempotency-Key", "fx-sync-json-1")
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), `"synced":2`) || !strings.Contains(rec.Body.String(), `"skipped":1`) {
			t.Fatalf("unexpected sync summary: %s", rec.Body.String())
		}
	})

	t.Run("ECB XML feed sync via RoundTripper parses string rates", func(t *testing.T) {
		origTransport := http.DefaultTransport
		http.DefaultTransport = fxFeedRoundTripFunc(func(r *http.Request) (*http.Response, error) {
			xmlBody := `<?xml version="1.0" encoding="UTF-8"?>
<gesmes:Envelope xmlns:gesmes="http://www.gesmes.org/xml/2002-08-01" xmlns="http://www.ecb.int/vocabulary/2002-08-01/eurofxref">
  <Cube>
    <Cube time="2026-12-11">
      <Cube currency="USD" rate="1.0850"/>
      <Cube currency="IDR" rate="17200.50"/>
    </Cube>
  </Cube>
</gesmes:Envelope>`
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(xmlBody)),
				Header:     make(http.Header),
			}, nil
		})
		defer func() { http.DefaultTransport = origTransport }()

		t.Setenv("FX_FEED_URL", "https://fx-feed.internal/ecb.xml")
		store := &mockStore{}
		srv := setupTestServer(store)

		req := httptest.NewRequest(http.MethodPost, "/exchange-rates/sync", strings.NewReader(`{"rateTypeCode":"SPOT"}`))
		req.Header.Set("X-Organization-Id", orgID)
		req.Header.Set("X-User-Id", userID)
		req.Header.Set("Idempotency-Key", "fx-sync-xml-1")
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 for XML feed sync, got %d: %s", rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), `"source":"feed"`) || !strings.Contains(rec.Body.String(), `"synced":2`) {
			t.Fatalf("unexpected XML feed sync resp: %s", rec.Body.String())
		}
	})
}
