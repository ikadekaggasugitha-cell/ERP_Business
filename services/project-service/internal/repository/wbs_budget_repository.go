package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/project-service/internal/prjdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (r *ProjectRepository) CreateWBSElement(ctx context.Context, scope []uuid.UUID, arg prjdb.CreateWBSElementParams) (prjdb.CreateWBSElementRow, error) {
	var out prjdb.CreateWBSElementRow
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if _, e := q.GetProject(ctx, arg.ProjectID); e != nil {
			return httpx.NotFound("project not found")
		}
		if arg.ParentID != nil {
			parent, e := q.GetWBSElement(ctx, *arg.ParentID)
			if e != nil {
				return httpx.NotFound("parent WBS element not found")
			}
			if parent.ProjectID != arg.ProjectID {
				return httpx.Unprocessable("PARENT_PROJECT_MISMATCH", "parent WBS element belongs to another project")
			}
			arg.LevelNo = parent.LevelNo + 1
		} else {
			arg.LevelNo = 1
		}
		var e error
		out, e = q.CreateWBSElement(ctx, arg)
		return e
	})
	return out, httpx.MapDBError(err, "WBS code already exists for project")
}

func (r *ProjectRepository) ListWBSElements(ctx context.Context, scope []uuid.UUID, projectID uuid.UUID) ([]prjdb.PrjWbsElement, error) {
	var rows []prjdb.PrjWbsElement
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		rows, e = r.q.WithTx(tx).ListWBSElementsByProject(ctx, projectID)
		return e
	})
	return rows, err
}

func (r *ProjectRepository) UpdateWBSElement(ctx context.Context, scope []uuid.UUID, arg prjdb.UpdateWBSElementParams) (int32, error) {
	var next int32
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		cur, e := q.GetWBSElement(ctx, arg.ID)
		if e != nil {
			return httpx.NotFound("WBS element not found")
		}
		if cur.OrganizationID == platform.SystemOrgID {
			return httpx.Forbidden("system WBS template is read-only")
		}
		if arg.ParentID != nil {
			if *arg.ParentID == arg.ID {
				return httpx.Unprocessable("CYCLE_DETECTED", "WBS element cannot be its own parent")
			}
			visited := map[uuid.UUID]struct{}{arg.ID: {}}
			cursor := arg.ParentID
			var directParentLevel int32
			for step := 0; cursor != nil; step++ {
				if _, seen := visited[*cursor]; seen {
					return httpx.Unprocessable("CYCLE_DETECTED", "WBS hierarchy cycle detected")
				}
				visited[*cursor] = struct{}{}
				p, pe := q.GetWBSElement(ctx, *cursor)
				if pe != nil {
					return httpx.NotFound("parent WBS element not found")
				}
				if p.ProjectID != cur.ProjectID {
					return httpx.Unprocessable("PARENT_PROJECT_MISMATCH", "parent WBS element belongs to another project")
				}
				if step == 0 {
					directParentLevel = p.LevelNo
				}
				cursor = p.ParentID
			}
			arg.LevelNo = directParentLevel + 1
		} else {
			arg.LevelNo = 1
		}
		next, e = q.UpdateWBSElement(ctx, arg)
		return e
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, httpx.Conflict("VERSION_CONFLICT", "WBS element version mismatch")
	}
	return next, httpx.MapDBError(err, "WBS update conflict")
}

func (r *ProjectRepository) DeleteWBSElement(ctx context.Context, scope []uuid.UUID, id, actor uuid.UUID, version int32) error {
	return r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		cur, e := q.GetWBSElement(ctx, id)
		if e != nil {
			return httpx.NotFound("WBS element not found")
		}
		if cur.OrganizationID == platform.SystemOrgID {
			return httpx.Forbidden("system WBS template cannot be deleted")
		}
		children, e := q.CountWBSChildren(ctx, &id)
		if e != nil {
			return e
		}
		if children > 0 {
			return httpx.Conflict("HAS_CHILDREN", "cannot delete WBS element with child elements")
		}
		n, e := q.SoftDeleteWBSElement(ctx, prjdb.SoftDeleteWBSElementParams{ID: id, UpdatedBy: &actor, RowVersion: version})
		if e != nil {
			return httpx.MapDBError(e, "cannot delete WBS element")
		}
		if n == 0 {
			return httpx.Conflict("VERSION_CONFLICT", "WBS element not found or version mismatch")
		}
		return nil
	})
}

func (r *ProjectRepository) CreateBudget(ctx context.Context, scope []uuid.UUID, arg prjdb.CreateProjectBudgetParams) (prjdb.CreateProjectBudgetRow, error) {
	var out prjdb.CreateProjectBudgetRow
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		wbs, e := q.GetWBSElement(ctx, arg.WbsElementID)
		if e != nil {
			return httpx.NotFound("WBS element not found")
		}
		if wbs.ProjectID != arg.ProjectID {
			return httpx.Unprocessable("WBS_PROJECT_MISMATCH", "WBS element does not belong to this project")
		}
		out, e = q.CreateProjectBudget(ctx, arg)
		return e
	})
	return out, httpx.MapDBError(err, "failed to create project budget")
}

func (r *ProjectRepository) ListBudgets(ctx context.Context, scope []uuid.UUID, projectID uuid.UUID) ([]prjdb.PrjProjectBudget, error) {
	var rows []prjdb.PrjProjectBudget
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		rows, e = r.q.WithTx(tx).ListProjectBudgets(ctx, projectID)
		return e
	})
	return rows, err
}

func (r *ProjectRepository) ApproveBudget(ctx context.Context, scope []uuid.UUID, id, actor uuid.UUID, version int32) (int32, error) {
	var next int32
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		next, e = r.q.WithTx(tx).ApproveProjectBudget(ctx, prjdb.ApproveProjectBudgetParams{ID: id, UpdatedBy: &actor, RowVersion: version})
		return e
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, httpx.Conflict("INVALID_STATE", "project budget must be Draft with matching rowVersion")
	}
	return next, err
}

func (r *ProjectRepository) CreateCost(ctx context.Context, scope []uuid.UUID, arg prjdb.CreateProjectCostParams) (prjdb.CreateProjectCostRow, error) {
	var out prjdb.CreateProjectCostRow
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		wbs, e := q.GetWBSElement(ctx, arg.WbsElementID)
		if e != nil {
			return httpx.NotFound("WBS element not found")
		}
		if wbs.ProjectID != arg.ProjectID {
			return httpx.Unprocessable("WBS_PROJECT_MISMATCH", "WBS element does not belong to this project")
		}
		out, e = q.CreateProjectCost(ctx, arg)
		return e
	})
	return out, httpx.MapDBError(err, "failed to record project cost")
}

func (r *ProjectRepository) ListCosts(ctx context.Context, scope []uuid.UUID, projectID uuid.UUID) ([]prjdb.PrjProjectCost, error) {
	var rows []prjdb.PrjProjectCost
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		rows, e = r.q.WithTx(tx).ListProjectCosts(ctx, projectID)
		return e
	})
	return rows, err
}

func (r *ProjectRepository) UpsertProgress(ctx context.Context, scope []uuid.UUID, arg prjdb.UpsertProjectProgressParams) (prjdb.UpsertProjectProgressRow, error) {
	var out prjdb.UpsertProjectProgressRow
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).UpsertProjectProgress(ctx, arg)
		return e
	})
	return out, httpx.MapDBError(err, "failed to record project progress")
}

func (r *ProjectRepository) ListProgress(ctx context.Context, scope []uuid.UUID, wbsID uuid.UUID) ([]prjdb.PrjProjectProgress, error) {
	var rows []prjdb.PrjProjectProgress
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		rows, e = r.q.WithTx(tx).ListProjectProgress(ctx, wbsID)
		return e
	})
	return rows, err
}
