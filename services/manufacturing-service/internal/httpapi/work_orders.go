package httpapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/manufacturing-service/internal/manufacturingdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (s *Server) createWO(w http.ResponseWriter, r *http.Request) {
	if err := httpx.RequirePermission(r, "manufacturing:write"); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	user, err := httpx.RequireUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req woUpsertReq
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	if strings.TrimSpace(req.WoNo) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("woNo wajib diisi"))
		return
	}
	prodID, err := httpx.ParseUUIDParam("productItemId", req.ProductItemID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	bomID, err := httpx.ParseUUIDParam("bomId", req.BomID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	qtyNum, err := platform.ParseNumeric(req.PlannedQty)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("plannedQty tidak valid"))
		return
	}
	if qr := platform.NumericToRat(qtyNum); qr == nil || qr.Sign() <= 0 {
		httpx.WriteError(w, r, httpx.BadRequest("plannedQty harus > 0"))
		return
	}
	bom, err := s.repo.GetBOM(r.Context(), scope, bomID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.Unprocessable("BOM_NOT_FOUND", "bill of material tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if !bom.Header.IsActive {
		httpx.WriteError(w, r, httpx.Unprocessable("BOM_INACTIVE", "bill of material tidak aktif"))
		return
	}
	if bom.Header.ProductItemID != prodID {
		httpx.WriteError(w, r, httpx.Unprocessable("BOM_PRODUCT_MISMATCH", "bomId tidak sesuai dengan productItemId work order"))
		return
	}
	var soRef *string
	if sr := strings.TrimSpace(req.SalesOrderRef); sr != "" {
		soRef = &sr
	}
	created, err := s.repo.CreateWorkOrder(r.Context(), scope, manufacturingdb.CreateWorkOrderParams{
		OrganizationID: scope[0],
		WoNo:           strings.TrimSpace(req.WoNo),
		ProductItemID:  prodID,
		BomID:          bomID,
		PlannedQty:     qtyNum,
		SalesOrderRef:  soRef,
		CorrelationID:  httpx.CorrelationUUID(r),
		CreatedBy:      user,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "nomor work order sudah dipakai"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, woDTO{
		ID:            created.ID.String(),
		WoNo:          strings.TrimSpace(req.WoNo),
		ProductItemID: prodID.String(),
		BomID:         bomID.String(),
		PlannedQty:    platform.FormatNumeric(qtyNum, 4),
		SalesOrderRef: req.SalesOrderRef,
		Status:        created.Status,
		RowVersion:    created.RowVersion,
	})
}

func (s *Server) listWOs(w http.ResponseWriter, r *http.Request) {
	if err := httpx.RequirePermission(r, "manufacturing:read"); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var statusFilter *string
	if st := strings.TrimSpace(r.URL.Query().Get("status")); st != "" {
		statusFilter = &st
	}
	rows, total, err := s.repo.ListWithCount(r.Context(), scope, manufacturingdb.ListWorkOrdersParams{
		Limit:  limit,
		Offset: offset,
		Status: statusFilter,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]woDTO, 0, len(rows))
	for _, wo := range rows {
		dto := woDTO{
			ID:            wo.ID.String(),
			WoNo:          wo.WoNo,
			ProductItemID: wo.ProductItemID.String(),
			BomID:         wo.BomID.String(),
			PlannedQty:    platform.FormatNumeric(wo.PlannedQty, 4),
			ProducedQty:   platform.FormatNumeric(wo.ProducedQty, 4),
			Status:        wo.Status,
			RowVersion:    wo.RowVersion,
		}
		if wo.SalesOrderRef != nil {
			dto.SalesOrderRef = *wo.SalesOrderRef
		}
		out = append(out, dto)
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) getWO(w http.ResponseWriter, r *http.Request) {
	if err := httpx.RequirePermission(r, "manufacturing:read"); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	wo, err := s.repo.GetByID(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("work order tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	dto := woDTO{
		ID:            wo.ID.String(),
		WoNo:          wo.WoNo,
		ProductItemID: wo.ProductItemID.String(),
		BomID:         wo.BomID.String(),
		PlannedQty:    platform.FormatNumeric(wo.PlannedQty, 4),
		ProducedQty:   platform.FormatNumeric(wo.ProducedQty, 4),
		Status:        wo.Status,
		RowVersion:    wo.RowVersion,
	}
	if wo.SalesOrderRef != nil {
		dto.SalesOrderRef = *wo.SalesOrderRef
	}
	httpx.WriteIDResponse(w, http.StatusOK, wo.RowVersion, dto)
}

func (s *Server) updateWO(w http.ResponseWriter, r *http.Request) {
	if err := httpx.RequirePermission(r, "manufacturing:write"); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	user, err := httpx.RequireUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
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
	var req woUpsertReq
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	prodID, err := httpx.ParseUUIDParam("productItemId", req.ProductItemID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	bomID, err := httpx.ParseUUIDParam("bomId", req.BomID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	qtyNum, err := platform.ParseNumeric(req.PlannedQty)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("plannedQty tidak valid"))
		return
	}
	if qr := platform.NumericToRat(qtyNum); qr == nil || qr.Sign() <= 0 {
		httpx.WriteError(w, r, httpx.BadRequest("plannedQty harus > 0"))
		return
	}
	bom, err := s.repo.GetBOM(r.Context(), scope, bomID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.Unprocessable("BOM_NOT_FOUND", "bill of material tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if !bom.Header.IsActive {
		httpx.WriteError(w, r, httpx.Unprocessable("BOM_INACTIVE", "bill of material tidak aktif"))
		return
	}
	if bom.Header.ProductItemID != prodID {
		httpx.WriteError(w, r, httpx.Unprocessable("BOM_PRODUCT_MISMATCH", "bomId tidak sesuai dengan productItemId work order"))
		return
	}
	var soRef *string
	if sr := strings.TrimSpace(req.SalesOrderRef); sr != "" {
		soRef = &sr
	}
	newVer, n, err := s.repo.UpdatePlanned(r.Context(), scope, manufacturingdb.UpdatePlannedWorkOrderParams{
		ID:            id,
		RowVersion:    rowVer,
		ProductItemID: prodID,
		BomID:         bomID,
		PlannedQty:    qtyNum,
		SalesOrderRef: soRef,
		UpdatedBy:     &user,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("STALE_ROW_VERSION", "rowVersion basi atau status bukan Planned"))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, newVer, woDTO{
		ID:            id.String(),
		ProductItemID: prodID.String(),
		BomID:         bomID.String(),
		PlannedQty:    platform.FormatNumeric(qtyNum, 4),
		SalesOrderRef: req.SalesOrderRef,
		Status:        "Planned",
		RowVersion:    newVer,
	})
}

func (s *Server) deleteWO(w http.ResponseWriter, r *http.Request) {
	if err := httpx.RequirePermission(r, "manufacturing:write"); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	user, err := httpx.RequireUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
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
	n, err := s.repo.DeletePlanned(r.Context(), scope, manufacturingdb.SoftDeletePlannedWorkOrderParams{
		ID:         id,
		RowVersion: rowVer,
		UpdatedBy:  &user,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("STALE_ROW_VERSION", "rowVersion basi atau status bukan Planned"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
