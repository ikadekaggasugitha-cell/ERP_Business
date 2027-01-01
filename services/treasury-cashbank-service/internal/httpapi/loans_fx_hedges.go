package httpapi

import (
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
	"github.com/sinergiinvestasiproperti/erp/services/treasury-cashbank-service/internal/treasurydb"
)

type loanContractDTO struct {
	ID               uuid.UUID `json:"id"`
	OrganizationID   uuid.UUID `json:"organizationId"`
	LoanNo           string    `json:"loanNo"`
	LenderName       string    `json:"lenderName"`
	PrincipalAmount  string    `json:"principalAmount"`
	CurrencyCode     string    `json:"currencyCode"`
	InterestRate     string    `json:"interestRate"`
	TermMonths       int32     `json:"termMonths"`
	StartDate        string    `json:"startDate"`
	MaturityDate     string    `json:"maturityDate"`
	PaymentFrequency string    `json:"paymentFrequency"`
	Status           string    `json:"status"`
	Notes            *string   `json:"notes,omitempty"`
	RowVersion       int32     `json:"rowVersion"`
}

type loanContractReq struct {
	LoanNo           string  `json:"loanNo"`
	LenderName       string  `json:"lenderName"`
	PrincipalAmount  string  `json:"principalAmount"`
	CurrencyCode     string  `json:"currencyCode"`
	InterestRate     string  `json:"interestRate"`
	TermMonths       int32   `json:"termMonths"`
	StartDate        string  `json:"startDate"`
	MaturityDate     string  `json:"maturityDate"`
	PaymentFrequency string  `json:"paymentFrequency"`
	Status           string  `json:"status"`
	Notes            *string `json:"notes"`
}

type parsedLoanContract struct {
	principal        pgtype.Numeric
	currency         string
	interestRate     pgtype.Numeric
	termMonths       int32
	startDate        pgtype.Date
	maturityDate     pgtype.Date
	paymentFrequency string
	status           string
	lenderName       string
}

func validateLoanContractReq(req loanContractReq, requireNo bool) (parsedLoanContract, string, error) {
	var p parsedLoanContract
	loanNo := strings.TrimSpace(req.LoanNo)
	if requireNo && (loanNo == "" || len(loanNo) > 50) {
		return p, "", httpx.BadRequest("loanNo wajib diisi (maks 50 karakter)")
	}
	lender := strings.TrimSpace(req.LenderName)
	if lender == "" {
		return p, "", httpx.BadRequest("lenderName wajib diisi")
	}
	principal, err := platform.ParseNumeric(req.PrincipalAmount)
	if err != nil || platform.NumericToRat(principal).Sign() <= 0 {
		return p, "", httpx.BadRequest("principalAmount harus > 0")
	}
	currency, err := normalizeCurrency(req.CurrencyCode)
	if err != nil {
		return p, "", err
	}
	rateRaw := strings.TrimSpace(req.InterestRate)
	if rateRaw == "" {
		rateRaw = "0"
	}
	rate, err := platform.ParseNumeric(rateRaw)
	if err != nil || platform.NumericToRat(rate).Sign() < 0 {
		return p, "", httpx.BadRequest("interestRate harus >= 0")
	}
	if req.TermMonths <= 0 {
		return p, "", httpx.BadRequest("termMonths harus > 0")
	}
	start, err := platform.ParseDate(strings.TrimSpace(req.StartDate))
	if err != nil {
		return p, "", httpx.BadRequest("startDate harus YYYY-MM-DD")
	}
	maturity, err := platform.ParseDate(strings.TrimSpace(req.MaturityDate))
	if err != nil {
		return p, "", httpx.BadRequest("maturityDate harus YYYY-MM-DD")
	}
	if maturity.Time.Before(start.Time) {
		return p, "", httpx.BadRequest("maturityDate tidak boleh sebelum startDate")
	}
	freq := strings.TrimSpace(req.PaymentFrequency)
	if freq == "" {
		freq = "Monthly"
	}
	if freq != "Monthly" && freq != "Quarterly" && freq != "Bullet" {
		return p, "", httpx.BadRequest("paymentFrequency harus Monthly, Quarterly, atau Bullet")
	}
	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = "Active"
	}
	if status != "Active" && status != "Closed" && status != "Draft" {
		return p, "", httpx.BadRequest("status harus Active, Closed, atau Draft")
	}
	return parsedLoanContract{
		principal: principal, currency: currency, interestRate: rate,
		termMonths: req.TermMonths, startDate: start, maturityDate: maturity,
		paymentFrequency: freq, status: status, lenderName: lender,
	}, loanNo, nil
}

func (s *Server) createLoanContract(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "treasury:write")
	if !ok {
		return
	}
	var req loanContractReq
	key, hash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	p, loanNo, err := validateLoanContractReq(req, true)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.repo.CreateLoanContractAndEmit(r.Context(), scope, treasurydb.CreateLoanContractParams{
		OrganizationID: scope[0], LoanNo: loanNo, LenderName: p.lenderName,
		PrincipalAmount: p.principal, CurrencyCode: p.currency, InterestRate: p.interestRate,
		TermMonths: p.termMonths, StartDate: p.startDate, MaturityDate: p.maturityDate,
		PaymentFrequency: p.paymentFrequency, Status: p.status, Notes: req.Notes, CreatedBy: actor,
	}, treasurydb.InsertOutboxParams{
		AggregateType: "LoanContract",
		EventType:     "treasury.loan_contract.created",
		Payload: treasuryMustJSON(map[string]any{
			"loanNo": loanNo, "lenderName": p.lenderName,
			"principalAmount": platform.FormatNumeric(p.principal, 4),
			"currencyCode":    p.currency, "interestRate": platform.FormatNumeric(p.interestRate, 4),
			"termMonths": p.termMonths, "startDate": platform.FormatDate(p.startDate),
			"maturityDate": platform.FormatDate(p.maturityDate), "status": p.status,
		}),
		OrganizationID: scope[0],
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "nomor kontrak pinjaman sudah dipakai"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, hash, http.StatusCreated, row.RowVersion, loanContractDTO{
		ID: row.ID, OrganizationID: scope[0], LoanNo: row.LoanNo, LenderName: row.LenderName,
		PrincipalAmount: platform.FormatNumeric(row.PrincipalAmount, 4), CurrencyCode: row.CurrencyCode,
		InterestRate: platform.FormatNumeric(row.InterestRate, 4), TermMonths: row.TermMonths,
		StartDate: platform.FormatDate(row.StartDate), MaturityDate: platform.FormatDate(row.MaturityDate),
		PaymentFrequency: row.PaymentFrequency, Status: row.Status, Notes: row.Notes, RowVersion: row.RowVersion,
	})
}

func (s *Server) listLoanContracts(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "treasury:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var status *string
	if v := strings.TrimSpace(r.URL.Query().Get("status")); v != "" && v != "ALL" {
		status = &v
	}
	rows, total, err := s.repo.ListLoanContractsWithCount(r.Context(), scope, treasurydb.ListLoanContractsParams{
		Limit: limit, Offset: offset, Status: status,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]loanContractDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, loanContractDTO{
			ID: row.ID, OrganizationID: row.OrganizationID, LoanNo: row.LoanNo, LenderName: row.LenderName,
			PrincipalAmount: platform.FormatNumeric(row.PrincipalAmount, 4), CurrencyCode: row.CurrencyCode,
			InterestRate: platform.FormatNumeric(row.InterestRate, 4), TermMonths: row.TermMonths,
			StartDate: platform.FormatDate(row.StartDate), MaturityDate: platform.FormatDate(row.MaturityDate),
			PaymentFrequency: row.PaymentFrequency, Status: row.Status, Notes: row.Notes, RowVersion: row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) getLoanContract(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "treasury:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.repo.GetLoanContract(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "kontrak pinjaman tidak ditemukan"))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, row.RowVersion, loanContractDTO{
		ID: row.ID, OrganizationID: row.OrganizationID, LoanNo: row.LoanNo, LenderName: row.LenderName,
		PrincipalAmount: platform.FormatNumeric(row.PrincipalAmount, 4), CurrencyCode: row.CurrencyCode,
		InterestRate: platform.FormatNumeric(row.InterestRate, 4), TermMonths: row.TermMonths,
		StartDate: platform.FormatDate(row.StartDate), MaturityDate: platform.FormatDate(row.MaturityDate),
		PaymentFrequency: row.PaymentFrequency, Status: row.Status, Notes: row.Notes, RowVersion: row.RowVersion,
	})
}

func (s *Server) updateLoanContract(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "treasury:write")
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
	var req loanContractReq
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	p, _, err := validateLoanContractReq(req, false)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	newVer, err := s.repo.UpdateLoanContractAndEmit(r.Context(), scope, treasurydb.UpdateLoanContractParams{
		LenderName: p.lenderName, PrincipalAmount: p.principal, CurrencyCode: p.currency,
		InterestRate: p.interestRate, TermMonths: p.termMonths, StartDate: p.startDate,
		MaturityDate: p.maturityDate, PaymentFrequency: p.paymentFrequency, Status: p.status,
		Notes: req.Notes, UpdatedBy: &actor, ID: id, RowVersion: ver,
	}, treasurydb.InsertOutboxParams{
		AggregateType: "LoanContract",
		EventType:     "treasury.loan_contract.updated",
		Payload: treasuryMustJSON(map[string]any{
			"id": id.String(), "lenderName": p.lenderName,
			"principalAmount": platform.FormatNumeric(p.principal, 4),
			"status":          p.status,
		}),
		OrganizationID: scope[0],
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, newVer, map[string]any{
		"id": id.String(), "lenderName": p.lenderName,
		"principalAmount": platform.FormatNumeric(p.principal, 4),
		"status":          p.status, "rowVersion": newVer,
	})
}

func (s *Server) deleteLoanContract(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "treasury:write")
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
	n, err := s.repo.SoftDeleteLoanContractAndEmit(r.Context(), scope, treasurydb.SoftDeleteLoanContractParams{
		ID: id, RowVersion: ver, UpdatedBy: &actor,
	}, treasurydb.InsertOutboxParams{
		AggregateType: "LoanContract", EventType: "treasury.loan_contract.deleted",
		Payload:        treasuryMustJSON(map[string]any{"id": id.String()}),
		OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "kontrak pinjaman tidak ditemukan atau rowVersion tidak cocok"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type fxHedgeContractDTO struct {
	ID             uuid.UUID `json:"id"`
	OrganizationID uuid.UUID `json:"organizationId"`
	HedgeNo        string    `json:"hedgeNo"`
	HedgeType      string    `json:"hedgeType"`
	CurrencyPair   string    `json:"currencyPair"`
	NotionalAmount string    `json:"notionalAmount"`
	ContractedRate string    `json:"contractedRate"`
	SettlementDate string    `json:"settlementDate"`
	Counterparty   string    `json:"counterparty"`
	Status         string    `json:"status"`
	Notes          *string   `json:"notes,omitempty"`
	RowVersion     int32     `json:"rowVersion"`
}

type fxHedgeContractReq struct {
	HedgeNo        string  `json:"hedgeNo"`
	HedgeType      string  `json:"hedgeType"`
	CurrencyPair   string  `json:"currencyPair"`
	NotionalAmount string  `json:"notionalAmount"`
	ContractedRate string  `json:"contractedRate"`
	SettlementDate string  `json:"settlementDate"`
	Counterparty   string  `json:"counterparty"`
	Status         string  `json:"status"`
	Notes          *string `json:"notes"`
}

type parsedFxHedge struct {
	hedgeType      string
	currencyPair   string
	notional       pgtype.Numeric
	rate           pgtype.Numeric
	settlementDate pgtype.Date
	counterparty   string
	status         string
}

func validateFxHedgeReq(req fxHedgeContractReq, requireNo bool) (parsedFxHedge, string, error) {
	var p parsedFxHedge
	hedgeNo := strings.TrimSpace(req.HedgeNo)
	if requireNo && (hedgeNo == "" || len(hedgeNo) > 50) {
		return p, "", httpx.BadRequest("hedgeNo wajib diisi (maks 50 karakter)")
	}
	hedgeType := strings.TrimSpace(req.HedgeType)
	if hedgeType != "Forward" && hedgeType != "Swap" && hedgeType != "Option" {
		return p, "", httpx.BadRequest("hedgeType harus Forward, Swap, atau Option")
	}
	pair := strings.ToUpper(strings.TrimSpace(req.CurrencyPair))
	if pair == "" || len(pair) > 10 {
		return p, "", httpx.BadRequest("currencyPair wajib diisi (maks 10 karakter)")
	}
	notional, err := platform.ParseNumeric(req.NotionalAmount)
	if err != nil || platform.NumericToRat(notional).Sign() <= 0 {
		return p, "", httpx.BadRequest("notionalAmount harus > 0")
	}
	rate, err := platform.ParseNumeric(req.ContractedRate)
	if err != nil || platform.NumericToRat(rate).Sign() <= 0 {
		return p, "", httpx.BadRequest("contractedRate harus > 0")
	}
	settlement, err := platform.ParseDate(strings.TrimSpace(req.SettlementDate))
	if err != nil {
		return p, "", httpx.BadRequest("settlementDate harus YYYY-MM-DD")
	}
	counterparty := strings.TrimSpace(req.Counterparty)
	if counterparty == "" {
		return p, "", httpx.BadRequest("counterparty wajib diisi")
	}
	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = "Active"
	}
	if status != "Active" && status != "Settled" && status != "Cancelled" {
		return p, "", httpx.BadRequest("status harus Active, Settled, atau Cancelled")
	}
	return parsedFxHedge{
		hedgeType: hedgeType, currencyPair: pair, notional: notional, rate: rate,
		settlementDate: settlement, counterparty: counterparty, status: status,
	}, hedgeNo, nil
}

func (s *Server) createFxHedgeContract(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "treasury:write")
	if !ok {
		return
	}
	var req fxHedgeContractReq
	key, hash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	p, hedgeNo, err := validateFxHedgeReq(req, true)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.repo.CreateFxHedgeContractAndEmit(r.Context(), scope, treasurydb.CreateFxHedgeContractParams{
		OrganizationID: scope[0], HedgeNo: hedgeNo, HedgeType: p.hedgeType,
		CurrencyPair: p.currencyPair, NotionalAmount: p.notional, ContractedRate: p.rate,
		SettlementDate: p.settlementDate, Counterparty: p.counterparty,
		Status: p.status, Notes: req.Notes, CreatedBy: actor,
	}, treasurydb.InsertOutboxParams{
		AggregateType: "FxHedgeContract",
		EventType:     "treasury.fx_hedge_contract.created",
		Payload: treasuryMustJSON(map[string]any{
			"hedgeNo": hedgeNo, "hedgeType": p.hedgeType, "currencyPair": p.currencyPair,
			"notionalAmount": platform.FormatNumeric(p.notional, 4),
			"contractedRate": platform.FormatNumeric(p.rate, 6),
			"settlementDate": platform.FormatDate(p.settlementDate),
			"counterparty":   p.counterparty, "status": p.status,
		}),
		OrganizationID: scope[0],
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "nomor kontrak FX hedge sudah dipakai"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, hash, http.StatusCreated, row.RowVersion, fxHedgeContractDTO{
		ID: row.ID, OrganizationID: scope[0], HedgeNo: row.HedgeNo, HedgeType: row.HedgeType,
		CurrencyPair: row.CurrencyPair, NotionalAmount: platform.FormatNumeric(row.NotionalAmount, 4),
		ContractedRate: platform.FormatNumeric(row.ContractedRate, 6),
		SettlementDate: platform.FormatDate(row.SettlementDate), Counterparty: row.Counterparty,
		Status: row.Status, Notes: row.Notes, RowVersion: row.RowVersion,
	})
}

func (s *Server) listFxHedgeContracts(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "treasury:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var status *string
	if v := strings.TrimSpace(r.URL.Query().Get("status")); v != "" && v != "ALL" {
		status = &v
	}
	rows, total, err := s.repo.ListFxHedgeContractsWithCount(r.Context(), scope, treasurydb.ListFxHedgeContractsParams{
		Limit: limit, Offset: offset, Status: status,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]fxHedgeContractDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, fxHedgeContractDTO{
			ID: row.ID, OrganizationID: row.OrganizationID, HedgeNo: row.HedgeNo, HedgeType: row.HedgeType,
			CurrencyPair: row.CurrencyPair, NotionalAmount: platform.FormatNumeric(row.NotionalAmount, 4),
			ContractedRate: platform.FormatNumeric(row.ContractedRate, 6),
			SettlementDate: platform.FormatDate(row.SettlementDate), Counterparty: row.Counterparty,
			Status: row.Status, Notes: row.Notes, RowVersion: row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) getFxHedgeContract(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "treasury:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.repo.GetFxHedgeContract(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "kontrak FX hedge tidak ditemukan"))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, row.RowVersion, fxHedgeContractDTO{
		ID: row.ID, OrganizationID: row.OrganizationID, HedgeNo: row.HedgeNo, HedgeType: row.HedgeType,
		CurrencyPair: row.CurrencyPair, NotionalAmount: platform.FormatNumeric(row.NotionalAmount, 4),
		ContractedRate: platform.FormatNumeric(row.ContractedRate, 6),
		SettlementDate: platform.FormatDate(row.SettlementDate), Counterparty: row.Counterparty,
		Status: row.Status, Notes: row.Notes, RowVersion: row.RowVersion,
	})
}

func (s *Server) updateFxHedgeContract(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "treasury:write")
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
	var req fxHedgeContractReq
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	p, _, err := validateFxHedgeReq(req, false)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	newVer, err := s.repo.UpdateFxHedgeContractAndEmit(r.Context(), scope, treasurydb.UpdateFxHedgeContractParams{
		HedgeType: p.hedgeType, CurrencyPair: p.currencyPair, NotionalAmount: p.notional,
		ContractedRate: p.rate, SettlementDate: p.settlementDate, Counterparty: p.counterparty,
		Status: p.status, Notes: req.Notes, UpdatedBy: &actor, ID: id, RowVersion: ver,
	}, treasurydb.InsertOutboxParams{
		AggregateType: "FxHedgeContract",
		EventType:     "treasury.fx_hedge_contract.updated",
		Payload: treasuryMustJSON(map[string]any{
			"id": id.String(), "hedgeType": p.hedgeType, "currencyPair": p.currencyPair,
			"notionalAmount": platform.FormatNumeric(p.notional, 4),
			"contractedRate": platform.FormatNumeric(p.rate, 6), "status": p.status,
		}),
		OrganizationID: scope[0],
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, newVer, map[string]any{
		"id": id.String(), "hedgeType": p.hedgeType, "currencyPair": p.currencyPair,
		"notionalAmount": platform.FormatNumeric(p.notional, 4),
		"contractedRate": platform.FormatNumeric(p.rate, 6), "status": p.status, "rowVersion": newVer,
	})
}

func (s *Server) deleteFxHedgeContract(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "treasury:write")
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
	n, err := s.repo.SoftDeleteFxHedgeContractAndEmit(r.Context(), scope, treasurydb.SoftDeleteFxHedgeContractParams{
		ID: id, RowVersion: ver, UpdatedBy: &actor,
	}, treasurydb.InsertOutboxParams{
		AggregateType: "FxHedgeContract", EventType: "treasury.fx_hedge_contract.deleted",
		Payload:        treasuryMustJSON(map[string]any{"id": id.String()}),
		OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "kontrak FX hedge tidak ditemukan atau rowVersion tidak cocok"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
