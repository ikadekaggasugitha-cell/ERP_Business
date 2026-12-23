package consumer

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

type capturedResolverRequest struct {
	path   string
	query  url.Values
	header http.Header
}

func TestResolverFromEnvDisabledWhenNotConfigured(t *testing.T) {
	t.Setenv("COA_SERVICE_URL", "")
	t.Setenv("GL_CHART_OF_ACCOUNTS_ID", "")
	if r := resolverFromEnv(); r != nil {
		t.Fatalf("expected nil resolver without env, got %T", r)
	}

	t.Setenv("COA_SERVICE_URL", "http://coa.internal")
	t.Setenv("GL_CHART_OF_ACCOUNTS_ID", "")
	if r := resolverFromEnv(); r != nil {
		t.Fatalf("expected nil resolver without chart of accounts id, got %T", r)
	}

	t.Setenv("COA_SERVICE_URL", "")
	t.Setenv("GL_CHART_OF_ACCOUNTS_ID", uuid.NewString())
	if r := resolverFromEnv(); r != nil {
		t.Fatalf("expected nil resolver without service url, got %T", r)
	}
}

func TestResolverHTTPContractAndErrors(t *testing.T) {
	orgID := uuid.New()
	coaID := uuid.New()
	accountID := uuid.New()
	plantID := uuid.New()
	const secret = "coa-test-secret"

	var mode atomic.Value
	mode.Store("ok")
	requests := make(chan capturedResolverRequest, 8)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- capturedResolverRequest{
			path:   r.URL.Path,
			query:  r.URL.Query(),
			header: r.Header.Clone(),
		}
		switch mode.Load().(string) {
		case "notfound":
			w.WriteHeader(http.StatusNotFound)
		case "error":
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte("coa down"))
		case "badaccount":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"accountId": "not-a-uuid"})
		default:
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"accountId": accountID.String()})
		}
	}))
	defer srv.Close()

	t.Setenv("GATEWAY_HMAC_SECRET", secret)
	t.Setenv("COA_SERVICE_URL", srv.URL+"/")
	t.Setenv("GL_CHART_OF_ACCOUNTS_ID", coaID.String())
	t.Setenv("GL_ACCOUNT_VALUATION_CLASS", "3000")
	t.Setenv("GL_ACCOUNT_MOVEMENT_TYPE", "101")
	t.Setenv("GL_ACCOUNT_PLANT_ID", plantID.String())
	t.Setenv("GL_ACCOUNT_ASSIGNMENT_GROUP", "01")

	r := resolverFromEnv()
	if r == nil {
		t.Fatal("expected resolver from env")
	}
	got, ok, err := r.Resolve(context.Background(), orgID, " bsx ")
	if err != nil || !ok || got != accountID {
		t.Fatalf("Resolve = (%v, %v, %v), want (%v, true, nil)", got, ok, err, accountID)
	}
	capReq := <-requests
	if capReq.path != "/account-determinations/resolve" {
		t.Fatalf("path = %q", capReq.path)
	}
	q := capReq.query
	wantQuery := map[string]string{
		"chartOfAccountsId":      coaID.String(),
		"transactionKey":         "BSX",
		"valuationClass":         "3000",
		"movementType":           "101",
		"plantId":                plantID.String(),
		"accountAssignmentGroup": "01",
	}
	for key, want := range wantQuery {
		if gotQ := q.Get(key); gotQ != want {
			t.Errorf("query %s = %q, want %q", key, gotQ, want)
		}
	}
	if capReq.header.Get("X-Organization-Id") != orgID.String() ||
		capReq.header.Get("X-Org-Scope") != orgID.String() ||
		capReq.header.Get("X-User-Id") != sysActor.String() ||
		capReq.header.Get("X-Permissions") != "coa:read" {
		t.Fatalf("unexpected resolver identity headers: %v", capReq.header)
	}
	ts := capReq.header.Get("X-Gateway-Timestamp")
	wantSig := httpx.ComputeGatewaySignature(
		[]byte(secret), ts, sysActor.String(), orgID.String(), orgID.String(), "", "coa:read", "",
	)
	if ts == "" || capReq.header.Get("X-Gateway-Signature") != wantSig {
		t.Fatalf("invalid gateway HMAC headers: ts=%q sig=%q want=%q", ts, capReq.header.Get("X-Gateway-Signature"), wantSig)
	}

	mode.Store("notfound")
	got, ok, err = r.Resolve(context.Background(), orgID, "WRX")
	if err != nil || ok || got != uuid.Nil {
		t.Fatalf("404 resolve = (%v, %v, %v), want (nil, false, nil)", got, ok, err)
	}
	<-requests

	mode.Store("error")
	if _, _, err := r.Resolve(context.Background(), orgID, "WRX"); err == nil || !strings.Contains(err.Error(), "503") {
		t.Fatalf("503 resolve error = %v, want status error", err)
	}
	<-requests

	mode.Store("badaccount")
	if _, _, err := r.Resolve(context.Background(), orgID, "WRX"); err == nil {
		t.Fatal("expected invalid accountId decode error")
	}
	<-requests

	dead := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	deadURL := dead.URL
	dead.Close()
	t.Setenv("COA_SERVICE_URL", deadURL)
	deadResolver := resolverFromEnv()
	if _, _, err := deadResolver.Resolve(context.Background(), orgID, "WRX"); err == nil {
		t.Fatal("expected transport error from closed resolver server")
	}

	t.Setenv("COA_SERVICE_URL", srv.URL)
	t.Setenv("GL_CHART_OF_ACCOUNTS_ID", "not-a-uuid")
	badCOA := resolverFromEnv()
	if _, _, err := badCOA.Resolve(context.Background(), orgID, "WRX"); err == nil {
		t.Fatal("expected invalid GL_CHART_OF_ACCOUNTS_ID error")
	}
}
