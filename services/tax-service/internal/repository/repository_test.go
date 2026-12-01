package repository

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
	"github.com/sinergiinvestasiproperti/erp/services/tax-service/internal/taxdb"
)

func TestTaxRepository_EmptyScopeFailsClosed(t *testing.T) {
	repo := NewTaxRepository(&platform.DB{})
	ctx := context.Background()
	id := uuid.New()

	cases := []struct {
		name string
		call func() error
	}{
		{"CreateTaxCode", func() error { _, err := repo.CreateTaxCode(ctx, nil, taxdb.CreateTaxCodeParams{}); return err }},
		{"GetTaxCode", func() error { _, err := repo.GetTaxCode(ctx, nil, id); return err }},
		{"ListTaxCodesWithCount", func() error { _, _, err := repo.ListTaxCodesWithCount(ctx, nil, 20, 0); return err }},
		{"CreateTransactionAndEmit", func() error { _, err := repo.CreateTransactionAndEmit(ctx, nil, taxdb.CreateTaxTransactionParams{}, taxdb.InsertOutboxParams{}); return err }},
		{"ReportEfakturAndEmit", func() error { _, err := repo.ReportEfakturAndEmit(ctx, nil, taxdb.ReportTaxTransactionParams{}, taxdb.InsertOutboxParams{}); return err }},
		{"GetByID", func() error { _, err := repo.GetByID(ctx, nil, id); return err }},
		{"ListTxnWithCount", func() error { _, _, err := repo.ListTxnWithCount(ctx, nil, "", 20, 0); return err }},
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
