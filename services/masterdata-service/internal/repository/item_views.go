package repository

import (
	"context"
	"errors"
	"math/big"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/masterdata-service/internal/masterdatadb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

var (
	ErrUOMExists   = errors.New("uom sudah terdaftar")
	ErrUOMNotFound = errors.New("uom tidak ditemukan")
)

func (r *PartyRepository) CreateItemViewAndEmit(ctx context.Context, scope []uuid.UUID, arg masterdatadb.CreateItemViewParams, ev masterdatadb.InsertOutboxParams) (masterdatadb.CreateItemViewRow, error) {
	var created masterdatadb.CreateItemViewRow
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if _, e := q.GetItem(ctx, arg.ItemID); e != nil {
			return e
		}
		var e error
		if created, e = q.CreateItemView(ctx, arg); e != nil {
			return e
		}
		ev.AggregateID = created.ID
		return q.InsertOutbox(ctx, ev)
	})
	return created, err
}

func (r *PartyRepository) ListItemViews(ctx context.Context, scope []uuid.UUID, itemID uuid.UUID, viewScope *string) ([]masterdatadb.ListItemViewsRow, error) {
	var rows []masterdatadb.ListItemViewsRow
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if _, e := q.GetItem(ctx, itemID); e != nil {
			return e
		}
		var e error
		rows, e = q.ListItemViews(ctx, masterdatadb.ListItemViewsParams{ItemID: itemID, ViewScope: viewScope})
		return e
	})
	return rows, err
}

func (r *PartyRepository) GetItemView(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (masterdatadb.GetItemViewRow, error) {
	var out masterdatadb.GetItemViewRow
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetItemView(ctx, id)
		return e
	})
	return out, err
}

func (r *PartyRepository) DeleteItemViewAndEmit(ctx context.Context, scope []uuid.UUID, arg masterdatadb.DeleteItemViewParams, ev masterdatadb.InsertOutboxParams) (int64, error) {
	var n int64
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if n, e = q.DeleteItemView(ctx, arg); e != nil || n == 0 {
			return e
		}
		ev.AggregateID = arg.ID
		return q.InsertOutbox(ctx, ev)
	})
	return n, err
}

func (r *PartyRepository) CreateVariantCharacteristicAndEmit(ctx context.Context, scope []uuid.UUID, arg masterdatadb.CreateItemVariantCharacteristicParams, ev masterdatadb.InsertOutboxParams) (masterdatadb.CreateItemVariantCharacteristicRow, error) {
	var created masterdatadb.CreateItemVariantCharacteristicRow
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if _, e := q.GetItem(ctx, arg.ItemID); e != nil {
			return e
		}
		var e error
		if created, e = q.CreateItemVariantCharacteristic(ctx, arg); e != nil {
			return e
		}
		ev.AggregateID = created.ID
		return q.InsertOutbox(ctx, ev)
	})
	return created, err
}

func (r *PartyRepository) ListVariantCharacteristics(ctx context.Context, scope []uuid.UUID, itemID uuid.UUID) ([]masterdatadb.ListItemVariantCharacteristicsRow, error) {
	var rows []masterdatadb.ListItemVariantCharacteristicsRow
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if _, e := q.GetItem(ctx, itemID); e != nil {
			return e
		}
		var e error
		rows, e = q.ListItemVariantCharacteristics(ctx, itemID)
		return e
	})
	return rows, err
}

func (r *PartyRepository) GetVariantCharacteristic(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (masterdatadb.GetItemVariantCharacteristicRow, error) {
	var out masterdatadb.GetItemVariantCharacteristicRow
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetItemVariantCharacteristic(ctx, id)
		return e
	})
	return out, err
}

func (r *PartyRepository) DeleteVariantCharacteristicAndEmit(ctx context.Context, scope []uuid.UUID, arg masterdatadb.DeleteItemVariantCharacteristicParams, ev masterdatadb.InsertOutboxParams) (int64, error) {
	var n int64
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if n, e = q.DeleteItemVariantCharacteristic(ctx, arg); e != nil || n == 0 {
			return e
		}
		ev.AggregateID = arg.ID
		return q.InsertOutbox(ctx, ev)
	})
	return n, err
}

func (r *PartyRepository) CreateItemUOMAndEmit(ctx context.Context, scope []uuid.UUID, arg masterdatadb.CreateItemUOMRowParams, ev masterdatadb.InsertOutboxParams) (masterdatadb.CreateItemUOMRowRow, error) {
	var created masterdatadb.CreateItemUOMRowRow
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if _, e := q.GetItem(ctx, arg.ItemID); e != nil {
			return e
		}
		if _, e := q.GetItemUOMByCode(ctx, masterdatadb.GetItemUOMByCodeParams{ItemID: arg.ItemID, UomCode: arg.UomCode}); e == nil {
			return ErrUOMExists
		} else if !errors.Is(e, pgx.ErrNoRows) {
			return e
		}
		if arg.IsBase {
			if e := q.ClearBaseItemUOM(ctx, arg.ItemID); e != nil {
				return e
			}
		}
		var e error
		if created, e = q.CreateItemUOMRow(ctx, arg); e != nil {
			return e
		}
		ev.AggregateID = created.ID
		return q.InsertOutbox(ctx, ev)
	})
	return created, err
}

// ConvertUOMQuantity converts quantity from one UoM to another using *big.Rat.
func ConvertUOMQuantity(qty, fromFactorToBase, toFactorToBase *big.Rat) (*big.Rat, error) {
	if fromFactorToBase == nil || toFactorToBase == nil || fromFactorToBase.Sign() <= 0 || toFactorToBase.Sign() <= 0 {
		return nil, ErrUOMNotFound
	}
	if qty == nil {
		return nil, errors.New("qty tidak valid")
	}
	out := new(big.Rat).Mul(qty, fromFactorToBase)
	return out.Quo(out, toFactorToBase), nil
}

// UOMFactor returns the conversion factor of uomCode in the provided list.
func UOMFactor(uoms []masterdatadb.ListItemUOMsRow, uomCode string) (*big.Rat, bool) {
	for _, u := range uoms {
		if u.UomCode == uomCode {
			return platform.NumericToRat(u.ConversionToBase), true
		}
	}
	return nil, false
}
