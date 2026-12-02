package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/crm-service/internal/crmdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (r *CRMRepository) CreateSegment(ctx context.Context, scope []uuid.UUID, arg crmdb.CreateCustomerSegmentParams) (crmdb.CreateCustomerSegmentRow, error) {
	var out crmdb.CreateCustomerSegmentRow
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateCustomerSegment(ctx, arg)
		return e
	})
	return out, httpx.MapDBError(err, "segment code already exists")
}

func (r *CRMRepository) ListSegments(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]crmdb.CrmCustomerSegment, int64, error) {
	var rows []crmdb.CrmCustomerSegment
	var total int64
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if total, e = q.CountCustomerSegments(ctx); e != nil {
			return e
		}
		rows, e = q.ListCustomerSegments(ctx, crmdb.ListCustomerSegmentsParams{Limit: limit, Offset: offset})
		return e
	})
	return rows, total, err
}

func (r *CRMRepository) UpdateSegment(ctx context.Context, scope []uuid.UUID, arg crmdb.UpdateCustomerSegmentParams) (int32, error) {
	var next int32
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		cur, e := q.GetCustomerSegment(ctx, arg.ID)
		if e != nil {
			return httpx.NotFound("segment not found")
		}
		if cur.OrganizationID == platform.SystemOrgID {
			return httpx.Forbidden("system customer segment is read-only")
		}
		next, e = q.UpdateCustomerSegment(ctx, arg)
		return e
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, httpx.Conflict("VERSION_CONFLICT", "segment not found or version mismatch")
	}
	return next, err
}

func (r *CRMRepository) DeleteSegment(ctx context.Context, scope []uuid.UUID, id, actor uuid.UUID, version int32) error {
	var n int64
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		cur, e := q.GetCustomerSegment(ctx, id)
		if e != nil {
			return httpx.NotFound("segment not found")
		}
		if cur.OrganizationID == platform.SystemOrgID {
			return httpx.Forbidden("system customer segment cannot be deleted")
		}
		n, e = q.SoftDeleteCustomerSegment(ctx, crmdb.SoftDeleteCustomerSegmentParams{ID: id, UpdatedBy: &actor, RowVersion: version})
		return e
	})
	if err != nil {
		return httpx.MapDBError(err, "cannot delete segment")
	}
	if n == 0 {
		return httpx.Conflict("VERSION_CONFLICT", "segment not found or version mismatch")
	}
	return nil
}

func (r *CRMRepository) CreateInteraction(ctx context.Context, scope []uuid.UUID, arg crmdb.CreateInteractionParams) (crmdb.CreateInteractionRow, error) {
	var out crmdb.CreateInteractionRow
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateInteraction(ctx, arg)
		return e
	})
	return out, httpx.MapDBError(err, "failed to create interaction")
}

func (r *CRMRepository) ListInteractions(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]crmdb.CrmInteraction, int64, error) {
	var rows []crmdb.CrmInteraction
	var total int64
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if total, e = q.CountInteractions(ctx); e != nil {
			return e
		}
		rows, e = q.ListInteractions(ctx, crmdb.ListInteractionsParams{Limit: limit, Offset: offset})
		return e
	})
	return rows, total, err
}

func (r *CRMRepository) CreateSupportCase(ctx context.Context, scope []uuid.UUID, arg crmdb.CreateSupportCaseParams) (crmdb.CreateSupportCaseRow, error) {
	var out crmdb.CreateSupportCaseRow
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateSupportCase(ctx, arg)
		return e
	})
	return out, httpx.MapDBError(err, "support case number already exists")
}

func (r *CRMRepository) GetSupportCase(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (crmdb.CrmSupportCase, error) {
	var out crmdb.CrmSupportCase
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetSupportCase(ctx, id)
		return e
	})
	return out, httpx.MapDBError(err, "support case not found")
}

func (r *CRMRepository) ListSupportCases(ctx context.Context, scope []uuid.UUID, status *string, limit, offset int32) ([]crmdb.CrmSupportCase, int64, error) {
	var rows []crmdb.CrmSupportCase
	var total int64
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if total, e = q.CountSupportCases(ctx, status); e != nil {
			return e
		}
		rows, e = q.ListSupportCases(ctx, crmdb.ListSupportCasesParams{Limit: limit, Offset: offset, Status: status})
		return e
	})
	return rows, total, err
}

func (r *CRMRepository) EscalateSupportCase(ctx context.Context, scope []uuid.UUID, id, actor uuid.UUID, version int32) (int32, error) {
	var next int32
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		next, e = r.q.WithTx(tx).EscalateSupportCase(ctx, crmdb.EscalateSupportCaseParams{ID: id, UpdatedBy: &actor, RowVersion: version})
		return e
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, httpx.Conflict("INVALID_STATE", "support case must be Open with matching rowVersion")
	}
	return next, err
}

func (r *CRMRepository) ResolveSupportCase(ctx context.Context, scope []uuid.UUID, id, actor uuid.UUID, version int32, resolution *string) (int32, error) {
	var next int32
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		next, e = r.q.WithTx(tx).ResolveSupportCase(ctx, crmdb.ResolveSupportCaseParams{ID: id, Resolution: resolution, UpdatedBy: &actor, RowVersion: version})
		return e
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, httpx.Conflict("INVALID_STATE", "support case must be Open or Escalated with matching rowVersion")
	}
	return next, err
}

func (r *CRMRepository) CloseSupportCase(ctx context.Context, scope []uuid.UUID, id, actor uuid.UUID, version int32) (int32, error) {
	var next int32
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		next, e = r.q.WithTx(tx).CloseSupportCase(ctx, crmdb.CloseSupportCaseParams{ID: id, UpdatedBy: &actor, RowVersion: version})
		return e
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, httpx.Conflict("INVALID_STATE", "support case must be Resolved with matching rowVersion")
	}
	return next, err
}

func (r *CRMRepository) CreateActivityTask(ctx context.Context, scope []uuid.UUID, arg crmdb.CreateActivityTaskParams) (crmdb.CreateActivityTaskRow, error) {
	var out crmdb.CreateActivityTaskRow
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateActivityTask(ctx, arg)
		return e
	})
	return out, httpx.MapDBError(err, "failed to create activity task")
}

func (r *CRMRepository) ListActivityTasks(ctx context.Context, scope []uuid.UUID, status *string, limit, offset int32) ([]crmdb.CrmActivityTask, int64, error) {
	var rows []crmdb.CrmActivityTask
	var total int64
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if total, e = q.CountActivityTasks(ctx, status); e != nil {
			return e
		}
		rows, e = q.ListActivityTasks(ctx, crmdb.ListActivityTasksParams{Limit: limit, Offset: offset, Status: status})
		return e
	})
	return rows, total, err
}

func (r *CRMRepository) CompleteActivityTask(ctx context.Context, scope []uuid.UUID, id, actor uuid.UUID, version int32) (int32, error) {
	var next int32
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		next, e = r.q.WithTx(tx).CompleteActivityTask(ctx, crmdb.CompleteActivityTaskParams{ID: id, UpdatedBy: &actor, RowVersion: version})
		return e
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, httpx.Conflict("INVALID_STATE", "activity task must be Pending with matching rowVersion")
	}
	return next, err
}
