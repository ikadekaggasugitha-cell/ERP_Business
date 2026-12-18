package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/coa-service/internal/coadb"
)

func (r *AccountRepository) ListAccountDeterminations(ctx context.Context, scope []uuid.UUID, chartOfAccountsID *uuid.UUID, transactionKey *string, limit, offset int32) ([]coadb.ListAccountDeterminationsRow, int64, error) {
	var rows []coadb.ListAccountDeterminationsRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		total, e = q.CountAccountDeterminations(ctx, coadb.CountAccountDeterminationsParams{
			ChartOfAccountsID: chartOfAccountsID,
			TransactionKey:    transactionKey,
		})
		if e != nil {
			return e
		}
		rows, e = q.ListAccountDeterminations(ctx, coadb.ListAccountDeterminationsParams{
			Limit:             limit,
			Offset:            offset,
			ChartOfAccountsID: chartOfAccountsID,
			TransactionKey:    transactionKey,
		})
		return e
	})
	return rows, total, err
}

func (r *AccountRepository) GetAccountDetermination(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (coadb.GetAccountDeterminationRow, error) {
	var out coadb.GetAccountDeterminationRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetAccountDetermination(ctx, id)
		return e
	})
	return out, err
}

func (r *AccountRepository) CreateAccountDetermination(ctx context.Context, scope []uuid.UUID, arg coadb.CreateAccountDeterminationParams) (coadb.CreateAccountDeterminationRow, error) {
	var out coadb.CreateAccountDeterminationRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateAccountDetermination(ctx, arg)
		return e
	})
	return out, err
}

func (r *AccountRepository) UpdateAccountDetermination(ctx context.Context, scope []uuid.UUID, arg coadb.UpdateAccountDeterminationParams) (int64, error) {
	var n int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		n, e = r.q.WithTx(tx).UpdateAccountDetermination(ctx, arg)
		return e
	})
	return n, err
}

func (r *AccountRepository) SoftDeleteAccountDetermination(ctx context.Context, scope []uuid.UUID, arg coadb.SoftDeleteAccountDeterminationParams) (int64, error) {
	var n int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		n, e = r.q.WithTx(tx).SoftDeleteAccountDetermination(ctx, arg)
		return e
	})
	return n, err
}

func (r *AccountRepository) ResolveAccountDetermination(ctx context.Context, scope []uuid.UUID, arg coadb.ResolveAccountDeterminationParams) (coadb.ResolveAccountDeterminationRow, error) {
	var out coadb.ResolveAccountDeterminationRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).ResolveAccountDetermination(ctx, arg)
		return e
	})
	return out, err
}
