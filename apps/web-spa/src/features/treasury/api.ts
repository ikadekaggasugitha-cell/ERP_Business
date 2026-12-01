import { apiClient, unwrapListResponse } from '../../lib/api';
import { buildSearchParams, cleanOptional } from '@/lib/feature-utils';
import type { ListEnvelope, PageMeta } from '../../types';
import type {
  BankAccountDto,
  BankStatementLineDto,
  BatchStatementImportResultDto,
  CreateBankAccountInput,
  CreateBatchStatementLinesInput,
  CreatePaymentInput,
  CreateSingleStatementLineInput,
  PaymentDto,
  ReconcileResultDto,
  TreasuryAccountLookupDto,
  TreasuryCurrencyLookupDto,
  TreasuryPartyLookupDto,
  UpdatePaymentInput,
} from './types';

export interface PagedResult<T> {
  items: T[];
  page: PageMeta;
}

export const treasuryQueryKeys = {
  bankAccountsAll: ['bank-accounts'] as const,
  bankAccountsList: (params: { page: number; size: number; currencyCode?: string }) =>
    ['bank-accounts', 'list', params] as const,
  bankAccountDetail: (id: string) => ['bank-accounts', 'detail', id] as const,
  paymentsAll: ['payments'] as const,
  paymentsList: (params: {
    page: number;
    size: number;
    status?: string;
    bankAccountId?: string;
  }) => ['payments', 'list', params] as const,
  paymentDetail: (id: string) => ['payments', 'detail', id] as const,
  statementLinesAll: ['bank-statement-lines'] as const,
  statementLinesList: (params: {
    page: number;
    size: number;
    bankAccountId?: string;
    isReconciled?: string;
  }) => ['bank-statement-lines', 'list', params] as const,
  parties: ['parties', 'lookup', 'all'] as const,
  accounts: ['coa-accounts', 'lookup', 'all'] as const,
  currencies: ['currencies', 'lookup', 'active'] as const,
};

export async function fetchBankAccounts(params: {
  page: number;
  size: number;
  currencyCode?: string;
}): Promise<PagedResult<BankAccountDto>> {
  const query = buildSearchParams({
    page: params.page,
    size: params.size,
    currencyCode:
      params.currencyCode && params.currencyCode !== 'ALL' ? params.currencyCode : undefined,
  });
  const raw = await apiClient<ListEnvelope<BankAccountDto> | BankAccountDto[]>('/bank-accounts', {
    query,
  });
  return unwrapListResponse<BankAccountDto>(raw);
}

export async function createBankAccount(
  input: CreateBankAccountInput,
): Promise<BankAccountDto> {
  return apiClient<BankAccountDto>('/bank-accounts', {
    method: 'POST',
    idempotencyKey: crypto.randomUUID(),
    body: JSON.stringify(input),
  });
}

export async function reconcileBankAccount(id: string): Promise<ReconcileResultDto> {
  return apiClient<ReconcileResultDto>(`/bank-accounts/${id}/reconcile`, {
    method: 'POST',
    idempotencyKey: crypto.randomUUID(),
  });
}

export async function fetchPayments(params: {
  page: number;
  size: number;
  status?: string;
  bankAccountId?: string;
}): Promise<PagedResult<PaymentDto>> {
  const query = buildSearchParams({
    page: params.page,
    size: params.size,
    status: params.status && params.status !== 'ALL' ? params.status : undefined,
    bankAccountId:
      params.bankAccountId && params.bankAccountId !== 'ALL' ? params.bankAccountId : undefined,
  });
  const raw = await apiClient<ListEnvelope<PaymentDto> | PaymentDto[]>('/payments', { query });
  return unwrapListResponse<PaymentDto>(raw);
}

export async function fetchPaymentDetail(id: string): Promise<PaymentDto> {
  return apiClient<PaymentDto>(`/payments/${id}`);
}

export async function createPayment(input: CreatePaymentInput): Promise<PaymentDto> {
  return apiClient<PaymentDto>('/payments', {
    method: 'POST',
    idempotencyKey: crypto.randomUUID(),
    body: JSON.stringify({
      ...input,
      partyId: input.partyId || null,
      externalRef: input.externalRef || null,
      allocations: input.allocations ?? [],
    }),
  });
}

export async function updatePayment(
  id: string,
  rowVersion: number,
  input: UpdatePaymentInput,
): Promise<PaymentDto> {
  return apiClient<PaymentDto>(`/payments/${id}`, {
    method: 'PUT',
    ifMatch: String(rowVersion),
    body: JSON.stringify({
      ...input,
      partyId: input.partyId || null,
      externalRef: input.externalRef || null,
      allocations: input.allocations ?? [],
    }),
  });
}

export async function deletePayment(id: string, rowVersion: number): Promise<void> {
  await apiClient<unknown>(`/payments/${id}`, {
    method: 'DELETE',
    ifMatch: String(rowVersion),
  });
}

export async function settlePayment(id: string, rowVersion: number): Promise<PaymentDto> {
  return apiClient<PaymentDto>(`/payments/${id}/settle`, {
    method: 'POST',
    ifMatch: String(rowVersion),
    idempotencyKey: crypto.randomUUID(),
  });
}

export async function fetchBankStatementLines(params: {
  page: number;
  size: number;
  bankAccountId?: string;
  isReconciled?: string;
}): Promise<PagedResult<BankStatementLineDto>> {
  const query = buildSearchParams({
    page: params.page,
    size: params.size,
    bankAccountId:
      params.bankAccountId && params.bankAccountId !== 'ALL' ? params.bankAccountId : undefined,
    isReconciled:
      params.isReconciled && params.isReconciled !== 'ALL' ? params.isReconciled : undefined,
  });
  const raw = await apiClient<ListEnvelope<BankStatementLineDto> | BankStatementLineDto[]>(
    '/bank-statement-lines',
    { query },
  );
  return unwrapListResponse<BankStatementLineDto>(raw);
}

export async function createSingleStatementLine(
  input: CreateSingleStatementLineInput,
): Promise<BankStatementLineDto> {
  return apiClient<BankStatementLineDto>('/bank-statement-lines', {
    method: 'POST',
    idempotencyKey: crypto.randomUUID(),
    body: JSON.stringify({
      bankAccountId: input.bankAccountId,
      statementDate: input.statementDate,
      description: input.description,
      amount: input.amount,
      externalRef: cleanOptional(input.externalRef),
    }),
  });
}

export async function createBatchStatementLines(
  input: CreateBatchStatementLinesInput,
): Promise<BatchStatementImportResultDto> {
  return apiClient<BatchStatementImportResultDto>('/bank-statement-lines', {
    method: 'POST',
    idempotencyKey: crypto.randomUUID(),
    body: JSON.stringify({
      bankAccountId: input.bankAccountId,
      lines: input.lines.map((line) => ({
        statementDate: line.statementDate,
        description: line.description.trim(),
        amount: line.amount.trim(),
        externalRef: cleanOptional(line.externalRef),
      })),
    }),
  });
}

export async function fetchTreasuryPartiesLookup(): Promise<TreasuryPartyLookupDto[]> {
  const query = buildSearchParams({ page: 1, size: 100 });
  const raw = await apiClient<ListEnvelope<TreasuryPartyLookupDto> | TreasuryPartyLookupDto[]>(
    '/parties',
    { query },
  );
  return unwrapListResponse<TreasuryPartyLookupDto>(raw).items;
}

export async function fetchTreasuryAccountsLookup(): Promise<TreasuryAccountLookupDto[]> {
  const query = buildSearchParams({ page: 1, size: 100 });
  const raw = await apiClient<
    ListEnvelope<TreasuryAccountLookupDto> | TreasuryAccountLookupDto[]
  >('/accounts', { query });
  return unwrapListResponse<TreasuryAccountLookupDto>(raw).items;
}

export async function fetchTreasuryCurrenciesLookup(): Promise<TreasuryCurrencyLookupDto[]> {
  const query = buildSearchParams({ page: 1, size: 100, isActive: true });
  const raw = await apiClient<
    ListEnvelope<TreasuryCurrencyLookupDto> | TreasuryCurrencyLookupDto[]
  >('/currencies', { query });
  return unwrapListResponse<TreasuryCurrencyLookupDto>(raw).items;
}
