package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/gl-service/internal/gldb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type parallelLedgerStore struct {
	fakeStore
	balancesByLedger map[uuid.UUID][]gldb.ListAccountBalancesRow
}

func (p *parallelLedgerStore) ListAccountBalances(_ context.Context, _ []uuid.UUID, ledgerID, _ uuid.UUID, _, _ int32) ([]gldb.ListAccountBalancesRow, int64, error) {
	rows := p.balancesByLedger[ledgerID]
	return rows, int64(len(rows)), nil
}

func TestParallelLedgersCompare(t *testing.T) {
	orgID := uuid.New()
	baseID := uuid.New()
	cmpID := uuid.New()
	periodID := uuid.New()
	acctID := uuid.New()

	n := func(s string) gldb.ListAccountBalancesRow {
		num, _ := platform.ParseNumeric(s)
		return gldb.ListAccountBalancesRow{
			ID: uuid.New(), LedgerID: baseID, AccountID: acctID, FiscalPeriodID: periodID, ClosingBalance: num,
		}
	}

	st := &parallelLedgerStore{
		balancesByLedger: map[uuid.UUID][]gldb.ListAccountBalancesRow{
			baseID: {n("1000.0000")},
			cmpID:  {n("1250.5000")},
		},
	}

	mux := http.NewServeMux()
	NewServer(st).Register(mux)
	h := httpx.Middleware(mux)

	req := httptest.NewRequest(
		http.MethodGet,
		"/parallel-ledgers/compare?baseLedgerId="+baseID.String()+"&compareLedgerId="+cmpID.String()+"&fiscalPeriodId="+periodID.String(),
		nil,
	)
	req.Header.Set("X-Organization-Id", orgID.String())
	req.Header.Set("X-Permissions", "gl.read")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}
	var body struct {
		Rows []map[string]any `json:"rows"`
		Summary map[string]string `json:"summary"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if len(body.Rows) != 1 || body.Summary["totalVariance"] != "250.5000" {
		t.Fatalf("unexpected comparison: %+v", body)
	}
}
