package repository

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/fixedasset-service/internal/fadb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func TestFixedAssetRepository_EmptyScopeFailsClosed(t *testing.T) {
	repo := NewFixedAssetRepository(&platform.DB{})
	ctx := context.Background()
	id := uuid.New()

	cases := []struct {
		name string
		call func() error
	}{
		{"CreateAsset", func() error { _, err := repo.CreateAsset(ctx, nil, fadb.CreateFixedAssetParams{}); return err }},
		{"GetAsset", func() error { _, err := repo.GetAsset(ctx, nil, id); return err }},
		{"ListAssets", func() error { _, _, err := repo.ListAssets(ctx, nil, nil, 20, 0); return err }},
		{"UpdateAssetDraft", func() error { _, err := repo.UpdateAssetDraft(ctx, nil, fadb.UpdateFixedAssetDraftParams{}); return err }},
		{"DeleteAssetDraft", func() error { return repo.DeleteAssetDraft(ctx, nil, fadb.DeleteFixedAssetDraftParams{}) }},
		{"ListDepreciationEntries", func() error { _, err := repo.ListDepreciationEntries(ctx, nil, id); return err }},
		{"ListTransactions", func() error { _, err := repo.ListTransactions(ctx, nil, id); return err }},
		{"CreateCategory", func() error { _, err := repo.CreateCategory(ctx, nil, fadb.CreateAssetCategoryParams{}); return err }},
		{"GetCategory", func() error { _, err := repo.GetCategory(ctx, nil, id); return err }},
		{"ListCategories", func() error { _, _, err := repo.ListCategories(ctx, nil, 20, 0); return err }},
		{"CapitalizeAndEmit", func() error { _, err := repo.CapitalizeAndEmit(ctx, nil, id, 1, pgtype.Date{}, id, id); return err }},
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
