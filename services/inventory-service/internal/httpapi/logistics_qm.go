package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/inventory-service/internal/inventorydb"
	"github.com/sinergiinvestasiproperti/erp/services/inventory-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type handlingUnitDTO struct {
	ID           string  `json:"id"`
	Sscc         string  `json:"sscc"`
	HuType       string  `json:"huType"`
	ParentHuID   *string `json:"parentHuId"`
	WarehouseID  string  `json:"warehouseId"`
	StorageBinID *string `json:"storageBinId"`
	ItemID       *string `json:"itemId"`
	BatchID      *string `json:"batchId"`
	Quantity     string  `json:"quantity"`
	Status       string  `json:"status"`
	RowVersion   int32   `json:"rowVersion"`
}

type serialNumberDTO struct {
	ID                string  `json:"id"`
	ItemID            string  `json:"itemId"`
	SerialNo          string  `json:"serialNo"`
	WarehouseID       *string `json:"warehouseId"`
	BatchID           *string `json:"batchId"`
	Status            string  `json:"status"`
	SourceDocumentRef *string `json:"sourceDocumentRef"`
	RowVersion        int32   `json:"rowVersion"`
}

type pickWaveDTO struct {
	ID          string  `json:"id"`
	WaveNo      string  `json:"waveNo"`
	WarehouseID string  `json:"warehouseId"`
	AssignedTo  *string `json:"assignedTo"`
	Status      string  `json:"status"`
	RowVersion  int32   `json:"rowVersion"`
}

type pickWaveLineDTO struct {
	ID           string  `json:"id"`
	LineNo       int32   `json:"lineNo"`
	ItemID       string  `json:"itemId"`
	StorageBinID *string `json:"storageBinId"`
	BatchID      *string `json:"batchId"`
	RequestedQty string  `json:"requestedQty"`
	PickedQty    string  `json:"pickedQty"`
	Status       string  `json:"status"`
	RowVersion   int32   `json:"rowVersion"`
}

type specialStockDTO struct {
	ID               string  `json:"id"`
	SpecialStockType string  `json:"specialStockType"`
	VendorID         *string `json:"vendorId"`
	CustomerID       *string `json:"customerId"`
	ReferenceNo      string  `json:"referenceNo"`
	WarehouseID      string  `json:"warehouseId"`
	ItemID           string  `json:"itemId"`
	Quantity         string  `json:"quantity"`
	Status           string  `json:"status"`
	RowVersion       int32   `json:"rowVersion"`
}

type qmCertificateDTO struct {
	ID              string  `json:"id"`
	CertificateNo   string  `json:"certificateNo"`
	CertificateType string  `json:"certificateType"`
	InspectionLotID *string `json:"inspectionLotId"`
	ItemID          string  `json:"itemId"`
	BatchID         *string `json:"batchId"`
	VendorID        *string `json:"vendorId"`
	IssuedDate      *string `json:"issuedDate"`
	ValidUntil      *string `json:"validUntil"`
	Status          string  `json:"status"`
	Notes           *string `json:"notes"`
	RowVersion      int32   `json:"rowVersion"`
}

type capaDTO struct {
	ID                 string  `json:"id"`
	CapaNo             string  `json:"capaNo"`
	Source             string  `json:"source"`
	SourceRef          string  `json:"sourceRef"`
	ItemID             *string `json:"itemId"`
	Severity           string  `json:"severity"`
	Status             string  `json:"status"`
	DStep              int32   `json:"dStep"`
	ProblemDescription string  `json:"problemDescription"`
	RootCause          *string `json:"rootCause"`
	CorrectiveAction   *string `json:"correctiveAction"`
	PreventiveAction   *string `json:"preventiveAction"`
	OwnerID            *string `json:"ownerId"`
	DueDate            *string `json:"dueDate"`
	ClosedAt           *string `json:"closedAt"`
	RowVersion         int32   `json:"rowVersion"`
}

func uuidPtrStr(p *uuid.UUID) *string {
	if p == nil {
		return nil
	}
	s := p.String()
	return &s
}

func strPtr(p *string) *string {
	if p == nil {
		return nil
	}
	s := *p
	return &s
}

func datePtr(p pgtype.Date) *string {
	if !p.Valid {
		return nil
	}
	s := platform.FormatDate(p)
	return &s
}

func tsPtr(p pgtype.Timestamptz) *string {
	if !p.Valid {
		return nil
	}
	s := p.Time.UTC().Format("2006-01-02T15:04:05Z07:00")
	return &s
}

func toHUDTO(r inventorydb.GetHandlingUnitRow) handlingUnitDTO {
	return handlingUnitDTO{
		ID: r.ID.String(), Sscc: r.Sscc, HuType: r.HuType,
		ParentHuID: uuidPtrStr(r.ParentHuID), WarehouseID: r.WarehouseID.String(),
		StorageBinID: uuidPtrStr(r.StorageBinID), ItemID: uuidPtrStr(r.ItemID),
		BatchID: uuidPtrStr(r.BatchID), Quantity: platform.FormatNumeric(r.Quantity, 4),
		Status: r.Status, RowVersion: r.RowVersion,
	}
}

func toSerialDTO(r inventorydb.GetSerialNumberRow) serialNumberDTO {
	return serialNumberDTO{
		ID: r.ID.String(), ItemID: r.ItemID.String(), SerialNo: r.SerialNo,
		WarehouseID: uuidPtrStr(r.WarehouseID), BatchID: uuidPtrStr(r.BatchID),
		Status: r.Status, SourceDocumentRef: strPtr(r.SourceDocumentRef), RowVersion: r.RowVersion,
	}
}

func toWaveDTO(r inventorydb.GetPickWaveRow) pickWaveDTO {
	return pickWaveDTO{
		ID: r.ID.String(), WaveNo: r.WaveNo, WarehouseID: r.WarehouseID.String(),
		AssignedTo: uuidPtrStr(r.AssignedTo), Status: r.Status, RowVersion: r.RowVersion,
	}
}

func toWaveLineDTO(r inventorydb.ListPickWaveLinesRow) pickWaveLineDTO {
	return pickWaveLineDTO{
		ID: r.ID.String(), LineNo: r.LineNo, ItemID: r.ItemID.String(),
		StorageBinID: uuidPtrStr(r.StorageBinID), BatchID: uuidPtrStr(r.BatchID),
		RequestedQty: platform.FormatNumeric(r.RequestedQty, 4),
		PickedQty:    platform.FormatNumeric(r.PickedQty, 4),
		Status:       r.Status, RowVersion: r.RowVersion,
	}
}

func toSpecialDTO(r inventorydb.GetSpecialStockBalanceRow) specialStockDTO {
	return specialStockDTO{
		ID: r.ID.String(), SpecialStockType: r.SpecialStockType,
		VendorID: uuidPtrStr(r.VendorID), CustomerID: uuidPtrStr(r.CustomerID),
		ReferenceNo: r.ReferenceNo, WarehouseID: r.WarehouseID.String(),
		ItemID: r.ItemID.String(), Quantity: platform.FormatNumeric(r.Quantity, 4),
		Status: r.Status, RowVersion: r.RowVersion,
	}
}

func toCertDTO(r inventorydb.GetQMCertificateRow) qmCertificateDTO {
	return qmCertificateDTO{
		ID: r.ID.String(), CertificateNo: r.CertificateNo, CertificateType: r.CertificateType,
		InspectionLotID: uuidPtrStr(r.InspectionLotID), ItemID: r.ItemID.String(),
		BatchID: uuidPtrStr(r.BatchID), VendorID: uuidPtrStr(r.VendorID),
		IssuedDate: datePtr(r.IssuedDate), ValidUntil: datePtr(r.ValidUntil),
		Status: r.Status, Notes: strPtr(r.Notes), RowVersion: r.RowVersion,
	}
}

func toCAPADTO(r inventorydb.GetCAPANotificationRow) capaDTO {
	return capaDTO{
		ID: r.ID.String(), CapaNo: r.CapaNo, Source: r.Source, SourceRef: r.SourceRef,
		ItemID: uuidPtrStr(r.ItemID), Severity: r.Severity, Status: r.Status, DStep: r.DStep,
		ProblemDescription: r.ProblemDescription, RootCause: strPtr(r.RootCause),
		CorrectiveAction: strPtr(r.CorrectiveAction), PreventiveAction: strPtr(r.PreventiveAction),
		OwnerID: uuidPtrStr(r.OwnerID), DueDate: datePtr(r.DueDate), ClosedAt: tsPtr(r.ClosedAt),
		RowVersion: r.RowVersion,
	}
}

func validHuType(t string) bool {
	switch t {
	case "Pallet", "Case", "Carton", "Pack":
		return true
	}
	return false
}

func validSerialStatus(s string) bool {
	switch s {
	case "InStock", "Reserved", "Issued", "Returned", "Scrapped":
		return true
	}
	return false
}

func validSpecialStockType(t string) bool {
	switch t {
	case "Subcontract", "Consignment", "STO2Step", "Project", "SalesOrder":
		return true
	}
	return false
}

func validCapaSource(s string) bool {
	switch s {
	case "InspectionLot", "Complaint", "Audit":
		return true
	}
	return false
}

func validCapaSeverity(s string) bool {
	switch s {
	case "Low", "Medium", "High", "Critical":
		return true
	}
	return false
}

func validCapaStatus(s string) bool {
	switch s {
	case "Open", "InProgress", "Closed":
		return true
	}
	return false
}

func (s *Server) listHandlingUnits(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "inventory:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var whPtr, parentPtr *uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("warehouseId")); raw != "" {
		id, err := httpx.ParseUUIDParam("warehouseId", raw)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		whPtr = &id
	}
	if raw := strings.TrimSpace(r.URL.Query().Get("parentHuId")); raw != "" {
		id, err := httpx.ParseUUIDParam("parentHuId", raw)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		parentPtr = &id
	}
	rows, total, err := s.repo.ListHandlingUnitsWithCount(r.Context(), scope, inventorydb.ListHandlingUnitsParams{
		Limit: limit, Offset: offset, WarehouseID: whPtr, ParentHuID: parentPtr,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]handlingUnitDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, toHUDTO(inventorydb.GetHandlingUnitRow(row)))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out, Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createHandlingUnit(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "inventory:write")
	if !ok {
		return
	}
	var req struct {
		Sscc         string  `json:"sscc"`
		HuType       string  `json:"huType"`
		ParentHuID   *string `json:"parentHuId"`
		WarehouseID  string  `json:"warehouseId"`
		StorageBinID *string `json:"storageBinId"`
		ItemID       *string `json:"itemId"`
		BatchID      *string `json:"batchId"`
		Quantity     string  `json:"quantity"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	sscc := strings.TrimSpace(req.Sscc)
	if len(sscc) < 10 || len(sscc) > 20 {
		httpx.WriteError(w, r, httpx.BadRequest("sscc harus 10-20 karakter"))
		return
	}
	huType := strings.TrimSpace(req.HuType)
	if huType == "" {
		huType = "Carton"
	}
	if !validHuType(huType) {
		httpx.WriteError(w, r, httpx.BadRequest("huType tidak valid"))
		return
	}
	whID, err := httpx.ParseUUIDParam("warehouseId", req.WarehouseID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var parentID, binID, itemID, batchID *uuid.UUID
	for _, pair := range []struct {
		name string
		raw  *string
		dst  **uuid.UUID
	}{
		{"parentHuId", req.ParentHuID, &parentID},
		{"storageBinId", req.StorageBinID, &binID},
		{"itemId", req.ItemID, &itemID},
		{"batchId", req.BatchID, &batchID},
	} {
		if pair.raw != nil && strings.TrimSpace(*pair.raw) != "" {
			id, e := httpx.ParseUUIDParam(pair.name, *pair.raw)
			if e != nil {
				httpx.WriteError(w, r, e)
				return
			}
			*pair.dst = &id
		}
	}
	qtyNum, err := platform.ParseNumeric(defaultZeroStr(req.Quantity))
	if err != nil || platform.NumericToRat(qtyNum).Sign() < 0 {
		httpx.WriteError(w, r, httpx.BadRequest("quantity harus >= 0"))
		return
	}
	payload, _ := json.Marshal(map[string]any{"sscc": sscc, "huType": huType, "warehouseId": whID.String()})
	created, err := s.repo.CreateHandlingUnitAndEmit(r.Context(), scope, inventorydb.CreateHandlingUnitParams{
		OrganizationID: scope[0], Sscc: sscc, HuType: huType, ParentHuID: parentID,
		WarehouseID: whID, StorageBinID: binID, ItemID: itemID, BatchID: batchID,
		Quantity: qtyNum, Status: "Open", CreatedBy: user,
	}, inventorydb.InsertOutboxParams{
		AggregateType: "HandlingUnit", EventType: "inventory.hu.upserted",
		Payload: payload, OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "handling unit sudah ada"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, handlingUnitDTO{
		ID: created.ID.String(), Sscc: sscc, HuType: huType, WarehouseID: whID.String(),
		Quantity: platform.FormatNumeric(qtyNum, 4), Status: "Open", RowVersion: created.RowVersion,
	})
}

func (s *Server) getHandlingUnit(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "inventory:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.repo.GetHandlingUnit(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("handling unit tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, toHUDTO(row))
}

func (s *Server) listHandlingUnitChildren(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "inventory:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rows, err := s.repo.ListHandlingUnitChildren(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]handlingUnitDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, toHUDTO(inventorydb.GetHandlingUnitRow(row)))
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": out})
}

func (s *Server) updateHandlingUnitParent(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "inventory:write")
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
		ParentHuID *string `json:"parentHuId"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, httpx.BadRequest(err.Error()))
		return
	}
	var parentID *uuid.UUID
	if req.ParentHuID != nil && strings.TrimSpace(*req.ParentHuID) != "" {
		pid, e := httpx.ParseUUIDParam("parentHuId", *req.ParentHuID)
		if e != nil {
			httpx.WriteError(w, r, e)
			return
		}
		parentID = &pid
	}
	updated, err := s.repo.UpdateHandlingUnitParentAndEmit(r.Context(), scope, id, rv, parentID, user, inventorydb.InsertOutboxParams{
		AggregateType: "HandlingUnit", EventType: "inventory.hu.upserted",
		Payload: json.RawMessage(`{}`), OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "handling unit atau rowVersion tidak cocok"))
			return
		}
		if errors.Is(err, repository.ErrHUCycle) {
			httpx.WriteError(w, r, httpx.Unprocessable("HU_CYCLE", err.Error()))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"id": id.String(), "parentHuId": uuidPtrStr(updated.ParentHuID), "rowVersion": updated.RowVersion,
	})
}

func (s *Server) listSerialNumbers(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "inventory:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var itemPtr *uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("itemId")); raw != "" {
		id, err := httpx.ParseUUIDParam("itemId", raw)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		itemPtr = &id
	}
	var statusPtr *string
	if st := strings.TrimSpace(r.URL.Query().Get("status")); st != "" {
		if !validSerialStatus(st) {
			httpx.WriteError(w, r, httpx.BadRequest("status tidak valid"))
			return
		}
		statusPtr = &st
	}
	rows, total, err := s.repo.ListSerialNumbersWithCount(r.Context(), scope, inventorydb.ListSerialNumbersParams{
		Limit: limit, Offset: offset, ItemID: itemPtr, Status: statusPtr,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]serialNumberDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, toSerialDTO(inventorydb.GetSerialNumberRow(row)))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out, Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createSerialNumber(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "inventory:write")
	if !ok {
		return
	}
	var req struct {
		ItemID            string  `json:"itemId"`
		SerialNo          string  `json:"serialNo"`
		WarehouseID       *string `json:"warehouseId"`
		BatchID           *string `json:"batchId"`
		SourceDocumentRef string  `json:"sourceDocumentRef"`
	}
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
	serialNo := strings.TrimSpace(req.SerialNo)
	if serialNo == "" {
		httpx.WriteError(w, r, httpx.BadRequest("serialNo wajib diisi"))
		return
	}
	var whID, batchID *uuid.UUID
	if req.WarehouseID != nil && strings.TrimSpace(*req.WarehouseID) != "" {
		id, e := httpx.ParseUUIDParam("warehouseId", *req.WarehouseID)
		if e != nil {
			httpx.WriteError(w, r, e)
			return
		}
		whID = &id
	}
	if req.BatchID != nil && strings.TrimSpace(*req.BatchID) != "" {
		id, e := httpx.ParseUUIDParam("batchId", *req.BatchID)
		if e != nil {
			httpx.WriteError(w, r, e)
			return
		}
		batchID = &id
	}
	payload, _ := json.Marshal(map[string]any{"itemId": itemID.String(), "serialNo": serialNo})
	created, err := s.repo.CreateSerialNumberAndEmit(r.Context(), scope, inventorydb.CreateSerialNumberParams{
		OrganizationID: scope[0], ItemID: itemID, SerialNo: serialNo, WarehouseID: whID,
		BatchID: batchID, SourceDocumentRef: optStringPtr(req.SourceDocumentRef), CreatedBy: user,
	}, inventorydb.InsertOutboxParams{
		AggregateType: "SerialNumber", EventType: "inventory.serial.upserted",
		Payload: payload, OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "serial number sudah ada"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, serialNumberDTO{
		ID: created.ID.String(), ItemID: itemID.String(), SerialNo: serialNo,
		WarehouseID: uuidPtrStr(whID), BatchID: uuidPtrStr(batchID),
		Status: created.Status, SourceDocumentRef: optStringPtr(req.SourceDocumentRef), RowVersion: created.RowVersion,
	})
}

func (s *Server) getSerialNumber(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "inventory:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.repo.GetSerialNumber(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("serial number tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, toSerialDTO(row))
}

func (s *Server) transitionSerialNumber(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "inventory:write")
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
		Status string `json:"status"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, httpx.BadRequest(err.Error()))
		return
	}
	status := strings.TrimSpace(req.Status)
	if !validSerialStatus(status) {
		httpx.WriteError(w, r, httpx.BadRequest("status tidak valid"))
		return
	}
	updated, err := s.repo.TransitionSerialNumberAndEmit(r.Context(), scope, id, rv, status, user, inventorydb.InsertOutboxParams{
		AggregateType: "SerialNumber", EventType: "inventory.serial.upserted",
		Payload: json.RawMessage(`{}`), OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "serial number atau rowVersion tidak cocok"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"id": id.String(), "status": updated.Status, "rowVersion": updated.RowVersion})
}

func (s *Server) listPickWaves(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "inventory:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var statusPtr *string
	if st := strings.TrimSpace(r.URL.Query().Get("status")); st != "" {
		statusPtr = &st
	}
	rows, total, err := s.repo.ListPickWavesWithCount(r.Context(), scope, inventorydb.ListPickWavesParams{
		Limit: limit, Offset: offset, Status: statusPtr,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]pickWaveDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, toWaveDTO(inventorydb.GetPickWaveRow(row)))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out, Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createPickWave(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "inventory:write")
	if !ok {
		return
	}
	var req struct {
		WaveNo      string  `json:"waveNo"`
		WarehouseID string  `json:"warehouseId"`
		AssignedTo  *string `json:"assignedTo"`
		Lines       []struct {
			LineNo       int32   `json:"lineNo"`
			ItemID       string  `json:"itemId"`
			StorageBinID *string `json:"storageBinId"`
			BatchID      *string `json:"batchId"`
			RequestedQty string  `json:"requestedQty"`
		} `json:"lines"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	waveNo := strings.TrimSpace(req.WaveNo)
	if waveNo == "" {
		httpx.WriteError(w, r, httpx.BadRequest("waveNo wajib diisi"))
		return
	}
	whID, err := httpx.ParseUUIDParam("warehouseId", req.WarehouseID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if len(req.Lines) == 0 {
		httpx.WriteError(w, r, httpx.BadRequest("lines wajib berisi minimal 1 baris"))
		return
	}
	var assigned *uuid.UUID
	if req.AssignedTo != nil && strings.TrimSpace(*req.AssignedTo) != "" {
		id, e := httpx.ParseUUIDParam("assignedTo", *req.AssignedTo)
		if e != nil {
			httpx.WriteError(w, r, e)
			return
		}
		assigned = &id
	}
	lines := make([]inventorydb.CreatePickWaveLineParams, 0, len(req.Lines))
	payLines := make([]map[string]any, 0, len(req.Lines))
	for i, l := range req.Lines {
		lineNo := l.LineNo
		if lineNo == 0 {
			lineNo = int32(i + 1)
		}
		itemID, e := httpx.ParseUUIDParam("itemId", l.ItemID)
		if e != nil {
			httpx.WriteError(w, r, e)
			return
		}
		qtyNum, e := platform.ParseNumeric(l.RequestedQty)
		if e != nil || platform.NumericToRat(qtyNum).Sign() <= 0 {
			httpx.WriteError(w, r, httpx.BadRequest("requestedQty harus > 0"))
			return
		}
		var binID, batchID *uuid.UUID
		if l.StorageBinID != nil && strings.TrimSpace(*l.StorageBinID) != "" {
			id, e := httpx.ParseUUIDParam("storageBinId", *l.StorageBinID)
			if e != nil {
				httpx.WriteError(w, r, e)
				return
			}
			binID = &id
		}
		if l.BatchID != nil && strings.TrimSpace(*l.BatchID) != "" {
			id, e := httpx.ParseUUIDParam("batchId", *l.BatchID)
			if e != nil {
				httpx.WriteError(w, r, e)
				return
			}
			batchID = &id
		}
		lines = append(lines, inventorydb.CreatePickWaveLineParams{
			OrganizationID: scope[0], LineNo: lineNo, ItemID: itemID,
			StorageBinID: binID, BatchID: batchID, RequestedQty: qtyNum, CreatedBy: user,
		})
		payLines = append(payLines, map[string]any{"lineNo": lineNo, "itemId": itemID.String(), "requestedQty": platform.FormatNumeric(qtyNum, 4)})
	}
	payload, _ := json.Marshal(map[string]any{"waveNo": waveNo, "warehouseId": whID.String(), "lines": payLines})
	created, err := s.repo.CreatePickWaveWithLinesAndEmit(r.Context(), scope, inventorydb.CreatePickWaveParams{
		OrganizationID: scope[0], WaveNo: waveNo, WarehouseID: whID, AssignedTo: assigned, CreatedBy: user,
	}, lines, inventorydb.InsertOutboxParams{
		AggregateType: "PickWave", EventType: "inventory.pick_wave.created",
		Payload: payload, OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "pick wave sudah ada"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, pickWaveDTO{
		ID: created.ID.String(), WaveNo: waveNo, WarehouseID: whID.String(),
		AssignedTo: uuidPtrStr(assigned), Status: created.Status, RowVersion: created.RowVersion,
	})
}

func (s *Server) getPickWave(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "inventory:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	detail, err := s.repo.GetPickWaveDetail(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("pick wave tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	lines := make([]pickWaveLineDTO, 0, len(detail.Lines))
	for _, l := range detail.Lines {
		lines = append(lines, toWaveLineDTO(l))
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"header": toWaveDTO(detail.Header), "lines": lines,
	})
}

func (s *Server) pickPickWaveLine(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "inventory:write")
	if !ok {
		return
	}
	waveID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	lineID, err := httpx.ParseUUIDParam("lineId", r.PathValue("lineId"))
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
	qtyNum, err := platform.ParseNumeric(req.Qty)
	if err != nil || platform.NumericToRat(qtyNum).Sign() <= 0 {
		httpx.WriteError(w, r, httpx.BadRequest("qty harus > 0"))
		return
	}
	res, err := s.repo.PickWaveLineAndEmit(r.Context(), scope, waveID, lineID, qtyNum, user, inventorydb.InsertOutboxParams{
		AggregateType: "PickWave", EventType: "inventory.pick_wave.picked",
		Payload: json.RawMessage(`{}`), OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("pick wave atau line tidak ditemukan"))
			return
		}
		if errors.Is(err, repository.ErrPickQtyExceeded) {
			httpx.WriteError(w, r, httpx.Unprocessable("PICK_QTY_EXCEEDED", err.Error()))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"lineId":     lineID.String(),
		"pickedQty":  platform.FormatNumeric(res.Line.PickedQty, 4),
		"lineStatus": res.Line.Status, "lineRowVersion": res.Line.RowVersion,
		"waveStatus": res.WaveStatus, "waveRowVersion": res.WaveRowVersion,
	})
}

func (s *Server) listSpecialStocks(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "inventory:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var typePtr *string
	if t := strings.TrimSpace(r.URL.Query().Get("specialStockType")); t != "" {
		if !validSpecialStockType(t) {
			httpx.WriteError(w, r, httpx.BadRequest("specialStockType tidak valid"))
			return
		}
		typePtr = &t
	}
	var itemPtr *uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("itemId")); raw != "" {
		id, err := httpx.ParseUUIDParam("itemId", raw)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		itemPtr = &id
	}
	rows, total, err := s.repo.ListSpecialStockBalancesWithCount(r.Context(), scope, inventorydb.ListSpecialStockBalancesParams{
		Limit: limit, Offset: offset, SpecialStockType: typePtr, ItemID: itemPtr,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]specialStockDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, toSpecialDTO(inventorydb.GetSpecialStockBalanceRow(row)))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out, Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createSpecialStock(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "inventory:write")
	if !ok {
		return
	}
	var req struct {
		SpecialStockType string  `json:"specialStockType"`
		VendorID         *string `json:"vendorId"`
		CustomerID       *string `json:"customerId"`
		ReferenceNo      string  `json:"referenceNo"`
		WarehouseID      string  `json:"warehouseId"`
		ItemID           string  `json:"itemId"`
		Quantity         string  `json:"quantity"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	st := strings.TrimSpace(req.SpecialStockType)
	if !validSpecialStockType(st) {
		httpx.WriteError(w, r, httpx.BadRequest("specialStockType tidak valid"))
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
	qtyNum, err := platform.ParseNumeric(req.Quantity)
	if err != nil || platform.NumericToRat(qtyNum).Sign() < 0 {
		httpx.WriteError(w, r, httpx.BadRequest("quantity harus >= 0"))
		return
	}
	var vendorID, customerID *uuid.UUID
	for _, pair := range []struct {
		name string
		raw  *string
		dst  **uuid.UUID
	}{
		{"vendorId", req.VendorID, &vendorID},
		{"customerId", req.CustomerID, &customerID},
	} {
		if pair.raw != nil && strings.TrimSpace(*pair.raw) != "" {
			id, e := httpx.ParseUUIDParam(pair.name, *pair.raw)
			if e != nil {
				httpx.WriteError(w, r, e)
				return
			}
			*pair.dst = &id
		}
	}
	payload, _ := json.Marshal(map[string]any{
		"specialStockType": st, "warehouseId": whID.String(), "itemId": itemID.String(),
		"quantity": platform.FormatNumeric(qtyNum, 4),
	})
	created, err := s.repo.CreateSpecialStockBalanceAndEmit(r.Context(), scope, inventorydb.CreateSpecialStockBalanceParams{
		OrganizationID: scope[0], SpecialStockType: st, VendorID: vendorID, CustomerID: customerID,
		ReferenceNo: strings.TrimSpace(req.ReferenceNo), WarehouseID: whID, ItemID: itemID,
		Quantity: qtyNum, CreatedBy: user,
	}, inventorydb.InsertOutboxParams{
		AggregateType: "SpecialStock", EventType: "inventory.special_stock.created",
		Payload: payload, OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, specialStockDTO{
		ID: created.ID.String(), SpecialStockType: st, VendorID: uuidPtrStr(vendorID),
		CustomerID: uuidPtrStr(customerID), ReferenceNo: strings.TrimSpace(req.ReferenceNo),
		WarehouseID: whID.String(), ItemID: itemID.String(),
		Quantity: platform.FormatNumeric(qtyNum, 4), Status: created.Status, RowVersion: created.RowVersion,
	})
}

func (s *Server) getSpecialStock(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "inventory:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.repo.GetSpecialStockBalance(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("special stock tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, toSpecialDTO(row))
}

func (s *Server) issueSpecialStock(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "inventory:write")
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
		Qty string `json:"qty"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, httpx.BadRequest(err.Error()))
		return
	}
	qtyNum, err := platform.ParseNumeric(req.Qty)
	if err != nil || platform.NumericToRat(qtyNum).Sign() <= 0 {
		httpx.WriteError(w, r, httpx.BadRequest("qty harus > 0"))
		return
	}
	updated, err := s.repo.IssueSpecialStockBalanceAndEmit(r.Context(), scope, id, rv, qtyNum, user, inventorydb.InsertOutboxParams{
		AggregateType: "SpecialStock", EventType: "inventory.special_stock.issued",
		Payload: json.RawMessage(`{}`), OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "special stock atau rowVersion tidak cocok"))
			return
		}
		if errors.Is(err, repository.ErrSpecialStockInsufficient) {
			httpx.WriteError(w, r, httpx.Unprocessable("INSUFFICIENT_SPECIAL_STOCK", err.Error()))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"id": id.String(), "quantity": platform.FormatNumeric(updated.Quantity, 4),
		"status": updated.Status, "rowVersion": updated.RowVersion,
	})
}

func (s *Server) listQMCertificates(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "inventory:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var statusPtr *string
	if st := strings.TrimSpace(r.URL.Query().Get("status")); st != "" {
		statusPtr = &st
	}
	var itemPtr *uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("itemId")); raw != "" {
		id, err := httpx.ParseUUIDParam("itemId", raw)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		itemPtr = &id
	}
	rows, total, err := s.repo.ListQMCertificatesWithCount(r.Context(), scope, inventorydb.ListQMCertificatesParams{
		Limit: limit, Offset: offset, Status: statusPtr, ItemID: itemPtr,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]qmCertificateDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, toCertDTO(inventorydb.GetQMCertificateRow(row)))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out, Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createQMCertificate(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "inventory:write")
	if !ok {
		return
	}
	var req struct {
		CertificateNo   string  `json:"certificateNo"`
		CertificateType string  `json:"certificateType"`
		InspectionLotID *string `json:"inspectionLotId"`
		ItemID          string  `json:"itemId"`
		BatchID         *string `json:"batchId"`
		VendorID        *string `json:"vendorId"`
		IssuedDate      string  `json:"issuedDate"`
		ValidUntil      string  `json:"validUntil"`
		Notes           *string `json:"notes"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	certNo := strings.TrimSpace(req.CertificateNo)
	if certNo == "" {
		httpx.WriteError(w, r, httpx.BadRequest("certificateNo wajib diisi"))
		return
	}
	certType := strings.TrimSpace(req.CertificateType)
	if certType == "" {
		certType = "CoA"
	}
	if certType != "CoA" && certType != "CoC" {
		httpx.WriteError(w, r, httpx.BadRequest("certificateType harus CoA atau CoC"))
		return
	}
	itemID, err := httpx.ParseUUIDParam("itemId", req.ItemID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var lotID, batchID, vendorID *uuid.UUID
	for _, pair := range []struct {
		name string
		raw  *string
		dst  **uuid.UUID
	}{
		{"inspectionLotId", req.InspectionLotID, &lotID},
		{"batchId", req.BatchID, &batchID},
		{"vendorId", req.VendorID, &vendorID},
	} {
		if pair.raw != nil && strings.TrimSpace(*pair.raw) != "" {
			id, e := httpx.ParseUUIDParam(pair.name, *pair.raw)
			if e != nil {
				httpx.WriteError(w, r, e)
				return
			}
			*pair.dst = &id
		}
	}
	issued, err := platform.ParseOptionalDate(&req.IssuedDate)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("issuedDate harus YYYY-MM-DD"))
		return
	}
	validUntil, err := platform.ParseOptionalDate(&req.ValidUntil)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("validUntil harus YYYY-MM-DD"))
		return
	}
	if issued.Valid && validUntil.Valid && validUntil.Time.Before(issued.Time) {
		httpx.WriteError(w, r, httpx.BadRequest("validUntil harus >= issuedDate"))
		return
	}
	payload, _ := json.Marshal(map[string]any{"certificateNo": certNo, "certificateType": certType, "itemId": itemID.String()})
	created, err := s.repo.CreateQMCertificateAndEmit(r.Context(), scope, inventorydb.CreateQMCertificateParams{
		OrganizationID: scope[0], CertificateNo: certNo, CertificateType: certType,
		InspectionLotID: lotID, ItemID: itemID, BatchID: batchID, VendorID: vendorID,
		IssuedDate: issued, ValidUntil: validUntil, Notes: req.Notes, CreatedBy: user,
	}, inventorydb.InsertOutboxParams{
		AggregateType: "QMCertificate", EventType: "inventory.qm.certificate.created",
		Payload: payload, OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "certificate number sudah ada"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, qmCertificateDTO{
		ID: created.ID.String(), CertificateNo: certNo, CertificateType: certType,
		InspectionLotID: uuidPtrStr(lotID), ItemID: itemID.String(), BatchID: uuidPtrStr(batchID),
		VendorID: uuidPtrStr(vendorID), IssuedDate: datePtr(issued), ValidUntil: datePtr(validUntil),
		Status: created.Status, Notes: req.Notes, RowVersion: created.RowVersion,
	})
}

func (s *Server) getQMCertificate(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "inventory:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.repo.GetQMCertificate(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("QM certificate tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, toCertDTO(row))
}

func (s *Server) issueQMCertificate(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "inventory:write")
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
	updated, err := s.repo.IssueQMCertificateAndEmit(r.Context(), scope, id, rv, user, inventorydb.InsertOutboxParams{
		AggregateType: "QMCertificate", EventType: "inventory.qm.certificate.issued",
		Payload: json.RawMessage(`{}`), OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "certificate atau rowVersion tidak cocok / sudah diterbitkan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"id": id.String(), "status": updated.Status,
		"issuedDate": datePtr(updated.IssuedDate), "rowVersion": updated.RowVersion,
	})
}

func (s *Server) listCAPANotifications(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "inventory:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var statusPtr, sevPtr *string
	if st := strings.TrimSpace(r.URL.Query().Get("status")); st != "" {
		if !validCapaStatus(st) {
			httpx.WriteError(w, r, httpx.BadRequest("status tidak valid"))
			return
		}
		statusPtr = &st
	}
	if sv := strings.TrimSpace(r.URL.Query().Get("severity")); sv != "" {
		if !validCapaSeverity(sv) {
			httpx.WriteError(w, r, httpx.BadRequest("severity tidak valid"))
			return
		}
		sevPtr = &sv
	}
	rows, total, err := s.repo.ListCAPANotificationsWithCount(r.Context(), scope, inventorydb.ListCAPANotificationsParams{
		Limit: limit, Offset: offset, Status: statusPtr, Severity: sevPtr,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]capaDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, toCAPADTO(inventorydb.GetCAPANotificationRow(row)))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out, Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createCAPANotification(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "inventory:write")
	if !ok {
		return
	}
	var req struct {
		CapaNo             string  `json:"capaNo"`
		Source             string  `json:"source"`
		SourceRef          string  `json:"sourceRef"`
		ItemID             *string `json:"itemId"`
		Severity           string  `json:"severity"`
		ProblemDescription string  `json:"problemDescription"`
		OwnerID            *string `json:"ownerId"`
		DueDate            string  `json:"dueDate"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	capaNo := strings.TrimSpace(req.CapaNo)
	if capaNo == "" {
		httpx.WriteError(w, r, httpx.BadRequest("capaNo wajib diisi"))
		return
	}
	source := strings.TrimSpace(req.Source)
	if source == "" {
		source = "InspectionLot"
	}
	if !validCapaSource(source) {
		httpx.WriteError(w, r, httpx.BadRequest("source tidak valid"))
		return
	}
	severity := strings.TrimSpace(req.Severity)
	if severity == "" {
		severity = "Medium"
	}
	if !validCapaSeverity(severity) {
		httpx.WriteError(w, r, httpx.BadRequest("severity tidak valid"))
		return
	}
	prob := strings.TrimSpace(req.ProblemDescription)
	if prob == "" {
		httpx.WriteError(w, r, httpx.BadRequest("problemDescription wajib diisi"))
		return
	}
	var itemID, ownerID *uuid.UUID
	for _, pair := range []struct {
		name string
		raw  *string
		dst  **uuid.UUID
	}{
		{"itemId", req.ItemID, &itemID},
		{"ownerId", req.OwnerID, &ownerID},
	} {
		if pair.raw != nil && strings.TrimSpace(*pair.raw) != "" {
			id, e := httpx.ParseUUIDParam(pair.name, *pair.raw)
			if e != nil {
				httpx.WriteError(w, r, e)
				return
			}
			*pair.dst = &id
		}
	}
	dueDate, err := platform.ParseOptionalDate(&req.DueDate)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("dueDate harus YYYY-MM-DD"))
		return
	}
	payload, _ := json.Marshal(map[string]any{
		"capaNo": capaNo, "source": source, "severity": severity, "problemDescription": prob,
	})
	created, err := s.repo.CreateCAPANotificationAndEmit(r.Context(), scope, inventorydb.CreateCAPANotificationParams{
		OrganizationID: scope[0], CapaNo: capaNo, Source: source, SourceRef: strings.TrimSpace(req.SourceRef),
		ItemID: itemID, Severity: severity, ProblemDescription: prob, OwnerID: ownerID,
		DueDate: dueDate, CreatedBy: user,
	}, inventorydb.InsertOutboxParams{
		AggregateType: "CAPANotification", EventType: "inventory.qm.capa.created",
		Payload: payload, OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "capaNo sudah ada"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, capaDTO{
		ID: created.ID.String(), CapaNo: capaNo, Source: source, SourceRef: strings.TrimSpace(req.SourceRef),
		ItemID: uuidPtrStr(itemID), Severity: severity, Status: created.Status, DStep: created.DStep,
		ProblemDescription: prob, OwnerID: uuidPtrStr(ownerID), DueDate: datePtr(dueDate),
		RowVersion: created.RowVersion,
	})
}

func (s *Server) getCAPANotification(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "inventory:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.repo.GetCAPANotification(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("CAPA notification tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, toCAPADTO(row))
}

func (s *Server) updateCAPANotification(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "inventory:write")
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
		Status           string  `json:"status"`
		DStep            int32   `json:"dStep"`
		RootCause        *string `json:"rootCause"`
		CorrectiveAction *string `json:"correctiveAction"`
		PreventiveAction *string `json:"preventiveAction"`
		OwnerID          *string `json:"ownerId"`
		DueDate          string  `json:"dueDate"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, httpx.BadRequest(err.Error()))
		return
	}
	status := strings.TrimSpace(req.Status)
	if !validCapaStatus(status) {
		httpx.WriteError(w, r, httpx.BadRequest("status harus Open, InProgress, atau Closed"))
		return
	}
	if req.DStep < 1 || req.DStep > 8 {
		httpx.WriteError(w, r, httpx.BadRequest("dStep harus 1-8"))
		return
	}
	var ownerID *uuid.UUID
	if req.OwnerID != nil && strings.TrimSpace(*req.OwnerID) != "" {
		oid, e := httpx.ParseUUIDParam("ownerId", *req.OwnerID)
		if e != nil {
			httpx.WriteError(w, r, e)
			return
		}
		ownerID = &oid
	}
	dueDate, err := platform.ParseOptionalDate(&req.DueDate)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("dueDate harus YYYY-MM-DD"))
		return
	}
	updated, err := s.repo.UpdateCAPANotificationAndEmit(r.Context(), scope, inventorydb.UpdateCAPANotificationParams{
		Status: status, DStep: req.DStep, RootCause: req.RootCause, CorrectiveAction: req.CorrectiveAction,
		PreventiveAction: req.PreventiveAction, OwnerID: ownerID, DueDate: dueDate,
		ID: id, RowVersion: rv,
	}, user, inventorydb.InsertOutboxParams{
		AggregateType: "CAPANotification", EventType: "inventory.qm.capa.updated",
		Payload: json.RawMessage(`{}`), OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "CAPA notification atau rowVersion tidak cocok"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"id": id.String(), "status": updated.Status, "dStep": updated.DStep, "rowVersion": updated.RowVersion,
	})
}

func (s *Server) getInspectionPlanSkipLot(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "inventory:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.repo.GetInspectionPlanSkipLot(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("inspection plan tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"id": row.ID.String(), "code": row.Code,
		"skipLotEnabled": row.SkipLotEnabled, "skipInterval": row.SkipInterval,
		"consecutivePassed": row.ConsecutivePassed,
		"shouldSkip":        repository.ShouldSkipLot(row.SkipLotEnabled, row.SkipInterval, row.ConsecutivePassed),
		"rowVersion":        row.RowVersion,
	})
}

func (s *Server) updateInspectionPlanSkipLot(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "inventory:write")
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
		SkipLotEnabled bool  `json:"skipLotEnabled"`
		SkipInterval   int32 `json:"skipInterval"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, httpx.BadRequest(err.Error()))
		return
	}
	if req.SkipInterval < 0 {
		httpx.WriteError(w, r, httpx.BadRequest("skipInterval harus >= 0"))
		return
	}
	updated, err := s.repo.UpdateInspectionPlanSkipLotSettingsAndEmit(r.Context(), scope, id, rv, req.SkipLotEnabled, req.SkipInterval, user, inventorydb.InsertOutboxParams{
		AggregateType: "InspectionPlan", EventType: "inventory.qm.skip_lot.updated",
		Payload: json.RawMessage(`{}`), OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "inspection plan atau rowVersion tidak cocok"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"id": id.String(), "skipLotEnabled": updated.SkipLotEnabled,
		"skipInterval": updated.SkipInterval, "consecutivePassed": updated.ConsecutivePassed,
		"shouldSkip": repository.ShouldSkipLot(updated.SkipLotEnabled, updated.SkipInterval, updated.ConsecutivePassed),
		"rowVersion": updated.RowVersion,
	})
}

func (s *Server) recordInspectionLotSkipResult(w http.ResponseWriter, r *http.Request) {
	scope, _, ok := httpx.RequireWrite(w, r, "inventory:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		Passed bool `json:"passed"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, httpx.BadRequest(err.Error()))
		return
	}
	passed, err := s.repo.RecordInspectionPlanSkipLotResult(r.Context(), scope, id, req.Passed)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("inspection plan tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"id": id.String(), "consecutivePassed": passed})
}
