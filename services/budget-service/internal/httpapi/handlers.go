package httpapi

import (
	"context"
	"math/big"
	"net/http"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/budget-service/internal/budgetdb"
	"github.com/sinergiinvestasiproperti/erp/services/budget-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

type Store interface {
	CreateBudget(ctx context.Context, scope []uuid.UUID, arg budgetdb.CreateBudgetParams) (budgetdb.CreateBudgetRow, error)
	GetBudget(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (budgetdb.BudBudget, []budgetdb.BudBudgetLine, error)
	ListBudgets(ctx context.Context, scope []uuid.UUID, status *string, limit, offset int32) ([]budgetdb.BudBudget, int64, error)
	DeleteDraftBudget(ctx context.Context, scope []uuid.UUID, arg budgetdb.DeleteDraftBudgetParams) error
	TransitionBudgetAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVer int32, targetStatus string, actor, corr uuid.UUID) (int32, error)
	AddBudgetLine(ctx context.Context, scope []uuid.UUID, arg budgetdb.CreateBudgetLineParams) (budgetdb.CreateBudgetLineRow, error)
	CreatePolicy(ctx context.Context, scope []uuid.UUID, arg budgetdb.CreateBudgetPolicyParams) (budgetdb.CreateBudgetPolicyRow, error)
	ListPolicies(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]budgetdb.BudBudgetControlPolicy, int64, error)
	CheckAvailability(ctx context.Context, scope []uuid.UUID, budgetID uuid.UUID, accountRef *uuid.UUID, periodNo *int32, txType *string, requested *big.Rat) (repository.BudgetCheckResult, error)
	ListCommitments(ctx context.Context, scope []uuid.UUID, budgetID *uuid.UUID, limit, offset int32) ([]budgetdb.BudBudgetCommitment, int64, error)
	CreateCommitmentAndEmit(ctx context.Context, scope []uuid.UUID, arg budgetdb.CreateBudgetCommitmentParams, corr uuid.UUID) (budgetdb.CreateBudgetCommitmentRow, error)
	TransitionCommitment(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVer int32, status string, actor uuid.UUID) (int32, error)
}

type Server struct {
	repo Store
	idem *httpx.IdemStore
}

func NewServer(repo Store) *Server { return &Server{repo: repo, idem: httpx.NewIdemStore()} }

func (s *Server) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /budgets", s.listBudgets)
	mux.HandleFunc("POST /budgets", s.createBudget)
	mux.HandleFunc("GET /budgets/{id}", s.getBudget)
	mux.HandleFunc("DELETE /budgets/{id}", s.deleteBudget)
	mux.HandleFunc("POST /budgets/{id}/submit", func(w http.ResponseWriter, r *http.Request) { s.transitionBudget(w, r, "Submitted") })
	mux.HandleFunc("POST /budgets/{id}/approve", func(w http.ResponseWriter, r *http.Request) { s.transitionBudget(w, r, "Approved") })
	mux.HandleFunc("POST /budgets/{id}/close", func(w http.ResponseWriter, r *http.Request) { s.transitionBudget(w, r, "Closed") })
	mux.HandleFunc("POST /budgets/{id}/lines", s.addBudgetLine)
	mux.HandleFunc("POST /budgets/check", s.checkBudget)
	mux.HandleFunc("GET /budget-policies", s.listPolicies)
	mux.HandleFunc("POST /budget-policies", s.createPolicy)
	mux.HandleFunc("GET /budget-commitments", s.listCommitments)
	mux.HandleFunc("POST /budget-commitments", s.createCommitment)
	mux.HandleFunc("POST /budget-commitments/{id}/release", func(w http.ResponseWriter, r *http.Request) { s.transitionCommitment(w, r, "Released") })
	mux.HandleFunc("POST /budget-commitments/{id}/consume", func(w http.ResponseWriter, r *http.Request) { s.transitionCommitment(w, r, "Consumed") })
}
