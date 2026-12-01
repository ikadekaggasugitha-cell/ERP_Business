import { describe, expect, it } from 'vitest';
import {
  canAccessRoute,
  filterNavByPortalAndPermission,
  getAvailablePortals,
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

  it('restricts Admin Portal and routes by role tier and division', () => {
    const viewer = { roles: ['VIEWER'], permissions: ['reporting.read', 'org:read'] };
    expect(getAvailablePortals(viewer)).toEqual(['backoffice', 'reporting']);
    expect(filterNavByPortalAndPermission('admin', viewer)).toHaveLength(0);
    expect(canAccessRoute(viewer, '/security')).toBe(false);
    expect(canAccessRoute(viewer, '/payroll')).toBe(false);
    expect(canAccessRoute(viewer, '/reports')).toBe(true);
    expect(canAccessRoute(viewer, '/settings')).toBe(true);

    const procurementStaff = {
      roles: ['PROCUREMENT_STAFF'],
      permissions: ['procurement:read', 'procurement:write', 'inventory:read', 'org:read'],
    };
    expect(getAvailablePortals(procurementStaff)).toEqual(['backoffice']);
    expect(canAccessRoute(procurementStaff, '/procurement')).toBe(true);
    expect(canAccessRoute(procurementStaff, '/journals')).toBe(false);
    expect(canAccessRoute(procurementStaff, '/users')).toBe(false);

    const branchAdmin = {
      roles: ['BRANCH_ADMIN'],
      permissions: ['org:read', 'user:read', 'user:write', 'audit:read', 'reporting.read'],
    };
    expect(getAvailablePortals(branchAdmin)).toEqual(['backoffice', 'admin', 'reporting']);
    const branchAdminNav = filterNavByPortalAndPermission('admin', branchAdmin);
    expect(branchAdminNav.some((m) => m.id === 'users')).toBe(true);
    expect(branchAdminNav.some((m) => m.id === 'audit')).toBe(true);
    expect(branchAdminNav.some((m) => m.id === 'security')).toBe(false);
    expect(branchAdminNav.some((m) => m.id === 'localization')).toBe(false);
    expect(canAccessRoute(branchAdmin, '/security')).toBe(false);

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
