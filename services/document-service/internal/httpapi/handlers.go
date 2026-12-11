package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/document-service/internal/dmsdb"
	"github.com/sinergiinvestasiproperti/erp/services/document-service/internal/s3sign"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

type Store interface {
	CreateDocumentAndEmit(ctx context.Context, scope []uuid.UUID, docArg dmsdb.CreateDocumentParams, verArg dmsdb.CreateDocumentVersionParams, ev dmsdb.InsertOutboxParams) (dmsdb.CreateDocumentRow, error)
	GetDocument(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (dmsdb.GetDocumentRow, error)
	ListDocuments(ctx context.Context, scope []uuid.UUID, arg dmsdb.ListDocumentsParams) ([]dmsdb.ListDocumentsRow, int64, error)
	ListDocumentVersions(ctx context.Context, scope []uuid.UUID, docID uuid.UUID) ([]dmsdb.ListDocumentVersionsRow, error)
	AddVersionAndEmit(ctx context.Context, scope []uuid.UUID, bump dmsdb.BumpDocumentVersionParams, verArg dmsdb.CreateDocumentVersionParams, ev dmsdb.InsertOutboxParams) (dmsdb.CreateDocumentVersionRow, error)
	ArchiveDocumentAndEmit(ctx context.Context, scope []uuid.UUID, arg dmsdb.ArchiveDocumentParams, ev dmsdb.InsertOutboxParams) (int64, error)
	CreateAttachmentLink(ctx context.Context, scope []uuid.UUID, arg dmsdb.CreateAttachmentLinkParams) (dmsdb.CreateAttachmentLinkRow, error)
	ListAttachmentLinks(ctx context.Context, scope []uuid.UUID, arg dmsdb.ListAttachmentLinksParams) ([]dmsdb.ListAttachmentLinksRow, int64, error)
	DeleteAttachmentLink(ctx context.Context, scope []uuid.UUID, arg dmsdb.DeleteAttachmentLinkParams) (int64, error)
}

type Server struct {
	repo  Store
	idem  *httpx.IdemStore
	s3Cfg s3sign.Config
}

func NewServer(repo Store, cfgs ...s3sign.Config) *Server {
	cfg := s3sign.ConfigFromEnv()
	if len(cfgs) > 0 {
		cfg = cfgs[0]
	}
	return &Server{repo: repo, idem: httpx.NewIdemStore(), s3Cfg: cfg}
}

func (s *Server) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /documents", s.listDocuments)
	mux.HandleFunc("POST /documents", s.createDocument)
	mux.HandleFunc("GET /documents/{id}", s.getDocument)
	mux.HandleFunc("DELETE /documents/{id}", s.archiveDocument)
	mux.HandleFunc("GET /documents/{id}/versions", s.listDocumentVersions)
	mux.HandleFunc("POST /documents/{id}/versions", s.addDocumentVersion)
	mux.HandleFunc("GET /documents/{id}/download-url", s.getDownloadURL)
	mux.HandleFunc("GET /attachments", s.listAttachments)
	mux.HandleFunc("POST /attachments", s.createAttachment)
	mux.HandleFunc("DELETE /attachments/{id}", s.deleteAttachment)
}

func (s *Server) listDocuments(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "document:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var catPtr *string
	if c := strings.TrimSpace(r.URL.Query().Get("category")); c != "" {
		catPtr = &c
	}
	rows, total, err := s.repo.ListDocuments(r.Context(), scope, dmsdb.ListDocumentsParams{
		Limit:    limit,
		Offset:   offset,
		Category: catPtr,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, map[string]any{
			"id":             row.ID,
			"organizationId": row.OrganizationID,
			"documentNo":     row.DocumentNo,
			"title":          row.Title,
			"category":       row.Category,
			"mimeType":       row.MimeType,
			"sizeBytes":      row.SizeBytes,
			"storageBucket":  row.StorageBucket,
			"storageKey":     row.StorageKey,
			"currentVersion": row.CurrentVersion,
			"status":         row.Status,
			"createdAt":      row.CreatedAt.Time,
			"rowVersion":     row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createDocument(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "document:write")
	if !ok {
		return
	}
	var req struct {
		DocumentNo     string `json:"documentNo"`
		Title          string `json:"title"`
		Category       string `json:"category"`
		MimeType       string `json:"mimeType"`
		SizeBytes      int64  `json:"sizeBytes"`
		ChecksumSHA256 string `json:"checksumSha256,omitempty"`
		StorageKey     string `json:"storageKey,omitempty"`
	}
	key, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	title := strings.TrimSpace(req.Title)
	if title == "" {
		httpx.WriteError(w, r, httpx.BadRequest("title wajib diisi"))
		return
	}
	docNo := strings.TrimSpace(req.DocumentNo)
	if docNo == "" {
		docNo = fmt.Sprintf("DOC-%d", time.Now().UTC().UnixNano()%100000000)
	}
	cat := httpx.DefaultString(req.Category, "General")
	mime := httpx.DefaultString(req.MimeType, "application/octet-stream")
	storageKey := strings.TrimSpace(req.StorageKey)
	if storageKey == "" {
		storageKey = fmt.Sprintf("%s/%s/v1", scope[0].String(), docNo)
	}
	var sumPtr *string
	if cs := strings.TrimSpace(req.ChecksumSHA256); cs != "" {
		sumPtr = &cs
	}

	payload, _ := json.Marshal(map[string]any{"documentNo": docNo, "title": title, "category": cat, "storageKey": storageKey})
	row, err := s.repo.CreateDocumentAndEmit(r.Context(), scope, dmsdb.CreateDocumentParams{
		OrganizationID: scope[0],
		DocumentNo:     docNo,
		Title:          title,
		Category:       cat,
		MimeType:       mime,
		SizeBytes:      req.SizeBytes,
		ChecksumSha256: sumPtr,
		StorageBucket:  s.s3Cfg.Bucket,
		StorageKey:     storageKey,
		CreatedBy:      actor,
	}, dmsdb.CreateDocumentVersionParams{
		VersionNo:      1,
		StorageKey:     storageKey,
		MimeType:       mime,
		SizeBytes:      req.SizeBytes,
		ChecksumSha256: sumPtr,
		CreatedBy:      actor,
	}, dmsdb.InsertOutboxParams{
		AggregateType:  "Document",
		EventType:      "document.uploaded",
		Payload:        payload,
		OrganizationID: scope[0],
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "documentNo sudah digunakan"))
		return
	}
	uploadURL, exp, _ := s3sign.PresignURL(s.s3Cfg, "PUT", row.StorageBucket, row.StorageKey, 15*time.Minute, time.Now().UTC())
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusCreated, row.RowVersion, map[string]any{
		"id":             row.ID,
		"organizationId": row.OrganizationID,
		"documentNo":     row.DocumentNo,
		"title":          row.Title,
		"category":       row.Category,
		"mimeType":       row.MimeType,
		"sizeBytes":      row.SizeBytes,
		"storageBucket":  row.StorageBucket,
		"storageKey":     row.StorageKey,
		"currentVersion": row.CurrentVersion,
		"status":         row.Status,
		"uploadUrl":      uploadURL,
		"expiresAt":      exp.Format(time.RFC3339),
		"rowVersion":     row.RowVersion,
	})
}

func (s *Server) getDocument(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "document:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.repo.GetDocument(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("dokumen tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, row.RowVersion, map[string]any{
		"id":             row.ID,
		"organizationId": row.OrganizationID,
		"documentNo":     row.DocumentNo,
		"title":          row.Title,
		"category":       row.Category,
		"mimeType":       row.MimeType,
		"sizeBytes":      row.SizeBytes,
		"checksumSha256": row.ChecksumSha256,
		"storageBucket":  row.StorageBucket,
		"storageKey":     row.StorageKey,
		"currentVersion": row.CurrentVersion,
		"status":         row.Status,
		"createdAt":      row.CreatedAt.Time,
		"rowVersion":     row.RowVersion,
	})
}

func (s *Server) archiveDocument(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "document:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	payload, _ := json.Marshal(map[string]any{"documentId": id, "status": "Archived"})
	n, err := s.repo.ArchiveDocumentAndEmit(r.Context(), scope, dmsdb.ArchiveDocumentParams{
		ID:         id,
		RowVersion: ver,
		UpdatedBy:  &actor,
	}, dmsdb.InsertOutboxParams{
		AggregateType:  "Document",
		AggregateID:    id,
		EventType:      "document.archived",
		Payload:        payload,
		OrganizationID: scope[0],
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "dokumen tidak ditemukan atau rowVersion usang"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listDocumentVersions(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "document:read")
	if !ok {
		return
	}
	docID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rows, err := s.repo.ListDocumentVersions(r.Context(), scope, docID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("dokumen tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, map[string]any{
			"id":             row.ID,
			"documentId":     row.DocumentID,
			"versionNo":      row.VersionNo,
			"storageKey":     row.StorageKey,
			"mimeType":       row.MimeType,
			"sizeBytes":      row.SizeBytes,
			"checksumSha256": row.ChecksumSha256,
			"changeNote":     row.ChangeNote,
			"createdAt":      row.CreatedAt.Time,
			"rowVersion":     row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(1, max(len(out), 1), len(out)),
	})
}

func (s *Server) addDocumentVersion(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "document:write")
	if !ok {
		return
	}
	docID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		StorageKey     string `json:"storageKey"`
		MimeType       string `json:"mimeType"`
		SizeBytes      int64  `json:"sizeBytes"`
		ChecksumSHA256 string `json:"checksumSha256,omitempty"`
		ChangeNote     string `json:"changeNote,omitempty"`
	}
	key, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	sk := strings.TrimSpace(req.StorageKey)
	if sk == "" {
		httpx.WriteError(w, r, httpx.BadRequest("storageKey wajib diisi"))
		return
	}
	mime := httpx.DefaultString(req.MimeType, "application/octet-stream")
	var sumPtr, notePtr *string
	if cs := strings.TrimSpace(req.ChecksumSHA256); cs != "" {
		sumPtr = &cs
	}
	if cn := strings.TrimSpace(req.ChangeNote); cn != "" {
		notePtr = &cn
	}
	payload, _ := json.Marshal(map[string]any{"documentId": docID, "storageKey": sk})
	row, err := s.repo.AddVersionAndEmit(r.Context(), scope, dmsdb.BumpDocumentVersionParams{
		ID:             docID,
		RowVersion:     ver,
		StorageKey:     sk,
		MimeType:       mime,
		SizeBytes:      req.SizeBytes,
		ChecksumSha256: sumPtr,
		UpdatedBy:      &actor,
	}, dmsdb.CreateDocumentVersionParams{
		OrganizationID: scope[0],
		DocumentID:     docID,
		StorageKey:     sk,
		MimeType:       mime,
		SizeBytes:      req.SizeBytes,
		ChecksumSha256: sumPtr,
		ChangeNote:     notePtr,
		CreatedBy:      actor,
	}, dmsdb.InsertOutboxParams{
		AggregateType:  "Document",
		AggregateID:    docID,
		EventType:      "document.versioned",
		Payload:        payload,
		OrganizationID: scope[0],
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "dokumen tidak ditemukan atau rowVersion usang"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusCreated, row.RowVersion, map[string]any{
		"id":         row.ID,
		"documentId": row.DocumentID,
		"versionNo":  row.VersionNo,
		"storageKey": row.StorageKey,
		"rowVersion": row.RowVersion,
	})
}

func (s *Server) getDownloadURL(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "document:read")
	if !ok {
		return
	}
	docID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	doc, err := s.repo.GetDocument(r.Context(), scope, docID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("dokumen tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	ttl := 15 * time.Minute
	if rawExp := strings.TrimSpace(r.URL.Query().Get("expiresSeconds")); rawExp != "" {
		if sec, perr := strconv.Atoi(rawExp); perr == nil && sec > 0 && sec <= 86400 {
			ttl = time.Duration(sec) * time.Second
		}
	}
	dlURL, exp, err := s3sign.PresignURL(s.s3Cfg, "GET", doc.StorageBucket, doc.StorageKey, ttl, time.Now().UTC())
	if err != nil {
		httpx.WriteError(w, r, httpx.Internal("gagal membuat presigned URL"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"documentId": doc.ID,
		"storageKey": doc.StorageKey,
		"url":        dlURL,
		"expiresAt":  exp.Format(time.RFC3339),
	})
}

func (s *Server) listAttachments(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "document:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var etPtr *string
	if et := strings.TrimSpace(r.URL.Query().Get("entityType")); et != "" {
		etPtr = &et
	}
	var eidPtr *uuid.UUID
	if rawEID := strings.TrimSpace(r.URL.Query().Get("entityId")); rawEID != "" {
		parsed, err := httpx.ParseUUIDParam("entityId", rawEID)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		eidPtr = &parsed
	}
	rows, total, err := s.repo.ListAttachmentLinks(r.Context(), scope, dmsdb.ListAttachmentLinksParams{
		Limit:      limit,
		Offset:     offset,
		EntityType: etPtr,
		EntityID:   eidPtr,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, map[string]any{
			"id":         row.ID,
			"documentId": row.DocumentID,
			"entityType": row.EntityType,
			"entityId":   row.EntityID,
			"label":      row.Label,
			"rowVersion": row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createAttachment(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "document:write")
	if !ok {
		return
	}
	var req struct {
		DocumentID string `json:"documentId"`
		EntityType string `json:"entityType"`
		EntityID   string `json:"entityId"`
		Label      string `json:"label,omitempty"`
	}
	key, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	docID, err := httpx.ParseUUIDParam("documentId", req.DocumentID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	entID, err := httpx.ParseUUIDParam("entityId", req.EntityID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	entType := strings.TrimSpace(req.EntityType)
	if entType == "" {
		httpx.WriteError(w, r, httpx.BadRequest("entityType wajib diisi"))
		return
	}
	var labelPtr *string
	if lb := strings.TrimSpace(req.Label); lb != "" {
		labelPtr = &lb
	}
	row, err := s.repo.CreateAttachmentLink(r.Context(), scope, dmsdb.CreateAttachmentLinkParams{
		OrganizationID: scope[0],
		DocumentID:     docID,
		EntityType:     entType,
		EntityID:       entID,
		Label:          labelPtr,
		CreatedBy:      actor,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("dokumen tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, "lampiran sudah tertaut"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusCreated, row.RowVersion, map[string]any{
		"id":         row.ID,
		"documentId": row.DocumentID,
		"entityType": row.EntityType,
		"entityId":   row.EntityID,
		"label":      row.Label,
		"rowVersion": row.RowVersion,
	})
}

func (s *Server) deleteAttachment(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "document:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	n, err := s.repo.DeleteAttachmentLink(r.Context(), scope, dmsdb.DeleteAttachmentLinkParams{
		ID:        id,
		UpdatedBy: &actor,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.NotFound("lampiran tidak ditemukan"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
