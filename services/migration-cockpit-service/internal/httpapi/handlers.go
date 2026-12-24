package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/migration-cockpit-service/internal/migdb"
	"github.com/sinergiinvestasiproperti/erp/services/migration-cockpit-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

const (
	maxUploadBytes = 5 << 20
	maxUploadRows  = 5000
)

type Store interface {
	CreateProject(ctx context.Context, scope []uuid.UUID, arg migdb.CreateProjectParams) (migdb.MigMigrationProject, error)
	GetProject(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (migdb.MigMigrationProject, error)
	ListProjects(ctx context.Context, scope []uuid.UUID, arg migdb.ListProjectsParams) ([]migdb.MigMigrationProject, int64, error)
	UpdateProject(ctx context.Context, scope []uuid.UUID, arg migdb.UpdateProjectParams) (migdb.MigMigrationProject, error)
	DeleteProject(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVersion int32, actor uuid.UUID) (int64, error)

	CreateMapping(ctx context.Context, scope []uuid.UUID, arg migdb.CreateMappingParams) (migdb.MigMigrationObjectMapping, error)
	GetMapping(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (migdb.MigMigrationObjectMapping, error)
	ListMappings(ctx context.Context, scope []uuid.UUID, arg migdb.ListMappingsParams) ([]migdb.MigMigrationObjectMapping, int64, error)
	UpdateMapping(ctx context.Context, scope []uuid.UUID, arg migdb.UpdateMappingParams) (migdb.MigMigrationObjectMapping, error)
	DeleteMapping(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVersion int32, actor uuid.UUID) (int64, error)

	CreateBatch(ctx context.Context, scope []uuid.UUID, arg migdb.CreateBatchParams) (migdb.MigStagingBatch, error)
	GetBatch(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (migdb.MigStagingBatch, error)
	ListBatches(ctx context.Context, scope []uuid.UUID, arg migdb.ListBatchesParams) ([]migdb.MigStagingBatch, int64, error)
	UploadRows(ctx context.Context, scope []uuid.UUID, batchID uuid.UUID, rowVersion int32, sourceFormat string, actor uuid.UUID, rows []repository.RowUpload) (migdb.MigStagingBatch, error)
	ValidateBatch(ctx context.Context, scope []uuid.UUID, batchID uuid.UUID, rowVersion int32, actor, corr uuid.UUID) (migdb.MigStagingBatch, error)
	SimulateBatch(ctx context.Context, scope []uuid.UUID, batchID uuid.UUID, rowVersion int32, actor uuid.UUID) (migdb.MigStagingBatch, error)
	ExecuteBatch(ctx context.Context, scope []uuid.UUID, batchID uuid.UUID, rowVersion int32, actor, corr uuid.UUID) (migdb.MigStagingBatch, error)
	ListErrors(ctx context.Context, scope []uuid.UUID, batchID uuid.UUID, severity *string, limit, offset int32) ([]migdb.MigStagingError, int64, error)
}

type Server struct {
	repo Store
	idem *httpx.IdemStore
}

func NewServer(repo Store) *Server {
	return &Server{repo: repo, idem: httpx.NewIdemStore()}
}

func (s *Server) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /migration-projects", s.listProjects)
	mux.HandleFunc("POST /migration-projects", s.createProject)
	mux.HandleFunc("GET /migration-projects/{id}", s.getProject)
	mux.HandleFunc("PUT /migration-projects/{id}", s.updateProject)
	mux.HandleFunc("DELETE /migration-projects/{id}", s.deleteProject)

	mux.HandleFunc("GET /migration-objects", s.listMappings)
	mux.HandleFunc("POST /migration-objects", s.createMapping)
	mux.HandleFunc("GET /migration-objects/{id}", s.getMapping)
	mux.HandleFunc("PUT /migration-objects/{id}", s.updateMapping)
	mux.HandleFunc("DELETE /migration-objects/{id}", s.deleteMapping)

	mux.HandleFunc("GET /staging-batches", s.listBatches)
	mux.HandleFunc("POST /staging-batches", s.createBatch)
	mux.HandleFunc("GET /staging-batches/{id}", s.getBatch)
	mux.HandleFunc("POST /staging-batches/{id}/upload", s.uploadBatch)
	mux.HandleFunc("POST /staging-batches/{id}/validate", s.validateBatch)
	mux.HandleFunc("POST /staging-batches/{id}/simulate", s.simulateBatch)
	mux.HandleFunc("POST /staging-batches/{id}/execute", s.executeBatch)
	mux.HandleFunc("GET /staging-batches/{id}/errors", s.listErrors)
}

// ---- DTOs ------------------------------------------------------------------

func tsPtr(t pgtype.Timestamptz) any {
	if !t.Valid {
		return nil
	}
	return t.Time.UTC()
}

func rawJSON(b []byte) json.RawMessage {
	if len(b) == 0 || !json.Valid(b) {
		return json.RawMessage(`{}`)
	}
	return json.RawMessage(b)
}

func projectDTO(p migdb.MigMigrationProject) map[string]any {
	return map[string]any{
		"id":             p.ID,
		"organizationId": p.OrganizationID,
		"code":           p.Code,
		"name":           p.Name,
		"description":    p.Description,
		"sourceType":     p.SourceType,
		"status":         p.Status,
		"metadata":       rawJSON(p.Metadata),
		"createdAt":      p.CreatedAt.Time,
		"createdBy":      p.CreatedBy,
		"updatedAt":      p.UpdatedAt.Time,
		"updatedBy":      p.UpdatedBy,
		"rowVersion":     p.RowVersion,
	}
}

func mappingDTO(m migdb.MigMigrationObjectMapping) map[string]any {
	return map[string]any{
		"id":             m.ID,
		"organizationId": m.OrganizationID,
		"projectId":      m.ProjectID,
		"objectType":     m.ObjectType,
		"sourceObject":   m.SourceObject,
		"targetObject":   m.TargetObject,
		"mappingConfig":  rawJSON(m.MappingConfig),
		"isActive":       m.IsActive,
		"createdAt":      m.CreatedAt.Time,
		"createdBy":      m.CreatedBy,
		"updatedAt":      m.UpdatedAt.Time,
		"updatedBy":      m.UpdatedBy,
		"rowVersion":     m.RowVersion,
	}
}

func batchDTO(b migdb.MigStagingBatch) map[string]any {
	return map[string]any{
		"id":             b.ID,
		"organizationId": b.OrganizationID,
		"projectId":      b.ProjectID,
		"mappingId":      b.MappingID,
		"batchNo":        b.BatchNo,
		"status":         b.Status,
		"sourceFormat":   b.SourceFormat,
		"rowCount":       b.RowCount,
		"validCount":     b.ValidCount,
		"errorCount":     b.ErrorCount,
		"warningCount":   b.WarningCount,
		"summary":        rawJSON(b.Summary),
		"uploadedAt":     b.UploadedAt.Time,
		"validatedAt":    tsPtr(b.ValidatedAt),
		"simulatedAt":    tsPtr(b.SimulatedAt),
		"executedAt":     tsPtr(b.ExecutedAt),
		"createdAt":      b.CreatedAt.Time,
		"createdBy":      b.CreatedBy,
		"updatedAt":      b.UpdatedAt.Time,
		"updatedBy":      b.UpdatedBy,
		"rowVersion":     b.RowVersion,
	}
}

func errorDTO(e migdb.MigStagingError) map[string]any {
	return map[string]any{
		"id":             e.ID,
		"organizationId": e.OrganizationID,
		"batchId":        e.BatchID,
		"rowId":          e.RowID,
		"rowNo":          e.RowNo,
		"field":          e.Field,
		"code":           e.Code,
		"message":        e.Message,
		"severity":       e.Severity,
		"createdAt":      e.CreatedAt.Time,
		"createdBy":      e.CreatedBy,
	}
}

// ---- error + validation helpers ---------------------------------------------

func writeMutationError(w http.ResponseWriter, r *http.Request, err error, dupMsg string) {
	switch {
	case errors.Is(err, repository.ErrProjectNotFound):
		httpx.WriteError(w, r, httpx.NotFound("migration project tidak ditemukan"))
	case errors.Is(err, repository.ErrMappingNotFound):
		httpx.WriteError(w, r, httpx.NotFound("migration object mapping tidak ditemukan"))
	case errors.Is(err, repository.ErrMappingProjectMismatch):
		httpx.WriteError(w, r, httpx.BadRequest("mapping tidak sesuai dengan project"))
	case errors.Is(err, repository.ErrMappingInactive):
		httpx.WriteError(w, r, httpx.Conflict("INVALID_STATE", "migration object mapping nonaktif"))
	case errors.Is(err, repository.ErrBatchLocked):
		httpx.WriteError(w, r, httpx.Conflict("INVALID_STATE", "staging batch sudah dieksekusi"))
	case errors.Is(err, repository.ErrBatchNotValidated):
		httpx.WriteError(w, r, httpx.Conflict("INVALID_STATE", "staging batch harus divalidasi terlebih dahulu"))
	case errors.Is(err, repository.ErrBatchHasErrors):
		httpx.WriteError(w, r, httpx.Conflict("INVALID_STATE", "staging batch masih memiliki error validasi"))
	case errors.Is(err, repository.ErrNoStagingRows):
		httpx.WriteError(w, r, httpx.Conflict("INVALID_STATE", "staging batch belum memiliki baris"))
	case errors.Is(err, repository.ErrDuplicateRowNo):
		httpx.WriteError(w, r, httpx.BadRequest("rowNo duplikat"))
	case errors.Is(err, repository.ErrVersionConflict), errors.Is(err, pgx.ErrNoRows):
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "data tidak ditemukan atau rowVersion usang"))
	default:
		httpx.WriteError(w, r, httpx.MapDBError(err, dupMsg))
	}
}

func readError(err error, notFoundMsg string) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.NotFound(notFoundMsg)
	}
	return httpx.MapDBError(err, "")
}

func rawJSONObject(raw json.RawMessage, field string) ([]byte, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return []byte(`{}`), nil
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal([]byte(trimmed), &obj); err != nil || obj == nil {
		return nil, httpx.BadRequest(field + " harus berupa objek JSON")
	}
	return []byte(trimmed), nil
}

func canonicalEnum(raw, fallback string, allowed ...string) (string, error) {
	v := strings.TrimSpace(raw)
	if v == "" {
		return fallback, nil
	}
	for _, a := range allowed {
		if strings.EqualFold(v, a) {
			return a, nil
		}
	}
	return "", httpx.BadRequest("nilai tidak valid: " + raw)
}

// ---- projects ---------------------------------------------------------------

type projectReq struct {
	Code        string          `json:"code"`
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	SourceType  string          `json:"sourceType,omitempty"`
	Status      string          `json:"status,omitempty"`
	Metadata    json.RawMessage `json:"metadata,omitempty"`
}

type projectValues struct {
	code        string
	name        string
	description string
	sourceType  string
	status      string
	metadata    []byte
}

func (req projectReq) validate() (projectValues, error) {
	var v projectValues
	v.code = strings.TrimSpace(req.Code)
	if v.code == "" {
		return v, httpx.BadRequest("code wajib diisi")
	}
	if len(v.code) > 60 {
		return v, httpx.BadRequest("code maks 60 karakter")
	}
	v.name = strings.TrimSpace(req.Name)
	if v.name == "" {
		return v, httpx.BadRequest("name wajib diisi")
	}
	if len(v.name) > 200 {
		return v, httpx.BadRequest("name maks 200 karakter")
	}
	v.description = strings.TrimSpace(req.Description)
	var err error
	if v.sourceType, err = canonicalEnum(req.SourceType, "CSV", "CSV", "JSON", "API"); err != nil {
		return v, httpx.BadRequest("sourceType harus CSV, JSON, atau API")
	}
	if v.status, err = canonicalEnum(req.Status, "Draft", "Draft", "Active", "Locked", "Archived"); err != nil {
		return v, httpx.BadRequest("status harus Draft, Active, Locked, atau Archived")
	}
	meta, err := rawJSONObject(req.Metadata, "metadata")
	if err != nil {
		return v, err
	}
	v.metadata = meta
	return v, nil
}

func (s *Server) listProjects(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "migration:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var statusPtr *string
	if raw := strings.TrimSpace(r.URL.Query().Get("status")); raw != "" {
		st, err := canonicalEnum(raw, "Draft", "Draft", "Active", "Locked", "Archived")
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("status harus Draft, Active, Locked, atau Archived"))
			return
		}
		statusPtr = &st
	}
	rows, total, err := s.repo.ListProjects(r.Context(), scope, migdb.ListProjectsParams{
		Limit: limit, Offset: offset, Status: statusPtr,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, projectDTO(row))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createProject(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "migration:write")
	if !ok {
		return
	}
	var req projectReq
	key, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	v, err := req.validate()
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.repo.CreateProject(r.Context(), scope, migdb.CreateProjectParams{
		OrganizationID: scope[0],
		Code:           v.code,
		Name:           v.name,
		Description:    v.description,
		SourceType:     v.sourceType,
		Status:         v.status,
		Metadata:       v.metadata,
		CreatedBy:      actor,
	})
	if err != nil {
		writeMutationError(w, r, err, "kode migration project sudah digunakan")
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusCreated, row.RowVersion, projectDTO(row))
}

func (s *Server) getProject(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "migration:read")
	if !ok {
		return
	}
	id, err := httpx.ParsePathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.repo.GetProject(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, readError(err, "migration project tidak ditemukan"))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, row.RowVersion, projectDTO(row))
}

func (s *Server) updateProject(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "migration:write")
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
	var req projectReq
	key, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	v, err := req.validate()
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.repo.UpdateProject(r.Context(), scope, migdb.UpdateProjectParams{
		ID:          id,
		RowVersion:  ver,
		Code:        v.code,
		Name:        v.name,
		Description: v.description,
		SourceType:  v.sourceType,
		Status:      v.status,
		Metadata:    v.metadata,
		UpdatedBy:   &actor,
	})
	if err != nil {
		writeMutationError(w, r, err, "kode migration project sudah digunakan")
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusOK, row.RowVersion, projectDTO(row))
}

func (s *Server) deleteProject(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "migration:write")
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
	n, err := s.repo.DeleteProject(r.Context(), scope, id, ver, actor)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "migration project tidak ditemukan atau rowVersion usang"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- object mappings ---------------------------------------------------------

type mappingReq struct {
	ProjectID     string          `json:"projectId,omitempty"`
	ObjectType    string          `json:"objectType"`
	SourceObject  string          `json:"sourceObject,omitempty"`
	TargetObject  string          `json:"targetObject"`
	MappingConfig json.RawMessage `json:"mappingConfig,omitempty"`
	IsActive      *bool           `json:"isActive,omitempty"`
}

type mappingValues struct {
	projectID     uuid.UUID
	hasProject    bool
	objectType    string
	sourceObject  string
	targetObject  string
	mappingConfig []byte
	active        bool
}

func (req mappingReq) validate() (mappingValues, error) {
	var v mappingValues
	if strings.TrimSpace(req.ProjectID) != "" {
		pid, err := httpx.ParseUUIDParam("projectId", req.ProjectID)
		if err != nil {
			return v, err
		}
		v.projectID = pid
		v.hasProject = true
	}
	v.objectType = strings.TrimSpace(req.ObjectType)
	if v.objectType == "" {
		return v, httpx.BadRequest("objectType wajib diisi")
	}
	if len(v.objectType) > 60 {
		return v, httpx.BadRequest("objectType maks 60 karakter")
	}
	v.sourceObject = strings.TrimSpace(req.SourceObject)
	if len(v.sourceObject) > 120 {
		return v, httpx.BadRequest("sourceObject maks 120 karakter")
	}
	v.targetObject = strings.TrimSpace(req.TargetObject)
	if v.targetObject == "" {
		return v, httpx.BadRequest("targetObject wajib diisi")
	}
	if len(v.targetObject) > 120 {
		return v, httpx.BadRequest("targetObject maks 120 karakter")
	}
	cfgRaw, err := rawJSONObject(req.MappingConfig, "mappingConfig")
	if err != nil {
		return v, err
	}
	if _, cerr := repository.ParseMappingConfig(cfgRaw); cerr != nil {
		return v, httpx.BadRequest(cerr.Error())
	}
	v.mappingConfig = cfgRaw
	v.active = true
	if req.IsActive != nil {
		v.active = *req.IsActive
	}
	return v, nil
}

func (s *Server) listMappings(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "migration:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var projectID *uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("projectId")); raw != "" {
		id, err := httpx.ParseUUIDParam("projectId", raw)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		projectID = &id
	}
	var objectType *string
	if raw := strings.TrimSpace(r.URL.Query().Get("objectType")); raw != "" {
		objectType = &raw
	}
	rows, total, err := s.repo.ListMappings(r.Context(), scope, migdb.ListMappingsParams{
		Limit: limit, Offset: offset, ProjectID: projectID, ObjectType: objectType,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, mappingDTO(row))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createMapping(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "migration:write")
	if !ok {
		return
	}
	var req mappingReq
	key, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	v, err := req.validate()
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if !v.hasProject {
		httpx.WriteError(w, r, httpx.BadRequest("projectId wajib diisi"))
		return
	}
	row, err := s.repo.CreateMapping(r.Context(), scope, migdb.CreateMappingParams{
		OrganizationID: scope[0],
		ProjectID:      v.projectID,
		ObjectType:     v.objectType,
		SourceObject:   v.sourceObject,
		TargetObject:   v.targetObject,
		MappingConfig:  v.mappingConfig,
		IsActive:       v.active,
		CreatedBy:      actor,
	})
	if err != nil {
		writeMutationError(w, r, err, "objectType sudah dipetakan pada project ini")
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusCreated, row.RowVersion, mappingDTO(row))
}

func (s *Server) getMapping(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "migration:read")
	if !ok {
		return
	}
	id, err := httpx.ParsePathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.repo.GetMapping(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, readError(err, "migration object mapping tidak ditemukan"))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, row.RowVersion, mappingDTO(row))
}

func (s *Server) updateMapping(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "migration:write")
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
	var req mappingReq
	key, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	v, err := req.validate()
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.repo.UpdateMapping(r.Context(), scope, migdb.UpdateMappingParams{
		ID:            id,
		RowVersion:    ver,
		ObjectType:    v.objectType,
		SourceObject:  v.sourceObject,
		TargetObject:  v.targetObject,
		MappingConfig: v.mappingConfig,
		IsActive:      v.active,
		UpdatedBy:     &actor,
	})
	if err != nil {
		writeMutationError(w, r, err, "objectType sudah dipetakan pada project ini")
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusOK, row.RowVersion, mappingDTO(row))
}

func (s *Server) deleteMapping(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "migration:write")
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
	n, err := s.repo.DeleteMapping(r.Context(), scope, id, ver, actor)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "migration object mapping tidak ditemukan atau rowVersion usang"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- staging batches ---------------------------------------------------------

type batchReq struct {
	ProjectID    string `json:"projectId"`
	MappingID    string `json:"mappingId"`
	BatchNo      string `json:"batchNo,omitempty"`
	SourceFormat string `json:"sourceFormat,omitempty"`
}

func (req batchReq) validate() (uuid.UUID, uuid.UUID, string, string, error) {
	projID, err := httpx.ParseUUIDParam("projectId", req.ProjectID)
	if err != nil {
		return uuid.Nil, uuid.Nil, "", "", err
	}
	mapID, err := httpx.ParseUUIDParam("mappingId", req.MappingID)
	if err != nil {
		return uuid.Nil, uuid.Nil, "", "", err
	}
	batchNo := strings.TrimSpace(req.BatchNo)
	if batchNo == "" {
		batchNo = "MB-" + strings.ToUpper(uuid.NewString())
	}
	if len(batchNo) > 60 {
		return uuid.Nil, uuid.Nil, "", "", httpx.BadRequest("batchNo maks 60 karakter")
	}
	format, err := canonicalEnum(req.SourceFormat, "JSON", "JSON", "CSV")
	if err != nil {
		return uuid.Nil, uuid.Nil, "", "", httpx.BadRequest("sourceFormat harus JSON atau CSV")
	}
	return projID, mapID, batchNo, format, nil
}

func (s *Server) listBatches(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "migration:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var projectID *uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("projectId")); raw != "" {
		id, err := httpx.ParseUUIDParam("projectId", raw)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		projectID = &id
	}
	var statusPtr *string
	if raw := strings.TrimSpace(r.URL.Query().Get("status")); raw != "" {
		st, err := canonicalEnum(raw, "Uploaded", "Uploaded", "Validated", "Simulated", "Executed")
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("status harus Uploaded, Validated, Simulated, atau Executed"))
			return
		}
		statusPtr = &st
	}
	rows, total, err := s.repo.ListBatches(r.Context(), scope, migdb.ListBatchesParams{
		Limit: limit, Offset: offset, ProjectID: projectID, Status: statusPtr,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, batchDTO(row))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createBatch(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "migration:write")
	if !ok {
		return
	}
	var req batchReq
	key, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	projID, mapID, batchNo, format, err := req.validate()
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.repo.CreateBatch(r.Context(), scope, migdb.CreateBatchParams{
		OrganizationID: scope[0],
		ProjectID:      projID,
		MappingID:      mapID,
		BatchNo:        batchNo,
		Status:         "Uploaded",
		SourceFormat:   format,
		CreatedBy:      actor,
	})
	if err != nil {
		writeMutationError(w, r, err, "batchNo sudah digunakan")
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusCreated, row.RowVersion, batchDTO(row))
}

func (s *Server) getBatch(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "migration:read")
	if !ok {
		return
	}
	id, err := httpx.ParsePathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.repo.GetBatch(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, readError(err, "staging batch tidak ditemukan"))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, row.RowVersion, batchDTO(row))
}

type uploadRow struct {
	RowNo int32           `json:"rowNo,omitempty"`
	Data  json.RawMessage `json:"data"`
}

type uploadReq struct {
	Rows []uploadRow `json:"rows"`
}

func normalizeRowObject(raw json.RawMessage) ([]byte, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return nil, httpx.BadRequest("data baris wajib diisi")
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal([]byte(trimmed), &obj); err != nil || obj == nil {
		return nil, httpx.BadRequest("data baris harus berupa objek JSON")
	}
	return []byte(trimmed), nil
}

func (s *Server) beginRawIdempotent(w http.ResponseWriter, r *http.Request, scope []uuid.UUID, reqHash string) (string, func(), bool) {
	rawKey := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	var idemKey string
	if rawKey != "" {
		route := strings.TrimSpace(r.Pattern)
		if route == "" {
			route = r.Method + " " + r.URL.Path
		}
		idemKey = route + "|" + rawKey
	}
	sk := httpx.ScopeKey(scope)
	if s.idem == nil {
		return idemKey, func() {}, false
	}
	if s.idem.ReplayWithHash(w, sk, idemKey, reqHash) {
		return idemKey, func() {}, true
	}
	switch s.idem.ReserveWithHash(sk, idemKey, reqHash) {
	case httpx.ReserveCompleted:
		_ = s.idem.ReplayWithHash(w, sk, idemKey, reqHash)
		return idemKey, func() {}, true
	case httpx.ReserveHashMismatch:
		httpx.WriteError(w, r, httpx.Conflict("IDEMPOTENCY_KEY_REUSED", "Idempotency-Key reused with different request payload"))
		return idemKey, func() {}, true
	case httpx.ReserveInFlight:
		httpx.WriteError(w, r, httpx.Conflict("REQUEST_IN_PROGRESS", "Idempotency-Key sedang diproses"))
		return idemKey, func() {}, true
	default:
		return idemKey, func() { s.idem.Unreserve(sk, idemKey) }, false
	}
}

func (s *Server) uploadBatch(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "migration:write")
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
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxUploadBytes))
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			httpx.WriteError(w, r, &httpx.APIError{Status: http.StatusRequestEntityTooLarge, Code: "PAYLOAD_TOO_LARGE", Message: "request body exceeds 5 MiB limit"})
			return
		}
		httpx.WriteError(w, r, httpx.BadRequest("gagal membaca body upload"))
		return
	}
	reqHash := httpx.HashBody(body)
	key, release, done := s.beginRawIdempotent(w, r, scope, reqHash)
	if done {
		return
	}
	defer release()

	ct := strings.ToLower(r.Header.Get("Content-Type"))
	var format string
	var rows []repository.RowUpload
	if strings.Contains(ct, "text/csv") || strings.Contains(ct, "application/csv") {
		format = "CSV"
		rows, err = repository.ParseCSVRows(body)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest(err.Error()))
			return
		}
	} else {
		format = "JSON"
		var req uploadReq
		if err := json.Unmarshal(body, &req); err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("body JSON tidak valid"))
			return
		}
		if len(req.Rows) == 0 {
			httpx.WriteError(w, r, httpx.BadRequest("rows wajib diisi"))
			return
		}
		seen := map[int32]bool{}
		for i, row := range req.Rows {
			rowNo := row.RowNo
			if rowNo == 0 {
				rowNo = int32(i + 1)
			}
			if rowNo < 0 {
				httpx.WriteError(w, r, httpx.BadRequest("rowNo harus > 0"))
				return
			}
			if seen[rowNo] {
				httpx.WriteError(w, r, httpx.BadRequest("rowNo duplikat"))
				return
			}
			seen[rowNo] = true
			data, rerr := normalizeRowObject(row.Data)
			if rerr != nil {
				httpx.WriteError(w, r, rerr)
				return
			}
			rows = append(rows, repository.RowUpload{RowNo: rowNo, Data: data})
		}
	}
	if len(rows) > maxUploadRows {
		httpx.WriteError(w, r, httpx.BadRequest("maksimal 5000 baris per upload"))
		return
	}
	batch, err := s.repo.UploadRows(r.Context(), scope, id, ver, format, actor, rows)
	if err != nil {
		writeMutationError(w, r, err, "")
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusOK, batch.RowVersion, batchDTO(batch))
}

func (s *Server) validateBatch(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "migration:write")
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
	batch, err := s.repo.ValidateBatch(r.Context(), scope, id, ver, actor, httpx.CorrelationUUID(r))
	if err != nil {
		writeMutationError(w, r, err, "")
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusOK, batch.RowVersion, batchDTO(batch))
}

func (s *Server) simulateBatch(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "migration:write")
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
	batch, err := s.repo.SimulateBatch(r.Context(), scope, id, ver, actor)
	if err != nil {
		writeMutationError(w, r, err, "")
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusOK, batch.RowVersion, batchDTO(batch))
}

func (s *Server) executeBatch(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "migration:write")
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
	batch, err := s.repo.ExecuteBatch(r.Context(), scope, id, ver, actor, httpx.CorrelationUUID(r))
	if err != nil {
		writeMutationError(w, r, err, "")
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusOK, batch.RowVersion, batchDTO(batch))
}

func (s *Server) listErrors(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "migration:read")
	if !ok {
		return
	}
	id, err := httpx.ParsePathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var severity *string
	if raw := strings.TrimSpace(r.URL.Query().Get("severity")); raw != "" {
		sv, err := canonicalEnum(raw, "Error", "Error", "Warning")
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("severity harus Error atau Warning"))
			return
		}
		severity = &sv
	}
	rows, total, err := s.repo.ListErrors(r.Context(), scope, id, severity, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, readError(err, "staging batch tidak ditemukan"))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, errorDTO(row))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}
