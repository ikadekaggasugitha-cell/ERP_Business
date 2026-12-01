package mdcache

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
)

func TestPartyConsumer_ValidAndPoison(t *testing.T) {
	var got PartyEvent
	c := NewPartyConsumer(nil, "test-group", func(_ context.Context, ev PartyEvent) error {
		got = ev
		return nil
	})

	org := uuid.New()
	evID := uuid.New()
	partyID := uuid.New()
	err := c.Handle(context.Background(), eventbus.Envelope{
		EventID:        evID.String(),
		EventType:      PartyUpsertedEvent,
		OrganizationID: org.String(),
		AggregateID:    partyID.String(),
		Data:           []byte(`{"code":"V-01","name":"PT Maju","partyType":"Vendor"}`),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.OrganizationID != org || got.PartyID != partyID || got.Code != "V-01" || got.PartyType != "Vendor" {
		t.Fatalf("unexpected parsed event: %+v", got)
	}

	// Malformed UUID must return ErrPoison.
	err = c.Handle(context.Background(), eventbus.Envelope{
		EventID:        "bad-uuid",
		EventType:      PartyUpsertedEvent,
		OrganizationID: org.String(),
		AggregateID:    partyID.String(),
	})
	var poison eventbus.ErrPoison
	if !errors.As(err, &poison) {
		t.Fatalf("expected ErrPoison, got %v", err)
	}
}
