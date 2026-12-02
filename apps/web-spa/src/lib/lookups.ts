import { apiClient, unwrapListResponse } from './api';
import { buildSearchParams } from './feature-utils';
import type { ListEnvelope } from '../types';

export interface PartyLookupDto {
  id: string;
  organizationId: string;
  code: string;
  name: string;
  partyType: string;
  taxId?: string | null;
  isShared: boolean;
  rowVersion: number;
}

export interface AccountLookupDto {
  id: string;
  chartOfAccountsId?: string;
  code: string;
  name: string;
  accountType: string;
  accountClass?: string;
  isControl?: boolean;
  isMonetary?: boolean;
  allowPosting?: boolean;
  rowVersion?: number;
}

export interface CurrencyLookupDto {
  id: string;
  code: string;
  name: string;
  precision?: number;
  isActive: boolean;
}

export async function fetchPartiesLookup(): Promise<PartyLookupDto[]> {
  const query = buildSearchParams({ page: 1, size: 100 });
  const raw = await apiClient<ListEnvelope<PartyLookupDto> | PartyLookupDto[]>('/parties', {
    query,
  });
  return unwrapListResponse<PartyLookupDto>(raw).items;
}

export async function fetchAccountsLookup(): Promise<AccountLookupDto[]> {
  const query = buildSearchParams({ page: 1, size: 100 });
  const raw = await apiClient<ListEnvelope<AccountLookupDto> | AccountLookupDto[]>('/accounts', {
    query,
  });
  return unwrapListResponse<AccountLookupDto>(raw).items;
}

export async function fetchCurrenciesLookup(): Promise<CurrencyLookupDto[]> {
  const query = buildSearchParams({ page: 1, size: 100, isActive: true });
  const raw = await apiClient<ListEnvelope<CurrencyLookupDto> | CurrencyLookupDto[]>(
    '/currencies',
    { query },
  );
  return unwrapListResponse<CurrencyLookupDto>(raw).items;
}
