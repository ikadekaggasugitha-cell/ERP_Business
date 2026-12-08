package httpapi

import (
	"context"
	"math/big"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/fixedasset-service/internal/fadb"
	"github.com/sinergiinvestasiproperti/erp/services/fixedasset-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

type Store interface {
	CreateCategory(ctx context.Context, scope []uuid.UUID, arg fadb.CreateAssetCategoryParams) (fadb.CreateAssetCategoryRow, error)
	GetCategory(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (fadb.FaAssetCategory, error)
	ListCategories(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]fadb.FaAssetCategory, int64, error)
	UpdateCategory(ctx context.Context, scope []uuid.UUID, arg fadb.UpdateAssetCategoryParams) (int32, error)
	DeleteCategory(ctx context.Context, scope []uuid.UUID, arg fadb.DeleteAssetCategoryParams) error
	CreateAsset(ctx context.Context, scope []uuid.UUID, arg fadb.CreateFixedAssetParams) (fadb.CreateFixedAssetRow, error)
	GetAsset(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (fadb.FaFixedAsset, error)
	ListAssets(ctx context.Context, scope []uuid.UUID, status *string, limit, offset int32) ([]fadb.FaFixedAsset, int64, error)
	UpdateAssetDraft(ctx context.Context, scope []uuid.UUID, arg fadb.UpdateFixedAssetDraftParams) (int32, error)
	DeleteAssetDraft(ctx context.Context, scope []uuid.UUID, arg fadb.DeleteFixedAssetDraftParams) error
	CapitalizeAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVer int32, txDate pgtype.Date, actor, corr uuid.UUID) (int32, error)
	DepreciateAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVer int32, fiscalPeriodRef uuid.UUID, runDate pgtype.Date, unitsProduced, totalEstimatedUnits *big.Rat, actor, corr uuid.UUID) (fadb.CreateDepreciationEntryRow, string, string, int32, error)
	DisposeAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVer int32, proceeds pgtype.Numeric, txDate pgtype.Date, notes *string, actor, corr uuid.UUID) (int32, string, error)
	TransferAssetAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVer int32, targetFinOrg uuid.UUID, targetCostCenter *uuid.UUID, txDate pgtype.Date, reason string, actor, corr uuid.UUID) (repository.AssetTransferResult, error)
	RevalueAssetAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVer int32, fairValue pgtype.Numeric, txDate pgtype.Date, reason string, actor, corr uuid.UUID) (repository.AssetRevaluationResult, error)
	ListDepreciationEntries(ctx context.Context, scope []uuid.UUID, assetID uuid.UUID) ([]fadb.FaDepreciationEntry, error)
	ListTransactions(ctx context.Context, scope []uuid.UUID, assetID uuid.UUID) ([]fadb.FaAssetTransaction, error)
}

type Server struct {
	repo Store
	idem *httpx.IdemStore
}

func NewServer(repo Store) *Server {
	return &Server{
		repo: repo,
		idem: httpx.NewIdemStore(),
	}
}

func (s *Server) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /asset-categories", s.listCategories)
	mux.HandleFunc("POST /asset-categories", s.createCategory)
	mux.HandleFunc("GET /asset-categories/{id}", s.getCategory)
	mux.HandleFunc("PUT /asset-categories/{id}", s.updateCategory)
	mux.HandleFunc("DELETE /asset-categories/{id}", s.deleteCategory)
	mux.HandleFunc("GET /fixed-assets", s.listAssets)
	mux.HandleFunc("POST /fixed-assets", s.createAsset)
	mux.HandleFunc("POST /fixed-assets/depreciate-batch", s.depreciateBatch)
	mux.HandleFunc("GET /fixed-assets/{id}", s.getAsset)
	mux.HandleFunc("PUT /fixed-assets/{id}", s.updateAssetDraft)
	mux.HandleFunc("DELETE /fixed-assets/{id}", s.deleteAssetDraft)
	mux.HandleFunc("POST /fixed-assets/{id}/capitalize", s.capitalizeAsset)
	mux.HandleFunc("POST /fixed-assets/{id}/depreciate", s.depreciateAsset)
	mux.HandleFunc("POST /fixed-assets/{id}/dispose", s.disposeAsset)
	mux.HandleFunc("POST /fixed-assets/{id}/transfer", s.transferAsset)
	mux.HandleFunc("POST /fixed-assets/{id}/revalue", s.revalueAsset)
	mux.HandleFunc("GET /fixed-assets/{id}/depreciation-entries", s.listDepreciationEntries)
	mux.HandleFunc("GET /fixed-assets/{id}/transactions", s.listTransactions)
}

func validMethod(m string) bool {
	return m == "StraightLine" || m == "DecliningBalance" || m == "UnitsOfProduction"
}
