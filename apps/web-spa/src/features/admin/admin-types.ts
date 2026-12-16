import { z } from 'zod';

export interface OrgType {
  id: string;
  organizationId: string;
  code: string;
  name: string;
  levelHint?: number | null;
  isActive: boolean;
  rowVersion: number;
}

export interface OrgRecord {
  id: string;
  organizationId: string;
  code: string;
  name: string;
  organizationTypeId: string;
  parentId?: string | null;
  path: string;
  status: string;
  effectiveFrom: string;
  effectiveTo?: string | null;
  descendantCount?: number;
  depth?: number;
  rowVersion: number;
}

export interface OrgTreeNode {
  node: OrgRecord;
  children: OrgTreeNode[];
}

export const FUNCTIONAL_UNIT_TYPES = [
  'COMPANY_CODE',
  'CONTROLLING_AREA',
  'CREDIT_CONTROL_AREA',
  'PLANT',
  'STORAGE_LOCATION',
  'PURCHASING_ORG',
  'SALES_ORG',
  'DISTRIBUTION_CHANNEL',
  'SHIPPING_POINT',
] as const;
export type FunctionalUnitType = (typeof FUNCTIONAL_UNIT_TYPES)[number];

export const FUNCTIONAL_ASSIGNMENT_TYPES = [
  'COMPANY_CODE_CONTROLLING_AREA',
  'COMPANY_CODE_CREDIT_CONTROL_AREA',
  'COMPANY_CODE_PLANT',
  'PLANT_STORAGE_LOCATION',
  'PLANT_PURCHASING_ORG',
  'PLANT_SALES_ORG',
  'PLANT_SHIPPING_POINT',
  'SALES_ORG_DISTRIBUTION_CHANNEL',
] as const;
export type FunctionalAssignmentType = (typeof FUNCTIONAL_ASSIGNMENT_TYPES)[number];

export const FUNCTIONAL_ASSIGNMENT_PAIRS: Record<
  FunctionalAssignmentType,
  { source: FunctionalUnitType; target: FunctionalUnitType }
> = {
  COMPANY_CODE_CONTROLLING_AREA: { source: 'COMPANY_CODE', target: 'CONTROLLING_AREA' },
  COMPANY_CODE_CREDIT_CONTROL_AREA: {
    source: 'COMPANY_CODE',
    target: 'CREDIT_CONTROL_AREA',
  },
  COMPANY_CODE_PLANT: { source: 'COMPANY_CODE', target: 'PLANT' },
  PLANT_STORAGE_LOCATION: { source: 'PLANT', target: 'STORAGE_LOCATION' },
  PLANT_PURCHASING_ORG: { source: 'PLANT', target: 'PURCHASING_ORG' },
  PLANT_SALES_ORG: { source: 'PLANT', target: 'SALES_ORG' },
  PLANT_SHIPPING_POINT: { source: 'PLANT', target: 'SHIPPING_POINT' },
  SALES_ORG_DISTRIBUTION_CHANNEL: {
    source: 'SALES_ORG',
    target: 'DISTRIBUTION_CHANNEL',
  },
};

export interface FunctionalUnit {
  id: string;
  organizationId: string;
  unitType: FunctionalUnitType;
  code: string;
  name: string;
  organizationRefId?: string | null;
  isActive: boolean;
  rowVersion: number;
}

export interface FunctionalAssignment {
  id: string;
  organizationId: string;
  assignmentType: FunctionalAssignmentType;
  sourceUnitId: string;
  sourceCode: string;
  sourceName: string;
  sourceUnitType: string;
  targetUnitId: string;
  targetCode: string;
  targetName: string;
  targetUnitType: string;
  rowVersion: number;
}

export interface AdminUser {
  id: string;
  organizationId: string;
  username: string;
  email: string;
  fullName: string;
  status: string;
  defaultOrganizationId?: string | null;
  rowVersion: number;
}

export interface UserRoleAssignment {
  id: string;
  userId: string;
  organizationRefId: string;
  roleId: string;
  rowVersion: number;
}

export interface SecurityRole {
  id: string;
  organizationId: string;
  code: string;
  name: string;
  isSystem: boolean;
  adminTier?: number;
  defaultScopeType?: string;
  rowVersion: number;
}

export interface SecurityPermission {
  id: string;
  organizationId?: string;
  code: string;
  module: string;
  action: string;
  rowVersion?: number;
}

export interface GatewayHealthStatus {
  status: 'online' | 'degraded' | 'offline';
  httpStatus?: number;
  endpoint: string;
  checkedAt: string;
  detail?: string;
}

const isoDateRegex = /^\d{4}-\d{2}-\d{2}$/;

export const createOrgTypeSchema = z.object({
  code: z.string().trim().min(1, 'Type code is required').max(64),
  name: z.string().trim().min(1, 'Type name is required').max(150),
  levelHint: z.number().int().min(0).max(99).optional(),
});
export type CreateOrgTypeValues = z.infer<typeof createOrgTypeSchema>;

export const orgFormSchema = z.object({
  code: z.string().trim().min(1, 'Code is required').max(64),
  name: z.string().trim().min(1, 'Name is required').max(200),
  organizationTypeId: z.string().trim().min(1, 'Organization type is required'),
  parentId: z.string().trim().optional().or(z.literal('')),
  effectiveFrom: z
    .string()
    .trim()
    .refine((v) => v === '' || isoDateRegex.test(v), 'Use YYYY-MM-DD')
    .optional()
    .or(z.literal('')),
  effectiveTo: z
    .string()
    .trim()
    .refine((v) => v === '' || isoDateRegex.test(v), 'Use YYYY-MM-DD')
    .optional()
    .or(z.literal('')),
  address: z.string().trim().max(300).optional().or(z.literal('')),
  city: z.string().trim().max(120).optional().or(z.literal('')),
  province: z.string().trim().max(120).optional().or(z.literal('')),
  picName: z.string().trim().max(150).optional().or(z.literal('')),
  picPhone: z.string().trim().max(50).optional().or(z.literal('')),
  autoProvisionWarehouse: z.boolean().optional(),
  autoProvisionCostCenter: z.boolean().optional(),
});
export type OrgFormValues = z.infer<typeof orgFormSchema>;

export const userFormSchema = z.object({
  username: z.string().trim().min(2, 'Username >= 2 chars').max(64),
  email: z.string().trim().email('Valid email required'),
  fullName: z.string().trim().min(1, 'Full name required').max(200),
  defaultOrganizationId: z.string().trim().optional().or(z.literal('')),
});
export type UserFormValues = z.infer<typeof userFormSchema>;

export const roleFormSchema = z.object({
  code: z.string().trim().min(1, 'Role code required').max(64),
  name: z.string().trim().min(1, 'Role name required').max(150),
});
export type RoleFormValues = z.infer<typeof roleFormSchema>;

export const permissionFormSchema = z.object({
  code: z.string().trim().min(1, 'Permission code required').max(100),
  module: z.string().trim().min(1, 'Module required').max(64),
  action: z.string().trim().min(1, 'Action required').max(64),
});
export type PermissionFormValues = z.infer<typeof permissionFormSchema>;

export interface ProvisionAssignmentInput {
  organizationRefId: string;
  roleId: string;
  roleCode?: string;
}

export interface ProvisionUserValues extends UserFormValues {
  assignments: ProvisionAssignmentInput[];
}

export const adminKeys = {
  orgAll: ['admin', 'org'] as const,
  orgTypes: (orgId: string | undefined) => ['admin', 'org-types', orgId] as const,
  orgs: (orgId: string | undefined, resource: 'organizations' | 'org-units', status: string, page: number) =>
    ['admin', 'orgs', orgId, resource, status, page] as const,
  orgHierarchy: (
    orgId: string | undefined,
    resource: 'organizations' | 'org-units',
    rootId: string | null,
  ) => ['admin', 'org-hierarchy', orgId, resource, rootId] as const,
  functionalAll: ['admin', 'functional'] as const,
  functionalUnits: (orgId: string | undefined) =>
    ['admin', 'functional', 'units', orgId] as const,
  functionalAssignments: (orgId: string | undefined) =>
    ['admin', 'functional', 'assignments', orgId] as const,
  userAll: ['admin', 'users'] as const,
  users: (orgId: string | undefined, status: string, page: number) =>
    ['admin', 'users', orgId, status, page] as const,
  userRoles: (orgId: string | undefined, userId: string | null) =>
    ['admin', 'user-roles', orgId, userId] as const,
  securityAll: ['admin', 'security'] as const,
  roles: (orgId: string | undefined, page: number) => ['admin', 'roles', orgId, page] as const,
  rolePermissions: (orgId: string | undefined, roleId: string | null) =>
    ['admin', 'role-permissions', orgId, roleId] as const,
  permissions: (orgId: string | undefined, moduleFilter: string) =>
    ['admin', 'permissions', orgId, moduleFilter] as const,
};

export function buildOrgHierarchyTree(records: OrgRecord[]): OrgTreeNode[] {
  const byId = new Map<string, OrgTreeNode>();
  for (const r of records) {
    byId.set(r.id, { node: r, children: [] });
  }
  const roots: OrgTreeNode[] = [];
  for (const r of records) {
    const entry = byId.get(r.id);
    if (!entry) continue;
    const parent = r.parentId ? byId.get(r.parentId) : undefined;
    if (parent && parent.node.id !== r.id) {
      parent.children.push(entry);
    } else {
      roots.push(entry);
    }
  }
  const sortRecursive = (nodes: OrgTreeNode[]) => {
    nodes.sort((a, b) => a.node.code.localeCompare(b.node.code));
    for (const n of nodes) sortRecursive(n.children);
  };
  sortRecursive(roots);
  return roots;
}
