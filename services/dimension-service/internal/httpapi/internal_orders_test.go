package httpapi_test

import (
	"context"
	"encoding/json"
	"math/big"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/dimension-service/internal/dimensiondb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type ioStore struct {
	mockStore
	orders  map[uuid.UUID]dimensiondb.CreateInternalOrderRow
	settled int
}

func newIOStore() *ioStore {
	return &ioStore{orders: make(map[uuid.UUID]dimensiondb.CreateInternalOrderRow)}
}

func (s *ioStore) CreateInternalOrder(_ context.Context, _ []uuid.UUID, arg dimensiondb.CreateInternalOrderParams) (dimensiondb.CreateInternalOrderRow, error) {
	id := uuid.New()
	zero, _ := platform.ParseNumeric("0")
	row := dimensiondb.CreateInternalOrderRow{
		ID: id, OrganizationID: arg.OrganizationID, OrderNo: arg.OrderNo, Name: arg.Name,
		OrderType: arg.OrderType, ResponsibleCostCenterID: arg.ResponsibleCostCenterID,
		BudgetAmount: arg.BudgetAmount, ActualAmount: zero, Status: "Open", RowVersion: 1,
	}
	s.orders[id] = row
	return row, nil
}

func (s *ioStore) ListInternalOrders(_ context.Context, _ []uuid.UUID, _ *string, _, _ int32) ([]dimensiondb.ListInternalOrdersRow, int64, error) {
	out := make([]dimensiondb.ListInternalOrdersRow, 0, len(s.orders))
	for _, r := range s.orders {
		out = append(out, dimensiondb.ListInternalOrdersRow(r))
	}
	return out, int64(len(out)), nil
}

func (s *ioStore) PostInternalOrderCost(_ context.Context, _ []uuid.UUID, id uuid.UUID, amount pgtype.Numeric, _ uuid.UUID) (dimensiondb.AddInternalOrderActualCostRow, error) {
	cur := s.orders[id]
	b := platform.NumericToRat(cur.BudgetAmount)
	a := platform.NumericToRat(cur.ActualAmount)
	d := platform.NumericToRat(amount)
	sum := new(big.Rat).Add(a, d)
	if b.Sign() > 0 && sum.Cmp(b) > 0 {
		return dimensiondb.AddInternalOrderActualCostRow{}, httpx.Unprocessable("BUDGET_EXCEEDED", "over budget")
	}
	cur.ActualAmount, _ = platform.RatToNumeric(sum, 4)
	cur.Status = "Released"
	cur.RowVersion++
	s.orders[id] = cur
	return dimensiondb.AddInternalOrderActualCostRow(cur), nil
}

func (s *ioStore) SettleInternalOrder(_ context.Context, _ []uuid.UUID, id, _, _ uuid.UUID) (dimensiondb.SettleInternalOrderRow, error) {
	cur := s.orders[id]
	cur.Status = "Settled"
	cur.RowVersion++
	s.orders[id] = cur
	s.settled++
	return dimensiondb.SettleInternalOrderRow(cur), nil
}

func TestInternalOrdersBudgetAndSettlement(t *testing.T) {
	st := newIOStore()
	h := newMux(st)

	rec := do(h, http.MethodPost, "/internal-orders", `{"orderNo":"IO-2026-01","name":"ERP Summit Event","orderType":"Event","budgetAmount":"10000000"}`, "dimension:read,dimension:write", map[string]string{"Idempotency-Key": "io-1"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create internal order expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}
	var created map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	id := created["id"].(string)

	// Exceeding budget returns 422
	if recOver := do(h, http.MethodPost, "/internal-orders/"+id+"/post-cost", `{"amount":"15000000"}`, "dimension:write", nil); recOver.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 BUDGET_EXCEEDED, got %d", recOver.Code)
	}

	// Valid cost posting + settle
	recPost := do(h, http.MethodPost, "/internal-orders/"+id+"/post-cost", `{"amount":"4000000"}`, "dimension:write", nil)
	if recPost.Code != http.StatusOK {
		t.Fatalf("post cost expected 200, got %d (%s)", recPost.Code, recPost.Body.String())
	}
	var posted map[string]any
	_ = json.Unmarshal(recPost.Body.Bytes(), &posted)
	if posted["utilizationPct"] != "40.00" || posted["status"] != "Released" {
		t.Fatalf("unexpected utilization: %+v", posted)
	}

	recSettle := do(h, http.MethodPost, "/internal-orders/"+id+"/settle", `{}`, "dimension:write", nil)
	if recSettle.Code != http.StatusOK || st.settled != 1 {
		t.Fatalf("settle expected 200, got %d (%s)", recSettle.Code, recSettle.Body.String())
	}
}
