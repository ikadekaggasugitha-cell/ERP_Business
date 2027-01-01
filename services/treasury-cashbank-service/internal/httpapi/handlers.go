// Package httpapi wires REST endpoints for treasury-cashbank-service
// (/bank-accounts, /payments, /bank-statement-lines, /reconcile, /cash-position).
package httpapi

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/treasury-cashbank-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/treasury-cashbank-service/internal/treasurydb"
)

type Store interface {
	CreateBankAccountAndEmit(ctx context.Context, scope []uuid.UUID, arg treasurydb.CreateBankAccountParams, ev treasurydb.InsertOutboxParams) (treasurydb.CreateBankAccountRow, error)
	GetBankAccount(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (treasurydb.TrsBankAccount, error)
	ListBanksWithCount(ctx context.Context, scope []uuid.UUID, arg treasurydb.ListBankAccountsParams) ([]treasurydb.ListBankAccountsRow, int64, error)
	CreatePayment(ctx context.Context, scope []uuid.UUID, arg treasurydb.CreatePaymentParams, allocs []treasurydb.CreatePaymentAllocationParams) (treasurydb.CreatePaymentRow, error)
	GetWithAllocations(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (treasurydb.TrsPayment, []treasurydb.ListPaymentAllocationsRow, error)
	ListWithCount(ctx context.Context, scope []uuid.UUID, arg treasurydb.ListPaymentsParams) ([]treasurydb.ListPaymentsRow, int64, error)
	UpdateDraft(ctx context.Context, scope []uuid.UUID, arg treasurydb.UpdateDraftPaymentParams, allocs []treasurydb.CreatePaymentAllocationParams) (int32, error)
	DeleteDraft(ctx context.Context, scope []uuid.UUID, arg treasurydb.DeleteDraftPaymentParams) (int64, error)
	SettleAndEmit(ctx context.Context, scope []uuid.UUID, settle treasurydb.SettlePaymentParams, events ...treasurydb.InsertOutboxParams) (int32, error)
	CreateStatementLine(ctx context.Context, scope []uuid.UUID, arg treasurydb.CreateBankStatementLineParams) (treasurydb.CreateBankStatementLineRow, error)
	CreateStatementLinesBatch(ctx context.Context, scope []uuid.UUID, lines []treasurydb.CreateBankStatementLineParams) ([]uuid.UUID, int32, error)
	ListStatementLinesWithCount(ctx context.Context, scope []uuid.UUID, arg treasurydb.ListBankStatementLinesParams) ([]treasurydb.ListBankStatementLinesRow, int64, error)
	ReconcileBankAccountAndEmit(ctx context.Context, scope []uuid.UUID, bankAccountID, actorID, correlationID uuid.UUID) ([]repository.ReconcileMatch, error)
	ManualReconcileAndEmit(ctx context.Context, scope []uuid.UUID, bankAccountID, statementLineID, paymentID uuid.UUID, action, reason string, actorID, correlationID uuid.UUID) error

	CreateCashForecastLineAndEmit(ctx context.Context, scope []uuid.UUID, arg treasurydb.CreateCashForecastLineParams, ev treasurydb.InsertOutboxParams) (treasurydb.CreateCashForecastLineRow, error)
	GetCashForecastLine(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (treasurydb.GetCashForecastLineRow, error)
	ListCashForecastLinesWithCount(ctx context.Context, scope []uuid.UUID, arg treasurydb.ListCashForecastLinesParams) ([]treasurydb.ListCashForecastLinesRow, int64, error)
	ListOpenCashForecastLines(ctx context.Context, scope []uuid.UUID) ([]treasurydb.ListOpenCashForecastLinesRow, error)
	UpdateCashForecastLineAndEmit(ctx context.Context, scope []uuid.UUID, arg treasurydb.UpdateCashForecastLineParams, ev treasurydb.InsertOutboxParams) (int32, error)
	SoftDeleteCashForecastLineAndEmit(ctx context.Context, scope []uuid.UUID, arg treasurydb.SoftDeleteCashForecastLineParams, ev treasurydb.InsertOutboxParams) (int64, error)

	CreateLoanContractAndEmit(ctx context.Context, scope []uuid.UUID, arg treasurydb.CreateLoanContractParams, ev treasurydb.InsertOutboxParams) (treasurydb.CreateLoanContractRow, error)
	GetLoanContract(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (treasurydb.GetLoanContractRow, error)
	ListLoanContractsWithCount(ctx context.Context, scope []uuid.UUID, arg treasurydb.ListLoanContractsParams) ([]treasurydb.ListLoanContractsRow, int64, error)
	UpdateLoanContractAndEmit(ctx context.Context, scope []uuid.UUID, arg treasurydb.UpdateLoanContractParams, ev treasurydb.InsertOutboxParams) (int32, error)
	SoftDeleteLoanContractAndEmit(ctx context.Context, scope []uuid.UUID, arg treasurydb.SoftDeleteLoanContractParams, ev treasurydb.InsertOutboxParams) (int64, error)

	CreateFxHedgeContractAndEmit(ctx context.Context, scope []uuid.UUID, arg treasurydb.CreateFxHedgeContractParams, ev treasurydb.InsertOutboxParams) (treasurydb.CreateFxHedgeContractRow, error)
	GetFxHedgeContract(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (treasurydb.GetFxHedgeContractRow, error)
	ListFxHedgeContractsWithCount(ctx context.Context, scope []uuid.UUID, arg treasurydb.ListFxHedgeContractsParams) ([]treasurydb.ListFxHedgeContractsRow, int64, error)
	UpdateFxHedgeContractAndEmit(ctx context.Context, scope []uuid.UUID, arg treasurydb.UpdateFxHedgeContractParams, ev treasurydb.InsertOutboxParams) (int32, error)
	SoftDeleteFxHedgeContractAndEmit(ctx context.Context, scope []uuid.UUID, arg treasurydb.SoftDeleteFxHedgeContractParams, ev treasurydb.InsertOutboxParams) (int64, error)
}

type Server struct {
	repo Store
	idem *httpx.IdemStore
}

func NewServer(repo Store) *Server {
	return &Server{repo: repo, idem: httpx.NewIdemStore()}
}

func (s *Server) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /bank-accounts", s.createBankAccount)
	mux.HandleFunc("GET /bank-accounts", s.listBankAccounts)
	mux.HandleFunc("GET /bank-accounts/{id}", s.getBankAccount)
	mux.HandleFunc("POST /bank-accounts/{id}/reconcile", s.reconcileBankAccount)
	mux.HandleFunc("POST /bank-accounts/{id}/reconcile/manual", s.manualReconcileBankAccount)
	mux.HandleFunc("POST /bank-accounts/{id}/statements/import-csv", s.importBankStatementCSV)
	mux.HandleFunc("POST /bank-accounts/{id}/statements/import-camt053", s.importBankStatementCamt053)
	mux.HandleFunc("GET /cash-position", s.cashPosition)

	mux.HandleFunc("POST /payments", s.createPayment)
	mux.HandleFunc("GET /payments", s.listPayments)
	mux.HandleFunc("GET /payments/export/disbursement", s.exportDisbursement)
	mux.HandleFunc("GET /payments/{id}", s.getPayment)
	mux.HandleFunc("PUT /payments/{id}", s.updateDraftPayment)
	mux.HandleFunc("DELETE /payments/{id}", s.deleteDraftPayment)
	mux.HandleFunc("POST /payments/{id}/settle", s.settlePayment)

	mux.HandleFunc("POST /bank-statement-lines", s.createStatementLine)
	mux.HandleFunc("GET /bank-statement-lines", s.listStatementLines)

	mux.HandleFunc("GET /cash-forecast", s.getCashForecast)
	mux.HandleFunc("POST /cash-forecast-lines", s.createCashForecastLine)
	mux.HandleFunc("GET /cash-forecast-lines", s.listCashForecastLines)
	mux.HandleFunc("GET /cash-forecast-lines/{id}", s.getCashForecastLine)
	mux.HandleFunc("PUT /cash-forecast-lines/{id}", s.updateCashForecastLine)
	mux.HandleFunc("DELETE /cash-forecast-lines/{id}", s.deleteCashForecastLine)

	mux.HandleFunc("POST /loan-contracts", s.createLoanContract)
	mux.HandleFunc("GET /loan-contracts", s.listLoanContracts)
	mux.HandleFunc("GET /loan-contracts/{id}", s.getLoanContract)
	mux.HandleFunc("PUT /loan-contracts/{id}", s.updateLoanContract)
	mux.HandleFunc("DELETE /loan-contracts/{id}", s.deleteLoanContract)

	mux.HandleFunc("POST /fx-hedge-contracts", s.createFxHedgeContract)
	mux.HandleFunc("GET /fx-hedge-contracts", s.listFxHedgeContracts)
	mux.HandleFunc("GET /fx-hedge-contracts/{id}", s.getFxHedgeContract)
	mux.HandleFunc("PUT /fx-hedge-contracts/{id}", s.updateFxHedgeContract)
	mux.HandleFunc("DELETE /fx-hedge-contracts/{id}", s.deleteFxHedgeContract)
}

func pickOrg(candidate uuid.UUID, scope []uuid.UUID) (uuid.UUID, error) {
	if len(scope) == 0 || scope[0] == uuid.Nil {
		return uuid.Nil, httpx.Forbidden("system organization cannot be used as active tenant")
	}
	if candidate == uuid.Nil {
		return scope[0], nil
	}
	for _, s := range scope {
		if s == candidate && s != uuid.Nil {
			return candidate, nil
		}
	}
	return uuid.Nil, httpx.Forbidden("organizationId di luar cakupan akses")
}
