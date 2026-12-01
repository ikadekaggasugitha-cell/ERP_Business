import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiClient, unwrapListResponse } from '../../lib/api';
import { buildSearchParams, cleanOptional, todayIso } from '../../lib/feature-utils';
import type { ListEnvelope, PageMeta } from '../../types';
import {
  adminKeys,
  type CreateOrgTypeValues,
  type OrgFormValues,
  type OrgRecord,
  type OrgType,
} from './admin-types';

export function useOrganizationTypesQuery(orgId: string | undefined) {
  return useQuery<{ items: OrgType[]; page: PageMeta }>({
    queryKey: adminKeys.orgTypes(orgId),
    queryFn: async () => {
      const payload = await apiClient<ListEnvelope<OrgType> | OrgType[]>('/organization-types', {
        query: buildSearchParams({ page: 1, size: 100 }),
      });
      return unwrapListResponse<OrgType>(payload);
    },
    enabled: Boolean(orgId),
  });
}

export function useOrganizationsQuery(
  orgId: string | undefined,
  resource: 'organizations' | 'org-units',
  status: string,
  page: number,
  size = 100,
) {
  return useQuery<{ items: OrgRecord[]; page: PageMeta }>({
    queryKey: adminKeys.orgs(orgId, resource, status, page),
    queryFn: async () => {
      const payload = await apiClient<ListEnvelope<OrgRecord> | OrgRecord[]>(`/${resource}`, {
        query: buildSearchParams({
          page,
          size,
          status: status && status !== 'ALL' ? status : undefined,
        }),
      });
      return unwrapListResponse<OrgRecord>(payload);
    },
    enabled: Boolean(orgId),
  });
}

export function useOrgHierarchyQuery(
  orgId: string | undefined,
  resource: 'organizations' | 'org-units',
  rootId: string | null,
) {
  return useQuery<{ items: OrgRecord[]; page: PageMeta }>({
    queryKey: adminKeys.orgHierarchy(orgId, resource, rootId),
    queryFn: async () => {
      const payload = await apiClient<ListEnvelope<OrgRecord> | OrgRecord[]>(
        `/${resource}/${rootId}/hierarchy`,
      );
      return unwrapListResponse<OrgRecord>(payload);
    },
    enabled: Boolean(orgId && rootId),
  });
}

export function useCreateOrgTypeMutation() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (values: CreateOrgTypeValues) =>
      apiClient<OrgType>('/organization-types', {
        method: 'POST',
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify({
          code: values.code.trim(),
          name: values.name.trim(),
          levelHint: values.levelHint,
        }),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: adminKeys.orgAll });
    },
  });
}

export function useCreateOrgMutation(resource: 'organizations' | 'org-units') {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (values: OrgFormValues) => {
      const attributes: Record<string, string> = {};
      if (values.address?.trim()) attributes.address = values.address.trim();
      if (values.city?.trim()) attributes.city = values.city.trim();
      if (values.province?.trim()) attributes.province = values.province.trim();
      if (values.picName?.trim()) attributes.picName = values.picName.trim();
      if (values.picPhone?.trim()) attributes.picPhone = values.picPhone.trim();

      return apiClient<OrgRecord>(`/${resource}`, {
        method: 'POST',
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify({
          code: values.code.trim(),
          name: values.name.trim(),
          organizationTypeId: values.organizationTypeId.trim(),
          parentId: cleanOptional(values.parentId),
          effectiveFrom: cleanOptional(values.effectiveFrom),
          effectiveTo: cleanOptional(values.effectiveTo),
          attributes: Object.keys(attributes).length > 0 ? attributes : undefined,
          autoProvisionWarehouse: Boolean(values.autoProvisionWarehouse),
          autoProvisionCostCenter: Boolean(values.autoProvisionCostCenter),
        }),
      });
    },
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: adminKeys.orgAll });
    },
  });
}

export function useUpdateOrgMutation(resource: 'organizations' | 'org-units') {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      id,
      rowVersion,
      values,
    }: {
      id: string;
      rowVersion: number;
      values: OrgFormValues;
    }) =>
      apiClient<OrgRecord>(`/${resource}/${id}`, {
        method: 'PUT',
        ifMatch: String(rowVersion),
        body: JSON.stringify({
          name: values.name.trim(),
          organizationTypeId: values.organizationTypeId.trim(),
          effectiveFrom: cleanOptional(values.effectiveFrom) ?? todayIso(),
          effectiveTo: cleanOptional(values.effectiveTo),
        }),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: adminKeys.orgAll });
    },
  });
}

export function useActivateOrgMutation(resource: 'organizations' | 'org-units') {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, rowVersion }: { id: string; rowVersion: number }) =>
      apiClient<OrgRecord>(`/${resource}/${id}/activate`, {
        method: 'POST',
        ifMatch: String(rowVersion),
        idempotencyKey: crypto.randomUUID(),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: adminKeys.orgAll });
    },
  });
}

export function useDeleteOrgMutation(resource: 'organizations' | 'org-units') {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, rowVersion }: { id: string; rowVersion: number }) =>
      apiClient<void>(`/${resource}/${id}`, {
        method: 'DELETE',
        ifMatch: String(rowVersion),
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: adminKeys.orgAll });
    },
  });
}
