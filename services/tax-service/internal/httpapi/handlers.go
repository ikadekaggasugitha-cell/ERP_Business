// Package httpapi implements tax-service REST handlers using exact *big.Rat VAT
// computation, e-Faktur reporting transitions, idempotency hash checks, and RBAC.
package httpapi

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/tax-service/internal/taxdb"
)

// Store abstracts tax repository operations for handler unit tests.
type Store interface {
	CreateTaxCode(ctx context.Context, scope []uuid.UUID, arg taxdb.CreateTaxCodeParams) (taxdb.CreateTaxCodeRow, error)
	GetTaxCode(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (taxdb.TaxTaxCode, error)
	ListTaxCodesWithCount(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]taxdb.ListTaxCodesRow, int64, error)
	CreateTransactionAndEmit(ctx context.Context, scope []uuid.UUID, txn taxdb.CreateTaxTransactionParams, ev taxdb.InsertOutboxParams) (taxdb.CreateTaxTransactionRow, error)
	GetByID(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (taxdb.TaxTaxTransaction, error)
	ListTxnWithCount(ctx context.Context, scope []uuid.UUID, status string, limit, offset int32) ([]taxdb.ListTaxTransactionsRow, int64, error)
	ReportEfakturAndEmit(ctx context.Context, scope []uuid.UUID, arg taxdb.ReportTaxTransactionParams, ev taxdb.InsertOutboxParams) (int32, error)
}

type Server struct {
	repo Store
	idem *httpx.IdemStore
}

func NewServer(repo Store) *Server {
	return &Server{repo: repo, idem: httpx.NewIdemStore()}
}

func (s *Server) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /tax-codes", s.createCode)
	mux.HandleFunc("GET /tax-codes", s.listCodes)
	mux.HandleFunc("POST /tax-invoices", s.createTxn)
	mux.HandleFunc("GET /tax-invoices", s.listTxn)
	mux.HandleFunc("GET /tax-invoices/export/efaktur", s.exportEfakturCSV)
	mux.HandleFunc("GET /tax-invoices/spt-ppn", s.sptPPN)
	mux.HandleFunc("GET /tax-invoices/{id}", s.getTxn)
	mux.HandleFunc("POST /tax-invoices/{id}/report", s.reportEfaktur)
	mux.HandleFunc("POST /withholding-tax/calculate", s.calculateWithholdingTax)
}

func requireRead(w http.ResponseWriter, r *http.Request) ([]uuid.UUID, bool) {
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return nil, false
	}
	if err := httpx.RequirePermission(r, "tax:read"); err != nil {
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
	if err := httpx.RequirePermission(r, "tax:write"); err != nil {
		httpx.WriteError(w, r, err)
		return nil, uuid.Nil, false
	}
	return scope, user, true
}

func requireTaxApprove(r *http.Request) error {
	if err := httpx.RequirePermission(r, "tax.approve"); err != nil {
		if httpx.RequirePermission(r, "tax:approve") == nil {
			return nil
		}
		return err
	}
	return nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
