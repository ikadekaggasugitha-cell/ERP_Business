package repository

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/financialclose-service/internal/fcldb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func TestFinancialCloseRepository_EmptyScopeFailsClosed(t *testing.T) {
	repo := NewFinancialCloseRepository(&platform.DB{})
	ctx := context.Background()
	id := uuid.New()

	cases := []struct {
		name string
		call func() error
	}{
		{"CreateTemplate", func() error { _, err := repo.CreateTemplate(ctx, nil, fcldb.CreateChecklistTemplateParams{}, nil); return err }},
		{"ListTemplates", func() error { _, _, err := repo.ListTemplates(ctx, nil, 20, 0); return err }},
		{"CreateClosingRun", func() error { _, err := repo.CreateClosingRun(ctx, nil, fcldb.CreateClosingRunParams{}, nil); return err }},
		{"GetClosingRun", func() error { _, _, err := repo.GetClosingRun(ctx, nil, id); return err }},
		{"ListClosingRuns", func() error { _, _, err := repo.ListClosingRuns(ctx, nil, nil, 20, 0); return err }},
		{"CompleteTask", func() error { _, err := repo.CompleteTask(ctx, nil, id, 1, id); return err }},
		{"RunFXRevaluationAndEmit", func() error { _, err := repo.RunFXRevaluationAndEmit(ctx, nil, id, nil, id); return err }},
		{"TransitionClosingRunAndEmit", func() error { _, err := repo.TransitionClosingRunAndEmit(ctx, nil, id, 1, "Completed", id, id); return err }},
		{"UpsertPeriodStatus", func() error { _, err := repo.UpsertPeriodStatus(ctx, nil, fcldb.UpsertPeriodStatusParams{}); return err }},
		{"ListPeriodStatuses", func() error { _, _, err := repo.ListPeriodStatuses(ctx, nil, 20, 0); return err }},
		{"RequestReopening", func() error { _, err := repo.RequestReopening(ctx, nil, fcldb.CreatePeriodReopeningParams{}); return err }},
		{"ApproveReopeningAndEmit", func() error { _, err := repo.ApproveReopeningAndEmit(ctx, nil, id, 1, id, id); return err }},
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
