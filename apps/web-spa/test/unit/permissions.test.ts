import { describe, expect, it } from 'vitest';
import {
  canAccessRoute,
  filterNavByPortalAndPermission,
  getAvailablePortals,
  getDefaultLandingRoute,
  hasUserPermission,
} from '../../src/lib/permissions';

describe('RBAC Permission Helper', () => {
  it('normalizes dot and colon permissions accurately', () => {
    const accountant = { roles: ['ACCOUNTANT'], permissions: ['gl.*', 'ap:read', 'coa.write'] };
    expect(hasUserPermission(accountant, 'gl.post')).toBe(true);
    expect(hasUserPermission(accountant, 'gl:read')).toBe(true);
    expect(hasUserPermission(accountant, 'ap.read')).toBe(true);
    expect(hasUserPermission(accountant, 'ap:write')).toBe(false);
    expect(hasUserPermission(accountant, 'coa:write')).toBe(true);
  });

  it('does not bypass explicit permissions for admin roles (SoD)', () => {
    const sysAdmin = {
      roles: ['SYSTEM_ADMIN'],
      permissions: ['org:write', 'user:write', 'security:write', 'audit:read'],
    };
    expect(hasUserPermission(sysAdmin, 'security:write')).toBe(true);
    expect(hasUserPermission(sysAdmin, 'gl.approve')).toBe(false);
    expect(hasUserPermission(sysAdmin, 'payroll:approve')).toBe(false);
    expect(hasUserPermission({ roles: ['HOLDING_ADMIN'], permissions: [] }, 'ap:approve')).toBe(false);
  });

  it('isolates pure Admin roles strictly to Admin Portal with /organizations landing', () => {
    const holdingAdmin = {
      roles: ['HOLDING_ADMIN'],
      permissions: ['org:read', 'org:write', 'user:read', 'user:write', 'security:read', 'security:write', 'audit:read'],
    };
    expect(getAvailablePortals(holdingAdmin)).toEqual(['admin']);
    expect(filterNavByPortalAndPermission('admin', holdingAdmin).map((m) => m.id)).toEqual([
      'organizations',
      'users',
      'security',
      'audit',
    ]);
    expect(filterNavByPortalAndPermission('backoffice', holdingAdmin)).toHaveLength(0);
    expect(filterNavByPortalAndPermission('reporting', holdingAdmin)).toHaveLength(0);
    expect(getDefaultLandingRoute(holdingAdmin)).toEqual({ portal: 'admin', to: '/organizations' });
    expect(canAccessRoute(holdingAdmin, '/')).toBe(false);
    expect(canAccessRoute(holdingAdmin, '/journals')).toBe(false);
    expect(canAccessRoute(holdingAdmin, '/reports')).toBe(false);
    expect(canAccessRoute(holdingAdmin, '/organizations')).toBe(true);
    expect(canAccessRoute(holdingAdmin, '/settings')).toBe(true);

    const branchAdmin = {
      roles: ['BRANCH_ADMIN'],
      permissions: ['org:read', 'user:read', 'user:write', 'security:read', 'audit:read'],
    };
    expect(getAvailablePortals(branchAdmin)).toEqual(['admin']);
    expect(getDefaultLandingRoute(branchAdmin)).toEqual({ portal: 'admin', to: '/organizations' });
    const branchAdminNav = filterNavByPortalAndPermission('admin', branchAdmin);
    expect(branchAdminNav.some((m) => m.id === 'users')).toBe(true);
    expect(branchAdminNav.some((m) => m.id === 'audit')).toBe(true);
    expect(branchAdminNav.some((m) => m.id === 'security')).toBe(true);
    expect(hasUserPermission(branchAdmin, 'security:write')).toBe(false);

    // Explicit dual-role (Holding Admin + Finance Manager) sees all 3 portals and lands on Backoffice Dashboard.
    const dualRoleCfo = {
      roles: ['HOLDING_ADMIN', 'FINANCE_MANAGER'],
      permissions: ['org:write', 'user:write', 'security:write', 'audit:read', 'gl:read', 'gl:write', 'reporting.read'],
    };
    expect(getAvailablePortals(dualRoleCfo)).toEqual(['backoffice', 'admin', 'reporting']);
    expect(getDefaultLandingRoute(dualRoleCfo)).toEqual({ portal: 'backoffice', to: '/' });
  });

  it('restricts Admin Portal and routes for division users and viewers', () => {
    const reportingOnlyViewer = { roles: ['VIEWER'], permissions: ['reporting.read', 'org:read'] };
    expect(getAvailablePortals(reportingOnlyViewer)).toEqual(['reporting']);
    expect(getDefaultLandingRoute(reportingOnlyViewer)).toEqual({ portal: 'reporting', to: '/reports' });
    expect(filterNavByPortalAndPermission('admin', reportingOnlyViewer)).toHaveLength(0);
    expect(canAccessRoute(reportingOnlyViewer, '/security')).toBe(false);
    expect(canAccessRoute(reportingOnlyViewer, '/payroll')).toBe(false);
    expect(canAccessRoute(reportingOnlyViewer, '/reports')).toBe(true);
    expect(canAccessRoute(reportingOnlyViewer, '/settings')).toBe(true);

    const viewerWithCurrencyOnly = {
      roles: ['VIEWER'],
      permissions: ['currency:read', 'gl:read', 'org:read'],
    };
    expect(
      filterNavByPortalAndPermission('backoffice', viewerWithCurrencyOnly).some(
        (m) => m.id === 'treasury'
      )
    ).toBe(false);
    expect(canAccessRoute(viewerWithCurrencyOnly, '/treasury')).toBe(false);
    expect(canAccessRoute(viewerWithCurrencyOnly, '/currency')).toBe(true);

    const procurementStaff = {
      roles: ['PROCUREMENT_STAFF'],
      permissions: ['procurement:read', 'procurement:write', 'inventory:read', 'org:read'],
    };
    expect(getAvailablePortals(procurementStaff)).toEqual(['backoffice']);
    expect(getDefaultLandingRoute(procurementStaff)).toEqual({ portal: 'backoffice', to: '/' });
    expect(canAccessRoute(procurementStaff, '/procurement')).toBe(true);
    expect(canAccessRoute(procurementStaff, '/journals')).toBe(false);
    expect(canAccessRoute(procurementStaff, '/users')).toBe(false);

    const hrManager = {
      roles: ['HR_MANAGER'],
      permissions: ['hr:read', 'hr:write', 'payroll:read', 'payroll:write', 'user:read', 'org:read', 'reporting.read'],
    };
    expect(getAvailablePortals(hrManager)).toEqual(['backoffice', 'reporting']);
    expect(canAccessRoute(hrManager, '/users')).toBe(false);
  });

  it('prevents write permissions from escalating to approve permissions', () => {
    const accountant = {
      roles: ['ACCOUNTANT'],
      permissions: ['workflow:write', 'gl.update', 'gl.write'],
    };
    expect(hasUserPermission(accountant, 'workflow:write')).toBe(true);
    expect(hasUserPermission(accountant, 'workflow:approve')).toBe(false);
    expect(hasUserPermission(accountant, 'gl.approve')).toBe(false);

    const manager = {
      roles: ['FINANCE_MANAGER'],
      permissions: ['workflow:approve', 'gl.approve'],
    };
    expect(hasUserPermission(manager, 'workflow:approve')).toBe(true);
    expect(hasUserPermission(manager, 'gl.approve')).toBe(true);
  });
});
