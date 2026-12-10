package httpapi

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (s *Server) listPaymentRuns(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "ap:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListPaymentRuns(r.Context(), scope, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: rows,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) getPaymentRun(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "ap:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	res, err := s.repo.GetPaymentRun(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, res.RowVersion, res)
}

func (s *Server) createPaymentRun(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "ap:write")
	if !ok {
		return
	}
	var req struct {
		RunNo         string `json:"runNo"`
		RunDate       string `json:"runDate"`
		DueDateCutoff string `json:"dueDateCutoff"`
		BankAccountID string `json:"bankAccountId"`
		CurrencyCode  string `json:"currencyCode"`
	}
	key, hash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	now := time.Now().UTC()
	runNo := strings.TrimSpace(req.RunNo)
	if runNo == "" {
		runNo = fmt.Sprintf("F110-%s-%04d", now.Format("20060102"), now.Unix()%10000)
	}
	runDateStr := strings.TrimSpace(req.RunDate)
	if runDateStr == "" {
		runDateStr = now.Format("2006-01-02")
	}
	runDate, err := platform.ParseDate(runDateStr)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("runDate harus YYYY-MM-DD"))
		return
	}
	cutoffStr := strings.TrimSpace(req.DueDateCutoff)
	if cutoffStr == "" {
		cutoffStr = now.AddDate(0, 0, 7).Format("2006-01-02")
	}
	dueCutoff, err := platform.ParseDate(cutoffStr)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("dueDateCutoff harus YYYY-MM-DD"))
		return
	}
	var bankID *uuid.UUID
	if v := strings.TrimSpace(req.BankAccountID); v != "" {
		parsed, err := httpx.ParseUUIDParam("bankAccountId", v)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		bankID = &parsed
	}
	curr := strings.ToUpper(strings.TrimSpace(req.CurrencyCode))
	if curr == "" {
		curr = "IDR"
	}

	res, err := s.repo.CreatePaymentRunProposal(r.Context(), scope, scope[0], user, runNo, runDate, dueCutoff, bankID, curr)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, hash, http.StatusCreated, res.RowVersion, res)
}

func (s *Server) togglePaymentRunItem(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "ap:write")
	if !ok {
		return
	}
	runID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	itemID, err := httpx.ParseUUIDParam("itemId", r.PathValue("itemId"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		Selected bool `json:"selected"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	res, err := s.repo.TogglePaymentRunItem(r.Context(), scope, runID, itemID, req.Selected, user)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, res.RowVersion, res)
}

func (s *Server) approvePaymentRun(w http.ResponseWriter, r *http.Request) {
	if err := requireAPApprove(r); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	scope, user, ok := httpx.RequireWrite(w, r, "ap:write")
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
	cur, err := s.repo.GetPaymentRun(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if cur.CreatedBy != "" && cur.CreatedBy == user.String() && !httpx.HasRole(r.Context(), "SYSTEM_ADMIN") {
		httpx.WriteError(w, r, &httpx.APIError{
			Status:  http.StatusForbidden,
			Code:    "SOD_VIOLATION",
			Message: "pembuat payment run tidak boleh menyetujui proposal sendiri",
		})
		return
	}
	res, err := s.repo.ApprovePaymentRun(r.Context(), scope, id, ver, user)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, res.RowVersion, res)
}

func (s *Server) executePaymentRun(w http.ResponseWriter, r *http.Request) {
	if err := requireAPApprove(r); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	scope, user, ok := httpx.RequireWrite(w, r, "ap:write")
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
	res, err := s.repo.ExecutePaymentRun(r.Context(), scope, id, ver, user, httpx.CorrelationUUID(r))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, res.RowVersion, res)
}

func (s *Server) exportPaymentRunBankCSV(w http.ResponseWriter, r *http.Request) {
	if !httpx.HasPermission(r.Context(), "ap:read") && !httpx.HasPermission(r.Context(), "ap.read") {
		httpx.WriteError(w, r, httpx.Forbidden("izin ap:read dibutuhkan"))
		return
	}
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	res, err := s.repo.GetPaymentRun(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	filename := strings.ReplaceAll(res.RunNo, `"`, "")
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="bifast-%s.csv"`, filename))
	w.WriteHeader(http.StatusOK)

	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"RunNo", "VendorID", "InvoiceNo", "Currency", "Amount", "DueDate", "RunDate"})
	for _, it := range res.Items {
		if !it.Selected {
			continue
		}
		_ = cw.Write([]string{res.RunNo, it.VendorID, it.InvoiceNo, res.CurrencyCode, it.PayAmount, it.DueDate, res.RunDate})
	}
	cw.Flush()
}
