// Package consumer subscribes to business domain events (PO approved,
// delivery completed, invoice issued, payroll posted), picks an output
// template through BRF+ determination rules, and renders/archives the PDF.
package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/output-service/internal/outdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
)

// Topics lists domain events consumed by output-service.
var Topics = []string{
	eventbus.TopicFor("procurement.po.approved"),
	eventbus.TopicFor("sales.delivery.completed"),
	eventbus.TopicFor("ar.invoice.issued"),
	eventbus.TopicFor("payroll.run.posted"),
}

var sysActor = uuid.MustParse("00000000-0000-0000-0000-0000000000f2")

var docTypes = map[string]string{
	"procurement.po.approved":  "PO",
	"sales.delivery.completed": "Delivery",
	"ar.invoice.issued":        "Invoice",
	"payroll.run.posted":       "Payslip",
}

// Store abstracts the output repository operations needed by the consumer.
type Store interface {
	ConsumeAndCreateJob(ctx context.Context, scope []uuid.UUID, mark outdb.MarkEventProcessedParams, arg outdb.CreateJobParams) (*outdb.OutOutputJob, error)
}

// Renderer renders and archives a pending output job.
type Renderer interface {
	Render(ctx context.Context, scope []uuid.UUID, actor, corr uuid.UUID, job outdb.OutOutputJob) (outdb.OutOutputJob, error)
}

type Consumer struct {
	repo   Store
	render Renderer
	c      *eventbus.Consumer
}

func New(repo Store, renderer Renderer, brokers []string) *Consumer {
	return &Consumer{
		repo:   repo,
		render: renderer,
		c:      eventbus.NewConsumer(brokers, "output-service", Topics),
	}
}

// NewHandler constructs a Consumer without Kafka readers for unit tests.
func NewHandler(repo Store, renderer Renderer) *Consumer {
	return &Consumer{repo: repo, render: renderer}
}

func (x *Consumer) Run(ctx context.Context) error { return x.c.Run(ctx, x.Handle) }

func (x *Consumer) Close() error {
	if x.c != nil {
		return x.c.Close()
	}
	return nil
}

func (x *Consumer) Handle(ctx context.Context, env eventbus.Envelope) error {
	docType, ok := docTypes[env.EventType]
	if !ok {
		return nil
	}
	orgID, err := uuid.Parse(strings.TrimSpace(env.OrganizationID))
	if err != nil {
		return &eventbus.ErrPoison{Err: fmt.Errorf("invalid organizationId %q: %w", env.OrganizationID, err)}
	}
	evID, err := uuid.Parse(strings.TrimSpace(env.EventID))
	if err != nil {
		return &eventbus.ErrPoison{Err: fmt.Errorf("invalid eventId %q: %w", env.EventID, err)}
	}
	entityID, err := resolveEntityID(env)
	if err != nil {
		return &eventbus.ErrPoison{Err: fmt.Errorf("%s payload: %w", env.EventType, err)}
	}
	payload := env.Data
	if len(payload) == 0 {
		payload = json.RawMessage(`{}`)
	}
	if !json.Valid(payload) {
		return &eventbus.ErrPoison{Err: fmt.Errorf("%s payload is not valid JSON", env.EventType)}
	}
	corr := evID
	if c, err := uuid.Parse(strings.TrimSpace(env.CorrelationID)); err == nil && c != uuid.Nil {
		corr = c
	}

	job, err := x.repo.ConsumeAndCreateJob(
		ctx,
		[]uuid.UUID{orgID},
		outdb.MarkEventProcessedParams{EventID: evID, EventType: env.EventType},
		outdb.CreateJobParams{
			OrganizationID: orgID,
			JobNo:          "OUT-" + strings.ToUpper(uuid.NewString()),
			DocumentType:   docType,
			EntityID:       entityID,
			Channel:        "PRINT",
			Status:         "Pending",
			Payload:        payload,
			CreatedBy:      sysActor,
		},
	)
	if err != nil || job == nil {
		return err
	}
	if x.render != nil {
		// A failed archive leaves the job in Failed state for manual /render;
		// the event itself is already deduplicated so do not retry it.
		_, _ = x.render.Render(ctx, []uuid.UUID{orgID}, sysActor, corr, *job)
	}
	return nil
}

func resolveEntityID(env eventbus.Envelope) (uuid.UUID, error) {
	var fields map[string]any
	if len(env.Data) > 0 {
		_ = json.Unmarshal(env.Data, &fields)
	}
	candidates := []any{}
	switch env.EventType {
	case "procurement.po.approved":
		candidates = append(candidates, fields["poId"], fields["purchaseOrderId"])
	case "sales.delivery.completed":
		candidates = append(candidates, fields["deliveryId"])
	case "ar.invoice.issued":
		candidates = append(candidates, fields["invoiceId"], fields["arInvoiceId"])
	case "payroll.run.posted":
		candidates = append(candidates, fields["payrollRunId"], fields["runId"])
	}
	candidates = append(candidates, env.AggregateID, fields["id"])
	for _, c := range candidates {
		raw, ok := c.(string)
		if !ok {
			continue
		}
		if id, err := uuid.Parse(strings.TrimSpace(raw)); err == nil && id != uuid.Nil {
			return id, nil
		}
	}
	return uuid.Nil, fmt.Errorf("missing entity id")
}
