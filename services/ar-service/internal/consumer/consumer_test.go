package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/ar-service/internal/ardb"
	"github.com/sinergiinvestasiproperti/erp/services/ar-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type stubStore struct {
	createCalls int
	ev          ardb.InsertOutboxParams
	settled     []repository.SettlementAllocation
}

func (s *stubStore) ConsumeAndCreateInvoice(_ context.Context, _ []uuid.UUID, _ ardb.MarkEventProcessedParams, _ ardb.CreateInvoiceParams, _ []ardb.CreateInvoiceLineParams, ev ardb.InsertOutboxParams) (bool, error) {
	s.createCalls++
	s.ev = ev
	return true, nil
}

func (s *stubStore) ConsumePaymentSettled(_ context.Context, _ []uuid.UUID, _ ardb.MarkEventProcessedParams, _, _, _, _ uuid.UUID, allocs []repository.SettlementAllocation) (bool, error) {
	s.settled = allocs
	return true, nil
}

func TestHandleGoodsIssuedARConsumer(t *testing.T) {
	s := &stubStore{}
	c := NewHandler(s)

	err := c.Handle(context.Background(), eventbus.Envelope{
		EventID:        "bad",
		EventType:      "inventory.goods.issued",
		OrganizationID: uuid.NewString(),
	})
	var poison eventbus.ErrPoison
	if !errors.As(err, &poison) {
		t.Fatalf("expected ErrPoison, got %v", err)
	}

	custID := uuid.New()
	err = c.Handle(context.Background(), eventbus.Envelope{
		EventID:        uuid.NewString(),
		EventType:      "inventory.goods.issued",
		AggregateID:    uuid.NewString(),
		OrganizationID: uuid.NewString(),
		OccurredAt:     time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC),
		Data:           []byte(`{"reference":"SO-55","customerId":"` + custID.String() + `","amount":"300000"}`),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var payload map[string]any
	_ = json.Unmarshal(s.ev.Payload, &payload)
	if payload["invoiceNo"] != "SI-SO-55" || payload["customerId"] != custID.String() {
		t.Fatalf("unexpected AR outbox payload: %+v", payload)
	}

	// project.billing.approved creates AR invoice with PB- reference & currency
	err = c.Handle(context.Background(), eventbus.Envelope{
		EventID:        uuid.NewString(),
		EventType:      "project.billing.approved",
		AggregateID:    uuid.NewString(),
		OrganizationID: uuid.NewString(),
		OccurredAt:     time.Date(2026, 11, 4, 0, 0, 0, 0, time.UTC),
		Data:           []byte(`{"arInvoiceRef":"PB-PRJ01-001","customerId":"` + custID.String() + `","amount":"750000.0000","currencyCode":"USD","exchangeRate":"16000.5"}`),
	})
	if err != nil {
		t.Fatalf("unexpected project billing error: %v", err)
	}
	payload = map[string]any{}
	_ = json.Unmarshal(s.ev.Payload, &payload)
	if payload["invoiceNo"] != "PB-PRJ01-001" || payload["currencyCode"] != "USD" || payload["exchangeRate"] != "16000.50000000" {
		t.Fatalf("unexpected project billing AR payload: %+v", payload)
	}

	// maintenance.workorder.parts_requested goods issue must be ignored by AR
	prevCalls := s.createCalls
	err = c.Handle(context.Background(), eventbus.Envelope{
		EventID:        uuid.NewString(),
		EventType:      "inventory.goods.issued",
		AggregateID:    uuid.NewString(),
		OrganizationID: uuid.NewString(),
		Data:           []byte(`{"reference":"MNT-1","sourceEventType":"maintenance.workorder.parts_requested","amount":"0.0000"}`),
	})
	if err != nil {
		t.Fatalf("maintenance parts issue should not error: %v", err)
	}
	if s.createCalls != prevCalls {
		t.Fatalf("expected maintenance spare-part issue to be ignored, but created AR invoice")
	}

	// treasury.payment.settled applies AR receipt allocations
	err = c.Handle(context.Background(), eventbus.Envelope{
		EventID:        uuid.NewString(),
		EventType:      "treasury.payment.settled",
		AggregateID:    uuid.NewString(),
		OrganizationID: uuid.NewString(),
		Data:           []byte(`{"paymentNo":"RCP-1","paymentType":"Incoming","allocations":[{"invoiceId":"SI-SO-55","invoiceType":"AR","allocatedAmount":"300000.0000","discountAmount":"15000.0000"}]}`),
	})
	if err != nil {
		t.Fatalf("unexpected AR settlement error: %v", err)
	}
	if len(s.settled) != 1 || s.settled[0].InvoiceRef != "SI-SO-55" || platform.FormatNumeric(s.settled[0].AllocatedAmount, 4) != "300000.0000" || platform.FormatNumeric(s.settled[0].DiscountAmount, 4) != "15000.0000" {
		t.Fatalf("unexpected AR settlement allocations: %+v", s.settled)
	}
}
