package repository

import (
	"context"
	"errors"
	"math/big"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/budget-service/internal/budgetdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (r *BudgetRepository) CreatePolicy(ctx context.Context, scope []uuid.UUID, arg budgetdb.CreateBudgetPolicyParams) (budgetdb.CreateBudgetPolicyRow, error) {
	var out budgetdb.CreateBudgetPolicyRow
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateBudgetPolicy(ctx, arg)
		return e
	})
	return out, httpx.MapDBError(err, "")
}

func (r *BudgetRepository) ListPolicies(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]budgetdb.BudBudgetControlPolicy, int64, error) {
	var rows []budgetdb.BudBudgetControlPolicy
	var total int64
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if total, e = q.CountBudgetPolicies(ctx); e != nil {
			return e
		}
		rows, e = q.ListBudgetPolicies(ctx, budgetdb.ListBudgetPoliciesParams{Limit: limit, Offset: offset})
		return e
	})
	return rows, total, err
}

func (r *BudgetRepository) CheckAvailability(ctx context.Context, scope []uuid.UUID, budgetID uuid.UUID, accountRef *uuid.UUID, periodNo *int32, txType *string, requested *big.Rat) (BudgetCheckResult, error) {
	var res BudgetCheckResult
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		b, e := q.GetBudget(ctx, budgetID)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("budget not found")
		}
		if e != nil {
			return e
		}
		totBud, e := q.SumBudgetLines(ctx, budgetdb.SumBudgetLinesParams{BudgetID: b.ID, AccountRef: accountRef, PeriodNo: periodNo})
		if e != nil {
			return e
		}
		totCom, e := q.SumActiveCommitments(ctx, b.ID)
		if e != nil {
			return e
		}
		ctrl, ce := q.ResolveBudgetControlType(ctx, budgetdb.ResolveBudgetControlTypeParams{
			OrganizationID: b.OrganizationID, AccountRef: accountRef, TransactionType: txType,
		})
		if ce != nil && !errors.Is(ce, pgx.ErrNoRows) {
			return ce
		}
		res = EvaluateBudgetPolicy(b.ID, platform.NumericToRat(totBud), platform.NumericToRat(totCom), requested, ctrl)
		return nil
	})
	return res, err
}

func (r *BudgetRepository) ListCommitments(ctx context.Context, scope []uuid.UUID, budgetID *uuid.UUID, limit, offset int32) ([]budgetdb.BudBudgetCommitment, int64, error) {
	var rows []budgetdb.BudBudgetCommitment
	var total int64
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if total, e = q.CountBudgetCommitments(ctx, budgetID); e != nil {
			return e
		}
		rows, e = q.ListBudgetCommitments(ctx, budgetdb.ListBudgetCommitmentsParams{
			BudgetID: budgetID, Limit: limit, Offset: offset,
		})
		return e
	})
	return rows, total, err
}

func (r *BudgetRepository) CreateCommitmentAndEmit(ctx context.Context, scope []uuid.UUID, arg budgetdb.CreateBudgetCommitmentParams, corr uuid.UUID) (budgetdb.CreateBudgetCommitmentRow, error) {
	var out budgetdb.CreateBudgetCommitmentRow
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		b, e := q.GetBudget(ctx, arg.BudgetID)
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.NotFound("budget not found")
		}
		if e != nil {
			return e
		}
		if b.Status != "Approved" {
			return httpx.Conflict("BUDGET_NOT_APPROVED", "commitments can only be created against Approved budgets")
		}
		totBud, e := q.SumBudgetLines(ctx, budgetdb.SumBudgetLinesParams{BudgetID: b.ID})
		if e != nil {
			return e
		}
		totCom, e := q.SumActiveCommitments(ctx, b.ID)
		if e != nil {
			return e
		}
		if platform.NumericToRat(totBud).Sign() > 0 {
			ctrl, ce := q.ResolveBudgetControlType(ctx, budgetdb.ResolveBudgetControlTypeParams{
				OrganizationID: b.OrganizationID,
			})
			if ce != nil && !errors.Is(ce, pgx.ErrNoRows) {
				return ce
			}
			eval := EvaluateBudgetPolicy(b.ID, platform.NumericToRat(totBud), platform.NumericToRat(totCom), platform.NumericToRat(arg.CommittedAmount), ctrl)
			if !eval.Allowed {
				return httpx.Unprocessable("BUDGET_EXCEEDED", "requested commitment exceeds available budget ("+eval.ControlType+")")
			}
		}
		out, e = q.CreateBudgetCommitment(ctx, arg)
		if e != nil {
			return e
		}
		return emit(ctx, q, "BudgetCommitment", "budget.commitment.created", out.ID, arg.OrganizationID, corr, map[string]any{
			"budgetId": arg.BudgetID.String(), "sourceDocumentRef": arg.SourceDocumentRef,
			"amount": platform.FormatNumeric(arg.CommittedAmount, 4),
		})
	})
	return out, httpx.MapDBError(err, "")
}

func (r *BudgetRepository) TransitionCommitment(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVer int32, status string, actor uuid.UUID) (int32, error) {
	var newVer int32
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		newVer, e = r.q.WithTx(tx).TransitionBudgetCommitment(ctx, budgetdb.TransitionBudgetCommitmentParams{
			ID: id, RowVersion: rowVer, Status: status, UpdatedBy: &actor,
		})
		if errors.Is(e, pgx.ErrNoRows) {
			return httpx.Conflict("STALE_ROW_VERSION", "commitment not Open or rowVersion mismatch")
		}
		return e
	})
	return newVer, httpx.MapDBError(err, "")
}

func (r *BudgetRepository) ConsumePOApproved(ctx context.Context, scope []uuid.UUID, mark budgetdb.MarkEventProcessedParams, orgID, actor, corr uuid.UUID, docRef string, amount pgtype.Numeric) (bool, error) {
	applied := false
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		n, e := q.MarkEventProcessed(ctx, mark)
		if e != nil || n == 0 {
			return e
		}
		b, be := q.GetActiveApprovedBudget(ctx, orgID)
		if errors.Is(be, pgx.ErrNoRows) {
			// No active approved budget configured for this organization yet; record event idempotently.
			applied = true
			return nil
		}
		if be != nil {
			return be
		}
		row, e := q.CreateBudgetCommitment(ctx, budgetdb.CreateBudgetCommitmentParams{
			OrganizationID: orgID, BudgetID: b.ID, SourceDocumentRef: docRef, CommittedAmount: amount, CreatedBy: actor,
		})
		if e != nil {
			return e
		}
		if e = emit(ctx, q, "BudgetCommitment", "budget.commitment.created", row.ID, orgID, corr, map[string]any{
			"budgetId": b.ID.String(), "sourceDocumentRef": docRef, "amount": platform.FormatNumeric(amount, 4),
		}); e != nil {
			return e
		}
		applied = true
		return nil
	})
	return applied, err
}

func (r *BudgetRepository) ConsumeAPInvoiceRecorded(ctx context.Context, scope []uuid.UUID, mark budgetdb.MarkEventProcessedParams, orgID, actor uuid.UUID, sourceRef string) (bool, error) {
	applied := false
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		n, e := q.MarkEventProcessed(ctx, mark)
		if e != nil || n == 0 {
			return e
		}
		if sourceRef != "" {
			if _, e = tx.Exec(ctx, `
				UPDATE bud.budget_commitment
				SET status = 'Consumed', updated_by = $3
				WHERE organization_id = $1 AND source_document_ref = $2 AND status = 'Open' AND deleted_at IS NULL
			`, orgID, sourceRef, actor); e != nil {
				return e
			}
		}
		applied = true
		return nil
	})
	return applied, err
}

func (r *BudgetRepository) ConsumeWorkflowApproved(ctx context.Context, scope []uuid.UUID, mark budgetdb.MarkEventProcessedParams, orgID, actor, corr uuid.UUID, docRef string) (bool, error) {
	applied := false
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		n, e := q.MarkEventProcessed(ctx, mark)
		if e != nil || n == 0 {
			return e
		}
		if docRef != "" {
			var budID uuid.UUID
			var code string
			errScan := tx.QueryRow(ctx, `
				UPDATE bud.budget
				SET status = 'Approved', updated_by = $3
				WHERE organization_id = $1
				  AND (id::text = $2 OR code = $2)
				  AND status IN ('Draft', 'Submitted')
				  AND deleted_at IS NULL
				RETURNING id, code
			`, orgID, docRef, actor).Scan(&budID, &code)
			if errScan == nil {
				if e = emit(ctx, q, "Budget", "budget.approved", budID, orgID, corr, map[string]any{
					"code":   code,
					"status": "Approved",
					"source": "workflow.approval.completed",
				}); e != nil {
					return e
				}
			} else if !errors.Is(errScan, pgx.ErrNoRows) {
				return errScan
			}
		}
		applied = true
		return nil
	})
	return applied, err
}
