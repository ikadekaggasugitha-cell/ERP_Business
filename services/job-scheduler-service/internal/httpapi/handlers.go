package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/job-scheduler-service/internal/jobdb"
	"github.com/sinergiinvestasiproperti/erp/services/job-scheduler-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

type Store interface {
	CreateDefinition(ctx context.Context, scope []uuid.UUID, arg jobdb.CreateDefinitionParams, sched *jobdb.UpsertScheduleParams) (jobdb.JobJobDefinition, *jobdb.JobJobSchedule, error)
	GetDefinition(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (jobdb.JobJobDefinition, *jobdb.JobJobSchedule, error)
	ListDefinitions(ctx context.Context, scope []uuid.UUID, arg jobdb.ListDefinitionsParams) ([]jobdb.JobJobDefinition, map[uuid.UUID]jobdb.JobJobSchedule, int64, error)
	UpdateDefinition(ctx context.Context, scope []uuid.UUID, arg jobdb.UpdateDefinitionParams, sched *jobdb.UpsertScheduleParams) (jobdb.JobJobDefinition, *jobdb.JobJobSchedule, error)
	DeleteDefinition(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVersion int32, actor uuid.UUID) (int64, error)

	CreateRun(ctx context.Context, scope []uuid.UUID, arg jobdb.CreateRunParams) (jobdb.JobJobRun, error)
	GetRun(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (jobdb.JobJobRun, error)
	ListRuns(ctx context.Context, scope []uuid.UUID, arg jobdb.ListRunsParams) ([]jobdb.JobJobRun, int64, error)
	TriggerRun(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVersion int32, actor, corr uuid.UUID) (repository.RunMutation, error)
	CompleteRun(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVersion int32, actor, corr uuid.UUID, summary []byte) (repository.RunMutation, error)
	FailRun(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVersion int32, actor, corr uuid.UUID, errMsg string) (repository.RunMutation, error)
	CancelRun(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVersion int32, actor, corr uuid.UUID, reason *string) (repository.RunMutation, error)
	ListRunLogs(ctx context.Context, scope []uuid.UUID, runID uuid.UUID, limit, offset int32) ([]jobdb.JobJobRunLog, error)

	CreateNumberRange(ctx context.Context, scope []uuid.UUID, objArg jobdb.CreateNumberRangeObjectParams, intervals []jobdb.CreateNumberRangeIntervalParams) (jobdb.JobNumberRangeObject, []jobdb.JobNumberRangeInterval, error)
	GetNumberRange(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (jobdb.JobNumberRangeObject, []jobdb.JobNumberRangeInterval, error)
	ListNumberRanges(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]jobdb.JobNumberRangeObject, map[uuid.UUID][]jobdb.JobNumberRangeInterval, int64, error)
	UpdateNumberRange(ctx context.Context, scope []uuid.UUID, arg jobdb.UpdateNumberRangeObjectParams) (jobdb.JobNumberRangeObject, []jobdb.JobNumberRangeInterval, error)
	DeleteNumberRange(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVersion int32, actor uuid.UUID) (int64, error)
	NextNumber(ctx context.Context, scope []uuid.UUID, objectID uuid.UUID, expectedVersion int32, companyCode string, fiscalYear int32, actor uuid.UUID) (repository.NextNumberResult, error)
}

type Server struct {
	repo Store
	idem *httpx.IdemStore
}

func NewServer(repo Store) *Server {
	return &Server{repo: repo, idem: httpx.NewIdemStore()}
}

func (s *Server) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /job-definitions", s.listDefinitions)
	mux.HandleFunc("POST /job-definitions", s.createDefinition)
	mux.HandleFunc("GET /job-definitions/{id}", s.getDefinition)
	mux.HandleFunc("PUT /job-definitions/{id}", s.updateDefinition)
	mux.HandleFunc("DELETE /job-definitions/{id}", s.deleteDefinition)

	mux.HandleFunc("GET /job-runs", s.listRuns)
	mux.HandleFunc("POST /job-runs", s.createRun)
	mux.HandleFunc("GET /job-runs/{id}", s.getRun)
	mux.HandleFunc("POST /job-runs/{id}/trigger", s.triggerRun)
	mux.HandleFunc("POST /job-runs/{id}/complete", s.completeRun)
	mux.HandleFunc("POST /job-runs/{id}/fail", s.failRun)
	mux.HandleFunc("POST /job-runs/{id}/cancel", s.cancelRun)
	mux.HandleFunc("GET /job-runs/{id}/logs", s.listRunLogs)

	mux.HandleFunc("GET /number-ranges", s.listNumberRanges)
	mux.HandleFunc("POST /number-ranges", s.createNumberRange)
	mux.HandleFunc("GET /number-ranges/{id}", s.getNumberRange)
	mux.HandleFunc("PUT /number-ranges/{id}", s.updateNumberRange)
	mux.HandleFunc("DELETE /number-ranges/{id}", s.deleteNumberRange)
	mux.HandleFunc("POST /number-ranges/{id}/next", s.nextNumber)
}

// ---- DTOs ------------------------------------------------------------------

func tsPtr(t pgtype.Timestamptz) any {
	if !t.Valid {
		return nil
	}
	return t.Time.UTC()
}

func jsonObj(b []byte) json.RawMessage {
	if len(b) == 0 || !json.Valid(b) {
		return json.RawMessage(`{}`)
	}
	return json.RawMessage(b)
}

func jsonNullable(b []byte) any {
	if len(b) == 0 || !json.Valid(b) {
		return nil
	}
	return json.RawMessage(b)
}

func scheduleDTO(s jobdb.JobJobSchedule) map[string]any {
	return map[string]any{
		"id":              s.ID,
		"jobDefinitionId": s.JobDefinitionID,
		"cronExpression":  s.CronExpression,
		"timeZone":        s.TimeZone,
		"nextRunAt":       tsPtr(s.NextRunAt),
		"lastRunAt":       tsPtr(s.LastRunAt),
		"isActive":        s.IsActive,
		"createdAt":       s.CreatedAt.Time,
		"createdBy":       s.CreatedBy,
		"updatedAt":       s.UpdatedAt.Time,
		"updatedBy":       s.UpdatedBy,
		"rowVersion":      s.RowVersion,
	}
}

func definitionDTO(d jobdb.JobJobDefinition, sched *jobdb.JobJobSchedule) map[string]any {
	m := map[string]any{
		"id":               d.ID,
		"organizationId":   d.OrganizationID,
		"code":             d.Code,
		"name":             d.Name,
		"jobType":          d.JobType,
		"description":      d.Description,
		"parametersSchema": jsonObj(d.ParametersSchema),
		"isActive":         d.IsActive,
		"createdAt":        d.CreatedAt.Time,
		"createdBy":        d.CreatedBy,
		"updatedAt":        d.UpdatedAt.Time,
		"updatedBy":        d.UpdatedBy,
		"rowVersion":       d.RowVersion,
	}
	if sched != nil {
		m["schedule"] = scheduleDTO(*sched)
	}
	return m
}

func runDTO(r jobdb.JobJobRun) map[string]any {
	return map[string]any{
		"id":              r.ID,
		"organizationId":  r.OrganizationID,
		"jobDefinitionId": r.JobDefinitionID,
		"runNo":           r.RunNo,
		"status":          r.Status,
		"triggerMode":     r.TriggerMode,
		"parameters":      jsonObj(r.Parameters),
		"resultSummary":   jsonNullable(r.ResultSummary),
		"errorMessage":    r.ErrorMessage,
		"triggeredBy":     r.TriggeredBy,
		"startedAt":       tsPtr(r.StartedAt),
		"finishedAt":      tsPtr(r.FinishedAt),
		"createdAt":       r.CreatedAt.Time,
		"createdBy":       r.CreatedBy,
		"updatedAt":       r.UpdatedAt.Time,
		"updatedBy":       r.UpdatedBy,
		"rowVersion":      r.RowVersion,
	}
}

func runLogDTO(l jobdb.JobJobRunLog) map[string]any {
	return map[string]any{
		"id":             l.ID,
		"organizationId": l.OrganizationID,
		"jobRunId":       l.JobRunID,
		"level":          l.Level,
		"message":        l.Message,
		"loggedAt":       l.LoggedAt.Time,
		"createdAt":      l.CreatedAt.Time,
		"createdBy":      l.CreatedBy,
	}
}

func intervalDTO(iv jobdb.JobNumberRangeInterval) map[string]any {
	return map[string]any{
		"id":             iv.ID,
		"organizationId": iv.OrganizationID,
		"objectId":       iv.ObjectID,
		"companyCode":    iv.CompanyCode,
		"fiscalYear":     iv.FiscalYear,
		"numberFrom":     iv.NumberFrom,
		"numberTo":       iv.NumberTo,
		"currentNumber":  iv.CurrentNumber,
		"isActive":       iv.IsActive,
		"createdAt":      iv.CreatedAt.Time,
		"createdBy":      iv.CreatedBy,
		"updatedAt":      iv.UpdatedAt.Time,
		"updatedBy":      iv.UpdatedBy,
		"rowVersion":     iv.RowVersion,
	}
}

func numberRangeDTO(obj jobdb.JobNumberRangeObject, intervals []jobdb.JobNumberRangeInterval) map[string]any {
	out := make([]map[string]any, 0, len(intervals))
	for _, iv := range intervals {
		out = append(out, intervalDTO(iv))
	}
	return map[string]any{
		"id":             obj.ID,
		"organizationId": obj.OrganizationID,
		"objectCode":     obj.ObjectCode,
		"name":           obj.Name,
		"description":    obj.Description,
		"prefix":         obj.Prefix,
		"suffix":         obj.Suffix,
		"padding":        obj.Padding,
		"isActive":       obj.IsActive,
		"createdAt":      obj.CreatedAt.Time,
		"createdBy":      obj.CreatedBy,
		"updatedAt":      obj.UpdatedAt.Time,
		"updatedBy":      obj.UpdatedBy,
		"rowVersion":     obj.RowVersion,
		"intervals":      out,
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

func normalizeRunStatus(raw string) string {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "SCHEDULED":
		return "Scheduled"
	case "RUNNING":
		return "Running"
	case "COMPLETED":
		return "Completed"
	case "FAILED":
		return "Failed"
	case "CANCELLED", "CANCELED":
		return "Cancelled"
	}
	return strings.TrimSpace(raw)
}

func parseTimestamp(field, raw string) (pgtype.Timestamptz, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return pgtype.Timestamptz{}, nil
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return pgtype.Timestamptz{}, httpx.BadRequest(field + " harus berformat RFC3339")
	}
	return pgtype.Timestamptz{Time: t, Valid: true}, nil
}

// ---- job definitions -------------------------------------------------------

type scheduleReq struct {
	CronExpression string  `json:"cronExpression"`
	TimeZone       string  `json:"timeZone,omitempty"`
	NextRunAt      *string `json:"nextRunAt,omitempty"`
	IsActive       *bool   `json:"isActive,omitempty"`
}

type definitionReq struct {
	Code             string          `json:"code"`
	Name             string          `json:"name"`
	JobType          string          `json:"jobType"`
	Description      string          `json:"description,omitempty"`
	ParametersSchema json.RawMessage `json:"parametersSchema,omitempty"`
	IsActive         *bool           `json:"isActive,omitempty"`
	Schedule         *scheduleReq    `json:"schedule,omitempty"`
}

type scheduleValues struct {
	cron      string
	tz        string
	nextRunAt pgtype.Timestamptz
	active    bool
}

type definitionValues struct {
	code        string
	name        string
	jobType     string
	description string
	schema      []byte
	active      bool
	schedule    *scheduleValues
}

func (req definitionReq) validate() (definitionValues, error) {
	var v definitionValues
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
	v.jobType = strings.TrimSpace(req.JobType)
	if v.jobType == "" {
		return v, httpx.BadRequest("jobType wajib diisi")
	}
	if len(v.jobType) > 60 {
		return v, httpx.BadRequest("jobType maks 60 karakter")
	}
	v.description = strings.TrimSpace(req.Description)
	schema := httpx.RawJSONOrEmptyObj(req.ParametersSchema)
	if !json.Valid(schema) {
		return v, httpx.BadRequest("parametersSchema bukan JSON yang valid")
	}
	v.schema = schema
	v.active = true
	if req.IsActive != nil {
		v.active = *req.IsActive
	}
	if req.Schedule != nil {
		sv := &scheduleValues{
			cron:   strings.TrimSpace(req.Schedule.CronExpression),
			tz:     httpx.DefaultString(req.Schedule.TimeZone, "UTC"),
			active: true,
		}
		if sv.cron == "" {
			return v, httpx.BadRequest("schedule.cronExpression wajib diisi")
		}
		if len(sv.cron) > 100 {
			return v, httpx.BadRequest("schedule.cronExpression maks 100 karakter")
		}
		if len(sv.tz) > 60 {
			return v, httpx.BadRequest("schedule.timeZone maks 60 karakter")
		}
		if req.Schedule.NextRunAt != nil {
			ts, err := parseTimestamp("schedule.nextRunAt", *req.Schedule.NextRunAt)
			if err != nil {
				return v, err
			}
			sv.nextRunAt = ts
		}
		if req.Schedule.IsActive != nil {
			sv.active = *req.Schedule.IsActive
		}
		v.schedule = sv
	}
	return v, nil
}

func (v definitionValues) scheduleParams(actor uuid.UUID) *jobdb.UpsertScheduleParams {
	if v.schedule == nil {
		return nil
	}
	return &jobdb.UpsertScheduleParams{
		CronExpression: v.schedule.cron,
		TimeZone:       v.schedule.tz,
		NextRunAt:      v.schedule.nextRunAt,
		IsActive:       v.schedule.active,
		CreatedBy:      actor,
	}
}

func (s *Server) listDefinitions(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "job:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var jobType *string
	if raw := strings.TrimSpace(r.URL.Query().Get("jobType")); raw != "" {
		jobType = &raw
	}
	var active *bool
	if raw := strings.TrimSpace(r.URL.Query().Get("isActive")); raw != "" {
		b, err := strconv.ParseBool(raw)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("isActive harus true atau false"))
			return
		}
		active = &b
	}
	defs, schedules, total, err := s.repo.ListDefinitions(r.Context(), scope, jobdb.ListDefinitionsParams{
		Limit: limit, Offset: offset, JobType: jobType, IsActive: active,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(defs))
	for _, def := range defs {
		var sched *jobdb.JobJobSchedule
		if row, ok := schedules[def.ID]; ok {
			cp := row
			sched = &cp
		}
		out = append(out, definitionDTO(def, sched))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createDefinition(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "job:write")
	if !ok {
		return
	}
	var req definitionReq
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
	def, sched, err := s.repo.CreateDefinition(r.Context(), scope, jobdb.CreateDefinitionParams{
		OrganizationID:   scope[0],
		Code:             v.code,
		Name:             v.name,
		JobType:          v.jobType,
		Description:      v.description,
		ParametersSchema: v.schema,
		IsActive:         v.active,
		CreatedBy:        actor,
	}, v.scheduleParams(actor))
	if err != nil {
		httpx.WriteError(w, r, mutationError(err, "kode job definition sudah digunakan"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusCreated, def.RowVersion, definitionDTO(def, sched))
}

func (s *Server) getDefinition(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "job:read")
	if !ok {
		return
	}
	id, err := httpx.ParsePathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	def, sched, err := s.repo.GetDefinition(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, readError(err, "job definition tidak ditemukan"))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, def.RowVersion, definitionDTO(def, sched))
}

func (s *Server) updateDefinition(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "job:write")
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
	var req definitionReq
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
	def, sched, err := s.repo.UpdateDefinition(r.Context(), scope, jobdb.UpdateDefinitionParams{
		ID:               id,
		RowVersion:       ver,
		Code:             v.code,
		Name:             v.name,
		JobType:          v.jobType,
		Description:      v.description,
		ParametersSchema: v.schema,
		IsActive:         v.active,
		UpdatedBy:        &actor,
	}, v.scheduleParams(actor))
	if err != nil {
		httpx.WriteError(w, r, mutationError(err, "kode job definition sudah digunakan"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusOK, def.RowVersion, definitionDTO(def, sched))
}

func (s *Server) deleteDefinition(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "job:write")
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
	n, err := s.repo.DeleteDefinition(r.Context(), scope, id, ver, actor)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "job definition tidak ditemukan atau rowVersion usang"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- job runs --------------------------------------------------------------

type runReq struct {
	JobDefinitionID string          `json:"jobDefinitionId"`
	RunNo           string          `json:"runNo,omitempty"`
	TriggerMode     string          `json:"triggerMode,omitempty"`
	Parameters      json.RawMessage `json:"parameters,omitempty"`
}

type runValues struct {
	defID       uuid.UUID
	runNo       string
	triggerMode string
	params      json.RawMessage
}

func (req runReq) validate() (runValues, error) {
	var v runValues
	defID, err := httpx.ParseUUIDParam("jobDefinitionId", req.JobDefinitionID)
	if err != nil {
		return v, err
	}
	v.defID = defID
	v.runNo = strings.TrimSpace(req.RunNo)
	if v.runNo == "" {
		v.runNo = "RUN-" + strings.ToUpper(uuid.NewString())
	}
	if len(v.runNo) > 60 {
		return v, httpx.BadRequest("runNo maks 60 karakter")
	}
	switch strings.ToUpper(strings.TrimSpace(req.TriggerMode)) {
	case "", "MANUAL":
		v.triggerMode = "Manual"
	case "SCHEDULED":
		v.triggerMode = "Scheduled"
	default:
		return v, httpx.BadRequest("triggerMode harus Manual atau Scheduled")
	}
	params := httpx.RawJSONOrEmptyObj(req.Parameters)
	if !json.Valid(params) {
		return v, httpx.BadRequest("parameters bukan JSON yang valid")
	}
	v.params = params
	return v, nil
}

func (s *Server) listRuns(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "job:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var statusPtr *string
	if raw := normalizeRunStatus(r.URL.Query().Get("status")); raw != "" {
		statusPtr = &raw
	}
	var defPtr *uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("jobDefinitionId")); raw != "" {
		id, err := httpx.ParseUUIDParam("jobDefinitionId", raw)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		defPtr = &id
	}
	rows, total, err := s.repo.ListRuns(r.Context(), scope, jobdb.ListRunsParams{
		Limit: limit, Offset: offset, Status: statusPtr, JobDefinitionID: defPtr,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, runDTO(row))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createRun(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "job:write")
	if !ok {
		return
	}
	var req runReq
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
	row, err := s.repo.CreateRun(r.Context(), scope, jobdb.CreateRunParams{
		OrganizationID:  scope[0],
		JobDefinitionID: v.defID,
		RunNo:           v.runNo,
		Status:          "Scheduled",
		TriggerMode:     v.triggerMode,
		Parameters:      v.params,
		CreatedBy:       actor,
	})
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrDefinitionInactive):
			httpx.WriteError(w, r, httpx.Conflict("INVALID_STATE", "job definition nonaktif"))
		case errors.Is(err, pgx.ErrNoRows):
			httpx.WriteError(w, r, httpx.NotFound("job definition tidak ditemukan"))
		default:
			httpx.WriteError(w, r, httpx.MapDBError(err, "runNo sudah digunakan"))
		}
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusCreated, row.RowVersion, runDTO(row))
}

func (s *Server) getRun(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "job:read")
	if !ok {
		return
	}
	id, err := httpx.ParsePathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.repo.GetRun(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, readError(err, "job run tidak ditemukan"))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, row.RowVersion, runDTO(row))
}

func (s *Server) triggerRun(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "job:write")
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
	run, err := s.repo.GetRun(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, readError(err, "job run tidak ditemukan"))
		return
	}
	if run.RowVersion != ver {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "job run rowVersion usang"))
		return
	}
	if run.Status != "Scheduled" {
		httpx.WriteError(w, r, httpx.Conflict("INVALID_STATE", "hanya job run Scheduled yang dapat dipicu"))
		return
	}
	res, err := s.repo.TriggerRun(r.Context(), scope, id, ver, actor, httpx.CorrelationUUID(r))
	if err != nil {
		httpx.WriteError(w, r, mutationError(err, ""))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusOK, res.Run.RowVersion, runDTO(res.Run))
}

func (s *Server) completeRun(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "job:write")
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
	var req struct {
		ResultSummary json.RawMessage `json:"resultSummary,omitempty"`
	}
	key, reqHash, release, done := httpx.BeginIdempotentOptional(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	run, err := s.repo.GetRun(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, readError(err, "job run tidak ditemukan"))
		return
	}
	if run.RowVersion != ver {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "job run rowVersion usang"))
		return
	}
	if run.Status != "Running" {
		httpx.WriteError(w, r, httpx.Conflict("INVALID_STATE", "hanya job run Running yang dapat diselesaikan"))
		return
	}
	summary := httpx.RawJSONOrEmptyObj(req.ResultSummary)
	if !json.Valid(summary) {
		httpx.WriteError(w, r, httpx.BadRequest("resultSummary bukan JSON yang valid"))
		return
	}
	res, err := s.repo.CompleteRun(r.Context(), scope, id, ver, actor, httpx.CorrelationUUID(r), summary)
	if err != nil {
		httpx.WriteError(w, r, mutationError(err, ""))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusOK, res.Run.RowVersion, runDTO(res.Run))
}

func (s *Server) failRun(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "job:write")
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
	var req struct {
		ErrorMessage string `json:"errorMessage"`
	}
	key, reqHash, release, done := httpx.BeginIdempotentOptional(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	run, err := s.repo.GetRun(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, readError(err, "job run tidak ditemukan"))
		return
	}
	if run.RowVersion != ver {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "job run rowVersion usang"))
		return
	}
	if run.Status != "Running" {
		httpx.WriteError(w, r, httpx.Conflict("INVALID_STATE", "hanya job run Running yang dapat ditandai gagal"))
		return
	}
	msg := strings.TrimSpace(req.ErrorMessage)
	if msg == "" {
		httpx.WriteError(w, r, httpx.BadRequest("errorMessage wajib diisi"))
		return
	}
	res, err := s.repo.FailRun(r.Context(), scope, id, ver, actor, httpx.CorrelationUUID(r), msg)
	if err != nil {
		httpx.WriteError(w, r, mutationError(err, ""))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusOK, res.Run.RowVersion, runDTO(res.Run))
}

func (s *Server) cancelRun(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "job:write")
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
	var req struct {
		Reason string `json:"reason,omitempty"`
	}
	key, reqHash, release, done := httpx.BeginIdempotentOptional(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	run, err := s.repo.GetRun(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, readError(err, "job run tidak ditemukan"))
		return
	}
	if run.RowVersion != ver {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "job run rowVersion usang"))
		return
	}
	if run.Status != "Scheduled" && run.Status != "Running" {
		httpx.WriteError(w, r, httpx.Conflict("INVALID_STATE", "hanya job run Scheduled/Running yang dapat dibatalkan"))
		return
	}
	var reason *string
	if raw := strings.TrimSpace(req.Reason); raw != "" {
		reason = &raw
	}
	res, err := s.repo.CancelRun(r.Context(), scope, id, ver, actor, httpx.CorrelationUUID(r), reason)
	if err != nil {
		httpx.WriteError(w, r, mutationError(err, ""))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusOK, res.Run.RowVersion, runDTO(res.Run))
}

func (s *Server) listRunLogs(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "job:read")
	if !ok {
		return
	}
	id, err := httpx.ParsePathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, err := s.repo.ListRunLogs(r.Context(), scope, id, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, readError(err, "job run tidak ditemukan"))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, runLogDTO(row))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), len(out)),
	})
}

// ---- number ranges ---------------------------------------------------------

type intervalReq struct {
	CompanyCode string `json:"companyCode,omitempty"`
	FiscalYear  int32  `json:"fiscalYear,omitempty"`
	NumberFrom  int64  `json:"numberFrom"`
	NumberTo    int64  `json:"numberTo"`
	IsActive    *bool  `json:"isActive,omitempty"`
}

type numberRangeReq struct {
	ObjectCode  string        `json:"objectCode"`
	Name        string        `json:"name"`
	Description string        `json:"description,omitempty"`
	Prefix      string        `json:"prefix,omitempty"`
	Suffix      string        `json:"suffix,omitempty"`
	Padding     *int32        `json:"padding,omitempty"`
	IsActive    *bool         `json:"isActive,omitempty"`
	Intervals   []intervalReq `json:"intervals,omitempty"`
}

type rangeValues struct {
	objectCode  string
	name        string
	description string
	prefix      string
	suffix      string
	padding     int32
	active      bool
	intervals   []jobdb.CreateNumberRangeIntervalParams
}

func (req numberRangeReq) validate(creating bool) (rangeValues, error) {
	var v rangeValues
	v.objectCode = strings.TrimSpace(req.ObjectCode)
	if v.objectCode == "" {
		return v, httpx.BadRequest("objectCode wajib diisi")
	}
	if len(v.objectCode) > 60 {
		return v, httpx.BadRequest("objectCode maks 60 karakter")
	}
	v.name = strings.TrimSpace(req.Name)
	if v.name == "" {
		return v, httpx.BadRequest("name wajib diisi")
	}
	if len(v.name) > 200 {
		return v, httpx.BadRequest("name maks 200 karakter")
	}
	v.description = strings.TrimSpace(req.Description)
	v.prefix = strings.TrimSpace(req.Prefix)
	if len(v.prefix) > 30 {
		return v, httpx.BadRequest("prefix maks 30 karakter")
	}
	v.suffix = strings.TrimSpace(req.Suffix)
	if len(v.suffix) > 30 {
		return v, httpx.BadRequest("suffix maks 30 karakter")
	}
	v.padding = 6
	if req.Padding != nil {
		v.padding = *req.Padding
	}
	if v.padding < 0 || v.padding > 20 {
		return v, httpx.BadRequest("padding harus antara 0 dan 20")
	}
	v.active = true
	if req.IsActive != nil {
		v.active = *req.IsActive
	}
	if creating {
		if len(req.Intervals) == 0 {
			return v, httpx.BadRequest("intervals minimal 1")
		}
		seen := map[string]bool{}
		for _, iv := range req.Intervals {
			cc := strings.TrimSpace(iv.CompanyCode)
			if len(cc) > 20 {
				return v, httpx.BadRequest("companyCode maks 20 karakter")
			}
			if iv.FiscalYear < 0 {
				return v, httpx.BadRequest("fiscalYear tidak boleh negatif")
			}
			if iv.NumberFrom <= 0 {
				return v, httpx.BadRequest("numberFrom harus lebih dari 0")
			}
			if iv.NumberTo < iv.NumberFrom {
				return v, httpx.BadRequest("numberTo harus lebih dari atau sama dengan numberFrom")
			}
			key := cc + "|" + strconv.FormatInt(int64(iv.FiscalYear), 10)
			if seen[key] {
				return v, httpx.BadRequest("interval companyCode/fiscalYear duplikat")
			}
			seen[key] = true
			active := true
			if iv.IsActive != nil {
				active = *iv.IsActive
			}
			v.intervals = append(v.intervals, jobdb.CreateNumberRangeIntervalParams{
				CompanyCode:   cc,
				FiscalYear:    iv.FiscalYear,
				NumberFrom:    iv.NumberFrom,
				NumberTo:      iv.NumberTo,
				CurrentNumber: iv.NumberFrom - 1,
				IsActive:      active,
			})
		}
	}
	return v, nil
}

func (s *Server) listNumberRanges(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "numberrange:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	objs, intervals, total, err := s.repo.ListNumberRanges(r.Context(), scope, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(objs))
	for _, obj := range objs {
		out = append(out, numberRangeDTO(obj, intervals[obj.ID]))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createNumberRange(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "numberrange:write")
	if !ok {
		return
	}
	var req numberRangeReq
	key, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	v, err := req.validate(true)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	obj, intervals, err := s.repo.CreateNumberRange(r.Context(), scope, jobdb.CreateNumberRangeObjectParams{
		OrganizationID: scope[0],
		ObjectCode:     v.objectCode,
		Name:           v.name,
		Description:    v.description,
		Prefix:         v.prefix,
		Suffix:         v.suffix,
		Padding:        v.padding,
		IsActive:       v.active,
		CreatedBy:      actor,
	}, v.intervals)
	if err != nil {
		httpx.WriteError(w, r, mutationError(err, "objectCode number range sudah digunakan"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusCreated, obj.RowVersion, numberRangeDTO(obj, intervals))
}

func (s *Server) getNumberRange(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "numberrange:read")
	if !ok {
		return
	}
	id, err := httpx.ParsePathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	obj, intervals, err := s.repo.GetNumberRange(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, readError(err, "number range tidak ditemukan"))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, obj.RowVersion, numberRangeDTO(obj, intervals))
}

func (s *Server) updateNumberRange(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "numberrange:write")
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
	var req numberRangeReq
	key, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	v, err := req.validate(false)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	obj, intervals, err := s.repo.UpdateNumberRange(r.Context(), scope, jobdb.UpdateNumberRangeObjectParams{
		ID:          id,
		RowVersion:  ver,
		ObjectCode:  v.objectCode,
		Name:        v.name,
		Description: v.description,
		Prefix:      v.prefix,
		Suffix:      v.suffix,
		Padding:     v.padding,
		IsActive:    v.active,
		UpdatedBy:   &actor,
	})
	if err != nil {
		httpx.WriteError(w, r, mutationError(err, "objectCode number range sudah digunakan"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusOK, obj.RowVersion, numberRangeDTO(obj, intervals))
}

func (s *Server) deleteNumberRange(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "numberrange:write")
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
	n, err := s.repo.DeleteNumberRange(r.Context(), scope, id, ver, actor)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "number range tidak ditemukan atau rowVersion usang"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) nextNumber(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "numberrange:write")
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
	var req struct {
		CompanyCode string `json:"companyCode,omitempty"`
		FiscalYear  int32  `json:"fiscalYear,omitempty"`
	}
	key, reqHash, release, done := httpx.BeginIdempotentOptional(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	cc := strings.TrimSpace(req.CompanyCode)
	if len(cc) > 20 {
		httpx.WriteError(w, r, httpx.BadRequest("companyCode maks 20 karakter"))
		return
	}
	if req.FiscalYear < 0 {
		httpx.WriteError(w, r, httpx.BadRequest("fiscalYear tidak boleh negatif"))
		return
	}
	res, err := s.repo.NextNumber(r.Context(), scope, id, ver, cc, req.FiscalYear, actor)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrNumberRangeVersionConflict):
			httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "number range rowVersion usang"))
		case errors.Is(err, repository.ErrNumberRangeInactive):
			httpx.WriteError(w, r, httpx.Conflict("INVALID_STATE", "number range nonaktif"))
		case errors.Is(err, repository.ErrIntervalNotFound):
			httpx.WriteError(w, r, httpx.NotFound("interval number range untuk companyCode/fiscalYear tersebut tidak ditemukan"))
		case errors.Is(err, repository.ErrNumberRangeExhausted):
			httpx.WriteError(w, r, httpx.Conflict("NUMBER_RANGE_EXHAUSTED", "number range habis"))
		case errors.Is(err, pgx.ErrNoRows):
			httpx.WriteError(w, r, httpx.NotFound("number range tidak ditemukan"))
		default:
			httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		}
		return
	}
	dto := map[string]any{
		"objectId":           res.Object.ID,
		"objectCode":         res.Object.ObjectCode,
		"companyCode":        cc,
		"fiscalYear":         req.FiscalYear,
		"number":             res.Interval.CurrentNumber,
		"formattedNumber":    res.Formatted,
		"numberFrom":         res.Interval.NumberFrom,
		"numberTo":           res.Interval.NumberTo,
		"intervalId":         res.Interval.ID,
		"intervalRowVersion": res.Interval.RowVersion,
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusOK, res.Object.RowVersion, dto)
}
