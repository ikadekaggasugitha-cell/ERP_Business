// Package httpapi is inventory-service's REST layer (SDD BAB 4): warehouses,
// stock balances, stock movements (Receipt/Issue/Adjustment), and reservations.
package httpapi

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/inventory-service/internal/inventorydb"
	"github.com/sinergiinvestasiproperti/erp/services/inventory-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

// Store abstracts inventory repository methods for handlers and unit tests.
type Store interface {
	CreateWarehouse(ctx context.Context, scope []uuid.UUID, arg inventorydb.CreateWarehouseParams) (inventorydb.CreateWarehouseRow, error)
	ListWarehousesWithCount(ctx context.Context, scope []uuid.UUID, arg inventorydb.ListWarehousesParams) ([]inventorydb.ListWarehousesRow, int64, error)
	ListStockBalancesWithCount(ctx context.Context, scope []uuid.UUID, arg inventorydb.ListStockBalancesParams) ([]inventorydb.ListStockBalancesRow, int64, error)
	ListStockMovementsWithCount(ctx context.Context, scope []uuid.UUID, arg inventorydb.ListStockMovementsParams) ([]inventorydb.ListStockMovementsRow, int64, error)
	RecordStockMovement(ctx context.Context, scope []uuid.UUID, arg inventorydb.CreateStockMovementParams, unitCost pgtype.Numeric) (inventorydb.CreateStockMovementRow, error)
	CreateReservationAndEmit(ctx context.Context, scope []uuid.UUID, arg inventorydb.CreateReservationParams, ev inventorydb.InsertOutboxParams) (inventorydb.CreateReservationRow, error)
	IssueAndEmit(ctx context.Context, scope []uuid.UUID, arg inventorydb.IssueReservationParams, corrID uuid.UUID, moveDate pgtype.Date, ev inventorydb.InsertOutboxParams) (int32, int64, error)
	ReleaseReservation(ctx context.Context, scope []uuid.UUID, arg inventorydb.ReleaseReservationParams) (int32, int64, error)
	GetByID(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (inventorydb.GetReservationRow, error)
	ListWithCount(ctx context.Context, scope []uuid.UUID, arg inventorydb.ListReservationsParams) ([]inventorydb.ListReservationsRow, int64, error)
	CreatePhysicalCountSnapshot(ctx context.Context, scope []uuid.UUID, arg inventorydb.CreatePhysicalCountParams, explicitItemIDs []uuid.UUID) (repository.PhysicalCountDetail, error)
	ListPhysicalCountsWithCount(ctx context.Context, scope []uuid.UUID, arg inventorydb.ListPhysicalCountsParams) ([]inventorydb.ListPhysicalCountsRow, int64, error)
	GetPhysicalCountDetail(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (repository.PhysicalCountDetail, error)
	UpdatePhysicalCountLines(ctx context.Context, scope []uuid.UUID, countID, actor uuid.UUID, updates []repository.PhysicalCountLineUpdate) (repository.PhysicalCountDetail, error)
	PostPhysicalCount(ctx context.Context, scope []uuid.UUID, countID, actor, corrID uuid.UUID) (repository.PhysicalCountDetail, error)
	CreateStorageBin(ctx context.Context, scope []uuid.UUID, arg inventorydb.CreateStorageBinParams) (inventorydb.CreateStorageBinRow, error)
	ListStorageBinsWithCount(ctx context.Context, scope []uuid.UUID, arg inventorydb.ListStorageBinsParams) ([]inventorydb.ListStorageBinsRow, int64, error)
	CreateStockBatch(ctx context.Context, scope []uuid.UUID, arg inventorydb.CreateStockBatchParams) (inventorydb.CreateStockBatchRow, error)
	ListStockBatchesWithCount(ctx context.Context, scope []uuid.UUID, arg inventorydb.ListStockBatchesParams) ([]inventorydb.ListStockBatchesRow, int64, error)
	BuildPickPlan(ctx context.Context, scope []uuid.UUID, orgID, warehouseID, itemID uuid.UUID, strategy string, required pgtype.Numeric) (repository.PickPlanResult, error)
	CreateInspectionPlan(ctx context.Context, scope []uuid.UUID, arg inventorydb.CreateInspectionPlanParams) (inventorydb.CreateInspectionPlanRow, error)
	ListInspectionPlansWithCount(ctx context.Context, scope []uuid.UUID, arg inventorydb.ListInspectionPlansParams) ([]inventorydb.ListInspectionPlansRow, int64, error)
	CreateInspectionLot(ctx context.Context, scope []uuid.UUID, arg inventorydb.CreateInspectionLotParams) (inventorydb.CreateInspectionLotRow, error)
	ListInspectionLotsWithCount(ctx context.Context, scope []uuid.UUID, arg inventorydb.ListInspectionLotsParams) ([]inventorydb.ListInspectionLotsRow, int64, error)
	DecideInspectionLot(ctx context.Context, scope []uuid.UUID, lotID, actor, corrID uuid.UUID, decision string, passedQty, rejectedQty pgtype.Numeric, capaNotes *string) (inventorydb.RecordInspectionDecisionRow, error)
}

// Server serves HTTP endpoints for inventory-service.
type Server struct {
	repo Store
	idem *httpx.IdemStore
}

// NewServer constructs an HTTP Server backed by repo.
func NewServer(repo Store) *Server {
	return &Server{repo: repo, idem: httpx.NewIdemStore()}
}

// Register attaches all inventory routes onto mux.
func (s *Server) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /warehouses", s.createWarehouse)
	mux.HandleFunc("GET /warehouses", s.listWarehouses)
	mux.HandleFunc("GET /stock-balances", s.listStockBalances)
	mux.HandleFunc("POST /stock-movements", s.createStockMovement)
	mux.HandleFunc("GET /stock-movements", s.listStockMovements)
	mux.HandleFunc("POST /reservations", s.createReservation)
	mux.HandleFunc("GET /reservations", s.listReservations)
	mux.HandleFunc("GET /reservations/{id}", s.getReservation)
	mux.HandleFunc("POST /reservations/{id}/issue", s.issueReservation)
	mux.HandleFunc("POST /reservations/{id}/release", s.releaseReservation)

	mux.HandleFunc("GET /physical-counts", s.listPhysicalCounts)
	mux.HandleFunc("POST /physical-counts", s.createPhysicalCount)
	mux.HandleFunc("GET /physical-counts/{id}", s.getPhysicalCount)
	mux.HandleFunc("PUT /physical-counts/{id}/lines", s.updatePhysicalCountLines)
	mux.HandleFunc("POST /physical-counts/{id}/post", s.postPhysicalCount)

	mux.HandleFunc("GET /storage-bins", s.listStorageBins)
	mux.HandleFunc("POST /storage-bins", s.createStorageBin)
	mux.HandleFunc("GET /stock-batches", s.listStockBatches)
	mux.HandleFunc("POST /stock-batches", s.createStockBatch)
	mux.HandleFunc("POST /stock-batches/pick-plan", s.buildPickPlan)

	mux.HandleFunc("GET /inspection-plans", s.listInspectionPlans)
	mux.HandleFunc("POST /inspection-plans", s.createInspectionPlan)
	mux.HandleFunc("GET /inspection-lots", s.listInspectionLots)
	mux.HandleFunc("POST /inspection-lots", s.createInspectionLot)
	mux.HandleFunc("POST /inspection-lots/{id}/usage-decision", s.decideInspectionLot)
}
