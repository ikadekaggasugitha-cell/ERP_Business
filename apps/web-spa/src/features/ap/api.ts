import { apiClient, unwrapListResponse } from '@/lib/api';
import { buildSearchParams, cleanOptional } from '@/lib/feature-utils';
import {
  fetchAccountsLookup,
  fetchCurrenciesLookup,
  fetchPartiesLookup,
} from '@/lib/lookups';
import type { ListEnvelope, PagedResult } from '@/types';
import type {
  CreateVendorInvoiceInput,
  UpdateVendorInvoiceInput,
  VendorInvoiceDto,
} from './types';

export { fetchCurrenciesLookup, fetchPartiesLookup };
export const fetchCoaAccountsLookup = fetchAccountsLookup;

export const apQueryKeys = {
  all: ['ap-invoices'] as const,
  list: (params: { page: number; size: number; status?: string }) =>
    ['ap-invoices', 'list', params] as const,
  detail: (id: string) => ['ap-invoices', 'detail', id] as const,
  vendors: ['parties', 'lookup', 'all'] as const,
  accounts: ['coa-accounts', 'lookup', 'all'] as const,
  currencies: ['currencies', 'lookup', 'active'] as const,
};

export async function fetchVendorInvoices(params: {
  page: number;
  size: number;
  status?: string;
}): Promise<PagedResult<VendorInvoiceDto>> {
  const query = buildSearchParams({
    page: params.page,
    size: params.size,
    status: params.status && params.status !== 'ALL' ? params.status : undefined,
  });
  const raw = await apiClient<ListEnvelope<VendorInvoiceDto> | VendorInvoiceDto[]>(
    '/vendor-invoices',
    { query },
  );
  return unwrapListResponse<VendorInvoiceDto>(raw);
}

export async function fetchVendorInvoiceDetail(id: string): Promise<VendorInvoiceDto> {
  return apiClient<VendorInvoiceDto>(`/vendor-invoices/${id}`);
}

export async function createVendorInvoice(
  input: CreateVendorInvoiceInput,
): Promise<VendorInvoiceDto> {
  return apiClient<VendorInvoiceDto>('/vendor-invoices', {
    method: 'POST',
    idempotencyKey: crypto.randomUUID(),
    body: JSON.stringify({
      ...input,
      goodsReceiptRef: cleanOptional(input.goodsReceiptRef),
    }),
  });
}

export async function updateVendorInvoice(
  id: string,
  rowVersion: number,
  input: UpdateVendorInvoiceInput,
): Promise<VendorInvoiceDto> {
  return apiClient<VendorInvoiceDto>(`/vendor-invoices/${id}`, {
    method: 'PUT',
    ifMatch: String(rowVersion),
    body: JSON.stringify({
      ...input,
      goodsReceiptRef: cleanOptional(input.goodsReceiptRef),
    }),
  });
}

export async function deleteVendorInvoice(id: string, rowVersion: number): Promise<void> {
  await apiClient<unknown>(`/vendor-invoices/${id}`, {
    method: 'DELETE',
    ifMatch: String(rowVersion),
  });
}

export async function recordVendorInvoice(
  id: string,
  rowVersion: number,
): Promise<VendorInvoiceDto> {
  return apiClient<VendorInvoiceDto>(`/vendor-invoices/${id}/record`, {
    method: 'POST',
    ifMatch: String(rowVersion),
    idempotencyKey: crypto.randomUUID(),
  });
}
