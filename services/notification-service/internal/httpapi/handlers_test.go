package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/notification-service/internal/dispatcher"
	"github.com/sinergiinvestasiproperti/erp/services/notification-service/internal/ntfdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

type ntfRoundTrip func(*http.Request) (*http.Response, error)

func (f ntfRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type fakeNotificationStore struct {
	delivStatus string
	failRetry   bool
}

func (f *fakeNotificationStore) CreateTemplate(_ context.Context, scope []uuid.UUID, arg ntfdb.CreateTemplateParams) (ntfdb.CreateTemplateRow, error) {
	return ntfdb.CreateTemplateRow{ID: uuid.New(), OrganizationID: scope[0], Code: arg.Code, Channel: arg.Channel, RowVersion: 1}, nil
}

func (f *fakeNotificationStore) GetTemplateByCodeChannel(_ context.Context, scope []uuid.UUID, code, ch string) (ntfdb.GetTemplateByCodeChannelRow, error) {
	return ntfdb.GetTemplateByCodeChannelRow{ID: uuid.New(), OrganizationID: scope[0], Code: code, Channel: ch, SubjectTemplate: "Invoice Issued", BodyTemplate: "Dear customer"}, nil
}

func (f *fakeNotificationStore) ListTemplates(_ context.Context, scope []uuid.UUID, _, _ int32) ([]ntfdb.ListTemplatesRow, int64, error) {
	return []ntfdb.ListTemplatesRow{{ID: uuid.New(), OrganizationID: scope[0], Code: "INV_READY", Channel: "EMAIL", RowVersion: 1}}, 1, nil
}

func (f *fakeNotificationStore) CreateMessageAndEmit(_ context.Context, scope []uuid.UUID, arg ntfdb.CreateMessageParams, _ ntfdb.InsertOutboxParams) (ntfdb.CreateMessageRow, error) {
	return ntfdb.CreateMessageRow{ID: uuid.New(), OrganizationID: scope[0], Channel: arg.Channel, Recipient: arg.Recipient, Subject: arg.Subject, Status: arg.Status, AttemptCount: 1, RowVersion: 1}, nil
}

func (f *fakeNotificationStore) ListMessages(_ context.Context, _ []uuid.UUID, _, _ int32) ([]ntfdb.ListMessagesRow, int64, error) {
	return []ntfdb.ListMessagesRow{}, 0, nil
}

func (f *fakeNotificationStore) CreateWebhookEndpoint(_ context.Context, scope []uuid.UUID, arg ntfdb.CreateWebhookEndpointParams) (ntfdb.CreateWebhookEndpointRow, error) {
	return ntfdb.CreateWebhookEndpointRow{ID: uuid.MustParse("50000000-0000-0000-0000-000000000001"), OrganizationID: scope[0], Name: arg.Name, TargetUrl: arg.TargetUrl, RowVersion: 1}, nil
}

func (f *fakeNotificationStore) GetWebhookEndpoint(_ context.Context, scope []uuid.UUID, id uuid.UUID) (ntfdb.GetWebhookEndpointRow, error) {
	target := "https://hooks.partner.co.id/erp"
	return ntfdb.GetWebhookEndpointRow{ID: id, OrganizationID: scope[0], Name: "Partner Hook", TargetUrl: target, SigningSecret: "sec-1", IsActive: true, RowVersion: 1}, nil
}

func (f *fakeNotificationStore) ListWebhookEndpoints(_ context.Context, _ []uuid.UUID, _, _ int32) ([]ntfdb.ListWebhookEndpointsRow, int64, error) {
	return []ntfdb.ListWebhookEndpointsRow{}, 0, nil
}

func (f *fakeNotificationStore) UpdateWebhookEndpoint(_ context.Context, _ []uuid.UUID, arg ntfdb.UpdateWebhookEndpointParams) (int32, error) {
	return arg.RowVersion + 1, nil
}

func (f *fakeNotificationStore) DeleteWebhookEndpoint(_ context.Context, _ []uuid.UUID, _ ntfdb.DeleteWebhookEndpointParams) (int64, error) {
	return 1, nil
}

func (f *fakeNotificationStore) GetWebhookDelivery(_ context.Context, scope []uuid.UUID, id uuid.UUID) (ntfdb.GetWebhookDeliveryRow, error) {
	return ntfdb.GetWebhookDeliveryRow{
		ID:             id,
		OrganizationID: scope[0],
		EndpointID:     uuid.MustParse("50000000-0000-0000-0000-000000000001"),
		EventID:        uuid.New(),
		EventType:      "ap.invoice.recorded",
		Payload:        []byte(`{"invoiceNo":"INV-1"}`),
		Status:         "Pending",
		AttemptCount:   4,
		MaxAttempts:    5,
		RowVersion:     1,
	}, nil
}

func (f *fakeNotificationStore) ListWebhookDeliveries(_ context.Context, _ []uuid.UUID, _, _ int32) ([]ntfdb.ListWebhookDeliveriesRow, int64, error) {
	return []ntfdb.ListWebhookDeliveriesRow{}, 0, nil
}

func (f *fakeNotificationStore) UpdateWebhookDeliveryAttemptAndEmit(_ context.Context, _ []uuid.UUID, arg ntfdb.UpdateWebhookDeliveryAttemptParams, _ *ntfdb.InsertOutboxParams) (int32, error) {
	f.delivStatus = arg.Status
	return arg.RowVersion + 1, nil
}

func (f *fakeNotificationStore) RecordInboundWebhookAndEmit(_ context.Context, scope []uuid.UUID, arg ntfdb.RecordInboundWebhookLogParams, _ ntfdb.InsertOutboxParams) (ntfdb.RecordInboundWebhookLogRow, error) {
	return ntfdb.RecordInboundWebhookLogRow{ID: uuid.New(), OrganizationID: scope[0], Provider: arg.Provider, EventKey: arg.EventKey, SignatureValid: arg.SignatureValid, RowVersion: 1}, nil
}

func TestNotificationAndWebhookEndpoints(t *testing.T) {
	store := &fakeNotificationStore{}
	client := &http.Client{
		Transport: ntfRoundTrip(func(r *http.Request) (*http.Response, error) {
			status := http.StatusOK
			if store.failRetry {
				status = http.StatusInternalServerError
			}
			return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader("ok")), Header: make(http.Header)}, nil
		}),
	}
	mux := http.NewServeMux()
	NewServer(store, client).Register(mux)
	h := httpx.Middleware(mux)

	orgID := uuid.NewString()
	userID := uuid.NewString()
	call := func(method, path string, body any, extra map[string]string) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		if b, ok := body.([]byte); ok {
			buf.Write(b)
		} else if body != nil {
			_ = json.NewEncoder(&buf).Encode(body)
		}
		req := httptest.NewRequest(method, path, &buf)
		req.Header.Set("X-Organization-Id", orgID)
		req.Header.Set("X-User-Id", userID)
		req.Header.Set("X-Permissions", "notification:read,notification:write")
		req.Header.Set("Idempotency-Key", uuid.NewString())
		for k, v := range extra {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	if r := call(http.MethodPost, "/notifications/send", map[string]any{"channel": "EMAIL", "recipient": "fin@ex.co", "templateCode": "INV_READY"}, nil); r.Code != http.StatusCreated || !strings.Contains(r.Body.String(), `"status":"Sent"`) {
		t.Fatalf("send notification got %d: %s", r.Code, r.Body.String())
	}

	if r := call(http.MethodPost, "/webhooks/endpoints", map[string]any{"name": "SSRF", "targetUrl": "http://169.254.169.254/meta", "signingSecret": "s"}, nil); r.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 SSRF guard, got %d", r.Code)
	}
	if r := call(http.MethodPost, "/webhooks/endpoints", map[string]any{"name": "Partner", "targetUrl": "https://hooks.partner.co.id/erp", "signingSecret": "sec-1"}, nil); r.Code != http.StatusCreated {
		t.Fatalf("create endpoint got %d: %s", r.Code, r.Body.String())
	}

	delivID := "60000000-0000-0000-0000-000000000001"
	if r := call(http.MethodPost, "/webhooks/deliveries/"+delivID+"/retry", nil, nil); r.Code != http.StatusOK || store.delivStatus != "Delivered" {
		t.Fatalf("retry success got %d status=%s body=%s", r.Code, store.delivStatus, r.Body.String())
	}
	store.failRetry = true
	if r := call(http.MethodPost, "/webhooks/deliveries/"+delivID+"/retry", nil, nil); r.Code != http.StatusOK || store.delivStatus != "DeadLetter" {
		t.Fatalf("retry DLQ transition got %d status=%s body=%s", r.Code, store.delivStatus, r.Body.String())
	}

	t.Setenv("INBOUND_WEBHOOK_SECRET_BANK", "in-secret")
	raw := []byte(`{"ref":"TRX-99"}`)
	if r := call(http.MethodPost, "/webhooks/inbound/bank", raw, map[string]string{"X-Webhook-Signature": "sha256=bad"}); r.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on invalid inbound HMAC, got %d", r.Code)
	}
	validSig := dispatcher.SignWebhookPayload("in-secret", raw)
	if r := call(http.MethodPost, "/webhooks/inbound/bank", raw, map[string]string{"X-Webhook-Signature": validSig}); r.Code != http.StatusAccepted {
		t.Fatalf("expected 202 on valid inbound HMAC, got %d: %s", r.Code, r.Body.String())
	}
}
