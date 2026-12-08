package repository

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/hr-service/internal/hrdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type ExpenseClaimDTO struct {
	ID             uuid.UUID  `json:"id"`
	OrganizationID uuid.UUID  `json:"organizationId"`
	ClaimNo        string     `json:"claimNo"`
	EmployeeID     uuid.UUID  `json:"employeeId"`
	ClaimDate      string     `json:"claimDate"`
	Category       string     `json:"category"`
	Description    string     `json:"description"`
	Amount         string     `json:"amount"`
	CurrencyCode   string     `json:"currencyCode"`
	ReceiptRef     string     `json:"receiptRef,omitempty"`
	Status         string     `json:"status"`
	ApprovedBy     *uuid.UUID `json:"approvedBy,omitempty"`
	CreatedBy      uuid.UUID  `json:"createdBy"`
	CreatedAt      string     `json:"createdAt"`
	RowVersion     int32      `json:"rowVersion"`
}

func toExpenseDTO(row hrdb.CreateExpenseClaimRow) ExpenseClaimDTO {
	return ExpenseClaimDTO{
		ID:             row.ID,
		OrganizationID: row.OrganizationID,
		ClaimNo:        row.ClaimNo,
		EmployeeID:     row.EmployeeID,
		ClaimDate:      platform.FormatDate(row.ClaimDate),
		Category:       row.Category,
		Description:    row.Description,
		Amount:         platform.FormatNumeric(row.Amount, 4),
		CurrencyCode:   row.CurrencyCode,
		ReceiptRef:     derefStr(row.ReceiptRef),
		Status:         row.Status,
		ApprovedBy:     row.ApprovedBy,
		CreatedBy:      row.CreatedBy,
		CreatedAt:      formatTS(row.CreatedAt),
		RowVersion:     row.RowVersion,
	}
}

func (r *EmployeeRepository) CreateExpenseClaim(ctx context.Context, scope []uuid.UUID, in hrdb.CreateExpenseClaimParams) (ExpenseClaimDTO, error) {
	var out ExpenseClaimDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		if _, e := qt.GetEmployee(ctx, in.EmployeeID); e != nil {
			if errors.Is(e, pgx.ErrNoRows) {
				return httpx.NotFound("employee tidak ditemukan")
			}
			return httpx.MapDBError(e, "")
		}
		row, e := qt.CreateExpenseClaim(ctx, in)
		if e != nil {
			return httpx.MapDBError(e, "")
		}
		out = toExpenseDTO(row)
		return nil
	})
	return out, err
}

func (r *EmployeeRepository) ListExpenseClaims(ctx context.Context, scope []uuid.UUID, arg hrdb.ListExpenseClaimsParams) ([]ExpenseClaimDTO, int64, error) {
	var out []ExpenseClaimDTO
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		rows, e := qt.ListExpenseClaims(ctx, arg)
		if e != nil {
			return httpx.MapDBError(e, "")
		}
		total, e = qt.CountExpenseClaims(ctx, hrdb.CountExpenseClaimsParams{
			Status:     arg.Status,
			EmployeeID: arg.EmployeeID,
		})
		if e != nil {
			return httpx.MapDBError(e, "")
		}
		out = make([]ExpenseClaimDTO, 0, len(rows))
		for _, row := range rows {
			out = append(out, toExpenseDTO(hrdb.CreateExpenseClaimRow(row)))
		}
		return nil
	})
	return out, total, err
}

func (r *EmployeeRepository) transitionExpenseClaim(
	ctx context.Context,
	scope []uuid.UUID,
	id uuid.UUID,
	fromStatus, toStatus string,
	approver *uuid.UUID,
	actor uuid.UUID,
	corrID *uuid.UUID,
) (ExpenseClaimDTO, error) {
	var out ExpenseClaimDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		cur, e := qt.GetExpenseClaim(ctx, id)
		if e != nil {
			if errors.Is(e, pgx.ErrNoRows) {
				return httpx.NotFound("expense claim tidak ditemukan")
			}
			return httpx.MapDBError(e, "")
		}
		if cur.Status != fromStatus {
			return httpx.Conflict("INVALID_STATE", "status expense claim tidak valid untuk transisi ini")
		}
		row, e := qt.UpdateExpenseClaimStatus(ctx, hrdb.UpdateExpenseClaimStatusParams{
			ID:         id,
			Status:     fromStatus,
			Status_2:   toStatus,
			ApprovedBy: approver,
			UpdatedBy:  &actor,
		})
		if e != nil {
			if errors.Is(e, pgx.ErrNoRows) {
				return httpx.Conflict("INVALID_STATE", "status expense claim sudah berubah")
			}
			return httpx.MapDBError(e, "")
		}
		if toStatus == "Reimbursed" && corrID != nil {
			payload, _ := json.Marshal(map[string]any{
				"expenseClaimId": row.ID.String(),
				"claimNo":        row.ClaimNo,
				"employeeId":     row.EmployeeID.String(),
				"amount":         platform.FormatNumeric(row.Amount, 4),
				"currencyCode":   row.CurrencyCode,
			})
			if e := qt.InsertOutbox(ctx, hrdb.InsertOutboxParams{
				AggregateType:  "ExpenseClaim",
				AggregateID:    row.ID,
				EventType:      "hr.expense.reimbursed",
				Payload:        payload,
				OrganizationID: row.OrganizationID,
				CorrelationID:  *corrID,
			}); e != nil {
				return e
			}
		}
		out = toExpenseDTO(hrdb.CreateExpenseClaimRow(row))
		return nil
	})
	return out, err
}

func (r *EmployeeRepository) ApproveExpenseClaim(ctx context.Context, scope []uuid.UUID, id, approver uuid.UUID) (ExpenseClaimDTO, error) {
	return r.transitionExpenseClaim(ctx, scope, id, "Submitted", "Approved", &approver, approver, nil)
}

func (r *EmployeeRepository) RejectExpenseClaim(ctx context.Context, scope []uuid.UUID, id, actor uuid.UUID) (ExpenseClaimDTO, error) {
	return r.transitionExpenseClaim(ctx, scope, id, "Submitted", "Rejected", nil, actor, nil)
}

func (r *EmployeeRepository) ReimburseExpenseClaim(ctx context.Context, scope []uuid.UUID, id, actor, corrID uuid.UUID) (ExpenseClaimDTO, error) {
	return r.transitionExpenseClaim(ctx, scope, id, "Approved", "Reimbursed", nil, actor, &corrID)
}
