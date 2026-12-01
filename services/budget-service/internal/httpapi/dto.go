package httpapi

import (
	"github.com/sinergiinvestasiproperti/erp/services/budget-service/internal/budgetdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func budgetDTO(b budgetdb.BudBudget) map[string]any {
	return map[string]any{
		"id":                       b.ID,
		"organizationId":           b.OrganizationID,
		"code":                     b.Code,
		"name":                     b.Name,
		"financialOrganizationRef": b.FinancialOrganizationRef,
		"fiscalYearRef":            b.FiscalYearRef,
		"version":                  b.Version,
		"status":                   b.Status,
		"isActive":                 b.IsActive,
		"rowVersion":               b.RowVersion,
	}
}

func budgetLineDTO(l budgetdb.BudBudgetLine) map[string]any {
	return map[string]any{
		"id":             l.ID,
		"organizationId": l.OrganizationID,
		"budgetId":       l.BudgetID,
		"accountRef":     l.AccountRef,
		"costCenterRef":  l.CostCenterRef,
		"projectRef":     l.ProjectRef,
		"periodNo":       l.PeriodNo,
		"budgetAmount":   platform.FormatNumeric(l.BudgetAmount, 4),
		"rowVersion":     l.RowVersion,
	}
}

func policyDTO(p budgetdb.BudBudgetControlPolicy) map[string]any {
	return map[string]any{
		"id":              p.ID,
		"organizationId":  p.OrganizationID,
		"accountRef":      p.AccountRef,
		"transactionType": p.TransactionType,
		"controlType":     p.ControlType,
		"isSystem":        p.OrganizationID == platform.SystemOrgID,
		"rowVersion":      p.RowVersion,
	}
}

func commitmentDTO(c budgetdb.BudBudgetCommitment) map[string]any {
	return map[string]any{
		"id":                c.ID,
		"organizationId":    c.OrganizationID,
		"budgetId":          c.BudgetID,
		"sourceDocumentRef": c.SourceDocumentRef,
		"committedAmount":   platform.FormatNumeric(c.CommittedAmount, 4),
		"status":            c.Status,
		"rowVersion":        c.RowVersion,
	}
}
