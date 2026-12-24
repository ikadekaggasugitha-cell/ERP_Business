package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/migration-cockpit-service/internal/migdb"
	"github.com/sinergiinvestasiproperti/erp/services/migration-cockpit-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

func ts() pgtype.Timestamptz { return pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true} }

type fakeStore struct {
	mu             sync.Mutex
	projects       map[uuid.UUID]migdb.MigMigrationProject
	mappings       map[uuid.UUID]migdb.MigMigrationObjectMapping
	batches        map[uuid.UUID]migdb.MigStagingBatch
	rows           map[uuid.UUID][]migdb.MigStagingRow
	errors         map[uuid.UUID][]migdb.MigStagingError
	outbox         []migdb.InsertOutboxParams
	projectCreates int
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		projects: map[uuid.UUID]migdb.MigMigrationProject{},
		mappings: map[uuid.UUID]migdb.MigMigrationObjectMapping{},
		batches:  map[uuid.UUID]migdb.MigStagingBatch{},
		rows:     map[uuid.UUID][]migdb.MigStagingRow{},
		errors:   map[uuid.UUID][]migdb.MigStagingError{},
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

func cloneBytes(b []byte) []byte { return append([]byte(nil), b...) }

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

// ---- projects ---------------------------------------------------------------

func (f *fakeStore) CreateProject(_ context.Context, _ []uuid.UUID, arg migdb.CreateProjectParams) (migdb.MigMigrationProject, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.projectCreates++
	for _, p := range f.projects {
		if p.OrganizationID == arg.OrganizationID && p.Code == arg.Code {
			return migdb.MigMigrationProject{}, httpx.Conflict("DUPLICATE_RESOURCE", "kode migration project sudah digunakan")
		}
	}
	row := migdb.MigMigrationProject{
		ID: uuid.New(), OrganizationID: arg.OrganizationID, Code: arg.Code, Name: arg.Name,
		Description: arg.Description, SourceType: arg.SourceType, Status: arg.Status,
		Metadata: cloneBytes(arg.Metadata), CreatedAt: ts(), CreatedBy: arg.CreatedBy, UpdatedAt: ts(), RowVersion: 1,
	}
	f.projects[row.ID] = row
	return row, nil
}

func (f *fakeStore) GetProject(_ context.Context, _ []uuid.UUID, id uuid.UUID) (migdb.MigMigrationProject, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row, ok := f.projects[id]
	if !ok {
		return migdb.MigMigrationProject{}, pgx.ErrNoRows
	}
	return row, nil
}

func (f *fakeStore) ListProjects(_ context.Context, _ []uuid.UUID, arg migdb.ListProjectsParams) ([]migdb.MigMigrationProject, int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var all []migdb.MigMigrationProject
	for _, p := range f.projects {
		if arg.Status != nil && p.Status != *arg.Status {
			continue
		}
		all = append(all, p)
	}
	return paginate(all, arg.Limit, arg.Offset), int64(len(all)), nil
}

func (f *fakeStore) UpdateProject(_ context.Context, _ []uuid.UUID, arg migdb.UpdateProjectParams) (migdb.MigMigrationProject, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row, ok := f.projects[arg.ID]
	if !ok || row.RowVersion != arg.RowVersion {
		return migdb.MigMigrationProject{}, pgx.ErrNoRows
	}
	for _, p := range f.projects {
		if p.ID != arg.ID && p.OrganizationID == row.OrganizationID && p.Code == arg.Code {
			return migdb.MigMigrationProject{}, httpx.Conflict("DUPLICATE_RESOURCE", "kode migration project sudah digunakan")
		}
	}
	row.Code, row.Name, row.Description = arg.Code, arg.Name, arg.Description
	row.SourceType, row.Status, row.Metadata = arg.SourceType, arg.Status, cloneBytes(arg.Metadata)
	row.UpdatedBy = arg.UpdatedBy
	row.RowVersion++
	f.projects[row.ID] = row
	return row, nil
}

func (f *fakeStore) DeleteProject(_ context.Context, _ []uuid.UUID, id uuid.UUID, rowVersion int32, _ uuid.UUID) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row, ok := f.projects[id]
	if !ok || row.RowVersion != rowVersion {
		return 0, nil
	}
	delete(f.projects, id)
	return 1, nil
}

// ---- mappings ---------------------------------------------------------------

func (f *fakeStore) CreateMapping(_ context.Context, _ []uuid.UUID, arg migdb.CreateMappingParams) (migdb.MigMigrationObjectMapping, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.projects[arg.ProjectID]; !ok {
		return migdb.MigMigrationObjectMapping{}, repository.ErrProjectNotFound
	}
	for _, m := range f.mappings {
		if m.OrganizationID == arg.OrganizationID && m.ProjectID == arg.ProjectID && m.ObjectType == arg.ObjectType {
			return migdb.MigMigrationObjectMapping{}, httpx.Conflict("DUPLICATE_RESOURCE", "objectType sudah dipetakan pada project ini")
		}
	}
	row := migdb.MigMigrationObjectMapping{
		ID: uuid.New(), OrganizationID: arg.OrganizationID, ProjectID: arg.ProjectID,
		ObjectType: arg.ObjectType, SourceObject: arg.SourceObject, TargetObject: arg.TargetObject,
		MappingConfig: cloneBytes(arg.MappingConfig), IsActive: arg.IsActive,
		CreatedAt: ts(), CreatedBy: arg.CreatedBy, UpdatedAt: ts(), RowVersion: 1,
	}
	f.mappings[row.ID] = row
	return row, nil
}

func (f *fakeStore) GetMapping(_ context.Context, _ []uuid.UUID, id uuid.UUID) (migdb.MigMigrationObjectMapping, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row, ok := f.mappings[id]
	if !ok {
		return migdb.MigMigrationObjectMapping{}, pgx.ErrNoRows
	}
	return row, nil
}

func (f *fakeStore) ListMappings(_ context.Context, _ []uuid.UUID, arg migdb.ListMappingsParams) ([]migdb.MigMigrationObjectMapping, int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var all []migdb.MigMigrationObjectMapping
	for _, m := range f.mappings {
		if arg.ProjectID != nil && m.ProjectID != *arg.ProjectID {
			continue
		}
		if arg.ObjectType != nil && m.ObjectType != *arg.ObjectType {
			continue
		}
		all = append(all, m)
	}
	return paginate(all, arg.Limit, arg.Offset), int64(len(all)), nil
}

func (f *fakeStore) UpdateMapping(_ context.Context, _ []uuid.UUID, arg migdb.UpdateMappingParams) (migdb.MigMigrationObjectMapping, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row, ok := f.mappings[arg.ID]
	if !ok || row.RowVersion != arg.RowVersion {
		return migdb.MigMigrationObjectMapping{}, pgx.ErrNoRows
	}
	for _, m := range f.mappings {
		if m.ID != arg.ID && m.OrganizationID == row.OrganizationID && m.ProjectID == row.ProjectID && m.ObjectType == arg.ObjectType {
			return migdb.MigMigrationObjectMapping{}, httpx.Conflict("DUPLICATE_RESOURCE", "objectType sudah dipetakan pada project ini")
		}
	}
	row.ObjectType, row.SourceObject, row.TargetObject = arg.ObjectType, arg.SourceObject, arg.TargetObject
	row.MappingConfig, row.IsActive, row.UpdatedBy = cloneBytes(arg.MappingConfig), arg.IsActive, arg.UpdatedBy
	row.RowVersion++
	f.mappings[row.ID] = row
	return row, nil
}

func (f *fakeStore) DeleteMapping(_ context.Context, _ []uuid.UUID, id uuid.UUID, rowVersion int32, _ uuid.UUID) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row, ok := f.mappings[id]
	if !ok || row.RowVersion != rowVersion {
		return 0, nil
	}
	delete(f.mappings, id)
	return 1, nil
}

// ---- batches ----------------------------------------------------------------

func (f *fakeStore) CreateBatch(_ context.Context, _ []uuid.UUID, arg migdb.CreateBatchParams) (migdb.MigStagingBatch, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.projects[arg.ProjectID]; !ok {
		return migdb.MigStagingBatch{}, repository.ErrProjectNotFound
	}
	mapping, ok := f.mappings[arg.MappingID]
	if !ok {
		return migdb.MigStagingBatch{}, repository.ErrMappingNotFound
	}
	if mapping.ProjectID != arg.ProjectID {
		return migdb.MigStagingBatch{}, repository.ErrMappingProjectMismatch
	}
	if !mapping.IsActive {
		return migdb.MigStagingBatch{}, repository.ErrMappingInactive
	}
	for _, b := range f.batches {
		if b.OrganizationID == arg.OrganizationID && b.BatchNo == arg.BatchNo {
			return migdb.MigStagingBatch{}, httpx.Conflict("DUPLICATE_RESOURCE", "batchNo sudah digunakan")
		}
	}
	row := migdb.MigStagingBatch{
		ID: uuid.New(), OrganizationID: arg.OrganizationID, ProjectID: arg.ProjectID, MappingID: arg.MappingID,
		BatchNo: arg.BatchNo, Status: arg.Status, SourceFormat: arg.SourceFormat,
		Summary: []byte(`{}`), UploadedAt: ts(), CreatedAt: ts(), CreatedBy: arg.CreatedBy, UpdatedAt: ts(), RowVersion: 1,
	}
	f.batches[row.ID] = row
	return row, nil
}

func (f *fakeStore) GetBatch(_ context.Context, _ []uuid.UUID, id uuid.UUID) (migdb.MigStagingBatch, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row, ok := f.batches[id]
	if !ok {
		return migdb.MigStagingBatch{}, pgx.ErrNoRows
	}
	return row, nil
}

func (f *fakeStore) ListBatches(_ context.Context, _ []uuid.UUID, arg migdb.ListBatchesParams) ([]migdb.MigStagingBatch, int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var all []migdb.MigStagingBatch
	for _, b := range f.batches {
		if arg.ProjectID != nil && b.ProjectID != *arg.ProjectID {
			continue
		}
		if arg.Status != nil && b.Status != *arg.Status {
			continue
		}
		all = append(all, b)
	}
	return paginate(all, arg.Limit, arg.Offset), int64(len(all)), nil
}

func (f *fakeStore) UploadRows(_ context.Context, _ []uuid.UUID, batchID uuid.UUID, rowVersion int32, sourceFormat string, actor uuid.UUID, rows []repository.RowUpload) (migdb.MigStagingBatch, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	batch, ok := f.batches[batchID]
	if !ok {
		return migdb.MigStagingBatch{}, pgx.ErrNoRows
	}
	if batch.RowVersion != rowVersion {
		return migdb.MigStagingBatch{}, repository.ErrVersionConflict
	}
	if batch.Status == "Executed" {
		return migdb.MigStagingBatch{}, repository.ErrBatchLocked
	}
	seen := map[int32]bool{}
	stored := make([]migdb.MigStagingRow, 0, len(rows))
	for _, row := range rows {
		if seen[row.RowNo] {
			return migdb.MigStagingBatch{}, repository.ErrDuplicateRowNo
		}
		seen[row.RowNo] = true
		stored = append(stored, migdb.MigStagingRow{
			ID: uuid.New(), OrganizationID: batch.OrganizationID, BatchID: batch.ID,
			RowNo: row.RowNo, RawData: cloneBytes(row.Data), NormalizedData: []byte(`{}`),
			Status: "Pending", CreatedAt: ts(), CreatedBy: actor,
		})
	}
	f.rows[batchID] = stored
	delete(f.errors, batchID)
	batch.SourceFormat = sourceFormat
	batch.RowCount = int32(len(rows))
	batch.ValidCount, batch.ErrorCount, batch.WarningCount = 0, 0, 0
	batch.Status = "Uploaded"
	batch.Summary = []byte(`{}`)
	batch.UploadedAt = ts()
	batch.ValidatedAt = pgtype.Timestamptz{}
	batch.SimulatedAt = pgtype.Timestamptz{}
	batch.RowVersion++
	f.batches[batchID] = batch
	return batch, nil
}

func (f *fakeStore) ValidateBatch(_ context.Context, _ []uuid.UUID, batchID uuid.UUID, rowVersion int32, actor, _ uuid.UUID) (migdb.MigStagingBatch, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	batch, ok := f.batches[batchID]
	if !ok {
		return migdb.MigStagingBatch{}, pgx.ErrNoRows
	}
	if batch.RowVersion != rowVersion {
		return migdb.MigStagingBatch{}, repository.ErrVersionConflict
	}
	if batch.Status == "Executed" {
		return migdb.MigStagingBatch{}, repository.ErrBatchLocked
	}
	mapping, ok := f.mappings[batch.MappingID]
	if !ok {
		return migdb.MigStagingBatch{}, repository.ErrMappingNotFound
	}
	if !mapping.IsActive {
		return migdb.MigStagingBatch{}, repository.ErrMappingInactive
	}
	rows := f.rows[batchID]
	if len(rows) == 0 {
		return migdb.MigStagingBatch{}, repository.ErrNoStagingRows
	}
	cfg, err := repository.ParseMappingConfig(mapping.MappingConfig)
	if err != nil {
		return migdb.MigStagingBatch{}, err
	}
	results := repository.ValidateRows(cfg, rows)
	var validRows, errorCount, warningCount int32
	errs := make([]migdb.MigStagingError, 0)
	for i, rv := range results {
		rows[i].Status = rv.Status
		rows[i].NormalizedData = rv.NormalizedData
		rows[i].ErrorCount = rv.ErrorCount
		if rv.Status == "Valid" {
			validRows++
		}
		errorCount += rv.ErrorCount
		for _, issue := range rv.Issues {
			if issue.Severity == "Warning" {
				warningCount++
			}
			errs = append(errs, migdb.MigStagingError{
				ID: uuid.New(), OrganizationID: batch.OrganizationID, BatchID: batch.ID, RowID: rv.RowID,
				RowNo: rv.RowNo, Field: issue.Field, Code: issue.Code, Message: issue.Message,
				Severity: issue.Severity, CreatedAt: ts(), CreatedBy: actor,
			})
		}
	}
	f.rows[batchID] = rows
	f.errors[batchID] = errs
	batch.ValidCount, batch.ErrorCount, batch.WarningCount = validRows, errorCount, warningCount
	batch.Status = "Validated"
	batch.Summary = mustJSON(map[string]any{
		"totalRows": len(rows), "validRows": validRows, "invalidRows": int32(len(rows)) - validRows,
		"errorCount": errorCount, "warningCount": warningCount,
		"objectType": mapping.ObjectType, "targetObject": mapping.TargetObject,
	})
	batch.ValidatedAt = ts()
	batch.RowVersion++
	f.batches[batchID] = batch
	f.outbox = append(f.outbox, migdb.InsertOutboxParams{
		AggregateType: "StagingBatch", AggregateID: batch.ID, EventType: repository.EventBatchValidated,
		Payload:        mustJSON(map[string]any{"batchId": batch.ID, "status": batch.Status, "validCount": validRows}),
		OrganizationID: batch.OrganizationID, CorrelationID: uuid.New(),
	})
	return batch, nil
}

func (f *fakeStore) SimulateBatch(_ context.Context, _ []uuid.UUID, batchID uuid.UUID, rowVersion int32, _ uuid.UUID) (migdb.MigStagingBatch, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	batch, ok := f.batches[batchID]
	if !ok {
		return migdb.MigStagingBatch{}, pgx.ErrNoRows
	}
	if batch.RowVersion != rowVersion {
		return migdb.MigStagingBatch{}, repository.ErrVersionConflict
	}
	if batch.Status == "Executed" {
		return migdb.MigStagingBatch{}, repository.ErrBatchLocked
	}
	if batch.Status != "Validated" && batch.Status != "Simulated" {
		return migdb.MigStagingBatch{}, repository.ErrBatchNotValidated
	}
	rows := f.rows[batchID]
	for i := range rows {
		if rows[i].Status == "Valid" {
			rows[i].Status = "Simulated"
		}
	}
	f.rows[batchID] = rows
	batch.Status = "Simulated"
	batch.Summary = mustJSON(map[string]any{"simulation": true, "wouldImport": batch.ValidCount, "wouldFail": batch.RowCount - batch.ValidCount})
	batch.SimulatedAt = ts()
	batch.RowVersion++
	f.batches[batchID] = batch
	return batch, nil
}

func (f *fakeStore) ExecuteBatch(_ context.Context, _ []uuid.UUID, batchID uuid.UUID, rowVersion int32, _, _ uuid.UUID) (migdb.MigStagingBatch, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	batch, ok := f.batches[batchID]
	if !ok {
		return migdb.MigStagingBatch{}, pgx.ErrNoRows
	}
	if batch.RowVersion != rowVersion {
		return migdb.MigStagingBatch{}, repository.ErrVersionConflict
	}
	if batch.Status == "Executed" {
		return migdb.MigStagingBatch{}, repository.ErrBatchLocked
	}
	if batch.Status != "Validated" && batch.Status != "Simulated" {
		return migdb.MigStagingBatch{}, repository.ErrBatchNotValidated
	}
	if batch.ErrorCount > 0 || batch.ValidCount == 0 || batch.ValidCount != batch.RowCount {
		return migdb.MigStagingBatch{}, repository.ErrBatchHasErrors
	}
	mapping, ok := f.mappings[batch.MappingID]
	if !ok {
		return migdb.MigStagingBatch{}, repository.ErrMappingNotFound
	}
	if !mapping.IsActive {
		return migdb.MigStagingBatch{}, repository.ErrMappingInactive
	}
	rows := f.rows[batchID]
	for i := range rows {
		if rows[i].Status == "Valid" || rows[i].Status == "Simulated" {
			rows[i].Status = "Imported"
		}
	}
	f.rows[batchID] = rows
	batch.Status = "Executed"
	batch.Summary = mustJSON(map[string]any{"executed": true, "importedRows": batch.ValidCount})
	batch.ExecutedAt = ts()
	batch.RowVersion++
	f.batches[batchID] = batch
	f.outbox = append(f.outbox, migdb.InsertOutboxParams{
		AggregateType: "StagingBatch", AggregateID: batch.ID, EventType: repository.EventBatchExecuted,
		Payload:        mustJSON(map[string]any{"batchId": batch.ID, "status": batch.Status, "importedRows": batch.ValidCount}),
		OrganizationID: batch.OrganizationID, CorrelationID: uuid.New(),
	})
	return batch, nil
}

func (f *fakeStore) ListErrors(_ context.Context, _ []uuid.UUID, batchID uuid.UUID, severity *string, limit, offset int32) ([]migdb.MigStagingError, int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.batches[batchID]; !ok {
		return nil, 0, pgx.ErrNoRows
	}
	var all []migdb.MigStagingError
	for _, e := range f.errors[batchID] {
		if severity != nil && e.Severity != *severity {
			continue
		}
		all = append(all, e)
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].RowNo < all[j].RowNo })
	return paginate(all, limit, offset), int64(len(all)), nil
}

// ---- test harness -----------------------------------------------------------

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
	return e.requestRaw(method, path, buf.Bytes(), "application/json", perms, headers)
}

func (e *testEnv) requestRaw(method, path string, body []byte, contentType, perms string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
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

func TestProjectCRUDAndRBAC(t *testing.T) {
	e := newTestEnv(t)
	body := map[string]any{"code": "CUTOVER-2026", "name": "Cutover 2026", "sourceType": "csv", "metadata": map[string]any{"fiscalYear": 2026}}
	if r := e.request(http.MethodPost, "/migration-projects", body, "migration:read", nil); r.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without migration:write, got %d: %s", r.Code, r.Body.String())
	}
	key := uuid.NewString()
	r := e.request(http.MethodPost, "/migration-projects", body, "migration:write", map[string]string{"Idempotency-Key": key})
	if r.Code != http.StatusCreated || r.Header().Get("ETag") != `"1"` {
		t.Fatalf("create project = %d etag=%s %s", r.Code, r.Header().Get("ETag"), r.Body.String())
	}
	created := decode(t, r)
	if created["sourceType"] != "CSV" || created["status"] != "Draft" {
		t.Fatalf("unexpected defaults: %v", created)
	}
	projectID := created["id"].(string)

	// Idempotent replay must not create twice; payload mismatch conflicts.
	r2 := e.request(http.MethodPost, "/migration-projects", body, "migration:write", map[string]string{"Idempotency-Key": key})
	if r2.Code != http.StatusCreated || e.store.projectCreates != 1 || r2.Header().Get("Idempotency-Replayed") != "true" {
		t.Fatalf("replay = %d creates=%d hdr=%v", r2.Code, e.store.projectCreates, r2.Header())
	}
	r3 := e.request(http.MethodPost, "/migration-projects", map[string]any{"code": "OTHER", "name": "Other"}, "migration:write", map[string]string{"Idempotency-Key": key})
	if r3.Code != http.StatusConflict || errCode(decode(t, r3)) != "IDEMPOTENCY_KEY_REUSED" {
		t.Fatalf("hash mismatch = %d %s", r3.Code, r3.Body.String())
	}
	if r := e.request(http.MethodPost, "/migration-projects", body, "migration:write", nil); r.Code != http.StatusConflict || errCode(decode(t, r)) != "DUPLICATE_RESOURCE" {
		t.Fatalf("duplicate project = %d %s", r.Code, r.Body.String())
	}
	for _, bad := range []map[string]any{
		{"code": "", "name": "X"},
		{"code": "X", "name": ""},
		{"code": "X", "name": "X", "sourceType": "XML"},
		{"code": "X", "name": "X", "status": "Bogus"},
		{"code": "X", "name": "X", "metadata": []any{1, 2}},
	} {
		if r := e.request(http.MethodPost, "/migration-projects", bad, "migration:write", nil); r.Code != http.StatusBadRequest {
			t.Fatalf("validation %v = %d %s", bad, r.Code, r.Body.String())
		}
	}

	if r := e.request(http.MethodGet, "/migration-projects?status=Active", nil, "migration:read", nil); r.Code != http.StatusOK || len(decode(t, r)["data"].([]any)) != 0 {
		t.Fatalf("list active = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodGet, "/migration-projects?status=Bogus", nil, "migration:read", nil); r.Code != http.StatusBadRequest {
		t.Fatalf("list bad status = %d", r.Code)
	}
	if r := e.request(http.MethodGet, "/migration-projects", nil, "migration:read", nil); r.Code != http.StatusOK || len(decode(t, r)["data"].([]any)) != 1 {
		t.Fatalf("list projects = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodGet, "/migration-projects/"+projectID, nil, "migration:read", nil); r.Code != http.StatusOK || r.Header().Get("ETag") != `"1"` {
		t.Fatalf("get project = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodGet, "/migration-projects/"+uuid.NewString(), nil, "migration:read", nil); r.Code != http.StatusNotFound {
		t.Fatalf("get missing project = %d", r.Code)
	}

	upd := map[string]any{"code": "CUTOVER-2026", "name": "Cutover 2026 Revised", "status": "Active"}
	if r := e.request(http.MethodPut, "/migration-projects/"+projectID, upd, "migration:write", nil); r.Code != http.StatusPreconditionRequired {
		t.Fatalf("update without If-Match = %d", r.Code)
	}
	if r := e.request(http.MethodPut, "/migration-projects/"+projectID, upd, "migration:write", map[string]string{"If-Match": `"9"`}); r.Code != http.StatusConflict || errCode(decode(t, r)) != "VERSION_CONFLICT" {
		t.Fatalf("stale update project = %d %s", r.Code, r.Body.String())
	}
	r = e.request(http.MethodPut, "/migration-projects/"+projectID, upd, "migration:write", map[string]string{"If-Match": `"1"`})
	if r.Code != http.StatusOK || r.Header().Get("ETag") != `"2"` || decode(t, r)["status"] != "Active" {
		t.Fatalf("update project = %d %s", r.Code, r.Body.String())
	}

	if r := e.request(http.MethodDelete, "/migration-projects/"+projectID, nil, "migration:write", nil); r.Code != http.StatusPreconditionRequired {
		t.Fatalf("delete without If-Match = %d", r.Code)
	}
	if r := e.request(http.MethodDelete, "/migration-projects/"+projectID, nil, "migration:write", map[string]string{"If-Match": `"1"`}); r.Code != http.StatusConflict {
		t.Fatalf("stale delete project = %d", r.Code)
	}
	if r := e.request(http.MethodDelete, "/migration-projects/"+projectID, nil, "migration:write", map[string]string{"If-Match": `"2"`}); r.Code != http.StatusNoContent {
		t.Fatalf("delete project = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodGet, "/migration-projects/"+projectID, nil, "migration:read", nil); r.Code != http.StatusNotFound {
		t.Fatalf("deleted project still visible = %d", r.Code)
	}
}

func TestMappingCRUD(t *testing.T) {
	e := newTestEnv(t)
	project := decode(t, e.request(http.MethodPost, "/migration-projects", map[string]any{"code": "P1", "name": "Project 1"}, "migration:write", nil))
	projectID := project["id"].(string)

	body := map[string]any{
		"projectId": projectID, "objectType": "Material", "sourceObject": "items.csv", "targetObject": "md.item",
		"mappingConfig": map[string]any{"requiredFields": []string{"code", "name"}, "uniqueFields": []string{"code"}},
	}
	if r := e.request(http.MethodPost, "/migration-objects", body, "migration:read", nil); r.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without migration:write, got %d", r.Code)
	}
	for _, bad := range []map[string]any{
		{"objectType": "Material", "targetObject": "md.item"},
		{"projectId": projectID, "objectType": "", "targetObject": "md.item"},
		{"projectId": projectID, "objectType": "Material", "targetObject": ""},
		{"projectId": projectID, "objectType": "Material", "targetObject": "md.item", "mappingConfig": []any{"code"}},
		{"projectId": "not-a-uuid", "objectType": "Material", "targetObject": "md.item"},
	} {
		if r := e.request(http.MethodPost, "/migration-objects", bad, "migration:write", nil); r.Code != http.StatusBadRequest {
			t.Fatalf("validation %v = %d %s", bad, r.Code, r.Body.String())
		}
	}
	missingProject := map[string]any{"projectId": uuid.NewString(), "objectType": "Material", "targetObject": "md.item"}
	if r := e.request(http.MethodPost, "/migration-objects", missingProject, "migration:write", nil); r.Code != http.StatusNotFound {
		t.Fatalf("mapping for missing project = %d %s", r.Code, r.Body.String())
	}
	r := e.request(http.MethodPost, "/migration-objects", body, "migration:write", nil)
	if r.Code != http.StatusCreated || r.Header().Get("ETag") != `"1"` {
		t.Fatalf("create mapping = %d %s", r.Code, r.Body.String())
	}
	created := decode(t, r)
	mappingID := created["id"].(string)
	if created["mappingConfig"].(map[string]any)["uniqueFields"].([]any)[0] != "code" {
		t.Fatalf("mappingConfig not persisted: %v", created["mappingConfig"])
	}
	if r := e.request(http.MethodPost, "/migration-objects", body, "migration:write", nil); r.Code != http.StatusConflict || errCode(decode(t, r)) != "DUPLICATE_RESOURCE" {
		t.Fatalf("duplicate mapping = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodGet, "/migration-objects?projectId="+projectID+"&objectType=Material", nil, "migration:read", nil); r.Code != http.StatusOK || len(decode(t, r)["data"].([]any)) != 1 {
		t.Fatalf("list mappings = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodGet, "/migration-objects?projectId=bad", nil, "migration:read", nil); r.Code != http.StatusBadRequest {
		t.Fatalf("list bad projectId = %d", r.Code)
	}
	if r := e.request(http.MethodGet, "/migration-objects/"+mappingID, nil, "migration:read", nil); r.Code != http.StatusOK || r.Header().Get("ETag") != `"1"` {
		t.Fatalf("get mapping = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodGet, "/migration-objects/"+uuid.NewString(), nil, "migration:read", nil); r.Code != http.StatusNotFound {
		t.Fatalf("get missing mapping = %d", r.Code)
	}

	upd := map[string]any{"objectType": "Material", "targetObject": "md.material", "isActive": false, "mappingConfig": map[string]any{"requiredFields": []string{"code"}}}
	if r := e.request(http.MethodPut, "/migration-objects/"+mappingID, upd, "migration:write", nil); r.Code != http.StatusPreconditionRequired {
		t.Fatalf("update mapping without If-Match = %d", r.Code)
	}
	if r := e.request(http.MethodPut, "/migration-objects/"+mappingID, upd, "migration:write", map[string]string{"If-Match": `"5"`}); r.Code != http.StatusConflict {
		t.Fatalf("stale update mapping = %d", r.Code)
	}
	r = e.request(http.MethodPut, "/migration-objects/"+mappingID, upd, "migration:write", map[string]string{"If-Match": `"1"`})
	if r.Code != http.StatusOK || decode(t, r)["isActive"] != false || r.Header().Get("ETag") != `"2"` {
		t.Fatalf("update mapping = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodDelete, "/migration-objects/"+mappingID, nil, "migration:write", map[string]string{"If-Match": `"1"`}); r.Code != http.StatusConflict {
		t.Fatalf("stale delete mapping = %d", r.Code)
	}
	if r := e.request(http.MethodDelete, "/migration-objects/"+mappingID, nil, "migration:write", map[string]string{"If-Match": `"2"`}); r.Code != http.StatusNoContent {
		t.Fatalf("delete mapping = %d %s", r.Code, r.Body.String())
	}
}

func seedBatch(t *testing.T, e *testEnv) (projectID, mappingID string) {
	t.Helper()
	project := decode(t, e.request(http.MethodPost, "/migration-projects", map[string]any{"code": "P-" + uuid.NewString(), "name": "Project"}, "migration:write", nil))
	projectID = project["id"].(string)
	mapping := decode(t, e.request(http.MethodPost, "/migration-objects", map[string]any{
		"projectId": projectID, "objectType": "Material", "targetObject": "md.item",
		"mappingConfig": map[string]any{"requiredFields": []string{"code", "name"}, "uniqueFields": []string{"code"}},
	}, "migration:write", nil))
	return projectID, mapping["id"].(string)
}

func TestBatchWorkflowValidateSimulateExecute(t *testing.T) {
	e := newTestEnv(t)
	projectID, mappingID := seedBatch(t, e)

	createBody := map[string]any{"projectId": projectID, "mappingId": mappingID, "batchNo": "MB-001"}
	if r := e.request(http.MethodPost, "/staging-batches", createBody, "migration:read", nil); r.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without migration:write, got %d", r.Code)
	}
	if r := e.request(http.MethodPost, "/staging-batches", map[string]any{"projectId": projectID, "mappingId": uuid.NewString()}, "migration:write", nil); r.Code != http.StatusNotFound {
		t.Fatalf("missing mapping batch = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodPost, "/staging-batches", map[string]any{"projectId": uuid.NewString(), "mappingId": mappingID}, "migration:write", nil); r.Code != http.StatusNotFound {
		t.Fatalf("missing project batch = %d %s", r.Code, r.Body.String())
	}
	r := e.request(http.MethodPost, "/staging-batches", createBody, "migration:write", nil)
	if r.Code != http.StatusCreated || r.Header().Get("ETag") != `"1"` {
		t.Fatalf("create batch = %d %s", r.Code, r.Body.String())
	}
	batch := decode(t, r)
	batchID := batch["id"].(string)
	if batch["status"] != "Uploaded" || batch["sourceFormat"] != "JSON" {
		t.Fatalf("unexpected batch: %v", batch)
	}
	if r := e.request(http.MethodPost, "/staging-batches", createBody, "migration:write", nil); r.Code != http.StatusConflict {
		t.Fatalf("duplicate batchNo = %d %s", r.Code, r.Body.String())
	}

	// Simulate/execute before validation fail; validate before upload fails.
	simPath := "/staging-batches/" + batchID + "/simulate"
	if r := e.request(http.MethodPost, simPath, map[string]any{}, "migration:write", map[string]string{"If-Match": `"1"`}); r.Code != http.StatusConflict || errCode(decode(t, r)) != "INVALID_STATE" {
		t.Fatalf("simulate before validate = %d %s", r.Code, r.Body.String())
	}
	valPath := "/staging-batches/" + batchID + "/validate"
	if r := e.request(http.MethodPost, valPath, map[string]any{}, "migration:write", map[string]string{"If-Match": `"1"`}); r.Code != http.StatusConflict || errCode(decode(t, r)) != "INVALID_STATE" {
		t.Fatalf("validate before upload = %d %s", r.Code, r.Body.String())
	}

	// Upload JSON rows; validation errors: row1 valid, row2 duplicate+required, row3 required.
	uploadPath := "/staging-batches/" + batchID + "/upload"
	uploadBody := map[string]any{"rows": []map[string]any{
		{"rowNo": 1, "data": map[string]any{"code": "A01", "name": "Item A"}},
		{"rowNo": 2, "data": map[string]any{"code": "A01", "name": " "}},
		{"rowNo": 3, "data": map[string]any{"code": "B02"}},
	}}
	if r := e.request(http.MethodPost, uploadPath, uploadBody, "migration:read", map[string]string{"If-Match": `"1"`}); r.Code != http.StatusForbidden {
		t.Fatalf("upload without write = %d", r.Code)
	}
	if r := e.request(http.MethodPost, uploadPath, uploadBody, "migration:write", nil); r.Code != http.StatusPreconditionRequired {
		t.Fatalf("upload without If-Match = %d", r.Code)
	}
	if r := e.request(http.MethodPost, uploadPath, uploadBody, "migration:write", map[string]string{"If-Match": `"7"`}); r.Code != http.StatusConflict || errCode(decode(t, r)) != "VERSION_CONFLICT" {
		t.Fatalf("stale upload = %d %s", r.Code, r.Body.String())
	}
	upKey := uuid.NewString()
	r = e.request(http.MethodPost, uploadPath, uploadBody, "migration:write", map[string]string{"If-Match": `"1"`, "Idempotency-Key": upKey})
	if r.Code != http.StatusOK || r.Header().Get("ETag") != `"2"` {
		t.Fatalf("upload = %d etag=%s %s", r.Code, r.Header().Get("ETag"), r.Body.String())
	}
	uploaded := decode(t, r)
	if uploaded["rowCount"].(float64) != 3 || uploaded["status"] != "Uploaded" {
		t.Fatalf("unexpected upload response: %v", uploaded)
	}
	replay := e.request(http.MethodPost, uploadPath, uploadBody, "migration:write", map[string]string{"If-Match": `"1"`, "Idempotency-Key": upKey})
	if replay.Code != http.StatusOK || replay.Body.String() != r.Body.String() || replay.Header().Get("Idempotency-Replayed") != "true" {
		t.Fatalf("upload replay mismatch: %d %s", replay.Code, replay.Body.String())
	}
	if r := e.request(http.MethodPost, uploadPath, map[string]any{"rows": []map[string]any{{"rowNo": 1, "data": map[string]any{"code": "A"}}, {"rowNo": 1, "data": map[string]any{"code": "B"}}}}, "migration:write", map[string]string{"If-Match": `"2"`}); r.Code != http.StatusBadRequest {
		t.Fatalf("duplicate rowNo upload = %d %s", r.Code, r.Body.String())
	}
	for _, bad := range []map[string]any{
		{},
		{"rows": []map[string]any{{"data": "not-an-object"}}},
		{"rows": []map[string]any{{"rowNo": -1, "data": map[string]any{"code": "A"}}}},
	} {
		if r := e.request(http.MethodPost, uploadPath, bad, "migration:write", map[string]string{"If-Match": `"2"`}); r.Code != http.StatusBadRequest {
			t.Fatalf("bad upload %v = %d %s", bad, r.Code, r.Body.String())
		}
	}

	// Validate with If-Match and RBAC.
	if r := e.request(http.MethodPost, valPath, map[string]any{}, "migration:read", map[string]string{"If-Match": `"2"`}); r.Code != http.StatusForbidden {
		t.Fatalf("validate without write = %d", r.Code)
	}
	if r := e.request(http.MethodPost, valPath, map[string]any{}, "migration:write", nil); r.Code != http.StatusPreconditionRequired {
		t.Fatalf("validate without If-Match = %d", r.Code)
	}
	if r := e.request(http.MethodPost, valPath, map[string]any{}, "migration:write", map[string]string{"If-Match": `"1"`}); r.Code != http.StatusConflict || errCode(decode(t, r)) != "VERSION_CONFLICT" {
		t.Fatalf("stale validate = %d %s", r.Code, r.Body.String())
	}
	r = e.request(http.MethodPost, valPath, map[string]any{}, "migration:write", map[string]string{"If-Match": `"2"`})
	if r.Code != http.StatusOK || r.Header().Get("ETag") != `"3"` {
		t.Fatalf("validate = %d etag=%s %s", r.Code, r.Header().Get("ETag"), r.Body.String())
	}
	validated := decode(t, r)
	if validated["status"] != "Validated" || validated["validCount"].(float64) != 1 || validated["errorCount"].(float64) != 3 {
		t.Fatalf("unexpected validated batch: %v", validated)
	}
	if len(e.store.outbox) != 1 || e.store.outbox[0].EventType != repository.EventBatchValidated {
		t.Fatalf("validated event not emitted: %+v", e.store.outbox)
	}

	// Re-validate with an updated mapping is still allowed (clears errors).
	if r := e.request(http.MethodPost, valPath, map[string]any{}, "migration:write", map[string]string{"If-Match": `"3"`}); r.Code != http.StatusOK || decode(t, r)["validCount"].(float64) != 1 {
		t.Fatalf("revalidate = %d %s", r.Code, r.Body.String())
	}

	// Errors endpoint.
	errPath := "/staging-batches/" + batchID + "/errors"
	if r := e.request(http.MethodGet, errPath, nil, "migration:read", nil); r.Code != http.StatusOK || len(decode(t, r)["data"].([]any)) != 3 {
		t.Fatalf("list errors = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodGet, errPath+"?severity=Error", nil, "migration:read", nil); r.Code != http.StatusOK || len(decode(t, r)["data"].([]any)) != 3 {
		t.Fatalf("list Error severity = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodGet, errPath+"?severity=Warning", nil, "migration:read", nil); r.Code != http.StatusOK || len(decode(t, r)["data"].([]any)) != 0 {
		t.Fatalf("list Warning severity = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodGet, errPath+"?severity=Bogus", nil, "migration:read", nil); r.Code != http.StatusBadRequest {
		t.Fatalf("list bad severity = %d", r.Code)
	}
	if r := e.request(http.MethodGet, "/staging-batches/"+uuid.NewString()+"/errors", nil, "migration:read", nil); r.Code != http.StatusNotFound {
		t.Fatalf("list errors missing batch = %d", r.Code)
	}

	// Execute is blocked while validation errors remain.
	execPath := "/staging-batches/" + batchID + "/execute"
	if r := e.request(http.MethodPost, execPath, map[string]any{}, "migration:write", map[string]string{"If-Match": `"4"`}); r.Code != http.StatusConflict || errCode(decode(t, r)) != "INVALID_STATE" {
		t.Fatalf("execute with errors = %d %s", r.Code, r.Body.String())
	}

	// Simulate works on validated batch even with errors (dry-run report).
	if r := e.request(http.MethodPost, simPath, map[string]any{}, "migration:write", map[string]string{"If-Match": `"4"`}); r.Code != http.StatusOK {
		t.Fatalf("simulate = %d %s", r.Code, r.Body.String())
	} else {
		sim := decode(t, r)
		if sim["status"] != "Simulated" || sim["summary"].(map[string]any)["wouldImport"].(float64) != 1 || sim["summary"].(map[string]any)["wouldFail"].(float64) != 2 {
			t.Fatalf("unexpected simulation: %v", sim)
		}
	}
	if r := e.request(http.MethodPost, execPath, map[string]any{}, "migration:write", map[string]string{"If-Match": `"5"`}); r.Code != http.StatusConflict || errCode(decode(t, r)) != "INVALID_STATE" {
		t.Fatalf("execute invalid batch = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodGet, "/staging-batches?status=Simulated&projectId="+projectID, nil, "migration:read", nil); r.Code != http.StatusOK || len(decode(t, r)["data"].([]any)) != 1 {
		t.Fatalf("list simulated batches = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodGet, "/staging-batches/"+batchID, nil, "migration:read", nil); r.Code != http.StatusOK || decode(t, r)["status"] != "Simulated" {
		t.Fatalf("get batch = %d %s", r.Code, r.Body.String())
	}

	// Fresh batch with valid CSV rows uploads, validates, simulates and executes.
	csvBatch := decode(t, e.request(http.MethodPost, "/staging-batches", map[string]any{"projectId": projectID, "mappingId": mappingID}, "migration:write", nil))
	csvID := csvBatch["id"].(string)
	if csvBatch["batchNo"] == "" || csvBatch["sourceFormat"] != "JSON" {
		t.Fatalf("auto batchNo/sourceFormat missing: %v", csvBatch)
	}
	csvUpload := e.requestRaw(http.MethodPost, "/staging-batches/"+csvID+"/upload", []byte("code,name\nC01,Item C\nC02,\"Item, D\"\n"), "text/csv; charset=utf-8", "migration:write", map[string]string{"If-Match": `"1"`})
	if csvUpload.Code != http.StatusOK {
		t.Fatalf("csv upload = %d %s", csvUpload.Code, csvUpload.Body.String())
	}
	csvBody := decode(t, csvUpload)
	if csvBody["sourceFormat"] != "CSV" || csvBody["rowCount"].(float64) != 2 || csvBody["rowVersion"].(float64) != 2 {
		t.Fatalf("unexpected csv batch: %v", csvBody)
	}
	if r := e.requestRaw(http.MethodPost, "/staging-batches/"+csvID+"/upload", []byte("code,code\nA,B\n"), "text/csv", "migration:write", map[string]string{"If-Match": `"2"`}); r.Code != http.StatusBadRequest {
		t.Fatalf("bad csv upload = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodPost, "/staging-batches/"+csvID+"/validate", map[string]any{}, "migration:write", map[string]string{"If-Match": `"2"`}); r.Code != http.StatusOK || decode(t, r)["validCount"].(float64) != 2 || decode(t, r)["errorCount"].(float64) != 0 {
		t.Fatalf("csv validate = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodPost, "/staging-batches/"+csvID+"/simulate", map[string]any{}, "migration:write", map[string]string{"If-Match": `"3"`}); r.Code != http.StatusOK {
		t.Fatalf("csv simulate = %d %s", r.Code, r.Body.String())
	}
	execKey := uuid.NewString()
	r = e.request(http.MethodPost, "/staging-batches/"+csvID+"/execute", map[string]any{}, "migration:write", map[string]string{"If-Match": `"4"`, "Idempotency-Key": execKey})
	if r.Code != http.StatusOK || r.Header().Get("ETag") != `"5"` {
		t.Fatalf("execute = %d etag=%s %s", r.Code, r.Header().Get("ETag"), r.Body.String())
	}
	executed := decode(t, r)
	if executed["status"] != "Executed" || executed["summary"].(map[string]any)["executed"] != true || executed["summary"].(map[string]any)["importedRows"].(float64) != 2 {
		t.Fatalf("unexpected executed batch: %v", executed)
	}
	if len(e.store.outbox) != 4 || e.store.outbox[3].EventType != repository.EventBatchExecuted {
		t.Fatalf("executed event not emitted: %+v", e.store.outbox)
	}
	replayExec := e.request(http.MethodPost, "/staging-batches/"+csvID+"/execute", map[string]any{}, "migration:write", map[string]string{"If-Match": `"4"`, "Idempotency-Key": execKey})
	if replayExec.Code != http.StatusOK || replayExec.Header().Get("Idempotency-Replayed") != "true" {
		t.Fatalf("execute replay = %d %s", replayExec.Code, replayExec.Body.String())
	}
	for i, row := range e.store.rows[uuid.MustParse(csvID)] {
		if row.Status != "Imported" {
			t.Fatalf("row %d not imported: %s", i, row.Status)
		}
	}
	// Executed batch is locked against upload/simulate/execute.
	if r := e.request(http.MethodPost, "/staging-batches/"+csvID+"/upload", map[string]any{"rows": []map[string]any{{"data": map[string]any{"code": "Z", "name": "Z"}}}}, "migration:write", map[string]string{"If-Match": `"5"`}); r.Code != http.StatusConflict || errCode(decode(t, r)) != "INVALID_STATE" {
		t.Fatalf("upload after execute = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodPost, "/staging-batches/"+csvID+"/simulate", map[string]any{}, "migration:write", map[string]string{"If-Match": `"5"`}); r.Code != http.StatusConflict || errCode(decode(t, r)) != "INVALID_STATE" {
		t.Fatalf("simulate after execute = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodPost, "/staging-batches/"+csvID+"/execute", map[string]any{}, "migration:write", map[string]string{"If-Match": `"5"`}); r.Code != http.StatusConflict || errCode(decode(t, r)) != "INVALID_STATE" {
		t.Fatalf("double execute = %d %s", r.Code, r.Body.String())
	}
}

func TestInactiveMappingBlocksValidation(t *testing.T) {
	e := newTestEnv(t)
	projectID, mappingID := seedBatch(t, e)
	// Deactivate mapping.
	if r := e.request(http.MethodPut, "/migration-objects/"+mappingID, map[string]any{
		"objectType": "Material", "targetObject": "md.item", "isActive": false,
		"mappingConfig": map[string]any{"requiredFields": []string{"code"}},
	}, "migration:write", map[string]string{"If-Match": `"1"`}); r.Code != http.StatusOK {
		t.Fatalf("deactivate mapping = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodPost, "/staging-batches", map[string]any{"projectId": projectID, "mappingId": mappingID}, "migration:write", nil); r.Code != http.StatusConflict {
		t.Fatalf("create batch on inactive mapping = %d %s", r.Code, r.Body.String())
	}
	// Activate, create batch + upload, deactivate, then validate fails.
	if r := e.request(http.MethodPut, "/migration-objects/"+mappingID, map[string]any{
		"objectType": "Material", "targetObject": "md.item", "isActive": true,
		"mappingConfig": map[string]any{"requiredFields": []string{"code"}},
	}, "migration:write", map[string]string{"If-Match": `"2"`}); r.Code != http.StatusOK {
		t.Fatalf("reactivate mapping = %d %s", r.Code, r.Body.String())
	}
	batch := decode(t, e.request(http.MethodPost, "/staging-batches", map[string]any{"projectId": projectID, "mappingId": mappingID}, "migration:write", nil))
	batchID := batch["id"].(string)
	if r := e.request(http.MethodPost, "/staging-batches/"+batchID+"/upload", map[string]any{"rows": []map[string]any{{"data": map[string]any{"code": "A01"}}}}, "migration:write", map[string]string{"If-Match": `"1"`}); r.Code != http.StatusOK {
		t.Fatalf("upload = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodPut, "/migration-objects/"+mappingID, map[string]any{
		"objectType": "Material", "targetObject": "md.item", "isActive": false,
		"mappingConfig": map[string]any{"requiredFields": []string{"code"}},
	}, "migration:write", map[string]string{"If-Match": `"3"`}); r.Code != http.StatusOK {
		t.Fatalf("deactivate mapping = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodPost, "/staging-batches/"+batchID+"/validate", map[string]any{}, "migration:write", map[string]string{"If-Match": `"2"`}); r.Code != http.StatusConflict || errCode(decode(t, r)) != "INVALID_STATE" {
		t.Fatalf("validate inactive mapping = %d %s", r.Code, r.Body.String())
	}
}

func TestMappingProjectMismatchAndOverflow(t *testing.T) {
	e := newTestEnv(t)
	p1, m1 := seedBatch(t, e)
	if _, err := e.store.GetProject(context.Background(), nil, uuid.MustParse(p1)); err != nil {
		t.Fatalf("seed project missing: %v", err)
	}
	project2 := decode(t, e.request(http.MethodPost, "/migration-projects", map[string]any{"code": "P2", "name": "Project 2"}, "migration:write", nil))
	if r := e.request(http.MethodPost, "/staging-batches", map[string]any{"projectId": project2["id"], "mappingId": m1}, "migration:write", nil); r.Code != http.StatusBadRequest {
		t.Fatalf("mapping mismatch = %d %s", r.Code, r.Body.String())
	}
	if r := e.request(http.MethodPost, "/staging-batches", map[string]any{"projectId": p1, "mappingId": m1, "sourceFormat": "XML"}, "migration:write", nil); r.Code != http.StatusBadRequest {
		t.Fatalf("bad sourceFormat = %d %s", r.Code, r.Body.String())
	}
	// Oversized upload row list rejected before store call.
	rows := make([]map[string]any, 5001)
	for i := range rows {
		rows[i] = map[string]any{"data": map[string]any{"code": "X"}}
	}
	batch := decode(t, e.request(http.MethodPost, "/staging-batches", map[string]any{"projectId": p1, "mappingId": m1}, "migration:write", nil))
	if r := e.request(http.MethodPost, "/staging-batches/"+batch["id"].(string)+"/upload", map[string]any{"rows": rows}, "migration:write", map[string]string{"If-Match": `"1"`}); r.Code != http.StatusBadRequest {
		t.Fatalf("oversized rows = %d %s", r.Code, r.Body.String())
	}
}
