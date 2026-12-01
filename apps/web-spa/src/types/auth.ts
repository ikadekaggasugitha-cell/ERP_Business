export interface User {
  id: string;
  username: string;
  fullName: string;
  email: string;
  activeOrgId: string;
  adminTier?: number;
  roles: string[];
  permissions: string[];
}

export interface Organization {
  id: string;
  code: string;
  name: string;
  type:
    | 'HOLDING'
    | 'SUB_HOLDING'
    | 'COMPANY'
    | 'BRANCH'
    | 'WAREHOUSE'
    | 'DIVISION'
    | 'DEPARTMENT'
    | 'PLACE';
  parentId?: string | null;
  functionalCurrency: string;
  isActive?: boolean;
  rowVersion?: number;
}

export interface AuthSessionResponse {
  token?: string;
  streamTicket?: string;
  expiresIn?: number;
  user: User;
  activeOrg: Organization;
  organizations: Organization[];
}

export interface RoleDefinition {
  id: string;
  code: string;
  name: string;
  description?: string;
  permissions: string[];
  isSystem?: boolean;
  rowVersion?: number;
}

export interface UserAccountRecord {
  id: string;
  username: string;
  fullName: string;
  email: string;
  roles: string[];
  organizationIds: string[];
  status: 'ACTIVE' | 'LOCKED' | 'DISABLED' | string;
  lastLoginAt?: string;
  rowVersion?: number;
}
