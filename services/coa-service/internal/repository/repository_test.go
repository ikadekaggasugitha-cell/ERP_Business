package repository

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/coa-service/internal/coadb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func TestAccountRepository_EmptyScopeFailsClosed(t *testing.T) {
	repo := NewAccountRepository(&platform.DB{})
	ctx := context.Background()
	id := uuid.New()

	cases := []struct {
		name string
		call func() error
	}{
		{"CreateChartOfAccounts", func() error { _, err := repo.CreateChartOfAccounts(ctx, nil, coadb.CreateChartOfAccountsParams{}); return err }},
		{"GetChartOfAccounts", func() error { _, err := repo.GetChartOfAccounts(ctx, nil, id); return err }},
		{"ListChartsWithCount", func() error { _, _, err := repo.ListChartsWithCount(ctx, nil, 20, 0); return err }},
		{"UpdateChartOfAccounts", func() error { _, err := repo.UpdateChartOfAccounts(ctx, nil, coadb.UpdateChartOfAccountsParams{}); return err }},
		{"DeleteChartOfAccounts", func() error { _, err := repo.DeleteChartOfAccounts(ctx, nil, coadb.DeleteChartOfAccountsParams{}); return err }},
		{"CreateAndEmit", func() error { _, err := repo.CreateAndEmit(ctx, nil, coadb.CreateAccountParams{}, coadb.InsertOutboxParams{}); return err }},
		{"UpdateAccountAndEmit", func() error { _, err := repo.UpdateAccountAndEmit(ctx, nil, coadb.UpdateAccountParams{}, coadb.InsertOutboxParams{}); return err }},
		{"DeleteAccountAndEmit", func() error { _, err := repo.DeleteAccountAndEmit(ctx, nil, coadb.DeleteAccountParams{}, coadb.InsertOutboxParams{}); return err }},
		{"GetByID", func() error { _, err := repo.GetByID(ctx, nil, id); return err }},
		{"ListWithCount", func() error { _, _, err := repo.ListWithCount(ctx, nil, "", 20, 0); return err }},
		{"CreateFinancialOrg", func() error { _, err := repo.CreateFinancialOrg(ctx, nil, coadb.CreateFinancialOrganizationParams{}); return err }},
		{"CreateLedger", func() error { _, err := repo.CreateLedger(ctx, nil, coadb.CreateLedgerParams{}); return err }},
		{"UpdateLedger", func() error { _, err := repo.UpdateLedger(ctx, nil, coadb.UpdateLedgerParams{}); return err }},
		{"ListAccountDeterminations", func() error { _, _, err := repo.ListAccountDeterminations(ctx, nil, nil, nil, 20, 0); return err }},
		{"GetAccountDetermination", func() error { _, err := repo.GetAccountDetermination(ctx, nil, id); return err }},
		{"CreateAccountDetermination", func() error { _, err := repo.CreateAccountDetermination(ctx, nil, coadb.CreateAccountDeterminationParams{}); return err }},
		{"UpdateAccountDetermination", func() error { _, err := repo.UpdateAccountDetermination(ctx, nil, coadb.UpdateAccountDeterminationParams{}); return err }},
		{"SoftDeleteAccountDetermination", func() error { _, err := repo.SoftDeleteAccountDetermination(ctx, nil, coadb.SoftDeleteAccountDeterminationParams{}); return err }},
		{"ResolveAccountDetermination", func() error { _, err := repo.ResolveAccountDetermination(ctx, nil, coadb.ResolveAccountDeterminationParams{}); return err }},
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
