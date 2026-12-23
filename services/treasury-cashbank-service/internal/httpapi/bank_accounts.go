package httpapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/treasury-cashbank-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/treasury-cashbank-service/internal/treasurydb"
)

type createBankAccountReq struct {
	OrganizationID uuid.UUID `json:"organizationId"`
	Code           string    `json:"code"`
	BankName       string    `json:"bankName"`
	AccountNo      string    `json:"accountNo"`
	CurrencyCode   string    `json:"currencyCode"`
	GlAccountID    uuid.UUID `json:"glAccountId"`
}

func (s *Server) createBankAccount(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "treasury:write")
	if !ok {
		return
	}
	var req createBankAccountReq
	key, hash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	org, err := pickOrg(req.OrganizationID, scope)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if strings.TrimSpace(req.Code) == "" || strings.TrimSpace(req.BankName) == "" ||
		strings.TrimSpace(req.AccountNo) == "" || req.GlAccountID == uuid.Nil {
		httpx.WriteError(w, r, httpx.BadRequest("code, bankName, accountNo, glAccountId wajib diisi"))
		return
	}
	ccy := strings.ToUpper(httpx.DefaultString(req.CurrencyCode, "IDR"))
	if len(ccy) != 3 {
		httpx.WriteError(w, r, httpx.BadRequest("currencyCode harus 3 karakter ISO-4217"))
		return
	}
	code := strings.TrimSpace(req.Code)
	bankName := strings.TrimSpace(req.BankName)
	accountNo := strings.TrimSpace(req.AccountNo)
	after := bankAccountChangeSnapshot(code, bankName, accountNo, ccy, req.GlAccountID)
	payload := marshalChangeEvent(map[string]any{
		"code": code, "bankName": bankName, "accountNo": accountNo,
		"currencyCode": ccy, "glAccountId": req.GlAccountID,
	}, "I", nil, after)
	res, err := s.repo.CreateBankAccountAndEmit(r.Context(), scope, treasurydb.CreateBankAccountParams{
		OrganizationID: org,
		Code:           code,
		BankName:       bankName,
		AccountNo:      accountNo,
		CurrencyCode:   ccy,
		GlAccountID:    req.GlAccountID,
		CreatedBy:      actor,
	}, treasurydb.InsertOutboxParams{
		AggregateType:  "BankAccount",
		EventType:      "treasury.bank_account.upserted",
		Payload:        payload,
		OrganizationID: org,
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "kode rekening bank sudah dipakai"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, hash, http.StatusCreated, res.RowVersion, map[string]any{
		"id":         res.ID,
		"code":       strings.TrimSpace(req.Code),
		"rowVersion": res.RowVersion,
	})
}

func (s *Server) listBankAccounts(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "treasury:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var ccy *string
	if v := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("currencyCode"))); v != "" {
		ccy = &v
	}
	rows, total, err := s.repo.ListBanksWithCount(r.Context(), scope, treasurydb.ListBankAccountsParams{
		Limit:        limit,
		Offset:       offset,
		CurrencyCode: ccy,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, b := range rows {
		out = append(out, map[string]any{
			"id":             b.ID,
			"organizationId": b.OrganizationID,
			"code":           b.Code,
			"bankName":       b.BankName,
			"accountNo":      b.AccountNo,
			"currencyCode":   b.CurrencyCode,
			"glAccountId":    b.GlAccountID,
			"rowVersion":     b.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) getBankAccount(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "treasury:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	b, err := s.repo.GetBankAccount(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("rekening bank tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, b.RowVersion, map[string]any{
		"id":             b.ID,
		"organizationId": b.OrganizationID,
		"code":           b.Code,
		"bankName":       b.BankName,
		"accountNo":      b.AccountNo,
		"currencyCode":   b.CurrencyCode,
		"glAccountId":    b.GlAccountID,
		"rowVersion":     b.RowVersion,
	})
}

func (s *Server) reconcileBankAccount(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "treasury:write")
	if !ok {
		return
	}
	bankID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	matches, err := s.repo.ReconcileBankAccountAndEmit(r.Context(), scope, bankID, actor, httpx.CorrelationUUID(r))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("rekening bank tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if matches == nil {
		matches = []repository.ReconcileMatch{}
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"bankAccountId": bankID,
		"matchedCount":  len(matches),
		"matches":       matches,
	})
}
