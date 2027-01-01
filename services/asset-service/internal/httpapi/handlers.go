package httpapi

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/asset-service/internal/astdb"
	"github.com/sinergiinvestasiproperti/erp/services/asset-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

type AssetStore interface {
	CreateAsset(ctx context.Context, scope []uuid.UUID, arg astdb.CreateAssetParams) (astdb.CreateAssetRow, error)
	GetAsset(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (astdb.AstAsset, error)
	ListAssets(ctx context.Context, scope []uuid.UUID, status *string, limit, offset int32) ([]astdb.AstAsset, int64, error)
	UpdateAsset(ctx context.Context, scope []uuid.UUID, arg astdb.UpdateAssetParams) (int32, error)
	DeleteAsset(ctx context.Context, scope []uuid.UUID, id, actor uuid.UUID, version int32) error
	CreateLocationHistory(ctx context.Context, scope []uuid.UUID, arg astdb.CreateLocationHistoryParams) (astdb.CreateLocationHistoryRow, error)
	ListLocationHistory(ctx context.Context, scope []uuid.UUID, assetID uuid.UUID) ([]astdb.AstAssetLocationHistory, error)
	CreateMovement(ctx context.Context, scope []uuid.UUID, arg astdb.CreateAssetMovementParams) (astdb.CreateAssetMovementRow, error)
	ListMovements(ctx context.Context, scope []uuid.UUID, assetID *uuid.UUID, limit, offset int32) ([]astdb.AstAssetMovement, int64, error)
	ApproveMovement(ctx context.Context, scope []uuid.UUID, id, actor uuid.UUID, version int32) (int32, error)
	CompleteMovementAndEmit(ctx context.Context, scope []uuid.UUID, id, org, actor, corr uuid.UUID, version int32) (int32, error)
	RecordVerificationAndEmit(ctx context.Context, scope []uuid.UUID, arg astdb.CreateAssetVerificationParams, corr uuid.UUID) (astdb.CreateAssetVerificationRow, error)
	ListVerifications(ctx context.Context, scope []uuid.UUID, assetID *uuid.UUID, limit, offset int32) ([]astdb.AstAssetVerification, int64, error)
	CreateFunctionalLocation(ctx context.Context, scope []uuid.UUID, arg astdb.CreateFunctionalLocationParams) (astdb.CreateFunctionalLocationRow, error)
	ListFunctionalLocations(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]astdb.ListFunctionalLocationsRow, int64, error)
	CreateEquipmentBOMWithLinesAndEmit(ctx context.Context, scope []uuid.UUID, arg astdb.CreateEquipmentBOMParams, lines []astdb.CreateEquipmentBOMLineParams, ev astdb.InsertOutboxParams) (astdb.CreateEquipmentBOMRow, error)
	GetEquipmentBOM(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (repository.EquipmentBOMDetail, error)
	ListEquipmentBOMsWithCount(ctx context.Context, scope []uuid.UUID, arg astdb.ListEquipmentBOMsParams) ([]astdb.ListEquipmentBOMsRow, int64, error)
	UpdateEquipmentBOMAndEmit(ctx context.Context, scope []uuid.UUID, arg astdb.UpdateEquipmentBOMParams, ev astdb.InsertOutboxParams) (int32, error)
	SoftDeleteEquipmentBOMAndEmit(ctx context.Context, scope []uuid.UUID, arg astdb.SoftDeleteEquipmentBOMParams, ev astdb.InsertOutboxParams) (int64, error)
}

type Server struct {
	store AssetStore
	idem  *httpx.IdemStore
}

func NewServer(store AssetStore) *Server {
	return &Server{store: store, idem: httpx.NewIdemStore()}
}

func (s *Server) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /assets", s.listAssets)
	mux.HandleFunc("POST /assets", s.createAsset)
	mux.HandleFunc("GET /assets/{id}", s.getAsset)
	mux.HandleFunc("PUT /assets/{id}", s.updateAsset)
	mux.HandleFunc("DELETE /assets/{id}", s.deleteAsset)

	mux.HandleFunc("GET /assets/{assetId}/locations", s.listLocations)
	mux.HandleFunc("POST /assets/{assetId}/locations", s.createLocation)

	mux.HandleFunc("GET /asset-movements", s.listMovements)
	mux.HandleFunc("POST /asset-movements", s.createMovement)
	mux.HandleFunc("POST /asset-movements/{id}/approve", s.approveMovement)
	mux.HandleFunc("POST /asset-movements/{id}/complete", s.completeMovement)

	mux.HandleFunc("GET /asset-verifications", s.listVerifications)
	mux.HandleFunc("POST /asset-verifications", s.createVerification)

	mux.HandleFunc("GET /functional-locations", s.listFunctionalLocations)
	mux.HandleFunc("POST /functional-locations", s.createFunctionalLocation)

	mux.HandleFunc("GET /equipment-boms", s.listEquipmentBOMs)
	mux.HandleFunc("POST /equipment-boms", s.createEquipmentBOM)
	mux.HandleFunc("GET /equipment-boms/{id}", s.getEquipmentBOM)
	mux.HandleFunc("PUT /equipment-boms/{id}", s.updateEquipmentBOM)
	mux.HandleFunc("DELETE /equipment-boms/{id}", s.deleteEquipmentBOM)
}
