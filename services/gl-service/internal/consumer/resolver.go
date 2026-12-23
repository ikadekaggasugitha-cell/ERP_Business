package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

// AccountResolver resolves OBYC-style accounts from coa.account_determination_matrix.
type AccountResolver interface {
	Resolve(ctx context.Context, orgID uuid.UUID, transactionKey string) (uuid.UUID, bool, error)
}

type coaResolver struct {
	baseURL string
	coaID   uuid.UUID
	coaErr  error
	dims    map[string]string
	client  *http.Client
}

func resolverFromEnv() AccountResolver {
	baseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("COA_SERVICE_URL")), "/")
	rawCOA := strings.TrimSpace(os.Getenv("GL_CHART_OF_ACCOUNTS_ID"))
	if baseURL == "" || rawCOA == "" {
		return nil
	}
	r := &coaResolver{
		baseURL: baseURL,
		dims:    map[string]string{},
		client:  &http.Client{Timeout: 5 * time.Second},
	}
	coaID, err := uuid.Parse(rawCOA)
	if err != nil || coaID == uuid.Nil {
		r.coaErr = fmt.Errorf("invalid GL_CHART_OF_ACCOUNTS_ID %q", rawCOA)
	} else {
		r.coaID = coaID
	}
	for envKey, queryKey := range map[string]string{
		"GL_ACCOUNT_VALUATION_CLASS":  "valuationClass",
		"GL_ACCOUNT_MOVEMENT_TYPE":    "movementType",
		"GL_ACCOUNT_PLANT_ID":         "plantId",
		"GL_ACCOUNT_ASSIGNMENT_GROUP": "accountAssignmentGroup",
	} {
		if v := strings.TrimSpace(os.Getenv(envKey)); v != "" {
			r.dims[queryKey] = v
		}
	}
	return r
}

func (r *coaResolver) Resolve(ctx context.Context, orgID uuid.UUID, transactionKey string) (uuid.UUID, bool, error) {
	if r.coaErr != nil {
		return uuid.Nil, false, r.coaErr
	}
	u, err := url.Parse(r.baseURL + "/account-determinations/resolve")
	if err != nil {
		return uuid.Nil, false, fmt.Errorf("invalid COA_SERVICE_URL: %w", err)
	}
	q := u.Query()
	q.Set("chartOfAccountsId", r.coaID.String())
	q.Set("transactionKey", strings.ToUpper(strings.TrimSpace(transactionKey)))
	for k, v := range r.dims {
		q.Set(k, v)
	}
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return uuid.Nil, false, err
	}
	req.Header.Set("X-Organization-Id", orgID.String())
	req.Header.Set("X-Org-Scope", orgID.String())
	req.Header.Set("X-User-Id", sysActor.String())
	req.Header.Set("X-Permissions", "coa:read")
	httpx.SignGatewayRequest(req, httpx.GatewaySigningSecret())

	resp, err := r.client.Do(req)
	if err != nil {
		return uuid.Nil, false, fmt.Errorf("coa resolve transport: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return uuid.Nil, false, nil
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return uuid.Nil, false, fmt.Errorf("coa resolve status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var out struct {
		AccountID string `json:"accountId"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out); err != nil {
		return uuid.Nil, false, fmt.Errorf("coa resolve decode: %w", err)
	}
	id, err := uuid.Parse(strings.TrimSpace(out.AccountID))
	if err != nil || id == uuid.Nil {
		return uuid.Nil, false, fmt.Errorf("coa resolve returned invalid accountId %q", out.AccountID)
	}
	return id, true, nil
}
