// Package consumer subscribes to all ERP domain topics and appends an
// immutable audit trail record per event with at-least-once de-duplication.
package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/audit-service/internal/auditdb"
	"github.com/sinergiinvestasiproperti/erp/services/audit-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
)

// AllTopics enumerates every ERP domain topic persisted into audit.audit_log.
var AllTopics = []string{
	eventbus.TopicFor("gl.journal.posted"),
	eventbus.TopicFor("gl.journal.reversed"),
	eventbus.TopicFor("coa.account.upserted"),
	eventbus.TopicFor("coa.period.updated"),
	eventbus.TopicFor("ap.invoice.recorded"),
	eventbus.TopicFor("ap.debit_note.issued"),
	eventbus.TopicFor("ar.invoice.issued"),
	eventbus.TopicFor("ar.invoice.paid"),
	eventbus.TopicFor("ar.credit_note.issued"),
	eventbus.TopicFor("ar.invoice.written_off"),
	eventbus.TopicFor("tax.invoice.issued"),
	eventbus.TopicFor("tax.efaktur.reported"),
	eventbus.TopicFor("treasury.payment.settled"),
	eventbus.TopicFor("treasury.payment.reconciled"),
	eventbus.TopicFor("cashbank.payment.settled"),
	eventbus.TopicFor("hr.employee.updated"),
	eventbus.TopicFor("payroll.run.calculated"),
	eventbus.TopicFor("payroll.run.completed"),
	eventbus.TopicFor("payroll.run.approved"),
	eventbus.TopicFor("payroll.run.posted"),
	eventbus.TopicFor("procurement.po.approved"),
	eventbus.TopicFor("procurement.goods.received"),
	eventbus.TopicFor("inventory.stock.reserved"),
	eventbus.TopicFor("inventory.goods.issued"),
	eventbus.TopicFor("inventory.reservation.failed"),
	eventbus.TopicFor("sales.order.confirmed"),
	eventbus.TopicFor("sales.delivery.completed"),
	eventbus.TopicFor("manufacturing.workorder.released"),
	eventbus.TopicFor("manufacturing.workorder.completed"),
	eventbus.TopicFor("masterdata.party.upserted"),
	eventbus.TopicFor("masterdata.item.upserted"),
	eventbus.TopicFor("masterdata.party_role.upserted"),
	eventbus.TopicFor("masterdata.partner_function.upserted"),
	eventbus.TopicFor("org.unit.upserted"),
	eventbus.TopicFor("org.functional_unit.upserted"),
	eventbus.TopicFor("org.functional_assignment.upserted"),
	eventbus.TopicFor("security.role.upserted"),
	eventbus.TopicFor("user.account.upserted"),
	eventbus.TopicFor("user.privacy.deletion_requested"),
	eventbus.TopicFor("workflow.approval.requested"),
	eventbus.TopicFor("workflow.approval.completed"),
	eventbus.TopicFor("currency.created"),
	eventbus.TopicFor("currency.rate.created"),
	eventbus.TopicFor("currency.rate.updated"),
	eventbus.TopicFor("dimension.cost_center.upserted"),
	eventbus.TopicFor("dimension.profit_center.upserted"),
	eventbus.TopicFor("dimension.allocation_rule.upserted"),
	eventbus.TopicFor("dimension.allocation_rule.executed"),
	eventbus.TopicFor("localization.language.updated"),
	eventbus.TopicFor("localization.bundle.updated"),
	eventbus.TopicFor("localization.locale_format.updated"),
	eventbus.TopicFor("fixedasset.asset.acquired"),
	eventbus.TopicFor("fixedasset.depreciation.posted"),
	eventbus.TopicFor("fixedasset.asset.disposed"),
	eventbus.TopicFor("budget.approved"),
	eventbus.TopicFor("budget.commitment.created"),
	eventbus.TopicFor("financialclose.period.closed"),
	eventbus.TopicFor("financialclose.period.locked"),
	eventbus.TopicFor("financialclose.period.reopened"),
	eventbus.TopicFor("consolidation.run.finalized"),
	eventbus.TopicFor("project.billing.approved"),
	eventbus.TopicFor("asset.movement.completed"),
	eventbus.TopicFor("asset.verification.recorded"),
	eventbus.TopicFor("maintenance.workorder.parts_requested"),
	eventbus.TopicFor("maintenance.workorder.completed"),
	eventbus.TopicFor("crm.opportunity.won"),
	eventbus.TopicFor("ap.payment_run.executed"),
	eventbus.TopicFor("ar.dunning.sent"),
	eventbus.TopicFor("crm.lead.qualified"),
	eventbus.TopicFor("crm.lead.converted"),
	eventbus.TopicFor("dimension.internal_order.settled"),
	eventbus.TopicFor("financialclose.fx_revaluation.completed"),
	eventbus.TopicFor("fixedasset.asset.transferred"),
	eventbus.TopicFor("fixedasset.asset.revalued"),
	eventbus.TopicFor("hr.expense.reimbursed"),
	eventbus.TopicFor("inventory.stock_opname.posted"),
	eventbus.TopicFor("inventory.qm.decision_recorded"),
	eventbus.TopicFor("maintenance.work_order.created"),
	eventbus.TopicFor("project.change_order.approved"),
	eventbus.TopicFor("sales.freight.delivered"),
	eventbus.TopicFor("treasury.payment.unreconciled"),
	eventbus.TopicFor("document.uploaded"),
	eventbus.TopicFor("document.versioned"),
	eventbus.TopicFor("document.archived"),
	eventbus.TopicFor("notification.message.sent"),
	eventbus.TopicFor("notification.webhook.delivered"),
	eventbus.TopicFor("notification.webhook.received"),
	eventbus.TopicFor("treasury.bank_account.upserted"),
	eventbus.TopicFor("hr.compensation.updated"),
	eventbus.TopicFor("output.document.rendered"),
	eventbus.TopicFor("output.document.dispatched"),
	eventbus.TopicFor("job.run.triggered"),
	eventbus.TopicFor("job.run.completed"),
	eventbus.TopicFor("job.run.failed"),
	eventbus.TopicFor("migration.batch.validated"),
	eventbus.TopicFor("migration.batch.executed"),
	eventbus.TopicFor("masterdata.item_view.upserted"),
	eventbus.TopicFor("masterdata.item_variant.upserted"),
	eventbus.TopicFor("masterdata.item_uom.upserted"),
	eventbus.TopicFor("procurement.pir.upserted"),
	eventbus.TopicFor("procurement.delivery_cost.upserted"),
	eventbus.TopicFor("procurement.subcontract.upserted"),
	eventbus.TopicFor("procurement.ers.settled"),
	eventbus.TopicFor("inventory.hu.upserted"),
	eventbus.TopicFor("inventory.serial.upserted"),
	eventbus.TopicFor("inventory.pick_wave.created"),
	eventbus.TopicFor("inventory.pick_wave.picked"),
	eventbus.TopicFor("inventory.special_stock.created"),
	eventbus.TopicFor("inventory.special_stock.issued"),
	eventbus.TopicFor("inventory.qm.certificate.created"),
	eventbus.TopicFor("inventory.qm.certificate.issued"),
	eventbus.TopicFor("inventory.qm.capa.created"),
	eventbus.TopicFor("inventory.qm.capa.updated"),
	eventbus.TopicFor("inventory.qm.skip_lot.updated"),
	eventbus.TopicFor("sales.condition_contract.created"),
	eventbus.TopicFor("sales.condition_contract.settled"),
	eventbus.TopicFor("sales.order.drop_ship_updated"),
	eventbus.TopicFor("sales.billing_plan.created"),
	eventbus.TopicFor("sales.billing_plan.cancelled"),
	eventbus.TopicFor("ar.credit_account.created"),
	eventbus.TopicFor("ar.credit_account.updated"),
	eventbus.TopicFor("ar.credit_document.blocked"),
	eventbus.TopicFor("ar.credit_document.released"),
	eventbus.TopicFor("manufacturing.work_order.mto_created"),
	eventbus.TopicFor("manufacturing.work_order.scheduled"),
	eventbus.TopicFor("manufacturing.bom_co_product.created"),
	eventbus.TopicFor("manufacturing.repetitive_order.created"),
	eventbus.TopicFor("manufacturing.repetitive_order.backflushed"),
	eventbus.TopicFor("manufacturing.capacity_schedule.created"),
	eventbus.TopicFor("maintenance.measuring_point.created"),
	eventbus.TopicFor("maintenance.measurement_reading.recorded"),
	eventbus.TopicFor("asset.equipment_bom.created"),
	eventbus.TopicFor("asset.equipment_bom.updated"),
	eventbus.TopicFor("asset.equipment_bom.deleted"),
	eventbus.TopicFor("treasury.cash_forecast_line.created"),
	eventbus.TopicFor("treasury.cash_forecast_line.updated"),
	eventbus.TopicFor("treasury.cash_forecast_line.deleted"),
	eventbus.TopicFor("treasury.loan_contract.created"),
	eventbus.TopicFor("treasury.loan_contract.updated"),
	eventbus.TopicFor("treasury.loan_contract.deleted"),
	eventbus.TopicFor("treasury.fx_hedge_contract.created"),
	eventbus.TopicFor("treasury.fx_hedge_contract.updated"),
	eventbus.TopicFor("treasury.fx_hedge_contract.deleted"),
}

// Recorder persists processed domain events into audit_db.
type Recorder interface {
	RecordFromEvent(ctx context.Context, scope []uuid.UUID, proc auditdb.MarkEventProcessedParams, entry auditdb.RecordAuditLogParams, doc *repository.ChangeDocument) (bool, error)
}

// Consumer wraps an eventbus.Consumer wired to an audit Recorder.
type Consumer struct {
	repo Recorder
	c    *eventbus.Consumer
}

// New constructs a Kafka consumer subscribed to AllTopics.
func New(repo Recorder, brokers []string) *Consumer {
	return &Consumer{
		repo: repo,
		c:    eventbus.NewConsumer(brokers, "audit-service-v1", AllTopics),
	}
}

// NewHandler creates a Consumer without Kafka connections for unit tests.
func NewHandler(repo Recorder) *Consumer {
	return &Consumer{repo: repo}
}

// Run blocks consuming domain events until ctx is cancelled.
func (h *Consumer) Run(ctx context.Context) error {
	return h.c.Run(ctx, h.Handle)
}

// Handle validates one Envelope and records it atomically into audit_db.
// Deterministic envelope errors wrap eventbus.ErrPoison for DLQ routing.
func (h *Consumer) Handle(ctx context.Context, env eventbus.Envelope) error {
	eventID, err := parseRequiredUUID("eventId", env.EventID)
	if err != nil {
		return eventbus.ErrPoison{Err: err}
	}
	eventType := strings.TrimSpace(env.EventType)
	if eventType == "" {
		return eventbus.ErrPoison{Err: fmt.Errorf("missing eventType")}
	}
	orgID, err := parseOrganizationID(eventType, env.OrganizationID)
	if err != nil {
		return eventbus.ErrPoison{Err: err}
	}
	corrID := uuid.New()
	if strings.TrimSpace(env.CorrelationID) != "" {
		parsedCorr, err := uuid.Parse(strings.TrimSpace(env.CorrelationID))
		if err != nil {
			return eventbus.ErrPoison{Err: fmt.Errorf("invalid correlationId: %w", err)}
		}
		corrID = parsedCorr
	}

	var entityPtr *uuid.UUID
	if strings.TrimSpace(env.AggregateID) != "" {
		if eid, err := uuid.Parse(strings.TrimSpace(env.AggregateID)); err == nil && eid != uuid.Nil {
			entityPtr = &eid
		}
	}
	entityType := strings.TrimSpace(env.AggregateType)
	if entityType == "" {
		entityType = eventType
	}
	occurredAt := env.OccurredAt
	if occurredAt.IsZero() {
		occurredAt = time.Now().UTC()
	}
	afterValue := env.Data
	if len(afterValue) == 0 || !json.Valid(afterValue) {
		afterValue = []byte("{}")
	}
	actorPtr := extractActorID(afterValue)
	doc, beforeValue, reason := buildChangeDocument(
		eventType, entityType, entityPtr, actorPtr, corrID, afterValue,
	)

	_, err = h.repo.RecordFromEvent(
		ctx,
		[]uuid.UUID{orgID},
		auditdb.MarkEventProcessedParams{
			EventID:   eventID,
			EventType: eventType,
		},
		auditdb.RecordAuditLogParams{
			OccurredAt:     pgtype.Timestamptz{Time: occurredAt.UTC(), Valid: true},
			OrganizationID: orgID,
			ActorID:        actorPtr,
			Action:         eventType,
			EntityType:     entityType,
			EntityID:       entityPtr,
			BeforeValue:    beforeValue,
			AfterValue:     afterValue,
			Reason:         reason,
			CorrelationID:  corrID,
		},
		doc,
	)
	return err
}

// extractActorID inspects top-level actor/user UUID fields in the event payload
// so audit_log.actor_id captures who triggered the domain event when present.
func extractActorID(data []byte) *uuid.UUID {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil
	}
	for _, key := range []string{"actorId", "userId", "approvedBy", "postedBy", "settledBy", "reversedBy", "updatedBy", "createdBy"} {
		val, ok := raw[key]
		if !ok {
			continue
		}
		var s string
		if err := json.Unmarshal(val, &s); err != nil {
			continue
		}
		if u, err := uuid.Parse(strings.TrimSpace(s)); err == nil && u != uuid.Nil {
			return &u
		}
	}
	return nil
}

func parseRequiredUUID(field, raw string) (uuid.UUID, error) {
	u, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil || u == uuid.Nil {
		return uuid.Nil, fmt.Errorf("invalid or empty %s", field)
	}
	return u, nil
}

// parseOrganizationID allows the platform system organization UUID (uuid.Nil)
// for globally scoped currency domain events, while rejecting uuid.Nil on
// tenant-scoped events to prevent accidental cross-tenant visibility.
func parseOrganizationID(eventType, raw string) (uuid.UUID, error) {
	u, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid or empty organizationId")
	}
	if u == uuid.Nil && !strings.HasPrefix(eventType, "currency.") {
		return uuid.Nil, fmt.Errorf("invalid or empty organizationId")
	}
	return u, nil
}

// Close releases Kafka reader and DLQ writer handles.
func (h *Consumer) Close() error {
	if h == nil || h.c == nil {
		return nil
	}
	return h.c.Close()
}
