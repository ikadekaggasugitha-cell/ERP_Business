// Package httpapi implements ap-service REST endpoints with strict decimals,
// optimistic locking, idempotency hash protection, RBAC, and clean error mapping.
package httpapi

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/ap-service/internal/apdb"
	"github.com/sinergiinvestasiproperti/erp/services/ap-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

// Store abstracts AP repository persistence for unit tests.
type Store interface {
	CreateInvoiceWithLines(ctx context.Context, scope []uuid.UUID, invoice apdb.CreateInvoiceParams, lines []apdb.CreateInvoiceLineParams) (apdb.CreateInvoiceRow, error)
	GetWithLines(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (apdb.ApApInvoice, []apdb.ListInvoiceLinesRow, error)
	GetByID(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (apdb.ApApInvoice, error)
	ListWithCount(ctx context.Context, scope []uuid.UUID, status string, limit, offset int32) ([]apdb.ListInvoicesRow, int64, error)
	UpdateDraftWithLines(ctx context.Context, scope []uuid.UUID, hdr apdb.UpdateDraftInvoiceParams, lines []apdb.CreateInvoiceLineParams) (int32, error)
	DeleteDraft(ctx context.Context, scope []uuid.UUID, arg apdb.DeleteDraftInvoiceParams) (int64, error)
	RecordAndEmit(ctx context.Context, scope []uuid.UUID, rec apdb.RecordInvoiceParams, ev apdb.InsertOutboxParams) (int64, error)
	ApplyDebitNoteAndEmit(ctx context.Context, scope []uuid.UUID, arg apdb.ApplyPaymentToInvoiceParams, ev apdb.InsertOutboxParams) (int64, error)
	CreatePaymentRunProposal(ctx context.Context, scope []uuid.UUID, orgID, actor uuid.UUID, runNo string, runDate, dueCutoff pgtype.Date, bankAccountID *uuid.UUID, currencyCode string) (repository.PaymentRunDTO, error)
	ListPaymentRuns(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]repository.PaymentRunDTO, int64, error)
	GetPaymentRun(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (repository.PaymentRunDTO, error)
	TogglePaymentRunItem(ctx context.Context, scope []uuid.UUID, runID, itemID uuid.UUID, selected bool, actor uuid.UUID) (repository.PaymentRunDTO, error)
	ApprovePaymentRun(ctx context.Context, scope []uuid.UUID, id uuid.UUID, version int32, actor uuid.UUID) (repository.PaymentRunDTO, error)
	ExecutePaymentRun(ctx context.Context, scope []uuid.UUID, id uuid.UUID, version int32, actor, corrID uuid.UUID) (repository.PaymentRunDTO, error)
}

// Server serves AP HTTP endpoints.
type Server struct {
	repo Store
	idem *httpx.IdemStore
}

// NewServer constructs an AP HTTP Server.
func NewServer(repo Store) *Server {
	return &Server{repo: repo, idem: httpx.NewIdemStore()}
}

// Register mounts AP routes onto mux.
func (s *Server) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /vendor-invoices", s.create)
	mux.HandleFunc("GET /vendor-invoices", s.list)
	mux.HandleFunc("GET /vendor-invoices/aging", s.aging)
	mux.HandleFunc("GET /vendor-invoices/{id}", s.get)
	mux.HandleFunc("PUT /vendor-invoices/{id}", s.update)
	mux.HandleFunc("DELETE /vendor-invoices/{id}", s.deleteDraft)
	mux.HandleFunc("POST /vendor-invoices/{id}/record", s.record)
	mux.HandleFunc("POST /vendor-invoices/{id}/debit-note", s.debitNote)

	mux.HandleFunc("GET /payment-runs", s.listPaymentRuns)
	mux.HandleFunc("POST /payment-runs", s.createPaymentRun)
	mux.HandleFunc("GET /payment-runs/{id}", s.getPaymentRun)
	mux.HandleFunc("GET /payment-runs/{id}/export-bank", s.exportPaymentRunBankCSV)
	mux.HandleFunc("PATCH /payment-runs/{id}/items/{itemId}", s.togglePaymentRunItem)
	mux.HandleFunc("POST /payment-runs/{id}/approve", s.approvePaymentRun)
	mux.HandleFunc("POST /payment-runs/{id}/execute", s.executePaymentRun)
}

func requireAPApprove(r *http.Request) error {
	if err := httpx.RequirePermission(r, "ap.approve"); err != nil {
		if httpx.RequirePermission(r, "ap:approve") == nil {
			return nil
		}
		return err
	}
	return nil
}
