// Package repository implements RLS-enforced Project Management persistence
// (projects, WBS hierarchy with cycle detection, budgets, costs, progress,
// billings, change orders, and transactional outbox).
package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/project-service/internal/prjdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type ProjectRepository struct {
	db *platform.DB
	q  *prjdb.Queries
}

func NewProjectRepository(db *platform.DB) *ProjectRepository {
	var q *prjdb.Queries
	if db != nil && db.Pool != nil {
		q = prjdb.New(db.Pool)
	}
	return &ProjectRepository{db: db, q: q}
}

func (r *ProjectRepository) withOrgTx(ctx context.Context, scope []uuid.UUID, fn func(pgx.Tx) error) error {
	if len(scope) == 0 {
		return errors.New("org scope must not be empty")
	}
	return r.db.WithOrgScope(ctx, platform.ScopeWithSystemOrg(scope), fn)
}

func (r *ProjectRepository) withTenantWriteTx(ctx context.Context, scope []uuid.UUID, fn func(pgx.Tx) error) error {
	if len(scope) == 0 {
		return errors.New("org scope must not be empty")
	}
	return r.db.WithTenantWriteScope(ctx, scope, fn)
}


func emit(ctx context.Context, q *prjdb.Queries, aggType, eventType string, id, org, corr uuid.UUID, payload map[string]any) error {
	payload["id"] = id.String()
	payload["organizationId"] = org.String()
	b, _ := json.Marshal(payload)
	return q.InsertOutbox(ctx, prjdb.InsertOutboxParams{
		AggregateType: aggType, AggregateID: id, EventType: eventType,
		Payload: b, OrganizationID: org, CorrelationID: corr,
	})
}

func (r *ProjectRepository) CreateProject(ctx context.Context, scope []uuid.UUID, arg prjdb.CreateProjectParams) (prjdb.CreateProjectRow, error) {
	var out prjdb.CreateProjectRow
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateProject(ctx, arg)
		return e
	})
	return out, httpx.MapDBError(err, "project code already exists")
}

func (r *ProjectRepository) GetProject(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (prjdb.PrjProject, error) {
	var out prjdb.PrjProject
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetProject(ctx, id)
		return e
	})
	return out, httpx.MapDBError(err, "project not found")
}

func (r *ProjectRepository) ListProjects(ctx context.Context, scope []uuid.UUID, status *string, limit, offset int32) ([]prjdb.PrjProject, int64, error) {
	var rows []prjdb.PrjProject
	var total int64
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if total, e = q.CountProjects(ctx, status); e != nil {
			return e
		}
		rows, e = q.ListProjects(ctx, prjdb.ListProjectsParams{Limit: limit, Offset: offset, Status: status})
		return e
	})
	return rows, total, err
}

func (r *ProjectRepository) UpdateProject(ctx context.Context, scope []uuid.UUID, arg prjdb.UpdateProjectParams) (int32, error) {
	var next int32
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		cur, e := q.GetProject(ctx, arg.ID)
		if e != nil {
			return httpx.NotFound("project not found")
		}
		if cur.OrganizationID == platform.SystemOrgID {
			return httpx.Forbidden("system project template is read-only")
		}
		next, e = q.UpdateProject(ctx, arg)
		return e
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, httpx.Conflict("VERSION_CONFLICT", "project not found or version mismatch")
	}
	return next, httpx.MapDBError(err, "project update conflict")
}

func (r *ProjectRepository) TransitionProject(ctx context.Context, scope []uuid.UUID, id, actor uuid.UUID, version int32, fromStatus, toStatus string) (int32, error) {
	var next int32
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		cur, e := q.GetProject(ctx, id)
		if e != nil {
			return httpx.NotFound("project not found")
		}
		if cur.OrganizationID == platform.SystemOrgID {
			return httpx.Forbidden("system project template is read-only")
		}
		next, e = q.TransitionProjectStatus(ctx, prjdb.TransitionProjectStatusParams{
			ID: id, Status: toStatus, UpdatedBy: &actor, RowVersion: version, Status_2: fromStatus,
		})
		return e
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, httpx.Conflict("INVALID_STATE", fmt.Sprintf("project must be %s with matching rowVersion", fromStatus))
	}
	return next, httpx.MapDBError(err, "project transition failed")
}

func (r *ProjectRepository) DeleteProject(ctx context.Context, scope []uuid.UUID, id, actor uuid.UUID, version int32) error {
	var n int64
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		cur, e := q.GetProject(ctx, id)
		if e != nil {
			return httpx.NotFound("project not found")
		}
		if cur.OrganizationID == platform.SystemOrgID {
			return httpx.Forbidden("system project template cannot be deleted")
		}
		n, e = q.SoftDeleteProject(ctx, prjdb.SoftDeleteProjectParams{ID: id, UpdatedBy: &actor, RowVersion: version})
		return e
	})
	if err != nil {
		return httpx.MapDBError(err, "cannot delete project")
	}
	if n == 0 {
		return httpx.Conflict("INVALID_STATE", "only Draft project with matching rowVersion can be deleted")
	}
	return nil
}

func (r *ProjectRepository) DrainAndPublish(ctx context.Context, batch int32, pub *eventbus.Publisher) (int, error) {
	return eventbus.DrainOutbox(ctx, r.db.Pool, pub, func(ctx context.Context, tx pgx.Tx) ([]eventbus.OutboxItem, error) {
		q := r.q.WithTx(tx)
		rows, err := q.ClaimUnpublishedOutbox(ctx, batch)
		if err != nil {
			return nil, err
		}
		items := make([]eventbus.OutboxItem, len(rows))
		for i, row := range rows {
			items[i] = eventbus.OutboxItem{
				Envelope: eventbus.Envelope{
					EventID:        row.ID.String(),
					EventType:      row.EventType,
					AggregateType:  row.AggregateType,
					AggregateID:    row.AggregateID.String(),
					OccurredAt:     row.CreatedAt.Time,
					CorrelationID:  row.CorrelationID.String(),
					OrganizationID: row.OrganizationID.String(),
					SchemaVersion:  "v1",
					Data:           row.Payload,
				},
				Mark: func(ctx context.Context) error {
					return q.MarkOutboxPublished(ctx, prjdb.MarkOutboxPublishedParams{ID: row.ID, CreatedAt: row.CreatedAt})
				},
			}
		}
		return items, nil
	})
}
