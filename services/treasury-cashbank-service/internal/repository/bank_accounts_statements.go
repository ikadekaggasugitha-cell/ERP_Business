package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/treasury-cashbank-service/internal/treasurydb"
)

func (r *PaymentRepository) CreateBankAccountAndEmit(ctx context.Context, scope []uuid.UUID, arg treasurydb.CreateBankAccountParams, ev treasurydb.InsertOutboxParams) (treasurydb.CreateBankAccountRow, error) {
	var out treasurydb.CreateBankAccountRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if out, e = q.CreateBankAccount(ctx, arg); e != nil {
			return e
		}
		ev.AggregateID = out.ID
		return q.InsertOutbox(ctx, ev)
	})
	return out, err
}

func (r *PaymentRepository) GetBankAccount(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (treasurydb.TrsBankAccount, error) {
	var out treasurydb.TrsBankAccount
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetBankAccount(ctx, id)
		return e
	})
	return out, err
}

func (r *PaymentRepository) ListBanksWithCount(ctx context.Context, scope []uuid.UUID, arg treasurydb.ListBankAccountsParams) ([]treasurydb.ListBankAccountsRow, int64, error) {
	var rows []treasurydb.ListBankAccountsRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListBankAccounts(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountBankAccounts(ctx, arg.CurrencyCode)
		return e
	})
	return rows, total, err
}

func (r *PaymentRepository) CreateStatementLine(ctx context.Context, scope []uuid.UUID, arg treasurydb.CreateBankStatementLineParams) (treasurydb.CreateBankStatementLineRow, error) {
	var out treasurydb.CreateBankStatementLineRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if _, err := q.GetBankAccount(ctx, arg.BankAccountID); err != nil {
			return err
		}
		var e error
		out, e = q.CreateBankStatementLine(ctx, arg)
		return e
	})
	return out, err
}

func (r *PaymentRepository) CreateStatementLinesBatch(ctx context.Context, scope []uuid.UUID, lines []treasurydb.CreateBankStatementLineParams) ([]uuid.UUID, int32, error) {
	createdIDs := make([]uuid.UUID, 0, len(lines))
	var lastVer int32 = 1
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		checkedBanks := make(map[uuid.UUID]struct{}, 4)
		for _, arg := range lines {
			if _, ok := checkedBanks[arg.BankAccountID]; !ok {
				if _, err := q.GetBankAccount(ctx, arg.BankAccountID); err != nil {
					return err
				}
				checkedBanks[arg.BankAccountID] = struct{}{}
			}
			row, err := q.CreateBankStatementLine(ctx, arg)
			if err != nil {
				return err
			}
			createdIDs = append(createdIDs, row.ID)
			lastVer = row.RowVersion
		}
		return nil
	})
	return createdIDs, lastVer, err
}

func (r *PaymentRepository) ListStatementLinesWithCount(ctx context.Context, scope []uuid.UUID, arg treasurydb.ListBankStatementLinesParams) ([]treasurydb.ListBankStatementLinesRow, int64, error) {
	var rows []treasurydb.ListBankStatementLinesRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListBankStatementLines(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountBankStatementLines(ctx, treasurydb.CountBankStatementLinesParams{
			BankAccountID: arg.BankAccountID,
			IsReconciled:  arg.IsReconciled,
		})
		return e
	})
	return rows, total, err
}
