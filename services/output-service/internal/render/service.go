// Package render orchestrates INT-010: render the PDF from the selected
// output template, archive it through document-service, and transition the
// output job to Rendered with an output.document.rendered outbox event.
package render

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/output-service/internal/dms"
	"github.com/sinergiinvestasiproperti/erp/services/output-service/internal/outdb"
	"github.com/sinergiinvestasiproperti/erp/services/output-service/internal/pdf"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

type Store interface {
	GetTemplate(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (outdb.OutOutputTemplate, error)
	MarkJobRenderedAndEmit(ctx context.Context, scope []uuid.UUID, arg outdb.MarkJobRenderedParams, ev outdb.InsertOutboxParams) (outdb.OutOutputJob, error)
	MarkJobFailed(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVersion int32, errMsg string, actor uuid.UUID) (int64, error)
}

type Archiver interface {
	Archive(ctx context.Context, scope []uuid.UUID, actor uuid.UUID, in dms.ArchiveInput) (dms.ArchiveResult, error)
}

type Service struct {
	repo Store
	dms  Archiver
}

func NewService(repo Store, archiver Archiver) *Service {
	return &Service{repo: repo, dms: archiver}
}

func (s *Service) Render(ctx context.Context, scope []uuid.UUID, actor, corr uuid.UUID, job outdb.OutOutputJob) (outdb.OutOutputJob, error) {
	if job.TemplateID == nil {
		return job, httpx.Unprocessable("TEMPLATE_REQUIRED", "job belum memiliki template output")
	}
	tpl, err := s.repo.GetTemplate(ctx, scope, *job.TemplateID)
	if err != nil {
		return job, err
	}
	title, pdfBytes := pdf.Render(tpl.TitleTemplate, tpl.BodyTemplate, job.Payload)
	sum := sha256.Sum256(pdfBytes)
	checksum := hex.EncodeToString(sum[:])
	fileName := job.JobNo + ".pdf"
	docNo := fmt.Sprintf("%s-%s", job.JobNo, strings.ToUpper(uuid.NewString()[:6]))
	storageKey := fmt.Sprintf("%s/outputs/%s.pdf", job.OrganizationID, docNo)

	var arch dms.ArchiveResult
	if s.dms == nil {
		err = httpx.Unprocessable("DMS_NOT_CONFIGURED", "document-service belum dikonfigurasi")
	} else {
		arch, err = s.dms.Archive(ctx, scope, actor, dms.ArchiveInput{
			DocumentNo:     docNo,
			Title:          title,
			StorageKey:     storageKey,
			ChecksumSHA256: checksum,
			EntityType:     job.DocumentType,
			EntityID:       job.EntityID,
			PDF:            pdfBytes,
		})
	}
	if err != nil {
		msg := "gagal mengarsipkan output ke document-service"
		_, _ = s.repo.MarkJobFailed(ctx, scope, job.ID, job.RowVersion, msg, actor)
		return job, &httpx.APIError{Status: http.StatusBadGateway, Code: "DMS_ARCHIVE_FAILED", Message: msg}
	}

	payload, _ := json.Marshal(map[string]any{
		"jobId":            job.ID.String(),
		"jobNo":            job.JobNo,
		"documentType":     job.DocumentType,
		"entityId":         job.EntityID.String(),
		"outputDocumentId": arch.DocumentID.String(),
		"fileName":         fileName,
		"storageKey":       arch.StorageKey,
		"mimeType":         "application/pdf",
		"sizeBytes":        len(pdfBytes),
		"checksumSha256":   checksum,
		"channel":          job.Channel,
	})
	out, err := s.repo.MarkJobRenderedAndEmit(ctx, scope, outdb.MarkJobRenderedParams{
		ID:               job.ID,
		RowVersion:       job.RowVersion,
		OutputDocumentID: &arch.DocumentID,
		FileName:         &fileName,
		StorageKey:       &arch.StorageKey,
		MimeType:         "application/pdf",
		SizeBytes:        int64(len(pdfBytes)),
		ChecksumSha256:   &checksum,
		UpdatedBy:        &actor,
	}, outdb.InsertOutboxParams{
		AggregateType: "OutputJob",
		EventType:     "output.document.rendered",
		Payload:       payload,
		CorrelationID: corr,
	})
	if err != nil {
		return job, err
	}
	return out, nil
}
