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
      const payload = await apiClient<ListEnvelope<SecurityPermission> | SecurityPermission[]>(
        '/permissions',
        {
          query: buildSearchParams({
            page: 1,
            size: 200,
            module: moduleFilter.trim() || undefined,
          }),
        },
      );
      return unwrapListResponse<SecurityPermission>(payload);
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
      void qc.invalidateQueries({ queryKey: adminKeys.securityAll });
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
      void qc.invalidateQueries({ queryKey: adminKeys.securityAll });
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
      void qc.invalidateQueries({ queryKey: adminKeys.securityAll });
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
      void qc.invalidateQueries({ queryKey: adminKeys.securityAll });
    },
  });
}

export function useGrantRolePermissionMutation(roleId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ permissionId }: { permissionId: string }) =>
      apiClient<{ roleId: string; permissionId: string }>(`/roles/${roleId}/permissions`, {
        method: 'POST',
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify({ permissionId }),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: adminKeys.securityAll });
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
      void qc.invalidateQueries({ queryKey: adminKeys.securityAll });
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
