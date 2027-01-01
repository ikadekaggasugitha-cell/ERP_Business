// Package httpapi is procurement-service's REST layer (SDD BAB 4): Purchase Requisitions,
// Purchase Orders, Goods Receipts, Three-Way Match, and Return-to-Vendor.
package httpapi

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/procurement-service/internal/procurementdb"
	"github.com/sinergiinvestasiproperti/erp/services/procurement-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

// Store abstracts procurement repository operations for handlers and unit tests.
type Store interface {
	CreateWithLines(ctx context.Context, scope []uuid.UUID, po procurementdb.CreatePurchaseOrderParams, lines []procurementdb.CreatePurchaseOrderLineParams) (procurementdb.CreatePurchaseOrderRow, error)
	GetByID(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (repository.PurchaseOrderDetail, error)
	ListWithCount(ctx context.Context, scope []uuid.UUID, arg procurementdb.ListPurchaseOrdersParams) ([]procurementdb.ListPurchaseOrdersRow, int64, error)
	UpdateDraftWithLines(ctx context.Context, scope []uuid.UUID, arg procurementdb.UpdateDraftPurchaseOrderParams, lines []procurementdb.CreatePurchaseOrderLineParams) (int32, int64, error)
	DeleteDraft(ctx context.Context, scope []uuid.UUID, arg procurementdb.SoftDeleteDraftPurchaseOrderParams) (int64, error)
	ApproveAndEmit(ctx context.Context, scope []uuid.UUID, arg procurementdb.ApprovePurchaseOrderParams, ev procurementdb.InsertOutboxParams) (int32, int64, error)
	ReceiveAndEmit(ctx context.Context, scope []uuid.UUID, arg procurementdb.ReceivePurchaseOrderParams, grArg procurementdb.CreateGoodsReceiptParams, buildOutbox repository.OutboxPayloadFunc) (int32, procurementdb.CreateGoodsReceiptRow, int64, error)
	GetGoodsReceipt(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (repository.GoodsReceiptDetail, error)
	ListGoodsReceiptsWithCount(ctx context.Context, scope []uuid.UUID, arg procurementdb.ListGoodsReceiptsParams) ([]procurementdb.ListGoodsReceiptsRow, int64, error)
	CreateRequisitionWithLines(ctx context.Context, scope []uuid.UUID, pr procurementdb.CreatePurchaseRequisitionParams, lines []procurementdb.CreatePurchaseRequisitionLineParams) (procurementdb.CreatePurchaseRequisitionRow, error)
	GetRequisition(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (repository.PurchaseRequisitionDetail, error)
	ListRequisitionsWithCount(ctx context.Context, scope []uuid.UUID, arg procurementdb.ListPurchaseRequisitionsParams) ([]procurementdb.ListPurchaseRequisitionsRow, int64, error)
	TransitionRequisition(ctx context.Context, scope []uuid.UUID, arg procurementdb.TransitionPurchaseRequisitionParams) (procurementdb.TransitionPurchaseRequisitionRow, int64, error)
	CreateRFQ(ctx context.Context, scope []uuid.UUID, arg procurementdb.CreateRFQParams) (procurementdb.CreateRFQRow, error)
	ListRFQsWithCount(ctx context.Context, scope []uuid.UUID, arg procurementdb.ListRFQsParams) ([]procurementdb.ListRFQsRow, int64, error)
	GetRFQDetail(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (repository.RFQDetail, error)
	AddRFQQuote(ctx context.Context, scope []uuid.UUID, arg procurementdb.CreateRFQQuoteParams) (procurementdb.CreateRFQQuoteRow, error)
	AwardRFQAndCreatePO(ctx context.Context, scope []uuid.UUID, rfqID, vendorID, actor uuid.UUID, poNo, currencyCode string, orderDate pgtype.Date, quoteIDs []uuid.UUID) (repository.AwardRFQResult, error)
	CreateOutlineAgreement(ctx context.Context, scope []uuid.UUID, arg procurementdb.CreateOutlineAgreementParams) (procurementdb.CreateOutlineAgreementRow, error)
	ListOutlineAgreementsWithCount(ctx context.Context, scope []uuid.UUID, arg procurementdb.ListOutlineAgreementsParams) ([]procurementdb.ListOutlineAgreementsRow, int64, error)
	ConsumeOutlineAgreementAmount(ctx context.Context, scope []uuid.UUID, id uuid.UUID, amount pgtype.Numeric, actor uuid.UUID) (procurementdb.ConsumeOutlineAgreementRow, error)
	CreateSupplierEvaluation(ctx context.Context, scope []uuid.UUID, arg procurementdb.CreateSupplierEvaluationParams) (procurementdb.CreateSupplierEvaluationRow, error)
	ListSupplierEvaluationsWithCount(ctx context.Context, scope []uuid.UUID, arg procurementdb.ListSupplierEvaluationsParams) ([]procurementdb.ListSupplierEvaluationsRow, int64, error)

	CreatePIRAndEmit(ctx context.Context, scope []uuid.UUID, arg procurementdb.CreatePurchasingInfoRecordParams, ev procurementdb.InsertOutboxParams) (procurementdb.CreatePurchasingInfoRecordRow, error)
	GetPIR(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (procurementdb.GetPurchasingInfoRecordRow, error)
	ListPIRsWithCount(ctx context.Context, scope []uuid.UUID, arg procurementdb.ListPurchasingInfoRecordsParams) ([]procurementdb.ListPurchasingInfoRecordsRow, int64, error)
	DeletePIRAndEmit(ctx context.Context, scope []uuid.UUID, arg procurementdb.DeletePurchasingInfoRecordParams, ev procurementdb.InsertOutboxParams) (int64, error)
	CreatePlannedDeliveryCostAndEmit(ctx context.Context, scope []uuid.UUID, arg procurementdb.CreatePlannedDeliveryCostParams, ev procurementdb.InsertOutboxParams) (procurementdb.CreatePlannedDeliveryCostRow, error)
	GetPlannedDeliveryCost(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (procurementdb.GetPlannedDeliveryCostRow, error)
	ListPlannedDeliveryCosts(ctx context.Context, scope []uuid.UUID, poID uuid.UUID) ([]procurementdb.ListPlannedDeliveryCostsRow, error)
	DeletePlannedDeliveryCostAndEmit(ctx context.Context, scope []uuid.UUID, arg procurementdb.DeletePlannedDeliveryCostParams, ev procurementdb.InsertOutboxParams) (int64, error)
	CreateSubcontractComponentAndEmit(ctx context.Context, scope []uuid.UUID, arg procurementdb.CreateSubcontractComponentParams, ev procurementdb.InsertOutboxParams) (procurementdb.CreateSubcontractComponentRow, error)
	GetSubcontractComponent(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (procurementdb.GetSubcontractComponentRow, error)
	ListSubcontractComponents(ctx context.Context, scope []uuid.UUID, poID uuid.UUID) ([]procurementdb.ListSubcontractComponentsRow, error)
	IssueSubcontractComponentAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, qty pgtype.Numeric, actor uuid.UUID, ev procurementdb.InsertOutboxParams) (procurementdb.UpdateSubcontractComponentIssuedRow, error)
	SettleERSAndEmit(ctx context.Context, scope []uuid.UUID, poID uuid.UUID, documentNo string, actor uuid.UUID, ev procurementdb.InsertOutboxParams) (procurementdb.CreateERSSettlementRow, error)
	GetERSSettlement(ctx context.Context, scope []uuid.UUID, poID uuid.UUID) (procurementdb.GetERSSettlementByPORow, error)
}

// Server serves HTTP endpoints for procurement-service.
type Server struct {
	repo Store
	idem *httpx.IdemStore
}

// NewServer constructs an HTTP Server backed by repo.
func NewServer(repo Store) *Server {
	return &Server{repo: repo, idem: httpx.NewIdemStore()}
}

// Register attaches all procurement routes onto mux.
func (s *Server) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /purchase-orders", s.createPO)
	mux.HandleFunc("GET /purchase-orders", s.listPOs)
	mux.HandleFunc("GET /purchase-orders/{id}", s.getPO)
	mux.HandleFunc("PUT /purchase-orders/{id}", s.updatePO)
	mux.HandleFunc("DELETE /purchase-orders/{id}", s.deletePO)
	mux.HandleFunc("POST /purchase-orders/{id}/approve", s.approvePO)
	mux.HandleFunc("POST /purchase-orders/{id}/receive", s.receivePO)
	mux.HandleFunc("POST /purchase-orders/{id}/three-way-match", s.threeWayMatchPO)

	mux.HandleFunc("GET /goods-receipts", s.listGRs)
	mux.HandleFunc("GET /goods-receipts/{id}", s.getGR)
	mux.HandleFunc("POST /goods-receipts/{id}/return-to-vendor", s.returnToVendor)

	mux.HandleFunc("POST /purchase-requisitions", s.createPR)
	mux.HandleFunc("GET /purchase-requisitions", s.listPRs)
	mux.HandleFunc("GET /purchase-requisitions/{id}", s.getPR)
	mux.HandleFunc("POST /purchase-requisitions/{id}/submit", s.submitPR)
	mux.HandleFunc("POST /purchase-requisitions/{id}/approve", s.approvePR)

	mux.HandleFunc("GET /rfqs", s.listRFQs)
	mux.HandleFunc("POST /rfqs", s.createRFQ)
	mux.HandleFunc("GET /rfqs/{id}", s.getRFQ)
	mux.HandleFunc("POST /rfqs/{id}/quotes", s.addRFQQuote)
	mux.HandleFunc("POST /rfqs/{id}/award", s.awardRFQ)

	mux.HandleFunc("GET /outline-agreements", s.listOutlineAgreements)
	mux.HandleFunc("POST /outline-agreements", s.createOutlineAgreement)
	mux.HandleFunc("POST /outline-agreements/{id}/consume", s.consumeOutlineAgreement)
	mux.HandleFunc("GET /supplier-evaluations", s.listSupplierEvaluations)
	mux.HandleFunc("POST /supplier-evaluations", s.createSupplierEvaluation)

	mux.HandleFunc("GET /purchasing-info-records", s.listPIRs)
	mux.HandleFunc("POST /purchasing-info-records", s.createPIR)
	mux.HandleFunc("GET /purchasing-info-records/{id}", s.getPIR)
	mux.HandleFunc("DELETE /purchasing-info-records/{id}", s.deletePIR)
	mux.HandleFunc("GET /purchase-orders/{id}/delivery-costs", s.listPlannedDeliveryCosts)
	mux.HandleFunc("POST /purchase-orders/{id}/delivery-costs", s.createPlannedDeliveryCost)
	mux.HandleFunc("DELETE /purchase-orders/{id}/delivery-costs/{costId}", s.deletePlannedDeliveryCost)
	mux.HandleFunc("GET /purchase-orders/{id}/landed-costs", s.getLandedCostAllocation)
	mux.HandleFunc("GET /purchase-orders/{id}/subcontract-components", s.listSubcontractComponents)
	mux.HandleFunc("POST /purchase-orders/{id}/subcontract-components", s.createSubcontractComponent)
	mux.HandleFunc("POST /purchase-orders/{id}/subcontract-components/{componentId}/issue", s.issueSubcontractComponent)
	mux.HandleFunc("POST /purchase-orders/{id}/ers-settle", s.settleERS)
	mux.HandleFunc("GET /purchase-orders/{id}/ers-settlement", s.getERSSettlement)
}

