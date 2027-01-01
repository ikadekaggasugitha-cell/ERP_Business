package httpapi

import (
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/masterdata-service/internal/masterdatadb"
	"github.com/sinergiinvestasiproperti/erp/services/masterdata-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type itemViewReq struct {
	ViewScope       string `json:"viewScope"`
	PlantID         string `json:"plantId"`
	SalesOrgID      string `json:"salesOrgId"`
	WarehouseID     string `json:"warehouseId"`
	MrpType         string `json:"mrpType"`
	ProcurementType string `json:"procurementType"`
	LeadTimeDays    *int32 `json:"leadTimeDays"`
	SafetyStock     string `json:"safetyStock"`
	StorageGroup    string `json:"storageGroup"`
	PriceGroup      string `json:"priceGroup"`
	IsActive        *bool  `json:"isActive"`
}

type variantCharacteristicReq struct {
	CharacteristicName  string `json:"characteristicName"`
	CharacteristicValue string `json:"characteristicValue"`
	IsActive            *bool  `json:"isActive"`
}

type itemUOMReq struct {
	UomCode          string `json:"uomCode"`
	ConversionToBase string `json:"conversionToBase"`
	IsBase           bool   `json:"isBase"`
}

func validItemViewScope(s string) bool {
	return s == "Plant" || s == "SalesOrg" || s == "Warehouse"
}

func validMRPType(s string) bool {
	switch s {
	case "MRP", "ND", "MPS", "Manual":
		return true
	}
	return false
}

func validProcurementType(s string) bool {
	return s == "InHouse" || s == "External"
}

func itemViewMap(row masterdatadb.ListItemViewsRow) map[string]any {
	return map[string]any{
		"id":              row.ID,
		"organizationId":  row.OrganizationID,
		"itemId":          row.ItemID,
		"viewScope":       row.ViewScope,
		"plantId":         uuidPtrValue(row.PlantID),
		"salesOrgId":      uuidPtrValue(row.SalesOrgID),
		"warehouseId":     uuidPtrValue(row.WarehouseID),
		"mrpType":         row.MrpType,
		"procurementType": row.ProcurementType,
		"leadTimeDays":    row.LeadTimeDays,
		"safetyStock":     platform.FormatNumeric(row.SafetyStock, 4),
		"storageGroup":    row.StorageGroup,
		"priceGroup":      row.PriceGroup,
		"isActive":        row.IsActive,
		"rowVersion":      row.RowVersion,
	}
}

func (s *Server) listItemViews(w http.ResponseWriter, r *http.Request) {
	scope, ok := requireRead(w, r)
	if !ok {
		return
	}
	itemID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var scopePtr *string
	if raw := strings.TrimSpace(r.URL.Query().Get("viewScope")); raw != "" && raw != "ALL" {
		if !validItemViewScope(raw) {
			httpx.WriteError(w, r, httpx.BadRequest("viewScope harus Plant, SalesOrg, atau Warehouse"))
			return
		}
		scopePtr = &raw
	}
	rows, err := s.repo.ListItemViews(r.Context(), scope, itemID, scopePtr)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("item tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, itemViewMap(row))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(1, max(len(out), 1), len(out)),
	})
}

func (s *Server) createItemView(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := requireWrite(w, r)
	if !ok {
		return
	}
	itemID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req itemViewReq
	key, hash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	viewScope := strings.TrimSpace(req.ViewScope)
	if !validItemViewScope(viewScope) {
		httpx.WriteError(w, r, httpx.BadRequest("viewScope harus Plant, SalesOrg, atau Warehouse"))
		return
	}
	mrpType := strings.TrimSpace(req.MrpType)
	if mrpType == "" {
		mrpType = "MRP"
	}
	if !validMRPType(mrpType) {
		httpx.WriteError(w, r, httpx.BadRequest("mrpType harus MRP, ND, MPS, atau Manual"))
		return
	}
	procType := strings.TrimSpace(req.ProcurementType)
	if procType == "" {
		procType = "External"
	}
	if !validProcurementType(procType) {
		httpx.WriteError(w, r, httpx.BadRequest("procurementType harus InHouse atau External"))
		return
	}
	leadTime := int32(0)
	if req.LeadTimeDays != nil {
		if *req.LeadTimeDays < 0 {
			httpx.WriteError(w, r, httpx.BadRequest("leadTimeDays tidak boleh negatif"))
			return
		}
		leadTime = *req.LeadTimeDays
	}
	safety, err := parseNonNegativeNumericDefaultZero("safetyStock", req.SafetyStock)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var plantID, salesOrgID, warehouseID *uuid.UUID
	switch viewScope {
	case "Plant":
		if plantID, err = parseOptionalUUIDPtr("plantId", req.PlantID); err != nil || plantID == nil {
			httpx.WriteError(w, r, httpx.BadRequest("plantId wajib diisi untuk view Plant"))
			return
		}
		if strings.TrimSpace(req.SalesOrgID) != "" || strings.TrimSpace(req.WarehouseID) != "" {
			httpx.WriteError(w, r, httpx.BadRequest("salesOrgId/warehouseId harus kosong untuk view Plant"))
			return
		}
	case "SalesOrg":
		if salesOrgID, err = parseOptionalUUIDPtr("salesOrgId", req.SalesOrgID); err != nil || salesOrgID == nil {
			httpx.WriteError(w, r, httpx.BadRequest("salesOrgId wajib diisi untuk view SalesOrg"))
			return
		}
		if strings.TrimSpace(req.PlantID) != "" || strings.TrimSpace(req.WarehouseID) != "" {
			httpx.WriteError(w, r, httpx.BadRequest("plantId/warehouseId harus kosong untuk view SalesOrg"))
			return
		}
	case "Warehouse":
		if warehouseID, err = parseOptionalUUIDPtr("warehouseId", req.WarehouseID); err != nil || warehouseID == nil {
			httpx.WriteError(w, r, httpx.BadRequest("warehouseId wajib diisi untuk view Warehouse"))
			return
		}
		if strings.TrimSpace(req.PlantID) != "" || strings.TrimSpace(req.SalesOrgID) != "" {
			httpx.WriteError(w, r, httpx.BadRequest("plantId/salesOrgId harus kosong untuk view Warehouse"))
			return
		}
	}
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	storageGroup := strings.TrimSpace(req.StorageGroup)
	priceGroup := strings.TrimSpace(req.PriceGroup)
	var storagePtr, pricePtr *string
	if storageGroup != "" {
		storagePtr = &storageGroup
	}
	if priceGroup != "" {
		pricePtr = &priceGroup
	}
	payload, _ := json.Marshal(map[string]any{
		"itemId": itemID.String(), "viewScope": viewScope, "plantId": uuidPtrValue(plantID),
		"salesOrgId": uuidPtrValue(salesOrgID), "warehouseId": uuidPtrValue(warehouseID),
	})
	created, err := s.repo.CreateItemViewAndEmit(r.Context(), scope, masterdatadb.CreateItemViewParams{
		OrganizationID:  scope[0],
		ItemID:          itemID,
		ViewScope:       viewScope,
		PlantID:         plantID,
		SalesOrgID:      salesOrgID,
		WarehouseID:     warehouseID,
		MrpType:         mrpType,
		ProcurementType: procType,
		LeadTimeDays:    leadTime,
		SafetyStock:     safety,
		StorageGroup:    storagePtr,
		PriceGroup:      pricePtr,
		IsActive:        isActive,
		CreatedBy:       actor,
	}, masterdatadb.InsertOutboxParams{
		AggregateType:  "ItemView",
		EventType:      "masterdata.item_view.upserted",
		Payload:        payload,
		OrganizationID: scope[0],
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("item tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, "view item untuk scope dan target tersebut sudah ada"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, hash, http.StatusCreated, created.RowVersion, map[string]any{
		"id":              created.ID,
		"organizationId":  scope[0],
		"itemId":          itemID,
		"viewScope":       viewScope,
		"plantId":         uuidPtrValue(plantID),
		"salesOrgId":      uuidPtrValue(salesOrgID),
		"warehouseId":     uuidPtrValue(warehouseID),
		"mrpType":         mrpType,
		"procurementType": procType,
		"leadTimeDays":    leadTime,
		"safetyStock":     platform.FormatNumeric(safety, 4),
		"storageGroup":    storagePtr,
		"priceGroup":      pricePtr,
		"isActive":        isActive,
		"rowVersion":      created.RowVersion,
	})
}

func (s *Server) deleteItemView(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := requireWrite(w, r)
	if !ok {
		return
	}
	itemID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	viewID, err := httpx.ParseUUIDParam("viewId", r.PathValue("viewId"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	existing, err := s.repo.GetItemView(r.Context(), scope, viewID)
	if err != nil || existing.ItemID != itemID {
		if err == nil || errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("view item tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if existing.RowVersion != ver {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "row_version view item tidak cocok"))
		return
	}
	payload, _ := json.Marshal(map[string]any{"id": existing.ID.String(), "itemId": itemID.String(), "deleted": true})
	n, err := s.repo.DeleteItemViewAndEmit(r.Context(), scope, masterdatadb.DeleteItemViewParams{
		ID: viewID, RowVersion: ver, UpdatedBy: &actor,
	}, masterdatadb.InsertOutboxParams{
		AggregateType: "ItemView", EventType: "masterdata.item_view.upserted", Payload: payload,
		OrganizationID: existing.OrganizationID, CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "row_version view item tidak cocok"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listVariantCharacteristics(w http.ResponseWriter, r *http.Request) {
	scope, ok := requireRead(w, r)
	if !ok {
		return
	}
	itemID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rows, err := s.repo.ListVariantCharacteristics(r.Context(), scope, itemID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("item tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, map[string]any{
			"id": row.ID, "organizationId": row.OrganizationID, "itemId": row.ItemID,
			"characteristicName": row.CharacteristicName, "characteristicValue": row.CharacteristicValue,
			"isActive": row.IsActive, "rowVersion": row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out, Page: httpx.NewPageMeta(1, max(len(out), 1), len(out)),
	})
}

func (s *Server) createVariantCharacteristic(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := requireWrite(w, r)
	if !ok {
		return
	}
	itemID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req variantCharacteristicReq
	key, hash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	name := strings.TrimSpace(req.CharacteristicName)
	value := strings.TrimSpace(req.CharacteristicValue)
	if name == "" || value == "" {
		httpx.WriteError(w, r, httpx.BadRequest("characteristicName dan characteristicValue wajib diisi"))
		return
	}
	if len(name) > 100 || len(value) > 200 {
		httpx.WriteError(w, r, httpx.BadRequest("characteristicName maksimal 100 dan characteristicValue maksimal 200 karakter"))
		return
	}
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	payload, _ := json.Marshal(map[string]any{
		"itemId": itemID.String(), "characteristicName": name, "characteristicValue": value,
	})
	created, err := s.repo.CreateVariantCharacteristicAndEmit(r.Context(), scope, masterdatadb.CreateItemVariantCharacteristicParams{
		OrganizationID: scope[0], ItemID: itemID, CharacteristicName: name,
		CharacteristicValue: value, IsActive: isActive, CreatedBy: actor,
	}, masterdatadb.InsertOutboxParams{
		AggregateType: "ItemVariantCharacteristic", EventType: "masterdata.item_variant.upserted",
		Payload: payload, OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("item tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, "karakteristik varian sudah terdaftar"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, hash, http.StatusCreated, created.RowVersion, map[string]any{
		"id": created.ID, "organizationId": scope[0], "itemId": itemID,
		"characteristicName": name, "characteristicValue": value,
		"isActive": isActive, "rowVersion": created.RowVersion,
	})
}

func (s *Server) deleteVariantCharacteristic(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := requireWrite(w, r)
	if !ok {
		return
	}
	itemID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	characteristicID, err := httpx.ParseUUIDParam("characteristicId", r.PathValue("characteristicId"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	existing, err := s.repo.GetVariantCharacteristic(r.Context(), scope, characteristicID)
	if err != nil || existing.ItemID != itemID {
		if err == nil || errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("karakteristik varian tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if existing.RowVersion != ver {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "row_version karakteristik varian tidak cocok"))
		return
	}
	payload, _ := json.Marshal(map[string]any{"id": existing.ID.String(), "itemId": itemID.String(), "deleted": true})
	n, err := s.repo.DeleteVariantCharacteristicAndEmit(r.Context(), scope, masterdatadb.DeleteItemVariantCharacteristicParams{
		ID: characteristicID, RowVersion: ver, UpdatedBy: &actor,
	}, masterdatadb.InsertOutboxParams{
		AggregateType: "ItemVariantCharacteristic", EventType: "masterdata.item_variant.upserted",
		Payload: payload, OrganizationID: existing.OrganizationID, CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "row_version karakteristik varian tidak cocok"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) createItemUOM(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := requireWrite(w, r)
	if !ok {
		return
	}
	itemID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req itemUOMReq
	key, hash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	code := strings.ToUpper(strings.TrimSpace(req.UomCode))
	if code == "" || len(code) > 20 {
		httpx.WriteError(w, r, httpx.BadRequest("uomCode wajib diisi dan maksimal 20 karakter"))
		return
	}
	factor, err := platform.ParseNumeric(strings.TrimSpace(req.ConversionToBase))
	if err != nil || platform.NumericToRat(factor) == nil || platform.NumericToRat(factor).Sign() <= 0 {
		httpx.WriteError(w, r, httpx.BadRequest("conversionToBase harus angka > 0"))
		return
	}
	payload, _ := json.Marshal(map[string]any{
		"itemId": itemID.String(), "uomCode": code, "conversionToBase": platform.FormatNumeric(factor, 4),
	})
	created, err := s.repo.CreateItemUOMAndEmit(r.Context(), scope, masterdatadb.CreateItemUOMRowParams{
		OrganizationID: scope[0], ItemID: itemID, UomCode: code,
		ConversionToBase: factor, IsBase: req.IsBase, CreatedBy: actor,
	}, masterdatadb.InsertOutboxParams{
		AggregateType: "ItemUOM", EventType: "masterdata.item_uom.upserted",
		Payload: payload, OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("item tidak ditemukan"))
			return
		}
		if errors.Is(err, repository.ErrUOMExists) {
			httpx.WriteError(w, r, httpx.Conflict("DUPLICATE_RESOURCE", "uom sudah terdaftar untuk item ini"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, "uom item gagal dibuat"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, hash, http.StatusCreated, created.RowVersion, map[string]any{
		"id": created.ID, "organizationId": scope[0], "itemId": itemID, "uomCode": code,
		"conversionToBase": platform.FormatNumeric(factor, 4), "isBase": req.IsBase, "rowVersion": created.RowVersion,
	})
}

func (s *Server) convertItemUOM(w http.ResponseWriter, r *http.Request) {
	scope, ok := requireRead(w, r)
	if !ok {
		return
	}
	itemID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	from := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("from")))
	to := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("to")))
	if from == "" || to == "" {
		httpx.WriteError(w, r, httpx.BadRequest("parameter from dan to wajib diisi"))
		return
	}
	qtyRaw := strings.TrimSpace(r.URL.Query().Get("qty"))
	if qtyRaw == "" {
		qtyRaw = "1"
	}
	qtyNum, err := platform.ParseNumeric(qtyRaw)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("qty tidak valid"))
		return
	}
	qtyRat := platform.NumericToRat(qtyNum)
	if qtyRat == nil || qtyRat.Sign() < 0 {
		httpx.WriteError(w, r, httpx.BadRequest("qty harus >= 0"))
		return
	}
	_, uoms, err := s.repo.GetItemWithUOMs(r.Context(), scope, itemID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("item tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	fromFactor, okFrom := repository.UOMFactor(uoms, from)
	toFactor, okTo := repository.UOMFactor(uoms, to)
	if !okFrom || !okTo {
		httpx.WriteError(w, r, httpx.NotFound("uom asal atau tujuan tidak ditemukan pada item"))
		return
	}
	converted, err := repository.ConvertUOMQuantity(qtyRat, fromFactor, toFactor)
	if err != nil {
		httpx.WriteError(w, r, httpx.Unprocessable("UOM_CONVERSION_INVALID", "faktor konversi uom tidak valid"))
		return
	}
	convNum, err := platform.RatToNumeric(converted, 4)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	factorRat := new(big.Rat).Quo(fromFactor, toFactor)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"itemId": itemID, "fromUom": from, "toUom": to,
		"quantity":          platform.FormatNumeric(qtyNum, 4),
		"convertedQuantity": platform.FormatNumeric(convNum, 4),
		"conversionFactor":  factorRat.FloatString(6),
	})
}
