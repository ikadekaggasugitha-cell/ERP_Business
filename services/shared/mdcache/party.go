// Package mdcache provides the shared masterdata.party.upserted consumer helper
// used by operational services to maintain their local masterdata_cache tables.
package mdcache

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
)

const PartyUpsertedEvent = "masterdata.party.upserted"

// PartyTopics lists the Kafka topics for party masterdata replication.
var PartyTopics = []string{eventbus.TopicFor(PartyUpsertedEvent)}

// PartyEvent is the validated payload parsed from a masterdata.party.upserted envelope.
type PartyEvent struct {
	OrganizationID  uuid.UUID
	EventID         uuid.UUID
	PartyID         uuid.UUID
	EventType       string
	Code            string
	Name            string
	PartyType       string
	CreditLimit     string
	IsCreditBlocked bool
}

type partyPayload struct {
	Code            string `json:"code"`
	Name            string `json:"name"`
	PartyType       string `json:"partyType"`
	CreditLimit     string `json:"creditLimit"`
	IsCreditBlocked bool   `json:"isCreditBlocked"`
}

// ParsePartyEnvelope validates a masterdata.party.upserted envelope, returning
// (ev, true, nil) when ready to persist, (zero, false, nil) for unrelated events,
// or eventbus.ErrPoison for malformed UUIDs/JSON.
func ParsePartyEnvelope(env eventbus.Envelope) (PartyEvent, bool, error) {
	if env.EventType != "" && env.EventType != PartyUpsertedEvent {
		return PartyEvent{}, false, nil
	}
	org, err := uuid.Parse(strings.TrimSpace(env.OrganizationID))
	if err != nil || org == uuid.Nil {
		return PartyEvent{}, false, eventbus.ErrPoison{Err: fmt.Errorf("invalid organizationId %q", env.OrganizationID)}
	}
	eventID, err := uuid.Parse(strings.TrimSpace(env.EventID))
	if err != nil || eventID == uuid.Nil {
		return PartyEvent{}, false, eventbus.ErrPoison{Err: fmt.Errorf("invalid eventId %q", env.EventID)}
	}
	partyID, err := uuid.Parse(strings.TrimSpace(env.AggregateID))
	if err != nil || partyID == uuid.Nil {
		return PartyEvent{}, false, eventbus.ErrPoison{Err: fmt.Errorf("invalid aggregateId %q", env.AggregateID)}
	}
	var p partyPayload
	if len(env.Data) > 0 {
		if err := json.Unmarshal(env.Data, &p); err != nil {
			return PartyEvent{}, false, eventbus.ErrPoison{Err: fmt.Errorf("invalid party payload: %w", err)}
		}
	}
	evType := env.EventType
	if evType == "" {
		evType = PartyUpsertedEvent
	}
	return PartyEvent{
		OrganizationID:  org,
		EventID:         eventID,
		PartyID:         partyID,
		EventType:       evType,
		Code:            p.Code,
		Name:            p.Name,
		PartyType:       p.PartyType,
		CreditLimit:     p.CreditLimit,
		IsCreditBlocked: p.IsCreditBlocked,
	}, true, nil
}

// PartyConsumer wraps eventbus.Consumer for masterdata.party.upserted replication.
type PartyConsumer struct {
	c      *eventbus.Consumer
	handle func(context.Context, PartyEvent) error
}

// NewPartyConsumer creates a Kafka consumer bound to groupID (or handler-only when brokers is empty).
func NewPartyConsumer(brokers []string, groupID string, handle func(context.Context, PartyEvent) error) *PartyConsumer {
	var c *eventbus.Consumer
	if len(brokers) > 0 {
		c = eventbus.NewConsumer(brokers, groupID, PartyTopics)
	}
	return &PartyConsumer{c: c, handle: handle}
}

func (x *PartyConsumer) Run(ctx context.Context) error { return x.c.Run(ctx, x.Handle) }

func (x *PartyConsumer) Close() error {
	if x == nil || x.c == nil {
		return nil
	}
	return x.c.Close()
}

func (x *PartyConsumer) Handle(ctx context.Context, env eventbus.Envelope) error {
	ev, ok, err := ParsePartyEnvelope(env)
	if err != nil || !ok {
		return err
	}
	return x.handle(ctx, ev)
}
