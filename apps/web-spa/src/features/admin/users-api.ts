import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiClient, unwrapListResponse } from '../../lib/api';
import { buildSearchParams, cleanOptional } from '../../lib/feature-utils';
import type { ListEnvelope, PageMeta } from '../../types';
import {
  adminKeys,
  type AdminUser,
  type ProvisionUserValues,
  type UserFormValues,
  type UserRoleAssignment,
} from './admin-types';

export function useUsersQuery(orgId: string | undefined, status: string, page: number, size = 25) {
  return useQuery<{ items: AdminUser[]; page: PageMeta }>({
    queryKey: adminKeys.users(orgId, status, page),
    queryFn: async () => {
      const payload = await apiClient<ListEnvelope<AdminUser> | AdminUser[]>('/users', {
        query: buildSearchParams({
          page,
          size,
          status: status && status !== 'ALL' ? status : undefined,
        }),
      });
      return unwrapListResponse<AdminUser>(payload);
    },
    enabled: Boolean(orgId),
  });
}

export function useUserRolesQuery(orgId: string | undefined, userId: string | null) {
  return useQuery<UserRoleAssignment[]>({
    queryKey: adminKeys.userRoles(orgId, userId),
    queryFn: async () => {
      const payload = await apiClient<ListEnvelope<UserRoleAssignment> | UserRoleAssignment[]>(
        `/users/${userId}/roles`,
      );
      return unwrapListResponse<UserRoleAssignment>(payload).items;
    },
    enabled: Boolean(orgId && userId),
  });
}

export function useProvisionUserMutation() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (values: ProvisionUserValues) =>
      apiClient<AdminUser>('/users/provision', {
        method: 'POST',
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify({
          username: values.username.trim(),
          email: values.email.trim(),
          fullName: values.fullName.trim(),
          defaultOrganizationId: cleanOptional(values.defaultOrganizationId),
          assignments: values.assignments.map((a) => ({
            organizationRefId: cleanOptional(a.organizationRefId),
            roleId: a.roleId,
            roleCode: a.roleCode,
          })),
        }),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: adminKeys.userAll });
    },
  });
}

export function useCreateUserMutation() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (values: UserFormValues) =>
      apiClient<AdminUser>('/users', {
        method: 'POST',
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify({
          username: values.username.trim(),
          email: values.email.trim(),
          fullName: values.fullName.trim(),
          defaultOrganizationId: cleanOptional(values.defaultOrganizationId),
        }),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: adminKeys.userAll });
    },
  });
}

export function useUpdateUserMutation() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      id,
      rowVersion,
      values,
    }: {
      id: string;
      rowVersion: number;
      values: UserFormValues;
    }) =>
      apiClient<AdminUser>(`/users/${id}`, {
        method: 'PUT',
        ifMatch: String(rowVersion),
        body: JSON.stringify({
          email: values.email.trim(),
          fullName: values.fullName.trim(),
          defaultOrganizationId: cleanOptional(values.defaultOrganizationId),
        }),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: adminKeys.userAll });
    },
  });
}

export function useDisableUserMutation() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, rowVersion }: { id: string; rowVersion: number }) =>
      apiClient<AdminUser>(`/users/${id}/disable`, {
        method: 'POST',
        ifMatch: String(rowVersion),
        idempotencyKey: crypto.randomUUID(),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: adminKeys.userAll });
    },
  });
}

export function useDeleteUserMutation() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, rowVersion }: { id: string; rowVersion: number }) =>
      apiClient<void>(`/users/${id}`, {
        method: 'DELETE',
        ifMatch: String(rowVersion),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: adminKeys.userAll });
    },
  });
}

export function useAssignUserRoleMutation(userId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      roleId,
      roleCode,
      organizationRefId,
    }: {
      roleId: string;
      roleCode?: string;
      organizationRefId?: string;
    }) =>
      apiClient<UserRoleAssignment>(`/users/${userId}/roles`, {
        method: 'POST',
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify({
          roleId,
          roleCode,
          organizationRefId: cleanOptional(organizationRefId),
        }),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: adminKeys.userAll });
    },
  });
}

export function useRevokeUserRoleMutation(userId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ roleId }: { roleId: string }) =>
      apiClient<void>(`/users/${userId}/roles/${roleId}`, {
        method: 'DELETE',
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: adminKeys.userAll });
    },
  });
}
