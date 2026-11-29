package httpapi

import (
	"context"
	"net/http"
	"sync"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/sales-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/sales-service/internal/salesdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

// Store abstracts persistence for HTTP handlers to enable unit testing.
type Store interface {
	CreateWithLines(ctx context.Context, scope []uuid.UUID, in repository.CreateSOInput) (repository.SalesOrderDetail, error)
	GetByID(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (repository.SalesOrderDetail, error)
	ListWithCount(ctx context.Context, scope []uuid.UUID, status *string, limit, offset int32) ([]salesdb.ListSalesOrdersRow, int64, error)
	UpdateDraftWithLines(ctx context.Context, scope []uuid.UUID, in repository.UpdateDraftSOInput) (repository.SalesOrderDetail, error)
	DeleteDraft(ctx context.Context, scope []uuid.UUID, id uuid.UUID, version int32, updatedBy uuid.UUID) error
	ConfirmAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, version int32, warehouseID *uuid.UUID, updatedBy, corrID uuid.UUID) (repository.SalesOrderDetail, error)
	CreateDelivery(ctx context.Context, scope []uuid.UUID, in repository.CreateDeliveryInput) (repository.DeliveryDetail, error)
	GetDelivery(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (repository.DeliveryDetail, error)
	ListDeliveriesWithCount(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]salesdb.ListDeliveriesRow, int64, error)
}

type Handler struct {
	store      Store
	idem       *httpx.IdemStore
	qMu        sync.RWMutex
	quotations map[uuid.UUID]salesQuotationDTO
}

func NewRouter(store Store, metrics *httpx.Metrics, checks ...httpx.ReadinessCheck) http.Handler {
	h := &Handler{
		store:      store,
		idem:       httpx.NewIdemStore(),
		quotations: make(map[uuid.UUID]salesQuotationDTO),
	}
	if metrics == nil {
		metrics = httpx.NewMetrics("sales-service")
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "sales-service"})
	})
	mux.HandleFunc("GET /readyz", httpx.ReadinessHandler("sales-service", checks...))
	mux.HandleFunc("GET /metrics", metrics.Handler())

	mux.HandleFunc("GET /sales-quotations", h.handleListQuotations)
	mux.HandleFunc("POST /sales-quotations", h.handleCreateQuotation)
	mux.HandleFunc("POST /sales-quotations/{id}/convert-to-order", h.handleConvertQuotationToOrder)

	mux.HandleFunc("POST /sales-orders", h.handleCreateSO)
	mux.HandleFunc("GET /sales-orders", h.handleListSO)
	mux.HandleFunc("GET /sales-orders/{id}", h.handleGetSO)
	mux.HandleFunc("PUT /sales-orders/{id}", h.handleUpdateDraftSO)
	mux.HandleFunc("DELETE /sales-orders/{id}", h.handleDeleteDraftSO)
	mux.HandleFunc("POST /sales-orders/{id}/confirm", h.handleConfirmSO)
	mux.HandleFunc("POST /sales-orders/{id}/return", h.handleReturnSO)
	mux.HandleFunc("POST /sales-orders/{id}/deliveries", h.handleCreateDelivery)
	mux.HandleFunc("GET /deliveries", h.handleListDeliveries)
	mux.HandleFunc("GET /deliveries/{id}", h.handleGetDelivery)
	return metrics.Wrap(httpx.Middleware(mux))
}

func requireRead(w http.ResponseWriter, r *http.Request) ([]uuid.UUID, bool) {
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return nil, false
	}
	if err := httpx.RequirePermission(r, "sales:read"); err != nil {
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
	if err := httpx.RequirePermission(r, "sales:write"); err != nil {
		httpx.WriteError(w, r, err)
		return nil, uuid.Nil, false
	}
	return scope, user, true
}
