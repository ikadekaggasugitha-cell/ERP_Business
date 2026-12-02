import { apiClient, unwrapListResponse } from '@/lib/api';
import { buildSearchParams, cleanOptional } from '@/lib/feature-utils';
import {
  fetchAccountsLookup,
  fetchCurrenciesLookup,
  fetchPartiesLookup,
} from '@/lib/lookups';
import type { ListEnvelope, PagedResult } from '@/types';
import type {
  CreateCustomerInvoiceInput,
  CustomerInvoiceDto,
} from './types';

export const fetchArPartiesLookup = fetchPartiesLookup;
export const fetchArAccountsLookup = fetchAccountsLookup;
export const fetchArCurrenciesLookup = fetchCurrenciesLookup;

export const arQueryKeys = {
  all: ['ar-invoices'] as const,
  list: (params: { page: number; size: number; status?: string }) =>
    ['ar-invoices', 'list', params] as const,
  detail: (id: string) => ['ar-invoices', 'detail', id] as const,
  customers: ['parties', 'lookup', 'all'] as const,
  accounts: ['coa-accounts', 'lookup', 'all'] as const,
  currencies: ['currencies', 'lookup', 'active'] as const,
};

export async function fetchCustomerInvoices(params: {
  page: number;
  size: number;
  status?: string;
}): Promise<PagedResult<CustomerInvoiceDto>> {
  const query = buildSearchParams({
    page: params.page,
    size: params.size,
    status: params.status && params.status !== 'ALL' ? params.status : undefined,
  });
  const raw = await apiClient<ListEnvelope<CustomerInvoiceDto> | CustomerInvoiceDto[]>(
    '/customer-invoices',
    { query },
  );
  return unwrapListResponse<CustomerInvoiceDto>(raw);
}

export async function fetchCustomerInvoiceDetail(id: string): Promise<CustomerInvoiceDto> {
  return apiClient<CustomerInvoiceDto>(`/customer-invoices/${id}`);
}

export async function createCustomerInvoice(
  input: CreateCustomerInvoiceInput,
): Promise<CustomerInvoiceDto> {
  return apiClient<CustomerInvoiceDto>('/customer-invoices', {
    method: 'POST',
    idempotencyKey: crypto.randomUUID(),
    body: JSON.stringify({
      ...input,
      taxAmount: cleanOptional(input.taxAmount),
      salesOrderRef: cleanOptional(input.salesOrderRef),
    }),
  });
}

export async function markCustomerInvoicePaid(
  id: string,
  rowVersion: number,
): Promise<CustomerInvoiceDto> {
  return apiClient<CustomerInvoiceDto>(`/customer-invoices/${id}/pay`, {
    method: 'POST',
    ifMatch: String(rowVersion),
    idempotencyKey: crypto.randomUUID(),
  });
}

export async function deleteCustomerInvoice(id: string, rowVersion: number): Promise<void> {
  await apiClient<unknown>(`/customer-invoices/${id}`, {
    method: 'DELETE',
    ifMatch: String(rowVersion),
  });
}
