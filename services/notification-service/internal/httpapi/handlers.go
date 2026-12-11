package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/notification-service/internal/dispatcher"
	"github.com/sinergiinvestasiproperti/erp/services/notification-service/internal/ntfdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

type Store interface {
	CreateTemplate(ctx context.Context, scope []uuid.UUID, arg ntfdb.CreateTemplateParams) (ntfdb.CreateTemplateRow, error)
	GetTemplateByCodeChannel(ctx context.Context, scope []uuid.UUID, code, channel string) (ntfdb.GetTemplateByCodeChannelRow, error)
	ListTemplates(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]ntfdb.ListTemplatesRow, int64, error)
	CreateMessageAndEmit(ctx context.Context, scope []uuid.UUID, arg ntfdb.CreateMessageParams, ev ntfdb.InsertOutboxParams) (ntfdb.CreateMessageRow, error)
	ListMessages(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]ntfdb.ListMessagesRow, int64, error)
	CreateWebhookEndpoint(ctx context.Context, scope []uuid.UUID, arg ntfdb.CreateWebhookEndpointParams) (ntfdb.CreateWebhookEndpointRow, error)
	GetWebhookEndpoint(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (ntfdb.GetWebhookEndpointRow, error)
	ListWebhookEndpoints(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]ntfdb.ListWebhookEndpointsRow, int64, error)
	UpdateWebhookEndpoint(ctx context.Context, scope []uuid.UUID, arg ntfdb.UpdateWebhookEndpointParams) (int32, error)
	DeleteWebhookEndpoint(ctx context.Context, scope []uuid.UUID, arg ntfdb.DeleteWebhookEndpointParams) (int64, error)
	GetWebhookDelivery(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (ntfdb.GetWebhookDeliveryRow, error)
	ListWebhookDeliveries(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]ntfdb.ListWebhookDeliveriesRow, int64, error)
	UpdateWebhookDeliveryAttemptAndEmit(ctx context.Context, scope []uuid.UUID, arg ntfdb.UpdateWebhookDeliveryAttemptParams, ev *ntfdb.InsertOutboxParams) (int32, error)
	RecordInboundWebhookAndEmit(ctx context.Context, scope []uuid.UUID, arg ntfdb.RecordInboundWebhookLogParams, ev ntfdb.InsertOutboxParams) (ntfdb.RecordInboundWebhookLogRow, error)
}

type Server struct {
	repo       Store
	idem       *httpx.IdemStore
	httpClient *http.Client
}

func NewServer(repo Store, clients ...*http.Client) *Server {
	var c *http.Client
	if len(clients) > 0 {
		c = clients[0]
	}
	return &Server{repo: repo, idem: httpx.NewIdemStore(), httpClient: c}
}

func (s *Server) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /notifications/templates", s.listTemplates)
	mux.HandleFunc("POST /notifications/templates", s.createTemplate)
	mux.HandleFunc("GET /notifications/messages", s.listMessages)
	mux.HandleFunc("POST /notifications/send", s.sendNotification)
	mux.HandleFunc("GET /webhooks/endpoints", s.listWebhookEndpoints)
	mux.HandleFunc("POST /webhooks/endpoints", s.createWebhookEndpoint)
	mux.HandleFunc("PUT /webhooks/endpoints/{id}", s.updateWebhookEndpoint)
	mux.HandleFunc("DELETE /webhooks/endpoints/{id}", s.deleteWebhookEndpoint)
	mux.HandleFunc("GET /webhooks/deliveries", s.listWebhookDeliveries)
	mux.HandleFunc("POST /webhooks/deliveries/{id}/retry", s.retryWebhookDelivery)
	mux.HandleFunc("POST /webhooks/inbound/{provider}", s.receiveInboundWebhook)
}

func (s *Server) listTemplates(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "notification:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListTemplates(r.Context(), scope, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{Data: rows, Page: httpx.NewPageMeta(int(page), int(size), int(total))})
}

func (s *Server) createTemplate(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "notification:write")
	if !ok {
		return
	}
	var req struct {
		Code            string `json:"code"`
		Channel         string `json:"channel"`
		SubjectTemplate string `json:"subjectTemplate"`
		BodyTemplate    string `json:"bodyTemplate"`
		IsActive        *bool  `json:"isActive,omitempty"`
	}
	key, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	code := strings.ToUpper(strings.TrimSpace(req.Code))
	channel := strings.ToUpper(strings.TrimSpace(req.Channel))
	if code == "" || (channel != "EMAIL" && channel != "WHATSAPP" && channel != "PUSH") {
		httpx.WriteError(w, r, httpx.BadRequest("code wajib diisi dan channel harus EMAIL, WHATSAPP, atau PUSH"))
		return
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	row, err := s.repo.CreateTemplate(r.Context(), scope, ntfdb.CreateTemplateParams{
		OrganizationID:  scope[0],
		Code:            code,
		Channel:         channel,
		SubjectTemplate: strings.TrimSpace(req.SubjectTemplate),
		BodyTemplate:    strings.TrimSpace(req.BodyTemplate),
		IsActive:        active,
		CreatedBy:       actor,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "template sudah ada"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusCreated, row.RowVersion, row)
}

func (s *Server) listMessages(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "notification:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListMessages(r.Context(), scope, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{Data: rows, Page: httpx.NewPageMeta(int(page), int(size), int(total))})
}

func (s *Server) sendNotification(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "notification:write")
	if !ok {
		return
	}
	var req struct {
		TemplateCode string `json:"templateCode,omitempty"`
		Channel      string `json:"channel"`
		Recipient    string `json:"recipient"`
		Subject      string `json:"subject,omitempty"`
		Body         string `json:"body,omitempty"`
	}
	key, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	ch := strings.ToUpper(strings.TrimSpace(req.Channel))
	rec := strings.TrimSpace(req.Recipient)
	if (ch != "EMAIL" && ch != "WHATSAPP" && ch != "PUSH") || rec == "" {
		httpx.WriteError(w, r, httpx.BadRequest("channel (EMAIL|WHATSAPP|PUSH) dan recipient wajib diisi"))
		return
	}
	subject := strings.TrimSpace(req.Subject)
	body := strings.TrimSpace(req.Body)
	var tplPtr *string
	if tc := strings.ToUpper(strings.TrimSpace(req.TemplateCode)); tc != "" {
		tplPtr = &tc
		if subject == "" || body == "" {
			if tpl, err := s.repo.GetTemplateByCodeChannel(r.Context(), scope, tc, ch); err == nil {
				if subject == "" {
					subject = tpl.SubjectTemplate
				}
				if body == "" {
					body = tpl.BodyTemplate
				}
			}
		}
	}
	if subject == "" {
		subject = "ERP Notification"
	}

	status := "Sent"
	var errPtr *string
	now := time.Now().UTC()
	sentAt := pgtype.Timestamptz{Time: now, Valid: true}
	if ch == "EMAIL" {
		if err := dispatcher.SendEmail(dispatcher.SMTPConfigFromEnv(), rec, subject, body); err != nil {
			status = "Failed"
			msg := err.Error()
			errPtr = &msg
			sentAt = pgtype.Timestamptz{}
		}
	}
	evPayload, _ := json.Marshal(map[string]any{"channel": ch, "recipient": rec, "status": status})
	row, err := s.repo.CreateMessageAndEmit(r.Context(), scope, ntfdb.CreateMessageParams{
		OrganizationID: scope[0],
		TemplateCode:   tplPtr,
		Channel:        ch,
		Recipient:      rec,
		Subject:        subject,
		Body:           body,
		Status:         status,
		AttemptCount:   1,
		LastError:      errPtr,
		SentAt:         sentAt,
		CreatedBy:      actor,
	}, ntfdb.InsertOutboxParams{
		AggregateType:  "NotificationMessage",
		EventType:      "notification.message.sent",
		Payload:        evPayload,
		OrganizationID: scope[0],
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusCreated, row.RowVersion, row)
}

func (s *Server) listWebhookEndpoints(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "notification:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListWebhookEndpoints(r.Context(), scope, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{Data: rows, Page: httpx.NewPageMeta(int(page), int(size), int(total))})
}

func (s *Server) createWebhookEndpoint(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "notification:write")
	if !ok {
		return
	}
	var req struct {
		Name          string   `json:"name"`
		TargetURL     string   `json:"targetUrl"`
		EventTypes    []string `json:"eventTypes"`
		SigningSecret string   `json:"signingSecret"`
		IsActive      *bool    `json:"isActive,omitempty"`
		TimeoutMs     int32    `json:"timeoutMs,omitempty"`
	}
	key, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.SigningSecret) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("name dan signingSecret wajib diisi"))
		return
	}
	if err := dispatcher.ValidateTargetURL(req.TargetURL); err != nil {
		httpx.WriteError(w, r, httpx.BadRequest(err.Error()))
		return
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	toMs := req.TimeoutMs
	if toMs <= 0 || toMs > 30000 {
		toMs = 5000
	}
	evTypes := req.EventTypes
	if evTypes == nil {
		evTypes = []string{}
	}
	row, err := s.repo.CreateWebhookEndpoint(r.Context(), scope, ntfdb.CreateWebhookEndpointParams{
		OrganizationID: scope[0],
		Name:           strings.TrimSpace(req.Name),
		TargetUrl:      strings.TrimSpace(req.TargetURL),
		EventTypes:     evTypes,
		SigningSecret:  req.SigningSecret,
		IsActive:       active,
		TimeoutMs:      toMs,
		CreatedBy:      actor,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusCreated, row.RowVersion, row)
}

func (s *Server) updateWebhookEndpoint(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "notification:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		Name       string   `json:"name"`
		TargetURL  string   `json:"targetUrl"`
		EventTypes []string `json:"eventTypes"`
		IsActive   bool     `json:"isActive"`
		TimeoutMs  int32    `json:"timeoutMs"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if err := dispatcher.ValidateTargetURL(req.TargetURL); err != nil {
		httpx.WriteError(w, r, httpx.BadRequest(err.Error()))
		return
	}
	toMs := req.TimeoutMs
	if toMs <= 0 || toMs > 30000 {
		toMs = 5000
	}
	newVer, err := s.repo.UpdateWebhookEndpoint(r.Context(), scope, ntfdb.UpdateWebhookEndpointParams{
		ID:         id,
		RowVersion: ver,
		Name:       strings.TrimSpace(req.Name),
		TargetUrl:  strings.TrimSpace(req.TargetURL),
		EventTypes: req.EventTypes,
		IsActive:   req.IsActive,
		TimeoutMs:  toMs,
		UpdatedBy:  &actor,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, newVer, map[string]any{"id": id, "rowVersion": newVer})
}

func (s *Server) deleteWebhookEndpoint(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "notification:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	n, err := s.repo.DeleteWebhookEndpoint(r.Context(), scope, ntfdb.DeleteWebhookEndpointParams{
		ID:         id,
		RowVersion: ver,
		UpdatedBy:  &actor,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "webhook endpoint tidak ditemukan atau rowVersion usang"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listWebhookDeliveries(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "notification:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListWebhookDeliveries(r.Context(), scope, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{Data: rows, Page: httpx.NewPageMeta(int(page), int(size), int(total))})
}

func (s *Server) retryWebhookDelivery(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "notification:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	deliv, err := s.repo.GetWebhookDelivery(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("delivery tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	ep, err := s.repo.GetWebhookEndpoint(r.Context(), scope, deliv.EndpointID)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}

	nextAttempt := deliv.AttemptCount + 1
	httpCode, derr := dispatcher.DeliverWebhook(r.Context(), s.httpClient, ep.TargetUrl, ep.SigningSecret, deliv.ID.String(), deliv.EventType, deliv.Payload)
	var codePtr *int32
	if httpCode > 0 {
		c32 := int32(httpCode)
		codePtr = &c32
	}
	var errPtr *string
	var nextRetry pgtype.Timestamptz
	var outboxEv *ntfdb.InsertOutboxParams
	status := "Delivered"
	if derr != nil {
		errMsg := derr.Error()
		errPtr = &errMsg
		if nextAttempt >= max(deliv.MaxAttempts, 1) {
			status = "DeadLetter"
		} else {
			status = "Retrying"
			nextRetry = pgtype.Timestamptz{Time: time.Now().UTC().Add(dispatcher.NextBackoff(nextAttempt)), Valid: true}
		}
	} else {
		p, _ := json.Marshal(map[string]any{"deliveryId": deliv.ID, "endpointId": ep.ID, "eventType": deliv.EventType, "httpStatus": httpCode})
		outboxEv = &ntfdb.InsertOutboxParams{
			AggregateType:  "WebhookDelivery",
			AggregateID:    deliv.ID,
			EventType:      "notification.webhook.delivered",
			Payload:        p,
			OrganizationID: scope[0],
			CorrelationID:  httpx.CorrelationUUID(r),
		}
	}

	newVer, err := s.repo.UpdateWebhookDeliveryAttemptAndEmit(r.Context(), scope, ntfdb.UpdateWebhookDeliveryAttemptParams{
		ID:           deliv.ID,
		RowVersion:   deliv.RowVersion,
		Status:       status,
		AttemptCount: nextAttempt,
		NextRetryAt:  nextRetry,
		HttpStatus:   codePtr,
		LastError:    errPtr,
		UpdatedBy:    &actor,
	}, outboxEv)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, newVer, map[string]any{
		"id":           deliv.ID,
		"status":       status,
		"attemptCount": nextAttempt,
		"httpStatus":   httpCode,
		"rowVersion":   newVer,
	})
}

func (s *Server) receiveInboundWebhook(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "notification:write")
	if !ok {
		return
	}
	provider := strings.ToLower(strings.TrimSpace(r.PathValue("provider")))
	if provider == "" {
		httpx.WriteError(w, r, httpx.BadRequest("provider wajib diisi"))
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil || !json.Valid(raw) {
		httpx.WriteError(w, r, httpx.BadRequest("payload webhook harus JSON valid"))
		return
	}
	secret := strings.TrimSpace(os.Getenv("INBOUND_WEBHOOK_SECRET_" + strings.ToUpper(strings.ReplaceAll(provider, "-", "_"))))
	if secret == "" {
		secret = strings.TrimSpace(os.Getenv("INBOUND_WEBHOOK_SECRET"))
	}
	sig := strings.TrimSpace(r.Header.Get("X-Webhook-Signature"))
	sigValid := true
	if secret != "" {
		sigValid = dispatcher.VerifyWebhookSignature(secret, raw, sig)
		if !sigValid {
			httpx.WriteError(w, r, &httpx.APIError{Status: http.StatusUnauthorized, Code: "INVALID_WEBHOOK_SIGNATURE", Message: "tanda tangan webhook tidak valid"})
			return
		}
	}
	eventKey := httpx.FirstNonEmpty(r.Header.Get("X-Webhook-Event-Id"), r.Header.Get("X-ERP-Delivery-Id"), uuid.NewString())
	evPayload, _ := json.Marshal(map[string]any{"provider": provider, "eventKey": eventKey, "signatureValid": sigValid})
	row, err := s.repo.RecordInboundWebhookAndEmit(r.Context(), scope, ntfdb.RecordInboundWebhookLogParams{
		OrganizationID: scope[0],
		Provider:       provider,
		EventKey:       eventKey,
		SignatureValid: sigValid,
		Payload:        raw,
		CreatedBy:      actor,
	}, ntfdb.InsertOutboxParams{
		AggregateType:  "InboundWebhook",
		EventType:      "notification.webhook.received",
		Payload:        evPayload,
		OrganizationID: scope[0],
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteJSON(w, http.StatusAccepted, row)
}
