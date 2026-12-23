package httpapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/masterdata-service/internal/masterdatadb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type itemReq struct {
	Code               string `json:"code"`
	Name               string `json:"name"`
	ItemType           string `json:"itemType"`
	BaseUom            string `json:"baseUom"`
	DefaultVendorID    string `json:"defaultVendorId"`
	LeadTimeDays       *int32 `json:"leadTimeDays"`
	ReorderPoint       string `json:"reorderPoint"`
	SafetyStock        string `json:"safetyStock"`
	ValuationMethod    string `json:"valuationMethod"`
	StandardCost       string `json:"standardCost"`
	InventoryAccountID string `json:"inventoryAccountId"`
	CogsAccountID      string `json:"cogsAccountId"`
	DefaultSalesPrice  string `json:"defaultSalesPrice"`
	SalesAccountID     string `json:"salesAccountId"`
}

type parsedItemViews struct {
	defaultVendorID    *uuid.UUID
	leadTimeDays       int32
	reorderPoint       pgtype.Numeric
	safetyStock        pgtype.Numeric
	valuationMethod    string
	standardCost       pgtype.Numeric
	inventoryAccountID *uuid.UUID
	cogsAccountID      *uuid.UUID
	defaultSalesPrice  pgtype.Numeric
	salesAccountID     *uuid.UUID
}

func parseItemViews(req itemReq, defaults *masterdatadb.MdItem) (parsedItemViews, error) {
	var out parsedItemViews
	var err error
	if out.defaultVendorID, err = parseOptionalUUIDPtr("defaultVendorId", req.DefaultVendorID); err != nil {
		return out, err
	}
	if out.inventoryAccountID, err = parseOptionalUUIDPtr("inventoryAccountId", req.InventoryAccountID); err != nil {
		return out, err
	}
	if out.cogsAccountID, err = parseOptionalUUIDPtr("cogsAccountId", req.CogsAccountID); err != nil {
		return out, err
	}
	if out.salesAccountID, err = parseOptionalUUIDPtr("salesAccountId", req.SalesAccountID); err != nil {
		return out, err
	}
	if defaults != nil {
		if strings.TrimSpace(req.DefaultVendorID) == "" && out.defaultVendorID == nil {
			out.defaultVendorID = defaults.DefaultVendorID
		}
		if strings.TrimSpace(req.InventoryAccountID) == "" && out.inventoryAccountID == nil {
			out.inventoryAccountID = defaults.InventoryAccountID
		}
		if strings.TrimSpace(req.CogsAccountID) == "" && out.cogsAccountID == nil {
			out.cogsAccountID = defaults.CogsAccountID
		}
		if strings.TrimSpace(req.SalesAccountID) == "" && out.salesAccountID == nil {
			out.salesAccountID = defaults.SalesAccountID
		}
		out.leadTimeDays = defaults.LeadTimeDays
	}
	if req.LeadTimeDays != nil {
		if *req.LeadTimeDays < 0 {
			return out, httpx.BadRequest("leadTimeDays tidak boleh negatif")
		}
		out.leadTimeDays = *req.LeadTimeDays
	}
	vm := strings.ToUpper(strings.TrimSpace(req.ValuationMethod))
	if vm == "" && defaults != nil {
		vm = defaults.ValuationMethod
	}
	if vm == "" {
		vm = "MOVING_AVG"
	}
	if vm != "MOVING_AVG" && vm != "STANDARD" && vm != "FIFO" {
		return out, httpx.BadRequest("valuationMethod harus MOVING_AVG, STANDARD, atau FIFO")
	}
	out.valuationMethod = vm

	parseNum := func(field, raw string, def *pgtype.Numeric) (pgtype.Numeric, error) {
		if strings.TrimSpace(raw) == "" && def != nil && def.Valid {
			return *def, nil
		}
		return parseNonNegativeNumericDefaultZero(field, raw)
	}
	var defRP, defSS, defSC, defSP *pgtype.Numeric
	if defaults != nil {
		defRP = &defaults.ReorderPoint
		defSS = &defaults.SafetyStock
		defSC = &defaults.StandardCost
		defSP = &defaults.DefaultSalesPrice
	}
	if out.reorderPoint, err = parseNum("reorderPoint", req.ReorderPoint, defRP); err != nil {
		return out, err
	}
	if out.safetyStock, err = parseNum("safetyStock", req.SafetyStock, defSS); err != nil {
		return out, err
	}
	if out.standardCost, err = parseNum("standardCost", req.StandardCost, defSC); err != nil {
		return out, err
	}
	if out.defaultSalesPrice, err = parseNum("defaultSalesPrice", req.DefaultSalesPrice, defSP); err != nil {
		return out, err
	}
	return out, nil
}

func itemChangeSnapshot(code, name, itemType, baseUom string, defaultVendorID *uuid.UUID, leadTimeDays int32, reorderPoint, safetyStock pgtype.Numeric, valuationMethod string, standardCost pgtype.Numeric, inventoryAccountID, cogsAccountID *uuid.UUID, defaultSalesPrice pgtype.Numeric, salesAccountID *uuid.UUID) map[string]any {
	return map[string]any{
		"code": code, "name": name, "itemType": itemType, "baseUom": baseUom,
		"defaultVendorId": uuidPtrValue(defaultVendorID), "leadTimeDays": leadTimeDays,
		"reorderPoint": platform.FormatNumeric(reorderPoint, 4), "safetyStock": platform.FormatNumeric(safetyStock, 4),
		"valuationMethod": valuationMethod, "standardCost": platform.FormatNumeric(standardCost, 4),
		"inventoryAccountId": uuidPtrValue(inventoryAccountID), "cogsAccountId": uuidPtrValue(cogsAccountID),
		"defaultSalesPrice": platform.FormatNumeric(defaultSalesPrice, 4), "salesAccountId": uuidPtrValue(salesAccountID),
	}
}

func (s *Server) createItem(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := requireWrite(w, r)
	if !ok {
		return
	}
	var req itemReq
	key, hash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	code := strings.TrimSpace(req.Code)
	name := strings.TrimSpace(req.Name)
	it := strings.ToLower(strings.TrimSpace(req.ItemType))
	uom := strings.ToUpper(strings.TrimSpace(req.BaseUom))
	if code == "" || name == "" || uom == "" || (it != "stock" && it != "service" && it != "asset") {
		httpx.WriteError(w, r, httpx.BadRequest("code, name, baseUom, dan itemType (stock/service/asset) wajib diisi"))
		return
	}
	views, err := parseItemViews(req, nil)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	after := itemChangeSnapshot(code, name, it, uom, views.defaultVendorID, views.leadTimeDays, views.reorderPoint, views.safetyStock, views.valuationMethod, views.standardCost, views.inventoryAccountID, views.cogsAccountID, views.defaultSalesPrice, views.salesAccountID)
	payload := marshalChangeEvent(map[string]any{"code": code, "name": name, "itemType": it, "baseUom": uom}, "I", nil, after)
	ev := masterdatadb.InsertOutboxParams{
		AggregateType:  "Item",
		EventType:      "masterdata.item.upserted",
		Payload:        payload,
		OrganizationID: scope[0],
		CorrelationID:  httpx.CorrelationUUID(r),
	}
	created, err := s.repo.CreateItemAndEmit(r.Context(), scope, masterdatadb.CreateItemParams{
		OrganizationID:     scope[0],
		Code:               code,
		Name:               name,
		ItemType:           it,
		BaseUom:            uom,
		DefaultVendorID:    views.defaultVendorID,
		LeadTimeDays:       views.leadTimeDays,
		ReorderPoint:       views.reorderPoint,
		SafetyStock:        views.safetyStock,
		ValuationMethod:    views.valuationMethod,
		StandardCost:       views.standardCost,
		InventoryAccountID: views.inventoryAccountID,
		CogsAccountID:      views.cogsAccountID,
		DefaultSalesPrice:  views.defaultSalesPrice,
		SalesAccountID:     views.salesAccountID,
		CreatedBy:          actor,
	}, ev)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "kode item sudah terdaftar"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, hash, http.StatusCreated, created.RowVersion, map[string]any{
		"id":                 created.ID,
		"code":               code,
		"name":               name,
		"itemType":           it,
		"baseUom":            uom,
		"defaultVendorId":    uuidPtrValue(views.defaultVendorID),
		"leadTimeDays":       views.leadTimeDays,
		"reorderPoint":       platform.FormatNumeric(views.reorderPoint, 4),
		"safetyStock":        platform.FormatNumeric(views.safetyStock, 4),
		"valuationMethod":    views.valuationMethod,
		"standardCost":       platform.FormatNumeric(views.standardCost, 4),
		"inventoryAccountId": uuidPtrValue(views.inventoryAccountID),
		"cogsAccountId":      uuidPtrValue(views.cogsAccountID),
		"defaultSalesPrice":  platform.FormatNumeric(views.defaultSalesPrice, 4),
		"salesAccountId":     uuidPtrValue(views.salesAccountID),
		"rowVersion":         created.RowVersion,
	})
}

func (s *Server) listItems(w http.ResponseWriter, r *http.Request) {
	scope, ok := requireRead(w, r)
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var itPtr *string
	if it := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("itemType"))); it != "" {
		itPtr = &it
	}
	rows, total, err := s.repo.ListItemsWithCount(r.Context(), scope, masterdatadb.ListItemsParams{
		Limit:    limit,
		Offset:   offset,
		ItemType: itPtr,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, item := range rows {
		out = append(out, map[string]any{
			"id":                 item.ID,
			"organizationId":     item.OrganizationID,
			"code":               item.Code,
			"name":               item.Name,
			"itemType":           item.ItemType,
			"baseUom":            item.BaseUom,
			"defaultVendorId":    uuidPtrValue(item.DefaultVendorID),
			"leadTimeDays":       item.LeadTimeDays,
			"reorderPoint":       platform.FormatNumeric(item.ReorderPoint, 4),
			"safetyStock":        platform.FormatNumeric(item.SafetyStock, 4),
			"valuationMethod":    item.ValuationMethod,
			"standardCost":       platform.FormatNumeric(item.StandardCost, 4),
			"inventoryAccountId": uuidPtrValue(item.InventoryAccountID),
			"cogsAccountId":      uuidPtrValue(item.CogsAccountID),
			"defaultSalesPrice":  platform.FormatNumeric(item.DefaultSalesPrice, 4),
			"salesAccountId":     uuidPtrValue(item.SalesAccountID),
			"rowVersion":         item.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) getItem(w http.ResponseWriter, r *http.Request) {
	scope, ok := requireRead(w, r)
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	item, uoms, err := s.repo.GetItemWithUOMs(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("item tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	uomOut := make([]map[string]any, 0, len(uoms))
	for _, u := range uoms {
		uomOut = append(uomOut, map[string]any{
			"id":               u.ID,
			"uomCode":          u.UomCode,
			"conversionToBase": platform.FormatNumeric(u.ConversionToBase, 4),
			"isBase":           u.IsBase,
			"rowVersion":       u.RowVersion,
		})
	}
	httpx.WriteIDResponse(w, http.StatusOK, item.RowVersion, map[string]any{
		"id":                 item.ID,
		"organizationId":     item.OrganizationID,
		"code":               item.Code,
		"name":               item.Name,
		"itemType":           item.ItemType,
		"baseUom":            item.BaseUom,
		"defaultVendorId":    uuidPtrValue(item.DefaultVendorID),
		"leadTimeDays":       item.LeadTimeDays,
		"reorderPoint":       platform.FormatNumeric(item.ReorderPoint, 4),
		"safetyStock":        platform.FormatNumeric(item.SafetyStock, 4),
		"valuationMethod":    item.ValuationMethod,
		"standardCost":       platform.FormatNumeric(item.StandardCost, 4),
		"inventoryAccountId": uuidPtrValue(item.InventoryAccountID),
		"cogsAccountId":      uuidPtrValue(item.CogsAccountID),
		"defaultSalesPrice":  platform.FormatNumeric(item.DefaultSalesPrice, 4),
		"salesAccountId":     uuidPtrValue(item.SalesAccountID),
		"rowVersion":         item.RowVersion,
		"uoms":               uomOut,
	})
}

func (s *Server) updateItem(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := requireWrite(w, r)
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
	var req itemReq
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	name := strings.TrimSpace(req.Name)
	it := strings.ToLower(strings.TrimSpace(req.ItemType))
	uom := strings.ToUpper(strings.TrimSpace(req.BaseUom))
	if name == "" || uom == "" || (it != "stock" && it != "service" && it != "asset") {
		httpx.WriteError(w, r, httpx.BadRequest("name, baseUom, dan itemType (stock/service/asset) wajib valid"))
		return
	}
	existing, _, err := s.repo.GetItemWithUOMs(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("item tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if existing.OrganizationID == platform.SystemOrgID {
		httpx.WriteError(w, r, httpx.Forbidden("system item tidak dapat dimodifikasi"))
		return
	}
	if existing.RowVersion != ver {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "row_version item tidak cocok"))
		return
	}
	views, err := parseItemViews(req, &existing)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	before := itemChangeSnapshot(existing.Code, existing.Name, existing.ItemType, existing.BaseUom, existing.DefaultVendorID, existing.LeadTimeDays, existing.ReorderPoint, existing.SafetyStock, existing.ValuationMethod, existing.StandardCost, existing.InventoryAccountID, existing.CogsAccountID, existing.DefaultSalesPrice, existing.SalesAccountID)
	after := itemChangeSnapshot(existing.Code, name, it, uom, views.defaultVendorID, views.leadTimeDays, views.reorderPoint, views.safetyStock, views.valuationMethod, views.standardCost, views.inventoryAccountID, views.cogsAccountID, views.defaultSalesPrice, views.salesAccountID)
	payload := marshalChangeEvent(map[string]any{"id": id.String(), "code": existing.Code, "name": name, "itemType": it, "baseUom": uom}, "U", before, after)
	newVer, err := s.repo.UpdateItemAndEmit(r.Context(), scope, masterdatadb.UpdateItemParams{
		ID:                 id,
		RowVersion:         ver,
		Name:               name,
		ItemType:           it,
		BaseUom:            uom,
		DefaultVendorID:    views.defaultVendorID,
		LeadTimeDays:       views.leadTimeDays,
		ReorderPoint:       views.reorderPoint,
		SafetyStock:        views.safetyStock,
		ValuationMethod:    views.valuationMethod,
		StandardCost:       views.standardCost,
		InventoryAccountID: views.inventoryAccountID,
		CogsAccountID:      views.cogsAccountID,
		DefaultSalesPrice:  views.defaultSalesPrice,
		SalesAccountID:     views.salesAccountID,
		UpdatedBy:          &actor,
	}, masterdatadb.InsertOutboxParams{
		AggregateType:  "Item",
		AggregateID:    id,
		EventType:      "masterdata.item.upserted",
		Payload:        payload,
		OrganizationID: existing.OrganizationID,
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "item berubah secara bersamaan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, newVer, map[string]any{
		"id":                 id,
		"code":               existing.Code,
		"name":               name,
		"itemType":           it,
		"baseUom":            uom,
		"defaultVendorId":    uuidPtrValue(views.defaultVendorID),
		"leadTimeDays":       views.leadTimeDays,
		"reorderPoint":       platform.FormatNumeric(views.reorderPoint, 4),
		"safetyStock":        platform.FormatNumeric(views.safetyStock, 4),
		"valuationMethod":    views.valuationMethod,
		"standardCost":       platform.FormatNumeric(views.standardCost, 4),
		"inventoryAccountId": uuidPtrValue(views.inventoryAccountID),
		"cogsAccountId":      uuidPtrValue(views.cogsAccountID),
		"defaultSalesPrice":  platform.FormatNumeric(views.defaultSalesPrice, 4),
		"salesAccountId":     uuidPtrValue(views.salesAccountID),
		"rowVersion":         newVer,
	})
}

func (s *Server) deleteItem(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := requireWrite(w, r)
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
	existing, _, err := s.repo.GetItemWithUOMs(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("item tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if existing.OrganizationID == platform.SystemOrgID {
		httpx.WriteError(w, r, httpx.Forbidden("system item tidak dapat dihapus"))
		return
	}
	before := itemChangeSnapshot(existing.Code, existing.Name, existing.ItemType, existing.BaseUom, existing.DefaultVendorID, existing.LeadTimeDays, existing.ReorderPoint, existing.SafetyStock, existing.ValuationMethod, existing.StandardCost, existing.InventoryAccountID, existing.CogsAccountID, existing.DefaultSalesPrice, existing.SalesAccountID)
	payload := marshalChangeEvent(map[string]any{"code": existing.Code, "name": existing.Name, "itemType": existing.ItemType, "baseUom": existing.BaseUom}, "D", before, nil)
	n, err := s.repo.DeleteItemAndEmit(r.Context(), scope, masterdatadb.DeleteItemParams{
		ID:         id,
		RowVersion: ver,
		UpdatedBy:  &actor,
	}, masterdatadb.InsertOutboxParams{
		AggregateType:  "Item",
		AggregateID:    id,
		EventType:      "masterdata.item.upserted",
		Payload:        payload,
		OrganizationID: existing.OrganizationID,
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "row_version item tidak cocok"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
