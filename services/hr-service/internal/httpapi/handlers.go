package httpapi

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/hr-service/internal/hrdb"
	"github.com/sinergiinvestasiproperti/erp/services/hr-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

type Store interface {
	CreateAndEmit(ctx context.Context, scope []uuid.UUID, in repository.CreateEmployeeInput) (repository.EmployeeDTO, error)
	GetByID(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (repository.EmployeeDTO, error)
	FindByNationalID(ctx context.Context, scope []uuid.UUID, nationalID string) (repository.EmployeeDTO, error)
	ListWithCount(ctx context.Context, scope []uuid.UUID, status *string, limit, offset int32) ([]repository.EmployeeDTO, int64, error)
	UpdateAndEmit(ctx context.Context, scope []uuid.UUID, in repository.UpdateEmployeeInput) (repository.EmployeeDTO, error)
	TerminateAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, version int32, updatedBy, corrID uuid.UUID) (repository.EmployeeDTO, error)
	Delete(ctx context.Context, scope []uuid.UUID, id uuid.UUID, version int32, updatedBy uuid.UUID) error
	CreatePosition(ctx context.Context, scope []uuid.UUID, in hrdb.CreatePositionParams) (hrdb.CreatePositionRow, error)
	ListPositionsWithCount(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]hrdb.ListPositionsRow, int64, error)
	CreateEmployment(ctx context.Context, scope []uuid.UUID, in hrdb.CreateEmploymentParams) (hrdb.CreateEmploymentRow, error)
	ListEmploymentsByEmployee(ctx context.Context, scope []uuid.UUID, employeeID uuid.UUID) ([]hrdb.ListEmploymentsByEmployeeRow, error)
	CreateCompensation(ctx context.Context, scope []uuid.UUID, in hrdb.CreateCompensationParams) (hrdb.CreateCompensationRow, error)
	ListCompensationsByEmployee(ctx context.Context, scope []uuid.UUID, employeeID uuid.UUID) ([]hrdb.ListCompensationsByEmployeeRow, error)
	CreateLeaveRequest(ctx context.Context, scope []uuid.UUID, in hrdb.CreateLeaveRequestParams) (repository.LeaveRequestDTO, error)
	ListLeaveRequests(ctx context.Context, scope []uuid.UUID, empID *uuid.UUID, status *string) ([]repository.LeaveRequestDTO, error)
	ApproveLeaveRequest(ctx context.Context, scope []uuid.UUID, id, approver uuid.UUID, isSystemAdmin bool) (repository.LeaveRequestDTO, error)
	CreateAttendanceLog(ctx context.Context, scope []uuid.UUID, in hrdb.CreateAttendanceLogParams) (repository.AttendanceLogDTO, error)
	ListAttendanceLogs(ctx context.Context, scope []uuid.UUID, empID *uuid.UUID, logDate pgtype.Date) ([]repository.AttendanceLogDTO, error)
	CreateExpenseClaim(ctx context.Context, scope []uuid.UUID, in hrdb.CreateExpenseClaimParams) (repository.ExpenseClaimDTO, error)
	ListExpenseClaims(ctx context.Context, scope []uuid.UUID, arg hrdb.ListExpenseClaimsParams) ([]repository.ExpenseClaimDTO, int64, error)
	ApproveExpenseClaim(ctx context.Context, scope []uuid.UUID, id, approver uuid.UUID) (repository.ExpenseClaimDTO, error)
	RejectExpenseClaim(ctx context.Context, scope []uuid.UUID, id, actor uuid.UUID) (repository.ExpenseClaimDTO, error)
	ReimburseExpenseClaim(ctx context.Context, scope []uuid.UUID, id, actor, corrID uuid.UUID) (repository.ExpenseClaimDTO, error)
}

type Handler struct {
	store Store
	idem  *httpx.IdemStore
}

func NewRouter(store Store, metrics *httpx.Metrics, checks ...httpx.ReadinessCheck) http.Handler {
	h := &Handler{store: store, idem: httpx.NewIdemStore()}
	if metrics == nil {
		metrics = httpx.NewMetrics("hr-service")
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "hr-service"})
	})
	mux.HandleFunc("GET /readyz", httpx.ReadinessHandler("hr-service", checks...))
	mux.HandleFunc("GET /metrics", metrics.Handler())

	mux.HandleFunc("POST /employees", h.handleCreateEmployee)
	mux.HandleFunc("POST /employees/search", h.handleSearchEmployee)
	mux.HandleFunc("GET /employees", h.handleListEmployees)
	mux.HandleFunc("GET /employees/{id}", h.handleGetEmployee)
	mux.HandleFunc("PUT /employees/{id}", h.handleUpdateEmployee)
	mux.HandleFunc("POST /employees/{id}/terminate", h.handleTerminateEmployee)
	mux.HandleFunc("DELETE /employees/{id}", h.handleDeleteEmployee)

	mux.HandleFunc("POST /positions", h.handleCreatePosition)
	mux.HandleFunc("GET /positions", h.handleListPositions)
	mux.HandleFunc("POST /employees/{id}/employments", h.handleCreateEmployment)
	mux.HandleFunc("GET /employees/{id}/employments", h.handleListEmployments)
	mux.HandleFunc("POST /employees/{id}/compensations", h.handleCreateCompensation)
	mux.HandleFunc("GET /employees/{id}/compensations", h.handleListCompensations)

	mux.HandleFunc("GET /leave-requests", h.handleListLeaveRequests)
	mux.HandleFunc("POST /leave-requests", h.handleCreateLeaveRequest)
	mux.HandleFunc("POST /leave-requests/{id}/approve", h.handleApproveLeaveRequest)
	mux.HandleFunc("GET /attendance-logs", h.handleListAttendanceLogs)
	mux.HandleFunc("POST /attendance-logs", h.handleCreateAttendanceLog)

	mux.HandleFunc("GET /expense-claims", h.handleListExpenseClaims)
	mux.HandleFunc("POST /expense-claims", h.handleCreateExpenseClaim)
	mux.HandleFunc("POST /expense-claims/{id}/approve", h.handleApproveExpenseClaim)
	mux.HandleFunc("POST /expense-claims/{id}/reject", h.handleRejectExpenseClaim)
	mux.HandleFunc("POST /expense-claims/{id}/reimburse", h.handleReimburseExpenseClaim)

	return metrics.Wrap(httpx.Middleware(mux))
}
