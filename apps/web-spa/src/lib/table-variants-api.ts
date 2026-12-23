import { apiClient, unwrapListResponse } from './api';
import type { ListEnvelope } from '../types';

export interface TableVariantSort {
  key: string;
  direction: 'asc' | 'desc';
}

export interface TableVariant {
  id: string;
  tableKey: string;
  name: string;
  filters: Record<string, unknown>;
  columns: string[];
  sort: TableVariantSort[];
  isDefault: boolean;
  rowVersion: number;
}

export interface TableVariantInput {
  tableKey: string;
  name: string;
  filters: Record<string, unknown>;
  columns: string[];
  sort: TableVariantSort[];
  isDefault: boolean;
}

export async function listTableVariants(
  tableKey: string,
  signal?: AbortSignal
): Promise<TableVariant[]> {
  const res = await apiClient<ListEnvelope<TableVariant> | TableVariant[]>(
    `/table-variants?tableKey=${encodeURIComponent(tableKey)}`,
    { signal }
  );
  return unwrapListResponse(res).items;
}

export function createTableVariant(input: TableVariantInput): Promise<TableVariant> {
  return apiClient<TableVariant>('/table-variants', {
    method: 'POST',
    idempotencyKey: crypto.randomUUID(),
    body: JSON.stringify(input),
  });
}

export function updateTableVariant(
  id: string,
  rowVersion: number,
  input: TableVariantInput
): Promise<TableVariant> {
  return apiClient<TableVariant>(`/table-variants/${id}`, {
    method: 'PUT',
    ifMatch: String(rowVersion),
    body: JSON.stringify(input),
  });
}

export function deleteTableVariant(id: string, rowVersion: number): Promise<unknown> {
  return apiClient<unknown>(`/table-variants/${id}`, {
    method: 'DELETE',
    ifMatch: String(rowVersion),
  });
}
