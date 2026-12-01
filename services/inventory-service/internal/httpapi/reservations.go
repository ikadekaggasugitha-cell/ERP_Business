package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/inventory-service/internal/inventorydb"
	"github.com/sinergiinvestasiproperti/erp/services/inventory-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (s *Server) createReservation(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "inventory:write")
	if !ok {
		return
	}
	var req reservationReq
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	itemID, err := httpx.ParseUUIDParam("itemId", req.ItemID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	whID, err := httpx.ParseUUIDParam("warehouseId", req.WarehouseID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	qtyNum, err := platform.ParseNumeric(req.ReservedQty)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("reservedQty tidak valid"))
		return
	}
	qtyRat := platform.NumericToRat(qtyNum)
	if qtyRat == nil || qtyRat.Sign() <= 0 {
		httpx.WriteError(w, r, httpx.BadRequest("reservedQty harus > 0"))
		return
	}
	payload, _ := json.Marshal(map[string]any{
		"itemId":        itemID.String(),
		"warehouseId":   whID.String(),
		"reservedQty":   platform.FormatNumeric(qtyNum, 4),
		"salesOrderRef": req.SalesOrderRef,
	})
	ev := inventorydb.InsertOutboxParams{
		AggregateType:  "StockReservation",
		EventType:      "inventory.stock.reserved",
		Payload:        payload,
		OrganizationID: scope[0],
		CorrelationID:  httpx.CorrelationUUID(r),
	}
	created, err := s.repo.CreateReservationAndEmit(r.Context(), scope, inventorydb.CreateReservationParams{
		OrganizationID: scope[0],
		ItemID:         itemID,
		WarehouseID:    whID,
		ReservedQty:    qtyNum,
		SalesOrderRef:  strings.TrimSpace(req.SalesOrderRef),
		CreatedBy:      user,
	}, ev)
	if err != nil {
		if errors.Is(err, repository.ErrInsufficientStock) {
			httpx.WriteError(w, r, httpx.Unprocessable("INSUFFICIENT_STOCK", "stok tersedia tidak mencukupi"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, reservationDTO{
		ID:            created.ID.String(),
		ItemID:        itemID.String(),
		WarehouseID:   whID.String(),
		ReservedQty:   platform.FormatNumeric(qtyNum, 4),
		SalesOrderRef: strings.TrimSpace(req.SalesOrderRef),
		Status:        created.Status,
		RowVersion:    created.RowVersion,
	})
}

func (s *Server) issueReservation(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "inventory:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rowVer, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var body struct {
		Amount string `json:"amount"`
	}
	if err := httpx.DecodeOptionalJSON(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	amountNum, err := platform.ParseOptionalNumeric(body.Amount)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("amount tidak valid"))
		return
	}
	if amtRat := platform.NumericToRat(amountNum); amtRat != nil && amtRat.Sign() < 0 {
		httpx.WriteError(w, r, httpx.BadRequest("amount tidak boleh negatif"))
		return
	}
	res, err := s.repo.GetByID(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("reservation tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	qtyStr := platform.FormatNumeric(res.ReservedQty, 4)
	payload, _ := json.Marshal(map[string]any{
		"itemId":      res.ItemID.String(),
		"warehouseId": res.WarehouseID.String(),
		"issuedQty":   qtyStr,
		"qty":         qtyStr,
		"amount":      platform.FormatNumeric(amountNum, 4),
		"reference":   res.SalesOrderRef,
	})
	corrID := httpx.CorrelationUUID(r)
	ev := inventorydb.InsertOutboxParams{
		AggregateType:  "StockReservation",
		AggregateID:    id,
		EventType:      "inventory.goods.issued",
		Payload:        payload,
		OrganizationID: res.OrganizationID,
		CorrelationID:  corrID,
	}
	moveDate := pgtype.Date{Time: time.Now().UTC(), Valid: true}
	newVer, n, err := s.repo.IssueAndEmit(r.Context(), scope, inventorydb.IssueReservationParams{
		ID:         id,
		RowVersion: rowVer,
		UpdatedBy:  &user,
	}, corrID, moveDate, ev)
	if err != nil {
		if errors.Is(err, repository.ErrInsufficientStock) {
			httpx.WriteError(w, r, httpx.Unprocessable("INSUFFICIENT_STOCK", "stok on-hand tidak mencukupi"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("STALE_ROW_VERSION", "rowVersion basi atau status bukan Reserved"))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, newVer, reservationDTO{
		ID:         id.String(),
		Status:     "Consumed",
		RowVersion: newVer,
	})
}

func (s *Server) releaseReservation(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "inventory:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rowVer, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	newVer, n, err := s.repo.ReleaseReservation(r.Context(), scope, inventorydb.ReleaseReservationParams{
		ID:         id,
		RowVersion: rowVer,
		UpdatedBy:  &user,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("STALE_ROW_VERSION", "rowVersion basi atau status bukan Reserved"))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, newVer, reservationDTO{
		ID:         id.String(),
		Status:     "Released",
		RowVersion: newVer,
	})
}

func (s *Server) getReservation(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "inventory:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	res, err := s.repo.GetByID(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("reservation tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, res.RowVersion, reservationDTO{
		ID:            res.ID.String(),
		ItemID:        res.ItemID.String(),
		WarehouseID:   res.WarehouseID.String(),
		ReservedQty:   platform.FormatNumeric(res.ReservedQty, 4),
		SalesOrderRef: res.SalesOrderRef,
		Status:        res.Status,
		RowVersion:    res.RowVersion,
	})
}

func (s *Server) listReservations(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "inventory:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListWithCount(r.Context(), scope, inventorydb.ListReservationsParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]reservationDTO, 0, len(rows))
	for _, res := range rows {
		out = append(out, reservationDTO{
			ID:            res.ID.String(),
			ItemID:        res.ItemID.String(),
			WarehouseID:   res.WarehouseID.String(),
			ReservedQty:   platform.FormatNumeric(res.ReservedQty, 4),
			SalesOrderRef: res.SalesOrderRef,
			Status:        res.Status,
			RowVersion:    res.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}
