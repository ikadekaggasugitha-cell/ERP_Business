package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/sales-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/sales-service/internal/salesdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (h *Handler) handleListConditionContracts(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "sales:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var status *string
	if v := strings.TrimSpace(r.URL.Query().Get("status")); v != "" && v != "ALL" {
		status = &v
	}
	var customerID *uuid.UUID
	if v := strings.TrimSpace(r.URL.Query().Get("customerId")); v != "" {
		id, err := httpx.ParseUUIDParam("customerId", v)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		customerID = &id
	}
	items, total, err := h.store.ListConditionContractsWithCount(r.Context(), scope, status, customerID, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: items,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (h *Handler) handleGetConditionContract(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "sales:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	dto, err := h.store.GetConditionContract(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, dto.RowVersion, dto)
}

func (h *Handler) handleCreateConditionContract(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "sales:write")
	if !ok {
		return
	}
	var req struct {
		ContractNo      string  `json:"contractNo"`
		Name            string  `json:"name"`
		CustomerID      string  `json:"customerId"`
		ConditionType   string  `json:"conditionType"`
		ItemID          *string `json:"itemId"`
		RatePct         string  `json:"ratePct"`
		ValidFrom       string  `json:"validFrom"`
		ValidTo         string  `json:"validTo"`
		SettlementBasis string  `json:"settlementBasis"`
		CurrencyCode    string  `json:"currencyCode"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, h.idem, scope, &req)
	if done {
		return
	}
	defer release()

	contractNo := strings.TrimSpace(req.ContractNo)
	name := strings.TrimSpace(req.Name)
	if contractNo == "" || name == "" {
		httpx.WriteError(w, r, httpx.BadRequest("contractNo dan name wajib diisi"))
		return
	}
	customerID, err := httpx.ParseUUIDParam("customerId", req.CustomerID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	condType := strings.TrimSpace(req.ConditionType)
	if condType != "Rebate" && condType != "Royalty" {
		httpx.WriteError(w, r, httpx.BadRequest("conditionType harus Rebate atau Royalty"))
		return
	}
	var itemID *uuid.UUID
	if req.ItemID != nil && strings.TrimSpace(*req.ItemID) != "" {
		id, e := httpx.ParseUUIDParam("itemId", *req.ItemID)
		if e != nil {
			httpx.WriteError(w, r, e)
			return
		}
		itemID = &id
	}
	rateNum, err := platform.ParseNumeric(req.RatePct)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("ratePct tidak valid"))
		return
	}
	if rateNum.Valid == false || platform.NumericToRat(rateNum).Sign() < 0 {
		httpx.WriteError(w, r, httpx.BadRequest("ratePct harus >= 0"))
		return
	}
	validFrom, err := platform.ParseDate(req.ValidFrom)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("validFrom harus YYYY-MM-DD"))
		return
	}
	var validTo pgtype.Date
	if strings.TrimSpace(req.ValidTo) != "" {
		vt, e := platform.ParseDate(req.ValidTo)
		if e != nil {
			httpx.WriteError(w, r, httpx.BadRequest("validTo harus YYYY-MM-DD"))
			return
		}
		if vt.Time.Before(validFrom.Time) {
			httpx.WriteError(w, r, httpx.BadRequest("validTo harus >= validFrom"))
			return
		}
		validTo = vt
	}
	basis := strings.TrimSpace(req.SettlementBasis)
	if basis == "" {
		basis = "NetSales"
	}
	switch basis {
	case "NetSales", "GrossSales", "Quantity":
	default:
		httpx.WriteError(w, r, httpx.BadRequest("settlementBasis tidak valid"))
		return
	}
	curr := strings.ToUpper(strings.TrimSpace(req.CurrencyCode))
	if curr == "" {
		curr = "IDR"
	}
	if len(curr) != 3 {
		httpx.WriteError(w, r, httpx.BadRequest("currencyCode harus 3 huruf"))
		return
	}
	ev := salesdb.InsertOutboxParams{
		AggregateType: "ConditionContract", EventType: "sales.condition_contract.created",
		Payload:        mustJSON(map[string]any{"contractNo": contractNo, "conditionType": condType}),
		OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	}
	dto, err := h.store.CreateConditionContractAndEmit(r.Context(), scope, salesdb.CreateConditionContractParams{
		OrganizationID: scope[0], ContractNo: contractNo, Name: name, CustomerID: customerID,
		ConditionType: condType, ItemID: itemID, RatePct: rateNum, ValidFrom: validFrom,
		ValidTo: validTo, SettlementBasis: basis, CurrencyCode: curr, CreatedBy: actor,
	}, ev)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "contractNo sudah terdaftar"))
		return
	}
	httpx.SaveIDResponse(w, h.idem, scope, idemKey, reqHash, http.StatusCreated, dto.RowVersion, dto)
}

func (h *Handler) handleSettleConditionContract(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "sales:write")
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
		BaseAmount string `json:"baseAmount"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, httpx.BadRequest(err.Error()))
		return
	}
	baseNum, err := platform.ParseNumeric(req.BaseAmount)
	if err != nil || platform.NumericToRat(baseNum).Sign() < 0 {
		httpx.WriteError(w, r, httpx.BadRequest("baseAmount harus >= 0"))
		return
	}
	dto, err := h.store.SettleConditionContractAndEmit(r.Context(), scope, id, rv, baseNum, actor, salesdb.InsertOutboxParams{
		AggregateType: "ConditionContract", EventType: "sales.condition_contract.settled",
		Payload: mustJSON(map[string]any{"id": id.String()}), OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		if errors.Is(err, repository.ErrConditionContractNotActive) {
			httpx.WriteError(w, r, httpx.Conflict("CONDITION_CONTRACT_NOT_ACTIVE", err.Error()))
			return
		}
		var ae *httpx.APIError
		if errors.As(err, &ae) {
			httpx.WriteError(w, r, ae)
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, dto.RowVersion, dto)
}

func (h *Handler) handleUpdateSalesOrderDropShip(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "sales:write")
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
		OrderType        string  `json:"orderType"`
		ShipToCustomerID *string `json:"shipToCustomerId"`
		VendorID         *string `json:"vendorId"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, httpx.BadRequest(err.Error()))
		return
	}
	orderType := strings.TrimSpace(req.OrderType)
	if orderType != "DropShip" && orderType != "ThirdParty" {
		httpx.WriteError(w, r, httpx.BadRequest("orderType harus DropShip atau ThirdParty"))
		return
	}
	res, err := h.store.UpdateSalesOrderDropShipAndEmit(r.Context(), scope, id, rv, orderType,
		parseOptUUID(req.ShipToCustomerID), parseOptUUID(req.VendorID), actor,
		salesdb.InsertOutboxParams{
			AggregateType: "SalesOrder", EventType: "sales.order.drop_ship_updated",
			Payload:        mustJSON(map[string]any{"id": id.String(), "orderType": orderType}),
			OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
		})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, res.RowVersion, res)
}

func (h *Handler) handleListBillingPlans(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "sales:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var status *string
	if v := strings.TrimSpace(r.URL.Query().Get("status")); v != "" && v != "ALL" {
		status = &v
	}
	items, total, err := h.store.ListBillingPlansWithCount(r.Context(), scope, status, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: items,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (h *Handler) handleGetBillingPlan(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "sales:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	dto, err := h.store.GetBillingPlan(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, dto.RowVersion, dto)
}

func (h *Handler) handleCreateBillingPlan(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "sales:write")
	if !ok {
		return
	}
	var req struct {
		PlanNo           string `json:"planNo"`
		SalesOrderID     string `json:"salesOrderId"`
		CustomerID       string `json:"customerId"`
		TotalAmount      string `json:"totalAmount"`
		InstallmentCount *int32 `json:"installmentCount"`
		Frequency        string `json:"frequency"`
		StartDate        string `json:"startDate"`
		CurrencyCode     string `json:"currencyCode"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, h.idem, scope, &req)
	if done {
		return
	}
	defer release()

	planNo := strings.TrimSpace(req.PlanNo)
	if planNo == "" {
		httpx.WriteError(w, r, httpx.BadRequest("planNo wajib diisi"))
		return
	}
	soID, err := httpx.ParseUUIDParam("salesOrderId", req.SalesOrderID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	customerID, err := httpx.ParseUUIDParam("customerId", req.CustomerID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	totalNum, err := platform.ParseNumeric(req.TotalAmount)
	if err != nil || platform.NumericToRat(totalNum).Sign() < 0 {
		httpx.WriteError(w, r, httpx.BadRequest("totalAmount harus >= 0"))
		return
	}
	count := int32(1)
	if req.InstallmentCount != nil {
		count = *req.InstallmentCount
	}
	if count < 1 || count > 60 {
		httpx.WriteError(w, r, httpx.BadRequest("installmentCount harus 1-60"))
		return
	}
	freq := strings.TrimSpace(req.Frequency)
	if freq == "" {
		freq = "Monthly"
	}
	startDate, err := platform.ParseDate(req.StartDate)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("startDate harus YYYY-MM-DD"))
		return
	}
	schedule, err := repository.BuildBillingSchedule(totalNum, count, startDate, freq)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("frequency atau tanggal billing plan tidak valid"))
		return
	}
	endDate, _ := platform.ParseDate(schedule[len(schedule)-1].DueDate)
	curr := strings.ToUpper(strings.TrimSpace(req.CurrencyCode))
	if curr == "" {
		curr = "IDR"
	}
	if len(curr) != 3 {
		httpx.WriteError(w, r, httpx.BadRequest("currencyCode harus 3 huruf"))
		return
	}
	dto, err := h.store.CreateBillingPlanAndEmit(r.Context(), scope, salesdb.CreateBillingPlanParams{
		OrganizationID: scope[0], PlanNo: planNo, SalesOrderID: soID, CustomerID: customerID,
		TotalAmount: totalNum, InstallmentCount: count, Frequency: freq, StartDate: startDate,
		EndDate: endDate, CurrencyCode: curr, CreatedBy: actor,
	}, salesdb.InsertOutboxParams{
		AggregateType: "BillingPlan", EventType: "sales.billing_plan.created",
		Payload:        mustJSON(map[string]any{"planNo": planNo, "salesOrderId": soID.String(), "installmentCount": count}),
		OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "planNo sudah terdaftar"))
		return
	}
	httpx.SaveIDResponse(w, h.idem, scope, idemKey, reqHash, http.StatusCreated, dto.RowVersion, dto)
}

func (h *Handler) handleCancelBillingPlan(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "sales:write")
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
	dto, err := h.store.CancelBillingPlanAndEmit(r.Context(), scope, id, rv, actor, salesdb.InsertOutboxParams{
		AggregateType: "BillingPlan", EventType: "sales.billing_plan.cancelled",
		Payload: mustJSON(map[string]any{"id": id.String()}), OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, dto.RowVersion, dto)
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

func parseOptUUID(raw *string) *uuid.UUID {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil
	}
	id, err := uuid.Parse(strings.TrimSpace(*raw))
	if err != nil {
		return nil
	}
	return &id
}
