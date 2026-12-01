package httpx

import (
	"context"
	"net/http"
	"strings"
)

// Hierarchical Admin Tiers (lower number = higher privilege).
const (
	AdminTierSystem     = 0  // Platform super-root (SYSTEM_ADMIN)
	AdminTierHolding    = 1  // Head Office / Holding primary admin (HOLDING_ADMIN)
	AdminTierSubsidiary = 2  // Subsidiary / Operating Company admin (SUBSIDIARY_ADMIN)
	AdminTierBranch     = 3  // Branch / Business Unit admin (BRANCH_ADMIN)
	AdminTierNone       = 99 // Non-admin functional roles
)

// AdminTierForRoles computes the strongest (lowest-numbered) admin tier from a role list.
func AdminTierForRoles(roles []string) int {
	best := AdminTierNone
	for _, r := range roles {
		switch strings.ToUpper(strings.TrimSpace(r)) {
		case "SYSTEM_ADMIN":
			return AdminTierSystem
		case "HOLDING_ADMIN":
			if AdminTierHolding < best {
				best = AdminTierHolding
			}
		case "SUBSIDIARY_ADMIN":
			if AdminTierSubsidiary < best {
				best = AdminTierSubsidiary
			}
		case "BRANCH_ADMIN":
			if AdminTierBranch < best {
				best = AdminTierBranch
			}
		}
	}
	return best
}

// CallerAdminTier returns the caller's effective admin tier (0..3, or 99 for non-admin).
func CallerAdminTier(ctx context.Context) int {
	if v, ok := ctx.Value(adminTierKey).(int); ok {
		return v
	}
	return AdminTierForRoles(Roles(ctx))
}

// CanDelegateTier reports whether an admin at callerTier is allowed to assign or manage
// a role at targetTier without vertical or lateral privilege escalation.
func CanDelegateTier(callerTier, targetTier int) bool {
	if callerTier == AdminTierSystem {
		return true
	}
	if callerTier == AdminTierNone || callerTier > AdminTierBranch {
		return false
	}
	return targetTier > callerTier
}

// RequireMaxAdminTier enforces that the caller has at least the given admin tier
// (e.g. AdminTierHolding for Head Office-only operations).
func RequireMaxAdminTier(r *http.Request, maxTier int) error {
	ctx := r.Context()
	if len(Roles(ctx)) == 0 && len(Permissions(ctx)) == 0 {
		if EnforceRBAC() {
			return Forbidden("head-office admin privilege required")
		}
		return nil
	}
	if CallerAdminTier(ctx) > maxTier {
		return Forbidden("insufficient admin hierarchy tier for this operation")
	}
	return nil
}
