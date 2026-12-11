package dispatcher

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestSignVerifyValidateURLBackoffAndDeliver(t *testing.T) {
	payload := []byte(`{"event":"ap.invoice.recorded"}`)
	sig := SignWebhookPayload("top-secret", payload)
	if !strings.HasPrefix(sig, "sha256=") || !VerifyWebhookSignature("top-secret", payload, sig) {
		t.Fatalf("HMAC signature verification failed: %q", sig)
	}
	if VerifyWebhookSignature("wrong-secret", payload, sig) {
		t.Fatal("expected verification failure for wrong secret")
	}

	if err := ValidateTargetURL("http://169.254.169.254/latest/meta-data"); err == nil {
		t.Fatal("expected SSRF error for metadata IP")
	}
	if err := ValidateTargetURL("ftp://example.com/hook"); err == nil {
		t.Fatal("expected error for non-http scheme")
	}
	if err := ValidateTargetURL("https://hooks.partner.co.id/erp"); err != nil {
		t.Fatalf("expected valid https targetUrl, got %v", err)
	}

	if NextBackoff(0) != 5*time.Second || NextBackoff(2) != 20*time.Second || NextBackoff(15) != time.Hour {
		t.Fatalf("unexpected backoff sequence")
	}

	var gotSig, gotEvent string
	client := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			gotSig = r.Header.Get("X-ERP-Signature-256")
			gotEvent = r.Header.Get("X-ERP-Event")
			return &http.Response{
				StatusCode: http.StatusAccepted,
				Body:       io.NopCloser(strings.NewReader("ok")),
				Header:     make(http.Header),
			}, nil
		}),
	}
	code, err := DeliverWebhook(context.Background(), client, "https://hooks.partner.co.id/erp", "top-secret", "del-1", "ap.invoice.recorded", payload)
	if err != nil || code != http.StatusAccepted || gotSig != sig || gotEvent != "ap.invoice.recorded" {
		t.Fatalf("DeliverWebhook failed: code=%d err=%v sig=%q event=%q", code, err, gotSig, gotEvent)
	}
}
