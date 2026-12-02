import { useMemo } from 'react';
import { useQuery } from '@tanstack/react-query';
import type { ComboboxOption } from '../../components/ui/Combobox';
import type { SelectOption } from '../../components/ui/Select';
import { apiClient, unwrapListResponse } from '../../lib/api';
import { buildSearchParams } from '@/lib/feature-utils';
import type { ListEnvelope } from '../../types';
import type {
  AccountLookupDto,
  CurrencyLookupDto,
  FiscalPeriodLookupDto,
  JournalEntryDto,
  LedgerLookupDto,
} from './journals-types';

export function useJournalFormLookups(
  open: boolean,
  isId: boolean,
  editingEntry: JournalEntryDto | null,
) {
  const ledgersQuery = useQuery({
    queryKey: ['ledgers', 'lookup'],
    enabled: open,
    queryFn: async () => {
      const res = await apiClient<ListEnvelope<LedgerLookupDto> | LedgerLookupDto[]>('/ledgers', {
        query: { page: 1, size: 100 },
      });
      return unwrapListResponse(res).items;
    },
  });

  const periodsQuery = useQuery({
    queryKey: ['fiscal-periods', 'lookup'],
    enabled: open,
    queryFn: async () => {
      const res = await apiClient<ListEnvelope<FiscalPeriodLookupDto> | FiscalPeriodLookupDto[]>(
        '/fiscal-periods',
        { query: { page: 1, size: 100 } },
      );
      return unwrapListResponse(res).items;
    },
  });

  const currenciesQuery = useQuery({
    queryKey: ['currencies', 'lookup'],
    enabled: open,
    queryFn: async () => {
      const res = await apiClient<ListEnvelope<CurrencyLookupDto> | CurrencyLookupDto[]>(
        '/currencies',
        { query: buildSearchParams({ isActive: true, page: 1, size: 100 }) },
      );
      return unwrapListResponse(res).items;
    },
  });

  const accountsQuery = useQuery({
    queryKey: ['coa-accounts', 'postable'],
    enabled: open,
    queryFn: async () => {
      const res = await apiClient<ListEnvelope<AccountLookupDto> | AccountLookupDto[]>(
        '/accounts',
        { query: { page: 1, size: 100 } },
      );
      return unwrapListResponse(res).items;
    },
  });

  const ledgers = useMemo(() => ledgersQuery.data ?? [], [ledgersQuery.data]);
  const periods = useMemo(() => periodsQuery.data ?? [], [periodsQuery.data]);
  const currencies = useMemo(() => currenciesQuery.data ?? [], [currenciesQuery.data]);
  const accounts = useMemo(() => accountsQuery.data ?? [], [accountsQuery.data]);

  const postableAccounts = useMemo(
    () => accounts.filter((acc) => acc.allowPosting),
    [accounts],
  );

  const ledgerOptions: ComboboxOption[] = useMemo(
    () =>
      ledgers.map((l) => ({
        value: l.id,
        label: `${l.code} (${l.currencyCode})`,
        subtitle: l.ledgerType,
        keywords: [l.code, l.ledgerType, l.currencyCode],
      })),
    [ledgers],
  );

  const periodOptions: ComboboxOption[] = useMemo(
    () =>
      periods.map((p) => ({
        value: p.id,
        label: `${isId ? 'Periode' : 'Period'} #${p.periodNo} (${p.startDate} → ${p.endDate})`,
        subtitle: p.status,
        keywords: [String(p.periodNo), p.startDate, p.endDate, p.status],
      })),
    [periods, isId],
  );

  const currencyOptions: SelectOption[] = useMemo(() => {
    if (currencies.length === 0) {
      return [
        {
          value: editingEntry?.currencyCode || 'IDR',
          label: editingEntry?.currencyCode || 'IDR',
        },
      ];
    }
    return currencies.map((c) => ({
      value: c.code,
      label: `${c.code} — ${c.name}`,
    }));
  }, [currencies, editingEntry?.currencyCode]);

  const accountOptions: ComboboxOption[] = useMemo(
    () =>
      postableAccounts.map((acc) => ({
        value: acc.id,
        label: `${acc.code} — ${acc.name}`,
        subtitle: acc.accountType,
        keywords: [acc.code, acc.name, acc.accountType],
      })),
    [postableAccounts],
  );

  return {
    ledgers,
    periods,
    currencies,
    postableAccounts,
    ledgerOptions,
    periodOptions,
    currencyOptions,
    accountOptions,
    missingLookups:
      !ledgersQuery.isLoading &&
      !periodsQuery.isLoading &&
      (ledgers.length === 0 || periods.length === 0),
    noPostableAccounts: accountsQuery.isSuccess && postableAccounts.length === 0,
  };
}
