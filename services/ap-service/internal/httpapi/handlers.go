// Package httpapi implements ap-service REST endpoints with strict decimals,
// optimistic locking, idempotency hash protection, RBAC, and clean error mapping.
package httpapi

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/ap-service/internal/apdb"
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
}

func requireRead(w http.ResponseWriter, r *http.Request) ([]uuid.UUID, bool) {
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return nil, false
	}
	if err := httpx.RequirePermission(r, "ap:read"); err != nil {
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
	if err := httpx.RequirePermission(r, "ap:write"); err != nil {
		httpx.WriteError(w, r, err)
		return nil, uuid.Nil, false
	}
	return scope, user, true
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

func deflt(v, d string) string {
	if s := strings.TrimSpace(v); s != "" {
		return s
	}
	return d
}
