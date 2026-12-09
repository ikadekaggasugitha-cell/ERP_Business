package repository

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/sales-service/internal/salesdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

// FreightOrderDeliveryInput attaches an outbound delivery onto a freight order.
type FreightOrderDeliveryInput struct {
	DeliveryID   uuid.UUID
	WeightKg     pgtype.Numeric
	PackageCount int32
}

// FreightOrderDeliveryDTO serializes an attached delivery manifest item.
type FreightOrderDeliveryDTO struct {
	ID           string `json:"id"`
	DeliveryID   string `json:"deliveryId"`
	WeightKg     string `json:"weightKg"`
	PackageCount int32  `json:"packageCount"`
}

// FreightOrderDTO serializes a TM Freight Order and its linked deliveries.
type FreightOrderDTO struct {
	ID                  string                    `json:"id"`
	OrganizationID      string                    `json:"organizationId"`
	FreightNo           string                    `json:"freightNo"`
	CarrierName         string                    `json:"carrierName"`
	VehicleNo           string                    `json:"vehicleNo,omitempty"`
	DriverName          string                    `json:"driverName,omitempty"`
	OriginWarehouseID   string                    `json:"originWarehouseId,omitempty"`
	DestinationAddress  string                    `json:"destinationAddress"`
	DispatchDate        string                    `json:"dispatchDate"`
	ExpectedArrivalDate string                    `json:"expectedArrivalDate,omitempty"`
	ActualArrivalDate   string                    `json:"actualArrivalDate,omitempty"`
	FreightCost         string                    `json:"freightCost"`
	CurrencyCode        string                    `json:"currencyCode"`
	Status              string                    `json:"status"`
	Deliveries          []FreightOrderDeliveryDTO `json:"deliveries,omitempty"`
	RowVersion          int32                     `json:"rowVersion"`
}

// CreateFreightOrderInput holds validated payload for creating a Planned freight order.
type CreateFreightOrderInput struct {
	OrganizationID      uuid.UUID
	FreightNo           string
	CarrierName         string
	VehicleNo           *string
	DriverName          *string
	OriginWarehouseID   *uuid.UUID
	DestinationAddress  string
	DispatchDate        pgtype.Date
	ExpectedArrivalDate pgtype.Date
	FreightCost         pgtype.Numeric
	CurrencyCode        string
	Deliveries          []FreightOrderDeliveryInput
	CreatedBy           uuid.UUID
}

func freightRowToDTO(row salesdb.CreateFreightOrderRow, deliveries []FreightOrderDeliveryDTO) FreightOrderDTO {
	dto := FreightOrderDTO{
		ID:                  row.ID.String(),
		OrganizationID:      row.OrganizationID.String(),
		FreightNo:           row.FreightNo,
		CarrierName:         row.CarrierName,
		DestinationAddress:  row.DestinationAddress,
		DispatchDate:        platform.FormatDate(row.DispatchDate),
		ExpectedArrivalDate: platform.FormatDate(row.ExpectedArrivalDate),
		ActualArrivalDate:   platform.FormatDate(row.ActualArrivalDate),
		FreightCost:         platform.FormatNumeric(row.FreightCost, 4),
		CurrencyCode:        row.CurrencyCode,
		Status:              row.Status,
		Deliveries:          deliveries,
		RowVersion:          row.RowVersion,
	}
	if row.VehicleNo != nil {
		dto.VehicleNo = *row.VehicleNo
	}
	if row.DriverName != nil {
		dto.DriverName = *row.DriverName
	}
	if row.OriginWarehouseID != nil {
		dto.OriginWarehouseID = row.OriginWarehouseID.String()
	}
	return dto
}

func (r *SalesOrderRepository) CreateFreightOrder(ctx context.Context, scope []uuid.UUID, in CreateFreightOrderInput) (FreightOrderDTO, error) {
	var out FreightOrderDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		row, e := q.CreateFreightOrder(ctx, salesdb.CreateFreightOrderParams{
			OrganizationID:      in.OrganizationID,
			FreightNo:           in.FreightNo,
			CarrierName:         in.CarrierName,
			VehicleNo:           in.VehicleNo,
			DriverName:          in.DriverName,
			OriginWarehouseID:   in.OriginWarehouseID,
			DestinationAddress:  in.DestinationAddress,
			DispatchDate:        in.DispatchDate,
			ExpectedArrivalDate: in.ExpectedArrivalDate,
			FreightCost:         in.FreightCost,
			CurrencyCode:        in.CurrencyCode,
			CreatedBy:           in.CreatedBy,
		})
		if e != nil {
			return httpx.MapDBError(e, "")
		}
		dels := make([]FreightOrderDeliveryDTO, 0, len(in.Deliveries))
		for _, dl := range in.Deliveries {
			if e := q.CreateFreightOrderDelivery(ctx, salesdb.CreateFreightOrderDeliveryParams{
				OrganizationID: in.OrganizationID,
				FreightOrderID: row.ID,
				DeliveryID:     dl.DeliveryID,
				WeightKg:       dl.WeightKg,
				PackageCount:   dl.PackageCount,
				CreatedBy:      in.CreatedBy,
			}); e != nil {
				return httpx.MapDBError(e, "")
			}
			dels = append(dels, FreightOrderDeliveryDTO{
				DeliveryID:   dl.DeliveryID.String(),
				WeightKg:     platform.FormatNumeric(dl.WeightKg, 3),
				PackageCount: dl.PackageCount,
			})
		}
		out = freightRowToDTO(row, dels)
		return nil
	})
	return out, err
}

func (r *SalesOrderRepository) ListFreightOrders(ctx context.Context, scope []uuid.UUID, status *string, limit, offset int32) ([]FreightOrderDTO, int64, error) {
	var out []FreightOrderDTO
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		rows, e := q.ListFreightOrders(ctx, salesdb.ListFreightOrdersParams{
			Limit:  limit,
			Offset: offset,
			Status: status,
		})
		if e != nil {
			return httpx.MapDBError(e, "")
		}
		total, e = q.CountFreightOrders(ctx, status)
		if e != nil {
			return httpx.MapDBError(e, "")
		}
		out = make([]FreightOrderDTO, 0, len(rows))
		for _, row := range rows {
			out = append(out, freightRowToDTO(salesdb.CreateFreightOrderRow(row), nil))
		}
		return nil
	})
	return out, total, err
}

func (r *SalesOrderRepository) GetFreightOrder(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (FreightOrderDTO, error) {
	var out FreightOrderDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		row, e := q.GetFreightOrder(ctx, id)
		if e != nil {
			if errors.Is(e, pgx.ErrNoRows) {
				return httpx.NotFound("freight order tidak ditemukan")
			}
			return httpx.MapDBError(e, "")
		}
		dels, e := q.ListFreightOrderDeliveries(ctx, id)
		if e != nil {
			return httpx.MapDBError(e, "")
		}
		delDTOs := make([]FreightOrderDeliveryDTO, 0, len(dels))
		for _, dl := range dels {
			delDTOs = append(delDTOs, FreightOrderDeliveryDTO{
				ID:           dl.ID.String(),
				DeliveryID:   dl.DeliveryID.String(),
				WeightKg:     platform.FormatNumeric(dl.WeightKg, 3),
				PackageCount: dl.PackageCount,
			})
		}
		out = freightRowToDTO(salesdb.CreateFreightOrderRow(row), delDTOs)
		return nil
	})
	return out, err
}

func (r *SalesOrderRepository) TransitionFreightOrder(
	ctx context.Context,
	scope []uuid.UUID,
	id uuid.UUID,
	fromStatus, toStatus string,
	actor, corrID uuid.UUID,
) (FreightOrderDTO, error) {
	var out FreightOrderDTO
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		cur, e := q.GetFreightOrder(ctx, id)
		if e != nil {
			if errors.Is(e, pgx.ErrNoRows) {
				return httpx.NotFound("freight order tidak ditemukan")
			}
			return httpx.MapDBError(e, "")
		}
		if cur.Status != fromStatus {
			return httpx.Conflict("INVALID_STATE", "status freight order tidak sesuai untuk transisi")
		}
		var actualArrival pgtype.Date
		if toStatus == "Delivered" {
			actualArrival = pgtype.Date{Time: time.Now().UTC(), Valid: true}
		}
		row, e := q.TransitionFreightOrderStatus(ctx, salesdb.TransitionFreightOrderStatusParams{
			ID:                id,
			Status:            fromStatus,
			Status_2:          toStatus,
			ActualArrivalDate: actualArrival,
			UpdatedBy:         &actor,
		})
		if e != nil {
			if errors.Is(e, pgx.ErrNoRows) {
				return httpx.Conflict("INVALID_STATE", "status freight order berubah")
			}
			return httpx.MapDBError(e, "")
		}
		if toStatus == "Delivered" {
			payload, _ := json.Marshal(map[string]any{
				"freightOrderId": row.ID.String(),
				"freightNo":      row.FreightNo,
				"carrierName":    row.CarrierName,
				"freightCost":    platform.FormatNumeric(row.FreightCost, 4),
				"currencyCode":   row.CurrencyCode,
			})
			if e := q.InsertOutbox(ctx, salesdb.InsertOutboxParams{
				AggregateType:  "FreightOrder",
				AggregateID:    row.ID,
				EventType:      "sales.freight.delivered",
				Payload:        payload,
				OrganizationID: row.OrganizationID,
				CorrelationID:  corrID,
			}); e != nil {
				return e
			}
		}
		out = freightRowToDTO(salesdb.CreateFreightOrderRow(row), nil)
		return nil
	})
	return out, err
}
