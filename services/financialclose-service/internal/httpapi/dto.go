package httpapi

import (
	"github.com/sinergiinvestasiproperti/erp/services/financialclose-service/internal/fcldb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func templateDTO(t fcldb.FclClosingChecklistTemplate) map[string]any {
	return map[string]any{
		"id":                       t.ID,
		"organizationId":           t.OrganizationID,
		"code":                     t.Code,
		"name":                     t.Name,
		"financialOrganizationRef": t.FinancialOrganizationRef,
		"isSystem":                 t.OrganizationID == platform.SystemOrgID,
		"rowVersion":               t.RowVersion,
	}
}

func runDTO(r fcldb.FclClosingRun) map[string]any {
	return map[string]any{
		"id":                       r.ID,
		"organizationId":           r.OrganizationID,
		"financialOrganizationRef": r.FinancialOrganizationRef,
		"fiscalPeriodRef":          r.FiscalPeriodRef,
		"runType":                  r.RunType,
		"status":                   r.Status,
		"closedAt":                 platform.FormatOptionalTimestamp(r.ClosedAt),
		"closedBy":                 r.ClosedBy,
		"rowVersion":               r.RowVersion,
	}
}

func taskDTO(t fcldb.FclClosingTask) map[string]any {
	return map[string]any{
		"id":             t.ID,
		"organizationId": t.OrganizationID,
		"closingRunId":   t.ClosingRunID,
		"taskName":       t.TaskName,
		"isMandatory":    t.IsMandatory,
		"assigneeRef":    t.AssigneeRef,
		"status":         t.Status,
		"completedAt":    platform.FormatOptionalTimestamp(t.CompletedAt),
		"rowVersion":     t.RowVersion,
	}
}

func periodStatusDTO(p fcldb.FclPeriodStatus) map[string]any {
	return map[string]any{
		"id":                       p.ID,
		"organizationId":           p.OrganizationID,
		"financialOrganizationRef": p.FinancialOrganizationRef,
		"fiscalPeriodRef":          p.FiscalPeriodRef,
		"module":                   p.Module,
		"status":                   p.Status,
		"rowVersion":               p.RowVersion,
	}
}

func reopeningDTO(rp fcldb.FclPeriodReopening) map[string]any {
	return map[string]any{
		"id":                       rp.ID,
		"organizationId":           rp.OrganizationID,
		"financialOrganizationRef": rp.FinancialOrganizationRef,
		"fiscalPeriodRef":          rp.FiscalPeriodRef,
		"requestedBy":              rp.RequestedBy,
		"approvedBy":               rp.ApprovedBy,
		"reason":                   rp.Reason,
		"reopenedAt":               platform.FormatOptionalTimestamp(rp.ReopenedAt),
		"rowVersion":               rp.RowVersion,
	}
}
