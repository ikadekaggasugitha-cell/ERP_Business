package repository

import (
	"context"
	"strings"
	"testing"

	"github.com/sinergiinvestasiproperti/erp/services/reporting-service/internal/reportingdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func TestSnapshotRepository_EmptyScopeFailsClosed(t *testing.T) {
	repo := NewSnapshotRepository(&platform.DB{})
	ctx := context.Background()

	cases := []struct {
		name string
		call func() error
	}{
		{"ListGLWithCount", func() error { _, _, err := repo.ListGLWithCount(ctx, nil, reportingdb.ListGLBalanceSnapshotsParams{}); return err }},
		{"ListSalesWithCount", func() error { _, _, err := repo.ListSalesWithCount(ctx, nil, reportingdb.ListSalesSummariesParams{}); return err }},
		{"ListInventoryWithCount", func() error { _, _, err := repo.ListInventoryWithCount(ctx, nil, reportingdb.ListInventoryPositionsParams{}); return err }},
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
