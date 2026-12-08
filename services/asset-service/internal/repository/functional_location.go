package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/asset-service/internal/astdb"
)

func (r *AssetRepository) CreateFunctionalLocation(ctx context.Context, scope []uuid.UUID, arg astdb.CreateFunctionalLocationParams) (astdb.CreateFunctionalLocationRow, error) {
	var out astdb.CreateFunctionalLocationRow
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateFunctionalLocation(ctx, arg)
		return e
	})
	return out, err
}

func (r *AssetRepository) ListFunctionalLocations(ctx context.Context, scope []uuid.UUID, limit, offset int32) ([]astdb.ListFunctionalLocationsRow, int64, error) {
	var rows []astdb.ListFunctionalLocationsRow
	var total int64
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		rows, e = q.ListFunctionalLocations(ctx, astdb.ListFunctionalLocationsParams{Limit: limit, Offset: offset})
		if e != nil {
			return e
		}
		total, e = q.CountFunctionalLocations(ctx)
		return e
	})
	return rows, total, err
}
