package repository

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/budget-service/internal/budgetdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func TestBudgetRepository_EmptyScopeFailsClosed(t *testing.T) {
	repo := NewBudgetRepository(&platform.DB{})
	ctx := context.Background()
	id := uuid.New()

	cases := []struct {
		name string
		call func() error
	}{
		{"CreateBudget", func() error { _, err := repo.CreateBudget(ctx, nil, budgetdb.CreateBudgetParams{}); return err }},
		{"GetBudget", func() error { _, _, err := repo.GetBudget(ctx, nil, id); return err }},
		{"ListBudgets", func() error { _, _, err := repo.ListBudgets(ctx, nil, nil, 20, 0); return err }},
		{"DeleteDraftBudget", func() error { return repo.DeleteDraftBudget(ctx, nil, budgetdb.DeleteDraftBudgetParams{}) }},
		{"TransitionBudgetAndEmit", func() error { _, err := repo.TransitionBudgetAndEmit(ctx, nil, id, 1, "Approved", id, id); return err }},
		{"AddBudgetLine", func() error { _, err := repo.AddBudgetLine(ctx, nil, budgetdb.CreateBudgetLineParams{}); return err }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.call()
			if err == nil || !strings.Contains(err.Error(), "org scope must not be empty") {
				t.Fatalf("%s: expected fail-closed empty scope error, got %v", tc.name, err)
			}
		})
	}
}
