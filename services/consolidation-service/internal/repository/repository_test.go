package repository

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/consolidation-service/internal/consdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func TestConsolidationRepository_EmptyScopeFailsClosed(t *testing.T) {
	repo := NewConsolidationRepository(&platform.DB{})
	ctx := context.Background()
	id := uuid.New()

	cases := []struct {
		name string
		call func() error
	}{
		{"CreateGroup", func() error { _, err := repo.CreateGroup(ctx, nil, consdb.CreateConsolidationGroupParams{}); return err }},
		{"GetGroup", func() error { _, err := repo.GetGroup(ctx, nil, id); return err }},
		{"ListGroups", func() error { _, _, err := repo.ListGroups(ctx, nil, 20, 0); return err }},
		{"UpdateGroup", func() error { _, err := repo.UpdateGroup(ctx, nil, consdb.UpdateConsolidationGroupParams{}); return err }},
		{"DeleteGroup", func() error { return repo.DeleteGroup(ctx, nil, consdb.DeleteConsolidationGroupParams{}) }},
		{"AddMember", func() error { _, err := repo.AddMember(ctx, nil, consdb.CreateConsolidationMemberParams{}); return err }},
		{"ListMembers", func() error { _, err := repo.ListMembers(ctx, nil, id); return err }},
		{"CreateRule", func() error { _, err := repo.CreateRule(ctx, nil, consdb.CreateEliminationRuleParams{}); return err }},
		{"CreateRun", func() error { _, err := repo.CreateRun(ctx, nil, consdb.CreateConsolidationRunParams{}); return err }},
		{"GetRunDetail", func() error { _, _, _, err := repo.GetRunDetail(ctx, nil, id); return err }},
		{"ListRuns", func() error { _, _, err := repo.ListRuns(ctx, nil, 20, 0); return err }},
		{"PostEliminations", func() error { _, err := repo.PostEliminations(ctx, nil, id, 1, nil, id); return err }},
		{"PostAdjustments", func() error { _, err := repo.PostAdjustments(ctx, nil, id, 1, nil, id); return err }},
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
