package render

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/output-service/internal/dms"
	"github.com/sinergiinvestasiproperti/erp/services/output-service/internal/outdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

type fakeRenderStore struct {
	tpl        outdb.OutOutputTemplate
	tplErr     error
	rendered   *outdb.MarkJobRenderedParams
	emitted    *outdb.InsertOutboxParams
	failed     *string
	failedID   uuid.UUID
	renderedOK int
}

func (f *fakeRenderStore) GetTemplate(_ context.Context, _ []uuid.UUID, id uuid.UUID) (outdb.OutOutputTemplate, error) {
	if f.tplErr != nil {
		return outdb.OutOutputTemplate{}, f.tplErr
	}
	t := f.tpl
	if t.ID == uuid.Nil {
		t.ID = id
	}
	return t, nil
}

func (f *fakeRenderStore) MarkJobRenderedAndEmit(_ context.Context, _ []uuid.UUID, arg outdb.MarkJobRenderedParams, ev outdb.InsertOutboxParams) (outdb.OutOutputJob, error) {
	f.rendered = &arg
	f.emitted = &ev
	return outdb.OutOutputJob{ID: arg.ID, RowVersion: arg.RowVersion + 1, Status: "Rendered", OutputDocumentID: arg.OutputDocumentID}, nil
}

func (f *fakeRenderStore) MarkJobFailed(_ context.Context, _ []uuid.UUID, id uuid.UUID, _ int32, msg string, _ uuid.UUID) (int64, error) {
	f.failed = &msg
	f.failedID = id
	return 1, nil
}

type fakeArchiver struct {
	in  dms.ArchiveInput
	err error
}

func (f *fakeArchiver) Archive(_ context.Context, _ []uuid.UUID, _ uuid.UUID, in dms.ArchiveInput) (dms.ArchiveResult, error) {
	f.in = in
	if f.err != nil {
		return dms.ArchiveResult{}, f.err
	}
	return dms.ArchiveResult{DocumentID: uuid.MustParse("50000000-0000-0000-0000-000000000001"), StorageKey: in.StorageKey}, nil
}

func jobFixture(org, tpl uuid.UUID) outdb.OutOutputJob {
	return outdb.OutOutputJob{
		ID:             uuid.New(),
		OrganizationID: org,
		JobNo:          "OUT-1",
		DocumentType:   "PO",
		EntityID:       uuid.New(),
		TemplateID:     &tpl,
		Channel:        "PRINT",
		Status:         "Pending",
		Payload:        []byte(`{"poNo":"PO-1"}`),
		RowVersion:     1,
	}
}

func TestRenderArchivesAndEmitsOutbox(t *testing.T) {
	org := uuid.New()
	tplID := uuid.New()
	store := &fakeRenderStore{tpl: outdb.OutOutputTemplate{ID: tplID, TitleTemplate: "PO {{poNo}}", BodyTemplate: "Body {{poNo}}"}}
	arch := &fakeArchiver{}
	svc := NewService(store, arch)
	job := jobFixture(org, tplID)
	out, err := svc.Render(context.Background(), []uuid.UUID{org}, uuid.New(), uuid.New(), job)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if out.Status != "Rendered" {
		t.Fatalf("status = %q", out.Status)
	}
	if arch.in.Title != "PO PO-1" || arch.in.EntityType != "PO" || arch.in.EntityID != job.EntityID {
		t.Fatalf("unexpected archive input: %+v", arch.in)
	}
	if len(arch.in.PDF) == 0 || arch.in.ChecksumSHA256 == "" {
		t.Fatal("expected PDF bytes and checksum")
	}
	if store.rendered == nil || store.emitted == nil || store.emitted.EventType != "output.document.rendered" {
		t.Fatalf("expected rendered update + outbox emit, got %+v %+v", store.rendered, store.emitted)
	}
	if store.rendered.RowVersion != 1 || store.rendered.SizeBytes != int64(len(arch.in.PDF)) {
		t.Fatalf("unexpected rendered params: %+v", store.rendered)
	}
}

func TestRenderMarksFailedWhenArchiveFails(t *testing.T) {
	org := uuid.New()
	tplID := uuid.New()
	store := &fakeRenderStore{tpl: outdb.OutOutputTemplate{ID: tplID, TitleTemplate: "PO"}}
	arch := &fakeArchiver{err: errors.New("dms down")}
	svc := NewService(store, arch)
	job := jobFixture(org, tplID)
	_, err := svc.Render(context.Background(), []uuid.UUID{org}, uuid.New(), uuid.New(), job)
	var ae *httpx.APIError
	if !errors.As(err, &ae) || ae.Code != "DMS_ARCHIVE_FAILED" || ae.Status != http.StatusBadGateway {
		t.Fatalf("expected DMS_ARCHIVE_FAILED 502, got %v", err)
	}
	if store.failed == nil || store.failedID != job.ID {
		t.Fatal("expected job marked Failed")
	}
}

func TestRenderRequiresTemplateAndArchiver(t *testing.T) {
	org := uuid.New()
	store := &fakeRenderStore{}
	svc := NewService(store, nil)
	noTpl := jobFixture(org, uuid.New())
	noTpl.TemplateID = nil
	var ae *httpx.APIError
	if _, err := svc.Render(context.Background(), []uuid.UUID{org}, uuid.New(), uuid.New(), noTpl); !errors.As(err, &ae) || ae.Code != "TEMPLATE_REQUIRED" {
		t.Fatalf("expected TEMPLATE_REQUIRED, got %v", err)
	}

	tplID := uuid.New()
	store.tpl = outdb.OutOutputTemplate{ID: tplID, TitleTemplate: "PO"}
	job := jobFixture(org, tplID)
	if _, err := svc.Render(context.Background(), []uuid.UUID{org}, uuid.New(), uuid.New(), job); !errors.As(err, &ae) || ae.Code != "DMS_ARCHIVE_FAILED" {
		t.Fatalf("expected DMS_ARCHIVE_FAILED without archiver, got %v", err)
	}
}
