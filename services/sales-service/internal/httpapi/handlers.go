package httpapi

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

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
	ConfirmAndEmitWithCredit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, version int32, warehouseID *uuid.UUID, overrideCredit bool, updatedBy, corrID uuid.UUID) (repository.SalesOrderDetail, error)
	CreateDelivery(ctx context.Context, scope []uuid.UUID, in repository.CreateDeliveryInput) (repository.DeliveryDetail, error)
	GetDelivery(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (repository.DeliveryDetail, error)
	ListDeliveriesWithCount(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]salesdb.ListDeliveriesRow, int64, error)
	CreateQuotation(ctx context.Context, scope []uuid.UUID, in repository.CreateQuotationInput) (repository.SalesQuotationDTO, error)
	ListQuotationsWithCount(ctx context.Context, scope []uuid.UUID, status *string, limit, offset int32) ([]repository.SalesQuotationDTO, int64, error)
	ConvertQuotationToOrder(ctx context.Context, scope []uuid.UUID, quotationID uuid.UUID, soNo string, orderDate pgtype.Date, actor, corrID uuid.UUID) (repository.SalesQuotationDTO, repository.SalesOrderDetail, error)
	CreatePricingCondition(ctx context.Context, scope []uuid.UUID, in repository.CreatePricingConditionInput) (repository.PricingConditionDTO, error)
	ListPricingConditions(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]repository.PricingConditionDTO, int64, error)
	DeletePricingCondition(ctx context.Context, scope []uuid.UUID, id, actor uuid.UUID) error
	PreviewSalesOrderPricing(ctx context.Context, scope []uuid.UUID, customerID uuid.UUID, asOf pgtype.Date, lines []repository.PricePreviewLineInput) (repository.PricePreviewResult, error)
	CreateFreightOrder(ctx context.Context, scope []uuid.UUID, in repository.CreateFreightOrderInput) (repository.FreightOrderDTO, error)
	ListFreightOrders(ctx context.Context, scope []uuid.UUID, status *string, limit, offset int32) ([]repository.FreightOrderDTO, int64, error)
	GetFreightOrder(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (repository.FreightOrderDTO, error)
	TransitionFreightOrder(ctx context.Context, scope []uuid.UUID, id uuid.UUID, fromStatus, toStatus string, actor, corrID uuid.UUID) (repository.FreightOrderDTO, error)
	CreateSalesReturn(ctx context.Context, scope []uuid.UUID, arg salesdb.CreateSalesReturnParams) (repository.SalesReturnDTO, error)
	GetSalesReturn(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (repository.SalesReturnDTO, error)
	ListSalesReturns(ctx context.Context, scope []uuid.UUID, status *string, limit, offset int32) ([]repository.SalesReturnDTO, int64, error)
	TransitionSalesReturn(ctx context.Context, scope []uuid.UUID, id uuid.UUID, fromStatus, toStatus string, actor uuid.UUID) (repository.SalesReturnDTO, error)
	CreateConditionContractAndEmit(ctx context.Context, scope []uuid.UUID, arg salesdb.CreateConditionContractParams, ev salesdb.InsertOutboxParams) (salesdb.GetConditionContractRow, error)
	GetConditionContract(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (repository.ConditionContractDTO, error)
	ListConditionContractsWithCount(ctx context.Context, scope []uuid.UUID, status *string, customerID *uuid.UUID, limit, offset int32) ([]repository.ConditionContractDTO, int64, error)
	SettleConditionContractAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVersion int32, baseAmount pgtype.Numeric, actor uuid.UUID, ev salesdb.InsertOutboxParams) (repository.ConditionContractDTO, error)
	UpdateSalesOrderDropShipAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVersion int32, orderType string, shipTo, vendor *uuid.UUID, actor uuid.UUID, ev salesdb.InsertOutboxParams) (repository.DropShipResult, error)
	CreateBillingPlanAndEmit(ctx context.Context, scope []uuid.UUID, arg salesdb.CreateBillingPlanParams, ev salesdb.InsertOutboxParams) (repository.BillingPlanDTO, error)
	GetBillingPlan(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (repository.BillingPlanDTO, error)
	ListBillingPlansWithCount(ctx context.Context, scope []uuid.UUID, status *string, limit, offset int32) ([]repository.BillingPlanDTO, int64, error)
	CancelBillingPlanAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVersion int32, actor uuid.UUID, ev salesdb.InsertOutboxParams) (repository.BillingPlanDTO, error)
}

type Handler struct {
	store Store
	idem  *httpx.IdemStore
}

func NewRouter(store Store, metrics *httpx.Metrics, checks ...httpx.ReadinessCheck) http.Handler {
	h := &Handler{
		store: store,
		idem:  httpx.NewIdemStore(),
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

	mux.HandleFunc("GET /pricing-conditions", h.handleListPricingConditions)
	mux.HandleFunc("POST /pricing-conditions", h.handleCreatePricingCondition)
	mux.HandleFunc("DELETE /pricing-conditions/{id}", h.handleDeletePricingCondition)
	mux.HandleFunc("POST /sales-orders/price-preview", h.handlePreviewSalesOrderPricing)

	mux.HandleFunc("POST /sales-orders", h.handleCreateSO)
	mux.HandleFunc("GET /sales-orders", h.handleListSO)
	mux.HandleFunc("POST /sales-orders/aatp-check", h.handleAatpCheck)
	mux.HandleFunc("GET /sales-orders/{id}", h.handleGetSO)
	mux.HandleFunc("PUT /sales-orders/{id}", h.handleUpdateDraftSO)
	mux.HandleFunc("DELETE /sales-orders/{id}", h.handleDeleteDraftSO)
	mux.HandleFunc("POST /sales-orders/{id}/confirm", h.handleConfirmSO)
	mux.HandleFunc("POST /sales-orders/{id}/return", h.handleReturnSO)
	mux.HandleFunc("POST /sales-orders/{id}/deliveries", h.handleCreateDelivery)
	mux.HandleFunc("GET /deliveries", h.handleListDeliveries)
	mux.HandleFunc("GET /deliveries/{id}", h.handleGetDelivery)

	mux.HandleFunc("GET /freight-orders", h.handleListFreightOrders)
	mux.HandleFunc("POST /freight-orders", h.handleCreateFreightOrder)
	mux.HandleFunc("GET /freight-orders/{id}", h.handleGetFreightOrder)
	mux.HandleFunc("POST /freight-orders/{id}/dispatch", h.handleDispatchFreightOrder)
	mux.HandleFunc("POST /freight-orders/{id}/in-transit", h.handleInTransitFreightOrder)
	mux.HandleFunc("POST /freight-orders/{id}/deliver", h.handleDeliverFreightOrder)

	mux.HandleFunc("GET /sales-returns", h.handleListSalesReturns)
	mux.HandleFunc("POST /sales-returns", h.handleCreateSalesReturn)
	mux.HandleFunc("POST /sales-returns/{id}/approve", h.handleApproveSalesReturn)
	mux.HandleFunc("POST /sales-returns/{id}/complete", h.handleCompleteSalesReturn)

	mux.HandleFunc("GET /condition-contracts", h.handleListConditionContracts)
	mux.HandleFunc("POST /condition-contracts", h.handleCreateConditionContract)
	mux.HandleFunc("GET /condition-contracts/{id}", h.handleGetConditionContract)
	mux.HandleFunc("POST /condition-contracts/{id}/settle", h.handleSettleConditionContract)
	mux.HandleFunc("PUT /sales-orders/{id}/drop-ship", h.handleUpdateSalesOrderDropShip)
	mux.HandleFunc("GET /billing-plans", h.handleListBillingPlans)
	mux.HandleFunc("POST /billing-plans", h.handleCreateBillingPlan)
	mux.HandleFunc("GET /billing-plans/{id}", h.handleGetBillingPlan)
	mux.HandleFunc("POST /billing-plans/{id}/cancel", h.handleCancelBillingPlan)
	return metrics.Wrap(httpx.Middleware(mux))
}
