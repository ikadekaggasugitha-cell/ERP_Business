package consumer

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/output-service/internal/outdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
)

type fakeConsumerStore struct {
	called bool
	mark   outdb.MarkEventProcessedParams
	arg    outdb.CreateJobParams
	job    *outdb.OutOutputJob
	err    error
}

func (f *fakeConsumerStore) ConsumeAndCreateJob(_ context.Context, _ []uuid.UUID, mark outdb.MarkEventProcessedParams, arg outdb.CreateJobParams) (*outdb.OutOutputJob, error) {
	f.called = true
	f.mark = mark
	f.arg = arg
	return f.job, f.err
}

type fakeRenderer struct {
	called bool
	job    outdb.OutOutputJob
	corr   uuid.UUID
	err    error
}

func (f *fakeRenderer) Render(_ context.Context, _ []uuid.UUID, _, corr uuid.UUID, job outdb.OutOutputJob) (outdb.OutOutputJob, error) {
	f.called = true
	f.job = job
	f.corr = corr
	return job, f.err
}

func TestConsumerMapsEventsAndRenders(t *testing.T) {
	cases := []struct {
		eventType string
		data      func(agg uuid.UUID) string
		useAgg    bool
		wantType  string
	}{
		{"procurement.po.approved", func(uuid.UUID) string { return `{"poNo":"PO-1"}` }, true, "PO"},
		{"sales.delivery.completed", func(id uuid.UUID) string { return `{"deliveryId":"` + id.String() + `","deliveryNo":"DO-1"}` }, false, "Delivery"},
		{"ar.invoice.issued", func(uuid.UUID) string { return `{"invoiceNo":"INV-1"}` }, true, "Invoice"},
		{"payroll.run.posted", func(uuid.UUID) string { return `{"runNo":"PAY-1"}` }, true, "Payslip"},
	}
	for _, tc := range cases {
		org := uuid.New()
		ev := uuid.New()
		agg := uuid.New()
		job := &outdb.OutOutputJob{ID: uuid.New(), OrganizationID: org, DocumentType: tc.wantType, Status: "Pending"}
		st := &fakeConsumerStore{job: job}
		rd := &fakeRenderer{}
		c := NewHandler(st, rd)
		env := eventbus.Envelope{
			EventID:        ev.String(),
			EventType:      tc.eventType,
			OrganizationID: org.String(),
			Data:           []byte(tc.data(agg)),
		}
		if tc.useAgg {
			env.AggregateID = agg.String()
		}
		if err := c.Handle(context.Background(), env); err != nil {
			t.Fatalf("%s Handle: %v", tc.eventType, err)
		}
		if !st.called || st.arg.DocumentType != tc.wantType || st.mark.EventID != ev {
			t.Fatalf("%s unexpected store call: called=%v arg=%+v mark=%+v", tc.eventType, st.called, st.arg, st.mark)
		}
		if st.arg.Status != "Pending" || st.arg.Channel != "PRINT" || st.arg.CreatedBy != sysActor {
			t.Fatalf("%s unexpected defaults: %+v", tc.eventType, st.arg)
		}
		if st.arg.EntityID == uuid.Nil {
			t.Fatalf("%s expected entity id", tc.eventType)
		}
		if !rd.called || rd.job.ID != job.ID {
			t.Fatalf("%s expected render call", tc.eventType)
		}
	}
}

func TestConsumerSkipsDuplicatesAndNoRule(t *testing.T) {
	st := &fakeConsumerStore{job: nil}
	rd := &fakeRenderer{}
	c := NewHandler(st, rd)
	err := c.Handle(context.Background(), eventbus.Envelope{
		EventID:        uuid.NewString(),
		EventType:      "procurement.po.approved",
		OrganizationID: uuid.NewString(),
		AggregateID:    uuid.NewString(),
		Data:           []byte(`{"poNo":"PO-1"}`),
	})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if !st.called || rd.called {
		t.Fatalf("expected store called and renderer skipped: %v %v", st.called, rd.called)
	}
}

func TestConsumerIgnoresOtherEventsAndRejectsPoison(t *testing.T) {
	c := NewHandler(&fakeConsumerStore{}, &fakeRenderer{})
	if err := c.Handle(context.Background(), eventbus.Envelope{EventType: "gl.journal.posted"}); err != nil {
		t.Fatalf("unrelated event should be ignored, got %v", err)
	}
	poisonCases := []eventbus.Envelope{
		{EventID: uuid.NewString(), EventType: "procurement.po.approved", OrganizationID: "bad", AggregateID: uuid.NewString()},
		{EventID: "bad", EventType: "procurement.po.approved", OrganizationID: uuid.NewString(), AggregateID: uuid.NewString()},
		{EventID: uuid.NewString(), EventType: "procurement.po.approved", OrganizationID: uuid.NewString(), Data: []byte(`{not json`)},
		{EventID: uuid.NewString(), EventType: "procurement.po.approved", OrganizationID: uuid.NewString(), Data: []byte(`{}`)},
	}
	for i, env := range poisonCases {
		err := c.Handle(context.Background(), env)
		var poison *eventbus.ErrPoison
		if !errors.As(err, &poison) {
			t.Fatalf("case %d expected ErrPoison, got %v", i, err)
		}
	}
}

func TestConsumerSurvivesRenderFailureForManualRetry(t *testing.T) {
	st := &fakeConsumerStore{job: &outdb.OutOutputJob{ID: uuid.New(), Status: "Pending"}}
	rd := &fakeRenderer{err: errors.New("archive failed")}
	c := NewHandler(st, rd)
	if err := c.Handle(context.Background(), eventbus.Envelope{
		EventID:        uuid.NewString(),
		EventType:      "ar.invoice.issued",
		OrganizationID: uuid.NewString(),
		AggregateID:    uuid.NewString(),
		Data:           []byte(`{"invoiceNo":"INV-1"}`),
	}); err != nil {
		t.Fatalf("render failure should not fail the event: %v", err)
	}
	if !rd.called {
		t.Fatal("expected renderer called")
	}
}

func TestConsumerStoreErrorPropagates(t *testing.T) {
	boom := errors.New("db down")
	c := NewHandler(&fakeConsumerStore{err: boom}, &fakeRenderer{})
	err := c.Handle(context.Background(), eventbus.Envelope{
		EventID:        uuid.NewString(),
		EventType:      "payroll.run.posted",
		OrganizationID: uuid.NewString(),
		AggregateID:    uuid.NewString(),
		Data:           []byte(`{"runNo":"PAY-1"}`),
	})
	if !errors.Is(err, boom) {
		t.Fatalf("expected store error, got %v", err)
	}
}
