package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/inventory-service/internal/inventorydb"
	"github.com/sinergiinvestasiproperti/erp/services/inventory-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (s *Server) createWarehouse(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "inventory:write")
	if !ok {
		return
	}
	var req warehouseReq
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	if strings.TrimSpace(req.Code) == "" || strings.TrimSpace(req.Name) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("code dan name wajib diisi"))
		return
	}
	orgRef := scope[0]
	if strings.TrimSpace(req.OrganizationRefID) != "" {
		var err error
		if orgRef, err = httpx.ParseUUIDParam("organizationRefId", req.OrganizationRefID); err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		if orgRef == platform.SystemOrgID || !invOrgInScope(scope, orgRef) {
			httpx.WriteError(w, r, httpx.Forbidden("organizationRefId di luar scope organisasi"))
			return
		}
	}
	created, err := s.repo.CreateWarehouse(r.Context(), scope, inventorydb.CreateWarehouseParams{
		OrganizationID:    scope[0],
		Code:              strings.TrimSpace(req.Code),
		Name:              strings.TrimSpace(req.Name),
		OrganizationRefID: orgRef,
		CreatedBy:         user,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "kode warehouse sudah dipakai"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, warehouseDTO{
		ID:                created.ID.String(),
		Code:              created.Code,
		Name:              created.Name,
		OrganizationRefID: created.OrganizationRefID.String(),
		RowVersion:        created.RowVersion,
	})
}

func invOrgInScope(scope []uuid.UUID, target uuid.UUID) bool {
	if target == platform.SystemOrgID {
		return false
	}
	for _, id := range scope {
		if id == target {
			return true
		}
	}
	return false
}

func (s *Server) listWarehouses(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "inventory:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListWarehousesWithCount(r.Context(), scope, inventorydb.ListWarehousesParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]warehouseDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, warehouseDTO{
			ID:                row.ID.String(),
			Code:              row.Code,
			Name:              row.Name,
			OrganizationRefID: row.OrganizationRefID.String(),
			RowVersion:        row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) listStockBalances(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "inventory:read")
	if !ok {
		return
	}
	whID, itemID, err := parseStockFilters(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListStockBalancesWithCount(r.Context(), scope, inventorydb.ListStockBalancesParams{
		Limit:       limit,
		Offset:      offset,
		WarehouseID: whID,
		ItemID:      itemID,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]stockBalanceDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, stockBalanceDTO{
			ID:           row.ID.String(),
			WarehouseID:  row.WarehouseID.String(),
			ItemID:       row.ItemID.String(),
			OnHandQty:    platform.FormatNumeric(row.OnHandQty, 4),
			ReservedQty:  platform.FormatNumeric(row.ReservedQty, 4),
			AvailableQty: platform.FormatNumeric(row.AvailableQty, 4),
			AvgCost:      platform.FormatNumeric(row.AvgCost, 4),
			RowVersion:   row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createStockMovement(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "inventory:write")
	if !ok {
		return
	}
	var req stockMovementReq
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	whID, err := httpx.ParseUUIDParam("warehouseId", req.WarehouseID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	itemID, err := httpx.ParseUUIDParam("itemId", req.ItemID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	switch req.MovementType {
	case "Receipt", "Issue", "Adjustment":
	default:
		httpx.WriteError(w, r, httpx.BadRequest("movementType harus Receipt, Issue, atau Adjustment"))
		return
	}
	qtyNum, err := platform.ParseNumeric(req.Quantity)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("quantity tidak valid"))
		return
	}
	qtyRat := platform.NumericToRat(qtyNum)
	if qtyRat == nil || qtyRat.Sign() == 0 {
		httpx.WriteError(w, r, httpx.BadRequest("quantity tidak boleh 0"))
		return
	}
	if req.MovementType == "Receipt" && qtyRat.Sign() < 0 {
		httpx.WriteError(w, r, httpx.BadRequest("receipt quantity harus > 0"))
		return
	}
	unitCost, err := platform.ParseOptionalNumeric(req.UnitCost)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("unitCost tidak valid"))
		return
	}
	if ucRat := platform.NumericToRat(unitCost); ucRat != nil && ucRat.Sign() < 0 {
		httpx.WriteError(w, r, httpx.BadRequest("unitCost tidak boleh negatif"))
		return
	}
	moveDate := pgtype.Date{Time: time.Now().UTC(), Valid: true}
	if strings.TrimSpace(req.MovementDate) != "" {
		if moveDate, err = platform.ParseDate(req.MovementDate); err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("movementDate harus YYYY-MM-DD"))
			return
		}
	}
	var docRef *string
	if d := strings.TrimSpace(req.SourceDocumentRef); d != "" {
		docRef = &d
	}
	created, err := s.repo.RecordStockMovement(r.Context(), scope, inventorydb.CreateStockMovementParams{
		OrganizationID:    scope[0],
		MovementDate:      moveDate,
		WarehouseID:       whID,
		ItemID:            itemID,
		MovementType:      req.MovementType,
		Quantity:          qtyNum,
		SourceDocumentRef: docRef,
		CorrelationID:     httpx.CorrelationUUID(r),
		CreatedBy:         user,
	}, unitCost)
	if err != nil {
		if errors.Is(err, repository.ErrInsufficientStock) {
			httpx.WriteError(w, r, httpx.Unprocessable("INSUFFICIENT_STOCK", "stok tersedia tidak mencukupi"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, stockMovementDTO{
		ID:                created.ID.String(),
		MovementDate:      platform.FormatDate(created.MovementDate),
		WarehouseID:       whID.String(),
		ItemID:            itemID.String(),
		MovementType:      req.MovementType,
		Quantity:          platform.FormatNumeric(qtyNum, 4),
		SourceDocumentRef: req.SourceDocumentRef,
		RowVersion:        created.RowVersion,
	})
}

func (s *Server) listStockMovements(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "inventory:read")
	if !ok {
		return
	}
	whID, itemID, err := parseStockFilters(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListStockMovementsWithCount(r.Context(), scope, inventorydb.ListStockMovementsParams{
		Limit:       limit,
		Offset:      offset,
		WarehouseID: whID,
		ItemID:      itemID,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]stockMovementDTO, 0, len(rows))
	for _, row := range rows {
		dto := stockMovementDTO{
			ID:           row.ID.String(),
			MovementDate: platform.FormatDate(row.MovementDate),
			WarehouseID:  row.WarehouseID.String(),
			ItemID:       row.ItemID.String(),
			MovementType: row.MovementType,
			Quantity:     platform.FormatNumeric(row.Quantity, 4),
			RowVersion:   row.RowVersion,
		}
		if row.SourceDocumentRef != nil {
			dto.SourceDocumentRef = *row.SourceDocumentRef
		}
		out = append(out, dto)
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func parseStockFilters(r *http.Request) (*uuid.UUID, *uuid.UUID, error) {
	var whPtr, itemPtr *uuid.UUID
	if w := strings.TrimSpace(r.URL.Query().Get("warehouseId")); w != "" {
		id, err := httpx.ParseUUIDParam("warehouseId", w)
		if err != nil {
			return nil, nil, err
		}
		whPtr = &id
	}
	if it := strings.TrimSpace(r.URL.Query().Get("itemId")); it != "" {
		id, err := httpx.ParseUUIDParam("itemId", it)
		if err != nil {
			return nil, nil, err
		}
		itemPtr = &id
	}
	return whPtr, itemPtr, nil
}
