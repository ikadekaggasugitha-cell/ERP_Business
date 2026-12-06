package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

type orgSummary struct {
	ID                 string  `json:"id"`
	Code               string  `json:"code"`
	Name               string  `json:"name"`
	Type               string  `json:"type"`
	ParentID           *string `json:"parentId"`
	FunctionalCurrency string  `json:"functionalCurrency"`
}

type dynamicUserSession struct {
	UserID        string
	Username      string
	FullName      string
	Email         string
	Roles         []string
	Permissions   []string
	OrgScope      []string
	ActiveOrg     orgSummary
	Organizations []orgSummary
}

var devOrganizations = []orgSummary{
	{
		ID:                 defaultOrgID,
		Code:               "HLD-01",
		Name:               "PT Sinergi Investasi Properti (Head Office / Holding)",
		Type:               "HOLDING",
		ParentID:           nil,
		FunctionalCurrency: "IDR",
	},
	{
		ID:                 branchOrgID,
		Code:               "SUB-PRO",
		Name:               "PT Sinergi Properti Jakarta (Anak Perusahaan)",
		Type:               "COMPANY",
		ParentID:           strPtr(defaultOrgID),
		FunctionalCurrency: "IDR",
	},
	{
		ID:                 subLogOrgID,
		Code:               "SUB-LOG",
		Name:               "PT Sinergi Logistik Nusantara (Anak Perusahaan)",
		Type:               "COMPANY",
		ParentID:           strPtr(defaultOrgID),
		FunctionalCurrency: "IDR",
	},
	{
		ID:                 brcJktOrgID,
		Code:               "BRC-JKT",
		Name:               "Cabang Jakarta Selatan (Branch)",
		Type:               "BRANCH",
		ParentID:           strPtr(branchOrgID),
		FunctionalCurrency: "IDR",
	},
}

var internalHTTPClient = &http.Client{Timeout: 4 * time.Second}

func doInternalGET(ctx context.Context, rawURL string, scopeHeader string, secret []byte, dst any) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return false
	}
	req.Header.Set("X-Organization-Id", scopeHeader)
	req.Header.Set("X-Org-Scope", scopeHeader)
	req.Header.Set("X-User-Id", defaultUID)
	req.Header.Set("X-Roles", "SYSTEM_ADMIN")
	req.Header.Set("X-Admin-Tier", "0")
	req.Header.Set("X-Permissions", "user:read,security:read,org:read")
	httpx.SignGatewayRequest(req, gatewayHMACSecret(secret))
	resp, err := internalHTTPClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	return json.NewDecoder(resp.Body).Decode(dst) == nil
}

// resolveDynamicUser looks up a newly provisioned user from user-service, resolves role codes
// from security-service, and expands org subtrees via org-service so admin-created users can log in immediately.
func resolveDynamicUser(ctx context.Context, username string, secret []byte, requestedOrgID string) (dynamicUserSession, bool) {
	userSvcURL := strings.TrimRight(strings.TrimSpace(os.Getenv("USER_SERVICE_URL")), "/")
	if userSvcURL == "" {
		return dynamicUserSession{}, false
	}
	lookupScope := strings.Join([]string{defaultOrgID, branchOrgID, subLogOrgID, brcJktOrgID}, ",")
	if _, err := uuid.Parse(strings.TrimSpace(requestedOrgID)); err == nil && requestedOrgID != systemOrgID {
		lookupScope = requestedOrgID + "," + lookupScope
	}
	var uResp struct {
		ID                    string  `json:"id"`
		OrganizationID        string  `json:"organizationId"`
		Username              string  `json:"username"`
		Email                 string  `json:"email"`
		FullName              string  `json:"fullName"`
		Status                string  `json:"status"`
		DefaultOrganizationID *string `json:"defaultOrganizationId"`
		Roles                 []struct {
			OrganizationRefID string `json:"organizationRefId"`
			RoleID            string `json:"roleId"`
		} `json:"roles"`
	}
	if !doInternalGET(ctx, userSvcURL+"/users/lookup?username="+url.QueryEscape(username), lookupScope, secret, &uResp) {
		return dynamicUserSession{}, false
	}
	if uResp.ID == "" || !strings.EqualFold(uResp.Status, "Active") {
		return dynamicUserSession{}, false
	}

	// Resolve role UUIDs -> role codes and live granted permissions via security-service
	// so admin-configured custom roles (Full Access / View Only per module) take effect immediately at login.
	roleCodeByID := map[string]string{}
	rolesCatalogOK := false
	secURL := strings.TrimRight(strings.TrimSpace(os.Getenv("SECURITY_SERVICE_URL")), "/")
	if secURL != "" {
		var rList struct {
			Data []struct {
				ID   string `json:"id"`
				Code string `json:"code"`
			} `json:"data"`
		}
		if doInternalGET(ctx, secURL+"/roles?size=100", lookupScope+","+systemOrgID, secret, &rList) {
			rolesCatalogOK = true
			for _, r := range rList.Data {
				roleCodeByID[r.ID] = r.Code
			}
		}
	}

	var roles []string
	var assignedRoleIDs []string
	var assignedOrgs []string
	for _, a := range uResp.Roles {
		if a.OrganizationRefID != "" && !slices.Contains(assignedOrgs, a.OrganizationRefID) {
			assignedOrgs = append(assignedOrgs, a.OrganizationRefID)
		}
		if a.RoleID != "" && !slices.Contains(assignedRoleIDs, a.RoleID) {
			assignedRoleIDs = append(assignedRoleIDs, a.RoleID)
		}
		if code, ok := roleCodeByID[a.RoleID]; ok && code != "" && !slices.Contains(roles, code) {
			roles = append(roles, code)
		}
	}

	// Never fabricate a VIEWER fallback when the user has assigned roles in user-service
	// that failed to resolve against security-service; let resolveDevPersona handle it.
	if len(assignedRoleIDs) > 0 && (!rolesCatalogOK || len(roles) == 0) {
		return dynamicUserSession{}, false
	}

	var dynamicPerms []string
	if secURL != "" {
		for _, roleID := range assignedRoleIDs {
			var pList struct {
				Data []struct {
					Code string `json:"code"`
				} `json:"data"`
			}
			if doInternalGET(ctx, secURL+"/roles/"+roleID+"/permissions", lookupScope+","+systemOrgID, secret, &pList) {
				for _, p := range pList.Data {
					if code := strings.TrimSpace(p.Code); code != "" && !slices.Contains(dynamicPerms, code) {
						dynamicPerms = append(dynamicPerms, code)
					}
				}
			}
		}
	}
	if len(roles) == 0 {
		roles = []string{"VIEWER"}
	}
	if len(assignedOrgs) == 0 {
		if uResp.DefaultOrganizationID != nil && *uResp.DefaultOrganizationID != "" {
			assignedOrgs = append(assignedOrgs, *uResp.DefaultOrganizationID)
		} else if uResp.OrganizationID != "" {
			assignedOrgs = append(assignedOrgs, uResp.OrganizationID)
		}
	}

	// Expand subtrees via org-service for tiered admins (HOLDING_ADMIN / SUBSIDIARY_ADMIN / BRANCH_ADMIN).
	orgScope := slices.Clone(assignedOrgs)
	orgSvcURL := strings.TrimRight(strings.TrimSpace(os.Getenv("ORG_SERVICE_URL")), "/")
	if orgSvcURL != "" && httpx.AdminTierForRoles(roles) <= httpx.AdminTierBranch {
		for _, oid := range assignedOrgs {
			var descResp struct {
				DescendantIDs []string `json:"descendantIds"`
			}
			if doInternalGET(ctx, orgSvcURL+"/organizations/"+oid+"/descendants", lookupScope, secret, &descResp) {
				for _, did := range descResp.DescendantIDs {
					if did != "" && did != systemOrgID && !slices.Contains(orgScope, did) {
						orgScope = append(orgScope, did)
					}
				}
			}
		}
	}

	// Build visible organization summaries from org-service (fallback to filterOrgsForScope).
	visibleOrgs := resolveVisibleOrgs(ctx, orgScope, roles, secret)

	activeID := ""
	if uResp.DefaultOrganizationID != nil && slices.Contains(orgScope, *uResp.DefaultOrganizationID) {
		activeID = *uResp.DefaultOrganizationID
	} else if len(orgScope) > 0 {
		activeID = orgScope[0]
	}
	activeOrg := resolveOrg(activeID, "")
	for _, o := range visibleOrgs {
		if o.ID == activeID {
			activeOrg = o
			break
		}
	}
	return dynamicUserSession{
		UserID:        uResp.ID,
		Username:      uResp.Username,
		FullName:      uResp.FullName,
		Email:         uResp.Email,
		Roles:         roles,
		Permissions:   dynamicPerms,
		OrgScope:      orgScope,
		ActiveOrg:     activeOrg,
		Organizations: visibleOrgs,
	}, true
}

func isDemoUsername(raw string) bool {
	u := strings.ToLower(strings.TrimSpace(raw))
	u = strings.TrimSuffix(u, "@sinergi.example.com")
	return u == "demo" || u == "demo.viewer"
}

func resolveDevPersona(username string, requested orgSummary) (roles []string, orgScope []string, defaultOrg orgSummary, fullName string) {
	u := strings.ToLower(strings.TrimSpace(username))
	u = strings.TrimSuffix(u, "@sinergi.example.com")
	switch u {
	case "demo", "demo.viewer":
		return []string{"DEMO_VIEWER"},
			[]string{defaultOrgID, branchOrgID, subLogOrgID, brcJktOrgID},
			devOrganizations[0],
			"Akun Demo (Lihat Saja)"
	case "admin.system":
		return []string{"SYSTEM_ADMIN"},
			[]string{defaultOrgID, branchOrgID, subLogOrgID, brcJktOrgID},
			devOrganizations[0],
			"Platform System Administrator (IT)"
	case "admin.finance":
		return []string{"HOLDING_ADMIN", "FINANCE_MANAGER"},
			[]string{defaultOrgID, branchOrgID, subLogOrgID, brcJktOrgID},
			devOrganizations[0],
			"Chief Financial Officer (Head Office)"
	case "admin.ho":
		return []string{"HOLDING_ADMIN"},
			[]string{defaultOrgID, branchOrgID, subLogOrgID, brcJktOrgID},
			devOrganizations[0],
			"Admin Utama Head Office (Holding)"
	case "admin.properti", "admin.sub":
		return []string{"SUBSIDIARY_ADMIN"},
			[]string{branchOrgID, brcJktOrgID},
			devOrganizations[1],
			"Admin Anak Perusahaan (Properti)"
	case "admin.logistik":
		return []string{"SUBSIDIARY_ADMIN"},
			[]string{subLogOrgID},
			devOrganizations[2],
			"Admin Anak Perusahaan (Logistik)"
	case "admin.cabang", "admin.jkt":
		return []string{"BRANCH_ADMIN"},
			[]string{brcJktOrgID},
			devOrganizations[3],
			"Admin Cabang Jakarta Selatan"
	case "executive.cfo", "direksi":
		return []string{"EXECUTIVE"},
			[]string{defaultOrgID, branchOrgID, subLogOrgID, brcJktOrgID},
			devOrganizations[0],
			"Direktur Utama / Executive Approver"
	case "finance.mgr":
		return []string{"FINANCE_MANAGER"},
			[]string{defaultOrgID, branchOrgID},
			devOrganizations[0],
			"Kepala Divisi Finance & Accounting"
	case "finance.spv":
		return []string{"FINANCE_SUPERVISOR"},
			[]string{branchOrgID},
			devOrganizations[1],
			"Supervisor Finance & Accounting"
	case "finance.staff":
		return []string{"FINANCE_STAFF"},
			[]string{branchOrgID},
			devOrganizations[1],
			"Staf Akuntansi (Maker)"
	case "tax.treasury":
		return []string{"TAX_TREASURY_OFFICER"},
			[]string{defaultOrgID},
			devOrganizations[0],
			"Tax & Treasury Officer"
	case "procurement.mgr":
		return []string{"PROCUREMENT_MANAGER"},
			[]string{branchOrgID},
			devOrganizations[1],
			"Kepala Divisi Procurement"
	case "procurement.spv":
		return []string{"PROCUREMENT_SUPERVISOR"},
			[]string{branchOrgID},
			devOrganizations[1],
			"Supervisor Procurement"
	case "procurement.staff":
		return []string{"PROCUREMENT_STAFF"},
			[]string{branchOrgID},
			devOrganizations[1],
			"Staf Pengadaan (Maker)"
	case "warehouse.mgr":
		return []string{"WAREHOUSE_MANAGER"},
			[]string{subLogOrgID},
			devOrganizations[2],
			"Kepala Divisi Warehouse & Logistik"
	case "warehouse.spv":
		return []string{"WAREHOUSE_SUPERVISOR"},
			[]string{subLogOrgID},
			devOrganizations[2],
			"Supervisor Gudang & Logistik"
	case "warehouse.staff":
		return []string{"WAREHOUSE_STAFF"},
			[]string{subLogOrgID},
			devOrganizations[2],
			"Staf Gudang (Maker)"
	case "sales.mgr":
		return []string{"SALES_MANAGER"},
			[]string{branchOrgID},
			devOrganizations[1],
			"Kepala Divisi Sales & CRM"
	case "sales.spv":
		return []string{"SALES_SUPERVISOR"},
			[]string{branchOrgID},
			devOrganizations[1],
			"Supervisor Sales & CRM"
	case "sales.staff":
		return []string{"SALES_STAFF"},
			[]string{brcJktOrgID},
			devOrganizations[3],
			"Staf Penjualan (Maker)"
	case "ops.mgr":
		return []string{"OPERATIONS_MANAGER"},
			[]string{branchOrgID, brcJktOrgID},
			devOrganizations[1],
			"Kepala Divisi Operations & Proyek"
	case "ops.spv":
		return []string{"OPERATIONS_SUPERVISOR"},
			[]string{branchOrgID},
			devOrganizations[1],
			"Supervisor Operasi & Pemeliharaan"
	case "ops.staff":
		return []string{"OPERATIONS_STAFF"},
			[]string{brcJktOrgID},
			devOrganizations[3],
			"Staf Operasi & Proyek (Maker)"
	case "hr.mgr":
		return []string{"HR_MANAGER"},
			[]string{defaultOrgID},
			devOrganizations[0],
			"Kepala Divisi HR & Payroll"
	case "hr.spv":
		return []string{"HR_SUPERVISOR"},
			[]string{branchOrgID},
			devOrganizations[1],
			"Supervisor SDM"
	case "hr.staff":
		return []string{"HR_STAFF"},
			[]string{branchOrgID},
			devOrganizations[1],
			"Staf SDM (Non-Payroll)"
	case "auditor.it", "auditor.internal":
		return []string{"AUDITOR"},
			[]string{defaultOrgID, branchOrgID, subLogOrgID, brcJktOrgID},
			devOrganizations[0],
			"Internal Auditor & IT Governance"
	case "viewer":
		return []string{"VIEWER"},
			[]string{branchOrgID},
			devOrganizations[1],
			"Business Viewer (Read-Only)"
	default:
		return []string{"ACCOUNTANT"},
			[]string{requested.ID},
			requested,
			username
	}
}

func resolveVisibleOrgs(ctx context.Context, orgScope, roles []string, secret []byte) []orgSummary {
	orgSvcURL := strings.TrimRight(strings.TrimSpace(os.Getenv("ORG_SERVICE_URL")), "/")
	var visibleOrgs []orgSummary
	if orgSvcURL != "" && len(orgScope) > 0 {
		var oList struct {
			Data []struct {
				ID       string  `json:"id"`
				Code     string  `json:"code"`
				Name     string  `json:"name"`
				ParentID *string `json:"parentId"`
			} `json:"data"`
		}
		if doInternalGET(ctx, orgSvcURL+"/organizations?size=100", strings.Join(orgScope, ","), secret, &oList) {
			for _, o := range oList.Data {
				if slices.Contains(orgScope, o.ID) {
					visibleOrgs = append(visibleOrgs, orgSummary{
						ID: o.ID, Code: o.Code, Name: o.Name, Type: "COMPANY", ParentID: o.ParentID, FunctionalCurrency: "IDR",
					})
				}
			}
		}
	}
	if len(visibleOrgs) == 0 {
		return filterOrgsForScope(orgScope, roles)
	}
	return visibleOrgs
}

func filterOrgsForScope(orgScope, roles []string) []orgSummary {
	if slices.Contains(roles, "SYSTEM_ADMIN") {
		return devOrganizations
	}
	out := make([]orgSummary, 0, len(orgScope))
	seen := make(map[string]struct{}, len(orgScope))
	for _, id := range orgScope {
		clean := strings.TrimSpace(id)
		if clean == "" || clean == systemOrgID {
			continue
		}
		if _, ok := seen[clean]; ok {
			continue
		}
		if _, err := uuid.Parse(clean); err != nil {
			continue
		}
		seen[clean] = struct{}{}
		out = append(out, resolveOrg(clean, ""))
	}
	if len(out) == 0 {
		return []orgSummary{devOrganizations[0]}
	}
	return out
}

func resolveOrg(orgID, orgCode string) orgSummary {
	for _, o := range devOrganizations {
		if orgID != "" && strings.EqualFold(o.ID, orgID) {
			return o
		}
		if orgCode != "" && strings.EqualFold(o.Code, orgCode) {
			return o
		}
	}
	if _, err := uuid.Parse(orgID); err == nil && orgID != systemOrgID {
		code := orgCode
		if code == "" {
			code = "CUSTOM"
		}
		return orgSummary{
			ID:                 orgID,
			Code:               code,
			Name:               "Organization " + code,
			Type:               "COMPANY",
			FunctionalCurrency: "IDR",
		}
	}
	return devOrganizations[0]
}
