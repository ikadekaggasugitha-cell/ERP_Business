package sse

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
)

// SystemOrgID is the shared platform organization UUID visible to all tenant scopes.
const SystemOrgID = "00000000-0000-0000-0000-000000000000"

// DomainTopics lists all canonical domain event topics bridged to SSE clients.
var DomainTopics = []string{
	"erp.gl.journal.posted.v1",
	"erp.gl.journal.reversed.v1",
	"erp.coa.account.upserted.v1",
	"erp.coa.period.updated.v1",
	"erp.ap.invoice.recorded.v1",
	"erp.ap.debit_note.issued.v1",
	"erp.ar.invoice.issued.v1",
	"erp.ar.invoice.paid.v1",
	"erp.ar.credit_note.issued.v1",
	"erp.ar.invoice.written_off.v1",
	"erp.tax.invoice.issued.v1",
	"erp.tax.efaktur.reported.v1",
	"erp.treasury.payment.settled.v1",
	"erp.treasury.payment.reconciled.v1",
	"erp.cashbank.payment.settled.v1",
	"erp.hr.employee.updated.v1",
	"erp.payroll.run.calculated.v1",
	"erp.payroll.run.completed.v1",
	"erp.payroll.run.approved.v1",
	"erp.payroll.run.posted.v1",
	"erp.procurement.po.approved.v1",
	"erp.procurement.goods.received.v1",
	"erp.inventory.stock.reserved.v1",
	"erp.inventory.goods.issued.v1",
	"erp.inventory.reservation.failed.v1",
	"erp.sales.order.confirmed.v1",
	"erp.sales.delivery.completed.v1",
	"erp.manufacturing.workorder.released.v1",
	"erp.manufacturing.workorder.completed.v1",
	"erp.masterdata.party.upserted.v1",
	"erp.masterdata.item.upserted.v1",
	"erp.masterdata.party_role.upserted.v1",
	"erp.masterdata.partner_function.upserted.v1",
	"erp.org.unit.upserted.v1",
	"erp.org.functional_unit.upserted.v1",
	"erp.org.functional_assignment.upserted.v1",
	"erp.security.role.upserted.v1",
	"erp.user.account.upserted.v1",
	"erp.user.privacy.deletion_requested.v1",
	"erp.workflow.approval.requested.v1",
	"erp.workflow.approval.completed.v1",
	"erp.currency.created.v1",
	"erp.currency.rate.created.v1",
	"erp.currency.rate.updated.v1",
	"erp.dimension.cost_center.upserted.v1",
	"erp.dimension.profit_center.upserted.v1",
	"erp.dimension.allocation_rule.upserted.v1",
	"erp.dimension.allocation_rule.executed.v1",
	"erp.localization.language.updated.v1",
	"erp.localization.bundle.updated.v1",
	"erp.localization.locale_format.updated.v1",
	"erp.fixedasset.asset.acquired.v1",
	"erp.fixedasset.depreciation.posted.v1",
	"erp.fixedasset.asset.disposed.v1",
	"erp.budget.approved.v1",
	"erp.budget.commitment.created.v1",
	"erp.financialclose.period.closed.v1",
	"erp.financialclose.period.locked.v1",
	"erp.financialclose.period.reopened.v1",
	"erp.consolidation.run.finalized.v1",
	"erp.project.billing.approved.v1",
	"erp.asset.movement.completed.v1",
	"erp.asset.verification.recorded.v1",
	"erp.maintenance.workorder.parts_requested.v1",
	"erp.maintenance.workorder.completed.v1",
	"erp.crm.opportunity.won.v1",
	"erp.ap.payment_run.executed.v1",
	"erp.ar.dunning.sent.v1",
	"erp.crm.lead.qualified.v1",
	"erp.crm.lead.converted.v1",
	"erp.dimension.internal_order.settled.v1",
	"erp.financialclose.fx_revaluation.completed.v1",
	"erp.fixedasset.asset.transferred.v1",
	"erp.fixedasset.asset.revalued.v1",
	"erp.hr.expense.reimbursed.v1",
	"erp.inventory.stock_opname.posted.v1",
	"erp.inventory.qm.decision_recorded.v1",
	"erp.maintenance.work_order.created.v1",
	"erp.project.change_order.approved.v1",
	"erp.sales.freight.delivered.v1",
	"erp.treasury.payment.unreconciled.v1",
	"erp.document.uploaded.v1",
	"erp.document.versioned.v1",
	"erp.document.archived.v1",
	"erp.notification.message.sent.v1",
	"erp.notification.webhook.delivered.v1",
	"erp.notification.webhook.received.v1",
	"erp.treasury.bank_account.upserted.v1",
	"erp.hr.compensation.updated.v1",
	"erp.output.document.rendered.v1",
	"erp.output.document.dispatched.v1",
	"erp.job.run.triggered.v1",
	"erp.job.run.completed.v1",
	"erp.job.run.failed.v1",
	"erp.migration.batch.validated.v1",
	"erp.migration.batch.executed.v1",
	"erp.masterdata.item_view.upserted.v1",
	"erp.masterdata.item_variant.upserted.v1",
	"erp.masterdata.item_uom.upserted.v1",
	"erp.procurement.pir.upserted.v1",
	"erp.procurement.delivery_cost.upserted.v1",
	"erp.procurement.subcontract.upserted.v1",
	"erp.procurement.ers.settled.v1",
	"erp.inventory.hu.upserted.v1",
	"erp.inventory.serial.upserted.v1",
	"erp.inventory.pick_wave.created.v1",
	"erp.inventory.pick_wave.picked.v1",
	"erp.inventory.special_stock.created.v1",
	"erp.inventory.special_stock.issued.v1",
	"erp.inventory.qm.certificate.created.v1",
	"erp.inventory.qm.certificate.issued.v1",
	"erp.inventory.qm.capa.created.v1",
	"erp.inventory.qm.capa.updated.v1",
	"erp.inventory.qm.skip_lot.updated.v1",
	"erp.sales.condition_contract.created.v1",
	"erp.sales.condition_contract.settled.v1",
	"erp.sales.order.drop_ship_updated.v1",
	"erp.sales.billing_plan.created.v1",
	"erp.sales.billing_plan.cancelled.v1",
	"erp.ar.credit_account.created.v1",
	"erp.ar.credit_account.updated.v1",
	"erp.ar.credit_document.blocked.v1",
	"erp.ar.credit_document.released.v1",
	"erp.manufacturing.work_order.mto_created.v1",
	"erp.manufacturing.work_order.scheduled.v1",
	"erp.manufacturing.bom_co_product.created.v1",
	"erp.manufacturing.repetitive_order.created.v1",
	"erp.manufacturing.repetitive_order.backflushed.v1",
	"erp.manufacturing.capacity_schedule.created.v1",
	"erp.maintenance.measuring_point.created.v1",
	"erp.maintenance.measurement_reading.recorded.v1",
	"erp.asset.equipment_bom.created.v1",
	"erp.asset.equipment_bom.updated.v1",
	"erp.asset.equipment_bom.deleted.v1",
	"erp.treasury.cash_forecast_line.created.v1",
	"erp.treasury.cash_forecast_line.updated.v1",
	"erp.treasury.cash_forecast_line.deleted.v1",
	"erp.treasury.loan_contract.created.v1",
	"erp.treasury.loan_contract.updated.v1",
	"erp.treasury.loan_contract.deleted.v1",
	"erp.treasury.fx_hedge_contract.created.v1",
	"erp.treasury.fx_hedge_contract.updated.v1",
	"erp.treasury.fx_hedge_contract.deleted.v1",
}

// StreamEvent matches both frontend RealtimeEvent (`timestamp`, `payload`) and Go EventEnvelope (`occurredAt`, `data`).
type StreamEvent struct {
	EventID        string          `json:"eventId"`
	EventType      string          `json:"eventType"`
	AggregateType  string          `json:"aggregateType"`
	AggregateID    string          `json:"aggregateId"`
	OrganizationID string          `json:"organizationId"`
	CorrelationID  string          `json:"correlationId"`
	Timestamp      string          `json:"timestamp"`
	OccurredAt     string          `json:"occurredAt"`
	Payload        json.RawMessage `json:"payload"`
	Data           json.RawMessage `json:"data"`
}

type Subscriber struct {
	ID    uint64
	OrgID string
	Ch    chan StreamEvent
}

type Hub struct {
	mu     sync.RWMutex
	nextID uint64
	byOrg  map[string]map[uint64]*Subscriber
}

func NewHub() *Hub {
	return &Hub{
		byOrg: make(map[string]map[uint64]*Subscriber),
	}
}

func (h *Hub) Subscribe(orgID string) (*Subscriber, func()) {
	orgKey := strings.ToLower(strings.TrimSpace(orgID))
	h.mu.Lock()
	h.nextID++
	sub := &Subscriber{
		ID:    h.nextID,
		OrgID: orgID,
		Ch:    make(chan StreamEvent, 64),
	}
	bucket := h.byOrg[orgKey]
	if bucket == nil {
		bucket = make(map[uint64]*Subscriber)
		h.byOrg[orgKey] = bucket
	}
	bucket[sub.ID] = sub
	h.mu.Unlock()

	cancel := func() {
		h.mu.Lock()
		if bucket := h.byOrg[orgKey]; bucket != nil {
			if existing, ok := bucket[sub.ID]; ok {
				delete(bucket, sub.ID)
				close(existing.Ch)
			}
			if len(bucket) == 0 {
				delete(h.byOrg, orgKey)
			}
		}
		h.mu.Unlock()
	}
	return sub, cancel
}

func sendNonBlocking(bucket map[uint64]*Subscriber, ev StreamEvent) {
	for _, sub := range bucket {
		select {
		case sub.Ch <- ev:
		default:
			// Drop slowest frame rather than blocking Kafka consumers.
		}
	}
}

func (h *Hub) Broadcast(ev StreamEvent) {
	evOrgKey := strings.ToLower(strings.TrimSpace(ev.OrganizationID))
	isSystemOrg := evOrgKey == SystemOrgID
	h.mu.RLock()
	defer h.mu.RUnlock()
	if isSystemOrg {
		for _, bucket := range h.byOrg {
			sendNonBlocking(bucket, ev)
		}
		return
	}
	if evOrgKey != "" {
		sendNonBlocking(h.byOrg[evOrgKey], ev)
	}
	sendNonBlocking(h.byOrg[""], ev)
}

// StartKafkaBridge tails domain topics from Kafka/Redpanda using a single multi-topic
// GroupTopics reader with a per-instance fan-out GroupID so multi-replica gateway pods
// each receive all domain events without 58-reader rebalance storms.
func (h *Hub) StartKafkaBridge(ctx context.Context, brokers []string, groupID string) {
	if len(brokers) == 0 {
		log.Println("sse bridge: no KAFKA_BROKERS configured, live Kafka push disabled")
		return
	}
	instanceGroupID := strings.TrimSpace(groupID)
	if instanceGroupID == "" {
		instanceGroupID = "api-gateway-sse"
	}
	host, _ := os.Hostname()
	if host = strings.TrimSpace(host); host != "" {
		instanceGroupID = instanceGroupID + "-" + host
	} else {
		instanceGroupID = instanceGroupID + "-" + uuid.NewString()[:8]
	}

	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     brokers,
		GroupID:     instanceGroupID,
		GroupTopics: DomainTopics,
		StartOffset: kafka.LastOffset,
		MinBytes:    1,
		MaxBytes:    10e6,
		MaxWait:     500 * time.Millisecond,
	})
	defer r.Close()

	for {
		msg, err := r.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			time.Sleep(time.Second)
			continue
		}
		var env eventbus.Envelope
		if err := json.Unmarshal(msg.Value, &env); err != nil {
			continue
		}
		ts := env.OccurredAt.UTC().Format(time.RFC3339)
		if env.OccurredAt.IsZero() {
			ts = time.Now().UTC().Format(time.RFC3339)
		}
		h.Broadcast(StreamEvent{
			EventID:        env.EventID,
			EventType:      env.EventType,
			AggregateType:  env.AggregateType,
			AggregateID:    env.AggregateID,
			OrganizationID: env.OrganizationID,
			CorrelationID:  env.CorrelationID,
			Timestamp:      ts,
			OccurredAt:     ts,
			Payload:        env.Data,
			Data:           env.Data,
		})
	}
}
