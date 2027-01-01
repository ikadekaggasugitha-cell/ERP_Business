package httpapi

import (
	"context"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/asset-service/internal/astdb"
	"github.com/sinergiinvestasiproperti/erp/services/asset-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

func (f *fakeAssetStore) CreateEquipmentBOMWithLinesAndEmit(_ context.Context, _ []uuid.UUID, arg astdb.CreateEquipmentBOMParams, lines []astdb.CreateEquipmentBOMLineParams, ev astdb.InsertOutboxParams) (astdb.CreateEquipmentBOMRow, error) {
	if f.bomLines == nil {
		f.bomLines = make(map[uuid.UUID][]astdb.ListEquipmentBOMLinesRow)
	}
	id := uuid.New()
	created := astdb.CreateEquipmentBOMRow{
		ID: id, ParentAssetID: arg.ParentAssetID, BomNo: arg.BomNo,
		Description: arg.Description, Status: arg.Status, RowVersion: 1,
	}
	f.boms = append(f.boms, astdb.ListEquipmentBOMsRow{
		ID: id, OrganizationID: arg.OrganizationID, ParentAssetID: arg.ParentAssetID, BomNo: arg.BomNo,
		Description: arg.Description, Status: arg.Status, RowVersion: 1,
	})
	for _, l := range lines {
		f.bomLines[id] = append(f.bomLines[id], astdb.ListEquipmentBOMLinesRow{
			ID: uuid.New(), OrganizationID: arg.OrganizationID, BomID: id, LineNo: l.LineNo,
			ComponentAssetID: l.ComponentAssetID, ComponentItemID: l.ComponentItemID,
			Quantity: l.Quantity, Uom: l.Uom, RowVersion: 1,
		})
	}
	f.outbox = append(f.outbox, ev)
	return created, nil
}

func (f *fakeAssetStore) GetEquipmentBOM(_ context.Context, _ []uuid.UUID, id uuid.UUID) (repository.EquipmentBOMDetail, error) {
	for _, b := range f.boms {
		if b.ID == id {
			return repository.EquipmentBOMDetail{
				Header: astdb.GetEquipmentBOMRow{
					ID: b.ID, OrganizationID: b.OrganizationID, ParentAssetID: b.ParentAssetID,
					BomNo: b.BomNo, Description: b.Description, Status: b.Status, RowVersion: b.RowVersion,
				},
				Lines: f.bomLines[id],
			}, nil
		}
	}
	return repository.EquipmentBOMDetail{}, httpx.NotFound("equipment BOM tidak ditemukan")
}

func (f *fakeAssetStore) ListEquipmentBOMsWithCount(_ context.Context, _ []uuid.UUID, arg astdb.ListEquipmentBOMsParams) ([]astdb.ListEquipmentBOMsRow, int64, error) {
	out := make([]astdb.ListEquipmentBOMsRow, 0)
	for _, b := range f.boms {
		if arg.ParentAssetID != nil && b.ParentAssetID != *arg.ParentAssetID {
			continue
		}
		if arg.Status != nil && b.Status != *arg.Status {
			continue
		}
		out = append(out, b)
	}
	return out, int64(len(out)), nil
}

func (f *fakeAssetStore) UpdateEquipmentBOMAndEmit(_ context.Context, _ []uuid.UUID, arg astdb.UpdateEquipmentBOMParams, ev astdb.InsertOutboxParams) (int32, error) {
	for i := range f.boms {
		if f.boms[i].ID == arg.ID && f.boms[i].RowVersion == arg.RowVersion {
			f.boms[i].Description = arg.Description
			f.boms[i].Status = arg.Status
			f.boms[i].RowVersion++
			f.outbox = append(f.outbox, ev)
			return f.boms[i].RowVersion, nil
		}
	}
	return 0, httpx.Conflict("VERSION_CONFLICT", "equipment BOM tidak ditemukan atau rowVersion tidak cocok")
}

func (f *fakeAssetStore) SoftDeleteEquipmentBOMAndEmit(_ context.Context, _ []uuid.UUID, arg astdb.SoftDeleteEquipmentBOMParams, ev astdb.InsertOutboxParams) (int64, error) {
	for i := range f.boms {
		if f.boms[i].ID == arg.ID && f.boms[i].RowVersion == arg.RowVersion {
			f.boms = append(f.boms[:i], f.boms[i+1:]...)
			f.outbox = append(f.outbox, ev)
			return 1, nil
		}
	}
	return 0, nil
}
