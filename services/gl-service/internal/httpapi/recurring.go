package httpapi

import (
	"encoding/json"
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

func uuidPtrStr(id *uuid.UUID) string {
	if id == nil {
		return ""
	}
	return id.String()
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
	drNum, _ := platform.ParseNumeric(totDr)
	crNum, _ := platform.ParseNumeric(totCr)
	ccy := strings.ToUpper(httpx.DefaultString(req.CurrencyCode, "IDR"))
	linesJSON, err := json.Marshal(req.Lines)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("lines tidak valid"))
		return
	}

	var nextRunDate pgtype.Date
	if strings.TrimSpace(req.PostingDate) != "" {
		if d, perr := platform.ParseDate(req.PostingDate); perr == nil {
			nextRunDate = d
		}
	}

	saved, err := s.repo.CreateRecurringTemplate(r.Context(), scope, gldb.CreateRecurringTemplateParams{
		OrganizationID:          scope[0],
		Code:                    code,
		Name:                    name,
		Frequency:               cadence,
		NextRunDate:             nextRunDate,
		FinancialOrganizationID: &finOrg,
		LedgerID:                &ledger,
		FiscalPeriodID:          &period,
		CurrencyCode:            ccy,
		ExchangeRate:            exRate,
		TotalDebit:              drNum,
		TotalCredit:             crNum,
		TemplateLines:           linesJSON,
		CreatedBy:               user,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "kode recurring template sudah ada"))
		return
	}

	createdAtStr := ""
	if saved.CreatedAt.Valid {
		createdAtStr = saved.CreatedAt.Time.UTC().Format(time.RFC3339)
	}
	tpl := recurringTemplateDTO{
		ID:                      saved.ID.String(),
		OrganizationID:          saved.OrganizationID.String(),
		Code:                    saved.Code,
		Name:                    saved.Name,
		Cadence:                 saved.Frequency,
		FinancialOrganizationID: uuidPtrStr(saved.FinancialOrganizationID),
		LedgerID:                uuidPtrStr(saved.LedgerID),
		FiscalPeriodID:          uuidPtrStr(saved.FiscalPeriodID),
		CurrencyCode:            saved.CurrencyCode,
		ExchangeRate:            formatExchangeRate(saved.ExchangeRate),
		TotalDebit:              totDr,
		TotalCredit:             totCr,
		Lines:                   req.Lines,
		CreatedAt:               createdAtStr,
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

	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, saved.RowVersion, tpl)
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
	page, size, limit, offset := httpx.PaginateParams(r)

	rows, total, err := s.repo.ListRecurringTemplates(r.Context(), scope, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}

	out := make([]recurringTemplateDTO, 0, len(rows))
	for _, row := range rows {
		var lines []lineReq
		_ = json.Unmarshal(row.TemplateLines, &lines)
		createdAtStr := ""
		if row.CreatedAt.Valid {
			createdAtStr = row.CreatedAt.Time.UTC().Format(time.RFC3339)
		}
		out = append(out, recurringTemplateDTO{
			ID:                      row.ID.String(),
			OrganizationID:          row.OrganizationID.String(),
			Code:                    row.Code,
			Name:                    row.Name,
			Cadence:                 row.Frequency,
			FinancialOrganizationID: uuidPtrStr(row.FinancialOrganizationID),
			LedgerID:                uuidPtrStr(row.LedgerID),
			FiscalPeriodID:          uuidPtrStr(row.FiscalPeriodID),
			CurrencyCode:            row.CurrencyCode,
			ExchangeRate:            formatExchangeRate(row.ExchangeRate),
			TotalDebit:              platform.FormatNumeric(row.TotalDebit, 4),
			TotalCredit:             platform.FormatNumeric(row.TotalCredit, 4),
			Lines:                   lines,
			CreatedAt:               createdAtStr,
		})
	}

	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}
