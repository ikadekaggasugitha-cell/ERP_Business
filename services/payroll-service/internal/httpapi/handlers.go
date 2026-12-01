package httpapi

import (
	"context"
	"math/big"
	"net/http"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/payroll-service/internal/calc"
	"github.com/sinergiinvestasiproperti/erp/services/payroll-service/internal/payrolldb"
	"github.com/sinergiinvestasiproperti/erp/services/payroll-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

// Store abstracts payroll persistence for unit tests.
type Store interface {
	CreateRun(ctx context.Context, scope []uuid.UUID, orgID uuid.UUID, runNo string, month, year int32, corrID, createdBy uuid.UUID) (repository.PayrollRunDetail, error)
	GetByID(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (repository.PayrollRunDetail, error)
	ListWithCount(ctx context.Context, scope []uuid.UUID, status *string, limit, offset int32) ([]payrolldb.ListPayrollRunsRow, int64, error)
	CalculateAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, version int32, summaryGross *big.Rat, employees []calc.EmployeeInput, updatedBy uuid.UUID) (repository.PayrollRunDetail, error)
	ApproveAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, version int32, updatedBy, corrID uuid.UUID) (repository.PayrollRunDetail, error)
	PostAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, version int32, glJournalRef string, updatedBy, corrID uuid.UUID) (repository.PayrollRunDetail, error)
	DeleteDraft(ctx context.Context, scope []uuid.UUID, id uuid.UUID, version int32, updatedBy uuid.UUID) error
}

type Handler struct {
	store Store
	idem  *httpx.IdemStore
}

func NewRouter(store Store, metrics *httpx.Metrics, checks ...httpx.ReadinessCheck) http.Handler {
	h := &Handler{store: store, idem: httpx.NewIdemStore()}
	if metrics == nil {
		metrics = httpx.NewMetrics("payroll-service")
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "payroll-service"})
	})
	mux.HandleFunc("GET /readyz", httpx.ReadinessHandler("payroll-service", checks...))
	mux.HandleFunc("GET /metrics", metrics.Handler())

	mux.HandleFunc("POST /payroll-runs", h.handleCreateRun)
	mux.HandleFunc("GET /payroll-runs", h.handleListRuns)
	mux.HandleFunc("GET /payroll-runs/{id}", h.handleGetRun)
	mux.HandleFunc("GET /payroll-runs/{id}/export/bank-csv", h.handleExportBankCSV)
	mux.HandleFunc("GET /payroll-runs/{id}/export/ebupot", h.handleExportEbupotCSV)
	mux.HandleFunc("DELETE /payroll-runs/{id}", h.handleDeleteDraftRun)
	mux.HandleFunc("POST /payroll-runs/{id}/calculate", h.handleCalculateRun)
	mux.HandleFunc("POST /payroll-runs/{id}/approve", h.handleApproveRun)
	mux.HandleFunc("POST /payroll-runs/{id}/post", h.handlePostRun)

	return metrics.Wrap(httpx.Middleware(mux))
}
