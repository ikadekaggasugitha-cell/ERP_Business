// Package repository implements RLS-enforced Budget, Line, Control Policy,
// Commitment persistence, exact *big.Rat availability checks, and outbox relay.
package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/budget-service/internal/budgetdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type BudgetCheckResult struct {
	BudgetID         uuid.UUID `json:"budgetId"`
	TotalBudget      string    `json:"totalBudget"`
	TotalCommitted   string    `json:"totalCommitted"`
	AvailableAmount  string    `json:"availableAmount"`
	RequestedAmount  string    `json:"requestedAmount"`
	ControlType      string    `json:"controlType"`
	Allowed          bool      `json:"allowed"`
	Warning          bool      `json:"warning"`
	RequiresApproval bool      `json:"requiresApproval"`
}

type BudgetRepository struct {
	db *platform.DB
	q  *budgetdb.Queries
}

func NewBudgetRepository(db *platform.DB) *BudgetRepository {
	var q *budgetdb.Queries
	if db != nil && db.Pool != nil {
		q = budgetdb.New(db.Pool)
	}
	return &BudgetRepository{db: db, q: q}
}

func (r *BudgetRepository) withOrgTx(ctx context.Context, scope []uuid.UUID, fn func(pgx.Tx) error) error {
	if len(scope) == 0 {
		return errors.New("org scope must not be empty")
	}
	return r.db.WithOrgScope(ctx, platform.ScopeWithSystemOrg(scope), fn)
}

func (r *BudgetRepository) withTenantWriteTx(ctx context.Context, scope []uuid.UUID, fn func(pgx.Tx) error) error {
	if len(scope) == 0 {
		return errors.New("org scope must not be empty")
	}
	return r.db.WithTenantWriteScope(ctx, scope, fn)
}


func emit(ctx context.Context, q *budgetdb.Queries, aggType, eventType string, id, org, corr uuid.UUID, payload map[string]any) error {
	payload["id"] = id.String()
	payload["organizationId"] = org.String()
	b, _ := json.Marshal(payload)
	return q.InsertOutbox(ctx, budgetdb.InsertOutboxParams{
		AggregateType: aggType, AggregateID: id, EventType: eventType,
		Payload: b, OrganizationID: org, CorrelationID: corr,
	})
}

// EvaluateBudgetPolicy evaluates requested vs available budget using exact *big.Rat math.
func EvaluateBudgetPolicy(budgetID uuid.UUID, totalBudget, totalCommitted, requested *big.Rat, controlType string) BudgetCheckResult {
	avail := new(big.Rat).Sub(totalBudget, totalCommitted)
	exceeded := requested.Cmp(avail) > 0
	if controlType == "" {
		controlType = "HardStop"
	}
	res := BudgetCheckResult{
		BudgetID:        budgetID,
		TotalBudget:     totalBudget.FloatString(4),
		TotalCommitted:  totalCommitted.FloatString(4),
		AvailableAmount: avail.FloatString(4),
		RequestedAmount: requested.FloatString(4),
		ControlType:     controlType,
		Allowed:         true,
	}
	if exceeded {
		switch controlType {
		case "HardStop":
			res.Allowed = false
		case "SoftWarning":
			res.Allowed = true
			res.Warning = true
		case "ApprovalOverride":
			res.Allowed = false
			res.RequiresApproval = true
		}
	}
	return res
}

func (r *BudgetRepository) CreateBudget(ctx context.Context, scope []uuid.UUID, arg budgetdb.CreateBudgetParams) (budgetdb.CreateBudgetRow, error) {
	var out budgetdb.CreateBudgetRow
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateBudget(ctx, arg)
		return e
	})
	return out, httpx.MapDBError(err, "budget code/version already exists")
}

func (r *BudgetRepository) GetBudget(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (budgetdb.BudBudget, []budgetdb.BudBudgetLine, error) {
	var b budgetdb.BudBudget
	var lines []budgetdb.BudBudgetLine
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		b, e = q.GetBudget(ctx, id)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("budget not found")
		}
		if e != nil {
			return e
		}
		lines, e = q.ListBudgetLines(ctx, id)
		return e
	})
	return b, lines, err
}

func (r *BudgetRepository) ListBudgets(ctx context.Context, scope []uuid.UUID, status *string, limit, offset int32) ([]budgetdb.BudBudget, int64, error) {
	var rows []budgetdb.BudBudget
	var total int64
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if total, e = q.CountBudgets(ctx, status); e != nil {
			return e
		}
		rows, e = q.ListBudgets(ctx, budgetdb.ListBudgetsParams{Status: status, Limit: limit, Offset: offset})
		return e
	})
	return rows, total, err
}

func (r *BudgetRepository) DeleteDraftBudget(ctx context.Context, scope []uuid.UUID, arg budgetdb.DeleteDraftBudgetParams) error {
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		b, e := q.GetBudget(ctx, arg.ID)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("budget not found")
		}
		if e != nil {
			return e
		}
		if b.Status != "Draft" {
			return httpx.Conflict("INVALID_STATE", "only Draft budget can be deleted")
		}
		n, e := q.DeleteDraftBudget(ctx, arg)
		if e != nil {
			return e
		}
		if n == 0 {
			return httpx.Conflict("STALE_ROW_VERSION", "rowVersion mismatch")
		}
		return nil
	})
	return httpx.MapDBError(err, "")
}

func (r *BudgetRepository) TransitionBudgetAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVer int32, targetStatus string, actor, corr uuid.UUID) (int32, error) {
	var newVer int32
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		b, e := q.GetBudget(ctx, id)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("budget not found")
		}
		if e != nil {
			return e
		}
		valid := (targetStatus == "Submitted" && b.Status == "Draft") ||
			(targetStatus == "Approved" && (b.Status == "Draft" || b.Status == "Submitted")) ||
			(targetStatus == "Closed" && b.Status == "Approved")
		if !valid {
			return httpx.Conflict("INVALID_STATE", fmt.Sprintf("cannot transition budget from %s to %s", b.Status, targetStatus))
		}
		active := targetStatus == "Approved"
		if active {
			if _, e = tx.Exec(ctx, `
				UPDATE bud.budget
				SET is_active = FALSE, updated_by = $4
				WHERE organization_id = $1 AND financial_organization_ref = $2 AND fiscal_year_ref = $3
				  AND id <> $5 AND is_active = TRUE AND deleted_at IS NULL
			`, b.OrganizationID, b.FinancialOrganizationRef, b.FiscalYearRef, actor, b.ID); e != nil {
				return e
			}
		}
		newVer, e = q.TransitionBudget(ctx, budgetdb.TransitionBudgetParams{
			ID: id, RowVersion: rowVer, Status: targetStatus, IsActive: active, UpdatedBy: &actor,
		})
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.Conflict("STALE_ROW_VERSION", "rowVersion mismatch")
		}
		if e != nil {
			return e
		}
		if targetStatus == "Approved" {
			return emit(ctx, q, "Budget", "budget.approved", b.ID, b.OrganizationID, corr, map[string]any{
				"code": b.Code, "version": b.Version, "status": targetStatus,
			})
		}
		return nil
	})
	return newVer, httpx.MapDBError(err, "")
}

func (r *BudgetRepository) AddBudgetLine(ctx context.Context, scope []uuid.UUID, arg budgetdb.CreateBudgetLineParams) (budgetdb.CreateBudgetLineRow, error) {
	var out budgetdb.CreateBudgetLineRow
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateBudgetLine(ctx, arg)
		return e
	})
	return out, httpx.MapDBError(err, "")
}

func (r *BudgetRepository) DrainAndPublish(ctx context.Context, limit int32, pub *eventbus.Publisher) (int, error) {
	return eventbus.DrainOutbox(ctx, r.db.Pool, pub, func(ctx context.Context, tx pgx.Tx) ([]eventbus.OutboxItem, error) {
		q := r.q.WithTx(tx)
		rows, err := q.DrainOutbox(ctx, limit)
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
					return q.MarkOutboxPublished(ctx, budgetdb.MarkOutboxPublishedParams{ID: row.ID, CreatedAt: row.CreatedAt})
				},
			}
		}
		return items, nil
	})
}
