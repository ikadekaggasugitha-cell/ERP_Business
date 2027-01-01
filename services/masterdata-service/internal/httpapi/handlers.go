// Package httpapi wires masterdata-service REST endpoints (/parties, /items).
// Creating or updating parties emits masterdata.party.upserted for downstream mdcache.
package httpapi

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/masterdata-service/internal/masterdatadb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

type Store interface {
	CreatePartyAndEmit(ctx context.Context, scope []uuid.UUID, arg masterdatadb.CreatePartyParams, addrs []masterdatadb.CreatePartyAddressParams, ev masterdatadb.InsertOutboxParams) (masterdatadb.CreatePartyRow, error)
	GetPartyWithAddresses(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (masterdatadb.MdParty, []masterdatadb.ListPartyAddressesRow, error)
	ListPartiesWithCount(ctx context.Context, scope []uuid.UUID, arg masterdatadb.ListPartiesParams) ([]masterdatadb.ListPartiesRow, int64, error)
	UpdatePartyAndEmit(ctx context.Context, scope []uuid.UUID, arg masterdatadb.UpdatePartyParams, events ...masterdatadb.InsertOutboxParams) (int32, error)
	DeletePartyAndEmit(ctx context.Context, scope []uuid.UUID, arg masterdatadb.DeletePartyParams, ev masterdatadb.InsertOutboxParams) (int64, error)

	CreatePartyRoleAndEmit(ctx context.Context, scope []uuid.UUID, arg masterdatadb.CreatePartyRoleParams, ev masterdatadb.InsertOutboxParams) (masterdatadb.CreatePartyRoleRow, error)
	ListPartyRoles(ctx context.Context, scope []uuid.UUID, partyID uuid.UUID) ([]masterdatadb.ListPartyRolesRow, error)
	GetPartyRole(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (masterdatadb.GetPartyRoleRow, error)
	DeletePartyRoleAndEmit(ctx context.Context, scope []uuid.UUID, arg masterdatadb.DeletePartyRoleParams, ev masterdatadb.InsertOutboxParams) (int64, error)

	CreatePartnerFunctionAndEmit(ctx context.Context, scope []uuid.UUID, arg masterdatadb.CreatePartnerFunctionParams, ev masterdatadb.InsertOutboxParams) (masterdatadb.CreatePartnerFunctionRow, error)
	ListPartnerFunctions(ctx context.Context, scope []uuid.UUID, arg masterdatadb.ListPartnerFunctionsParams) ([]masterdatadb.ListPartnerFunctionsRow, error)
	GetPartnerFunction(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (masterdatadb.GetPartnerFunctionRow, error)
	DeletePartnerFunctionAndEmit(ctx context.Context, scope []uuid.UUID, arg masterdatadb.DeletePartnerFunctionParams, ev masterdatadb.InsertOutboxParams) (int64, error)

	CreateItemViewAndEmit(ctx context.Context, scope []uuid.UUID, arg masterdatadb.CreateItemViewParams, ev masterdatadb.InsertOutboxParams) (masterdatadb.CreateItemViewRow, error)
	ListItemViews(ctx context.Context, scope []uuid.UUID, itemID uuid.UUID, viewScope *string) ([]masterdatadb.ListItemViewsRow, error)
	GetItemView(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (masterdatadb.GetItemViewRow, error)
	DeleteItemViewAndEmit(ctx context.Context, scope []uuid.UUID, arg masterdatadb.DeleteItemViewParams, ev masterdatadb.InsertOutboxParams) (int64, error)
	CreateVariantCharacteristicAndEmit(ctx context.Context, scope []uuid.UUID, arg masterdatadb.CreateItemVariantCharacteristicParams, ev masterdatadb.InsertOutboxParams) (masterdatadb.CreateItemVariantCharacteristicRow, error)
	ListVariantCharacteristics(ctx context.Context, scope []uuid.UUID, itemID uuid.UUID) ([]masterdatadb.ListItemVariantCharacteristicsRow, error)
	GetVariantCharacteristic(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (masterdatadb.GetItemVariantCharacteristicRow, error)
	DeleteVariantCharacteristicAndEmit(ctx context.Context, scope []uuid.UUID, arg masterdatadb.DeleteItemVariantCharacteristicParams, ev masterdatadb.InsertOutboxParams) (int64, error)
	CreateItemUOMAndEmit(ctx context.Context, scope []uuid.UUID, arg masterdatadb.CreateItemUOMRowParams, ev masterdatadb.InsertOutboxParams) (masterdatadb.CreateItemUOMRowRow, error)

	CreateItemAndEmit(ctx context.Context, scope []uuid.UUID, arg masterdatadb.CreateItemParams, ev masterdatadb.InsertOutboxParams) (masterdatadb.CreateItemRow, error)
	GetItemWithUOMs(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (masterdatadb.MdItem, []masterdatadb.ListItemUOMsRow, error)
	ListItemsWithCount(ctx context.Context, scope []uuid.UUID, arg masterdatadb.ListItemsParams) ([]masterdatadb.ListItemsRow, int64, error)
	UpdateItemAndEmit(ctx context.Context, scope []uuid.UUID, arg masterdatadb.UpdateItemParams, ev masterdatadb.InsertOutboxParams) (int32, error)
	DeleteItemAndEmit(ctx context.Context, scope []uuid.UUID, arg masterdatadb.DeleteItemParams, ev masterdatadb.InsertOutboxParams) (int64, error)
}

type Server struct {
	repo Store
	idem *httpx.IdemStore
}

func NewServer(repo Store) *Server {
	return &Server{repo: repo, idem: httpx.NewIdemStore()}
}

func (s *Server) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /parties", s.createParty)
	mux.HandleFunc("GET /parties", s.listParties)
	mux.HandleFunc("GET /parties/{id}", s.getParty)
	mux.HandleFunc("PUT /parties/{id}", s.updateParty)
	mux.HandleFunc("DELETE /parties/{id}", s.deleteParty)

	mux.HandleFunc("GET /parties/{id}/roles", s.listPartyRoles)
	mux.HandleFunc("POST /parties/{id}/roles", s.assignPartyRole)
	mux.HandleFunc("DELETE /parties/{id}/roles/{roleId}", s.deletePartyRole)

	mux.HandleFunc("GET /parties/{id}/partner-functions", s.listPartnerFunctions)
	mux.HandleFunc("POST /parties/{id}/partner-functions", s.createPartnerFunction)
	mux.HandleFunc("DELETE /parties/{id}/partner-functions/{functionId}", s.deletePartnerFunction)

	mux.HandleFunc("POST /items", s.createItem)
	mux.HandleFunc("GET /items", s.listItems)
	mux.HandleFunc("GET /items/{id}", s.getItem)
	mux.HandleFunc("PUT /items/{id}", s.updateItem)
	mux.HandleFunc("DELETE /items/{id}", s.deleteItem)

	mux.HandleFunc("GET /items/{id}/views", s.listItemViews)
	mux.HandleFunc("POST /items/{id}/views", s.createItemView)
	mux.HandleFunc("DELETE /items/{id}/views/{viewId}", s.deleteItemView)
	mux.HandleFunc("GET /items/{id}/variant-characteristics", s.listVariantCharacteristics)
	mux.HandleFunc("POST /items/{id}/variant-characteristics", s.createVariantCharacteristic)
	mux.HandleFunc("DELETE /items/{id}/variant-characteristics/{characteristicId}", s.deleteVariantCharacteristic)
	mux.HandleFunc("POST /items/{id}/uoms", s.createItemUOM)
	mux.HandleFunc("GET /items/{id}/uom-conversions", s.convertItemUOM)
}

func requireRead(w http.ResponseWriter, r *http.Request) ([]uuid.UUID, bool) {
	if err := httpx.RequirePermission(r, "masterdata:read"); err != nil {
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
	return httpx.RequireWrite(w, r, "masterdata:write")
}
