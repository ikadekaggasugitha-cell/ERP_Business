package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/reporting-service/internal/reportingdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type copaFakeStore struct {
	fakeStore
	marginRows []reportingdb.RptMarginAnalysis
	salesRows  []reportingdb.RptSalesSummary
}

func (f *copaFakeStore) ListMarginAnalysisWithCount(context.Context, []uuid.UUID, reportingdb.ListMarginAnalysisParams, reportingdb.CountMarginAnalysisParams) ([]reportingdb.RptMarginAnalysis, int64, error) {
	return f.marginRows, int64(len(f.marginRows)), nil
}

func (f *copaFakeStore) ListSalesWithCount(context.Context, []uuid.UUID, reportingdb.ListSalesSummariesParams) ([]reportingdb.RptSalesSummary, int64, error) {
	return f.salesRows, int64(len(f.salesRows)), nil
}

func TestProfitabilityAnalysisProjectionAndDerivedFallback(t *testing.T) {
	mustNum := func(s string) pgtype.Numeric {
		n, err := platform.ParseNumeric(s)
		if err != nil {
			t.Fatalf("ParseNumeric(%q): %v", s, err)
		}
		return n
	}

	orgID := uuid.New()
	now := pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true}

	t.Run("projection rows returned with exact summary", func(t *testing.T) {
		mux := http.NewServeMux()
		NewServer(&copaFakeStore{
			marginRows: []reportingdb.RptMarginAnalysis{{
				ID:               uuid.New(),
				OrganizationID:   orgID,
				PeriodYear:       2026,
				PeriodMonth:      12,
				ProfitCenterCode: "PC-JKT",
				ItemCode:         "SKU-001",
				RevenueAmount:    mustNum("1000.0000"),
				CogsAmount:       mustNum("600.0000"),
				FreightCost:      mustNum("50.0000"),
				GrossMargin:      mustNum("350.0000"),
				MarginPct:        mustNum("35.00"),
				RefreshedAt:      now,
			}},
		}).Register(mux)

		req := httptest.NewRequest(http.MethodGet, "/profitability-analysis?year=2026&month=12&profitCenterCode=PC-JKT", nil)
		req.Header.Set("X-Organization-Id", orgID.String())
		rec := httptest.NewRecorder()
		httpx.Middleware(mux).ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
		var body profitabilityResp
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if body.Source != "projection" || len(body.Data) != 1 {
			t.Fatalf("unexpected source/data: %+v", body)
		}
		if body.Summary.TotalGrossMargin != "350.0000" || body.Summary.AvgMarginPct != "35.00" {
			t.Fatalf("unexpected summary: %+v", body.Summary)
		}
	})

	t.Run("derived fallback from sales and GL 5xxx COGS", func(t *testing.T) {
		mux := http.NewServeMux()
		custID := uuid.New()
		NewServer(&copaFakeStore{
			fakeStore: fakeStore{
				rows: []reportingdb.ListGLBalanceSnapshotsRow{
					{ID: uuid.New(), FiscalPeriodID: uuid.New(), AccountCode: "5100", ClosingBalance: mustNum("400.0000"), RefreshedAt: now},
				},
			},
			salesRows: []reportingdb.RptSalesSummary{
				{ID: uuid.New(), OrganizationID: orgID, PeriodYear: 2026, PeriodMonth: 12, CustomerID: &custID, TotalSalesAmount: mustNum("1000.0000"), OrderCount: 2, RefreshedAt: now},
			},
		}).Register(mux)

		req := httptest.NewRequest(http.MethodGet, "/profitability-analysis", nil)
		req.Header.Set("X-Organization-Id", orgID.String())
		rec := httptest.NewRecorder()
		httpx.Middleware(mux).ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
		var body profitabilityResp
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if body.Source != "derived" || len(body.Data) != 1 {
			t.Fatalf("unexpected source/data: %+v", body)
		}
		if body.Summary.TotalRevenue != "1000.0000" || body.Summary.TotalCogs != "400.0000" || body.Summary.TotalGrossMargin != "600.0000" || body.Summary.AvgMarginPct != "60.00" {
			t.Fatalf("unexpected summary: %+v", body.Summary)
		}
	})

	t.Run("invalid query filters return 400", func(t *testing.T) {
		mux := http.NewServeMux()
		NewServer(&copaFakeStore{}).Register(mux)

		req := httptest.NewRequest(http.MethodGet, "/profitability-analysis?month=13", nil)
		req.Header.Set("X-Organization-Id", orgID.String())
		rec := httptest.NewRecorder()
		httpx.Middleware(mux).ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}
	})

	t.Run("refresh materializes derived sales + GL COGS rows", func(t *testing.T) {
		mux := http.NewServeMux()
		custID := uuid.New()
		NewServer(&copaFakeStore{
			fakeStore: fakeStore{
				rows: []reportingdb.ListGLBalanceSnapshotsRow{
					{ID: uuid.New(), FiscalPeriodID: uuid.New(), AccountCode: "5100", ClosingBalance: mustNum("300.0000"), RefreshedAt: now},
				},
			},
			salesRows: []reportingdb.RptSalesSummary{
				{ID: uuid.New(), OrganizationID: orgID, PeriodYear: 2026, PeriodMonth: 12, CustomerID: &custID, TotalSalesAmount: mustNum("1000.0000"), OrderCount: 1, RefreshedAt: now},
			},
		}).Register(mux)

		req := httptest.NewRequest(http.MethodPost, "/profitability-analysis/refresh", nil)
		req.Header.Set("X-Organization-Id", orgID.String())
		req.Header.Set("X-Permissions", "reporting.read")
		rec := httptest.NewRecorder()
		httpx.Middleware(mux).ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d (%s)", rec.Code, rec.Body.String())
		}
		var out struct {
			MaterializedRows int              `json:"materializedRows"`
			Summary          marginSummaryDTO `json:"summary"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		if out.MaterializedRows != 1 || out.Summary.TotalGrossMargin != "700.0000" {
			t.Fatalf("unexpected refresh result: %+v", out)
		}
	})
}
