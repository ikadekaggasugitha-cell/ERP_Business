package main

import (
	"slices"
	"strings"
)

// rolePermissions maps canonical role codes to explicit dot/colon permissions.
// Admin tiers (SYSTEM_ADMIN, HOLDING_ADMIN, SUBSIDIARY_ADMIN, BRANCH_ADMIN) are strictly
// scoped to platform & organizational governance (SoD — no default financial/operational approvals).
// Functional roles are separated by division and job level (L1 Staff -> L2 Supervisor -> L3 Manager -> L5 Executive).
var rolePermissions = map[string][]string{
	// Tier 0: Platform / IT Superadmin (Admin Portal only; zero Backoffice or Reporting access)
	"SYSTEM_ADMIN": {
		"org.read", "org:read", "org:write",
		"user:read", "user:write",
		"security:read", "security:write",
		"localization.read", "localization:read", "localization.write", "localization:write",
		"audit.read", "audit:read",
	},
	// Tier 1: Head Office / Holding Admin (Admin Portal only; assign dual-role e.g. FINANCE_MANAGER for business access)
	"HOLDING_ADMIN": {
		"org.read", "org:read", "org:write",
		"user:read", "user:write",
		"security:read", "security:write",
		"localization.read", "localization:read", "localization.write", "localization:write",
		"audit.read", "audit:read",
	},
	// Tier 2: Subsidiary / Company Admin (Admin Portal only, scoped to own entity subtree)
	"SUBSIDIARY_ADMIN": {
		"org.read", "org:read", "org:write",
		"user:read", "user:write",
		"security:read", "security:write",
		"localization.read", "localization:read",
		"audit.read", "audit:read",
	},
	// Tier 3: Branch / Unit Admin (local user & audit administration + read-only RBAC catalog for role assignment)
	"BRANCH_ADMIN": {
		"org.read", "org:read",
		"user:read", "user:write",
		"security:read",
		"localization.read", "localization:read",
		"audit.read", "audit:read",
	},

	// L5: Executive / Board of Directors (read-only BI/business + high-level approvals; zero daily data entry)
	"EXECUTIVE": {
		"gl.read", "gl:read", "gl.approve", "gl:approve",
		"ap.read", "ap:read", "ap.approve", "ap:approve",
		"ar.read", "ar:read", "ar.approve", "ar:approve",
		"coa:read", "currency:read", "dimension:read",
		"tax.read", "tax:read", "tax.approve", "tax:approve",
		"treasury.read", "treasury:read", "treasury.approve", "treasury:approve",
		"fixedasset.read", "fixedasset:read",
		"budget.read", "budget:read", "budget.approve", "budget:approve",
		"financialclose.read", "financialclose:read", "financialclose.approve", "financialclose:approve",
		"consolidation.read", "consolidation:read", "consolidation.approve", "consolidation:approve",
		"procurement.read", "procurement:read", "procurement.approve", "procurement:approve",
		"inventory.read", "inventory:read",
		"sales.read", "sales:read",
		"manufacturing:read",
		"project.read", "project:read", "project.approve", "project:approve",
		"asset.read", "asset:read",
		"maintenance.read", "maintenance:read",
		"crm.read", "crm:read",
		"hr:read", "payroll:read", "payroll.approve", "payroll:approve",
		"masterdata:read",
		"workflow:read", "workflow.approve", "workflow:approve",
		"reporting.read", "reporting:read",
		"output:read",
		"migration:read",
		"job:read", "numberrange:read",
		"localization.read", "localization:read",
		"org.read", "org:read",
	},

	// Finance & Accounting Division (L3 Manager -> L2 Supervisor -> L1 Staff/Accountant + Tax/Treasury)
	"FINANCE_MANAGER": {
		"gl.create", "gl.read", "gl.update", "gl.approve", "gl:read", "gl:write", "gl:approve",
		"ap.create", "ap.read", "ap.update", "ap.approve", "ap:read", "ap:write", "ap:approve",
		"ar.create", "ar.read", "ar.update", "ar.approve", "ar:read", "ar:write", "ar:approve", "credit:release",
		"coa:read", "coa:write",
		"tax.create", "tax.read", "tax.update", "tax.approve", "tax:read", "tax:write", "tax:approve",
		"currency:read", "currency:write",
		"treasury.create", "treasury.read", "treasury.update", "treasury.approve", "treasury:read", "treasury:write", "treasury:approve",
		"dimension:read", "dimension:write",
		"fixedasset.read", "fixedasset.create", "fixedasset.update", "fixedasset:read", "fixedasset:write",
		"budget.read", "budget.create", "budget.update", "budget.approve", "budget:read", "budget:write", "budget:approve",
		"financialclose.read", "financialclose.create", "financialclose.update", "financialclose.approve", "financialclose:read", "financialclose:write", "financialclose:approve",
		"consolidation.read", "consolidation.create", "consolidation.update", "consolidation.approve", "consolidation:read", "consolidation:write", "consolidation:approve",
		"payroll:read", "payroll:write", "payroll:approve", "payroll.approve",
		"procurement.read", "procurement:read", "procurement.approve", "procurement:approve",
		"inventory.read", "inventory:read",
		"sales.read", "sales:read",
		"manufacturing:read",
		"project.read", "project:read",
		"asset.read", "asset:read",
		"maintenance.read", "maintenance:read",
		"crm.read", "crm:read",
		"masterdata:read", "masterdata:write",
		"workflow:read", "workflow:write", "workflow:approve", "workflow.approve",
		"reporting.read", "reporting:read",
		"output:read", "output:write",
		"migration:read", "migration:write",
		"job:read", "job:write", "numberrange:read", "numberrange:write",
		"localization.read", "localization:read",
		"org.read", "org:read",
	},
	"FINANCE_SUPERVISOR": {
		"gl.create", "gl.read", "gl.update", "gl:read", "gl:write",
		"ap.create", "ap.read", "ap.update", "ap:read", "ap:write",
		"ar.create", "ar.read", "ar.update", "ar:read", "ar:write",
		"tax.create", "tax.read", "tax.update", "tax:read", "tax:write",
		"treasury.create", "treasury.read", "treasury.update", "treasury:read", "treasury:write",
		"fixedasset.read", "fixedasset.create", "fixedasset.update", "fixedasset:read", "fixedasset:write",
		"financialclose.read", "financialclose:read", "financialclose:write",
		"coa:read", "currency:read", "dimension:read",
		"budget.read", "budget:read",
		"workflow:read", "workflow:write", "workflow:approve", "workflow.approve",
		"reporting.read", "reporting:read",
		"output:read", "output:write",
		"migration:read", "migration:write",
		"job:read", "job:write", "numberrange:read", "numberrange:write",
		"procurement.read", "procurement:read",
		"sales.read", "sales:read",
		"inventory.read", "inventory:read",
		"masterdata:read",
		"org.read", "org:read",
	},
	"ACCOUNTANT": {
		"gl.create", "gl.read", "gl.update", "gl:read", "gl:write",
		"ap.create", "ap.read", "ap.update", "ap:read", "ap:write",
		"ar.create", "ar.read", "ar.update", "ar:read", "ar:write",
		"tax.create", "tax.read", "tax.update", "tax:read", "tax:write",
		"treasury.read", "treasury:read",
		"fixedasset.read", "fixedasset.create", "fixedasset:read", "fixedasset:write",
		"coa:read", "currency:read", "dimension:read",
		"budget.read", "budget:read",
		"financialclose.read", "financialclose:read",
		"reporting.read", "reporting:read",
		"workflow:read", "workflow:write",
		"output:read", "output:write",
		"migration:read", "migration:write",
		"job:read", "job:write", "numberrange:read", "numberrange:write",
		"inventory.read", "inventory:read",
		"procurement.read", "procurement:read",
		"sales.read", "sales:read",
		"manufacturing:read",
		"masterdata:read",
		"org.read", "org:read",
	},
	"FINANCE_STAFF": {
		"gl.create", "gl.read", "gl.update", "gl:read", "gl:write",
		"ap.create", "ap.read", "ap.update", "ap:read", "ap:write",
		"ar.create", "ar.read", "ar.update", "ar:read", "ar:write",
		"tax.create", "tax.read", "tax.update", "tax:read", "tax:write",
		"treasury.read", "treasury:read",
		"fixedasset.read", "fixedasset.create", "fixedasset:read", "fixedasset:write",
		"coa:read", "currency:read", "dimension:read",
		"budget.read", "budget:read",
		"reporting.read", "reporting:read",
		"workflow:read", "workflow:write",
		"output:read",
		"migration:read",
		"job:read", "numberrange:read",
		"procurement.read", "procurement:read",
		"sales.read", "sales:read",
		"masterdata:read",
		"org.read", "org:read",
	},
	"TAX_TREASURY_OFFICER": {
		"tax.create", "tax.read", "tax.update", "tax:read", "tax:write",
		"treasury.create", "treasury.read", "treasury.update", "treasury:read", "treasury:write",
		"currency:read", "currency:write",
		"ap.read", "ap:read", "ar.read", "ar:read",
		"gl.read", "gl:read", "coa:read",
		"reporting.read", "reporting:read",
		"workflow:read", "workflow:write",
		"org.read", "org:read",
	},

	// Procurement Division (L3 Manager -> L2 Supervisor -> L1 Staff; SoD: no inventory/AP write)
	"PROCUREMENT_MANAGER": {
		"procurement.create", "procurement.read", "procurement.update", "procurement.approve", "procurement:read", "procurement:write", "procurement:approve",
		"inventory.read", "inventory:read",
		"ap.read", "ap:read",
		"budget.read", "budget:read",
		"asset.read", "asset:read",
		"masterdata:read", "masterdata:write",
		"workflow:read", "workflow:write", "workflow:approve", "workflow.approve",
		"reporting.read", "reporting:read",
		"output:read", "output:write",
		"migration:read", "migration:write",
		"job:read", "job:write", "numberrange:read", "numberrange:write",
		"localization.read", "localization:read",
		"org.read", "org:read",
	},
	"PROCUREMENT_SUPERVISOR": {
		"procurement.create", "procurement.read", "procurement.update", "procurement:read", "procurement:write",
		"inventory.read", "inventory:read",
		"ap.read", "ap:read",
		"budget.read", "budget:read",
		"masterdata:read",
		"workflow:read", "workflow:write", "workflow:approve", "workflow.approve",
		"output:read", "output:write",
		"migration:read", "migration:write",
		"job:read", "job:write", "numberrange:read", "numberrange:write",
		"org.read", "org:read",
	},
	"PROCUREMENT_STAFF": {
		"procurement.create", "procurement.read", "procurement.update", "procurement:read", "procurement:write",
		"inventory.read", "inventory:read",
		"budget.read", "budget:read",
		"masterdata:read",
		"workflow:read", "workflow:write",
		"output:read",
		"migration:read",
		"job:read", "numberrange:read",
		"org.read", "org:read",
	},

	// Warehouse & Logistics Division (L3 Manager -> L2 Supervisor -> L1 Staff; SoD: no PO/AR write)
	"WAREHOUSE_MANAGER": {
		"inventory.create", "inventory.read", "inventory.update", "inventory:read", "inventory:write",
		"asset.read", "asset.create", "asset.update", "asset:read", "asset:write",
		"procurement.read", "procurement:read",
		"sales.read", "sales:read",
		"maintenance.read", "maintenance:read",
		"masterdata:read",
		"workflow:read", "workflow:write", "workflow:approve", "workflow.approve",
		"reporting.read", "reporting:read",
		"output:read",
		"migration:read",
		"job:read", "numberrange:read",
		"localization.read", "localization:read",
		"org.read", "org:read",
	},
	"WAREHOUSE_SUPERVISOR": {
		"inventory.create", "inventory.read", "inventory.update", "inventory:read", "inventory:write",
		"asset.read", "asset.create", "asset.update", "asset:read", "asset:write",
		"procurement.read", "procurement:read",
		"sales.read", "sales:read",
		"maintenance.read", "maintenance:read",
		"masterdata:read",
		"workflow:read", "workflow:write", "workflow:approve", "workflow.approve",
		"output:read",
		"migration:read",
		"job:read", "numberrange:read",
		"org.read", "org:read",
	},
	"WAREHOUSE_STAFF": {
		"inventory.create", "inventory.read", "inventory.update", "inventory:read", "inventory:write",
		"asset.read", "asset:read",
		"procurement.read", "procurement:read",
		"sales.read", "sales:read",
		"masterdata:read",
		"workflow:read",
		"output:read",
		"migration:read",
		"job:read", "numberrange:read",
		"org.read", "org:read",
	},

	// Sales & CRM Division (L3 Manager -> L2 Supervisor -> L1 Staff; SoD: AR read-only)
	"SALES_MANAGER": {
		"sales.create", "sales.read", "sales.update", "sales:read", "sales:write",
		"crm.read", "crm.create", "crm.update", "crm:read", "crm:write",
		"ar.read", "ar:read",
		"inventory.read", "inventory:read",
		"project.read", "project:read",
		"masterdata:read", "masterdata:write",
		"workflow:read", "workflow:write", "workflow:approve", "workflow.approve",
		"reporting.read", "reporting:read",
		"output:read", "output:write",
		"migration:read", "migration:write",
		"job:read", "job:write", "numberrange:read", "numberrange:write",
		"localization.read", "localization:read",
		"org.read", "org:read",
	},
	"SALES_SUPERVISOR": {
		"sales.create", "sales.read", "sales.update", "sales:read", "sales:write",
		"crm.read", "crm.create", "crm.update", "crm:read", "crm:write",
		"ar.read", "ar:read",
		"inventory.read", "inventory:read",
		"masterdata:read",
		"workflow:read", "workflow:write", "workflow:approve", "workflow.approve",
		"output:read", "output:write",
		"migration:read", "migration:write",
		"job:read", "job:write", "numberrange:read", "numberrange:write",
		"org.read", "org:read",
	},
	"SALES_STAFF": {
		"sales.create", "sales.read", "sales.update", "sales:read", "sales:write",
		"crm.read", "crm.create", "crm.update", "crm:read", "crm:write",
		"ar.read", "ar:read",
		"inventory.read", "inventory:read",
		"masterdata:read",
		"workflow:read", "workflow:write",
		"output:read",
		"migration:read",
		"job:read", "numberrange:read",
		"org.read", "org:read",
	},

	// Operations, Manufacturing, Project & Maintenance Division (L3 -> L2 -> L1)
	"OPERATIONS_MANAGER": {
		"manufacturing:read", "manufacturing:write",
		"project.read", "project.create", "project.update", "project.approve", "project:read", "project:write", "project:approve",
		"asset.read", "asset.create", "asset.update", "asset:read", "asset:write",
		"maintenance.read", "maintenance.create", "maintenance.update", "maintenance:read", "maintenance:write",
		"inventory.read", "inventory:read",
		"procurement.read", "procurement:read",
		"dimension:read", "budget.read", "budget:read",
		"masterdata:read",
		"workflow:read", "workflow:write", "workflow:approve", "workflow.approve",
		"reporting.read", "reporting:read",
		"output:read", "output:write",
		"migration:read", "migration:write",
		"job:read", "job:write", "numberrange:read", "numberrange:write",
		"localization.read", "localization:read",
		"org.read", "org:read",
	},
	"OPERATIONS_SUPERVISOR": {
		"manufacturing:read", "manufacturing:write",
		"project.read", "project.create", "project.update", "project:read", "project:write",
		"asset.read", "asset:read",
		"maintenance.read", "maintenance.create", "maintenance.update", "maintenance:read", "maintenance:write",
		"inventory.read", "inventory:read",
		"procurement.read", "procurement:read",
		"masterdata:read",
		"workflow:read", "workflow:write", "workflow:approve", "workflow.approve",
		"output:read",
		"migration:read",
		"job:read", "numberrange:read",
		"org.read", "org:read",
	},
	"OPERATIONS_STAFF": {
		"manufacturing:read", "manufacturing:write",
		"project.read", "project.create", "project:read", "project:write",
		"maintenance.read", "maintenance.create", "maintenance:read", "maintenance:write",
		"inventory.read", "inventory:read",
		"asset.read", "asset:read",
		"masterdata:read",
		"workflow:read",
		"output:read",
		"migration:read",
		"job:read", "numberrange:read",
		"org.read", "org:read",
	},

	// Human Capital & Payroll Division (L3 -> L2 -> L1; payroll isolated from L1 staff)
	"HR_MANAGER": {
		"hr:read", "hr:write",
		"payroll:read", "payroll:write", "payroll:approve", "payroll.approve",
		"workflow:read", "workflow:write", "workflow:approve", "workflow.approve",
		"reporting.read", "reporting:read",
		"output:read", "output:write",
		"migration:read", "migration:write",
		"job:read", "job:write", "numberrange:read", "numberrange:write",
		"localization.read", "localization:read",
		"org.read", "org:read",
		"user:read",
	},
	"HR_SUPERVISOR": {
		"hr:read", "hr:write",
		"payroll:read",
		"workflow:read", "workflow:write", "workflow:approve", "workflow.approve",
		"output:read",
		"migration:read",
		"job:read", "numberrange:read",
		"org.read", "org:read",
	},
	"HR_STAFF": {
		"hr:read", "hr:write",
		"workflow:read", "workflow:write",
		"org.read", "org:read",
	},

	// Legacy minimal operational draft maker (prefer division-specific *_STAFF roles)
	"STAFF_OPERATOR": {
		"inventory.create", "inventory.read", "inventory.update", "inventory:read", "inventory:write",
		"maintenance.read", "maintenance.create", "maintenance:read", "maintenance:write",
		"asset.read", "asset:read",
		"masterdata:read",
		"workflow:read",
		"org.read", "org:read",
	},

	// Independent Oversight (100% Read-Only across all 30 modules & Portal Admin)
	"AUDITOR": {
		"gl.read", "gl:read",
		"ap.read", "ap:read",
		"ar.read", "ar:read",
		"coa:read",
		"tax.read", "tax:read",
		"currency:read",
		"treasury.read", "treasury:read",
		"fixedasset.read", "fixedasset:read",
		"dimension:read",
		"budget.read", "budget:read",
		"financialclose.read", "financialclose:read",
		"consolidation.read", "consolidation:read",
		"procurement.read", "procurement:read",
		"inventory.read", "inventory:read",
		"sales.read", "sales:read",
		"manufacturing:read",
		"project.read", "project:read",
		"asset.read", "asset:read",
		"maintenance.read", "maintenance:read",
		"crm.read", "crm:read",
		"hr:read", "payroll:read",
		"workflow:read", "masterdata:read",
		"org.read", "org:read",
		"user:read", "security:read",
		"audit.read", "audit:read",
		"localization.read", "localization:read",
		"reporting.read", "reporting:read",
		"output:read",
		"migration:read",
		"job:read", "numberrange:read",
	},

	// Business Read-Only Viewer (no Admin Portal, no Audit/Security/User/Payroll PII)
	"VIEWER": {
		"gl.read", "gl:read",
		"ap.read", "ap:read",
		"ar.read", "ar:read",
		"coa:read", "currency:read", "dimension:read",
		"budget.read", "budget:read",
		"inventory.read", "inventory:read",
		"procurement.read", "procurement:read",
		"sales.read", "sales:read",
		"manufacturing:read",
		"project.read", "project:read",
		"asset.read", "asset:read",
		"maintenance.read", "maintenance:read",
		"crm.read", "crm:read",
		"masterdata:read",
		"localization.read", "localization:read",
		"reporting.read", "reporting:read",
		"output:read",
		"migration:read",
		"job:read", "numberrange:read",
		"org.read", "org:read",
	},
}

func init() {
	// DEMO_VIEWER grants read-only oversight across all modules without any mutation permissions.
	rolePermissions["DEMO_VIEWER"] = slices.Clone(rolePermissions["AUDITOR"])
}

func isDemoViewerRoles(roles []string) bool {
	for _, r := range roles {
		if strings.EqualFold(strings.TrimSpace(r), "DEMO_VIEWER") {
			return true
		}
	}
	return false
}

func permissionsForRoles(roles []string) []string {
	var out []string
	seen := make(map[string]struct{}, 64)
	for _, role := range roles {
		for _, perm := range rolePermissions[strings.ToUpper(strings.TrimSpace(role))] {
			if _, ok := seen[perm]; !ok {
				seen[perm] = struct{}{}
				out = append(out, perm)
			}
		}
	}
	return out
}

// compactTokenPermissions strips permissions already implied by static rolePermissions
// so session cookies stay comfortably under Chrome's 4096-byte RFC 6265 limit while
// preserving any custom/dynamic permissions assigned in security_db.
func compactTokenPermissions(roles, allPerms []string) []string {
	base := permissionsForRoles(roles)
	baseSet := make(map[string]struct{}, len(base))
	for _, p := range base {
		baseSet[p] = struct{}{}
	}
	var extra []string
	seen := make(map[string]struct{}, len(allPerms))
	for _, p := range allPerms {
		if _, ok := baseSet[p]; ok {
			continue
		}
		if _, ok := seen[p]; !ok {
			seen[p] = struct{}{}
			extra = append(extra, p)
		}
	}
	return extra
}

// expandTokenPermissions restores static rolePermissions merged with any extra/custom
// permissions stored inside the JWT claims.
func expandTokenPermissions(roles, tokenPerms []string) []string {
	base := permissionsForRoles(roles)
	out := make([]string, 0, len(base)+len(tokenPerms))
	seen := make(map[string]struct{}, len(base)+len(tokenPerms))
	for _, p := range base {
		if _, ok := seen[p]; !ok {
			seen[p] = struct{}{}
			out = append(out, p)
		}
	}
	for _, p := range tokenPerms {
		if _, ok := seen[p]; !ok {
			seen[p] = struct{}{}
			out = append(out, p)
		}
	}
	return out
}
