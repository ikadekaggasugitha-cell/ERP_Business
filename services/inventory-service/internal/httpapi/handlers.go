// Package httpapi is inventory-service's REST layer (SDD BAB 4): warehouses,
// stock balances, stock movements (Receipt/Issue/Adjustment), and reservations.
package httpapi

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/inventory-service/internal/inventorydb"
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
}

func requireRead(w http.ResponseWriter, r *http.Request) ([]uuid.UUID, bool) {
	if err := httpx.RequirePermission(r, "inventory:read"); err != nil {
		httpx.WriteError(w, r, err)
		return nil, false
	}
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return nil, false
	}
	return scope, true
}

func requireWrite(w http.ResponseWriter, r *http.Request) ([]uuid.UUID, uuid.UUID, bool) {
	if err := httpx.RequirePermission(r, "inventory:write"); err != nil {
		httpx.WriteError(w, r, err)
		return nil, uuid.Nil, false
	}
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
	return scope, user, true
}
