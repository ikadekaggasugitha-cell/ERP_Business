package repository

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/asset-service/internal/astdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

// EquipmentBOMDetail bundles an equipment BOM header with its component lines.
type EquipmentBOMDetail struct {
	Header astdb.GetEquipmentBOMRow
	Lines  []astdb.ListEquipmentBOMLinesRow
}

func (r *AssetRepository) CreateEquipmentBOMWithLinesAndEmit(ctx context.Context, scope []uuid.UUID, arg astdb.CreateEquipmentBOMParams, lines []astdb.CreateEquipmentBOMLineParams, ev astdb.InsertOutboxParams) (astdb.CreateEquipmentBOMRow, error) {
	var out astdb.CreateEquipmentBOMRow
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		created, e := q.CreateEquipmentBOM(ctx, arg)
		if e != nil {
			return e
		}
		for _, l := range lines {
			l.BomID = created.ID
			l.OrganizationID = arg.OrganizationID
			if e := q.CreateEquipmentBOMLine(ctx, l); e != nil {
				return e
			}
		}
		ev.AggregateID = created.ID
		if e := q.InsertOutbox(ctx, ev); e != nil {
			return e
		}
		out = created
		return nil
	})
	return out, httpx.MapDBError(err, "nomor equipment BOM sudah dipakai")
}

func (r *AssetRepository) GetEquipmentBOM(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (EquipmentBOMDetail, error) {
	var out EquipmentBOMDetail
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		h, e := q.GetEquipmentBOM(ctx, id)
		if e != nil {
			return e
		}
		lines, e := q.ListEquipmentBOMLines(ctx, id)
		if e != nil {
			return e
		}
		out = EquipmentBOMDetail{Header: h, Lines: lines}
		return nil
	})
	return out, httpx.MapDBError(err, "equipment BOM tidak ditemukan")
}

func (r *AssetRepository) ListEquipmentBOMsWithCount(ctx context.Context, scope []uuid.UUID, arg astdb.ListEquipmentBOMsParams) ([]astdb.ListEquipmentBOMsRow, int64, error) {
	var rows []astdb.ListEquipmentBOMsRow
	var total int64
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		total, e = q.CountEquipmentBOMs(ctx, astdb.CountEquipmentBOMsParams{ParentAssetID: arg.ParentAssetID, Status: arg.Status})
		if e != nil {
			return e
		}
		rows, e = q.ListEquipmentBOMs(ctx, arg)
		return e
	})
	return rows, total, err
}

func (r *AssetRepository) UpdateEquipmentBOMAndEmit(ctx context.Context, scope []uuid.UUID, arg astdb.UpdateEquipmentBOMParams, ev astdb.InsertOutboxParams) (int32, error) {
	var next int32
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		nv, e := q.UpdateEquipmentBOM(ctx, arg)
		if e == pgx.ErrNoRows {
			return httpx.Conflict("VERSION_CONFLICT", "equipment BOM tidak ditemukan atau rowVersion tidak cocok")
		}
		if e != nil {
			return e
		}
		ev.AggregateID = arg.ID
		if e := q.InsertOutbox(ctx, ev); e != nil {
			return e
		}
		next = nv
		return nil
	})
	return next, httpx.MapDBError(err, "")
}

func (r *AssetRepository) SoftDeleteEquipmentBOMAndEmit(ctx context.Context, scope []uuid.UUID, arg astdb.SoftDeleteEquipmentBOMParams, ev astdb.InsertOutboxParams) (int64, error) {
	var affected int64
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		n, e := q.SoftDeleteEquipmentBOM(ctx, arg)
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
