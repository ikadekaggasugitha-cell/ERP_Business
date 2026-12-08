package httpapi

import (
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/hr-service/internal/hrdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func validExpenseCategory(c string) bool {
	switch c {
	case "Travel", "Meals", "Lodging", "Transport", "Other":
		return true
	}
	return false
}

func (h *Handler) handleListExpenseClaims(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "hr:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var statusPtr *string
	if v := strings.TrimSpace(r.URL.Query().Get("status")); v != "" && v != "ALL" {
		statusPtr = &v
	}
	var empPtr *uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("employeeId")); raw != "" {
		parsed, err := httpx.ParseUUIDParam("employeeId", raw)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		empPtr = &parsed
	}
	items, total, err := h.store.ListExpenseClaims(r.Context(), scope, hrdb.ListExpenseClaimsParams{
		Limit:      limit,
		Offset:     offset,
		Status:     statusPtr,
		EmployeeID: empPtr,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: items,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (h *Handler) handleCreateExpenseClaim(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "hr:write")
	if !ok {
		return
	}
	var req struct {
		ClaimNo      string  `json:"claimNo"`
		EmployeeID   string  `json:"employeeId"`
		ClaimDate    string  `json:"claimDate"`
		Category     string  `json:"category"`
		Description  string  `json:"description"`
		Amount       string  `json:"amount"`
		CurrencyCode string  `json:"currencyCode"`
		ReceiptRef   *string `json:"receiptRef"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, h.idem, scope, &req)
	if done {
		return
	}
	defer release()

	if strings.TrimSpace(req.ClaimNo) == "" || strings.TrimSpace(req.EmployeeID) == "" || strings.TrimSpace(req.Description) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("claimNo, employeeId, dan description wajib diisi"))
		return
	}
	empID, err := httpx.ParseUUIDParam("employeeId", req.EmployeeID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	cat := strings.TrimSpace(req.Category)
	if !validExpenseCategory(cat) {
		httpx.WriteError(w, r, httpx.BadRequest("category harus Travel, Meals, Lodging, Transport, atau Other"))
		return
	}
	claimDate := pgtype.Date{Time: time.Now().UTC(), Valid: true}
	if strings.TrimSpace(req.ClaimDate) != "" {
		parsed, err := platform.ParseDate(req.ClaimDate)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("claimDate harus YYYY-MM-DD"))
			return
		}
		claimDate = parsed
	}
	amtNum, err := platform.ParseNumeric(req.Amount)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("amount tidak valid"))
		return
	}
	if rAmt := platform.NumericToRat(amtNum); rAmt == nil || rAmt.Sign() <= 0 {
		httpx.WriteError(w, r, httpx.BadRequest("amount harus > 0"))
		return
	}
	curr := strings.ToUpper(strings.TrimSpace(req.CurrencyCode))
	if curr == "" {
		curr = "IDR"
	}
	if len(curr) != 3 {
		httpx.WriteError(w, r, httpx.BadRequest("currencyCode harus ISO 3 huruf"))
		return
	}
	var receiptRef *string
	if req.ReceiptRef != nil && strings.TrimSpace(*req.ReceiptRef) != "" {
		v := strings.TrimSpace(*req.ReceiptRef)
		receiptRef = &v
	}
	dto, err := h.store.CreateExpenseClaim(r.Context(), scope, hrdb.CreateExpenseClaimParams{
		OrganizationID: scope[0],
		ClaimNo:        strings.TrimSpace(req.ClaimNo),
		EmployeeID:     empID,
		ClaimDate:      claimDate,
		Category:       cat,
		Description:    strings.TrimSpace(req.Description),
		Amount:         amtNum,
		CurrencyCode:   curr,
		ReceiptRef:     receiptRef,
		CreatedBy:      actor,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, h.idem, scope, idemKey, reqHash, http.StatusCreated, dto.RowVersion, dto)
}

func (h *Handler) handleApproveExpenseClaim(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "hr:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	dto, err := h.store.ApproveExpenseClaim(r.Context(), scope, id, actor)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, dto.RowVersion, dto)
}

func (h *Handler) handleRejectExpenseClaim(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "hr:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	dto, err := h.store.RejectExpenseClaim(r.Context(), scope, id, actor)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, dto.RowVersion, dto)
}

func (h *Handler) handleReimburseExpenseClaim(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "hr:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	dto, err := h.store.ReimburseExpenseClaim(r.Context(), scope, id, actor, uuid.New())
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, dto.RowVersion, dto)
}
