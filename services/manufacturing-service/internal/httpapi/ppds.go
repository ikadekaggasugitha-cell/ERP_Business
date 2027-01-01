package httpapi

import (
	"encoding/json"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/manufacturing-service/internal/manufacturingdb"
	"github.com/sinergiinvestasiproperti/erp/services/manufacturing-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func mfgJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

// ---- MTO work orders --------------------------------------------------------

type mtoCreateReq struct {
	WoNo             string `json:"woNo"`
	ProductItemID    string `json:"productItemId"`
	BomID            string `json:"bomId"`
	PlannedQty       string `json:"plannedQty"`
	SalesOrderRef    string `json:"salesOrderRef,omitempty"`
	SalesOrderID     string `json:"salesOrderId,omitempty"`
	SalesOrderLineID string `json:"salesOrderLineId,omitempty"`
	PeggedCustomerID string `json:"peggedCustomerId,omitempty"`
	Backflush        bool   `json:"backflush,omitempty"`
}

func (s *Server) createMTOWorkOrder(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "manufacturing:write")
	if !ok {
		return
	}
	var req mtoCreateReq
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
	var soID, soLineID, custID *uuid.UUID
	if v := strings.TrimSpace(req.SalesOrderID); v != "" {
		id, err := httpx.ParseUUIDParam("salesOrderId", v)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		soID = &id
	}
	if v := strings.TrimSpace(req.SalesOrderLineID); v != "" {
		id, err := httpx.ParseUUIDParam("salesOrderLineId", v)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		soLineID = &id
	}
	if v := strings.TrimSpace(req.PeggedCustomerID); v != "" {
		id, err := httpx.ParseUUIDParam("peggedCustomerId", v)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		custID = &id
	}
	var soRef *string
	if v := strings.TrimSpace(req.SalesOrderRef); v != "" {
		soRef = &v
	}
	bom, err := s.repo.GetBOM(r.Context(), scope, bomID)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "bill of material tidak ditemukan"))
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
	created, err := s.repo.CreateMTOWorkOrderAndEmit(r.Context(), scope, manufacturingdb.CreateMTOWorkOrderParams{
		OrganizationID: scope[0], WoNo: strings.TrimSpace(req.WoNo), ProductItemID: prodID,
		BomID: bomID, PlannedQty: qtyNum, SalesOrderRef: soRef, SalesOrderID: soID,
		SalesOrderLineID: soLineID, PeggedCustomerID: custID, Backflush: req.Backflush,
		CorrelationID: httpx.CorrelationUUID(r), CreatedBy: user,
	}, manufacturingdb.InsertOutboxParams{
		AggregateType: "WorkOrder", EventType: "manufacturing.work_order.mto_created",
		Payload: mfgJSON(map[string]any{
			"woNo": strings.TrimSpace(req.WoNo), "productItemId": prodID.String(), "bomId": bomID.String(),
			"plannedQty": platform.FormatNumeric(qtyNum, 4), "orderType": "MTO",
		}),
		OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "nomor work order sudah dipakai"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, map[string]any{
		"id": created.ID.String(), "woNo": strings.TrimSpace(req.WoNo), "orderType": "MTO",
		"status": created.Status, "rowVersion": created.RowVersion,
	})
}

func (s *Server) getMTOWorkOrder(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "manufacturing:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	wo, err := s.repo.GetMTO(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "work order tidak ditemukan"))
		return
	}
	out := map[string]any{
		"id": wo.ID.String(), "woNo": wo.WoNo, "productItemId": wo.ProductItemID.String(),
		"bomId": wo.BomID.String(), "plannedQty": platform.FormatNumeric(wo.PlannedQty, 4),
		"producedQty": platform.FormatNumeric(wo.ProducedQty, 4), "status": wo.Status,
		"orderType": wo.OrderType, "backflush": wo.Backflush, "rowVersion": wo.RowVersion,
	}
	if wo.SalesOrderRef != nil {
		out["salesOrderRef"] = *wo.SalesOrderRef
	}
	if wo.SalesOrderID != nil {
		out["salesOrderId"] = wo.SalesOrderID.String()
	}
	if wo.SalesOrderLineID != nil {
		out["salesOrderLineId"] = wo.SalesOrderLineID.String()
	}
	if wo.PeggedCustomerID != nil {
		out["peggedCustomerId"] = wo.PeggedCustomerID.String()
	}
	if wo.ScheduledStart.Valid {
		out["scheduledStart"] = wo.ScheduledStart.Time.UTC().Format(time.RFC3339)
	}
	if wo.ScheduledEnd.Valid {
		out["scheduledEnd"] = wo.ScheduledEnd.Time.UTC().Format(time.RFC3339)
	}
	httpx.WriteIDResponse(w, http.StatusOK, wo.RowVersion, out)
}

func (s *Server) scheduleWorkOrder(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "manufacturing:write")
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
		ScheduledStart string `json:"scheduledStart"`
		ScheduledEnd   string `json:"scheduledEnd"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, httpx.BadRequest(err.Error()))
		return
	}
	start, err := time.Parse(time.RFC3339, strings.TrimSpace(req.ScheduledStart))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("scheduledStart harus RFC3339"))
		return
	}
	end, err := time.Parse(time.RFC3339, strings.TrimSpace(req.ScheduledEnd))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("scheduledEnd harus RFC3339"))
		return
	}
	if !end.After(start) {
		httpx.WriteError(w, r, httpx.BadRequest("scheduledEnd harus setelah scheduledStart"))
		return
	}
	row, err := s.repo.ScheduleWorkOrderAndEmit(r.Context(), scope, manufacturingdb.ScheduleWorkOrderParams{
		ScheduledStart: pgtype.Timestamptz{Time: start, Valid: true}, ScheduledEnd: pgtype.Timestamptz{Time: end, Valid: true}, UpdatedBy: &user,
		ID: id, RowVersion: rv,
	}, manufacturingdb.InsertOutboxParams{
		AggregateType: "WorkOrder", EventType: "manufacturing.work_order.scheduled",
		Payload: mfgJSON(map[string]any{
			"id": id.String(), "scheduledStart": start.UTC().Format(time.RFC3339),
			"scheduledEnd": end.UTC().Format(time.RFC3339),
		}),
		OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, row.RowVersion, map[string]any{
		"id": row.ID.String(), "scheduledStart": row.ScheduledStart.Time.UTC().Format(time.RFC3339),
		"scheduledEnd": row.ScheduledEnd.Time.UTC().Format(time.RFC3339), "rowVersion": row.RowVersion,
	})
}

// ---- BOM co-products --------------------------------------------------------

func (s *Server) createCoProduct(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "manufacturing:write")
	if !ok {
		return
	}
	bomID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		ItemID        string `json:"itemId"`
		CoProductType string `json:"coProductType"`
		Quantity      string `json:"quantity"`
		Uom           string `json:"uom"`
		CostSharePct  string `json:"costSharePct"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	if _, err := s.repo.GetBOM(r.Context(), scope, bomID); err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "bill of material tidak ditemukan"))
		return
	}
	itemID, err := httpx.ParseUUIDParam("itemId", req.ItemID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	typ := strings.TrimSpace(req.CoProductType)
	if typ == "" {
		typ = "CoProduct"
	}
	if typ != "CoProduct" && typ != "ByProduct" {
		httpx.WriteError(w, r, httpx.BadRequest("coProductType harus CoProduct atau ByProduct"))
		return
	}
	qtyNum, err := platform.ParseNumeric(req.Quantity)
	if err != nil || platform.NumericToRat(qtyNum).Sign() <= 0 {
		httpx.WriteError(w, r, httpx.BadRequest("quantity harus > 0"))
		return
	}
	uom := strings.ToUpper(strings.TrimSpace(req.Uom))
	if uom == "" {
		uom = "PCS"
	}
	shareRaw := strings.TrimSpace(req.CostSharePct)
	if shareRaw == "" {
		shareRaw = "0"
	}
	shareNum, err := platform.ParseNumeric(shareRaw)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("costSharePct tidak valid"))
		return
	}
	if share := platform.NumericToRat(shareNum); share == nil || share.Sign() < 0 || share.Cmp(big.NewRat(100, 1)) > 0 {
		httpx.WriteError(w, r, httpx.BadRequest("costSharePct harus 0..100"))
		return
	}
	created, err := s.repo.CreateCoProductAndEmit(r.Context(), scope, manufacturingdb.CreateBomCoProductParams{
		OrganizationID: scope[0], BomID: bomID, ItemID: itemID, CoProductType: typ,
		Quantity: qtyNum, Uom: uom, CostSharePct: shareNum, CreatedBy: user,
	}, manufacturingdb.InsertOutboxParams{
		AggregateType: "BomCoProduct", EventType: "manufacturing.bom_co_product.created",
		Payload: mfgJSON(map[string]any{
			"bomId": bomID.String(), "itemId": itemID.String(), "coProductType": typ,
			"quantity": platform.FormatNumeric(qtyNum, 4), "costSharePct": platform.FormatNumeric(shareNum, 4),
		}),
		OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, map[string]any{
		"id": created.ID.String(), "bomId": bomID.String(), "itemId": itemID.String(),
		"coProductType": typ, "quantity": platform.FormatNumeric(qtyNum, 4), "uom": uom,
		"costSharePct": platform.FormatNumeric(shareNum, 4), "rowVersion": created.RowVersion,
	})
}

func (s *Server) listCoProducts(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "manufacturing:read")
	if !ok {
		return
	}
	bomID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rows, err := s.repo.ListCoProducts(r.Context(), scope, bomID)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, map[string]any{
			"id": row.ID.String(), "bomId": row.BomID.String(), "itemId": row.ItemID.String(),
			"coProductType": row.CoProductType, "quantity": platform.FormatNumeric(row.Quantity, 4),
			"uom": row.Uom, "costSharePct": platform.FormatNumeric(row.CostSharePct, 4),
			"rowVersion": row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{Data: out, Page: httpx.NewPageMeta(1, max(len(out), 1), len(out))})
}

// ---- Repetitive manufacturing ----------------------------------------------

func (s *Server) createRepetitiveOrder(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "manufacturing:write")
	if !ok {
		return
	}
	var req struct {
		RepNo         string  `json:"repNo"`
		ProductItemID string  `json:"productItemId"`
		BomID         string  `json:"bomId"`
		WorkCenterID  string  `json:"workCenterId"`
		PlannedQty    string  `json:"plannedQty"`
		Backflush     *bool   `json:"backflush"`
		StartDate     string  `json:"startDate"`
		EndDate       *string `json:"endDate,omitempty"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	if strings.TrimSpace(req.RepNo) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("repNo wajib diisi"))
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
	wcID, err := httpx.ParseUUIDParam("workCenterId", req.WorkCenterID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	qtyNum, err := platform.ParseNumeric(req.PlannedQty)
	if err != nil || platform.NumericToRat(qtyNum).Sign() <= 0 {
		httpx.WriteError(w, r, httpx.BadRequest("plannedQty harus > 0"))
		return
	}
	start, err := platform.ParseDate(req.StartDate)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("startDate harus YYYY-MM-DD"))
		return
	}
	end, err := platform.ParseOptionalDate(req.EndDate)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("endDate harus YYYY-MM-DD"))
		return
	}
	if end.Valid && end.Time.Before(start.Time) {
		httpx.WriteError(w, r, httpx.BadRequest("endDate tidak boleh sebelum startDate"))
		return
	}
	backflush := true
	if req.Backflush != nil {
		backflush = *req.Backflush
	}
	created, err := s.repo.CreateRepetitiveOrderAndEmit(r.Context(), scope, manufacturingdb.CreateRepetitiveOrderParams{
		OrganizationID: scope[0], RepNo: strings.TrimSpace(req.RepNo), ProductItemID: prodID,
		BomID: bomID, WorkCenterID: wcID, PlannedQty: qtyNum, Backflush: backflush,
		StartDate: start, EndDate: end, CorrelationID: httpx.CorrelationUUID(r), CreatedBy: user,
	}, manufacturingdb.InsertOutboxParams{
		AggregateType: "RepetitiveOrder", EventType: "manufacturing.repetitive_order.created",
		Payload: mfgJSON(map[string]any{
			"repNo": strings.TrimSpace(req.RepNo), "productItemId": prodID.String(),
			"bomId": bomID.String(), "workCenterId": wcID.String(),
			"plannedQty": platform.FormatNumeric(qtyNum, 4), "backflush": backflush,
		}),
		OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "nomor repetitive order sudah dipakai"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, map[string]any{
		"id": created.ID.String(), "repNo": strings.TrimSpace(req.RepNo), "status": created.Status,
		"backflush": backflush, "rowVersion": created.RowVersion,
	})
}

func (s *Server) listRepetitiveOrders(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "manufacturing:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var status *string
	if st := strings.TrimSpace(r.URL.Query().Get("status")); st != "" && st != "ALL" {
		status = &st
	}
	rows, total, err := s.repo.ListRepetitiveOrdersWithCount(r.Context(), scope, manufacturingdb.ListRepetitiveOrdersParams{
		Limit: limit, Offset: offset, Status: status,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, repetitiveOrderMap(row))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{Data: out, Page: httpx.NewPageMeta(int(page), int(size), int(total))})
}

func repetitiveOrderMap(row manufacturingdb.ListRepetitiveOrdersRow) map[string]any {
	out := map[string]any{
		"id": row.ID.String(), "repNo": row.RepNo, "productItemId": row.ProductItemID.String(),
		"bomId": row.BomID.String(), "workCenterId": row.WorkCenterID.String(),
		"plannedQty":  platform.FormatNumeric(row.PlannedQty, 4),
		"producedQty": platform.FormatNumeric(row.ProducedQty, 4), "backflush": row.Backflush,
		"startDate": platform.FormatDate(row.StartDate), "status": row.Status, "rowVersion": row.RowVersion,
	}
	if row.EndDate.Valid {
		out["endDate"] = platform.FormatDate(row.EndDate)
	}
	return out
}

func (s *Server) getRepetitiveOrder(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "manufacturing:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.repo.GetRepetitiveOrder(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "repetitive order tidak ditemukan"))
		return
	}
	out := map[string]any{
		"id": row.ID.String(), "repNo": row.RepNo, "productItemId": row.ProductItemID.String(),
		"bomId": row.BomID.String(), "workCenterId": row.WorkCenterID.String(),
		"plannedQty":  platform.FormatNumeric(row.PlannedQty, 4),
		"producedQty": platform.FormatNumeric(row.ProducedQty, 4), "backflush": row.Backflush,
		"startDate": platform.FormatDate(row.StartDate), "status": row.Status, "rowVersion": row.RowVersion,
	}
	if row.EndDate.Valid {
		out["endDate"] = platform.FormatDate(row.EndDate)
	}
	httpx.WriteIDResponse(w, http.StatusOK, row.RowVersion, out)
}

func (s *Server) backflushRepetitiveOrder(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "manufacturing:write")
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
	row, err := s.repo.BackflushRepetitiveOrderAndEmit(r.Context(), scope, manufacturingdb.BackflushRepetitiveOrderParams{
		Qty: qtyNum, UpdatedBy: &user, ID: id, RowVersion: rv,
	}, manufacturingdb.InsertOutboxParams{
		AggregateType: "RepetitiveOrder", EventType: "manufacturing.repetitive_order.backflushed",
		Payload: mfgJSON(map[string]any{
			"id": id.String(), "qty": platform.FormatNumeric(qtyNum, 4),
		}),
		OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, row.RowVersion, map[string]any{
		"id": row.ID.String(), "producedQty": platform.FormatNumeric(row.ProducedQty, 4),
		"status": row.Status, "rowVersion": row.RowVersion,
	})
}

// ---- Finite capacity scheduling --------------------------------------------

func (s *Server) planCapacitySchedule(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "manufacturing:write")
	if !ok {
		return
	}
	var req struct {
		WorkCenterID  string `json:"workCenterId"`
		WorkOrderID   string `json:"workOrderId,omitempty"`
		OperationName string `json:"operationName"`
		StepNo        int32  `json:"stepNo"`
		EarliestStart string `json:"earliestStart"`
		RequiredHours string `json:"requiredHours"`
		Sequence      int32  `json:"sequence"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	wcID, err := httpx.ParseUUIDParam("workCenterId", req.WorkCenterID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if strings.TrimSpace(req.OperationName) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("operationName wajib diisi"))
		return
	}
	var woID *uuid.UUID
	if v := strings.TrimSpace(req.WorkOrderID); v != "" {
		id, err := httpx.ParseUUIDParam("workOrderId", v)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		woID = &id
	}
	earliest, err := time.Parse(time.RFC3339, strings.TrimSpace(req.EarliestStart))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("earliestStart harus RFC3339"))
		return
	}
	reqNum, err := platform.ParseNumeric(req.RequiredHours)
	if err != nil || platform.NumericToRat(reqNum).Sign() <= 0 {
		httpx.WriteError(w, r, httpx.BadRequest("requiredHours harus > 0"))
		return
	}
	stepNo := req.StepNo
	if stepNo <= 0 {
		stepNo = 1
	}
	created, start, end, err := s.repo.ScheduleCapacityAndEmit(r.Context(), scope, repository.CapacityPlanInput{
		OrganizationID: scope[0], WorkCenterID: wcID, WorkOrderID: woID,
		OperationName: strings.TrimSpace(req.OperationName), StepNo: stepNo,
		EarliestStart: earliest, RequiredHours: platform.NumericToRat(reqNum),
		Sequence: req.Sequence, CreatedBy: user,
	}, manufacturingdb.InsertOutboxParams{
		AggregateType: "CapacitySchedule", EventType: "manufacturing.capacity_schedule.created",
		OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, map[string]any{
		"id": created.ID.String(), "workCenterId": wcID.String(),
		"operationName": strings.TrimSpace(req.OperationName), "stepNo": stepNo,
		"startTime": start.UTC().Format(time.RFC3339), "endTime": end.UTC().Format(time.RFC3339),
		"requiredHours": platform.FormatNumeric(reqNum, 4), "rowVersion": created.RowVersion,
	})
}

func (s *Server) listCapacitySchedules(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "manufacturing:read")
	if !ok {
		return
	}
	wcID, err := httpx.ParseUUIDParam("workCenterId", r.URL.Query().Get("workCenterId"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListCapacitySchedulesWithCount(r.Context(), scope, manufacturingdb.ListCapacitySchedulesParams{
		WorkCenterID: wcID, Limit: limit, Offset: offset,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		m := map[string]any{
			"id": row.ID.String(), "workCenterId": row.WorkCenterID.String(),
			"operationName": row.OperationName, "stepNo": row.StepNo,
			"startTime":     row.StartTime.Time.UTC().Format(time.RFC3339),
			"endTime":       row.EndTime.Time.UTC().Format(time.RFC3339),
			"requiredHours": platform.FormatNumeric(row.RequiredHours, 4),
			"sequence":      row.Sequence, "rowVersion": row.RowVersion,
		}
		if row.WorkOrderID != nil {
			m["workOrderId"] = row.WorkOrderID.String()
		}
		out = append(out, m)
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{Data: out, Page: httpx.NewPageMeta(int(page), int(size), int(total))})
}
