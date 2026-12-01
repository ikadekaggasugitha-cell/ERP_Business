package httpapi

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/gl-service/internal/gldb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type recurringTemplateReq struct {
	Code                    string    `json:"code"`
	Name                    string    `json:"name"`
	Cadence                 string    `json:"cadence"` // Monthly | Quarterly
	FinancialOrganizationID string    `json:"financialOrganizationId"`
	LedgerID                string    `json:"ledgerId"`
	FiscalPeriodID          string    `json:"fiscalPeriodId"`
	PostingDate             string    `json:"postingDate,omitempty"`
	CurrencyCode            string    `json:"currencyCode,omitempty"`
	ExchangeRate            string    `json:"exchangeRate,omitempty"`
	GenerateDraft           bool      `json:"generateDraft,omitempty"`
	Lines                   []lineReq `json:"lines"`
}

type recurringTemplateDTO struct {
	ID                      string    `json:"id"`
	OrganizationID          string    `json:"organizationId"`
	Code                    string    `json:"code"`
	Name                    string    `json:"name"`
	Cadence                 string    `json:"cadence"`
	FinancialOrganizationID string    `json:"financialOrganizationId"`
	LedgerID                string    `json:"ledgerId"`
	FiscalPeriodID          string    `json:"fiscalPeriodId"`
	CurrencyCode            string    `json:"currencyCode"`
	ExchangeRate            string    `json:"exchangeRate"`
	TotalDebit              string    `json:"totalDebit"`
	TotalCredit             string    `json:"totalCredit"`
	Lines                   []lineReq `json:"lines"`
	CreatedAt               string    `json:"createdAt"`
	GeneratedEntry          *entryDTO `json:"generatedEntry,omitempty"`
}

func (s *Server) createRecurringTemplate(w http.ResponseWriter, r *http.Request) {
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	user, err := httpx.RequireUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if !httpx.HasPermission(r.Context(), "gl.create") && !httpx.HasPermission(r.Context(), "gl:write") {
		httpx.WriteError(w, r, httpx.Forbidden("izin gl.create dibutuhkan"))
		return
	}

	var req recurringTemplateReq
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	code := strings.TrimSpace(req.Code)
	name := strings.TrimSpace(req.Name)
	if code == "" || name == "" {
		httpx.WriteError(w, r, httpx.BadRequest("code dan name wajib diisi"))
		return
	}
	cadence := strings.TrimSpace(req.Cadence)
	switch cadence {
	case "Monthly", "Quarterly":
	default:
		httpx.WriteError(w, r, httpx.BadRequest("cadence harus Monthly atau Quarterly"))
		return
	}
	finOrg, e1 := uuid.Parse(req.FinancialOrganizationID)
	ledger, e2 := uuid.Parse(req.LedgerID)
	period, e3 := uuid.Parse(req.FiscalPeriodID)
	if e1 != nil || e2 != nil || e3 != nil {
		httpx.WriteError(w, r, httpx.BadRequest("financialOrganizationId/ledgerId/fiscalPeriodId harus UUID"))
		return
	}
	exRate, err := platform.ParseOptionalNumeric(httpx.DefaultString(req.ExchangeRate, "1"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("exchangeRate bukan angka desimal valid"))
		return
	}
	if rVal := platform.NumericToRat(exRate); rVal == nil || rVal.Sign() <= 0 {
		httpx.WriteError(w, r, httpx.BadRequest("exchangeRate harus > 0"))
		return
	}
	lines, err := buildLineParams(scope[0], user, exRate, req.Lines)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	totDr, totCr := sumLineParams(lines)
	ccy := strings.ToUpper(httpx.DefaultString(req.CurrencyCode, "IDR"))
	tpl := recurringTemplateDTO{
		ID:                      uuid.NewString(),
		OrganizationID:          scope[0].String(),
		Code:                    code,
		Name:                    name,
		Cadence:                 cadence,
		FinancialOrganizationID: finOrg.String(),
		LedgerID:                ledger.String(),
		FiscalPeriodID:          period.String(),
		CurrencyCode:            ccy,
		ExchangeRate:            formatExchangeRate(exRate),
		TotalDebit:              totDr,
		TotalCredit:             totCr,
		Lines:                   req.Lines,
		CreatedAt:               time.Now().UTC().Format(time.RFC3339),
	}

	if req.GenerateDraft {
		pd := pgtype.Date{Time: time.Now().UTC(), Valid: true}
		if strings.TrimSpace(req.PostingDate) != "" {
			if pd, err = platform.ParseDate(req.PostingDate); err != nil {
				httpx.WriteError(w, r, httpx.BadRequest("postingDate harus YYYY-MM-DD"))
				return
			}
		}
		jNo := fmt.Sprintf("REC-%s-%s", code, pd.Time.UTC().Format("200601"))
		srcRef := "RECURRING:" + code
		entry := gldb.CreateJournalEntryParams{
			OrganizationID:          scope[0],
			JournalNo:               jNo,
			FinancialOrganizationID: finOrg,
			LedgerID:                ledger,
			FiscalPeriodID:          period,
			PostingDate:             pd,
			JournalSource:           "Recurring",
			SourceDocumentRef:       &srcRef,
			CurrencyCode:            ccy,
			ExchangeRate:            exRate,
			CorrelationID:           httpx.CorrelationUUID(r),
			CreatedBy:               user,
		}
		created, err := s.repo.CreateEntryWithLines(r.Context(), scope, entry, lines)
		if err != nil {
			httpx.WriteError(w, r, httpx.MapDBError(err, "journalNo sudah ada di tahun fiskal ini"))
			return
		}
		tpl.GeneratedEntry = &entryDTO{
			ID:                      created.ID.String(),
			JournalNo:               entry.JournalNo,
			FinancialOrganizationID: entry.FinancialOrganizationID.String(),
			LedgerID:                entry.LedgerID.String(),
			FiscalPeriodID:          entry.FiscalPeriodID.String(),
			PostingDate:             platform.FormatDate(created.PostingDate),
			JournalSource:           entry.JournalSource,
			CurrencyCode:            entry.CurrencyCode,
			ExchangeRate:            formatExchangeRate(entry.ExchangeRate),
			TotalDebit:              totDr,
			TotalCredit:             totCr,
			SourceDocumentRef:       srcRef,
			Status:                  created.Status,
			RowVersion:              created.RowVersion,
		}
	}

	s.recMu.Lock()
	s.recurring[scope[0]] = append(s.recurring[scope[0]], tpl)
	s.recMu.Unlock()

	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, 1, tpl)
}

func (s *Server) listRecurringTemplates(w http.ResponseWriter, r *http.Request) {
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if !httpx.HasPermission(r.Context(), "gl.read") && !httpx.HasPermission(r.Context(), "gl:read") {
		httpx.WriteError(w, r, httpx.Forbidden("izin gl.read dibutuhkan"))
		return
	}
	page, size, _, _ := httpx.PaginateParams(r)

	s.recMu.RLock()
	out := make([]recurringTemplateDTO, 0)
	for _, orgID := range scope {
		if items, ok := s.recurring[orgID]; ok {
			out = append(out, items...)
		}
	}
	s.recMu.RUnlock()

	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), len(out)),
	})
}
