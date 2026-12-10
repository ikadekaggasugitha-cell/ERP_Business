package httpapi

import (
	"math/big"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/sinergiinvestasiproperti/erp/services/reporting-service/internal/reportingdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type marginRowDTO struct {
	ID               string `json:"id"`
	PeriodYear       int32  `json:"periodYear"`
	PeriodMonth      int32  `json:"periodMonth"`
	ProfitCenterCode string `json:"profitCenterCode"`
	CustomerID       string `json:"customerId,omitempty"`
	ItemCode         string `json:"itemCode"`
	RevenueAmount    string `json:"revenueAmount"`
	CogsAmount       string `json:"cogsAmount"`
	FreightCost      string `json:"freightCost"`
	GrossMargin      string `json:"grossMargin"`
	MarginPct        string `json:"marginPct"`
	RefreshedAt      string `json:"refreshedAt"`
}

type marginSummaryDTO struct {
	TotalRevenue     string `json:"totalRevenue"`
	TotalCogs        string `json:"totalCogs"`
	TotalFreight     string `json:"totalFreight"`
	TotalGrossMargin string `json:"totalGrossMargin"`
	AvgMarginPct     string `json:"avgMarginPct"`
}

type profitabilityResp struct {
	Data    []marginRowDTO   `json:"data"`
	Summary marginSummaryDTO `json:"summary"`
	Source  string           `json:"source"`
	Page    httpx.PageMeta   `json:"page"`
}

func (s *Server) profitabilityAnalysis(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "reporting.read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)

	var yearPtr *int32
	if raw := strings.TrimSpace(r.URL.Query().Get("year")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1900 || v > 2999 {
			httpx.WriteError(w, r, httpx.BadRequest("year must be a valid integer"))
			return
		}
		y := int32(v)
		yearPtr = &y
	}
	var monthPtr *int32
	if raw := strings.TrimSpace(r.URL.Query().Get("month")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 || v > 12 {
			httpx.WriteError(w, r, httpx.BadRequest("month must be between 1 and 12"))
			return
		}
		m := int32(v)
		monthPtr = &m
	}
	var pcPtr *string
	if raw := strings.TrimSpace(r.URL.Query().Get("profitCenterCode")); raw != "" {
		pcPtr = &raw
	}

	rows, total, err := s.repo.ListMarginAnalysisWithCount(
		r.Context(),
		scope,
		reportingdb.ListMarginAnalysisParams{
			Limit:            limit,
			Offset:           offset,
			PeriodYear:       yearPtr,
			PeriodMonth:      monthPtr,
			ProfitCenterCode: pcPtr,
		},
		reportingdb.CountMarginAnalysisParams{
			PeriodYear:       yearPtr,
			PeriodMonth:      monthPtr,
			ProfitCenterCode: pcPtr,
		},
	)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}

	totalRev := new(big.Rat)
	totalCogs := new(big.Rat)
	totalFreight := new(big.Rat)
	totalMargin := new(big.Rat)
	hundred := big.NewRat(100, 1)

	if total > 0 {
		out := make([]marginRowDTO, 0, len(rows))
		for _, row := range rows {
			rev := ratOrZero(row.RevenueAmount)
			cogs := ratOrZero(row.CogsAmount)
			freight := ratOrZero(row.FreightCost)
			margin := ratOrZero(row.GrossMargin)
			totalRev.Add(totalRev, rev)
			totalCogs.Add(totalCogs, cogs)
			totalFreight.Add(totalFreight, freight)
			totalMargin.Add(totalMargin, margin)

			custID := ""
			if row.CustomerID != nil {
				custID = row.CustomerID.String()
			}
			out = append(out, marginRowDTO{
				ID:               row.ID.String(),
				PeriodYear:       row.PeriodYear,
				PeriodMonth:      row.PeriodMonth,
				ProfitCenterCode: row.ProfitCenterCode,
				CustomerID:       custID,
				ItemCode:         row.ItemCode,
				RevenueAmount:    platform.FormatNumeric(row.RevenueAmount, 4),
				CogsAmount:       platform.FormatNumeric(row.CogsAmount, 4),
				FreightCost:      platform.FormatNumeric(row.FreightCost, 4),
				GrossMargin:      platform.FormatNumeric(row.GrossMargin, 4),
				MarginPct:        platform.FormatNumeric(row.MarginPct, 2),
				RefreshedAt:      tsStr(row.RefreshedAt),
			})
		}
		httpx.WriteJSON(w, http.StatusOK, profitabilityResp{
			Data:    out,
			Summary: buildMarginSummary(totalRev, totalCogs, totalFreight, totalMargin, hundred),
			Source:  "projection",
			Page:    httpx.NewPageMeta(int(page), int(size), int(total)),
		})
		return
	}

	// Fallback: derive CO-PA rows dynamically from sales summaries + GL 5xxx COGS when rpt.margin_analysis is empty.
	salesRows, _, err := s.repo.ListSalesWithCount(r.Context(), scope, reportingdb.ListSalesSummariesParams{Limit: 1000, Offset: 0})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	glRows, _, err := s.repo.ListGLWithCount(r.Context(), scope, reportingdb.ListGLBalanceSnapshotsParams{Limit: 10000, Offset: 0})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}

	totalGLCogs := new(big.Rat)
	for _, gl := range glRows {
		if strings.HasPrefix(strings.TrimSpace(gl.AccountCode), "5") {
			bal := ratOrZero(gl.ClosingBalance)
			if bal.Sign() > 0 {
				totalGLCogs.Add(totalGLCogs, bal)
			}
		}
	}

	filteredSales := make([]reportingdb.RptSalesSummary, 0, len(salesRows))
	for _, sr := range salesRows {
		if yearPtr != nil && sr.PeriodYear != *yearPtr {
			continue
		}
		if monthPtr != nil && sr.PeriodMonth != *monthPtr {
			continue
		}
		if pcPtr != nil && *pcPtr != "DEFAULT" {
			continue
		}
		filteredSales = append(filteredSales, sr)
		totalRev.Add(totalRev, ratOrZero(sr.TotalSalesAmount))
	}

	derived := make([]marginRowDTO, 0, len(filteredSales))
	for _, sr := range filteredSales {
		rev := ratOrZero(sr.TotalSalesAmount)
		cogs := new(big.Rat)
		if totalRev.Sign() > 0 && totalGLCogs.Sign() > 0 {
			cogs.Mul(totalGLCogs, rev)
			cogs.Quo(cogs, totalRev)
		}
		freight := new(big.Rat)
		margin := new(big.Rat).Sub(rev, cogs)
		margin.Sub(margin, freight)
		pct := new(big.Rat)
		if rev.Sign() != 0 {
			pct.Quo(margin, rev)
			pct.Mul(pct, hundred)
		}

		totalCogs.Add(totalCogs, cogs)
		totalMargin.Add(totalMargin, margin)

		custID := ""
		if sr.CustomerID != nil {
			custID = sr.CustomerID.String()
		}
		derived = append(derived, marginRowDTO{
			ID:               sr.ID.String(),
			PeriodYear:       sr.PeriodYear,
			PeriodMonth:      sr.PeriodMonth,
			ProfitCenterCode: "DEFAULT",
			CustomerID:       custID,
			ItemCode:         "ALL",
			RevenueAmount:    rev.FloatString(4),
			CogsAmount:       cogs.FloatString(4),
			FreightCost:      "0.0000",
			GrossMargin:      margin.FloatString(4),
			MarginPct:        pct.FloatString(2),
			RefreshedAt:      tsStr(sr.RefreshedAt),
		})
	}

	totalDerived := len(derived)
	start := int(offset)
	if start > totalDerived {
		start = totalDerived
	}
	end := start + int(limit)
	if end > totalDerived {
		end = totalDerived
	}

	httpx.WriteJSON(w, http.StatusOK, profitabilityResp{
		Data:    derived[start:end],
		Summary: buildMarginSummary(totalRev, totalCogs, totalFreight, totalMargin, hundred),
		Source:  "derived",
		Page:    httpx.NewPageMeta(int(page), int(size), totalDerived),
	})
}

func ratOrZero(n pgtype.Numeric) *big.Rat {
	if r := platform.NumericToRat(n); r != nil {
		return r
	}
	return new(big.Rat)
}

func buildMarginSummary(totalRev, totalCogs, totalFreight, totalMargin, hundred *big.Rat) marginSummaryDTO {
	avgPct := new(big.Rat)
	if totalRev.Sign() != 0 {
		avgPct.Quo(totalMargin, totalRev)
		avgPct.Mul(avgPct, hundred)
	}
	return marginSummaryDTO{
		TotalRevenue:     totalRev.FloatString(4),
		TotalCogs:        totalCogs.FloatString(4),
		TotalFreight:     totalFreight.FloatString(4),
		TotalGrossMargin: totalMargin.FloatString(4),
		AvgMarginPct:     avgPct.FloatString(2),
	}
}

func (s *Server) refreshProfitabilityAnalysis(w http.ResponseWriter, r *http.Request) {
	if !httpx.HasPermission(r.Context(), "reporting.read") && !httpx.HasPermission(r.Context(), "reporting:read") && !httpx.HasPermission(r.Context(), "reporting:write") {
		httpx.WriteError(w, r, httpx.Forbidden("izin reporting dibutuhkan"))
		return
	}
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	salesRows, _, err := s.repo.ListSalesWithCount(r.Context(), scope, reportingdb.ListSalesSummariesParams{Limit: 1000, Offset: 0})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	glRows, _, err := s.repo.ListGLWithCount(r.Context(), scope, reportingdb.ListGLBalanceSnapshotsParams{Limit: 10000, Offset: 0})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}

	totalGLCogs := new(big.Rat)
	for _, gl := range glRows {
		if strings.HasPrefix(strings.TrimSpace(gl.AccountCode), "5") {
			if bal := ratOrZero(gl.ClosingBalance); bal.Sign() > 0 {
				totalGLCogs.Add(totalGLCogs, bal)
			}
		}
	}
	totalRev := new(big.Rat)
	for _, sr := range salesRows {
		totalRev.Add(totalRev, ratOrZero(sr.TotalSalesAmount))
	}

	hundred := big.NewRat(100, 1)
	totalCogs := new(big.Rat)
	totalFreight := new(big.Rat)
	totalMargin := new(big.Rat)
	materialized := 0
	zeroNum, _ := platform.ParseNumeric("0.0000")

	for _, sr := range salesRows {
		rev := ratOrZero(sr.TotalSalesAmount)
		cogs := new(big.Rat)
		if totalRev.Sign() > 0 && totalGLCogs.Sign() > 0 {
			cogs.Quo(new(big.Rat).Mul(totalGLCogs, rev), totalRev)
		}
		margin := new(big.Rat).Sub(rev, cogs)
		pct := new(big.Rat)
		if rev.Sign() != 0 {
			pct.Mul(new(big.Rat).Quo(margin, rev), hundred)
		}
		revNum, _ := platform.RatToNumeric(rev, 4)
		cogsNum, _ := platform.RatToNumeric(cogs, 4)
		marNum, _ := platform.RatToNumeric(margin, 4)
		pctNum, _ := platform.RatToNumeric(pct, 2)

		if _, err := s.repo.UpsertMarginAnalysis(r.Context(), scope, reportingdb.UpsertMarginAnalysisParams{
			OrganizationID:   sr.OrganizationID,
			PeriodYear:       sr.PeriodYear,
			PeriodMonth:      sr.PeriodMonth,
			ProfitCenterCode: "DEFAULT",
			CustomerID:       sr.CustomerID,
			ItemCode:         "ALL",
			RevenueAmount:    revNum,
			CogsAmount:       cogsNum,
			FreightCost:      zeroNum,
			GrossMargin:      marNum,
			MarginPct:        pctNum,
		}); err != nil {
			httpx.WriteError(w, r, httpx.MapDBError(err, ""))
			return
		}
		totalCogs.Add(totalCogs, cogs)
		totalMargin.Add(totalMargin, margin)
		materialized++
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"materializedRows": materialized,
		"summary":          buildMarginSummary(totalRev, totalCogs, totalFreight, totalMargin, hundred),
	})
}
