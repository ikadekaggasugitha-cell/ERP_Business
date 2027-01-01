package repository

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/treasury-cashbank-service/internal/treasurydb"
)

func (r *PaymentRepository) CreateCashForecastLineAndEmit(ctx context.Context, scope []uuid.UUID, arg treasurydb.CreateCashForecastLineParams, ev treasurydb.InsertOutboxParams) (treasurydb.CreateCashForecastLineRow, error) {
	var out treasurydb.CreateCashForecastLineRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		row, e := q.CreateCashForecastLine(ctx, arg)
		if e != nil {
			return e
		}
		ev.AggregateID = row.ID
		if e := q.InsertOutbox(ctx, ev); e != nil {
			return e
		}
		out = row
		return nil
	})
	return out, httpx.MapDBError(err, "sourceRef sudah terdaftar untuk sourceType ini")
}

func (r *PaymentRepository) GetCashForecastLine(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (treasurydb.GetCashForecastLineRow, error) {
	var out treasurydb.GetCashForecastLineRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		row, e := r.q.WithTx(tx).GetCashForecastLine(ctx, id)
		if e != nil {
			return e
		}
		out = row
		return nil
	})
	return out, httpx.MapDBError(err, "cash forecast line tidak ditemukan")
}

func (r *PaymentRepository) ListCashForecastLinesWithCount(ctx context.Context, scope []uuid.UUID, arg treasurydb.ListCashForecastLinesParams) ([]treasurydb.ListCashForecastLinesRow, int64, error) {
	var rows []treasurydb.ListCashForecastLinesRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		total, e = q.CountCashForecastLines(ctx, treasurydb.CountCashForecastLinesParams{
			SourceType: arg.SourceType, Status: arg.Status, Direction: arg.Direction,
		})
		if e != nil {
			return e
		}
		rows, e = q.ListCashForecastLines(ctx, arg)
		return e
	})
	return rows, total, err
}

func (r *PaymentRepository) ListOpenCashForecastLines(ctx context.Context, scope []uuid.UUID) ([]treasurydb.ListOpenCashForecastLinesRow, error) {
	var rows []treasurydb.ListOpenCashForecastLinesRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		rows, e = r.q.WithTx(tx).ListOpenCashForecastLines(ctx)
		return e
	})
	return rows, err
}

func (r *PaymentRepository) UpdateCashForecastLineAndEmit(ctx context.Context, scope []uuid.UUID, arg treasurydb.UpdateCashForecastLineParams, ev treasurydb.InsertOutboxParams) (int32, error) {
	var version int32
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		nv, e := q.UpdateCashForecastLine(ctx, arg)
		if e == pgx.ErrNoRows {
			return httpx.Conflict("VERSION_CONFLICT", "cash forecast line tidak ditemukan atau rowVersion tidak cocok")
		}
		if e != nil {
			return e
		}
		ev.AggregateID = arg.ID
		if e := q.InsertOutbox(ctx, ev); e != nil {
			return e
		}
		version = nv
		return nil
	})
	return version, httpx.MapDBError(err, "")
}

func (r *PaymentRepository) SoftDeleteCashForecastLineAndEmit(ctx context.Context, scope []uuid.UUID, arg treasurydb.SoftDeleteCashForecastLineParams, ev treasurydb.InsertOutboxParams) (int64, error) {
	var affected int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		n, e := q.SoftDeleteCashForecastLine(ctx, arg)
		if e != nil {
			return e
		}
		affected = n
		if n == 0 {
			return nil
		}
		ev.AggregateID = arg.ID
		if ev.Payload == nil {
			ev.Payload, _ = json.Marshal(map[string]any{"id": arg.ID.String()})
		}
		return q.InsertOutbox(ctx, ev)
	})
	return affected, httpx.MapDBError(err, "")
}

func (r *PaymentRepository) CreateLoanContractAndEmit(ctx context.Context, scope []uuid.UUID, arg treasurydb.CreateLoanContractParams, ev treasurydb.InsertOutboxParams) (treasurydb.CreateLoanContractRow, error) {
	var out treasurydb.CreateLoanContractRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		row, e := q.CreateLoanContract(ctx, arg)
		if e != nil {
			return e
		}
		ev.AggregateID = row.ID
		if e := q.InsertOutbox(ctx, ev); e != nil {
			return e
		}
		out = row
		return nil
	})
	return out, httpx.MapDBError(err, "nomor kontrak pinjaman sudah dipakai")
}

func (r *PaymentRepository) GetLoanContract(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (treasurydb.GetLoanContractRow, error) {
	var out treasurydb.GetLoanContractRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		row, e := r.q.WithTx(tx).GetLoanContract(ctx, id)
		if e != nil {
			return e
		}
		out = row
		return nil
	})
	return out, httpx.MapDBError(err, "kontrak pinjaman tidak ditemukan")
}

func (r *PaymentRepository) ListLoanContractsWithCount(ctx context.Context, scope []uuid.UUID, arg treasurydb.ListLoanContractsParams) ([]treasurydb.ListLoanContractsRow, int64, error) {
	var rows []treasurydb.ListLoanContractsRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		total, e = q.CountLoanContracts(ctx, arg.Status)
		if e != nil {
			return e
		}
		rows, e = q.ListLoanContracts(ctx, arg)
		return e
	})
	return rows, total, err
}

func (r *PaymentRepository) UpdateLoanContractAndEmit(ctx context.Context, scope []uuid.UUID, arg treasurydb.UpdateLoanContractParams, ev treasurydb.InsertOutboxParams) (int32, error) {
	var version int32
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		nv, e := q.UpdateLoanContract(ctx, arg)
		if e == pgx.ErrNoRows {
			return httpx.Conflict("VERSION_CONFLICT", "kontrak pinjaman tidak ditemukan atau rowVersion tidak cocok")
		}
		if e != nil {
			return e
		}
		ev.AggregateID = arg.ID
		if e := q.InsertOutbox(ctx, ev); e != nil {
			return e
		}
		version = nv
		return nil
	})
	return version, httpx.MapDBError(err, "")
}

func (r *PaymentRepository) SoftDeleteLoanContractAndEmit(ctx context.Context, scope []uuid.UUID, arg treasurydb.SoftDeleteLoanContractParams, ev treasurydb.InsertOutboxParams) (int64, error) {
	var affected int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		n, e := q.SoftDeleteLoanContract(ctx, arg)
		if e != nil {
			return e
		}
		affected = n
		if n == 0 {
			return nil
		}
		ev.AggregateID = arg.ID
		if ev.Payload == nil {
			ev.Payload, _ = json.Marshal(map[string]any{"id": arg.ID.String()})
		}
		return q.InsertOutbox(ctx, ev)
	})
	return affected, httpx.MapDBError(err, "")
}

func (r *PaymentRepository) CreateFxHedgeContractAndEmit(ctx context.Context, scope []uuid.UUID, arg treasurydb.CreateFxHedgeContractParams, ev treasurydb.InsertOutboxParams) (treasurydb.CreateFxHedgeContractRow, error) {
	var out treasurydb.CreateFxHedgeContractRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		row, e := q.CreateFxHedgeContract(ctx, arg)
		if e != nil {
			return e
		}
		ev.AggregateID = row.ID
		if e := q.InsertOutbox(ctx, ev); e != nil {
			return e
		}
		out = row
		return nil
	})
	return out, httpx.MapDBError(err, "nomor kontrak FX hedge sudah dipakai")
}

func (r *PaymentRepository) GetFxHedgeContract(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (treasurydb.GetFxHedgeContractRow, error) {
	var out treasurydb.GetFxHedgeContractRow
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		row, e := r.q.WithTx(tx).GetFxHedgeContract(ctx, id)
		if e != nil {
			return e
		}
		out = row
		return nil
	})
	return out, httpx.MapDBError(err, "kontrak FX hedge tidak ditemukan")
}

func (r *PaymentRepository) ListFxHedgeContractsWithCount(ctx context.Context, scope []uuid.UUID, arg treasurydb.ListFxHedgeContractsParams) ([]treasurydb.ListFxHedgeContractsRow, int64, error) {
	var rows []treasurydb.ListFxHedgeContractsRow
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		total, e = q.CountFxHedgeContracts(ctx, arg.Status)
		if e != nil {
			return e
		}
		rows, e = q.ListFxHedgeContracts(ctx, arg)
		return e
	})
	return rows, total, err
}

func (r *PaymentRepository) UpdateFxHedgeContractAndEmit(ctx context.Context, scope []uuid.UUID, arg treasurydb.UpdateFxHedgeContractParams, ev treasurydb.InsertOutboxParams) (int32, error) {
	var version int32
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		nv, e := q.UpdateFxHedgeContract(ctx, arg)
		if e == pgx.ErrNoRows {
			return httpx.Conflict("VERSION_CONFLICT", "kontrak FX hedge tidak ditemukan atau rowVersion tidak cocok")
		}
		if e != nil {
			return e
		}
		ev.AggregateID = arg.ID
		if e := q.InsertOutbox(ctx, ev); e != nil {
			return e
		}
		version = nv
		return nil
	})
	return version, httpx.MapDBError(err, "")
}

func (r *PaymentRepository) SoftDeleteFxHedgeContractAndEmit(ctx context.Context, scope []uuid.UUID, arg treasurydb.SoftDeleteFxHedgeContractParams, ev treasurydb.InsertOutboxParams) (int64, error) {
	var affected int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		n, e := q.SoftDeleteFxHedgeContract(ctx, arg)
		if e != nil {
			return e
		}
		affected = n
		if n == 0 {
			return nil
		}
		ev.AggregateID = arg.ID
		if ev.Payload == nil {
			ev.Payload, _ = json.Marshal(map[string]any{"id": arg.ID.String()})
		}
		return q.InsertOutbox(ctx, ev)
	})
	return affected, httpx.MapDBError(err, "")
}
