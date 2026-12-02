import type { PortalMode, User } from '../types';
import {
  PORTAL_MODULES,
  type PortalNavGroup,
  type PortalNavItem,
} from './navigation-catalog.ts';

export { PORTAL_MODULES, type PortalNavGroup, type PortalNavItem };

export function getAdminTierLabel(
  user: Pick<User, 'roles' | 'adminTier'> | null | undefined
): string | null {
  if (!user) return null;
  const roles = new Set((user.roles ?? []).map((r) => r.trim().toUpperCase()));
  if (user.adminTier === 0 || roles.has('SYSTEM_ADMIN')) return 'System Admin';
  if (user.adminTier === 1 || roles.has('HOLDING_ADMIN')) return 'Head Office Admin';
  if (user.adminTier === 2 || roles.has('SUBSIDIARY_ADMIN')) return 'Subsidiary Admin';
  if (user.adminTier === 3 || roles.has('BRANCH_ADMIN')) return 'Branch Admin';
  return null;
}

const WRITE_ACTION_ALIASES: Record<string, ReadonlySet<string>> = {
  write: new Set(['write', 'create', 'update', 'delete', 'post', 'reverse']),
  create: new Set(['create', 'write']),
  update: new Set(['update', 'write']),
  delete: new Set(['delete', 'write']),
  approve: new Set(['approve']),
  read: new Set(['read', 'view', 'list']),
};

const normalizedPermCache = new WeakMap<readonly string[], Set<string>>();

function getGrantedSet(perms: readonly string[] | undefined): Set<string> {
  if (!perms || perms.length === 0) return new Set();
  const cached = normalizedPermCache.get(perms);
  if (cached) return cached;
  const set = new Set<string>();
  for (const p of perms) {
    const clean = p.trim().toLowerCase();
    if (clean) set.add(clean);
  }
  normalizedPermCache.set(perms, set);
  return set;
}

function parsePerm(perm: string): { domain: string; action: string } | null {
  const clean = perm.trim().toLowerCase();
  if (!clean) return null;
  const sepIdx = clean.search(/[:.]/);
  if (sepIdx === -1) {
    return { domain: clean, action: '*' };
  }
  const domain = clean.slice(0, sepIdx);
  const action = clean.slice(sepIdx + 1) || '*';
  return { domain, action };
}

function matchesSinglePermission(grantedPerms: Set<string>, requiredPerm: string): boolean {
  const reqClean = requiredPerm.trim().toLowerCase();
  if (!reqClean) return false;

  if (
    grantedPerms.has(reqClean) ||
    grantedPerms.has('*') ||
    grantedPerms.has('*:*') ||
    grantedPerms.has('*.*')
  ) {
    return true;
  }

  const req = parsePerm(reqClean);
  if (!req) return false;

  const acceptedByRequired = WRITE_ACTION_ALIASES[req.action];
  for (const granted of grantedPerms) {
    const g = parsePerm(granted);
    if (!g) continue;

    if (g.domain !== '*' && g.domain !== req.domain) continue;
    if (g.action === '*' || g.action === req.action) return true;
    if (acceptedByRequired?.has(g.action)) return true;
  }

  return false;
}

/**
 * Checks whether a user possesses the required permission (or any permission in an array),
 * seamlessly matching both dot-separated (gl.read / gl.*) and colon-separated (ap:read) claims.
 */
export function hasUserPermission(
  user: Pick<User, 'roles' | 'permissions'> | null | undefined,
  required: string | string[]
): boolean {
  if (!user) return false;

  const granted = getGrantedSet(user.permissions);
  if (granted.size === 0) return false;

  const list = Array.isArray(required) ? required : [required];
  if (list.length === 0) return true;
  return list.some((req) => matchesSinglePermission(granted, req));
}

export function filterNavByPortalAndPermission(
  portal: PortalMode,
  user: Pick<User, 'roles' | 'permissions'> | null | undefined
): PortalNavItem[] {
  const matched = PORTAL_MODULES.filter((item) => {
    if (item.portal !== portal) return false;
    if (item.permissions.length === 0) return true;
    return hasUserPermission(user, item.permissions);
  });
  // Strict Admin Portal separation: Backoffice dashboard only appears if the user holds at least one Backoffice module.
  if (portal === 'backoffice' && !matched.some((item) => item.id !== 'dashboard')) {
    return [];
  }
  return matched;
}

const PORTAL_ORDER: PortalMode[] = ['backoffice', 'admin', 'reporting'];

export function getAvailablePortals(
  user: Pick<User, 'roles' | 'permissions'> | null | undefined
): PortalMode[] {
  if (!user) return [];
  return PORTAL_ORDER.filter((portal) => filterNavByPortalAndPermission(portal, user).length > 0);
}

export function getDefaultLandingRoute(
  user: Pick<User, 'roles' | 'permissions'> | null | undefined
): { portal: PortalMode; to: string } {
  const portals = getAvailablePortals(user);
  if (portals.includes('backoffice')) {
    return { portal: 'backoffice', to: '/' };
  }
  if (portals.includes('admin')) {
    const firstAdmin = filterNavByPortalAndPermission('admin', user)[0]?.to ?? '/organizations';
    return { portal: 'admin', to: firstAdmin };
  }
  if (portals.includes('reporting')) {
    return { portal: 'reporting', to: '/reports' };
  }
  return { portal: 'backoffice', to: '/settings' };
}

// Route-level RBAC check: /settings (personal preferences) stays open to all authenticated users;
// / (Backoffice dashboard) requires at least one Backoffice module permission.
export function canAccessRoute(
  user: Pick<User, 'roles' | 'permissions'> | null | undefined,
  pathname: string
): boolean {
  if (!user) return false;
  if (pathname === '/settings' || pathname.startsWith('/settings/')) {
    return true;
  }
  if (pathname === '/') {
    return getAvailablePortals(user).includes('backoffice');
  }
  const match = PORTAL_MODULES.find(
    (item) => item.to !== '/' && (pathname === item.to || pathname.startsWith(`${item.to}/`))
  );
  if (!match || match.permissions.length === 0) {
    return true;
  }
  return hasUserPermission(user, match.permissions);
}
