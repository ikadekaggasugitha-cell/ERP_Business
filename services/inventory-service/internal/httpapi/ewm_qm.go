package httpapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/inventory-service/internal/inventorydb"
	"github.com/sinergiinvestasiproperti/erp/services/inventory-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type storageBinDTO struct {
	ID          string `json:"id"`
	WarehouseID string `json:"warehouseId"`
	Code        string `json:"code"`
	Zone        string `json:"zone"`
	Aisle       string `json:"aisle,omitempty"`
	Rack        string `json:"rack,omitempty"`
	BinLevel    string `json:"binLevel,omitempty"`
	MaxCapacity string `json:"maxCapacity"`
	IsActive    bool   `json:"isActive"`
	RowVersion  int32  `json:"rowVersion"`
}

type stockBatchDTO struct {
	ID              string `json:"id"`
	WarehouseID     string `json:"warehouseId"`
	StorageBinID    string `json:"storageBinId,omitempty"`
	ItemID          string `json:"itemId"`
	BatchNo         string `json:"batchNo"`
	SerialNo        string `json:"serialNo,omitempty"`
	ManufactureDate string `json:"manufactureDate,omitempty"`
	ExpiryDate      string `json:"expiryDate,omitempty"`
	OnHandQty       string `json:"onHandQty"`
	QuarantineQty   string `json:"quarantineQty"`
	Status          string `json:"status"`
	RowVersion      int32  `json:"rowVersion"`
}

type inspectionPlanDTO struct {
	ID              string `json:"id"`
	Code            string `json:"code"`
	ItemID          string `json:"itemId"`
	InspectionStage string `json:"inspectionStage"`
	CheckCriteria   string `json:"checkCriteria"`
	SampleSizePct   string `json:"sampleSizePct"`
	IsActive        bool   `json:"isActive"`
	RowVersion      int32  `json:"rowVersion"`
}

type inspectionLotDTO struct {
	ID                string `json:"id"`
	LotNo             string `json:"lotNo"`
	InspectionPlanID  string `json:"inspectionPlanId,omitempty"`
	WarehouseID       string `json:"warehouseId"`
	ItemID            string `json:"itemId"`
	BatchID           string `json:"batchId,omitempty"`
	SourceDocumentRef string `json:"sourceDocumentRef,omitempty"`
	InspectedQty      string `json:"inspectedQty"`
	PassedQty         string `json:"passedQty"`
	RejectedQty       string `json:"rejectedQty"`
	Status            string `json:"status"`
	UsageDecision     string `json:"usageDecision"`
	CapaNotes         string `json:"capaNotes,omitempty"`
	RowVersion        int32  `json:"rowVersion"`
}

func validBinZone(z string) bool {
	switch z {
	case "Receiving", "Bulk", "Pick", "Quarantine", "Shipping":
		return true
	}
	return false
}

func validBatchStatus(st string) bool {
	switch st {
	case "Unrestricted", "QualityInspection", "Blocked", "Expired":
		return true
	}
	return false
}

func validInspectionStage(st string) bool {
	switch st {
	case "Inbound", "InProcess", "Outbound":
		return true
	}
	return false
}

func validUsageDecision(d string) bool {
	switch d {
	case "ReleaseUnrestricted", "ReturnToVendor", "Scrap":
		return true
	}
	return false
}

func (s *Server) listStorageBins(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "inventory:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var whPtr *uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("warehouseId")); raw != "" && raw != "ALL" {
		id, err := httpx.ParseUUIDParam("warehouseId", raw)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		whPtr = &id
	}
	rows, total, err := s.repo.ListStorageBinsWithCount(r.Context(), scope, inventorydb.ListStorageBinsParams{
		Limit:       limit,
		Offset:      offset,
		WarehouseID: whPtr,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]storageBinDTO, 0, len(rows))
	for _, row := range rows {
		dto := storageBinDTO{
			ID:          row.ID.String(),
			WarehouseID: row.WarehouseID.String(),
			Code:        row.Code,
			Zone:        row.Zone,
			MaxCapacity: platform.FormatNumeric(row.MaxCapacity, 4),
			IsActive:    row.IsActive,
			RowVersion:  row.RowVersion,
		}
		if row.Aisle != nil {
			dto.Aisle = *row.Aisle
		}
		if row.Rack != nil {
			dto.Rack = *row.Rack
		}
		if row.BinLevel != nil {
			dto.BinLevel = *row.BinLevel
		}
		out = append(out, dto)
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createStorageBin(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "inventory:write")
	if !ok {
		return
	}
	var req struct {
		WarehouseID string `json:"warehouseId"`
		Code        string `json:"code"`
		Zone        string `json:"zone"`
		Aisle       string `json:"aisle"`
		Rack        string `json:"rack"`
		BinLevel    string `json:"binLevel"`
		MaxCapacity string `json:"maxCapacity"`
	}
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
	if strings.TrimSpace(req.Code) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("code storage bin wajib diisi"))
		return
	}
	zone := strings.TrimSpace(req.Zone)
	if zone == "" {
		zone = "Bulk"
	}
	if !validBinZone(zone) {
		httpx.WriteError(w, r, httpx.BadRequest("zone tidak valid"))
		return
	}
	capRaw := strings.TrimSpace(req.MaxCapacity)
	if capRaw == "" {
		capRaw = "0"
	}
	capNum, err := platform.ParseNumeric(capRaw)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("maxCapacity tidak valid"))
		return
	}
	created, err := s.repo.CreateStorageBin(r.Context(), scope, inventorydb.CreateStorageBinParams{
		OrganizationID: scope[0],
		WarehouseID:    whID,
		Code:           strings.TrimSpace(req.Code),
		Zone:           zone,
		Aisle:          optStringPtr(req.Aisle),
		Rack:           optStringPtr(req.Rack),
		BinLevel:       optStringPtr(req.BinLevel),
		MaxCapacity:    capNum,
		IsActive:       true,
		CreatedBy:      user,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, storageBinDTO{
		ID:          created.ID.String(),
		WarehouseID: created.WarehouseID.String(),
		Code:        created.Code,
		Zone:        created.Zone,
		MaxCapacity: platform.FormatNumeric(created.MaxCapacity, 4),
		IsActive:    created.IsActive,
		RowVersion:  created.RowVersion,
	})
}

func (s *Server) listStockBatches(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "inventory:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var whPtr, itemPtr *uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("warehouseId")); raw != "" && raw != "ALL" {
		id, err := httpx.ParseUUIDParam("warehouseId", raw)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		whPtr = &id
	}
	if raw := strings.TrimSpace(r.URL.Query().Get("itemId")); raw != "" && raw != "ALL" {
		id, err := httpx.ParseUUIDParam("itemId", raw)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		itemPtr = &id
	}
	rows, total, err := s.repo.ListStockBatchesWithCount(r.Context(), scope, inventorydb.ListStockBatchesParams{
		Limit:       limit,
		Offset:      offset,
		WarehouseID: whPtr,
		ItemID:      itemPtr,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]stockBatchDTO, 0, len(rows))
	for _, row := range rows {
		dto := stockBatchDTO{
			ID:              row.ID.String(),
			WarehouseID:     row.WarehouseID.String(),
			ItemID:          row.ItemID.String(),
			BatchNo:         row.BatchNo,
			ManufactureDate: platform.FormatDate(row.ManufactureDate),
			ExpiryDate:      platform.FormatDate(row.ExpiryDate),
			OnHandQty:       platform.FormatNumeric(row.OnHandQty, 4),
			QuarantineQty:   platform.FormatNumeric(row.QuarantineQty, 4),
			Status:          row.Status,
			RowVersion:      row.RowVersion,
		}
		if row.StorageBinID != nil {
			dto.StorageBinID = row.StorageBinID.String()
		}
		if row.SerialNo != nil {
			dto.SerialNo = *row.SerialNo
		}
		out = append(out, dto)
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createStockBatch(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "inventory:write")
	if !ok {
		return
	}
	var req struct {
		WarehouseID     string  `json:"warehouseId"`
		StorageBinID    *string `json:"storageBinId"`
		ItemID          string  `json:"itemId"`
		BatchNo         string  `json:"batchNo"`
		SerialNo        string  `json:"serialNo"`
		ManufactureDate *string `json:"manufactureDate"`
		ExpiryDate      *string `json:"expiryDate"`
		OnHandQty       string  `json:"onHandQty"`
		QuarantineQty   string  `json:"quarantineQty"`
		Status          string  `json:"status"`
	}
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
	if strings.TrimSpace(req.BatchNo) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("batchNo wajib diisi"))
		return
	}
	var binID *uuid.UUID
	if req.StorageBinID != nil && strings.TrimSpace(*req.StorageBinID) != "" {
		parsed, err := httpx.ParseUUIDParam("storageBinId", *req.StorageBinID)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		binID = &parsed
	}
	mfgDate, err := platform.ParseOptionalDate(req.ManufactureDate)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("manufactureDate harus YYYY-MM-DD"))
		return
	}
	expDate, err := platform.ParseOptionalDate(req.ExpiryDate)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("expiryDate harus YYYY-MM-DD"))
		return
	}
	onHandNum, err := platform.ParseNumeric(defaultZeroStr(req.OnHandQty))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("onHandQty tidak valid"))
		return
	}
	quarNum, err := platform.ParseNumeric(defaultZeroStr(req.QuarantineQty))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("quarantineQty tidak valid"))
		return
	}
	st := strings.TrimSpace(req.Status)
	if st == "" {
		st = "Unrestricted"
	}
	if !validBatchStatus(st) {
		httpx.WriteError(w, r, httpx.BadRequest("status batch tidak valid"))
		return
	}
	created, err := s.repo.CreateStockBatch(r.Context(), scope, inventorydb.CreateStockBatchParams{
		OrganizationID:  scope[0],
		WarehouseID:     whID,
		StorageBinID:    binID,
		ItemID:          itemID,
		BatchNo:         strings.TrimSpace(req.BatchNo),
		SerialNo:        optStringPtr(req.SerialNo),
		ManufactureDate: mfgDate,
		ExpiryDate:      expDate,
		OnHandQty:       onHandNum,
		QuarantineQty:   quarNum,
		Status:          st,
		CreatedBy:       user,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, stockBatchDTO{
		ID:              created.ID.String(),
		WarehouseID:     created.WarehouseID.String(),
		ItemID:          created.ItemID.String(),
		BatchNo:         created.BatchNo,
		ManufactureDate: platform.FormatDate(created.ManufactureDate),
		ExpiryDate:      platform.FormatDate(created.ExpiryDate),
		OnHandQty:       platform.FormatNumeric(created.OnHandQty, 4),
		QuarantineQty:   platform.FormatNumeric(created.QuarantineQty, 4),
		Status:          created.Status,
		RowVersion:      created.RowVersion,
	})
}

func (s *Server) buildPickPlan(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "inventory:read")
	if !ok {
		return
	}
	var req struct {
		WarehouseID string `json:"warehouseId"`
		ItemID      string `json:"itemId"`
		RequiredQty string `json:"requiredQty"`
		Strategy    string `json:"strategy"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, httpx.BadRequest(err.Error()))
		return
	}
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
	reqNum, err := platform.ParseNumeric(req.RequiredQty)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("requiredQty tidak valid"))
		return
	}
	if rReq := platform.NumericToRat(reqNum); rReq == nil || rReq.Sign() <= 0 {
		httpx.WriteError(w, r, httpx.BadRequest("requiredQty harus > 0"))
		return
	}
	strategy := strings.ToUpper(strings.TrimSpace(req.Strategy))
	if strategy != "FIFO" {
		strategy = "FEFO"
	}
	res, err := s.repo.BuildPickPlan(r.Context(), scope, scope[0], whID, itemID, strategy, reqNum)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	lines := make([]map[string]any, 0, len(res.Lines))
	for _, l := range res.Lines {
		bin := ""
		if l.StorageBinID != nil {
			bin = l.StorageBinID.String()
		}
		lines = append(lines, map[string]any{
			"batchId":      l.BatchID.String(),
			"batchNo":      l.BatchNo,
			"storageBinId": bin,
			"expiryDate":   platform.FormatDate(l.ExpiryDate),
			"availableQty": platform.FormatNumeric(l.AvailableQty, 4),
			"pickQty":      platform.FormatNumeric(l.PickQty, 4),
		})
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"strategy":     res.Strategy,
		"requiredQty":  platform.FormatNumeric(res.RequiredQty, 4),
		"allocatedQty": platform.FormatNumeric(res.Allocated, 4),
		"shortageQty":  platform.FormatNumeric(res.ShortageQty, 4),
		"lines":        lines,
	})
}

func (s *Server) listInspectionPlans(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "inventory:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListInspectionPlansWithCount(r.Context(), scope, inventorydb.ListInspectionPlansParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]inspectionPlanDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, inspectionPlanDTO{
			ID:              row.ID.String(),
			Code:            row.Code,
			ItemID:          row.ItemID.String(),
			InspectionStage: row.InspectionStage,
			CheckCriteria:   row.CheckCriteria,
			SampleSizePct:   platform.FormatNumeric(row.SampleSizePct, 2),
			IsActive:        row.IsActive,
			RowVersion:      row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createInspectionPlan(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "inventory:write")
	if !ok {
		return
	}
	var req struct {
		Code            string `json:"code"`
		ItemID          string `json:"itemId"`
		InspectionStage string `json:"inspectionStage"`
		CheckCriteria   string `json:"checkCriteria"`
		SampleSizePct   string `json:"sampleSizePct"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	if strings.TrimSpace(req.Code) == "" || strings.TrimSpace(req.CheckCriteria) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("code dan checkCriteria wajib diisi"))
		return
	}
	itemID, err := httpx.ParseUUIDParam("itemId", req.ItemID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	stage := strings.TrimSpace(req.InspectionStage)
	if stage == "" {
		stage = "Inbound"
	}
	if !validInspectionStage(stage) {
		httpx.WriteError(w, r, httpx.BadRequest("inspectionStage harus Inbound, InProcess, atau Outbound"))
		return
	}
	pctRaw := strings.TrimSpace(req.SampleSizePct)
	if pctRaw == "" {
		pctRaw = "100"
	}
	pctNum, err := platform.ParseNumeric(pctRaw)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("sampleSizePct tidak valid"))
		return
	}
	created, err := s.repo.CreateInspectionPlan(r.Context(), scope, inventorydb.CreateInspectionPlanParams{
		OrganizationID:  scope[0],
		Code:            strings.TrimSpace(req.Code),
		ItemID:          itemID,
		InspectionStage: stage,
		CheckCriteria:   strings.TrimSpace(req.CheckCriteria),
		SampleSizePct:   pctNum,
		IsActive:        true,
		CreatedBy:       user,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, inspectionPlanDTO{
		ID:              created.ID.String(),
		Code:            created.Code,
		ItemID:          created.ItemID.String(),
		InspectionStage: created.InspectionStage,
		CheckCriteria:   created.CheckCriteria,
		SampleSizePct:   platform.FormatNumeric(created.SampleSizePct, 2),
		IsActive:        created.IsActive,
		RowVersion:      created.RowVersion,
	})
}

func (s *Server) listInspectionLots(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "inventory:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var st *string
	if v := strings.TrimSpace(r.URL.Query().Get("status")); v != "" && v != "ALL" {
		st = &v
	}
	rows, total, err := s.repo.ListInspectionLotsWithCount(r.Context(), scope, inventorydb.ListInspectionLotsParams{
		Limit:  limit,
		Offset: offset,
		Status: st,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]inspectionLotDTO, 0, len(rows))
	for _, row := range rows {
		dto := inspectionLotDTO{
			ID:            row.ID.String(),
			LotNo:         row.LotNo,
			WarehouseID:   row.WarehouseID.String(),
			ItemID:        row.ItemID.String(),
			InspectedQty:  platform.FormatNumeric(row.InspectedQty, 4),
			PassedQty:     platform.FormatNumeric(row.PassedQty, 4),
			RejectedQty:   platform.FormatNumeric(row.RejectedQty, 4),
			Status:        row.Status,
			UsageDecision: row.UsageDecision,
			RowVersion:    row.RowVersion,
		}
		if row.InspectionPlanID != nil {
			dto.InspectionPlanID = row.InspectionPlanID.String()
		}
		if row.BatchID != nil {
			dto.BatchID = row.BatchID.String()
		}
		if row.SourceDocumentRef != nil {
			dto.SourceDocumentRef = *row.SourceDocumentRef
		}
		if row.CapaNotes != nil {
			dto.CapaNotes = *row.CapaNotes
		}
		out = append(out, dto)
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createInspectionLot(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "inventory:write")
	if !ok {
		return
	}
	var req struct {
		LotNo             string  `json:"lotNo"`
		InspectionPlanID  *string `json:"inspectionPlanId"`
		WarehouseID       string  `json:"warehouseId"`
		ItemID            string  `json:"itemId"`
		BatchID           *string `json:"batchId"`
		SourceDocumentRef string  `json:"sourceDocumentRef"`
		InspectedQty      string  `json:"inspectedQty"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	if strings.TrimSpace(req.LotNo) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("lotNo wajib diisi"))
		return
	}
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
	inspNum, err := platform.ParseNumeric(req.InspectedQty)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("inspectedQty tidak valid"))
		return
	}
	if iRat := platform.NumericToRat(inspNum); iRat == nil || iRat.Sign() <= 0 {
		httpx.WriteError(w, r, httpx.BadRequest("inspectedQty harus > 0"))
		return
	}
	var planID, batchID *uuid.UUID
	if req.InspectionPlanID != nil && strings.TrimSpace(*req.InspectionPlanID) != "" {
		p, err := httpx.ParseUUIDParam("inspectionPlanId", *req.InspectionPlanID)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		planID = &p
	}
	if req.BatchID != nil && strings.TrimSpace(*req.BatchID) != "" {
		b, err := httpx.ParseUUIDParam("batchId", *req.BatchID)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		batchID = &b
	}
	created, err := s.repo.CreateInspectionLot(r.Context(), scope, inventorydb.CreateInspectionLotParams{
		OrganizationID:    scope[0],
		LotNo:             strings.TrimSpace(req.LotNo),
		InspectionPlanID:  planID,
		WarehouseID:       whID,
		ItemID:            itemID,
		BatchID:           batchID,
		SourceDocumentRef: optStringPtr(req.SourceDocumentRef),
		InspectedQty:      inspNum,
		CreatedBy:         user,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, inspectionLotDTO{
		ID:            created.ID.String(),
		LotNo:         created.LotNo,
		WarehouseID:   created.WarehouseID.String(),
		ItemID:        created.ItemID.String(),
		InspectedQty:  platform.FormatNumeric(created.InspectedQty, 4),
		PassedQty:     platform.FormatNumeric(created.PassedQty, 4),
		RejectedQty:   platform.FormatNumeric(created.RejectedQty, 4),
		Status:        created.Status,
		UsageDecision: created.UsageDecision,
		RowVersion:    created.RowVersion,
	})
}

func (s *Server) decideInspectionLot(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "inventory:write")
	if !ok {
		return
	}
	lotID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		UsageDecision string `json:"usageDecision"`
		PassedQty     string `json:"passedQty"`
		RejectedQty   string `json:"rejectedQty"`
		CapaNotes     string `json:"capaNotes"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, httpx.BadRequest(err.Error()))
		return
	}
	if !validUsageDecision(strings.TrimSpace(req.UsageDecision)) {
		httpx.WriteError(w, r, httpx.BadRequest("usageDecision harus ReleaseUnrestricted, ReturnToVendor, atau Scrap"))
		return
	}
	passNum, err := platform.ParseNumeric(defaultZeroStr(req.PassedQty))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("passedQty tidak valid"))
		return
	}
	rejNum, err := platform.ParseNumeric(defaultZeroStr(req.RejectedQty))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("rejectedQty tidak valid"))
		return
	}
	updated, err := s.repo.DecideInspectionLot(
		r.Context(),
		scope,
		lotID,
		user,
		uuid.New(),
		strings.TrimSpace(req.UsageDecision),
		passNum,
		rejNum,
		optStringPtr(req.CapaNotes),
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("inspection lot tidak ditemukan"))
			return
		}
		if errors.Is(err, repository.ErrInspectionAlreadyDecided) {
			httpx.WriteError(w, r, httpx.Conflict("ALREADY_DECIDED", "inspection lot sudah memiliki keputusan"))
			return
		}
		if errors.Is(err, repository.ErrInspectionQtyMismatch) {
			httpx.WriteError(w, r, &httpx.APIError{Status: http.StatusUnprocessableEntity, Code: "QTY_MISMATCH", Message: err.Error()})
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, updated.RowVersion, inspectionLotDTO{
		ID:            updated.ID.String(),
		LotNo:         updated.LotNo,
		WarehouseID:   updated.WarehouseID.String(),
		ItemID:        updated.ItemID.String(),
		InspectedQty:  platform.FormatNumeric(updated.InspectedQty, 4),
		PassedQty:     platform.FormatNumeric(updated.PassedQty, 4),
		RejectedQty:   platform.FormatNumeric(updated.RejectedQty, 4),
		Status:        updated.Status,
		UsageDecision: updated.UsageDecision,
		RowVersion:    updated.RowVersion,
	})
}

func optStringPtr(s string) *string {
	t := strings.TrimSpace(s)
	if t == "" {
		return nil
	}
	return &t
}

func defaultZeroStr(s string) string {
	t := strings.TrimSpace(s)
	if t == "" {
		return "0"
	}
	return t
}
