import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiClient, resolveApiBaseUrl, unwrapListResponse } from '../../lib/api';
import { buildSearchParams } from '../../lib/feature-utils';
import type { ListEnvelope, PageMeta } from '../../types';
import {
  adminKeys,
  type GatewayHealthStatus,
  type PermissionFormValues,
  type RoleFormValues,
  type SecurityPermission,
  type SecurityRole,
} from './admin-types';

export function useRolesQuery(orgId: string | undefined, page = 1, size = 100) {
  return useQuery<{ items: SecurityRole[]; page: PageMeta }>({
    queryKey: adminKeys.roles(orgId, page),
    queryFn: async () => {
      const payload = await apiClient<ListEnvelope<SecurityRole> | SecurityRole[]>('/roles', {
        query: buildSearchParams({ page, size }),
      });
      return unwrapListResponse<SecurityRole>(payload);
    },
    enabled: Boolean(orgId),
  });
}

export function usePermissionsQuery(orgId: string | undefined, moduleFilter = '') {
  return useQuery<{ items: SecurityPermission[]; page: PageMeta }>({
    queryKey: adminKeys.permissions(orgId, moduleFilter),
    queryFn: async () => {
      const mod = moduleFilter.trim() || undefined;
      const items: SecurityPermission[] = [];
      const seen = new Set<string>();
      let lastPage: PageMeta = { number: 1, size: 100, totalElements: 0, totalPages: 1 };

      // Backend caps page size at 100 while the catalog has 240+ permissions across 30 modules.
      for (let page = 1; page <= 5; page += 1) {
        const payload = await apiClient<ListEnvelope<SecurityPermission> | SecurityPermission[]>(
          '/permissions',
          {
            query: buildSearchParams({ page, size: 100, module: mod }),
          },
        );
        const batch = unwrapListResponse<SecurityPermission>(payload);
        lastPage = batch.page;
        for (const p of batch.items) {
          if (!seen.has(p.id)) {
            seen.add(p.id);
            items.push(p);
          }
        }
        if (batch.items.length < 100 || items.length >= batch.page.totalElements) {
          break;
        }
      }

      return { items, page: { ...lastPage, size: items.length, totalElements: Math.max(lastPage.totalElements, items.length) } };
    },
    enabled: Boolean(orgId),
  });
}

export function useRolePermissionsQuery(orgId: string | undefined, roleId: string | null) {
  return useQuery<SecurityPermission[]>({
    queryKey: adminKeys.rolePermissions(orgId, roleId),
    queryFn: async () => {
      const payload = await apiClient<ListEnvelope<SecurityPermission> | SecurityPermission[]>(
        `/roles/${roleId}/permissions`,
      );
      return unwrapListResponse<SecurityPermission>(payload).items;
    },
    enabled: Boolean(orgId && roleId),
  });
}

function invalidateSecurityQueries(qc: ReturnType<typeof useQueryClient>) {
  void qc.invalidateQueries({ queryKey: adminKeys.securityAll });
  void qc.invalidateQueries({ queryKey: ['admin', 'roles'] });
  void qc.invalidateQueries({ queryKey: ['admin', 'role-permissions'] });
  void qc.invalidateQueries({ queryKey: ['admin', 'permissions'] });
}

export function useCreateRoleMutation() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (values: RoleFormValues) =>
      apiClient<SecurityRole>('/roles', {
        method: 'POST',
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify({
          code: values.code.trim(),
          name: values.name.trim(),
        }),
      }),
    onSuccess: () => {
      invalidateSecurityQueries(qc);
    },
  });
}

export function useUpdateRoleMutation() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      id,
      rowVersion,
      values,
    }: {
      id: string;
      rowVersion: number;
      values: RoleFormValues;
    }) =>
      apiClient<SecurityRole>(`/roles/${id}`, {
        method: 'PUT',
        ifMatch: String(rowVersion),
        body: JSON.stringify({
          name: values.name.trim(),
        }),
      }),
    onSuccess: () => {
      invalidateSecurityQueries(qc);
    },
  });
}

export function useDeleteRoleMutation() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, rowVersion }: { id: string; rowVersion: number }) =>
      apiClient<void>(`/roles/${id}`, {
        method: 'DELETE',
        ifMatch: String(rowVersion),
      }),
    onSuccess: () => {
      invalidateSecurityQueries(qc);
    },
  });
}

export function useCreatePermissionMutation() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (values: PermissionFormValues) =>
      apiClient<SecurityPermission>('/permissions', {
        method: 'POST',
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify({
          code: values.code.trim(),
          module: values.module.trim(),
          action: values.action.trim(),
        }),
      }),
    onSuccess: () => {
      invalidateSecurityQueries(qc);
    },
  });
}

export function useGrantRolePermissionMutation(roleId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ permissionId, permissionCode }: { permissionId: string; permissionCode?: string }) =>
      apiClient<{ roleId: string; permissionId: string }>(`/roles/${roleId}/permissions`, {
        method: 'POST',
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify(permissionCode ? { permissionId, permissionCode } : { permissionId }),
      }),
    onSuccess: () => {
      invalidateSecurityQueries(qc);
    },
  });
}

export function useRevokeRolePermissionMutation(roleId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ permissionId }: { permissionId: string }) =>
      apiClient<void>(`/roles/${roleId}/permissions/${permissionId}`, {
        method: 'DELETE',
      }),
    onSuccess: () => {
      invalidateSecurityQueries(qc);
    },
  });
}

export async function probeGatewayHealth(): Promise<GatewayHealthStatus> {
  const baseApiUrl = resolveApiBaseUrl();
  const originRoot = baseApiUrl.replace(/\/api\/v1\/?$/, '');
  const endpoint = originRoot ? `${originRoot}/healthz` : '/healthz';
  const checkedAt = new Date().toISOString();

  try {
    const res = await fetch(endpoint, { method: 'GET', credentials: 'include' });
    if (res.ok) {
      return { status: 'online', httpStatus: res.status, endpoint, checkedAt };
    }
    return {
      status: 'degraded',
      httpStatus: res.status,
      endpoint,
      checkedAt,
      detail: `HTTP ${res.status}`,
    };
  } catch (err) {
    return {
      status: 'offline',
      endpoint,
      checkedAt,
      detail: err instanceof Error ? err.message : 'Unreachable',
    };
  }
}
