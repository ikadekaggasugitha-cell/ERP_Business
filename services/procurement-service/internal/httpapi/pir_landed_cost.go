package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/procurement-service/internal/procurementdb"
	"github.com/sinergiinvestasiproperti/erp/services/procurement-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type pirDTO struct {
	ID           string  `json:"id"`
	InfoRecordNo string  `json:"infoRecordNo"`
	VendorID     string  `json:"vendorId"`
	ItemID       string  `json:"itemId"`
	UnitPrice    string  `json:"unitPrice"`
	CurrencyCode string  `json:"currencyCode"`
	MinOrderQty  string  `json:"minOrderQty"`
	LeadTimeDays int32   `json:"leadTimeDays"`
	ValidFrom    string  `json:"validFrom"`
	ValidTo      *string `json:"validTo"`
	IsActive     bool    `json:"isActive"`
	RowVersion   int32   `json:"rowVersion"`
}

func pirRowToDTO(r procurementdb.ListPurchasingInfoRecordsRow) pirDTO {
	var vt *string
	if r.ValidTo.Valid {
		s := platform.FormatDate(r.ValidTo)
		vt = &s
	}
	return pirDTO{
		ID: r.ID.String(), InfoRecordNo: r.InfoRecordNo, VendorID: r.VendorID.String(), ItemID: r.ItemID.String(),
		UnitPrice: platform.FormatNumeric(r.UnitPrice, 4), CurrencyCode: r.CurrencyCode,
		MinOrderQty: platform.FormatNumeric(r.MinOrderQty, 4), LeadTimeDays: r.LeadTimeDays,
		ValidFrom: platform.FormatDate(r.ValidFrom), ValidTo: vt, IsActive: r.IsActive, RowVersion: r.RowVersion,
	}
}

func (s *Server) listPIRs(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "procurement:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var vendorPtr, itemPtr *uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("vendorId")); raw != "" {
		id, err := httpx.ParseUUIDParam("vendorId", raw)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		vendorPtr = &id
	}
	if raw := strings.TrimSpace(r.URL.Query().Get("itemId")); raw != "" {
		id, err := httpx.ParseUUIDParam("itemId", raw)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		itemPtr = &id
	}
	rows, total, err := s.repo.ListPIRsWithCount(r.Context(), scope, procurementdb.ListPurchasingInfoRecordsParams{
		Limit: limit, Offset: offset, VendorID: vendorPtr, ItemID: itemPtr,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]pirDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, pirRowToDTO(row))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out, Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createPIR(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "procurement:write")
	if !ok {
		return
	}
	var req struct {
		InfoRecordNo string `json:"infoRecordNo"`
		VendorID     string `json:"vendorId"`
		ItemID       string `json:"itemId"`
		UnitPrice    string `json:"unitPrice"`
		CurrencyCode string `json:"currencyCode"`
		MinOrderQty  string `json:"minOrderQty"`
		LeadTimeDays *int32 `json:"leadTimeDays"`
		ValidFrom    string `json:"validFrom"`
		ValidTo      string `json:"validTo"`
		IsActive     *bool  `json:"isActive"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	no := strings.TrimSpace(req.InfoRecordNo)
	if no == "" {
		httpx.WriteError(w, r, httpx.BadRequest("infoRecordNo wajib diisi"))
		return
	}
	vendorID, err := httpx.ParseUUIDParam("vendorId", req.VendorID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	itemID, err := httpx.ParseUUIDParam("itemId", req.ItemID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	priceRaw := strings.TrimSpace(req.UnitPrice)
	if priceRaw == "" {
		priceRaw = "0"
	}
	priceNum, err := platform.ParseNumeric(priceRaw)
	if err != nil || platform.NumericToRat(priceNum).Sign() < 0 {
		httpx.WriteError(w, r, httpx.BadRequest("unitPrice harus >= 0"))
		return
	}
	minQtyRaw := strings.TrimSpace(req.MinOrderQty)
	if minQtyRaw == "" {
		minQtyRaw = "1"
	}
	minQtyNum, err := platform.ParseNumeric(minQtyRaw)
	if err != nil || platform.NumericToRat(minQtyNum).Sign() <= 0 {
		httpx.WriteError(w, r, httpx.BadRequest("minOrderQty harus > 0"))
		return
	}
	vf, err := platform.ParseDate(req.ValidFrom)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("validFrom harus YYYY-MM-DD"))
		return
	}
	var vt pgtype.Date
	if raw := strings.TrimSpace(req.ValidTo); raw != "" {
		vt, err = platform.ParseDate(raw)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("validTo harus YYYY-MM-DD"))
			return
		}
		if vt.Time.Before(vf.Time) {
			httpx.WriteError(w, r, httpx.BadRequest("validTo harus >= validFrom"))
			return
		}
	}
	lead := int32(0)
	if req.LeadTimeDays != nil {
		if *req.LeadTimeDays < 0 {
			httpx.WriteError(w, r, httpx.BadRequest("leadTimeDays tidak boleh negatif"))
			return
		}
		lead = *req.LeadTimeDays
	}
	curr := strings.ToUpper(httpx.DefaultString(req.CurrencyCode, "IDR"))
	if len(curr) != 3 {
		httpx.WriteError(w, r, httpx.BadRequest("currencyCode harus 3 huruf"))
		return
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	payload, _ := json.Marshal(map[string]any{
		"infoRecordNo": no, "vendorId": vendorID.String(), "itemId": itemID.String(),
		"unitPrice": platform.FormatNumeric(priceNum, 4), "currencyCode": curr,
	})
	created, err := s.repo.CreatePIRAndEmit(r.Context(), scope, procurementdb.CreatePurchasingInfoRecordParams{
		OrganizationID: scope[0], InfoRecordNo: no, VendorID: vendorID, ItemID: itemID,
		UnitPrice: priceNum, CurrencyCode: curr, MinOrderQty: minQtyNum, LeadTimeDays: lead,
		ValidFrom: vf, ValidTo: vt, IsActive: active, CreatedBy: user,
	}, procurementdb.InsertOutboxParams{
		AggregateType: "PurchasingInfoRecord", EventType: "procurement.pir.upserted",
		Payload: payload, OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "purchasing info record sudah ada"))
		return
	}
	var vtOut *string
	if vt.Valid {
		s := platform.FormatDate(vt)
		vtOut = &s
	}
	dto := pirDTO{
		ID: created.ID.String(), InfoRecordNo: no, VendorID: vendorID.String(), ItemID: itemID.String(),
		UnitPrice: platform.FormatNumeric(priceNum, 4), CurrencyCode: curr,
		MinOrderQty: platform.FormatNumeric(minQtyNum, 4), LeadTimeDays: lead,
		ValidFrom: platform.FormatDate(vf), ValidTo: vtOut, IsActive: active, RowVersion: created.RowVersion,
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, dto)
}

func (s *Server) getPIR(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "procurement:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.repo.GetPIR(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("purchasing info record tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"id": row.ID, "organizationId": row.OrganizationID, "infoRecordNo": row.InfoRecordNo,
		"vendorId": row.VendorID, "itemId": row.ItemID, "unitPrice": platform.FormatNumeric(row.UnitPrice, 4),
		"currencyCode": row.CurrencyCode, "minOrderQty": platform.FormatNumeric(row.MinOrderQty, 4),
		"leadTimeDays": row.LeadTimeDays, "validFrom": platform.FormatDate(row.ValidFrom),
		"validTo": func() *string {
			if row.ValidTo.Valid {
				s := platform.FormatDate(row.ValidTo)
				return &s
			}
			return nil
		}(),
		"isActive": row.IsActive, "rowVersion": row.RowVersion,
	})
}

func (s *Server) deletePIR(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "procurement:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	existing, err := s.repo.GetPIR(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("purchasing info record tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if existing.RowVersion != ver {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "row_version purchasing info record tidak cocok"))
		return
	}
	payload, _ := json.Marshal(map[string]any{"id": id.String(), "deleted": true})
	n, err := s.repo.DeletePIRAndEmit(r.Context(), scope, procurementdb.DeletePurchasingInfoRecordParams{
		ID: id, RowVersion: ver, UpdatedBy: &user,
	}, procurementdb.InsertOutboxParams{
		AggregateType: "PurchasingInfoRecord", EventType: "procurement.pir.upserted",
		Payload: payload, OrganizationID: existing.OrganizationID, CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "row_version purchasing info record tidak cocok"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listPlannedDeliveryCosts(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "procurement:read")
	if !ok {
		return
	}
	poID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rows, err := s.repo.ListPlannedDeliveryCosts(r.Context(), scope, poID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("purchase order tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, map[string]any{
			"id": row.ID, "purchaseOrderId": row.PurchaseOrderID, "costType": row.CostType,
			"description": row.Description, "amount": platform.FormatNumeric(row.Amount, 4),
			"allocationMethod": row.AllocationMethod, "currencyCode": row.CurrencyCode,
			"rowVersion": row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out, Page: httpx.NewPageMeta(1, max(len(out), 1), len(out)),
	})
}

func (s *Server) createPlannedDeliveryCost(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "procurement:write")
	if !ok {
		return
	}
	poID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		CostType         string `json:"costType"`
		Description      string `json:"description"`
		Amount           string `json:"amount"`
		AllocationMethod string `json:"allocationMethod"`
		CurrencyCode     string `json:"currencyCode"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	costType := strings.TrimSpace(req.CostType)
	if costType == "" {
		costType = "Freight"
	}
	switch costType {
	case "Freight", "Insurance", "Customs", "Handling", "Other":
	default:
		httpx.WriteError(w, r, httpx.BadRequest("costType tidak valid"))
		return
	}
	method := strings.TrimSpace(req.AllocationMethod)
	if method == "" {
		method = "ByValue"
	}
	if method != "ByValue" && method != "ByQuantity" {
		httpx.WriteError(w, r, httpx.BadRequest("allocationMethod harus ByValue atau ByQuantity"))
		return
	}
	amtNum, err := platform.ParseNumeric(strings.TrimSpace(req.Amount))
	if err != nil || platform.NumericToRat(amtNum).Sign() < 0 {
		httpx.WriteError(w, r, httpx.BadRequest("amount harus >= 0"))
		return
	}
	curr := strings.ToUpper(httpx.DefaultString(req.CurrencyCode, "IDR"))
	if len(curr) != 3 {
		httpx.WriteError(w, r, httpx.BadRequest("currencyCode harus 3 huruf"))
		return
	}
	payload, _ := json.Marshal(map[string]any{
		"purchaseOrderId": poID.String(), "costType": costType,
		"amount": platform.FormatNumeric(amtNum, 4), "allocationMethod": method,
	})
	created, err := s.repo.CreatePlannedDeliveryCostAndEmit(r.Context(), scope, procurementdb.CreatePlannedDeliveryCostParams{
		OrganizationID: scope[0], PurchaseOrderID: poID, CostType: costType,
		Description: strings.TrimSpace(req.Description), Amount: amtNum,
		AllocationMethod: method, CurrencyCode: curr, CreatedBy: user,
	}, procurementdb.InsertOutboxParams{
		AggregateType: "PlannedDeliveryCost", EventType: "procurement.delivery_cost.upserted",
		Payload: payload, OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("purchase order tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, map[string]any{
		"id": created.ID, "purchaseOrderId": poID, "costType": costType,
		"description": strings.TrimSpace(req.Description), "amount": platform.FormatNumeric(amtNum, 4),
		"allocationMethod": method, "currencyCode": curr, "rowVersion": created.RowVersion,
	})
}

func (s *Server) deletePlannedDeliveryCost(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "procurement:write")
	if !ok {
		return
	}
	poID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	costID, err := httpx.ParseUUIDParam("costId", r.PathValue("costId"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	existing, err := s.repo.GetPlannedDeliveryCost(r.Context(), scope, costID)
	if err != nil || existing.PurchaseOrderID != poID {
		if err == nil || errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("planned delivery cost tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if existing.RowVersion != ver {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "row_version planned delivery cost tidak cocok"))
		return
	}
	payload, _ := json.Marshal(map[string]any{"id": costID.String(), "purchaseOrderId": poID.String(), "deleted": true})
	n, err := s.repo.DeletePlannedDeliveryCostAndEmit(r.Context(), scope, procurementdb.DeletePlannedDeliveryCostParams{
		ID: costID, RowVersion: ver, UpdatedBy: &user,
	}, procurementdb.InsertOutboxParams{
		AggregateType: "PlannedDeliveryCost", EventType: "procurement.delivery_cost.upserted",
		Payload: payload, OrganizationID: existing.OrganizationID, CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "row_version planned delivery cost tidak cocok"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) getLandedCostAllocation(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "procurement:read")
	if !ok {
		return
	}
	poID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	detail, err := s.repo.GetByID(r.Context(), scope, poID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("purchase order tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	costs, err := s.repo.ListPlannedDeliveryCosts(r.Context(), scope, poID)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	allocs, total, err := repository.AllocateLandedCosts(detail.Lines, costs)
	if err != nil {
		if errors.Is(err, repository.ErrZeroAllocationBasis) {
			httpx.WriteError(w, r, httpx.Unprocessable("ZERO_ALLOCATION_BASIS", "basis alokasi landed cost bernilai nol"))
			return
		}
		httpx.WriteError(w, r, httpx.Internal(err.Error()))
		return
	}
	linesOut := make([]map[string]any, 0, len(allocs))
	for _, a := range allocs {
		linesOut = append(linesOut, map[string]any{
			"poLineId": a.LineID, "lineNo": a.LineNo,
			"basis": a.Basis.FloatString(4), "share": a.Share.FloatString(6),
			"allocatedAmount": a.Amount.FloatString(4),
		})
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"purchaseOrderId": poID, "currencyCode": detail.Header.CurrencyCode,
		"totalDeliveryCost": total.FloatString(4), "lines": linesOut,
	})
}

func (s *Server) listSubcontractComponents(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "procurement:read")
	if !ok {
		return
	}
	poID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rows, err := s.repo.ListSubcontractComponents(r.Context(), scope, poID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("purchase order tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, map[string]any{
			"id": row.ID, "purchaseOrderId": row.PurchaseOrderID, "poLineId": row.PoLineID,
			"componentItemId": row.ComponentItemID,
			"requiredQty":     platform.FormatNumeric(row.RequiredQty, 4),
			"issuedQty":       platform.FormatNumeric(row.IssuedQty, 4),
			"rowVersion":      row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out, Page: httpx.NewPageMeta(1, max(len(out), 1), len(out)),
	})
}

func (s *Server) createSubcontractComponent(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "procurement:write")
	if !ok {
		return
	}
	poID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		PoLineID        string `json:"poLineId"`
		ComponentItemID string `json:"componentItemId"`
		RequiredQty     string `json:"requiredQty"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	lineID, err := httpx.ParseUUIDParam("poLineId", req.PoLineID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	compID, err := httpx.ParseUUIDParam("componentItemId", req.ComponentItemID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	reqQtyNum, err := platform.ParseNumeric(strings.TrimSpace(req.RequiredQty))
	if err != nil || platform.NumericToRat(reqQtyNum).Sign() <= 0 {
		httpx.WriteError(w, r, httpx.BadRequest("requiredQty harus > 0"))
		return
	}
	payload, _ := json.Marshal(map[string]any{
		"purchaseOrderId": poID.String(), "poLineId": lineID.String(),
		"componentItemId": compID.String(), "requiredQty": platform.FormatNumeric(reqQtyNum, 4), "action": "created",
	})
	created, err := s.repo.CreateSubcontractComponentAndEmit(r.Context(), scope, procurementdb.CreateSubcontractComponentParams{
		OrganizationID: scope[0], PurchaseOrderID: poID, PoLineID: lineID,
		ComponentItemID: compID, RequiredQty: reqQtyNum, CreatedBy: user,
	}, procurementdb.InsertOutboxParams{
		AggregateType: "SubcontractComponent", EventType: "procurement.subcontract.upserted",
		Payload: payload, OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("purchase order tidak ditemukan"))
			return
		}
		if errors.Is(err, repository.ErrPOLineNotFound) {
			httpx.WriteError(w, r, httpx.Unprocessable("PO_LINE_NOT_FOUND", "po line tidak ditemukan pada purchase order"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, map[string]any{
		"id": created.ID, "purchaseOrderId": poID, "poLineId": lineID,
		"componentItemId": compID, "requiredQty": platform.FormatNumeric(reqQtyNum, 4),
		"issuedQty": "0.0000", "rowVersion": created.RowVersion,
	})
}

func (s *Server) issueSubcontractComponent(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "procurement:write")
	if !ok {
		return
	}
	poID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	compID, err := httpx.ParseUUIDParam("componentId", r.PathValue("componentId"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		Qty string `json:"qty"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, httpx.BadRequest(err.Error()))
		return
	}
	qtyNum, err := platform.ParseNumeric(strings.TrimSpace(req.Qty))
	if err != nil || platform.NumericToRat(qtyNum).Sign() <= 0 {
		httpx.WriteError(w, r, httpx.BadRequest("qty harus > 0"))
		return
	}
	existing, err := s.repo.GetSubcontractComponent(r.Context(), scope, compID)
	if err != nil || existing.PurchaseOrderID != poID {
		if err == nil || errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("subcontract component tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if existing.RowVersion != ver {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "row_version subcontract component tidak cocok"))
		return
	}
	payload, _ := json.Marshal(map[string]any{
		"purchaseOrderId": poID.String(), "id": compID.String(),
		"componentItemId": existing.ComponentItemID.String(),
		"qty":             platform.FormatNumeric(qtyNum, 4), "action": "issued",
	})
	updated, err := s.repo.IssueSubcontractComponentAndEmit(r.Context(), scope, compID, qtyNum, user, procurementdb.InsertOutboxParams{
		AggregateType: "SubcontractComponent", EventType: "procurement.subcontract.upserted",
		Payload: payload, OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		if errors.Is(err, repository.ErrSubcontractOverIssue) {
			httpx.WriteError(w, r, httpx.Unprocessable("OVER_ISSUE", "kuantitas issue melebihi kebutuhan komponen"))
			return
		}
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "row_version subcontract component tidak cocok"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, updated.RowVersion, map[string]any{
		"id": compID, "purchaseOrderId": poID, "componentItemId": existing.ComponentItemID,
		"issuedQty":   platform.FormatNumeric(updated.IssuedQty, 4),
		"requiredQty": platform.FormatNumeric(existing.RequiredQty, 4),
		"rowVersion":  updated.RowVersion,
	})
}

func (s *Server) settleERS(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "procurement:write")
	if !ok {
		return
	}
	poID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		DocumentNo string `json:"documentNo"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotentOptional(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	docNo := strings.TrimSpace(req.DocumentNo)
	if docNo == "" {
		docNo = "ERS-" + strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", ""))[:12]
	}
	created, err := s.repo.SettleERSAndEmit(r.Context(), scope, poID, docNo, user, procurementdb.InsertOutboxParams{
		AggregateType: "ERSSettlement", EventType: "procurement.ers.settled",
		OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("purchase order tidak ditemukan"))
			return
		}
		if errors.Is(err, repository.ErrERSAlreadySettled) {
			httpx.WriteError(w, r, httpx.Conflict("ERS_ALREADY_SETTLED", "purchase order sudah di-ERS"))
			return
		}
		if errors.Is(err, repository.ErrERSNothingReceived) {
			httpx.WriteError(w, r, httpx.Unprocessable("ERS_NOTHING_RECEIVED", "belum ada kuantitas diterima untuk ERS"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, "ers settlement gagal dibuat"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, 1, map[string]any{
		"id": created.ID, "purchaseOrderId": poID, "documentNo": created.DocumentNo,
		"baseAmount":         platform.FormatNumeric(created.BaseAmount, 4),
		"deliveryCostAmount": platform.FormatNumeric(created.DeliveryCostAmount, 4),
		"totalAmount":        platform.FormatNumeric(created.TotalAmount, 4),
		"currencyCode":       created.CurrencyCode,
		"createdAt":          created.CreatedAt.Time.UTC().Format(time.RFC3339),
	})
}

func (s *Server) getERSSettlement(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "procurement:read")
	if !ok {
		return
	}
	poID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.repo.GetERSSettlement(r.Context(), scope, poID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("ers settlement tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"id": row.ID, "purchaseOrderId": row.PurchaseOrderID, "documentNo": row.DocumentNo,
		"baseAmount":         platform.FormatNumeric(row.BaseAmount, 4),
		"deliveryCostAmount": platform.FormatNumeric(row.DeliveryCostAmount, 4),
		"totalAmount":        platform.FormatNumeric(row.TotalAmount, 4),
		"currencyCode":       row.CurrencyCode,
		"createdAt":          row.CreatedAt.Time.UTC().Format(time.RFC3339),
	})
}
