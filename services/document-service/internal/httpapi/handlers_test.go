package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/document-service/internal/dmsdb"
	"github.com/sinergiinvestasiproperti/erp/services/document-service/internal/s3sign"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

type fakeDocStore struct {
	docID uuid.UUID
}

func (f *fakeDocStore) CreateDocumentAndEmit(_ context.Context, scope []uuid.UUID, doc dmsdb.CreateDocumentParams, _ dmsdb.CreateDocumentVersionParams, _ dmsdb.InsertOutboxParams) (dmsdb.CreateDocumentRow, error) {
	return dmsdb.CreateDocumentRow{
		ID:             f.docID,
		OrganizationID: scope[0],
		DocumentNo:     doc.DocumentNo,
		Title:          doc.Title,
		Category:       doc.Category,
		MimeType:       doc.MimeType,
		SizeBytes:      doc.SizeBytes,
		StorageBucket:  doc.StorageBucket,
		StorageKey:     doc.StorageKey,
		CurrentVersion: 1,
		Status:         "Active",
		CreatedAt:      pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
		RowVersion:     1,
	}, nil
}

func (f *fakeDocStore) GetDocument(_ context.Context, scope []uuid.UUID, id uuid.UUID) (dmsdb.GetDocumentRow, error) {
	return dmsdb.GetDocumentRow{
		ID:             id,
		OrganizationID: scope[0],
		DocumentNo:     "DOC-001",
		Title:          "PO Contract",
		Category:       "Procurement",
		MimeType:       "application/pdf",
		SizeBytes:      2048,
		StorageBucket:  "erp-documents",
		StorageKey:     scope[0].String() + "/DOC-001/v1",
		CurrentVersion: 1,
		Status:         "Active",
		RowVersion:     1,
	}, nil
}

func (f *fakeDocStore) ListDocuments(_ context.Context, scope []uuid.UUID, _ dmsdb.ListDocumentsParams) ([]dmsdb.ListDocumentsRow, int64, error) {
	return []dmsdb.ListDocumentsRow{{
		ID:             f.docID,
		OrganizationID: scope[0],
		DocumentNo:     "DOC-001",
		Title:          "PO Contract",
		Category:       "Procurement",
		MimeType:       "application/pdf",
		StorageBucket:  "erp-documents",
		StorageKey:     scope[0].String() + "/DOC-001/v1",
		CurrentVersion: 1,
		Status:         "Active",
		RowVersion:     1,
	}}, 1, nil
}

func (f *fakeDocStore) ListDocumentVersions(_ context.Context, scope []uuid.UUID, docID uuid.UUID) ([]dmsdb.ListDocumentVersionsRow, error) {
	return []dmsdb.ListDocumentVersionsRow{{
		ID:             uuid.New(),
		OrganizationID: scope[0],
		DocumentID:     docID,
		VersionNo:      1,
		StorageKey:     scope[0].String() + "/DOC-001/v1",
		MimeType:       "application/pdf",
		RowVersion:     1,
	}}, nil
}

func (f *fakeDocStore) AddVersionAndEmit(_ context.Context, _ []uuid.UUID, bump dmsdb.BumpDocumentVersionParams, _ dmsdb.CreateDocumentVersionParams, _ dmsdb.InsertOutboxParams) (dmsdb.CreateDocumentVersionRow, error) {
	return dmsdb.CreateDocumentVersionRow{
		ID:         uuid.New(),
		DocumentID: bump.ID,
		VersionNo:  2,
		StorageKey: bump.StorageKey,
		RowVersion: 1,
	}, nil
}

func (f *fakeDocStore) ArchiveDocumentAndEmit(_ context.Context, _ []uuid.UUID, _ dmsdb.ArchiveDocumentParams, _ dmsdb.InsertOutboxParams) (int64, error) {
	return 1, nil
}

func (f *fakeDocStore) CreateAttachmentLink(_ context.Context, _ []uuid.UUID, arg dmsdb.CreateAttachmentLinkParams) (dmsdb.CreateAttachmentLinkRow, error) {
	return dmsdb.CreateAttachmentLinkRow{
		ID:         uuid.MustParse("30000000-0000-0000-0000-000000000001"),
		DocumentID: arg.DocumentID,
		EntityType: arg.EntityType,
		EntityID:   arg.EntityID,
		RowVersion: 1,
	}, nil
}

func (f *fakeDocStore) ListAttachmentLinks(_ context.Context, _ []uuid.UUID, _ dmsdb.ListAttachmentLinksParams) ([]dmsdb.ListAttachmentLinksRow, int64, error) {
	return []dmsdb.ListAttachmentLinksRow{{
		ID:         uuid.MustParse("30000000-0000-0000-0000-000000000001"),
		DocumentID: f.docID,
		EntityType: "PurchaseOrder",
		EntityID:   uuid.MustParse("40000000-0000-0000-0000-000000000001"),
		RowVersion: 1,
	}}, 1, nil
}

func (f *fakeDocStore) DeleteAttachmentLink(_ context.Context, _ []uuid.UUID, _ dmsdb.DeleteAttachmentLinkParams) (int64, error) {
	return 1, nil
}

func TestDocumentServiceEndpointsAndRBAC(t *testing.T) {
	docID := uuid.MustParse("20000000-0000-0000-0000-000000000001")
	srv := NewServer(&fakeDocStore{docID: docID}, s3sign.Config{
		Endpoint:  "https://s3.ap-southeast-3.amazonaws.com",
		Region:    "ap-southeast-3",
		Bucket:    "erp-documents",
		AccessKey: "AKIA123",
		SecretKey: "SECRET123",
	})
	mux := http.NewServeMux()
	srv.Register(mux)
	h := httpx.Middleware(mux)

	orgID := uuid.NewString()
	userID := uuid.NewString()
	call := func(method, path string, body any, perms string) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		if body != nil {
			_ = json.NewEncoder(&buf).Encode(body)
		}
		req := httptest.NewRequest(method, path, &buf)
		req.Header.Set("X-Organization-Id", orgID)
		req.Header.Set("X-User-Id", userID)
		req.Header.Set("X-Permissions", perms)
		req.Header.Set("Idempotency-Key", uuid.NewString())
		req.Header.Set("If-Match", `"1"`)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	if r := call(http.MethodPost, "/documents", map[string]any{"title": "Contract"}, "document:read"); r.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without document:write, got %d", r.Code)
	}
	if r := call(http.MethodPost, "/documents", map[string]any{"documentNo": "DOC-001", "title": "PO Contract", "sizeBytes": 2048}, "document:write"); r.Code != http.StatusCreated || !bytes.Contains(r.Body.Bytes(), []byte("X-Amz-Signature=")) {
		t.Fatalf("create document got %d: %s", r.Code, r.Body.String())
	}
	if r := call(http.MethodGet, "/documents/"+docID.String()+"/download-url", nil, "document:read"); r.Code != http.StatusOK || !bytes.Contains(r.Body.Bytes(), []byte("X-Amz-Signature=")) {
		t.Fatalf("download-url got %d: %s", r.Code, r.Body.String())
	}
	if r := call(http.MethodPost, "/documents/"+docID.String()+"/versions", map[string]any{"storageKey": "org/DOC-001/v2"}, "document:write"); r.Code != http.StatusCreated {
		t.Fatalf("add version got %d: %s", r.Code, r.Body.String())
	}
	if r := call(http.MethodPost, "/attachments", map[string]any{"documentId": docID.String(), "entityType": "PurchaseOrder", "entityId": uuid.NewString()}, "document:write"); r.Code != http.StatusCreated {
		t.Fatalf("create attachment got %d: %s", r.Code, r.Body.String())
	}
	if r := call(http.MethodDelete, "/documents/"+docID.String(), nil, "document:write"); r.Code != http.StatusNoContent {
		t.Fatalf("archive document got %d: %s", r.Code, r.Body.String())
	}
}
