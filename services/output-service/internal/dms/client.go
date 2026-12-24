// Package dms archives rendered output artifacts through document-service
// (register document metadata, PUT bytes to the presigned S3/MinIO URL, then
// link the document to the originating business entity).
package dms

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

type ArchiveInput struct {
	DocumentNo     string
	Title          string
	StorageKey     string
	ChecksumSHA256 string
	EntityType     string
	EntityID       uuid.UUID
	PDF            []byte
}

type ArchiveResult struct {
	DocumentID uuid.UUID
	StorageKey string
}

type HTTPClient struct {
	baseURL string
	client  *http.Client
	secret  []byte
}

// NewFromEnv returns nil when DOCUMENT_SERVICE_URL is not configured.
func NewFromEnv() *HTTPClient {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("DOCUMENT_SERVICE_URL")), "/")
	if base == "" {
		return nil
	}
	return &HTTPClient{
		baseURL: base,
		client:  &http.Client{Timeout: 15 * time.Second},
		secret:  httpx.GatewaySigningSecret(),
	}
}

func (c *HTTPClient) Archive(ctx context.Context, scope []uuid.UUID, actor uuid.UUID, in ArchiveInput) (ArchiveResult, error) {
	if c == nil {
		return ArchiveResult{}, errors.New("document-service not configured")
	}
	if len(scope) == 0 {
		return ArchiveResult{}, errors.New("organization scope required")
	}
	scopeCSV := make([]string, len(scope))
	for i, id := range scope {
		scopeCSV[i] = id.String()
	}
	sign := func(req *http.Request) {
		req.Header.Set("X-Organization-Id", scope[0].String())
		req.Header.Set("X-Org-Scope", strings.Join(scopeCSV, ","))
		req.Header.Set("X-User-Id", actor.String())
		req.Header.Set("X-Permissions", "document:write")
		httpx.SignGatewayRequest(req, c.secret)
	}

	createBody, _ := json.Marshal(map[string]any{
		"documentNo":     in.DocumentNo,
		"title":          in.Title,
		"category":       "Output",
		"mimeType":       "application/pdf",
		"sizeBytes":      len(in.PDF),
		"checksumSha256": in.ChecksumSHA256,
		"storageKey":     in.StorageKey,
	})
	createReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/documents", bytes.NewReader(createBody))
	if err != nil {
		return ArchiveResult{}, err
	}
	createReq.Header.Set("Content-Type", "application/json")
	sign(createReq)
	createResp, err := c.client.Do(createReq)
	if err != nil {
		return ArchiveResult{}, fmt.Errorf("document-service create: %w", err)
	}
	defer createResp.Body.Close()
	if createResp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(io.LimitReader(createResp.Body, 512))
		return ArchiveResult{}, fmt.Errorf("document-service create status %d: %s", createResp.StatusCode, strings.TrimSpace(string(body)))
	}
	var doc struct {
		ID         string `json:"id"`
		StorageKey string `json:"storageKey"`
		UploadURL  string `json:"uploadUrl"`
	}
	if err := json.NewDecoder(io.LimitReader(createResp.Body, 1<<20)).Decode(&doc); err != nil {
		return ArchiveResult{}, fmt.Errorf("document-service create decode: %w", err)
	}
	docID, err := uuid.Parse(strings.TrimSpace(doc.ID))
	if err != nil || docID == uuid.Nil {
		return ArchiveResult{}, fmt.Errorf("document-service returned invalid id %q", doc.ID)
	}
	storageKey := strings.TrimSpace(doc.StorageKey)
	if storageKey == "" {
		storageKey = in.StorageKey
	}

	if uploadURL := strings.TrimSpace(doc.UploadURL); uploadURL != "" {
		putReq, err := http.NewRequestWithContext(ctx, http.MethodPut, uploadURL, bytes.NewReader(in.PDF))
		if err != nil {
			return ArchiveResult{}, err
		}
		putReq.Header.Set("Content-Type", "application/pdf")
		putResp, err := c.client.Do(putReq)
		if err != nil {
			return ArchiveResult{}, fmt.Errorf("document-service upload: %w", err)
		}
		defer putResp.Body.Close()
		if putResp.StatusCode < 200 || putResp.StatusCode >= 300 {
			body, _ := io.ReadAll(io.LimitReader(putResp.Body, 512))
			return ArchiveResult{}, fmt.Errorf("document-service upload status %d: %s", putResp.StatusCode, strings.TrimSpace(string(body)))
		}
	}

	linkBody, _ := json.Marshal(map[string]any{
		"documentId": docID.String(),
		"entityType": in.EntityType,
		"entityId":   in.EntityID.String(),
		"label":      in.Title,
	})
	linkReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/attachments", bytes.NewReader(linkBody))
	if err != nil {
		return ArchiveResult{}, err
	}
	linkReq.Header.Set("Content-Type", "application/json")
	sign(linkReq)
	linkResp, err := c.client.Do(linkReq)
	if err != nil {
		return ArchiveResult{}, fmt.Errorf("document-service link: %w", err)
	}
	defer linkResp.Body.Close()
	if linkResp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(io.LimitReader(linkResp.Body, 512))
		return ArchiveResult{}, fmt.Errorf("document-service link status %d: %s", linkResp.StatusCode, strings.TrimSpace(string(body)))
	}
	return ArchiveResult{DocumentID: docID, StorageKey: storageKey}, nil
}
