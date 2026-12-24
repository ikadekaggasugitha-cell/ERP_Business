package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/job-scheduler-service/internal/jobdb"
	"github.com/sinergiinvestasiproperti/erp/services/job-scheduler-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

func ts() pgtype.Timestamptz { return pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true} }

type fakeStore struct {
	mu          sync.Mutex
	defs        map[uuid.UUID]jobdb.JobJobDefinition
	schedules   map[uuid.UUID]jobdb.JobJobSchedule
	runs        map[uuid.UUID]jobdb.JobJobRun
	logs        map[uuid.UUID][]jobdb.JobJobRunLog
	ranges      map[uuid.UUID]jobdb.JobNumberRangeObject
	intervals   map[uuid.UUID][]jobdb.JobNumberRangeInterval
	outbox      []jobdb.InsertOutboxParams
	defCreates  int
	rangeCreate int
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		defs:      map[uuid.UUID]jobdb.JobJobDefinition{},
		schedules: map[uuid.UUID]jobdb.JobJobSchedule{},
		runs:      map[uuid.UUID]jobdb.JobJobRun{},
		logs:      map[uuid.UUID][]jobdb.JobJobRunLog{},
		ranges:    map[uuid.UUID]jobdb.JobNumberRangeObject{},
		intervals: map[uuid.UUID][]jobdb.JobNumberRangeInterval{},
	}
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

func (f *fakeStore) CreateDefinition(_ context.Context, _ []uuid.UUID, arg jobdb.CreateDefinitionParams, sched *jobdb.UpsertScheduleParams) (jobdb.JobJobDefinition, *jobdb.JobJobSchedule, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.defCreates++
	for _, d := range f.defs {
		if d.OrganizationID == arg.OrganizationID && d.Code == arg.Code {
			return jobdb.JobJobDefinition{}, nil, httpx.Conflict("DUPLICATE_RESOURCE", "kode job definition sudah digunakan")
		}
	}
	row := jobdb.JobJobDefinition{
		ID: uuid.New(), OrganizationID: arg.OrganizationID, Code: arg.Code, Name: arg.Name,
		JobType: arg.JobType, Description: arg.Description, ParametersSchema: arg.ParametersSchema,
		IsActive: arg.IsActive, CreatedAt: ts(), CreatedBy: arg.CreatedBy, UpdatedAt: ts(), RowVersion: 1,
	}
	f.defs[row.ID] = row
	var out *jobdb.JobJobSchedule
	if sched != nil {
		s := jobdb.JobJobSchedule{
			ID: uuid.New(), OrganizationID: row.OrganizationID, JobDefinitionID: row.ID,
			CronExpression: sched.CronExpression, TimeZone: sched.TimeZone, NextRunAt: sched.NextRunAt,
			IsActive: sched.IsActive, CreatedAt: ts(), CreatedBy: sched.CreatedBy, UpdatedAt: ts(), RowVersion: 1,
		}
		f.schedules[row.ID] = s
		out = &s
	}
	return row, out, nil
}

func (f *fakeStore) GetDefinition(_ context.Context, _ []uuid.UUID, id uuid.UUID) (jobdb.JobJobDefinition, *jobdb.JobJobSchedule, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row, ok := f.defs[id]
	if !ok {
		return jobdb.JobJobDefinition{}, nil, pgx.ErrNoRows
	}
	var sched *jobdb.JobJobSchedule
	if s, ok := f.schedules[id]; ok {
		cp := s
		sched = &cp
	}
	return row, sched, nil
}

func (f *fakeStore) ListDefinitions(_ context.Context, _ []uuid.UUID, arg jobdb.ListDefinitionsParams) ([]jobdb.JobJobDefinition, map[uuid.UUID]jobdb.JobJobSchedule, int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var all []jobdb.JobJobDefinition
	for _, d := range f.defs {
		if arg.JobType != nil && d.JobType != *arg.JobType {
			continue
		}
		if arg.IsActive != nil && d.IsActive != *arg.IsActive {
			continue
		}
		all = append(all, d)
	}
	schedules := map[uuid.UUID]jobdb.JobJobSchedule{}
	for k, v := range f.schedules {
		schedules[k] = v
	}
	return paginate(all, arg.Limit, arg.Offset), schedules, int64(len(all)), nil
}

func (f *fakeStore) UpdateDefinition(_ context.Context, _ []uuid.UUID, arg jobdb.UpdateDefinitionParams, sched *jobdb.UpsertScheduleParams) (jobdb.JobJobDefinition, *jobdb.JobJobSchedule, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row, ok := f.defs[arg.ID]
	if !ok || row.RowVersion != arg.RowVersion {
		return jobdb.JobJobDefinition{}, nil, pgx.ErrNoRows
	}
	row.Code, row.Name, row.JobType, row.Description = arg.Code, arg.Name, arg.JobType, arg.Description
	row.ParametersSchema, row.IsActive, row.UpdatedBy = arg.ParametersSchema, arg.IsActive, arg.UpdatedBy
	row.RowVersion++
	row.UpdatedAt = ts()
	f.defs[arg.ID] = row
	var out *jobdb.JobJobSchedule
	if sched != nil {
		s := f.schedules[row.ID]
		if s.ID == uuid.Nil {
			s.ID = uuid.New()
			s.CreatedAt, s.CreatedBy = ts(), sched.CreatedBy
			s.RowVersion = 1
		}
		s.OrganizationID, s.JobDefinitionID = row.OrganizationID, row.ID
		s.CronExpression, s.TimeZone, s.NextRunAt, s.IsActive = sched.CronExpression, sched.TimeZone, sched.NextRunAt, sched.IsActive
		s.UpdatedBy, s.UpdatedAt = arg.UpdatedBy, ts()
		f.schedules[row.ID] = s
		cp := s
		out = &cp
	} else if s, ok := f.schedules[row.ID]; ok {
		cp := s
		out = &cp
	}
	return row, out, nil
}

func (f *fakeStore) DeleteDefinition(_ context.Context, _ []uuid.UUID, id uuid.UUID, rowVersion int32, actor uuid.UUID) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row, ok := f.defs[id]
	if !ok || row.RowVersion != rowVersion {
		return 0, nil
	}
	delete(f.defs, id)
	if s, ok := f.schedules[id]; ok {
		s.IsActive = false
		s.UpdatedBy = &actor
		f.schedules[id] = s
	}
	return 1, nil
}

func (f *fakeStore) CreateRun(_ context.Context, _ []uuid.UUID, arg jobdb.CreateRunParams) (jobdb.JobJobRun, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	def, ok := f.defs[arg.JobDefinitionID]
	if !ok {
		return jobdb.JobJobRun{}, pgx.ErrNoRows
	}
	if !def.IsActive {
		return jobdb.JobJobRun{}, repository.ErrDefinitionInactive
	}
	for _, r := range f.runs {
		if r.OrganizationID == def.OrganizationID && r.RunNo == arg.RunNo {
			return jobdb.JobJobRun{}, httpx.Conflict("DUPLICATE_RESOURCE", "runNo sudah digunakan")
		}
	}
	row := jobdb.JobJobRun{
		ID: uuid.New(), OrganizationID: def.OrganizationID, JobDefinitionID: def.ID, RunNo: arg.RunNo,
		Status: arg.Status, TriggerMode: arg.TriggerMode, Parameters: arg.Parameters,
		CreatedAt: ts(), CreatedBy: arg.CreatedBy, UpdatedAt: ts(), RowVersion: 1,
	}
	f.runs[row.ID] = row
	return row, nil
}

func (f *fakeStore) GetRun(_ context.Context, _ []uuid.UUID, id uuid.UUID) (jobdb.JobJobRun, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row, ok := f.runs[id]
	if !ok {
		return jobdb.JobJobRun{}, pgx.ErrNoRows
	}
	return row, nil
}

func (f *fakeStore) ListRuns(_ context.Context, _ []uuid.UUID, arg jobdb.ListRunsParams) ([]jobdb.JobJobRun, int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var all []jobdb.JobJobRun
	for _, r := range f.runs {
		if arg.Status != nil && r.Status != *arg.Status {
			continue
		}
		if arg.JobDefinitionID != nil && r.JobDefinitionID != *arg.JobDefinitionID {
			continue
		}
		all = append(all, r)
	}
	return paginate(all, arg.Limit, arg.Offset), int64(len(all)), nil
}

func (f *fakeStore) appendLog(run jobdb.JobJobRun, level, msg string, actor uuid.UUID) {
	f.logs[run.ID] = append(f.logs[run.ID], jobdb.JobJobRunLog{
		ID: uuid.New(), OrganizationID: run.OrganizationID, JobRunID: run.ID, Level: level,
		Message: msg, LoggedAt: ts(), CreatedAt: ts(), CreatedBy: actor,
	})
}

func (f *fakeStore) TriggerRun(_ context.Context, _ []uuid.UUID, id uuid.UUID, rowVersion int32, actor, corr uuid.UUID) (repository.RunMutation, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row, ok := f.runs[id]
	if !ok || row.RowVersion != rowVersion || row.Status != "Scheduled" {
		return repository.RunMutation{}, pgx.ErrNoRows
	}
	row.Status, row.TriggeredBy, row.UpdatedBy = "Running", &actor, &actor
	row.StartedAt = ts()
	row.RowVersion++
	row.UpdatedAt = ts()
	f.runs[id] = row
	f.appendLog(row, "INFO", "Job run triggered", actor)
	f.outbox = append(f.outbox, jobdb.InsertOutboxParams{
		AggregateType: "JobRun", AggregateID: row.ID, EventType: repository.EventRunTriggered,
		Payload: []byte(`{}`), OrganizationID: row.OrganizationID, CorrelationID: corr,
	})
	return repository.RunMutation{Run: row, Log: f.logs[id][len(f.logs[id])-1]}, nil
}

func (f *fakeStore) CompleteRun(_ context.Context, _ []uuid.UUID, id uuid.UUID, rowVersion int32, actor, corr uuid.UUID, summary []byte) (repository.RunMutation, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row, ok := f.runs[id]
	if !ok || row.RowVersion != rowVersion || row.Status != "Running" {
		return repository.RunMutation{}, pgx.ErrNoRows
	}
	row.Status, row.ResultSummary, row.FinishedAt = "Completed", summary, ts()
	row.UpdatedBy = &actor
	row.RowVersion++
	row.UpdatedAt = ts()
	f.runs[id] = row
	f.appendLog(row, "INFO", "Job run completed", actor)
	f.outbox = append(f.outbox, jobdb.InsertOutboxParams{
		AggregateType: "JobRun", AggregateID: row.ID, EventType: repository.EventRunCompleted,
		Payload: []byte(`{}`), OrganizationID: row.OrganizationID, CorrelationID: corr,
	})
	return repository.RunMutation{Run: row, Log: f.logs[id][len(f.logs[id])-1]}, nil
}

func (f *fakeStore) FailRun(_ context.Context, _ []uuid.UUID, id uuid.UUID, rowVersion int32, actor, corr uuid.UUID, errMsg string) (repository.RunMutation, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row, ok := f.runs[id]
	if !ok || row.RowVersion != rowVersion || row.Status != "Running" {
		return repository.RunMutation{}, pgx.ErrNoRows
	}
	row.Status, row.ErrorMessage, row.FinishedAt = "Failed", &errMsg, ts()
	row.UpdatedBy = &actor
	row.RowVersion++
	row.UpdatedAt = ts()
	f.runs[id] = row
	f.appendLog(row, "ERROR", "Job run failed: "+errMsg, actor)
	f.outbox = append(f.outbox, jobdb.InsertOutboxParams{
		AggregateType: "JobRun", AggregateID: row.ID, EventType: repository.EventRunFailed,
		Payload: []byte(`{}`), OrganizationID: row.OrganizationID, CorrelationID: corr,
	})
	return repository.RunMutation{Run: row, Log: f.logs[id][len(f.logs[id])-1]}, nil
}

func (f *fakeStore) CancelRun(_ context.Context, _ []uuid.UUID, id uuid.UUID, rowVersion int32, actor, corr uuid.UUID, reason *string) (repository.RunMutation, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row, ok := f.runs[id]
	if !ok || row.RowVersion != rowVersion || (row.Status != "Scheduled" && row.Status != "Running") {
		return repository.RunMutation{}, pgx.ErrNoRows
	}
	row.Status, row.FinishedAt, row.UpdatedBy = "Cancelled", ts(), &actor
	if reason != nil {
		row.ErrorMessage = reason
	}
	row.RowVersion++
	row.UpdatedAt = ts()
	f.runs[id] = row
	msg := "Job run cancelled"
	if reason != nil && *reason != "" {
		msg += ": " + *reason
	}
	f.appendLog(row, "WARN", msg, actor)
	f.outbox = append(f.outbox, jobdb.InsertOutboxParams{
		AggregateType: "JobRun", AggregateID: row.ID, EventType: repository.EventRunFailed,
		Payload: []byte(`{"cancelled":true}`), OrganizationID: row.OrganizationID, CorrelationID: corr,
	})
	return repository.RunMutation{Run: row, Log: f.logs[id][len(f.logs[id])-1]}, nil
}

func (f *fakeStore) ListRunLogs(_ context.Context, _ []uuid.UUID, runID uuid.UUID, limit, offset int32) ([]jobdb.JobJobRunLog, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.runs[runID]; !ok {
		return nil, pgx.ErrNoRows
	}
	return paginate(f.logs[runID], limit, offset), nil
}

func (f *fakeStore) CreateNumberRange(_ context.Context, _ []uuid.UUID, objArg jobdb.CreateNumberRangeObjectParams, intervals []jobdb.CreateNumberRangeIntervalParams) (jobdb.JobNumberRangeObject, []jobdb.JobNumberRangeInterval, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.rangeCreate++
	for _, o := range f.ranges {
		if o.OrganizationID == objArg.OrganizationID && o.ObjectCode == objArg.ObjectCode {
			return jobdb.JobNumberRangeObject{}, nil, httpx.Conflict("DUPLICATE_RESOURCE", "objectCode number range sudah digunakan")
		}
	}
	obj := jobdb.JobNumberRangeObject{
		ID: uuid.New(), OrganizationID: objArg.OrganizationID, ObjectCode: objArg.ObjectCode,
		Name: objArg.Name, Description: objArg.Description, Prefix: objArg.Prefix, Suffix: objArg.Suffix,
		Padding: objArg.Padding, IsActive: objArg.IsActive, CreatedAt: ts(), CreatedBy: objArg.CreatedBy,
		UpdatedAt: ts(), RowVersion: 1,
	}
	f.ranges[obj.ID] = obj
	var out []jobdb.JobNumberRangeInterval
	for _, iv := range intervals {
		row := jobdb.JobNumberRangeInterval{
			ID: uuid.New(), OrganizationID: obj.OrganizationID, ObjectID: obj.ID,
			CompanyCode: iv.CompanyCode, FiscalYear: iv.FiscalYear, NumberFrom: iv.NumberFrom,
			NumberTo: iv.NumberTo, CurrentNumber: iv.CurrentNumber, IsActive: iv.IsActive,
			CreatedAt: ts(), CreatedBy: iv.CreatedBy, UpdatedAt: ts(), RowVersion: 1,
		}
		out = append(out, row)
	}
	f.intervals[obj.ID] = out
	return obj, out, nil
}

func (f *fakeStore) GetNumberRange(_ context.Context, _ []uuid.UUID, id uuid.UUID) (jobdb.JobNumberRangeObject, []jobdb.JobNumberRangeInterval, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	obj, ok := f.ranges[id]
	if !ok {
		return jobdb.JobNumberRangeObject{}, nil, pgx.ErrNoRows
	}
	return obj, append([]jobdb.JobNumberRangeInterval{}, f.intervals[id]...), nil
}

func (f *fakeStore) ListNumberRanges(_ context.Context, _ []uuid.UUID, limit, offset int32) ([]jobdb.JobNumberRangeObject, map[uuid.UUID][]jobdb.JobNumberRangeInterval, int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var all []jobdb.JobNumberRangeObject
	for _, o := range f.ranges {
		all = append(all, o)
	}
	byObject := map[uuid.UUID][]jobdb.JobNumberRangeInterval{}
	for k, v := range f.intervals {
		byObject[k] = append([]jobdb.JobNumberRangeInterval{}, v...)
	}
	return paginate(all, limit, offset), byObject, int64(len(all)), nil
}

func (f *fakeStore) UpdateNumberRange(_ context.Context, _ []uuid.UUID, arg jobdb.UpdateNumberRangeObjectParams) (jobdb.JobNumberRangeObject, []jobdb.JobNumberRangeInterval, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	obj, ok := f.ranges[arg.ID]
	if !ok || obj.RowVersion != arg.RowVersion {
		return jobdb.JobNumberRangeObject{}, nil, pgx.ErrNoRows
	}
	obj.ObjectCode, obj.Name, obj.Description = arg.ObjectCode, arg.Name, arg.Description
	obj.Prefix, obj.Suffix, obj.Padding, obj.IsActive = arg.Prefix, arg.Suffix, arg.Padding, arg.IsActive
	obj.UpdatedBy = arg.UpdatedBy
	obj.RowVersion++
	obj.UpdatedAt = ts()
	f.ranges[arg.ID] = obj
	return obj, append([]jobdb.JobNumberRangeInterval{}, f.intervals[arg.ID]...), nil
}

func (f *fakeStore) DeleteNumberRange(_ context.Context, _ []uuid.UUID, id uuid.UUID, rowVersion int32, actor uuid.UUID) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	obj, ok := f.ranges[id]
	if !ok || obj.RowVersion != rowVersion {
		return 0, nil
	}
	delete(f.ranges, id)
	delete(f.intervals, id)
	_ = actor
	return 1, nil
}

func fakeFormat(obj jobdb.JobNumberRangeObject, n int64) string {
	num := fmt.Sprintf("%d", n)
	if obj.Padding > 0 {
		num = fmt.Sprintf("%0*d", obj.Padding, n)
	}
	return obj.Prefix + num + obj.Suffix
}

func (f *fakeStore) NextNumber(_ context.Context, _ []uuid.UUID, objectID uuid.UUID, expectedVersion int32, companyCode string, fiscalYear int32, actor uuid.UUID) (repository.NextNumberResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	obj, ok := f.ranges[objectID]
	if !ok {
		return repository.NextNumberResult{}, pgx.ErrNoRows
	}
	if obj.RowVersion != expectedVersion {
		return repository.NextNumberResult{}, repository.ErrNumberRangeVersionConflict
	}
	if !obj.IsActive {
		return repository.NextNumberResult{}, repository.ErrNumberRangeInactive
	}
	rows := f.intervals[objectID]
	idx := -1
	for i, iv := range rows {
		if iv.CompanyCode == companyCode && iv.FiscalYear == fiscalYear && iv.IsActive {
			idx = i
			break
		}
	}
	if idx < 0 {
		return repository.NextNumberResult{}, repository.ErrIntervalNotFound
	}
	iv := rows[idx]
	if iv.CurrentNumber >= iv.NumberTo {
		return repository.NextNumberResult{}, repository.ErrNumberRangeExhausted
	}
	iv.CurrentNumber++
	iv.UpdatedBy = &actor
	iv.RowVersion++
	iv.UpdatedAt = ts()
	rows[idx] = iv
	f.intervals[objectID] = rows
	return repository.NextNumberResult{Object: obj, Interval: iv, Formatted: fakeFormat(obj, iv.CurrentNumber)}, nil
}

type testEnv struct {
	store *fakeStore
	h     http.Handler
	org   string
	user  string
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	e := &testEnv{store: newFakeStore(), org: uuid.NewString(), user: uuid.NewString()}
	mux := http.NewServeMux()
	NewServer(e.store).Register(mux)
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

func TestDefinitionCRUDAndValidation(t *testing.T) {
	e := newTestEnv(t)
	body := map[string]any{
		"code": "MRP-NIGHTLY", "name": "MRP Nightly", "jobType": "MRP",
		"parametersSchema": map[string]any{"type": "object"},
		"schedule":         map[string]any{"cronExpression": "0 2 * * *", "timeZone": "Asia/Jakarta", "nextRunAt": "2026-12-26T02:00:00Z"},
	}
	if r := e.request(http.MethodPost, "/job-definitions", body, "job:read", nil); r.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without job:write, got %d: %s", r.Code, r.Body.String())
	}
	key := uuid.NewString()
	r := e.request(http.MethodPost, "/job-definitions", body, "job:write", map[string]string{"Idempotency-Key": key})
	if r.Code != http.StatusCreated || r.Header().Get("ETag") != `"1"` {
		t.Fatalf("create definition = %d etag=%s body=%s", r.Code, r.Header().Get("ETag"), r.Body.String())
	}
	created := decode(t, r)
	sched, ok := created["schedule"].(map[string]any)
	if !ok || sched["cronExpression"] != "0 2 * * *" || sched["timeZone"] != "Asia/Jakarta" || sched["nextRunAt"] == nil {
		t.Fatalf("unexpected schedule: %v", created["schedule"])
	}
	defID := created["id"].(string)

	// Idempotent replay must not create a second definition; payload mismatch conflicts.
	r2 := e.request(http.MethodPost, "/job-definitions", body, "job:write", map[string]string{"Idempotency-Key": key})
	if r2.Code != http.StatusCreated || e.store.defCreates != 1 {
		t.Fatalf("replay = %d creates=%d body=%s", r2.Code, e.store.defCreates, r2.Body.String())
	}
	r3 := e.request(http.MethodPost, "/job-definitions", map[string]any{"code": "OTHER", "name": "X", "jobType": "MRP"}, "job:write", map[string]string{"Idempotency-Key": key})
	if r3.Code != http.StatusConflict || errCode(decode(t, r3)) != "IDEMPOTENCY_KEY_REUSED" {
		t.Fatalf("hash mismatch = %d %s", r3.Code, r3.Body.String())
	}
	// Duplicate code maps to 409.
	r4 := e.request(http.MethodPost, "/job-definitions", body, "job:write", nil)
	if r4.Code != http.StatusConflict || errCode(decode(t, r4)) != "DUPLICATE_RESOURCE" {
		t.Fatalf("duplicate = %d %s", r4.Code, r4.Body.String())
	}
	// Validation failures.
	for _, bad := range []map[string]any{
		{"name": "No code", "jobType": "MRP"},
		{"code": "X", "jobType": "MRP"},
		{"code": "X", "name": "No type"},
		{"code": "X", "name": "Y", "jobType": "MRP", "schedule": map[string]any{"cronExpression": ""}},
		{"code": "X", "name": "Y", "jobType": "MRP", "schedule": map[string]any{"cronExpression": "@daily", "nextRunAt": "not-a-date"}},
	} {
		if r := e.request(http.MethodPost, "/job-definitions", bad, "job:write", nil); r.Code != http.StatusBadRequest {
			t.Fatalf("validation %v = %d %s", bad, r.Code, r.Body.String())
		}
	}

	// List + filters + get.
	r = e.request(http.MethodGet, "/job-definitions?jobType=MRP&isActive=true&page=1&size=10", nil, "job:read", nil)
	if r.Code != http.StatusOK || len(decode(t, r)["data"].([]any)) != 1 {
		t.Fatalf("list definitions = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodGet, "/job-definitions?jobType=Dunning", nil, "job:read", nil); len(decode(t, r)["data"].([]any)) != 0 {
		t.Fatalf("filter by jobType failed: %s", r.Body.String())
	}
	if r := e.request(http.MethodGet, "/job-definitions?isActive=maybe", nil, "job:read", nil); r.Code != http.StatusBadRequest {
		t.Fatalf("bad isActive filter = %d", r.Code)
	}
	if r := e.request(http.MethodGet, "/job-definitions/"+defID, nil, "job:read", nil); r.Code != http.StatusOK || r.Header().Get("ETag") != `"1"` {
		t.Fatalf("get definition = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodGet, "/job-definitions/"+uuid.NewString(), nil, "job:read", nil); r.Code != http.StatusNotFound {
		t.Fatalf("get missing definition = %d", r.Code)
	}

	// Update requires If-Match and a fresh rowVersion.
	upd := map[string]any{
		"code": "MRP-NIGHTLY", "name": "MRP Nightly Updated", "jobType": "MRP",
		"schedule": map[string]any{"cronExpression": "30 3 * * *", "timeZone": "UTC", "isActive": true},
	}
	if r := e.request(http.MethodPut, "/job-definitions/"+defID, upd, "job:write", nil); r.Code != http.StatusPreconditionRequired {
		t.Fatalf("update without If-Match = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodPut, "/job-definitions/"+defID, upd, "job:write", map[string]string{"If-Match": `"9"`}); r.Code != http.StatusConflict || errCode(decode(t, r)) != "VERSION_CONFLICT" {
		t.Fatalf("stale update = %d %s", r.Code, r.Body.String())
	}
	r = e.request(http.MethodPut, "/job-definitions/"+defID, upd, "job:write", map[string]string{"If-Match": `"1"`})
	if r.Code != http.StatusOK || r.Header().Get("ETag") != `"2"` {
		t.Fatalf("update definition = %d %s", r.Code, r.Body.String())
	}
	updated := decode(t, r)
	if updated["name"] != "MRP Nightly Updated" || updated["schedule"].(map[string]any)["cronExpression"] != "30 3 * * *" {
		t.Fatalf("unexpected updated definition: %v", updated)
	}

	// Delete.
	if r := e.request(http.MethodDelete, "/job-definitions/"+defID, nil, "job:write", nil); r.Code != http.StatusPreconditionRequired {
		t.Fatalf("delete without If-Match = %d", r.Code)
	}
	if r := e.request(http.MethodDelete, "/job-definitions/"+defID, nil, "job:write", map[string]string{"If-Match": `"1"`}); r.Code != http.StatusConflict {
		t.Fatalf("stale delete = %d", r.Code)
	}
	if r := e.request(http.MethodDelete, "/job-definitions/"+defID, nil, "job:write", map[string]string{"If-Match": `"2"`}); r.Code != http.StatusNoContent {
		t.Fatalf("delete definition = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodDelete, "/job-definitions/"+defID, nil, "job:write", map[string]string{"If-Match": `"2"`}); r.Code != http.StatusConflict {
		t.Fatalf("delete missing definition = %d", r.Code)
	}
	if r := e.request(http.MethodGet, "/job-definitions/"+defID, nil, "job:read", nil); r.Code != http.StatusNotFound {
		t.Fatalf("get deleted definition = %d", r.Code)
	}
}

func TestRunLifecycleAndEvents(t *testing.T) {
	e := newTestEnv(t)
	defResp := e.request(http.MethodPost, "/job-definitions", map[string]any{
		"code": "CKMLCP", "name": "Actual Costing", "jobType": "MRP",
	}, "job:write", nil)
	if defResp.Code != http.StatusCreated {
		t.Fatalf("create definition = %d %s", defResp.Code, defResp.Body.String())
	}
	defID := decode(t, defResp)["id"].(string)

	// Validation + missing/inactive definition.
	if r := e.request(http.MethodPost, "/job-runs", map[string]any{"jobDefinitionId": "bad"}, "job:write", nil); r.Code != http.StatusBadRequest {
		t.Fatalf("bad def id = %d", r.Code)
	}
	if r := e.request(http.MethodPost, "/job-runs", map[string]any{"jobDefinitionId": uuid.NewString()}, "job:write", nil); r.Code != http.StatusNotFound {
		t.Fatalf("missing def = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodPost, "/job-runs", map[string]any{"jobDefinitionId": defID, "triggerMode": "Weird"}, "job:write", nil); r.Code != http.StatusBadRequest {
		t.Fatalf("bad triggerMode = %d", r.Code)
	}
	inactiveDef := e.request(http.MethodPost, "/job-definitions", map[string]any{
		"code": "OFF", "name": "Inactive", "jobType": "Generic", "isActive": false,
	}, "job:write", nil)
	if r := e.request(http.MethodPost, "/job-runs", map[string]any{"jobDefinitionId": decode(t, inactiveDef)["id"].(string)}, "job:write", nil); r.Code != http.StatusConflict || errCode(decode(t, r)) != "INVALID_STATE" {
		t.Fatalf("inactive def run = %d %s", r.Code, r.Body.String())
	}

	// Create scheduled run.
	r := e.request(http.MethodPost, "/job-runs", map[string]any{
		"jobDefinitionId": defID, "runNo": "RUN-2026-001", "parameters": map[string]any{"fiscalYear": 2026},
	}, "job:write", nil)
	if r.Code != http.StatusCreated || r.Header().Get("ETag") != `"1"` {
		t.Fatalf("create run = %d %s", r.Code, r.Body.String())
	}
	run := decode(t, r)
	runID := run["id"].(string)
	if run["status"] != "Scheduled" || run["triggerMode"] != "Manual" || run["parameters"].(map[string]any)["fiscalYear"].(float64) != 2026 {
		t.Fatalf("unexpected run: %v", run)
	}
	if r := e.request(http.MethodPost, "/job-runs", map[string]any{"jobDefinitionId": defID, "runNo": "RUN-2026-001"}, "job:write", nil); r.Code != http.StatusConflict || errCode(decode(t, r)) != "DUPLICATE_RESOURCE" {
		t.Fatalf("duplicate runNo = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodGet, "/job-runs?status=scheduled&jobDefinitionId="+defID, nil, "job:read", nil); r.Code != http.StatusOK || len(decode(t, r)["data"].([]any)) != 1 {
		t.Fatalf("list runs = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodGet, "/job-runs/"+runID, nil, "job:read", nil); r.Code != http.StatusOK || r.Header().Get("ETag") != `"1"` {
		t.Fatalf("get run = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodGet, "/job-runs/"+uuid.NewString(), nil, "job:read", nil); r.Code != http.StatusNotFound {
		t.Fatalf("get missing run = %d", r.Code)
	}

	// Trigger: If-Match + idempotent replay + outbox event.
	if r := e.request(http.MethodPost, "/job-runs/"+runID+"/trigger", nil, "job:write", nil); r.Code != http.StatusPreconditionRequired {
		t.Fatalf("trigger without If-Match = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodPost, "/job-runs/"+runID+"/trigger", nil, "job:write", map[string]string{"If-Match": `"0"`}); r.Code != http.StatusConflict || errCode(decode(t, r)) != "VERSION_CONFLICT" {
		t.Fatalf("trigger stale = %d %s", r.Code, r.Body.String())
	}
	key := uuid.NewString()
	hdr := map[string]string{"If-Match": `"1"`, "Idempotency-Key": key}
	first := e.request(http.MethodPost, "/job-runs/"+runID+"/trigger", nil, "job:write", hdr)
	if first.Code != http.StatusOK || first.Header().Get("ETag") != `"2"` {
		t.Fatalf("trigger run = %d etag=%s %s", first.Code, first.Header().Get("ETag"), first.Body.String())
	}
	triggered := decode(t, first)
	if triggered["status"] != "Running" || triggered["startedAt"] == nil {
		t.Fatalf("unexpected triggered run: %v", triggered)
	}
	if len(e.store.outbox) != 1 || e.store.outbox[0].EventType != repository.EventRunTriggered {
		t.Fatalf("expected job.run.triggered outbox event, got %+v", e.store.outbox)
	}
	replay := e.request(http.MethodPost, "/job-runs/"+runID+"/trigger", nil, "job:write", hdr)
	if replay.Code != first.Code || replay.Body.String() != first.Body.String() || len(e.store.outbox) != 1 {
		t.Fatalf("trigger replay mismatch: %d %s outbox=%d", replay.Code, replay.Body.String(), len(e.store.outbox))
	}
	if r := e.request(http.MethodPost, "/job-runs/"+runID+"/trigger", nil, "job:write", map[string]string{"If-Match": `"2"`}); r.Code != http.StatusConflict || errCode(decode(t, r)) != "INVALID_STATE" {
		t.Fatalf("trigger running = %d %s", r.Code, r.Body.String())
	}

	// Logs.
	if r := e.request(http.MethodGet, "/job-runs/"+runID+"/logs", nil, "job:read", nil); r.Code != http.StatusOK || len(decode(t, r)["data"].([]any)) != 1 {
		t.Fatalf("run logs = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodGet, "/job-runs/"+uuid.NewString()+"/logs", nil, "job:read", nil); r.Code != http.StatusNotFound {
		t.Fatalf("missing run logs = %d", r.Code)
	}

	// Complete with summary and event.
	if r := e.request(http.MethodPost, "/job-runs/"+runID+"/complete", map[string]any{"resultSummary": map[string]any{"processed": 5}}, "job:write", map[string]string{"If-Match": `"1"`}); r.Code != http.StatusConflict || errCode(decode(t, r)) != "VERSION_CONFLICT" {
		t.Fatalf("complete stale = %d %s", r.Code, r.Body.String())
	}
	done := e.request(http.MethodPost, "/job-runs/"+runID+"/complete", map[string]any{"resultSummary": map[string]any{"processed": 5}}, "job:write", map[string]string{"If-Match": `"2"`})
	if done.Code != http.StatusOK || done.Header().Get("ETag") != `"3"` {
		t.Fatalf("complete run = %d etag=%s %s", done.Code, done.Header().Get("ETag"), done.Body.String())
	}
	completed := decode(t, done)
	if completed["status"] != "Completed" || completed["resultSummary"].(map[string]any)["processed"].(float64) != 5 || completed["finishedAt"] == nil {
		t.Fatalf("unexpected completed run: %v", completed)
	}
	if e.store.outbox[len(e.store.outbox)-1].EventType != repository.EventRunCompleted {
		t.Fatalf("expected job.run.completed event, got %+v", e.store.outbox)
	}
	if r := e.request(http.MethodPost, "/job-runs/"+runID+"/complete", map[string]any{}, "job:write", map[string]string{"If-Match": `"3"`}); r.Code != http.StatusConflict || errCode(decode(t, r)) != "INVALID_STATE" {
		t.Fatalf("complete completed run = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodPost, "/job-runs/"+runID+"/cancel", map[string]any{}, "job:write", map[string]string{"If-Match": `"3"`}); r.Code != http.StatusConflict || errCode(decode(t, r)) != "INVALID_STATE" {
		t.Fatalf("cancel completed run = %d %s", r.Code, r.Body.String())
	}

	// Fail path: running run requires errorMessage and emits job.run.failed.
	r = e.request(http.MethodPost, "/job-runs", map[string]any{"jobDefinitionId": defID, "runNo": "RUN-2026-002"}, "job:write", nil)
	if r.Code != http.StatusCreated {
		t.Fatalf("create run 2 = %d %s", r.Code, r.Body.String())
	}
	run2 := decode(t, r)["id"].(string)
	if r := e.request(http.MethodPost, "/job-runs/"+run2+"/trigger", nil, "job:write", map[string]string{"If-Match": `"1"`}); r.Code != http.StatusOK {
		t.Fatalf("trigger run 2 = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodPost, "/job-runs/"+run2+"/fail", map[string]any{"errorMessage": "  "}, "job:write", map[string]string{"If-Match": `"2"`}); r.Code != http.StatusBadRequest {
		t.Fatalf("fail without message = %d %s", r.Code, r.Body.String())
	}
	failed := e.request(http.MethodPost, "/job-runs/"+run2+"/fail", map[string]any{"errorMessage": "costing engine timeout"}, "job:write", map[string]string{"If-Match": `"2"`})
	if failed.Code != http.StatusOK || failed.Header().Get("ETag") != `"3"` {
		t.Fatalf("fail run = %d %s", failed.Code, failed.Body.String())
	}
	failedBody := decode(t, failed)
	if failedBody["status"] != "Failed" || failedBody["errorMessage"] != "costing engine timeout" {
		t.Fatalf("unexpected failed run: %v", failedBody)
	}
	if e.store.outbox[len(e.store.outbox)-1].EventType != repository.EventRunFailed {
		t.Fatalf("expected job.run.failed event, got %+v", e.store.outbox)
	}
	if r := e.request(http.MethodGet, "/job-runs/"+run2+"/logs", nil, "job:read", nil); r.Code != http.StatusOK || len(decode(t, r)["data"].([]any)) != 2 {
		t.Fatalf("failed run logs = %d %s", r.Code, r.Body.String())
	}

	// Cancel path: scheduled run can be cancelled with reason and emits failed event.
	r = e.request(http.MethodPost, "/job-runs", map[string]any{"jobDefinitionId": defID, "runNo": "RUN-2026-003"}, "job:write", nil)
	if r.Code != http.StatusCreated {
		t.Fatalf("create run 3 = %d %s", r.Code, r.Body.String())
	}
	run3 := decode(t, r)["id"].(string)
	cancelled := e.request(http.MethodPost, "/job-runs/"+run3+"/cancel", map[string]any{"reason": "superseded"}, "job:write", map[string]string{"If-Match": `"1"`})
	if cancelled.Code != http.StatusOK || cancelled.Header().Get("ETag") != `"2"` {
		t.Fatalf("cancel run = %d %s", cancelled.Code, cancelled.Body.String())
	}
	if cbody := decode(t, cancelled); cbody["status"] != "Cancelled" || cbody["errorMessage"] != "superseded" {
		t.Fatalf("unexpected cancelled run: %v", cbody)
	}
	if e.store.outbox[len(e.store.outbox)-1].EventType != repository.EventRunFailed {
		t.Fatalf("expected cancel outbox event, got %+v", e.store.outbox)
	}
}

func TestNumberRangeLifecycleAndAllocation(t *testing.T) {
	e := newTestEnv(t)
	body := map[string]any{
		"objectCode": "INVOICE", "name": "Sales Invoice Number", "prefix": "INV-", "padding": 5,
		"intervals": []map[string]any{
			{"companyCode": "1000", "fiscalYear": 2026, "numberFrom": 1, "numberTo": 3},
			{"companyCode": "", "fiscalYear": 0, "numberFrom": 10, "numberTo": 10},
		},
	}
	if r := e.request(http.MethodPost, "/number-ranges", body, "job:write", nil); r.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without numberrange:write, got %d", r.Code)
	}
	key := uuid.NewString()
	r := e.request(http.MethodPost, "/number-ranges", body, "numberrange:write", map[string]string{"Idempotency-Key": key})
	if r.Code != http.StatusCreated || r.Header().Get("ETag") != `"1"` {
		t.Fatalf("create number range = %d etag=%s %s", r.Code, r.Header().Get("ETag"), r.Body.String())
	}
	created := decode(t, r)
	rangeID := created["id"].(string)
	intervals := created["intervals"].([]any)
	if len(intervals) != 2 || intervals[0].(map[string]any)["currentNumber"].(float64) != 0 || intervals[1].(map[string]any)["currentNumber"].(float64) != 9 {
		t.Fatalf("unexpected intervals: %v", intervals)
	}
	replay := e.request(http.MethodPost, "/number-ranges", body, "numberrange:write", map[string]string{"Idempotency-Key": key})
	if replay.Code != http.StatusCreated || e.store.rangeCreate != 1 {
		t.Fatalf("create replay = %d creates=%d", replay.Code, e.store.rangeCreate)
	}
	if r := e.request(http.MethodPost, "/number-ranges", body, "numberrange:write", nil); r.Code != http.StatusConflict || errCode(decode(t, r)) != "DUPLICATE_RESOURCE" {
		t.Fatalf("duplicate range = %d %s", r.Code, r.Body.String())
	}
	for _, bad := range []map[string]any{
		{"objectCode": "A", "name": "No intervals"},
		{"objectCode": "A", "name": "Zero from", "intervals": []map[string]any{{"numberFrom": 0, "numberTo": 3}}},
		{"objectCode": "A", "name": "Bad bounds", "intervals": []map[string]any{{"numberFrom": 5, "numberTo": 3}}},
		{"objectCode": "A", "name": "Dup interval", "intervals": []map[string]any{{"numberFrom": 1, "numberTo": 2}, {"numberFrom": 3, "numberTo": 4}}},
		{"objectCode": "A", "name": "Bad padding", "padding": 21, "intervals": []map[string]any{{"numberFrom": 1, "numberTo": 2}}},
		{"objectCode": "A", "name": "Long prefix", "prefix": "1234567890123456789012345678901", "intervals": []map[string]any{{"numberFrom": 1, "numberTo": 2}}},
	} {
		if r := e.request(http.MethodPost, "/number-ranges", bad, "numberrange:write", nil); r.Code != http.StatusBadRequest {
			t.Fatalf("validation %v = %d %s", bad, r.Code, r.Body.String())
		}
	}
	if r := e.request(http.MethodGet, "/number-ranges", nil, "numberrange:read", nil); r.Code != http.StatusOK || len(decode(t, r)["data"].([]any)) != 1 {
		t.Fatalf("list number ranges = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodGet, "/number-ranges/"+rangeID, nil, "numberrange:read", nil); r.Code != http.StatusOK || r.Header().Get("ETag") != `"1"` {
		t.Fatalf("get number range = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodGet, "/number-ranges/"+uuid.NewString(), nil, "numberrange:read", nil); r.Code != http.StatusNotFound {
		t.Fatalf("get missing number range = %d", r.Code)
	}

	// Allocate numbers with If-Match, idempotent replay, exhaustion.
	nextPath := "/number-ranges/" + rangeID + "/next"
	if r := e.request(http.MethodPost, nextPath, map[string]any{"companyCode": "1000", "fiscalYear": 2026}, "numberrange:write", nil); r.Code != http.StatusPreconditionRequired {
		t.Fatalf("next without If-Match = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodPost, nextPath, map[string]any{"companyCode": "1000", "fiscalYear": 2026}, "numberrange:write", map[string]string{"If-Match": `"0"`}); r.Code != http.StatusConflict || errCode(decode(t, r)) != "VERSION_CONFLICT" {
		t.Fatalf("next stale object version = %d %s", r.Code, r.Body.String())
	}
	allocKey := uuid.NewString()
	allocHdr := map[string]string{"If-Match": `"1"`, "Idempotency-Key": allocKey}
	n1 := e.request(http.MethodPost, nextPath, map[string]any{"companyCode": "1000", "fiscalYear": 2026}, "numberrange:write", allocHdr)
	if n1.Code != http.StatusOK {
		t.Fatalf("next #1 = %d %s", n1.Code, n1.Body.String())
	}
	n1Body := decode(t, n1)
	if n1Body["number"].(float64) != 1 || n1Body["formattedNumber"] != "INV-00001" || n1Body["intervalRowVersion"].(float64) != 2 {
		t.Fatalf("unexpected next #1: %v", n1Body)
	}
	n1Replay := e.request(http.MethodPost, nextPath, map[string]any{"companyCode": "1000", "fiscalYear": 2026}, "numberrange:write", allocHdr)
	if n1Replay.Code != n1.Code || n1Replay.Body.String() != n1.Body.String() {
		t.Fatalf("next replay mismatch: %d %s", n1Replay.Code, n1Replay.Body.String())
	}
	_, iv, _ := e.store.GetNumberRange(context.Background(), nil, uuid.MustParse(rangeID))
	if iv[0].CurrentNumber != 1 {
		t.Fatalf("replay allocated a number: current=%d", iv[0].CurrentNumber)
	}
	n2 := e.request(http.MethodPost, nextPath, map[string]any{"companyCode": "1000", "fiscalYear": 2026}, "numberrange:write", map[string]string{"If-Match": `"1"`})
	if n2.Code != http.StatusOK || decode(t, n2)["number"].(float64) != 2 {
		t.Fatalf("next #2 = %d %s", n2.Code, n2.Body.String())
	}
	n3 := e.request(http.MethodPost, nextPath, map[string]any{"companyCode": "1000", "fiscalYear": 2026}, "numberrange:write", map[string]string{"If-Match": `"1"`})
	if n3.Code != http.StatusOK || decode(t, n3)["formattedNumber"] != "INV-00003" {
		t.Fatalf("next #3 = %d %s", n3.Code, n3.Body.String())
	}
	n4 := e.request(http.MethodPost, nextPath, map[string]any{"companyCode": "1000", "fiscalYear": 2026}, "numberrange:write", map[string]string{"If-Match": `"1"`})
	if n4.Code != http.StatusConflict || errCode(decode(t, n4)) != "NUMBER_RANGE_EXHAUSTED" {
		t.Fatalf("next #4 exhausted = %d %s", n4.Code, n4.Body.String())
	}
	if r := e.request(http.MethodPost, nextPath, map[string]any{"companyCode": "9999", "fiscalYear": 2026}, "numberrange:write", map[string]string{"If-Match": `"1"`}); r.Code != http.StatusNotFound {
		t.Fatalf("next missing interval = %d %s", r.Code, r.Body.String())
	}

	// Deactivate object via PUT, then allocation is rejected.
	upd := map[string]any{
		"objectCode": "INVOICE", "name": "Sales Invoice Number", "prefix": "INV-", "padding": 5, "isActive": false,
	}
	if r := e.request(http.MethodPut, "/number-ranges/"+rangeID, upd, "numberrange:write", nil); r.Code != http.StatusPreconditionRequired {
		t.Fatalf("update range without If-Match = %d", r.Code)
	}
	if r := e.request(http.MethodPut, "/number-ranges/"+rangeID, upd, "numberrange:write", map[string]string{"If-Match": `"9"`}); r.Code != http.StatusConflict || errCode(decode(t, r)) != "VERSION_CONFLICT" {
		t.Fatalf("stale update range = %d %s", r.Code, r.Body.String())
	}
	r = e.request(http.MethodPut, "/number-ranges/"+rangeID, upd, "numberrange:write", map[string]string{"If-Match": `"1"`})
	if r.Code != http.StatusOK || r.Header().Get("ETag") != `"2"` || decode(t, r)["isActive"] != false {
		t.Fatalf("update range = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodPost, nextPath, map[string]any{"fiscalYear": 0}, "numberrange:write", map[string]string{"If-Match": `"2"`}); r.Code != http.StatusConflict || errCode(decode(t, r)) != "INVALID_STATE" {
		t.Fatalf("next inactive object = %d %s", r.Code, r.Body.String())
	}

	// Reactivate and allocate the single-number interval; next call exhausts.
	upd["isActive"] = true
	r = e.request(http.MethodPut, "/number-ranges/"+rangeID, upd, "numberrange:write", map[string]string{"If-Match": `"2"`})
	if r.Code != http.StatusOK || r.Header().Get("ETag") != `"3"` {
		t.Fatalf("reactivate range = %d %s", r.Code, r.Body.String())
	}
	single := e.request(http.MethodPost, nextPath, map[string]any{"fiscalYear": 0}, "numberrange:write", map[string]string{"If-Match": `"3"`})
	if single.Code != http.StatusOK || decode(t, single)["number"].(float64) != 10 || decode(t, single)["formattedNumber"] != "INV-00010" {
		t.Fatalf("next single = %d %s", single.Code, single.Body.String())
	}
	if r := e.request(http.MethodPost, nextPath, map[string]any{"fiscalYear": 0}, "numberrange:write", map[string]string{"If-Match": `"3"`}); r.Code != http.StatusConflict || errCode(decode(t, r)) != "NUMBER_RANGE_EXHAUSTED" {
		t.Fatalf("next single exhausted = %d %s", r.Code, r.Body.String())
	}

	// Delete.
	if r := e.request(http.MethodDelete, "/number-ranges/"+rangeID, nil, "numberrange:write", map[string]string{"If-Match": `"2"`}); r.Code != http.StatusConflict {
		t.Fatalf("stale delete range = %d", r.Code)
	}
	if r := e.request(http.MethodDelete, "/number-ranges/"+rangeID, nil, "numberrange:write", map[string]string{"If-Match": `"3"`}); r.Code != http.StatusNoContent {
		t.Fatalf("delete range = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodDelete, "/number-ranges/"+rangeID, nil, "numberrange:write", map[string]string{"If-Match": `"3"`}); r.Code != http.StatusConflict {
		t.Fatalf("delete deleted range = %d", r.Code)
	}
}
