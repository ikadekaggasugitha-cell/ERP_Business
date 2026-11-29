package httpapi

import (
	"bytes"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/asset-service/internal/astdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func fmtOptTS(ts pgtype.Timestamptz) *string {
	if !ts.Valid {
		return nil
	}
	s := ts.Time.UTC().Format(time.RFC3339)
	return &s
}

func fmtOptDate(d pgtype.Date) *string {
	if !d.Valid {
		return nil
	}
	s := platform.FormatDate(d)
	return &s
}

func rawJSONOrEmptyObj(b []byte) json.RawMessage {
	if len(bytes.TrimSpace(b)) == 0 {
		return json.RawMessage("{}")
	}
	return json.RawMessage(b)
}

type assetDTO struct {
	ID              uuid.UUID       `json:"id"`
	OrganizationID  uuid.UUID       `json:"organizationId"`
	AssetCode       string          `json:"assetCode"`
	Name            string          `json:"name"`
	Category        string          `json:"category"`
	Specification   json.RawMessage `json:"specification"`
	AcquisitionDate *string         `json:"acquisitionDate,omitempty"`
	OrganizationRef uuid.UUID       `json:"organizationRef"`
	FixedAssetRef   *uuid.UUID      `json:"fixedAssetRef,omitempty"`
	Barcode         *string         `json:"barcode,omitempty"`
	Status          string          `json:"status"`
	IsSystem        bool            `json:"isSystem"`
	CreatedAt       *string         `json:"createdAt,omitempty"`
	UpdatedAt       *string         `json:"updatedAt,omitempty"`
	RowVersion      int32           `json:"rowVersion"`
}

func toAssetDTO(r astdb.AstAsset) assetDTO {
	return assetDTO{
		ID: r.ID, OrganizationID: r.OrganizationID, AssetCode: r.AssetCode, Name: r.Name,
		Category: r.Category, Specification: rawJSONOrEmptyObj(r.Specification),
		AcquisitionDate: fmtOptDate(r.AcquisitionDate), OrganizationRef: r.OrganizationRef,
		FixedAssetRef: r.FixedAssetRef, Barcode: r.Barcode, Status: r.Status,
		IsSystem:  r.OrganizationID == platform.SystemOrgID,
		CreatedAt: fmtOptTS(r.CreatedAt), UpdatedAt: fmtOptTS(r.UpdatedAt), RowVersion: r.RowVersion,
	}
}

type locationHistoryDTO struct {
	ID              uuid.UUID  `json:"id"`
	OrganizationID  uuid.UUID  `json:"organizationId"`
	AssetID         uuid.UUID  `json:"assetId"`
	OrganizationRef uuid.UUID  `json:"organizationRef"`
	WarehouseRef    *uuid.UUID `json:"warehouseRef,omitempty"`
	LocationNote    *string    `json:"locationNote,omitempty"`
	EffectiveFrom   string     `json:"effectiveFrom"`
	CreatedAt       *string    `json:"createdAt,omitempty"`
	UpdatedAt       *string    `json:"updatedAt,omitempty"`
	RowVersion      int32      `json:"rowVersion"`
}

func toLocationHistoryDTO(r astdb.AstAssetLocationHistory) locationHistoryDTO {
	return locationHistoryDTO{
		ID: r.ID, OrganizationID: r.OrganizationID, AssetID: r.AssetID,
		OrganizationRef: r.OrganizationRef, WarehouseRef: r.WarehouseRef, LocationNote: r.LocationNote,
		EffectiveFrom: platform.FormatDate(r.EffectiveFrom),
		CreatedAt:     fmtOptTS(r.CreatedAt), UpdatedAt: fmtOptTS(r.UpdatedAt), RowVersion: r.RowVersion,
	}
}

type movementDTO struct {
	ID                  uuid.UUID  `json:"id"`
	OrganizationID      uuid.UUID  `json:"organizationId"`
	AssetID             uuid.UUID  `json:"assetId"`
	FromOrganizationRef *uuid.UUID `json:"fromOrganizationRef,omitempty"`
	ToOrganizationRef   uuid.UUID  `json:"toOrganizationRef"`
	Status              string     `json:"status"`
	ApprovedBy          *uuid.UUID `json:"approvedBy,omitempty"`
	MovedAt             *string    `json:"movedAt,omitempty"`
	CreatedAt           *string    `json:"createdAt,omitempty"`
	UpdatedAt           *string    `json:"updatedAt,omitempty"`
	RowVersion          int32      `json:"rowVersion"`
}

func toMovementDTO(r astdb.AstAssetMovement) movementDTO {
	return movementDTO{
		ID: r.ID, OrganizationID: r.OrganizationID, AssetID: r.AssetID,
		FromOrganizationRef: r.FromOrganizationRef, ToOrganizationRef: r.ToOrganizationRef,
		Status: r.Status, ApprovedBy: r.ApprovedBy, MovedAt: fmtOptTS(r.MovedAt),
		CreatedAt: fmtOptTS(r.CreatedAt), UpdatedAt: fmtOptTS(r.UpdatedAt), RowVersion: r.RowVersion,
	}
}

type verificationDTO struct {
	ID               uuid.UUID `json:"id"`
	OrganizationID   uuid.UUID `json:"organizationId"`
	AssetID          uuid.UUID `json:"assetId"`
	VerificationDate string    `json:"verificationDate"`
	SystemStatus     *string   `json:"systemStatus,omitempty"`
	PhysicalStatus   *string   `json:"physicalStatus,omitempty"`
	DiscrepancyNote  *string   `json:"discrepancyNote,omitempty"`
	CreatedAt        *string   `json:"createdAt,omitempty"`
	UpdatedAt        *string   `json:"updatedAt,omitempty"`
	RowVersion       int32     `json:"rowVersion"`
}

func toVerificationDTO(r astdb.AstAssetVerification) verificationDTO {
	return verificationDTO{
		ID: r.ID, OrganizationID: r.OrganizationID, AssetID: r.AssetID,
		VerificationDate: platform.FormatDate(r.VerificationDate),
		SystemStatus:     r.SystemStatus, PhysicalStatus: r.PhysicalStatus, DiscrepancyNote: r.DiscrepancyNote,
		CreatedAt: fmtOptTS(r.CreatedAt), UpdatedAt: fmtOptTS(r.UpdatedAt), RowVersion: r.RowVersion,
	}
}
