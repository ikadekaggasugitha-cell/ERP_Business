// Package consumer implements inventory-service's Kafka ingest:
//   - sales.order.confirmed -> atomic stock_balance check/deduction -> inventory.goods.issued or inventory.reservation.failed
//   - procurement.goods.received -> atomic stock_balance receipt increment & Receipt stock_movement
package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/inventory-service/internal/inventorydb"
	"github.com/sinergiinvestasiproperti/erp/services/inventory-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

// Topics lists operational events consumed by inventory-service.
var Topics = []string{
	eventbus.TopicFor("sales.order.confirmed"),
	eventbus.TopicFor("procurement.goods.received"),
	eventbus.TopicFor("manufacturing.workorder.completed"),
	eventbus.TopicFor("maintenance.workorder.parts_requested"),
	eventbus.TopicFor("org.unit.upserted"),
}

var sysActor = uuid.MustParse("00000000-0000-0000-0000-0000000000c1")

// EventStore abstracts inventory repository methods invoked by the Kafka consumer.
type EventStore interface {
	FulfillSalesOrder(ctx context.Context, org, corr, actor uuid.UUID, moveDate pgtype.Date, ref string, warehouseID *uuid.UUID, lines []repository.StockLineRequest, mark inventorydb.MarkEventProcessedParams, evOK, evFail inventorydb.InsertOutboxParams) (bool, error)
	ReceiveProcurementGoods(ctx context.Context, org, corr, actor uuid.UUID, moveDate pgtype.Date, ref string, warehouseID *uuid.UUID, lines []repository.StockLineRequest, mark inventorydb.MarkEventProcessedParams) (bool, error)
	CreateWarehouse(ctx context.Context, scope []uuid.UUID, arg inventorydb.CreateWarehouseParams) (inventorydb.CreateWarehouseRow, error)
}

type soLinePayload struct {
	ItemID    string `json:"itemId"`
	OrderQty  string `json:"orderQty"`
	Qty       string `json:"qty"`
	UnitPrice string `json:"unitPrice"`
}

type soPayload struct {
	SoNo         string          `json:"soNo"`
	CustomerID   string          `json:"customerId,omitempty"`
	CurrencyCode string          `json:"currencyCode,omitempty"`
	TotalAmount  string          `json:"totalAmount"`
	WarehouseID  string          `json:"warehouseId,omitempty"`
	Lines        []soLinePayload `json:"lines"`
}

type grLinePayload struct {
	ItemID    string `json:"itemId"`
	Qty       string `json:"qty"`
	UnitPrice string `json:"unitPrice"`
}

type grPayload struct {
	PoNo        string          `json:"poNo"`
	GrNo        string          `json:"grNo"`
	WarehouseID string          `json:"warehouseId"`
	Lines       []grLinePayload `json:"lines"`
}

// Consumer subscribes to Saga and goods-received events for inventory-service.
type Consumer struct {
	repo EventStore
	c    *eventbus.Consumer
}

// New constructs an inventory event Consumer.
func New(repo EventStore, brokers []string) *Consumer {
	return &Consumer{repo: repo, c: eventbus.NewConsumer(brokers, "inventory-service", Topics)}
}

// Run starts consuming events until ctx is cancelled.
func (x *Consumer) Run(ctx context.Context) error { return x.c.Run(ctx, x.Handle) }

// Close releases underlying Kafka reader resources.
func (x *Consumer) Close() error { return x.c.Close() }

// Handle processes a single inbound envelope, routing poison messages to DLQ.
func (x *Consumer) Handle(ctx context.Context, env eventbus.Envelope) error {
	switch env.EventType {
	case "sales.order.confirmed":
		return x.handleSalesOrderConfirmed(ctx, env)
	case "procurement.goods.received":
		return x.handleGoodsReceived(ctx, env)
	case "manufacturing.workorder.completed":
		return x.handleWorkOrderCompleted(ctx, env)
	case "maintenance.workorder.parts_requested":
		return x.handleMaintenancePartsRequested(ctx, env)
	case "org.unit.upserted":
		return x.handleOrgUnitUpserted(ctx, env)
	default:
		return nil
	}
}

func parseEventHeader(env eventbus.Envelope) (org, eventID, corr uuid.UUID, err error) {
	org, err = uuid.Parse(env.OrganizationID)
	if err != nil {
		return uuid.Nil, uuid.Nil, uuid.Nil, &eventbus.ErrPoison{Err: fmt.Errorf("invalid organizationId %q: %w", env.OrganizationID, err)}
	}
	eventID, err = uuid.Parse(env.EventID)
	if err != nil {
		return uuid.Nil, uuid.Nil, uuid.Nil, &eventbus.ErrPoison{Err: fmt.Errorf("invalid eventId %q: %w", env.EventID, err)}
	}
	corr, err = uuid.Parse(env.CorrelationID)
	if err != nil {
		corr = eventID
	}
	return org, eventID, corr, nil
}

func eventMoveDate(env eventbus.Envelope) pgtype.Date {
	ts := env.OccurredAt
	if ts.IsZero() {
		ts = time.Now().UTC()
	}
	return pgtype.Date{Time: ts.UTC(), Valid: true}
}

func (x *Consumer) handleSalesOrderConfirmed(ctx context.Context, env eventbus.Envelope) error {
	org, eventID, corr, err := parseEventHeader(env)
	if err != nil {
		return err
	}
	soID, err := uuid.Parse(env.AggregateID)
	if err != nil {
		return &eventbus.ErrPoison{Err: fmt.Errorf("invalid aggregateId %q: %w", env.AggregateID, err)}
	}

	var p soPayload
	if len(env.Data) > 0 {
		if err := json.Unmarshal(env.Data, &p); err != nil {
			return &eventbus.ErrPoison{Err: fmt.Errorf("invalid sales.order.confirmed payload: %w", err)}
		}
	}
	ref := strings.TrimSpace(p.SoNo)
	if ref == "" {
		ref = env.AggregateID
	}
	amount := strings.TrimSpace(p.TotalAmount)
	if amount == "" {
		amount = "0"
	}

	var whPtr *uuid.UUID
	if strings.TrimSpace(p.WarehouseID) != "" {
		wh, err := uuid.Parse(strings.TrimSpace(p.WarehouseID))
		if err != nil {
			return &eventbus.ErrPoison{Err: fmt.Errorf("invalid warehouseId %q: %w", p.WarehouseID, err)}
		}
		whPtr = &wh
	}

	lines := make([]repository.StockLineRequest, 0, len(p.Lines))
	for _, l := range p.Lines {
		itemID, err := uuid.Parse(l.ItemID)
		if err != nil {
			return &eventbus.ErrPoison{Err: fmt.Errorf("invalid line itemId %q: %w", l.ItemID, err)}
		}
		rawQty := strings.TrimSpace(l.OrderQty)
		if rawQty == "" {
			rawQty = strings.TrimSpace(l.Qty)
		}
		qtyNum, err := platform.ParseNumeric(rawQty)
		if err != nil {
			return &eventbus.ErrPoison{Err: fmt.Errorf("invalid line qty %q: %w", rawQty, err)}
		}
		priceNum, _ := platform.ParseOptionalNumeric(l.UnitPrice)
		lines = append(lines, repository.StockLineRequest{
			ItemID:    itemID,
			Qty:       qtyNum,
			UnitPrice: priceNum,
		})
	}

	okMap := map[string]any{
		"reference":       ref,
		"amount":          amount,
		"totalAmount":     amount,
		"sourceEventType": env.EventType,
	}
	if cid := strings.TrimSpace(p.CustomerID); cid != "" {
		okMap["customerId"] = cid
	}
	if cc := strings.TrimSpace(p.CurrencyCode); cc != "" {
		okMap["currencyCode"] = cc
	}
	okPayload, _ := json.Marshal(okMap)
	failPayload, _ := json.Marshal(map[string]any{
		"reference":       ref,
		"amount":          amount,
		"sourceEventType": env.EventType,
		"reason":          "insufficient stock",
	})
	evOK := inventorydb.InsertOutboxParams{
		AggregateType:  "StockReservation",
		AggregateID:    soID,
		EventType:      "inventory.goods.issued",
		Payload:        okPayload,
		OrganizationID: org,
		CorrelationID:  corr,
	}
	evFail := inventorydb.InsertOutboxParams{
		AggregateType:  "StockReservation",
		AggregateID:    soID,
		EventType:      "inventory.reservation.failed",
		Payload:        failPayload,
		OrganizationID: org,
		CorrelationID:  corr,
	}
	_, err = x.repo.FulfillSalesOrder(ctx, org, corr, sysActor, eventMoveDate(env), ref, whPtr, lines,
		inventorydb.MarkEventProcessedParams{EventID: eventID, EventType: env.EventType}, evOK, evFail)
	return err
}

func (x *Consumer) handleGoodsReceived(ctx context.Context, env eventbus.Envelope) error {
	org, eventID, corr, err := parseEventHeader(env)
	if err != nil {
		return err
	}
	var p grPayload
	if len(env.Data) > 0 {
		if err := json.Unmarshal(env.Data, &p); err != nil {
			return &eventbus.ErrPoison{Err: fmt.Errorf("invalid procurement.goods.received payload: %w", err)}
		}
	}
	var whPtr *uuid.UUID
	if strings.TrimSpace(p.WarehouseID) != "" {
		if wh, err := uuid.Parse(strings.TrimSpace(p.WarehouseID)); err == nil {
			whPtr = &wh
		}
	}
	lines := make([]repository.StockLineRequest, 0, len(p.Lines))
	for _, l := range p.Lines {
		itemID, err := uuid.Parse(l.ItemID)
		if err != nil {
			return &eventbus.ErrPoison{Err: fmt.Errorf("invalid gr line itemId %q: %w", l.ItemID, err)}
		}
		qtyNum, err := platform.ParseNumeric(l.Qty)
		if err != nil {
			return &eventbus.ErrPoison{Err: fmt.Errorf("invalid gr line qty %q: %w", l.Qty, err)}
		}
		priceNum, _ := platform.ParseOptionalNumeric(l.UnitPrice)
		lines = append(lines, repository.StockLineRequest{
			ItemID:    itemID,
			Qty:       qtyNum,
			UnitPrice: priceNum,
		})
	}
	ref := strings.TrimSpace(p.GrNo)
	if ref == "" {
		ref = strings.TrimSpace(p.PoNo)
	}
	if ref == "" {
		ref = env.AggregateID
	}
	_, err = x.repo.ReceiveProcurementGoods(ctx, org, corr, sysActor, eventMoveDate(env), ref, whPtr, lines,
		inventorydb.MarkEventProcessedParams{EventID: eventID, EventType: env.EventType})
	return err
}
