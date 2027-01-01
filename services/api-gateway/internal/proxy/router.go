package proxy

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"time"
)

type RouteRule struct {
	Prefixes []string
	Service  string
	Target   *url.URL
	Proxy    *httputil.ReverseProxy
}

type Router struct {
	rules     []RouteRule
	prefixMap map[string]*httputil.ReverseProxy
}

type routeConfig struct {
	envKey     string
	defaultURL string
	prefixes   []string
}

func NewRouter() (*Router, error) {
	configs := []routeConfig{
		{"GL_SERVICE_URL", "http://gl-service:8080", []string{"/journal-entries", "/trial-balance", "/parallel-ledgers", "/document-split-rules", "/open-items", "/gr-ir-clearing"}},
		{"AP_SERVICE_URL", "http://ap-service:8080", []string{"/vendor-invoices", "/payment-runs"}},
		{"AUDIT_SERVICE_URL", "http://audit-service:8080", []string{"/audit-events", "/change-documents"}},
		{"AR_SERVICE_URL", "http://ar-service:8080", []string{"/customer-invoices", "/dunning-runs", "/credit-accounts", "/credit-blocked-documents"}},
		{"COA_SERVICE_URL", "http://coa-service:8080", []string{"/charts-of-accounts", "/accounts", "/ledgers", "/fiscal-calendars", "/fiscal-years", "/fiscal-periods", "/financial-organizations", "/account-determinations"}},
		{"TAX_SERVICE_URL", "http://tax-service:8080", []string{"/tax-codes", "/tax-invoices", "/withholding-tax"}},
		{"TREASURY_SERVICE_URL", "http://treasury-cashbank-service:8080", []string{"/bank-accounts", "/payments", "/bank-statement-lines", "/cash-position", "/cash-forecast", "/cash-forecast-lines", "/loan-contracts", "/fx-hedge-contracts"}},
		{"USER_SERVICE_URL", "http://user-service:8080", []string{"/users", "/table-variants"}},
		{"SECURITY_SERVICE_URL", "http://security-service:8080", []string{"/roles", "/permissions"}},
		{"MASTERDATA_SERVICE_URL", "http://masterdata-service:8080", []string{"/parties", "/items"}},
		{"ORG_SERVICE_URL", "http://org-service:8080", []string{"/organization-types", "/organizations", "/org-units", "/functional-units", "/functional-assignments"}},
		{"WORKFLOW_SERVICE_URL", "http://workflow-service:8080", []string{"/workflow-definitions", "/workflow-instances", "/workflow-tasks"}},
		{"PROCUREMENT_SERVICE_URL", "http://procurement-service:8080", []string{"/purchase-orders", "/purchase-requisitions", "/goods-receipts", "/rfqs", "/outline-agreements", "/supplier-evaluations", "/purchasing-info-records"}},
		{"INVENTORY_SERVICE_URL", "http://inventory-service:8080", []string{"/warehouses", "/reservations", "/stock-movements", "/stock-balances", "/physical-counts", "/storage-bins", "/stock-batches", "/inspection-plans", "/inspection-lots", "/handling-units", "/serial-numbers", "/pick-waves", "/special-stocks", "/qm-certificates", "/capa-notifications"}},
		{"MANUFACTURING_SERVICE_URL", "http://manufacturing-service:8080", []string{"/bill-of-materials", "/work-orders", "/work-centers", "/routings", "/repetitive-orders", "/capacity-schedule"}},
		{"SALES_SERVICE_URL", "http://sales-service:8080", []string{"/sales-orders", "/sales-quotations", "/deliveries", "/pricing-conditions", "/freight-orders", "/sales-returns", "/condition-contracts", "/billing-plans"}},
		{"HR_SERVICE_URL", "http://hr-service:8080", []string{"/employees", "/positions", "/leave-requests", "/attendance-logs", "/expense-claims"}},
		{"PAYROLL_SERVICE_URL", "http://payroll-service:8080", []string{"/payroll-runs"}},
		{"REPORTING_SERVICE_URL", "http://reporting-service:8080", []string{"/gl-balance-snapshots", "/sales-summaries", "/inventory-positions", "/financial-statements", "/profitability-analysis"}},
		{"CURRENCY_SERVICE_URL", "http://currency-service:8080", []string{"/currencies", "/exchange-rates", "/exchange-rate-types"}},
		{"DIMENSION_SERVICE_URL", "http://dimension-service:8080", []string{"/cost-centers", "/profit-centers", "/allocation-rules", "/cost-center-assignments", "/profit-center-assignments", "/internal-orders"}},
		{"LOCALIZATION_SERVICE_URL", "http://localization-service:8080", []string{"/languages", "/translations", "/translation-bundles", "/locale-formats", "/user-preferences", "/organization-languages"}},
		{"FIXEDASSET_SERVICE_URL", "http://fixedasset-service:8080", []string{"/asset-categories", "/fixed-assets"}},
		{"BUDGET_SERVICE_URL", "http://budget-service:8080", []string{"/budgets", "/budget-policies", "/budget-commitments"}},
		{"FINANCIALCLOSE_SERVICE_URL", "http://financialclose-service:8080", []string{"/closing-templates", "/closing-runs", "/closing-tasks", "/period-statuses", "/period-reopenings"}},
		{"CONSOLIDATION_SERVICE_URL", "http://consolidation-service:8080", []string{"/consolidation-groups", "/elimination-rules", "/consolidation-runs"}},
		{"PROJECT_SERVICE_URL", "http://project-service:8080", []string{"/projects", "/wbs-elements", "/project-budgets", "/project-billings", "/change-orders"}},
		{"ASSET_SERVICE_URL", "http://asset-service:8080", []string{"/assets", "/asset-movements", "/asset-verifications", "/functional-locations", "/equipment-boms"}},
		{"MAINTENANCE_SERVICE_URL", "http://maintenance-service:8080", []string{"/maintenance-schedules", "/maintenance-work-orders", "/maintenance-checklist", "/maintenance-notifications", "/measuring-points"}},
		{"CRM_SERVICE_URL", "http://crm-service:8080", []string{"/leads", "/opportunities", "/customer-segments", "/interactions", "/support-cases", "/activity-tasks"}},
		{"DOCUMENT_SERVICE_URL", "http://document-service:8080", []string{"/documents", "/attachments"}},
		{"NOTIFICATION_SERVICE_URL", "http://notification-service:8080", []string{"/notifications", "/webhooks"}},
		{"OUTPUT_SERVICE_URL", "http://output-service:8080", []string{"/output-templates", "/output-rules", "/output-jobs"}},
		{"JOB_SCHEDULER_SERVICE_URL", "http://job-scheduler-service:8080", []string{"/job-definitions", "/job-runs", "/number-ranges"}},
		{"MIGRATION_COCKPIT_SERVICE_URL", "http://migration-cockpit-service:8080", []string{"/migration-projects", "/migration-objects", "/staging-batches"}},
	}

	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   5 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		MaxIdleConns:          200,
		MaxIdleConnsPerHost:   20,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   5 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
	}

	rules := make([]RouteRule, 0, len(configs))
	prefixMap := make(map[string]*httputil.ReverseProxy, 128)
	for _, cfg := range configs {
		raw := os.Getenv(cfg.envKey)
		if raw == "" {
			raw = cfg.defaultURL
		}
		target, err := url.Parse(raw)
		if err != nil {
			return nil, fmt.Errorf("invalid target URL for %s (%s): %w", cfg.envKey, raw, err)
		}
		serviceName := cfg.envKey
		rp := httputil.NewSingleHostReverseProxy(target)
		rp.Transport = transport
		origDirector := rp.Director
		rp.Director = func(req *http.Request) {
			origDirector(req)
			req.URL.Path = strings.TrimPrefix(req.URL.Path, "/api/v1")
			if req.URL.Path == "" {
				req.URL.Path = "/"
			}
			// SECURITY FIX: validate path after prefix removal.
			if !strings.HasPrefix(req.URL.Path, "/") {
				req.URL.Path = "/" + req.URL.Path
			}
			if req.URL.RawPath != "" {
				req.URL.RawPath = strings.TrimPrefix(req.URL.RawPath, "/api/v1")
				if !strings.HasPrefix(req.URL.RawPath, "/") {
					req.URL.RawPath = "/" + req.URL.RawPath
				}
			}
			req.Host = target.Host
		}
		rp.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
			cid := strings.TrimSpace(r.Header.Get("X-Correlation-Id"))
			log.Printf("[proxy] cid=%s upstream=%s path=%s err=%v", cid, serviceName, r.URL.Path, err)
			if cid != "" {
				w.Header().Set("X-Correlation-Id", cid)
			}
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusBadGateway)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error": map[string]any{
					"code":          "BAD_GATEWAY",
					"message":       "upstream service unavailable",
					"correlationId": cid,
				},
			})
		}
		rules = append(rules, RouteRule{
			Prefixes: cfg.prefixes,
			Service:  cfg.envKey,
			Target:   target,
			Proxy:    rp,
		})
		for _, p := range cfg.prefixes {
			if strings.Count(p, "/") == 1 {
				prefixMap[p] = rp
			}
		}
	}
	return &Router{rules: rules, prefixMap: prefixMap}, nil
}

func (r *Router) Match(apiPath string) (*httputil.ReverseProxy, bool) {
	sub := strings.TrimPrefix(apiPath, "/api/v1")
	if strings.HasPrefix(sub, "/") {
		seg := sub
		if idx := strings.IndexByte(sub[1:], '/'); idx >= 0 {
			seg = sub[:idx+1]
		}
		if rp, ok := r.prefixMap[seg]; ok {
			return rp, true
		}
	}
	for _, rule := range r.rules {
		for _, p := range rule.Prefixes {
			if sub == p || strings.HasPrefix(sub, p+"/") {
				return rule.Proxy, true
			}
		}
	}
	return nil, false
}

// TargetAndTransport returns the configured upstream target URL and HTTP RoundTripper
// for a service key (e.g. "PROCUREMENT_SERVICE_URL").
func (r *Router) TargetAndTransport(serviceEnvKey string) (*url.URL, http.RoundTripper, bool) {
	for _, rule := range r.rules {
		if rule.Service == serviceEnvKey {
			tr := http.DefaultTransport
			if rule.Proxy != nil && rule.Proxy.Transport != nil {
				tr = rule.Proxy.Transport
			}
			return rule.Target, tr, true
		}
	}
	return nil, nil, false
}
