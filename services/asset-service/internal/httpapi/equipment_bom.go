package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/asset-service/internal/astdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type equipmentBOMLineDTO struct {
	ID               uuid.UUID  `json:"id"`
	LineNo           int32      `json:"lineNo"`
	ComponentAssetID *uuid.UUID `json:"componentAssetId,omitempty"`
	ComponentItemID  *uuid.UUID `json:"componentItemId,omitempty"`
	Quantity         string     `json:"quantity"`
	Uom              string     `json:"uom"`
	RowVersion       int32      `json:"rowVersion"`
}

type equipmentBOMDTO struct {
	ID            uuid.UUID             `json:"id"`
	ParentAssetID uuid.UUID             `json:"parentAssetId"`
	BomNo         string                `json:"bomNo"`
	Description   *string               `json:"description,omitempty"`
	Status        string                `json:"status"`
	RowVersion    int32                 `json:"rowVersion"`
	Lines         []equipmentBOMLineDTO `json:"lines,omitempty"`
}

func assetMustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

func (s *Server) createEquipmentBOM(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "asset:write")
	if !ok {
		return
	}
	var req struct {
		ParentAssetID string  `json:"parentAssetId"`
		BomNo         string  `json:"bomNo"`
		Description   *string `json:"description"`
		Status        string  `json:"status"`
		Lines         []struct {
			LineNo           int32   `json:"lineNo"`
			ComponentAssetID *string `json:"componentAssetId"`
			ComponentItemID  *string `json:"componentItemId"`
			Quantity         string  `json:"quantity"`
			Uom              string  `json:"uom"`
		} `json:"lines"`
	}
	idemKey, idemHash, release, handled := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if handled {
		return
	}
	defer release()

	bomNo := strings.TrimSpace(req.BomNo)
	if bomNo == "" || strings.TrimSpace(req.ParentAssetID) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("bomNo dan parentAssetId wajib diisi"))
		return
	}
	parentID, err := httpx.ParseUUIDParam("parentAssetId", req.ParentAssetID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = "Active"
	}
	if status != "Active" && status != "Inactive" {
		httpx.WriteError(w, r, httpx.BadRequest("status harus Active atau Inactive"))
		return
	}
	lines := make([]astdb.CreateEquipmentBOMLineParams, 0, len(req.Lines))
	seenLine := make(map[int32]bool, len(req.Lines))
	for _, l := range req.Lines {
		if l.LineNo <= 0 || seenLine[l.LineNo] {
			httpx.WriteError(w, r, httpx.BadRequest("lineNo harus unik dan > 0"))
			return
		}
		seenLine[l.LineNo] = true
		var compAssetID, compItemID *uuid.UUID
		if l.ComponentAssetID != nil && strings.TrimSpace(*l.ComponentAssetID) != "" {
			id, err := httpx.ParseUUIDParam("componentAssetId", *l.ComponentAssetID)
			if err != nil {
				httpx.WriteError(w, r, err)
				return
			}
			compAssetID = &id
		}
		if l.ComponentItemID != nil && strings.TrimSpace(*l.ComponentItemID) != "" {
			id, err := httpx.ParseUUIDParam("componentItemId", *l.ComponentItemID)
			if err != nil {
				httpx.WriteError(w, r, err)
				return
			}
			compItemID = &id
		}
		if compAssetID == nil && compItemID == nil {
			httpx.WriteError(w, r, httpx.BadRequest("componentAssetId atau componentItemId wajib diisi"))
			return
		}
		qtyNum, err := platform.ParseNumeric(l.Quantity)
		if err != nil || platform.NumericToRat(qtyNum).Sign() <= 0 {
			httpx.WriteError(w, r, httpx.BadRequest("quantity harus > 0"))
			return
		}
		uom := strings.ToUpper(strings.TrimSpace(l.Uom))
		if uom == "" {
			uom = "PCS"
		}
		lines = append(lines, astdb.CreateEquipmentBOMLineParams{
			OrganizationID: scope[0], LineNo: l.LineNo, ComponentAssetID: compAssetID,
			ComponentItemID: compItemID, Quantity: qtyNum, Uom: uom, CreatedBy: user,
		})
	}
	created, err := s.store.CreateEquipmentBOMWithLinesAndEmit(r.Context(), scope, astdb.CreateEquipmentBOMParams{
		OrganizationID: scope[0], ParentAssetID: parentID, BomNo: bomNo,
		Description: req.Description, Status: status, CreatedBy: user,
	}, lines, astdb.InsertOutboxParams{
		AggregateType: "EquipmentBOM", EventType: "asset.equipment_bom.created",
		Payload: assetMustJSON(map[string]any{
			"bomNo": bomNo, "parentAssetId": parentID.String(), "lineCount": len(lines),
		}),
		OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "nomor equipment BOM sudah dipakai"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, idemHash, http.StatusCreated, created.RowVersion, equipmentBOMDTO{
		ID: created.ID, ParentAssetID: created.ParentAssetID, BomNo: created.BomNo,
		Description: created.Description, Status: created.Status, RowVersion: created.RowVersion,
	})
}

func (s *Server) listEquipmentBOMs(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "asset:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var parentID *uuid.UUID
	if v := strings.TrimSpace(r.URL.Query().Get("parentAssetId")); v != "" {
		id, err := httpx.ParseUUIDParam("parentAssetId", v)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		parentID = &id
	}
	var status *string
	if v := strings.TrimSpace(r.URL.Query().Get("status")); v != "" && v != "ALL" {
		status = &v
	}
	rows, total, err := s.store.ListEquipmentBOMsWithCount(r.Context(), scope, astdb.ListEquipmentBOMsParams{
		Limit: limit, Offset: offset, ParentAssetID: parentID, Status: status,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]equipmentBOMDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, equipmentBOMDTO{
			ID: row.ID, ParentAssetID: row.ParentAssetID, BomNo: row.BomNo,
			Description: row.Description, Status: row.Status, RowVersion: row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) getEquipmentBOM(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "asset:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	detail, err := s.store.GetEquipmentBOM(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "equipment BOM tidak ditemukan"))
		return
	}
	lines := make([]equipmentBOMLineDTO, 0, len(detail.Lines))
	for _, l := range detail.Lines {
		lines = append(lines, equipmentBOMLineDTO{
			ID: l.ID, LineNo: l.LineNo, ComponentAssetID: l.ComponentAssetID,
			ComponentItemID: l.ComponentItemID, Quantity: platform.FormatNumeric(l.Quantity, 4),
			Uom: l.Uom, RowVersion: l.RowVersion,
		})
	}
	h := detail.Header
	httpx.WriteIDResponse(w, http.StatusOK, h.RowVersion, equipmentBOMDTO{
		ID: h.ID, ParentAssetID: h.ParentAssetID, BomNo: h.BomNo,
		Description: h.Description, Status: h.Status, RowVersion: h.RowVersion, Lines: lines,
	})
}

func (s *Server) updateEquipmentBOM(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "asset:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rv, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		Description *string `json:"description"`
		Status      string  `json:"status"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, httpx.BadRequest(err.Error()))
		return
	}
	status := strings.TrimSpace(req.Status)
	if status != "Active" && status != "Inactive" {
		httpx.WriteError(w, r, httpx.BadRequest("status harus Active atau Inactive"))
		return
	}
	version, err := s.store.UpdateEquipmentBOMAndEmit(r.Context(), scope, astdb.UpdateEquipmentBOMParams{
		ID: id, RowVersion: rv, Description: req.Description, Status: status, UpdatedBy: &user,
	}, astdb.InsertOutboxParams{
		AggregateType: "EquipmentBOM", EventType: "asset.equipment_bom.updated",
		Payload:        assetMustJSON(map[string]any{"id": id.String(), "status": status}),
		OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, version, map[string]any{
		"id": id.String(), "status": status, "rowVersion": version,
	})
}

func (s *Server) deleteEquipmentBOM(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "asset:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rv, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	n, err := s.store.SoftDeleteEquipmentBOMAndEmit(r.Context(), scope, astdb.SoftDeleteEquipmentBOMParams{
		ID: id, RowVersion: rv, UpdatedBy: &user,
	}, astdb.InsertOutboxParams{
		AggregateType: "EquipmentBOM", EventType: "asset.equipment_bom.deleted",
		Payload:        assetMustJSON(map[string]any{"id": id.String()}),
		OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "equipment BOM tidak ditemukan atau rowVersion tidak cocok"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
