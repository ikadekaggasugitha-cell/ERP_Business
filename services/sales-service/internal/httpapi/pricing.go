package httpapi

import (
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/sales-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (h *Handler) handleListPricingConditions(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "sales:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := h.store.ListPricingConditions(r.Context(), scope, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: rows,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (h *Handler) handleCreatePricingCondition(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "sales:write")
	if !ok {
		return
	}
	var req struct {
		Code          string `json:"code"`
		Name          string `json:"name"`
		ConditionType string `json:"conditionType"`
		CustomerID    string `json:"customerId"`
		ItemID        string `json:"itemId"`
		MinQty        string `json:"minQty"`
		Value         string `json:"value"`
		Priority      *int32 `json:"priority"`
		ValidFrom     string `json:"validFrom"`
		ValidTo       string `json:"validTo"`
		IsActive      *bool  `json:"isActive"`
	}
	key, hash, release, done := httpx.BeginIdempotent(w, r, h.idem, scope, &req)
	if done {
		return
	}
	defer release()

	code := strings.TrimSpace(req.Code)
	name := strings.TrimSpace(req.Name)
	ctype := strings.ToUpper(strings.TrimSpace(req.ConditionType))
	if code == "" || name == "" {
		httpx.WriteError(w, r, httpx.BadRequest("code dan name wajib diisi"))
		return
	}
	switch ctype {
	case "DISCOUNT_PCT", "DISCOUNT_AMT", "SURCHARGE_PCT", "TAX_PCT":
	default:
		httpx.WriteError(w, r, httpx.BadRequest("conditionType harus DISCOUNT_PCT, DISCOUNT_AMT, SURCHARGE_PCT, atau TAX_PCT"))
		return
	}
	var custID, itemID *uuid.UUID
	if v := strings.TrimSpace(req.CustomerID); v != "" {
		p, err := httpx.ParseUUIDParam("customerId", v)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		custID = &p
	}
	if v := strings.TrimSpace(req.ItemID); v != "" {
		p, err := httpx.ParseUUIDParam("itemId", v)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		itemID = &p
	}
	minQty, err := platform.ParseOptionalNumeric(httpx.DefaultString(req.MinQty, "0"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("minQty tidak valid"))
		return
	}
	if rMin := platform.NumericToRat(minQty); rMin != nil && rMin.Sign() < 0 {
		httpx.WriteError(w, r, httpx.BadRequest("minQty tidak boleh negatif"))
		return
	}
	valNum, err := platform.ParseOptionalNumeric(httpx.DefaultString(req.Value, "0"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("value tidak valid"))
		return
	}
	if rVal := platform.NumericToRat(valNum); rVal != nil && rVal.Sign() < 0 {
		httpx.WriteError(w, r, httpx.BadRequest("value tidak boleh negatif"))
		return
	}
	priority := int32(10)
	if req.Priority != nil {
		priority = *req.Priority
	}
	var vf, vt pgtype.Date
	if v := strings.TrimSpace(req.ValidFrom); v != "" {
		if vf, err = platform.ParseDate(v); err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("validFrom harus YYYY-MM-DD"))
			return
		}
	}
	if v := strings.TrimSpace(req.ValidTo); v != "" {
		if vt, err = platform.ParseDate(v); err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("validTo harus YYYY-MM-DD"))
			return
		}
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}

	created, err := h.store.CreatePricingCondition(r.Context(), scope, repository.CreatePricingConditionInput{
		OrganizationID: scope[0],
		Code:           code,
		Name:           name,
		ConditionType:  ctype,
		CustomerID:     custID,
		ItemID:         itemID,
		MinQty:         minQty,
		Value:          valNum,
		Priority:       priority,
		ValidFrom:      vf,
		ValidTo:        vt,
		IsActive:       active,
		CreatedBy:      user,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, h.idem, scope, key, hash, http.StatusCreated, created.RowVersion, created)
}

func (h *Handler) handleDeletePricingCondition(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "sales:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if err := h.store.DeletePricingCondition(r.Context(), scope, id, user); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handlePreviewSalesOrderPricing(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "sales:read")
	if !ok {
		return
	}
	var req struct {
		CustomerID string      `json:"customerId"`
		OrderDate  string      `json:"orderDate"`
		Lines      []soLineReq `json:"lines"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var custID uuid.UUID
	if strings.TrimSpace(req.CustomerID) != "" {
		parsed, err := httpx.ParseUUIDParam("customerId", req.CustomerID)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		custID = parsed
	}
	asOf := pgtype.Date{Time: time.Now().UTC(), Valid: true}
	if strings.TrimSpace(req.OrderDate) != "" {
		parsedDate, err := platform.ParseDate(req.OrderDate)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("orderDate harus YYYY-MM-DD"))
			return
		}
		asOf = parsedDate
	}
	lines := make([]repository.PricePreviewLineInput, 0, len(req.Lines))
	for _, l := range req.Lines {
		itemID, err := httpx.ParseUUIDParam("lines[].itemId", l.ItemID)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		qtyNum, err := platform.ParseNumeric(httpx.DefaultString(l.OrderQty, "0"))
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("orderQty tidak valid"))
			return
		}
		priceNum, err := platform.ParseNumeric(httpx.DefaultString(l.UnitPrice, "0"))
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("unitPrice tidak valid"))
			return
		}
		lines = append(lines, repository.PricePreviewLineInput{
			LineNo:    l.LineNo,
			ItemID:    itemID,
			OrderQty:  qtyNum,
			UnitPrice: priceNum,
		})
	}
	res, err := h.store.PreviewSalesOrderPricing(r.Context(), scope, custID, asOf, lines)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, res)
}
