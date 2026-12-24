package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/output-service/internal/outdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

type fakeStore struct {
	mu          sync.Mutex
	templates   map[uuid.UUID]outdb.OutOutputTemplate
	rules       map[uuid.UUID]outdb.OutDeterminationRule
	jobs        map[uuid.UUID]outdb.OutOutputJob
	dispatches  map[uuid.UUID][]outdb.OutOutputDispatchLog
	activeRule  *outdb.OutDeterminationRule
	createCalls int
	lastOutbox  []outdb.InsertOutboxParams
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		templates:  map[uuid.UUID]outdb.OutOutputTemplate{},
		rules:      map[uuid.UUID]outdb.OutDeterminationRule{},
		jobs:       map[uuid.UUID]outdb.OutOutputJob{},
		dispatches: map[uuid.UUID][]outdb.OutOutputDispatchLog{},
	}
}

func ts() pgtype.Timestamptz { return pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true} }

func (f *fakeStore) CreateTemplate(_ context.Context, scope []uuid.UUID, arg outdb.CreateTemplateParams) (outdb.OutOutputTemplate, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.createCalls++
	for _, t := range f.templates {
		if t.Code == arg.Code && t.OrganizationID == arg.OrganizationID {
			return outdb.OutOutputTemplate{}, httpx.Conflict("DUPLICATE_RESOURCE", "kode template sudah digunakan")
		}
	}
	row := outdb.OutOutputTemplate{
		ID: uuid.New(), OrganizationID: arg.OrganizationID, Code: arg.Code, Name: arg.Name,
		DocumentType: arg.DocumentType, OutputFormat: arg.OutputFormat, Channel: arg.Channel,
		TitleTemplate: arg.TitleTemplate, BodyTemplate: arg.BodyTemplate, IsActive: arg.IsActive,
		CreatedAt: ts(), CreatedBy: arg.CreatedBy, UpdatedAt: ts(), RowVersion: 1,
	}
	f.templates[row.ID] = row
	return row, nil
}

func (f *fakeStore) GetTemplate(_ context.Context, _ []uuid.UUID, id uuid.UUID) (outdb.OutOutputTemplate, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row, ok := f.templates[id]
	if !ok {
		return outdb.OutOutputTemplate{}, pgx.ErrNoRows
	}
	return row, nil
}

func (f *fakeStore) ListTemplates(_ context.Context, _ []uuid.UUID, arg outdb.ListTemplatesParams) ([]outdb.OutOutputTemplate, int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var all []outdb.OutOutputTemplate
	for _, row := range f.templates {
		if arg.DocumentType != nil && row.DocumentType != *arg.DocumentType {
			continue
		}
		all = append(all, row)
	}
	return paginate(all, arg.Limit, arg.Offset), int64(len(all)), nil
}

func (f *fakeStore) UpdateTemplate(_ context.Context, _ []uuid.UUID, arg outdb.UpdateTemplateParams) (outdb.OutOutputTemplate, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row, ok := f.templates[arg.ID]
	if !ok || row.RowVersion != arg.RowVersion {
		return outdb.OutOutputTemplate{}, pgx.ErrNoRows
	}
	row.Code, row.Name, row.DocumentType = arg.Code, arg.Name, arg.DocumentType
	row.OutputFormat, row.Channel = arg.OutputFormat, arg.Channel
	row.TitleTemplate, row.BodyTemplate, row.IsActive = arg.TitleTemplate, arg.BodyTemplate, arg.IsActive
	row.UpdatedBy = arg.UpdatedBy
	row.RowVersion++
	row.UpdatedAt = ts()
	f.templates[arg.ID] = row
	return row, nil
}

func (f *fakeStore) DeleteTemplate(_ context.Context, _ []uuid.UUID, id uuid.UUID, ver int32, _ uuid.UUID) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row, ok := f.templates[id]
	if !ok || row.RowVersion != ver {
		return 0, nil
	}
	delete(f.templates, id)
	return 1, nil
}

func (f *fakeStore) CreateRule(_ context.Context, scope []uuid.UUID, arg outdb.CreateRuleParams) (outdb.OutDeterminationRule, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row := outdb.OutDeterminationRule{
		ID: uuid.New(), OrganizationID: arg.OrganizationID, DocumentType: arg.DocumentType,
		ConditionField: arg.ConditionField, ConditionValue: arg.ConditionValue, TemplateID: arg.TemplateID,
		Channel: arg.Channel, Priority: arg.Priority, IsActive: arg.IsActive,
		CreatedAt: ts(), CreatedBy: arg.CreatedBy, UpdatedAt: ts(), RowVersion: 1,
	}
	f.rules[row.ID] = row
	return row, nil
}

func (f *fakeStore) GetRule(_ context.Context, _ []uuid.UUID, id uuid.UUID) (outdb.OutDeterminationRule, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row, ok := f.rules[id]
	if !ok {
		return outdb.OutDeterminationRule{}, pgx.ErrNoRows
	}
	return row, nil
}

func (f *fakeStore) ListRules(_ context.Context, _ []uuid.UUID, arg outdb.ListRulesParams) ([]outdb.OutDeterminationRule, int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var all []outdb.OutDeterminationRule
	for _, row := range f.rules {
		if arg.DocumentType != nil && row.DocumentType != *arg.DocumentType {
			continue
		}
		all = append(all, row)
	}
	return paginate(all, arg.Limit, arg.Offset), int64(len(all)), nil
}

func (f *fakeStore) UpdateRule(_ context.Context, _ []uuid.UUID, arg outdb.UpdateRuleParams) (outdb.OutDeterminationRule, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row, ok := f.rules[arg.ID]
	if !ok || row.RowVersion != arg.RowVersion {
		return outdb.OutDeterminationRule{}, pgx.ErrNoRows
	}
	row.DocumentType, row.ConditionField, row.ConditionValue = arg.DocumentType, arg.ConditionField, arg.ConditionValue
	row.TemplateID, row.Channel, row.Priority, row.IsActive = arg.TemplateID, arg.Channel, arg.Priority, arg.IsActive
	row.UpdatedBy = arg.UpdatedBy
	row.RowVersion++
	row.UpdatedAt = ts()
	f.rules[arg.ID] = row
	return row, nil
}

func (f *fakeStore) DeleteRule(_ context.Context, _ []uuid.UUID, id uuid.UUID, ver int32, _ uuid.UUID) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row, ok := f.rules[id]
	if !ok || row.RowVersion != ver {
		return 0, nil
	}
	delete(f.rules, id)
	return 1, nil
}

func (f *fakeStore) FindActiveRule(_ context.Context, _ []uuid.UUID, _ string, _ []byte) (outdb.OutDeterminationRule, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.activeRule == nil {
		return outdb.OutDeterminationRule{}, false, nil
	}
	return *f.activeRule, true, nil
}

func (f *fakeStore) CreateJob(_ context.Context, _ []uuid.UUID, arg outdb.CreateJobParams) (outdb.OutOutputJob, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row := outdb.OutOutputJob{
		ID: uuid.New(), OrganizationID: arg.OrganizationID, JobNo: arg.JobNo,
		DocumentType: arg.DocumentType, EntityID: arg.EntityID, SourceEventID: arg.SourceEventID,
		TemplateID: arg.TemplateID, Channel: arg.Channel, Recipient: arg.Recipient,
		Status: arg.Status, Payload: arg.Payload, MimeType: "application/pdf",
		CreatedAt: ts(), CreatedBy: arg.CreatedBy, UpdatedAt: ts(), RowVersion: 1,
	}
	f.jobs[row.ID] = row
	return row, nil
}

func (f *fakeStore) GetJob(_ context.Context, _ []uuid.UUID, id uuid.UUID) (outdb.OutOutputJob, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row, ok := f.jobs[id]
	if !ok {
		return outdb.OutOutputJob{}, pgx.ErrNoRows
	}
	return row, nil
}

func (f *fakeStore) ListJobs(_ context.Context, _ []uuid.UUID, arg outdb.ListJobsParams) ([]outdb.OutOutputJob, int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var all []outdb.OutOutputJob
	for _, row := range f.jobs {
		if arg.Status != nil && row.Status != *arg.Status {
			continue
		}
		if arg.DocumentType != nil && row.DocumentType != *arg.DocumentType {
			continue
		}
		all = append(all, row)
	}
	return paginate(all, arg.Limit, arg.Offset), int64(len(all)), nil
}

func (f *fakeStore) DispatchJobAndEmit(_ context.Context, _ []uuid.UUID, arg outdb.MarkJobDispatchedParams, logArg outdb.CreateDispatchLogParams, ev outdb.InsertOutboxParams) (outdb.OutOutputJob, outdb.OutOutputDispatchLog, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row, ok := f.jobs[arg.ID]
	if !ok || row.RowVersion != arg.RowVersion || (row.Status != "Rendered" && row.Status != "Dispatched") {
		return outdb.OutOutputJob{}, outdb.OutOutputDispatchLog{}, pgx.ErrNoRows
	}
	row.Status, row.Channel, row.Recipient = "Dispatched", arg.Channel, arg.Recipient
	row.UpdatedBy = arg.UpdatedBy
	row.RowVersion++
	row.UpdatedAt = ts()
	f.jobs[arg.ID] = row
	logRow := outdb.OutOutputDispatchLog{
		ID: uuid.New(), OrganizationID: row.OrganizationID, JobID: row.ID, Action: logArg.Action,
		Channel: logArg.Channel, Recipient: logArg.Recipient, Status: logArg.Status,
		AttemptedAt: ts(), CreatedAt: ts(), CreatedBy: logArg.CreatedBy,
	}
	f.dispatches[row.ID] = append(f.dispatches[row.ID], logRow)
	f.lastOutbox = append(f.lastOutbox, ev)
	return row, logRow, nil
}

func (f *fakeStore) ReprintJobAndEmit(_ context.Context, _ []uuid.UUID, arg outdb.MarkJobReprintedParams, logArg outdb.CreateDispatchLogParams, ev outdb.InsertOutboxParams) (outdb.OutOutputJob, outdb.OutOutputDispatchLog, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row, ok := f.jobs[arg.ID]
	if !ok || row.RowVersion != arg.RowVersion || (row.Status != "Rendered" && row.Status != "Dispatched") {
		return outdb.OutOutputJob{}, outdb.OutOutputDispatchLog{}, pgx.ErrNoRows
	}
	row.ReprintCount++
	row.UpdatedBy = arg.UpdatedBy
	row.RowVersion++
	row.UpdatedAt = ts()
	f.jobs[arg.ID] = row
	logRow := outdb.OutOutputDispatchLog{
		ID: uuid.New(), OrganizationID: row.OrganizationID, JobID: row.ID, Action: logArg.Action,
		Channel: logArg.Channel, Recipient: logArg.Recipient, Status: logArg.Status,
		AttemptedAt: ts(), CreatedAt: ts(), CreatedBy: logArg.CreatedBy,
	}
	f.dispatches[row.ID] = append(f.dispatches[row.ID], logRow)
	f.lastOutbox = append(f.lastOutbox, ev)
	return row, logRow, nil
}

func (f *fakeStore) ListDispatchLogs(_ context.Context, _ []uuid.UUID, jobID uuid.UUID, limit, offset int32) ([]outdb.OutOutputDispatchLog, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.jobs[jobID]; !ok {
		return nil, pgx.ErrNoRows
	}
	return paginate(f.dispatches[jobID], limit, offset), nil
}

func paginate[T any](rows []T, limit, offset int32) []T {
	if int(offset) >= len(rows) {
		return []T{}
	}
	end := int(offset + limit)
	if end > len(rows) {
		end = len(rows)
	}
	return rows[offset:end]
}

type fakeRenderer struct {
	store   *fakeStore
	called  bool
	err     error
	updated *outdb.OutOutputJob
}

func (f *fakeRenderer) Render(_ context.Context, _ []uuid.UUID, _, _ uuid.UUID, job outdb.OutOutputJob) (outdb.OutOutputJob, error) {
	f.called = true
	if f.err != nil {
		return job, f.err
	}
	if f.updated != nil {
		return *f.updated, nil
	}
	job.Status = "Rendered"
	job.RowVersion++
	if f.store != nil {
		f.store.mu.Lock()
		f.store.jobs[job.ID] = job
		f.store.mu.Unlock()
	}
	return job, nil
}

type testEnv struct {
	store *fakeStore
	rend  *fakeRenderer
	h     http.Handler
	org   string
	user  string
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	e := &testEnv{
		store: newFakeStore(),
		rend:  &fakeRenderer{},
		org:   uuid.NewString(),
		user:  uuid.NewString(),
	}
	e.rend.store = e.store
	mux := http.NewServeMux()
	NewServer(e.store, e.rend).Register(mux)
	e.h = httpx.Middleware(mux)
	return e
}

func (e *testEnv) request(method, path string, body any, perms string, headers map[string]string) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("X-Organization-Id", e.org)
	req.Header.Set("X-User-Id", e.user)
	req.Header.Set("X-Permissions", perms)
	if method == http.MethodPost {
		req.Header.Set("Idempotency-Key", uuid.NewString())
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	return rec
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode body %q: %v", rec.Body.String(), err)
	}
	return out
}

func errCode(body map[string]any) string {
	e, _ := body["error"].(map[string]any)
	c, _ := e["code"].(string)
	return c
}

func TestTemplateCRUDAndRBAC(t *testing.T) {
	e := newTestEnv(t)
	if r := e.request(http.MethodPost, "/output-templates", map[string]any{"code": "PO1", "name": "PO", "documentType": "po", "titleTemplate": "PO {{poNo}}"}, "output:read", nil); r.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without output:write, got %d: %s", r.Code, r.Body.String())
	}
	key := uuid.NewString()
	body := map[string]any{"code": "PO1", "name": "Purchase Order", "documentType": "po", "titleTemplate": "PO {{poNo}}", "bodyTemplate": "Total {{totalAmount}}"}
	r := e.request(http.MethodPost, "/output-templates", body, "output:write", map[string]string{"Idempotency-Key": key})
	if r.Code != http.StatusCreated || r.Header().Get("ETag") != `"1"` {
		t.Fatalf("create template = %d etag=%s body=%s", r.Code, r.Header().Get("ETag"), r.Body.String())
	}
	created := decode(t, r)
	if created["documentType"] != "PO" {
		t.Fatalf("documentType = %v, want PO", created["documentType"])
	}
	tplID := created["id"].(string)

	// Idempotent replay must not create a second template.
	r2 := e.request(http.MethodPost, "/output-templates", body, "output:write", map[string]string{"Idempotency-Key": key})
	if r2.Code != http.StatusCreated || e.store.createCalls != 1 {
		t.Fatalf("replay = %d createCalls=%d", r2.Code, e.store.createCalls)
	}
	// Same key with different body conflicts.
	r3 := e.request(http.MethodPost, "/output-templates", map[string]any{"code": "PO2", "name": "X", "documentType": "PO", "titleTemplate": "Y"}, "output:write", map[string]string{"Idempotency-Key": key})
	if r3.Code != http.StatusConflict || errCode(decode(t, r3)) != "IDEMPOTENCY_KEY_REUSED" {
		t.Fatalf("hash mismatch = %d %s", r3.Code, r3.Body.String())
	}
	// Duplicate code maps to 409.
	r4 := e.request(http.MethodPost, "/output-templates", body, "output:write", nil)
	if r4.Code != http.StatusConflict || errCode(decode(t, r4)) != "DUPLICATE_RESOURCE" {
		t.Fatalf("duplicate = %d %s", r4.Code, r4.Body.String())
	}
	// Validation failure.
	if r := e.request(http.MethodPost, "/output-templates", map[string]any{"name": "No code"}, "output:write", nil); r.Code != http.StatusBadRequest {
		t.Fatalf("validation = %d", r.Code)
	}

	// List + filters.
	r = e.request(http.MethodGet, "/output-templates?documentType=po&page=1&size=10", nil, "output:read", nil)
	if r.Code != http.StatusOK || len(decode(t, r)["data"].([]any)) != 1 {
		t.Fatalf("list templates = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodGet, "/output-templates?documentType=Invoice", nil, "output:read", nil); len(decode(t, r)["data"].([]any)) != 0 {
		t.Fatalf("filter by documentType failed: %s", r.Body.String())
	}

	// Get.
	if r := e.request(http.MethodGet, "/output-templates/"+tplID, nil, "output:read", nil); r.Code != http.StatusOK || r.Header().Get("ETag") != `"1"` {
		t.Fatalf("get template = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodGet, "/output-templates/"+uuid.NewString(), nil, "output:read", nil); r.Code != http.StatusNotFound {
		t.Fatalf("get missing template = %d", r.Code)
	}

	// Update requires If-Match.
	upd := map[string]any{"code": "PO1", "name": "PO Updated", "documentType": "PO", "titleTemplate": "PO {{poNo}}", "isActive": false}
	if r := e.request(http.MethodPut, "/output-templates/"+tplID, upd, "output:write", nil); r.Code != http.StatusPreconditionRequired {
		t.Fatalf("update without If-Match = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodPut, "/output-templates/"+tplID, upd, "output:write", map[string]string{"If-Match": `"9"`}); r.Code != http.StatusConflict || errCode(decode(t, r)) != "VERSION_CONFLICT" {
		t.Fatalf("stale update = %d %s", r.Code, r.Body.String())
	}
	r = e.request(http.MethodPut, "/output-templates/"+tplID, upd, "output:write", map[string]string{"If-Match": `"1"`})
	if r.Code != http.StatusOK || r.Header().Get("ETag") != `"2"` || decode(t, r)["name"] != "PO Updated" {
		t.Fatalf("update template = %d %s", r.Code, r.Body.String())
	}

	// Delete.
	if r := e.request(http.MethodDelete, "/output-templates/"+tplID, nil, "output:write", map[string]string{"If-Match": `"1"`}); r.Code != http.StatusConflict {
		t.Fatalf("stale delete = %d", r.Code)
	}
	if r := e.request(http.MethodDelete, "/output-templates/"+tplID, nil, "output:write", map[string]string{"If-Match": `"2"`}); r.Code != http.StatusNoContent {
		t.Fatalf("delete template = %d %s", r.Code, r.Body.String())
	}
}

func TestRuleCRUD(t *testing.T) {
	e := newTestEnv(t)
	tplID := uuid.NewString()
	if r := e.request(http.MethodPost, "/output-rules", map[string]any{"documentType": "PO"}, "output:write", nil); r.Code != http.StatusBadRequest {
		t.Fatalf("missing templateId = %d", r.Code)
	}
	if r := e.request(http.MethodPost, "/output-rules", map[string]any{"documentType": "PO", "templateId": tplID, "conditionField": "currencyCode", "conditionValue": "IDR", "priority": -1}, "output:write", nil); r.Code != http.StatusBadRequest {
		t.Fatalf("negative priority = %d", r.Code)
	}
	body := map[string]any{"documentType": "po", "templateId": tplID, "conditionField": "currencyCode", "conditionValue": "IDR", "priority": 10, "channel": "email"}
	r := e.request(http.MethodPost, "/output-rules", body, "output:write", nil)
	if r.Code != http.StatusCreated {
		t.Fatalf("create rule = %d %s", r.Code, r.Body.String())
	}
	created := decode(t, r)
	ruleID := created["id"].(string)
	if created["channel"] != "EMAIL" || created["documentType"] != "PO" {
		t.Fatalf("unexpected rule: %v", created)
	}
	if r := e.request(http.MethodGet, "/output-rules?documentType=PO", nil, "output:read", nil); r.Code != http.StatusOK || len(decode(t, r)["data"].([]any)) != 1 {
		t.Fatalf("list rules = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodGet, "/output-rules/"+ruleID, nil, "output:read", nil); r.Code != http.StatusOK {
		t.Fatalf("get rule = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodGet, "/output-rules/"+uuid.NewString(), nil, "output:read", nil); r.Code != http.StatusNotFound {
		t.Fatalf("get missing rule = %d", r.Code)
	}
	upd := map[string]any{"documentType": "PO", "templateId": tplID, "conditionField": "*", "conditionValue": "*", "priority": 5}
	if r := e.request(http.MethodPut, "/output-rules/"+ruleID, upd, "output:write", nil); r.Code != http.StatusPreconditionRequired {
		t.Fatalf("rule update without If-Match = %d", r.Code)
	}
	if r := e.request(http.MethodPut, "/output-rules/"+ruleID, upd, "output:write", map[string]string{"If-Match": `"1"`}); r.Code != http.StatusOK || r.Header().Get("ETag") != `"2"` {
		t.Fatalf("update rule = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodDelete, "/output-rules/"+ruleID, nil, "output:write", map[string]string{"If-Match": `"2"`}); r.Code != http.StatusNoContent {
		t.Fatalf("delete rule = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodDelete, "/output-rules/"+ruleID, nil, "output:write", map[string]string{"If-Match": `"2"`}); r.Code != http.StatusConflict {
		t.Fatalf("delete missing rule = %d", r.Code)
	}
}

func TestJobLifecycle(t *testing.T) {
	e := newTestEnv(t)
	tplID := uuid.New()
	e.store.templates[tplID] = outdb.OutOutputTemplate{
		ID: tplID, OrganizationID: uuid.MustParse(e.org), Code: "PO1", DocumentType: "PO",
		OutputFormat: "PDF", Channel: "EMAIL", TitleTemplate: "PO", IsActive: true, RowVersion: 1,
	}
	entityID := uuid.NewString()

	if r := e.request(http.MethodPost, "/output-jobs", map[string]any{"documentType": "PO", "entityId": entityID}, "output:write", nil); r.Code != http.StatusUnprocessableEntity || errCode(decode(t, r)) != "NO_DETERMINATION_RULE" {
		t.Fatalf("no rule create job = %d %s", r.Code, r.Body.String())
	}
	e.store.activeRule = &outdb.OutDeterminationRule{ID: uuid.New(), DocumentType: "PO", TemplateID: tplID, Channel: "PORTAL", Priority: 10, IsActive: true}
	r := e.request(http.MethodPost, "/output-jobs", map[string]any{
		"documentType": "po", "entityId": entityID, "recipient": "vendor@example.com", "payload": map[string]any{"poNo": "PO-9"},
	}, "output:write", nil)
	if r.Code != http.StatusCreated {
		t.Fatalf("create job = %d %s", r.Code, r.Body.String())
	}
	job := decode(t, r)
	jobID := job["id"].(string)
	if job["status"] != "Pending" || job["channel"] != "PORTAL" || job["templateId"] != tplID.String() {
		t.Fatalf("unexpected job: %v", job)
	}
	// Validation cases.
	if r := e.request(http.MethodPost, "/output-jobs", map[string]any{"documentType": "PO", "entityId": "bad", "templateId": tplID.String()}, "output:write", nil); r.Code != http.StatusBadRequest {
		t.Fatalf("bad entity id = %d", r.Code)
	}
	if r := e.request(http.MethodPost, "/output-jobs", map[string]any{"documentType": "PO", "entityId": entityID, "templateId": uuid.NewString()}, "output:write", nil); r.Code != http.StatusNotFound {
		t.Fatalf("missing template = %d", r.Code)
	}
	if r := e.request(http.MethodPost, "/output-jobs", map[string]any{"documentType": "PO", "entityId": entityID, "templateId": tplID.String()}, "output:write", nil); r.Code != http.StatusCreated {
		t.Fatalf("explicit template job = %d %s", r.Code, r.Body.String())
	}

	// Get/list.
	if r := e.request(http.MethodGet, "/output-jobs/"+jobID, nil, "output:read", nil); r.Code != http.StatusOK {
		t.Fatalf("get job = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodGet, "/output-jobs?status=Pending&documentType=PO", nil, "output:read", nil); r.Code != http.StatusOK || len(decode(t, r)["data"].([]any)) != 2 {
		t.Fatalf("list jobs = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodGet, "/output-jobs/"+uuid.NewString(), nil, "output:read", nil); r.Code != http.StatusNotFound {
		t.Fatalf("get missing job = %d", r.Code)
	}

	// Render: If-Match required, stale conflicts.
	if r := e.request(http.MethodPost, "/output-jobs/"+jobID+"/render", nil, "output:write", nil); r.Code != http.StatusPreconditionRequired {
		t.Fatalf("render without If-Match = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodPost, "/output-jobs/"+jobID+"/render", nil, "output:write", map[string]string{"If-Match": `"5"`}); r.Code != http.StatusConflict || errCode(decode(t, r)) != "VERSION_CONFLICT" {
		t.Fatalf("render stale = %d %s", r.Code, r.Body.String())
	}
	r = e.request(http.MethodPost, "/output-jobs/"+jobID+"/render", nil, "output:write", map[string]string{"If-Match": `"1"`})
	if r.Code != http.StatusOK || !e.rend.called || decode(t, r)["status"] != "Rendered" {
		t.Fatalf("render job = %d called=%v %s", r.Code, e.rend.called, r.Body.String())
	}

	// Dispatch transitions job and records log.
	disp := e.request(http.MethodPost, "/output-jobs/"+jobID+"/dispatch", map[string]any{"channel": "email", "recipient": "dest@example.com"}, "output:write", map[string]string{"If-Match": `"2"`})
	if disp.Code != http.StatusOK {
		t.Fatalf("dispatch job = %d %s", disp.Code, disp.Body.String())
	}
	dbody := decode(t, disp)
	if dbody["job"].(map[string]any)["status"] != "Dispatched" || dbody["dispatch"].(map[string]any)["action"] != "Dispatch" {
		t.Fatalf("unexpected dispatch body: %v", dbody)
	}
	if len(e.store.lastOutbox) == 0 || e.store.lastOutbox[len(e.store.lastOutbox)-1].EventType != "output.document.dispatched" {
		t.Fatalf("expected output.document.dispatched outbox event, got %+v", e.store.lastOutbox)
	}

	// Reprint increments count and logs Reprint.
	rep := e.request(http.MethodPost, "/output-jobs/"+jobID+"/reprint", map[string]any{"channel": "print"}, "output:write", map[string]string{"If-Match": `"3"`})
	if rep.Code != http.StatusOK {
		t.Fatalf("reprint job = %d %s", rep.Code, rep.Body.String())
	}
	rbody := decode(t, rep)
	if rbody["job"].(map[string]any)["reprintCount"].(float64) != 1 || rbody["dispatch"].(map[string]any)["action"] != "Reprint" {
		t.Fatalf("unexpected reprint body: %v", rbody)
	}

	// Dispatch list contains both attempts.
	dispatches := e.request(http.MethodGet, "/output-jobs/"+jobID+"/dispatches", nil, "output:read", nil)
	if dispatches.Code != http.StatusOK || len(decode(t, dispatches)["data"].([]any)) != 2 {
		t.Fatalf("list dispatches = %d %s", dispatches.Code, dispatches.Body.String())
	}
	if r := e.request(http.MethodGet, "/output-jobs/"+uuid.NewString()+"/dispatches", nil, "output:read", nil); r.Code != http.StatusNotFound {
		t.Fatalf("list dispatches missing job = %d", r.Code)
	}

	// Invalid state: pending job cannot be dispatched or reprinted.
	pending := e.store.jobs[uuid.MustParse(jobID)]
	pending.ID = uuid.New()
	pending.Status = "Pending"
	pending.RowVersion = 1
	e.store.jobs[pending.ID] = pending
	if r := e.request(http.MethodPost, "/output-jobs/"+pending.ID.String()+"/dispatch", map[string]any{}, "output:write", map[string]string{"If-Match": `"1"`}); r.Code != http.StatusConflict || errCode(decode(t, r)) != "INVALID_STATE" {
		t.Fatalf("dispatch pending = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodPost, "/output-jobs/"+pending.ID.String()+"/reprint", map[string]any{}, "output:write", map[string]string{"If-Match": `"1"`}); r.Code != http.StatusConflict || errCode(decode(t, r)) != "INVALID_STATE" {
		t.Fatalf("reprint pending = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodPost, "/output-jobs/"+pending.ID.String()+"/render", nil, "output:write", map[string]string{"If-Match": `"1"`}); r.Code != http.StatusOK {
		t.Fatalf("render pending = %d %s", r.Code, r.Body.String())
	}
	// Render on already Rendered/Failed mismatch returns 409 INVALID_STATE.
	rendered := e.store.jobs[uuid.MustParse(jobID)]
	rendered.ID = uuid.New()
	rendered.Status = "Dispatched"
	rendered.RowVersion = 1
	e.store.jobs[rendered.ID] = rendered
	if r := e.request(http.MethodPost, "/output-jobs/"+rendered.ID.String()+"/render", nil, "output:write", map[string]string{"If-Match": `"1"`}); r.Code != http.StatusConflict || errCode(decode(t, r)) != "INVALID_STATE" {
		t.Fatalf("render dispatched = %d %s", r.Code, r.Body.String())
	}
}

func TestRenderErrorPassthroughAndIdempotentReplay(t *testing.T) {
	e := newTestEnv(t)
	tplID := uuid.New()
	e.store.templates[tplID] = outdb.OutOutputTemplate{ID: tplID, OrganizationID: uuid.MustParse(e.org), Code: "PO1", DocumentType: "PO", Channel: "PRINT", TitleTemplate: "PO", IsActive: true, RowVersion: 1}
	r := e.request(http.MethodPost, "/output-jobs", map[string]any{"documentType": "PO", "entityId": uuid.NewString(), "templateId": tplID.String()}, "output:write", nil)
	if r.Code != http.StatusCreated {
		t.Fatalf("create job = %d %s", r.Code, r.Body.String())
	}
	jobID := decode(t, r)["id"].(string)
	e.rend.err = &httpx.APIError{Status: http.StatusBadGateway, Code: "DMS_ARCHIVE_FAILED", Message: "gagal mengarsipkan"}
	if r := e.request(http.MethodPost, "/output-jobs/"+jobID+"/render", nil, "output:write", map[string]string{"If-Match": `"1"`}); r.Code != http.StatusBadGateway || errCode(decode(t, r)) != "DMS_ARCHIVE_FAILED" {
		t.Fatalf("render error = %d %s", r.Code, r.Body.String())
	}
	// Idempotent dispatch replay returns the same response without a second state change.
	e.rend.err = nil
	if r := e.request(http.MethodPost, "/output-jobs/"+jobID+"/render", nil, "output:write", map[string]string{"If-Match": `"1"`}); r.Code != http.StatusOK {
		t.Fatalf("render retry = %d %s", r.Code, r.Body.String())
	}
	key := uuid.NewString()
	hdr := map[string]string{"If-Match": `"2"`, "Idempotency-Key": key}
	first := e.request(http.MethodPost, "/output-jobs/"+jobID+"/dispatch", map[string]any{"channel": "PRINT"}, "output:write", hdr)
	if first.Code != http.StatusOK {
		t.Fatalf("first dispatch = %d %s", first.Code, first.Body.String())
	}
	second := e.request(http.MethodPost, "/output-jobs/"+jobID+"/dispatch", map[string]any{"channel": "PRINT"}, "output:write", hdr)
	if second.Code != first.Code || second.Body.String() != first.Body.String() {
		t.Fatalf("replay mismatch: first=%d %s second=%d %s", first.Code, first.Body.String(), second.Code, second.Body.String())
	}
	got := e.store.jobs[uuid.MustParse(jobID)]
	if got.RowVersion != 3 || len(e.store.dispatches[got.ID]) != 1 {
		t.Fatalf("replay must not mutate job: version=%d logs=%d", got.RowVersion, len(e.store.dispatches[got.ID]))
	}
	if !strings.Contains(first.Header().Get("ETag"), "3") {
		t.Fatalf("dispatch etag = %q", first.Header().Get("ETag"))
	}
}
