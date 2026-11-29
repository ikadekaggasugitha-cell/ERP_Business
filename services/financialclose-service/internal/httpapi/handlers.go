package httpapi

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/financialclose-service/internal/fcldb"
	"github.com/sinergiinvestasiproperti/erp/services/financialclose-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

type Store interface {
	CreateTemplate(ctx context.Context, scope []uuid.UUID, arg fcldb.CreateChecklistTemplateParams, tasks []fcldb.CreateTaskTemplateParams) (fcldb.CreateChecklistTemplateRow, error)
	ListTemplates(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]fcldb.FclClosingChecklistTemplate, int64, error)
	CreateClosingRun(ctx context.Context, scope []uuid.UUID, arg fcldb.CreateClosingRunParams, templateID *uuid.UUID) (fcldb.CreateClosingRunRow, error)
	GetClosingRun(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (fcldb.FclClosingRun, []fcldb.FclClosingTask, error)
	ListClosingRuns(ctx context.Context, scope []uuid.UUID, status *string, limit, offset int32) ([]fcldb.FclClosingRun, int64, error)
	CompleteTask(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVer int32, actor uuid.UUID) (int32, error)
	RunFXRevaluationAndEmit(ctx context.Context, scope []uuid.UUID, runID uuid.UUID, positions []repository.FXPositionInput, corr uuid.UUID) (repository.FXRevaluationResult, error)
	TransitionClosingRunAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVer int32, targetStatus string, actor, corr uuid.UUID) (int32, error)
	UpsertPeriodStatus(ctx context.Context, scope []uuid.UUID, arg fcldb.UpsertPeriodStatusParams) (fcldb.UpsertPeriodStatusRow, error)
	ListPeriodStatuses(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]fcldb.FclPeriodStatus, int64, error)
	ListReopenings(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]fcldb.FclPeriodReopening, int64, error)
	RequestReopening(ctx context.Context, scope []uuid.UUID, arg fcldb.CreatePeriodReopeningParams) (fcldb.CreatePeriodReopeningRow, error)
	ApproveReopeningAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVer int32, approver, corr uuid.UUID) (int32, error)
}

type Server struct {
	repo Store
	idem *httpx.IdemStore
}

func NewServer(repo Store) *Server { return &Server{repo: repo, idem: httpx.NewIdemStore()} }

func (s *Server) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /closing-templates", s.listTemplates)
	mux.HandleFunc("POST /closing-templates", s.createTemplate)
	mux.HandleFunc("GET /closing-runs", s.listRuns)
	mux.HandleFunc("POST /closing-runs", s.createRun)
	mux.HandleFunc("GET /closing-runs/{id}", s.getRun)
	mux.HandleFunc("POST /closing-runs/{id}/fx-revaluation", s.fxRevaluation)
	mux.HandleFunc("POST /closing-runs/{id}/auto-reversals", s.autoReversals)
	mux.HandleFunc("POST /closing-runs/{id}/verify-subledgers", s.verifySubledgers)
	mux.HandleFunc("POST /closing-runs/{id}/close", func(w http.ResponseWriter, r *http.Request) { s.transitionRun(w, r, "Closed") })
	mux.HandleFunc("POST /closing-runs/{id}/lock", func(w http.ResponseWriter, r *http.Request) { s.transitionRun(w, r, "Locked") })
	mux.HandleFunc("POST /closing-tasks/{id}/complete", s.completeTask)
	mux.HandleFunc("GET /period-statuses", s.listPeriodStatuses)
	mux.HandleFunc("PUT /period-statuses", s.upsertPeriodStatus)
	mux.HandleFunc("GET /period-reopenings", s.listReopenings)
	mux.HandleFunc("POST /period-reopenings", s.requestReopening)
	mux.HandleFunc("POST /period-reopenings/{id}/approve", s.approveReopening)
}

func beginIdemOptional(w http.ResponseWriter, r *http.Request, idem *httpx.IdemStore, scope []uuid.UUID, dst any) (string, string, func(), bool) {
	if dst == nil {
		var empty map[string]any
		dst = &empty
	}
	if r.Body == nil {
		r.Body = io.NopCloser(strings.NewReader("{}"))
	} else {
		raw, err := io.ReadAll(io.LimitReader(r.Body, (1<<20)+1))
		if err == nil && len(bytes.TrimSpace(raw)) == 0 {
			r.Body = io.NopCloser(strings.NewReader("{}"))
		} else {
			r.Body = io.NopCloser(bytes.NewReader(raw))
		}
	}
	return httpx.BeginIdempotent(w, r, idem, scope, dst)
}

func requireRead(w http.ResponseWriter, r *http.Request) ([]uuid.UUID, bool) {
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return nil, false
	}
	if err := httpx.RequirePermission(r, "financialclose:read"); err != nil {
		httpx.WriteError(w, r, err)
		return nil, false
	}
	return scope, true
}

func requireWrite(w http.ResponseWriter, r *http.Request) ([]uuid.UUID, uuid.UUID, bool) {
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return nil, uuid.Nil, false
	}
	user, err := httpx.RequireUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return nil, uuid.Nil, false
	}
	if err := httpx.RequirePermission(r, "financialclose:write"); err != nil {
		httpx.WriteError(w, r, err)
		return nil, uuid.Nil, false
	}
	return scope, user, true
}
