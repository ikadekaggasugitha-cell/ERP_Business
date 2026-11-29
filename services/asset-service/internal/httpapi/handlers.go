package httpapi

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/asset-service/internal/astdb"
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
}

func beginIdemOptional(w http.ResponseWriter, r *http.Request, idem *httpx.IdemStore, scope []uuid.UUID, dst any) (string, string, func(), bool) {
	if r.Body == nil {
		r.Body = io.NopCloser(strings.NewReader("{}"))
	} else {
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("failed to read request body"))
			return "", "", func() {}, true
		}
		if len(bytes.TrimSpace(raw)) == 0 {
			raw = []byte("{}")
		}
		r.Body = io.NopCloser(bytes.NewReader(raw))
	}
	return httpx.BeginIdempotent(w, r, idem, scope, dst)
}

func requireRead(w http.ResponseWriter, r *http.Request) ([]uuid.UUID, bool) {
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return nil, false
	}
	if err := httpx.RequirePermission(r, "asset:read"); err != nil {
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
	if err := httpx.RequirePermission(r, "asset:write"); err != nil {
		httpx.WriteError(w, r, err)
		return nil, uuid.Nil, false
	}
	return scope, user, true
}
