package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/project-service/internal/prjdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type avcStore struct {
	fakeProjectStore
	budgets []prjdb.PrjProjectBudget
	costs   []prjdb.PrjProjectCost
}

func (a *avcStore) ListBudgets(context.Context, []uuid.UUID, uuid.UUID) ([]prjdb.PrjProjectBudget, error) {
	return a.budgets, nil
}
func (a *avcStore) ListCosts(context.Context, []uuid.UUID, uuid.UUID) ([]prjdb.PrjProjectCost, error) {
	return a.costs, nil
}

func TestProjectBudgetAvailabilityControl(t *testing.T) {
	orgID := uuid.NewString()
	prjID := uuid.NewString()
	wbsID := uuid.New()
	n := func(s string) (res prjdb.PrjProjectBudget) {
		v, _ := platform.ParseNumeric(s)
		return prjdb.PrjProjectBudget{WbsElementID: wbsID, BudgetAmount: v, Status: "Approved", IsBaseline: true}
	}
	c := func(s string) prjdb.PrjProjectCost {
		v, _ := platform.ParseNumeric(s)
		return prjdb.PrjProjectCost{WbsElementID: wbsID, Amount: v}
	}

	st := &avcStore{
		budgets: []prjdb.PrjProjectBudget{n("1000000.0000")},
		costs:   []prjdb.PrjProjectCost{c("700000.0000")},
	}
	mux := http.NewServeMux()
	NewServer(st).Register(mux)
	h := httpx.Middleware(mux)

	check := func(amt string) map[string]any {
		body, _ := json.Marshal(map[string]string{"wbsElementId": wbsID.String(), "requestedAmount": amt})
		req := httptest.NewRequest(http.MethodPost, "/projects/"+prjID+"/budget-check", bytes.NewReader(body))
		req.Header.Set("X-Organization-Id", orgID)
		req.Header.Set("X-Permissions", "project:read")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d (%s)", rec.Code, rec.Body.String())
		}
		var resp map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &resp)
		return resp
	}

	// 700k + 100k = 800k / 1000k = 80% -> ALLOWED
	rAllow := check("100000")
	if rAllow["controlStatus"] != "ALLOWED" {
		t.Fatalf("expected ALLOWED, got %+v", rAllow)
	}
	// 700k + 200k = 900k / 1000k = 90% -> WARNING
	rWarn := check("200000")
	if rWarn["controlStatus"] != "WARNING" {
		t.Fatalf("expected WARNING, got %+v", rWarn)
	}
	// 700k + 400k = 1100k > 1000k -> BLOCKED
	rBlk := check("400000")
	if rBlk["controlStatus"] != "BLOCKED" || rBlk["availableBudget"] != "300000.0000" {
		t.Fatalf("expected BLOCKED, got %+v", rBlk)
	}
}
