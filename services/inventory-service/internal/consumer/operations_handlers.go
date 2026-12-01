package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/inventory-service/internal/inventorydb"
	"github.com/sinergiinvestasiproperti/erp/services/inventory-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (x *Consumer) handleOrgUnitUpserted(ctx context.Context, env eventbus.Envelope) error {
	org, err := uuid.Parse(env.OrganizationID)
	if err != nil {
		return &eventbus.ErrPoison{Err: fmt.Errorf("invalid organizationId %q: %w", env.OrganizationID, err)}
	}
	var p struct {
		Code                   string `json:"code"`
		Name                   string `json:"name"`
		TypeCode               string `json:"typeCode"`
		AutoProvisionWarehouse bool   `json:"autoProvisionWarehouse"`
	}
	if len(env.Data) > 0 {
		if err := json.Unmarshal(env.Data, &p); err != nil {
			return &eventbus.ErrPoison{Err: fmt.Errorf("invalid org.unit.upserted payload: %w", err)}
		}
	}
	if !p.AutoProvisionWarehouse {
		return nil
	}
	switch strings.ToUpper(strings.TrimSpace(p.TypeCode)) {
	case "WAREHOUSE", "PROJECT_SITE", "BRANCH", "PLACE":
	default:
		return nil
	}
	code := strings.TrimSpace(p.Code)
	name := strings.TrimSpace(p.Name)
	if code == "" || name == "" {
		return nil
	}
	whCode := "WH-" + code
	if strings.HasPrefix(strings.ToUpper(code), "WH-") {
		whCode = code
	}
	if len(whCode) > 50 {
		whCode = whCode[:50]
	}
	orgRef, err := uuid.Parse(env.AggregateID)
	if err != nil {
		orgRef = org
	}
	_, err = x.repo.CreateWarehouse(ctx, []uuid.UUID{org}, inventorydb.CreateWarehouseParams{
		OrganizationID:    org,
		Code:              whCode,
		Name:              name,
		OrganizationRefID: orgRef,
		CreatedBy:         sysActor,
	})
	if err != nil && platform.ClassifyPGError(err) == platform.PGUnique {
		return nil
	}
	return err
}

func (x *Consumer) handleWorkOrderCompleted(ctx context.Context, env eventbus.Envelope) error {
	org, eventID, corr, err := parseEventHeader(env)
	if err != nil {
		return err
	}
	var p struct {
		WoNo          string `json:"woNo"`
		ProductItemID string `json:"productItemId"`
		ProducedQty   string `json:"producedQty"`
		PlannedQty    string `json:"plannedQty"`
		WarehouseID   string `json:"warehouseId"`
		UnitCost      string `json:"unitCost"`
		TotalCost     string `json:"totalCost"`
		BomLines      []struct {
			ComponentItemID string `json:"componentItemId"`
			ItemID          string `json:"itemId"`
			Quantity        string `json:"quantity"`
		} `json:"bomLines"`
	}
	if len(env.Data) > 0 {
		if err := json.Unmarshal(env.Data, &p); err != nil {
			return &eventbus.ErrPoison{Err: fmt.Errorf("invalid manufacturing.workorder.completed payload: %w", err)}
		}
	}
	itemID, err := uuid.Parse(strings.TrimSpace(p.ProductItemID))
	if err != nil {
		return &eventbus.ErrPoison{Err: fmt.Errorf("invalid productItemId %q: %w", p.ProductItemID, err)}
	}
	rawQty := strings.TrimSpace(p.ProducedQty)
	if rawQty == "" {
		rawQty = strings.TrimSpace(p.PlannedQty)
	}
	qtyNum, err := platform.ParseNumeric(rawQty)
	if err != nil {
		return &eventbus.ErrPoison{Err: fmt.Errorf("invalid producedQty %q: %w", rawQty, err)}
	}
	qtyRat := platform.NumericToRat(qtyNum)
	if qtyRat == nil || qtyRat.Sign() <= 0 {
		return &eventbus.ErrPoison{Err: fmt.Errorf("producedQty must be > 0, got %q", rawQty)}
	}
	var whPtr *uuid.UUID
	if strings.TrimSpace(p.WarehouseID) != "" {
		if wh, err := uuid.Parse(strings.TrimSpace(p.WarehouseID)); err == nil {
			whPtr = &wh
		}
	}
	unitCostNum, _ := platform.ParseNumeric("0")
	if strings.TrimSpace(p.UnitCost) != "" {
		if uc, err := platform.ParseNumeric(strings.TrimSpace(p.UnitCost)); err == nil {
			if r := platform.NumericToRat(uc); r != nil && r.Sign() >= 0 {
				unitCostNum = uc
			}
		}
	} else if strings.TrimSpace(p.TotalCost) != "" {
		if tc, err := platform.ParseNumeric(strings.TrimSpace(p.TotalCost)); err == nil {
			if r := platform.NumericToRat(tc); r != nil && r.Sign() > 0 {
				perUnit := new(big.Rat).Quo(r, qtyRat)
				if uc, err := platform.RatToNumeric(perUnit, 4); err == nil {
					unitCostNum = uc
				}
			}
		}
	}
	lines := make([]repository.StockLineRequest, 0, 1+len(p.BomLines))
	lines = append(lines, repository.StockLineRequest{
		ItemID:    itemID,
		Qty:       qtyNum,
		UnitPrice: unitCostNum,
	})
	for _, bl := range p.BomLines {
		cidStr := strings.TrimSpace(bl.ComponentItemID)
		if cidStr == "" {
			cidStr = strings.TrimSpace(bl.ItemID)
		}
		cid, err := uuid.Parse(cidStr)
		if err != nil {
			continue
		}
		bq, err := platform.ParseNumeric(strings.TrimSpace(bl.Quantity))
		if err != nil {
			continue
		}
		if bqr := platform.NumericToRat(bq); bqr != nil && bqr.Sign() > 0 {
			if negBQ, err := platform.RatToNumeric(new(big.Rat).Neg(bqr), 4); err == nil {
				lines = append(lines, repository.StockLineRequest{
					ItemID: cid,
					Qty:    negBQ,
				})
			}
		}
	}
	ref := strings.TrimSpace(p.WoNo)
	if ref == "" {
		ref = env.AggregateID
	}
	_, err = x.repo.ReceiveProcurementGoods(ctx, org, corr, sysActor, eventMoveDate(env), "WO-"+ref, whPtr, lines,
		inventorydb.MarkEventProcessedParams{EventID: eventID, EventType: env.EventType})
	return err
}

func (x *Consumer) handleMaintenancePartsRequested(ctx context.Context, env eventbus.Envelope) error {
	org, eventID, corr, err := parseEventHeader(env)
	if err != nil {
		return err
	}
	aggID, err := uuid.Parse(env.AggregateID)
	if err != nil {
		return &eventbus.ErrPoison{Err: fmt.Errorf("invalid aggregateId %q: %w", env.AggregateID, err)}
	}
	var p struct {
		WoNo        string `json:"woNo"`
		ItemID      string `json:"itemId"`
		Quantity    string `json:"quantity"`
		UnitCost    string `json:"unitCost"`
		WarehouseID string `json:"warehouseId"`
	}
	if len(env.Data) > 0 {
		if err := json.Unmarshal(env.Data, &p); err != nil {
			return &eventbus.ErrPoison{Err: fmt.Errorf("invalid maintenance.workorder.parts_requested payload: %w", err)}
		}
	}
	itemID, err := uuid.Parse(strings.TrimSpace(p.ItemID))
	if err != nil {
		return &eventbus.ErrPoison{Err: fmt.Errorf("invalid itemId %q: %w", p.ItemID, err)}
	}
	qtyNum, err := platform.ParseNumeric(strings.TrimSpace(p.Quantity))
	if err != nil {
		return &eventbus.ErrPoison{Err: fmt.Errorf("invalid quantity %q: %w", p.Quantity, err)}
	}
	qtyRat := platform.NumericToRat(qtyNum)
	if qtyRat == nil || qtyRat.Sign() <= 0 {
		return &eventbus.ErrPoison{Err: fmt.Errorf("quantity must be > 0, got %q", p.Quantity)}
	}
	costNum, _ := platform.ParseOptionalNumeric(p.UnitCost)
	totalCostStr := "0.0000"
	if cr := platform.NumericToRat(costNum); cr != nil && cr.Sign() > 0 {
		if totNum, err := platform.RatToNumeric(new(big.Rat).Mul(qtyRat, cr), 4); err == nil {
			totalCostStr = platform.FormatNumeric(totNum, 4)
		}
	}
	var whPtr *uuid.UUID
	if strings.TrimSpace(p.WarehouseID) != "" {
		if wh, err := uuid.Parse(strings.TrimSpace(p.WarehouseID)); err == nil {
			whPtr = &wh
		}
	}
	ref := "MNT-" + strings.TrimSpace(p.WoNo)
	if ref == "MNT-" {
		ref = "MNT-" + env.AggregateID
	}
	qtyStr := platform.FormatNumeric(qtyNum, 4)
	okPayload, _ := json.Marshal(map[string]any{
		"reference":       ref,
		"sourceEventType": env.EventType,
		"itemId":          itemID.String(),
		"qty":             qtyStr,
		"issuedQty":       qtyStr,
		"amount":          totalCostStr,
		"cogsAmount":      totalCostStr,
	})
	failPayload, _ := json.Marshal(map[string]any{
		"reference":       ref,
		"sourceEventType": env.EventType,
		"itemId":          itemID.String(),
		"reason":          "insufficient spare parts stock",
	})
	evOK := inventorydb.InsertOutboxParams{
		AggregateType: "StockReservation", AggregateID: aggID, EventType: "inventory.goods.issued",
		Payload: okPayload, OrganizationID: org, CorrelationID: corr,
	}
	evFail := inventorydb.InsertOutboxParams{
		AggregateType: "StockReservation", AggregateID: aggID, EventType: "inventory.reservation.failed",
		Payload: failPayload, OrganizationID: org, CorrelationID: corr,
	}
	lines := []repository.StockLineRequest{{ItemID: itemID, Qty: qtyNum, UnitPrice: costNum}}
	_, err = x.repo.FulfillSalesOrder(ctx, org, corr, sysActor, eventMoveDate(env), ref, whPtr, lines,
		inventorydb.MarkEventProcessedParams{EventID: eventID, EventType: env.EventType}, evOK, evFail)
	return err
}
