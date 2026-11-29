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
	DeleteParty(ctx context.Context, scope []uuid.UUID, arg masterdatadb.DeletePartyParams) (int64, error)

	CreateItemAndEmit(ctx context.Context, scope []uuid.UUID, arg masterdatadb.CreateItemParams, ev masterdatadb.InsertOutboxParams) (masterdatadb.CreateItemRow, error)
	GetItemWithUOMs(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (masterdatadb.MdItem, []masterdatadb.ListItemUOMsRow, error)
	ListItemsWithCount(ctx context.Context, scope []uuid.UUID, arg masterdatadb.ListItemsParams) ([]masterdatadb.ListItemsRow, int64, error)
	UpdateItemAndEmit(ctx context.Context, scope []uuid.UUID, arg masterdatadb.UpdateItemParams, ev masterdatadb.InsertOutboxParams) (int32, error)
	DeleteItem(ctx context.Context, scope []uuid.UUID, arg masterdatadb.DeleteItemParams) (int64, error)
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

	mux.HandleFunc("POST /items", s.createItem)
	mux.HandleFunc("GET /items", s.listItems)
	mux.HandleFunc("GET /items/{id}", s.getItem)
	mux.HandleFunc("PUT /items/{id}", s.updateItem)
	mux.HandleFunc("DELETE /items/{id}", s.deleteItem)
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
	if err := httpx.RequirePermission(r, "masterdata:write"); err != nil {
		httpx.WriteError(w, r, err)
		return nil, uuid.Nil, false
	}
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return nil, uuid.Nil, false
	}
	actor, err := httpx.RequireUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return nil, uuid.Nil, false
	}
	return scope, actor, true
}
