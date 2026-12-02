package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/project-service/internal/prjdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (r *ProjectRepository) CreateBilling(ctx context.Context, scope []uuid.UUID, arg prjdb.CreateProjectBillingParams) (prjdb.CreateProjectBillingRow, error) {
	var out prjdb.CreateProjectBillingRow
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		if _, e := r.q.WithTx(tx).GetProject(ctx, arg.ProjectID); e != nil {
			return httpx.NotFound("project not found")
		}
		var e error
		out, e = r.q.WithTx(tx).CreateProjectBilling(ctx, arg)
		return e
	})
	return out, httpx.MapDBError(err, "failed to create project billing")
}

func (r *ProjectRepository) ListBillings(ctx context.Context, scope []uuid.UUID, projectID *uuid.UUID, limit, offset int32) ([]prjdb.PrjProjectBilling, int64, error) {
	var rows []prjdb.PrjProjectBilling
	var total int64
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if total, e = q.CountProjectBillings(ctx, projectID); e != nil {
			return e
		}
		rows, e = q.ListProjectBillings(ctx, prjdb.ListProjectBillingsParams{Limit: limit, Offset: offset, ProjectID: projectID})
		return e
	})
	return rows, total, err
}

func (r *ProjectRepository) ApproveBillingAndEmit(ctx context.Context, scope []uuid.UUID, id, org, actor, corr uuid.UUID, version int32, customerID *uuid.UUID, arRef *string) (int32, string, error) {
	var next int32
	var invoiceRef string
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		billing, e := q.GetProjectBilling(ctx, id)
		if e != nil {
			return httpx.NotFound("project billing not found")
		}
		if billing.Status != "Draft" {
			return httpx.Conflict("INVALID_STATE", "only Draft billing can be approved")
		}
		proj, e := q.GetProject(ctx, billing.ProjectID)
		if e != nil {
			return httpx.NotFound("project not found")
		}
		if arRef != nil && *arRef != "" {
			invoiceRef = *arRef
		} else if billing.ArInvoiceRef != nil && *billing.ArInvoiceRef != "" {
			invoiceRef = *billing.ArInvoiceRef
		} else {
			invoiceRef = fmt.Sprintf("PB-%s-%s", proj.Code, id.String()[:8])
		}
		next, e = q.InvoiceProjectBilling(ctx, prjdb.InvoiceProjectBillingParams{
			ID: id, ArInvoiceRef: &invoiceRef, UpdatedBy: &actor, RowVersion: version,
		})
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.Conflict("VERSION_CONFLICT", "project billing version mismatch")
		}
		if e != nil {
			return e
		}
		payload := map[string]any{
			"billingId":    id.String(),
			"projectId":    proj.ID.String(),
			"projectCode":  proj.Code,
			"billingType":  billing.BillingType,
			"amount":       platform.FormatNumeric(billing.Amount, 4),
			"currencyCode": proj.CurrencyCode,
			"arInvoiceRef": invoiceRef,
		}
		if customerID != nil {
			payload["customerId"] = customerID.String()
		}
		return emit(ctx, q, "ProjectBilling", "project.billing.approved", id, org, corr, payload)
	})
	return next, invoiceRef, err
}

func (r *ProjectRepository) CreateChangeOrder(ctx context.Context, scope []uuid.UUID, arg prjdb.CreateChangeOrderParams) (prjdb.CreateChangeOrderRow, error) {
	var out prjdb.CreateChangeOrderRow
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateChangeOrder(ctx, arg)
		return e
	})
	return out, httpx.MapDBError(err, "failed to create change order")
}

func (r *ProjectRepository) ListChangeOrders(ctx context.Context, scope []uuid.UUID, projectID uuid.UUID) ([]prjdb.PrjChangeOrder, error) {
	var rows []prjdb.PrjChangeOrder
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		rows, e = r.q.WithTx(tx).ListChangeOrders(ctx, projectID)
		return e
	})
	return rows, err
}

func (r *ProjectRepository) DecideChangeOrder(ctx context.Context, scope []uuid.UUID, id, actor uuid.UUID, version int32, status string) (int32, error) {
	var next int32
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		co, e := q.GetChangeOrder(ctx, id)
		if e != nil {
			return httpx.NotFound("change order not found")
		}
		next, e = q.DecideChangeOrder(ctx, prjdb.DecideChangeOrderParams{ID: id, Status: status, UpdatedBy: &actor, RowVersion: version})
		if e != nil {
			return e
		}
		if status == "Approved" {
			if co.ScheduleImpactDays != 0 {
				if se := q.ShiftProjectEndDate(ctx, prjdb.ShiftProjectEndDateParams{
					ID: co.ProjectID, Days: co.ScheduleImpactDays, UpdatedBy: &actor,
				}); se != nil {
					return se
				}
			}
			return emit(ctx, q, "ChangeOrder", "project.change_order.approved", id, co.OrganizationID, uuid.New(), map[string]any{
				"changeOrderId":      id.String(),
				"projectId":          co.ProjectID.String(),
				"budgetImpactAmount": platform.FormatNumeric(co.BudgetImpactAmount, 4),
				"scheduleImpactDays": co.ScheduleImpactDays,
			})
		}
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, httpx.Conflict("INVALID_STATE", "change order must be Draft with matching rowVersion")
	}
	return next, err
}
