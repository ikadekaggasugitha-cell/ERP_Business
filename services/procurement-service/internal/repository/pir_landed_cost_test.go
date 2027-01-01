package repository

import (
	"math/big"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/procurement-service/internal/procurementdb"
)

func TestAllocateLandedCostsExactRat(t *testing.T) {
	num := func(s string) pgtype.Numeric {
		var n pgtype.Numeric
		if err := n.Scan(s); err != nil {
			t.Fatalf("scan numeric: %v", err)
		}
		return n
	}
	lines := []procurementdb.ListPurchaseOrderLinesRow{
		{ID: uuid.New(), LineNo: 1, OrderQty: num("10"), UnitPrice: num("100")},
		{ID: uuid.New(), LineNo: 2, OrderQty: num("5"), UnitPrice: num("200")},
	}
	costs := []procurementdb.ListPlannedDeliveryCostsRow{
		{Amount: num("200"), AllocationMethod: "ByValue"},
		{Amount: num("30"), AllocationMethod: "ByQuantity"},
	}
	allocs, total, err := AllocateLandedCosts(lines, costs)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if total.Cmp(big.NewRat(230, 1)) != 0 {
		t.Fatalf("total want 230, got %s", total.RatString())
	}
	// line1: 100 + 30*(10/15)=20 => 120; line2: 100 + 30*(5/15)=10 => 110
	if allocs[0].Amount.Cmp(big.NewRat(120, 1)) != 0 {
		t.Fatalf("line1 allocation want 120, got %s", allocs[0].Amount.RatString())
	}
	if allocs[1].Amount.Cmp(big.NewRat(110, 1)) != 0 {
		t.Fatalf("line2 allocation want 110, got %s", allocs[1].Amount.RatString())
	}
}
