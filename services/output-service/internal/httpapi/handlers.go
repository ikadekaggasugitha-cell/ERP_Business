package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/output-service/internal/outdb"
	"github.com/sinergiinvestasiproperti/erp/services/output-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

type Renderer interface {
	Render(ctx context.Context, scope []uuid.UUID, actor, corr uuid.UUID, job outdb.OutOutputJob) (outdb.OutOutputJob, error)
}

type Store interface {
	CreateTemplate(ctx context.Context, scope []uuid.UUID, arg outdb.CreateTemplateParams) (outdb.OutOutputTemplate, error)
	GetTemplate(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (outdb.OutOutputTemplate, error)
	ListTemplates(ctx context.Context, scope []uuid.UUID, arg outdb.ListTemplatesParams) ([]outdb.OutOutputTemplate, int64, error)
	UpdateTemplate(ctx context.Context, scope []uuid.UUID, arg outdb.UpdateTemplateParams) (outdb.OutOutputTemplate, error)
	DeleteTemplate(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVersion int32, actor uuid.UUID) (int64, error)

	CreateRule(ctx context.Context, scope []uuid.UUID, arg outdb.CreateRuleParams) (outdb.OutDeterminationRule, error)
	GetRule(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (outdb.OutDeterminationRule, error)
	ListRules(ctx context.Context, scope []uuid.UUID, arg outdb.ListRulesParams) ([]outdb.OutDeterminationRule, int64, error)
	UpdateRule(ctx context.Context, scope []uuid.UUID, arg outdb.UpdateRuleParams) (outdb.OutDeterminationRule, error)
	DeleteRule(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVersion int32, actor uuid.UUID) (int64, error)
	FindActiveRule(ctx context.Context, scope []uuid.UUID, documentType string, payload []byte) (outdb.OutDeterminationRule, bool, error)

	CreateJob(ctx context.Context, scope []uuid.UUID, arg outdb.CreateJobParams) (outdb.OutOutputJob, error)
	GetJob(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (outdb.OutOutputJob, error)
	ListJobs(ctx context.Context, scope []uuid.UUID, arg outdb.ListJobsParams) ([]outdb.OutOutputJob, int64, error)
	DispatchJobAndEmit(ctx context.Context, scope []uuid.UUID, dispatched outdb.MarkJobDispatchedParams, logArg outdb.CreateDispatchLogParams, ev outdb.InsertOutboxParams) (outdb.OutOutputJob, outdb.OutOutputDispatchLog, error)
	ReprintJobAndEmit(ctx context.Context, scope []uuid.UUID, reprint outdb.MarkJobReprintedParams, logArg outdb.CreateDispatchLogParams, ev outdb.InsertOutboxParams) (outdb.OutOutputJob, outdb.OutOutputDispatchLog, error)
	ListDispatchLogs(ctx context.Context, scope []uuid.UUID, jobID uuid.UUID, limit, offset int32) ([]outdb.OutOutputDispatchLog, error)
}

type Server struct {
	repo     Store
	renderer Renderer
	idem     *httpx.IdemStore
}

func NewServer(repo Store, renderer Renderer) *Server {
	return &Server{repo: repo, renderer: renderer, idem: httpx.NewIdemStore()}
}

func (s *Server) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /output-templates", s.listTemplates)
	mux.HandleFunc("POST /output-templates", s.createTemplate)
	mux.HandleFunc("GET /output-templates/{id}", s.getTemplate)
	mux.HandleFunc("PUT /output-templates/{id}", s.updateTemplate)
	mux.HandleFunc("DELETE /output-templates/{id}", s.deleteTemplate)

	mux.HandleFunc("GET /output-rules", s.listRules)
	mux.HandleFunc("POST /output-rules", s.createRule)
	mux.HandleFunc("GET /output-rules/{id}", s.getRule)
	mux.HandleFunc("PUT /output-rules/{id}", s.updateRule)
	mux.HandleFunc("DELETE /output-rules/{id}", s.deleteRule)

	mux.HandleFunc("GET /output-jobs", s.listJobs)
	mux.HandleFunc("POST /output-jobs", s.createJob)
	mux.HandleFunc("GET /output-jobs/{id}", s.getJob)
	mux.HandleFunc("POST /output-jobs/{id}/render", s.renderJob)
	mux.HandleFunc("POST /output-jobs/{id}/reprint", s.reprintJob)
	mux.HandleFunc("POST /output-jobs/{id}/dispatch", s.dispatchJob)
	mux.HandleFunc("GET /output-jobs/{id}/dispatches", s.listDispatches)
}

// ---- DTOs ------------------------------------------------------------------

func templateDTO(t outdb.OutOutputTemplate) map[string]any {
	return map[string]any{
		"id":             t.ID,
		"organizationId": t.OrganizationID,
		"code":           t.Code,
		"name":           t.Name,
		"documentType":   t.DocumentType,
		"outputFormat":   t.OutputFormat,
		"channel":        t.Channel,
		"titleTemplate":  t.TitleTemplate,
		"bodyTemplate":   t.BodyTemplate,
		"isActive":       t.IsActive,
		"createdAt":      t.CreatedAt.Time,
		"createdBy":      t.CreatedBy,
		"updatedAt":      t.UpdatedAt.Time,
		"updatedBy":      t.UpdatedBy,
		"rowVersion":     t.RowVersion,
	}
}

func ruleDTO(r outdb.OutDeterminationRule) map[string]any {
	return map[string]any{
		"id":             r.ID,
		"organizationId": r.OrganizationID,
		"documentType":   r.DocumentType,
		"conditionField": r.ConditionField,
		"conditionValue": r.ConditionValue,
		"templateId":     r.TemplateID,
		"channel":        r.Channel,
		"priority":       r.Priority,
		"isActive":       r.IsActive,
		"createdAt":      r.CreatedAt.Time,
		"createdBy":      r.CreatedBy,
		"updatedAt":      r.UpdatedAt.Time,
		"updatedBy":      r.UpdatedBy,
		"rowVersion":     r.RowVersion,
	}
}

func jobDTO(j outdb.OutOutputJob) map[string]any {
	payload := json.RawMessage(j.Payload)
	if len(payload) == 0 {
		payload = json.RawMessage(`{}`)
	}
	return map[string]any{
		"id":               j.ID,
		"organizationId":   j.OrganizationID,
		"jobNo":            j.JobNo,
		"documentType":     j.DocumentType,
		"entityId":         j.EntityID,
		"sourceEventId":    j.SourceEventID,
		"templateId":       j.TemplateID,
		"channel":          j.Channel,
		"recipient":        j.Recipient,
		"status":           j.Status,
		"payload":          payload,
		"outputDocumentId": j.OutputDocumentID,
		"fileName":         j.FileName,
		"storageKey":       j.StorageKey,
		"mimeType":         j.MimeType,
		"sizeBytes":        j.SizeBytes,
		"checksumSha256":   j.ChecksumSha256,
		"reprintCount":     j.ReprintCount,
		"errorMessage":     j.ErrorMessage,
		"createdAt":        j.CreatedAt.Time,
		"createdBy":        j.CreatedBy,
		"updatedAt":        j.UpdatedAt.Time,
		"updatedBy":        j.UpdatedBy,
		"rowVersion":       j.RowVersion,
	}
}

func dispatchDTO(l outdb.OutOutputDispatchLog) map[string]any {
	return map[string]any{
		"id":           l.ID,
		"jobId":        l.JobID,
		"action":       l.Action,
		"channel":      l.Channel,
		"recipient":    l.Recipient,
		"status":       l.Status,
		"errorMessage": l.ErrorMessage,
		"attemptedAt":  l.AttemptedAt.Time,
		"createdBy":    l.CreatedBy,
	}
}

func mutationError(err error, dupMsg string) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.Conflict("VERSION_CONFLICT", "data tidak ditemukan atau rowVersion usang")
	}
	return httpx.MapDBError(err, dupMsg)
}

func readError(err error, notFoundMsg string) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.NotFound(notFoundMsg)
	}
	return httpx.MapDBError(err, "")
}

func normalizeChannel(raw string) string {
	return strings.ToUpper(httpx.DefaultString(raw, "PRINT"))
}

func normalizeStatus(raw string) string {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "PENDING":
		return "Pending"
	case "RENDERED":
		return "Rendered"
	case "DISPATCHED":
		return "Dispatched"
	case "FAILED":
		return "Failed"
	}
	return strings.TrimSpace(raw)
}

// ---- templates -------------------------------------------------------------

func (s *Server) listTemplates(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "output:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var docPtr *string
	if raw := strings.TrimSpace(r.URL.Query().Get("documentType")); raw != "" {
		dt := repository.CanonicalDocumentType(raw)
		docPtr = &dt
	}
	rows, total, err := s.repo.ListTemplates(r.Context(), scope, outdb.ListTemplatesParams{
		Limit: limit, Offset: offset, DocumentType: docPtr,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, templateDTO(row))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

type templateReq struct {
	Code          string `json:"code"`
	Name          string `json:"name"`
	DocumentType  string `json:"documentType"`
	OutputFormat  string `json:"outputFormat,omitempty"`
	Channel       string `json:"channel,omitempty"`
	TitleTemplate string `json:"titleTemplate"`
	BodyTemplate  string `json:"bodyTemplate,omitempty"`
	IsActive      *bool  `json:"isActive,omitempty"`
}

func (req templateReq) validate() (code, name, docType, format, channel, title, body string, active bool, err error) {
	code = strings.TrimSpace(req.Code)
	name = strings.TrimSpace(req.Name)
	docType = repository.CanonicalDocumentType(req.DocumentType)
	format = strings.ToUpper(httpx.DefaultString(req.OutputFormat, "PDF"))
	channel = normalizeChannel(req.Channel)
	title = strings.TrimSpace(req.TitleTemplate)
	body = req.BodyTemplate
	active = true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	switch {
	case code == "" || len(code) > 60:
		err = httpx.BadRequest("code wajib diisi (maks 60 karakter)")
	case name == "" || len(name) > 200:
		err = httpx.BadRequest("name wajib diisi (maks 200 karakter)")
	case docType == "" || len(docType) > 40:
		err = httpx.BadRequest("documentType wajib diisi")
	case len(format) > 20:
		err = httpx.BadRequest("outputFormat maks 20 karakter")
	case len(channel) > 20:
		err = httpx.BadRequest("channel maks 20 karakter")
	case title == "" || len(title) > 250:
		err = httpx.BadRequest("titleTemplate wajib diisi (maks 250 karakter)")
	}
	return
}

func (s *Server) createTemplate(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "output:write")
	if !ok {
		return
	}
	var req templateReq
	key, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	code, name, docType, format, channel, title, body, active, verr := req.validate()
	if verr != nil {
		httpx.WriteError(w, r, verr)
		return
	}
	row, err := s.repo.CreateTemplate(r.Context(), scope, outdb.CreateTemplateParams{
		OrganizationID: scope[0],
		Code:           code,
		Name:           name,
		DocumentType:   docType,
		OutputFormat:   format,
		Channel:        channel,
		TitleTemplate:  title,
		BodyTemplate:   body,
		IsActive:       active,
		CreatedBy:      actor,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "kode template sudah digunakan"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusCreated, row.RowVersion, templateDTO(row))
}

func (s *Server) getTemplate(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "output:read")
	if !ok {
		return
	}
	id, err := httpx.ParsePathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.repo.GetTemplate(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, readError(err, "template tidak ditemukan"))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, row.RowVersion, templateDTO(row))
}

func (s *Server) updateTemplate(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "output:write")
	if !ok {
		return
	}
	id, err := httpx.ParsePathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req templateReq
	key, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	code, name, docType, format, channel, title, body, active, verr := req.validate()
	if verr != nil {
		httpx.WriteError(w, r, verr)
		return
	}
	row, err := s.repo.UpdateTemplate(r.Context(), scope, outdb.UpdateTemplateParams{
		ID:            id,
		RowVersion:    ver,
		Code:          code,
		Name:          name,
		DocumentType:  docType,
		OutputFormat:  format,
		Channel:       channel,
		TitleTemplate: title,
		BodyTemplate:  body,
		IsActive:      active,
		UpdatedBy:     &actor,
	})
	if err != nil {
		httpx.WriteError(w, r, mutationError(err, "kode template sudah digunakan"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusOK, row.RowVersion, templateDTO(row))
}

func (s *Server) deleteTemplate(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "output:write")
	if !ok {
		return
	}
	id, err := httpx.ParsePathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	n, err := s.repo.DeleteTemplate(r.Context(), scope, id, ver, actor)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "template tidak ditemukan atau rowVersion usang"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- determination rules ---------------------------------------------------

func (s *Server) listRules(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "output:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var docPtr *string
	if raw := strings.TrimSpace(r.URL.Query().Get("documentType")); raw != "" {
		dt := repository.CanonicalDocumentType(raw)
		docPtr = &dt
	}
	rows, total, err := s.repo.ListRules(r.Context(), scope, outdb.ListRulesParams{
		Limit: limit, Offset: offset, DocumentType: docPtr,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, ruleDTO(row))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

type ruleReq struct {
	DocumentType   string `json:"documentType"`
	ConditionField string `json:"conditionField,omitempty"`
	ConditionValue string `json:"conditionValue,omitempty"`
	TemplateID     string `json:"templateId"`
	Channel        string `json:"channel,omitempty"`
	Priority       *int32 `json:"priority,omitempty"`
	IsActive       *bool  `json:"isActive,omitempty"`
}

type ruleValues struct {
	docType, field, value, channel string
	templateID                     uuid.UUID
	priority                       int32
	active                         bool
}

func (req ruleReq) validate() (ruleValues, error) {
	var v ruleValues
	v.docType = repository.CanonicalDocumentType(req.DocumentType)
	v.field = httpx.DefaultString(req.ConditionField, "*")
	v.value = httpx.DefaultString(req.ConditionValue, "*")
	v.channel = normalizeChannel(req.Channel)
	v.priority = 100
	if req.Priority != nil {
		v.priority = *req.Priority
	}
	v.active = true
	if req.IsActive != nil {
		v.active = *req.IsActive
	}
	tplID, err := httpx.ParseUUIDParam("templateId", req.TemplateID)
	if err != nil {
		return v, err
	}
	v.templateID = tplID
	switch {
	case v.docType == "" || len(v.docType) > 40:
		return v, httpx.BadRequest("documentType wajib diisi")
	case len(v.field) > 80:
		return v, httpx.BadRequest("conditionField maks 80 karakter")
	case len(v.value) > 200:
		return v, httpx.BadRequest("conditionValue maks 200 karakter")
	case len(v.channel) > 20:
		return v, httpx.BadRequest("channel maks 20 karakter")
	case v.priority < 0:
		return v, httpx.BadRequest("priority tidak boleh negatif")
	}
	return v, nil
}

func (s *Server) createRule(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "output:write")
	if !ok {
		return
	}
	var req ruleReq
	key, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	v, verr := req.validate()
	if verr != nil {
		httpx.WriteError(w, r, verr)
		return
	}
	row, err := s.repo.CreateRule(r.Context(), scope, outdb.CreateRuleParams{
		OrganizationID: scope[0],
		DocumentType:   v.docType,
		ConditionField: v.field,
		ConditionValue: v.value,
		TemplateID:     v.templateID,
		Channel:        v.channel,
		Priority:       v.priority,
		IsActive:       v.active,
		CreatedBy:      actor,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "aturan penentuan duplikat"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusCreated, row.RowVersion, ruleDTO(row))
}

func (s *Server) getRule(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "output:read")
	if !ok {
		return
	}
	id, err := httpx.ParsePathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.repo.GetRule(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, readError(err, "aturan penentuan tidak ditemukan"))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, row.RowVersion, ruleDTO(row))
}

func (s *Server) updateRule(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "output:write")
	if !ok {
		return
	}
	id, err := httpx.ParsePathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req ruleReq
	key, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	v, verr := req.validate()
	if verr != nil {
		httpx.WriteError(w, r, verr)
		return
	}
	row, err := s.repo.UpdateRule(r.Context(), scope, outdb.UpdateRuleParams{
		ID:             id,
		RowVersion:     ver,
		DocumentType:   v.docType,
		ConditionField: v.field,
		ConditionValue: v.value,
		TemplateID:     v.templateID,
		Channel:        v.channel,
		Priority:       v.priority,
		IsActive:       v.active,
		UpdatedBy:      &actor,
	})
	if err != nil {
		httpx.WriteError(w, r, mutationError(err, "aturan penentuan duplikat"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusOK, row.RowVersion, ruleDTO(row))
}

func (s *Server) deleteRule(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "output:write")
	if !ok {
		return
	}
	id, err := httpx.ParsePathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	n, err := s.repo.DeleteRule(r.Context(), scope, id, ver, actor)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "aturan penentuan tidak ditemukan atau rowVersion usang"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- output jobs -----------------------------------------------------------

func (s *Server) listJobs(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "output:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var statusPtr, docPtr *string
	if raw := normalizeStatus(r.URL.Query().Get("status")); raw != "" {
		statusPtr = &raw
	}
	if raw := strings.TrimSpace(r.URL.Query().Get("documentType")); raw != "" {
		dt := repository.CanonicalDocumentType(raw)
		docPtr = &dt
	}
	rows, total, err := s.repo.ListJobs(r.Context(), scope, outdb.ListJobsParams{
		Limit: limit, Offset: offset, Status: statusPtr, DocumentType: docPtr,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, jobDTO(row))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createJob(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "output:write")
	if !ok {
		return
	}
	var req struct {
		DocumentType string          `json:"documentType"`
		EntityID     string          `json:"entityId"`
		TemplateID   string          `json:"templateId,omitempty"`
		Channel      string          `json:"channel,omitempty"`
		Recipient    string          `json:"recipient,omitempty"`
		Payload      json.RawMessage `json:"payload,omitempty"`
	}
	key, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	docType := repository.CanonicalDocumentType(req.DocumentType)
	if docType == "" {
		httpx.WriteError(w, r, httpx.BadRequest("documentType wajib diisi"))
		return
	}
	entityID, err := httpx.ParseUUIDParam("entityId", req.EntityID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	payload := httpx.RawJSONOrEmptyObj(req.Payload)
	if !json.Valid(payload) {
		httpx.WriteError(w, r, httpx.BadRequest("payload bukan JSON yang valid"))
		return
	}
	channel := strings.ToUpper(strings.TrimSpace(req.Channel))
	var tplID uuid.UUID
	if rawTpl := strings.TrimSpace(req.TemplateID); rawTpl != "" {
		tplID, err = httpx.ParseUUIDParam("templateId", rawTpl)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		tpl, terr := s.repo.GetTemplate(r.Context(), scope, tplID)
		if terr != nil {
			httpx.WriteError(w, r, readError(terr, "template tidak ditemukan"))
			return
		}
		if channel == "" {
			channel = tpl.Channel
		}
	} else {
		rule, found, ferr := s.repo.FindActiveRule(r.Context(), scope, docType, payload)
		if ferr != nil {
			httpx.WriteError(w, r, httpx.MapDBError(ferr, ""))
			return
		}
		if !found {
			httpx.WriteError(w, r, httpx.Unprocessable("NO_DETERMINATION_RULE", "tidak ada aturan penentuan aktif untuk dokumen ini"))
			return
		}
		tplID = rule.TemplateID
		if channel == "" {
			channel = rule.Channel
		}
	}
	if channel == "" {
		channel = "PRINT"
	}
	if len(channel) > 20 {
		httpx.WriteError(w, r, httpx.BadRequest("channel maks 20 karakter"))
		return
	}
	var recPtr *string
	if rec := strings.TrimSpace(req.Recipient); rec != "" {
		if len(rec) > 200 {
			httpx.WriteError(w, r, httpx.BadRequest("recipient maks 200 karakter"))
			return
		}
		recPtr = &rec
	}
	row, err := s.repo.CreateJob(r.Context(), scope, outdb.CreateJobParams{
		OrganizationID: scope[0],
		JobNo:          "OUT-" + strings.ToUpper(uuid.NewString()),
		DocumentType:   docType,
		EntityID:       entityID,
		TemplateID:     &tplID,
		Channel:        channel,
		Recipient:      recPtr,
		Status:         "Pending",
		Payload:        payload,
		CreatedBy:      actor,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "jobNo sudah digunakan"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusCreated, row.RowVersion, jobDTO(row))
}

func (s *Server) getJob(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "output:read")
	if !ok {
		return
	}
	id, err := httpx.ParsePathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.repo.GetJob(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, readError(err, "output job tidak ditemukan"))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, row.RowVersion, jobDTO(row))
}

func (s *Server) renderJob(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "output:write")
	if !ok {
		return
	}
	id, err := httpx.ParsePathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct{}
	key, reqHash, release, done := httpx.BeginIdempotentOptional(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	job, err := s.repo.GetJob(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, readError(err, "output job tidak ditemukan"))
		return
	}
	if job.RowVersion != ver {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "output job rowVersion usang"))
		return
	}
	if job.Status != "Pending" && job.Status != "Failed" {
		httpx.WriteError(w, r, httpx.Conflict("INVALID_STATE", "hanya job Pending/Failed yang dapat dirender"))
		return
	}
	if s.renderer == nil {
		httpx.WriteError(w, r, httpx.Internal("renderer belum dikonfigurasi"))
		return
	}
	updated, err := s.renderer.Render(r.Context(), scope, actor, httpx.CorrelationUUID(r), job)
	if err != nil {
		httpx.WriteError(w, r, mutationError(err, ""))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusOK, updated.RowVersion, jobDTO(updated))
}

type dispatchReq struct {
	Channel   string `json:"channel,omitempty"`
	Recipient string `json:"recipient,omitempty"`
}

func (req dispatchReq) resolve(job outdb.OutOutputJob) (string, *string, error) {
	channel := strings.ToUpper(strings.TrimSpace(req.Channel))
	if channel == "" {
		channel = job.Channel
	}
	if channel == "" {
		channel = "PRINT"
	}
	if len(channel) > 20 {
		return "", nil, httpx.BadRequest("channel maks 20 karakter")
	}
	var rec *string
	if raw := strings.TrimSpace(req.Recipient); raw != "" {
		if len(raw) > 200 {
			return "", nil, httpx.BadRequest("recipient maks 200 karakter")
		}
		rec = &raw
	} else if job.Recipient != nil {
		rec = job.Recipient
	}
	return channel, rec, nil
}

func dispatchPayload(job outdb.OutOutputJob, action, channel string, recipient *string, reprintCount int32) []byte {
	rec := ""
	if recipient != nil {
		rec = *recipient
	}
	docID := ""
	if job.OutputDocumentID != nil {
		docID = job.OutputDocumentID.String()
	}
	b, _ := json.Marshal(map[string]any{
		"jobId":            job.ID.String(),
		"jobNo":            job.JobNo,
		"documentType":     job.DocumentType,
		"entityId":         job.EntityID.String(),
		"outputDocumentId": docID,
		"action":           action,
		"channel":          channel,
		"recipient":        rec,
		"status":           "Dispatched",
		"reprintCount":     reprintCount,
	})
	return b
}

func (s *Server) dispatchJob(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "output:write")
	if !ok {
		return
	}
	id, err := httpx.ParsePathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req dispatchReq
	key, reqHash, release, done := httpx.BeginIdempotentOptional(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	job, err := s.repo.GetJob(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, readError(err, "output job tidak ditemukan"))
		return
	}
	if job.RowVersion != ver {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "output job rowVersion usang"))
		return
	}
	if job.Status != "Rendered" && job.Status != "Dispatched" {
		httpx.WriteError(w, r, httpx.Conflict("INVALID_STATE", "hanya job Rendered/Dispatched yang dapat dikirim"))
		return
	}
	channel, rec, verr := req.resolve(job)
	if verr != nil {
		httpx.WriteError(w, r, verr)
		return
	}
	updated, logRow, err := s.repo.DispatchJobAndEmit(r.Context(), scope,
		outdb.MarkJobDispatchedParams{ID: job.ID, RowVersion: ver, Channel: channel, Recipient: rec, UpdatedBy: &actor},
		outdb.CreateDispatchLogParams{Action: "Dispatch", Channel: channel, Recipient: rec, Status: "Dispatched", CreatedBy: actor},
		outdb.InsertOutboxParams{
			AggregateType: "OutputJob",
			EventType:     "output.document.dispatched",
			Payload:       dispatchPayload(job, "Dispatch", channel, rec, job.ReprintCount),
			CorrelationID: httpx.CorrelationUUID(r),
		})
	if err != nil {
		httpx.WriteError(w, r, mutationError(err, ""))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusOK, updated.RowVersion, map[string]any{
		"job":      jobDTO(updated),
		"dispatch": dispatchDTO(logRow),
	})
}

func (s *Server) reprintJob(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "output:write")
	if !ok {
		return
	}
	id, err := httpx.ParsePathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req dispatchReq
	key, reqHash, release, done := httpx.BeginIdempotentOptional(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	job, err := s.repo.GetJob(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, readError(err, "output job tidak ditemukan"))
		return
	}
	if job.RowVersion != ver {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "output job rowVersion usang"))
		return
	}
	if job.Status != "Rendered" && job.Status != "Dispatched" {
		httpx.WriteError(w, r, httpx.Conflict("INVALID_STATE", "hanya job Rendered/Dispatched yang dapat dicetak ulang"))
		return
	}
	channel, rec, verr := req.resolve(job)
	if verr != nil {
		httpx.WriteError(w, r, verr)
		return
	}
	updated, logRow, err := s.repo.ReprintJobAndEmit(r.Context(), scope,
		outdb.MarkJobReprintedParams{ID: job.ID, RowVersion: ver, UpdatedBy: &actor},
		outdb.CreateDispatchLogParams{Action: "Reprint", Channel: channel, Recipient: rec, Status: "Dispatched", CreatedBy: actor},
		outdb.InsertOutboxParams{
			AggregateType: "OutputJob",
			EventType:     "output.document.dispatched",
			Payload:       dispatchPayload(job, "Reprint", channel, rec, job.ReprintCount+1),
			CorrelationID: httpx.CorrelationUUID(r),
		})
	if err != nil {
		httpx.WriteError(w, r, mutationError(err, ""))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusOK, updated.RowVersion, map[string]any{
		"job":      jobDTO(updated),
		"dispatch": dispatchDTO(logRow),
	})
}

func (s *Server) listDispatches(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "output:read")
	if !ok {
		return
	}
	jobID, err := httpx.ParsePathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, err := s.repo.ListDispatchLogs(r.Context(), scope, jobID, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, readError(err, "output job tidak ditemukan"))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, dispatchDTO(row))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), len(out)),
	})
}
