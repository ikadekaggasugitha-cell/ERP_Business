import { useEffect, useMemo, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { EmptyState } from '../../components/ui/EmptyState';
import { Select, type SelectOption } from '../../components/ui/Select';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { apiClient, unwrapListResponse } from '../../lib/api';
import { addDecimals, Decimal, formatCurrency } from '@/lib/decimal';
import { exportToCsv } from '../../lib/export';
import { buildSearchParams } from '@/lib/feature-utils';
import type { AppLocale, ListEnvelope } from '../../types';
import type {
  AccountLookupDto,
  FiscalPeriodLookupDto,
  LedgerLookupDto,
  TrialBalanceRowDto,
} from './journals-types';

interface EnrichedTrialBalanceRow extends TrialBalanceRowDto {
  accountCode: string;
  accountName: string;
  accountType: string;
}

export interface TrialBalanceTabProps {
  orgId: string;
  baseCurrency: string;
  locale: AppLocale;
  isId: boolean;
  active: boolean;
  ledgers: LedgerLookupDto[];
  periods: FiscalPeriodLookupDto[];
  accountsById: Map<string, AccountLookupDto>;
}

export function TrialBalanceTab({
  orgId,
  baseCurrency,
  locale,
  isId,
  active,
  ledgers,
  periods,
  accountsById,
}: TrialBalanceTabProps) {
  const [selectedTbLedgerId, setSelectedTbLedgerId] = useState('');
  const [selectedTbPeriodId, setSelectedTbPeriodId] = useState('');

  useEffect(() => {
    if (!selectedTbLedgerId && ledgers.length > 0) {
      setSelectedTbLedgerId(ledgers[0].id);
    }
  }, [selectedTbLedgerId, ledgers]);

  useEffect(() => {
    if (!selectedTbPeriodId && periods.length > 0) {
      const preferred =
        periods.find((p) => p.status.trim().toUpperCase() === 'OPEN') ?? periods[0];
      setSelectedTbPeriodId(preferred.id);
    }
  }, [selectedTbPeriodId, periods]);

  const trialBalanceQuery = useQuery({
    queryKey: ['gl-balances', 'trial-balance', orgId, selectedTbLedgerId, selectedTbPeriodId],
    enabled: active && Boolean(selectedTbLedgerId && selectedTbPeriodId),
    queryFn: async () => {
      const res = await apiClient<ListEnvelope<TrialBalanceRowDto> | TrialBalanceRowDto[]>(
        '/trial-balance',
        {
          query: buildSearchParams({
            ledgerId: selectedTbLedgerId,
            fiscalPeriodId: selectedTbPeriodId,
            page: 1,
            size: 100,
          }),
        }
      );
      return unwrapListResponse(res);
    },
  });

  const enrichedTrialBalanceRows: EnrichedTrialBalanceRow[] = useMemo(() => {
    const rows = trialBalanceQuery.data?.items ?? [];
    return rows.map((row) => {
      const acc = accountsById.get(row.accountId);
      return {
        ...row,
        accountCode: acc?.code ?? row.accountId.slice(0, 8),
        accountName: acc?.name ?? (isId ? 'Akun Tidak Ditemukan' : 'Unknown Account'),
        accountType: acc?.accountType ?? '—',
      };
    });
  }, [trialBalanceQuery.data?.items, accountsById, isId]);

  const trialBalanceTotals = useMemo(() => {
    let periodDebit = '0.00';
    let periodCredit = '0.00';
    let closingBalance = '0.00';

    for (const row of enrichedTrialBalanceRows) {
      periodDebit = addDecimals(periodDebit, row.periodDebit || '0', 2);
      periodCredit = addDecimals(periodCredit, row.periodCredit || '0', 2);
      closingBalance = addDecimals(closingBalance, row.closingBalance || '0', 2);
    }

    const isBalanced = new Decimal(periodDebit, 2).equals(new Decimal(periodCredit, 2));
    return { periodDebit, periodCredit, closingBalance, isBalanced };
  }, [enrichedTrialBalanceRows]);

  const ledgerOptions: SelectOption[] = useMemo(
    () =>
      ledgers.map((l) => ({
        value: l.id,
        label: `${l.code} (${l.currencyCode})`,
      })),
    [ledgers]
  );

  const periodOptions: SelectOption[] = useMemo(
    () =>
      periods.map((p) => ({
        value: p.id,
        label: `${isId ? 'Periode' : 'Period'} #${p.periodNo} (${p.startDate} → ${p.endDate})`,
      })),
    [periods, isId]
  );

  const trialBalanceColumns: ColumnDef<EnrichedTrialBalanceRow>[] = useMemo(
    () => [
      {
        header: isId ? 'Kode Akun' : 'Account Code',
        width: '130px',
        cell: (row) => (
          <span className="font-mono font-semibold text-slate-900 dark:text-slate-100">
            {row.accountCode}
          </span>
        ),
      },
      {
        header: isId ? 'Nama Akun' : 'Account Name',
        width: '240px',
        cell: (row) => (
          <div>
            <span className="font-medium text-slate-800 dark:text-slate-200">
              {row.accountName}
            </span>
            <p className="text-[11px] text-slate-500 dark:text-slate-400">{row.accountType}</p>
          </div>
        ),
      },
      {
        header: isId ? 'Saldo Awal' : 'Opening Balance',
        align: 'right',
        width: '160px',
        cell: (row) => (
          <span className="font-money text-slate-700 dark:text-slate-300">
            {formatCurrency(row.openingBalance, baseCurrency, locale)}
          </span>
        ),
      },
      {
        header: isId ? 'Mutasi Debit' : 'Period Debit',
        align: 'right',
        width: '160px',
        cell: (row) => (
          <span className="font-money font-medium text-slate-900 dark:text-slate-100">
            {formatCurrency(row.periodDebit, baseCurrency, locale)}
          </span>
        ),
      },
      {
        header: isId ? 'Mutasi Kredit' : 'Period Credit',
        align: 'right',
        width: '160px',
        cell: (row) => (
          <span className="font-money font-medium text-slate-900 dark:text-slate-100">
            {formatCurrency(row.periodCredit, baseCurrency, locale)}
          </span>
        ),
      },
      {
        header: isId ? 'Saldo Akhir' : 'Closing Balance',
        align: 'right',
        width: '160px',
        cell: (row) => (
          <span className="font-money font-bold text-slate-900 dark:text-slate-100">
            {formatCurrency(row.closingBalance, baseCurrency, locale)}
          </span>
        ),
      },
    ],
    [isId, baseCurrency, locale]
  );

  const handleExportTrialBalanceCsv = () => {
    exportToCsv(
      enrichedTrialBalanceRows,
      [
        { header: 'Account Code', accessor: (r) => r.accountCode },
        { header: 'Account Name', accessor: (r) => r.accountName },
        { header: 'Account Type', accessor: (r) => r.accountType },
        { header: 'Opening Balance', accessor: (r) => r.openingBalance },
        { header: 'Period Debit', accessor: (r) => r.periodDebit },
        { header: 'Period Credit', accessor: (r) => r.periodCredit },
        { header: 'Closing Balance', accessor: (r) => r.closingBalance },
      ],
      'trial-balance.csv'
    );
  };

  return (
    <>
      <div className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-slate-200 bg-white p-4 shadow-2xs dark:border-slate-800 dark:bg-slate-900">
        <div className="flex flex-wrap items-center gap-3">
          <div className="w-56">
            <Select
              aria-label={isId ? 'Pilih Buku Besar' : 'Select Ledger'}
              value={selectedTbLedgerId}
              onValueChange={setSelectedTbLedgerId}
              options={ledgerOptions}
              placeholder={isId ? 'Pilih Ledger...' : 'Select Ledger...'}
            />
          </div>
          <div className="w-64">
            <Select
              aria-label={isId ? 'Pilih Periode Fiskal' : 'Select Fiscal Period'}
              value={selectedTbPeriodId}
              onValueChange={setSelectedTbPeriodId}
              options={periodOptions}
              placeholder={isId ? 'Pilih Periode...' : 'Select Period...'}
            />
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-3 text-xs">
          <span>
            {isId ? 'Mutasi Debit:' : 'Period Debit:'}{' '}
            <strong className="font-money text-slate-900 dark:text-slate-100">
              {formatCurrency(trialBalanceTotals.periodDebit, baseCurrency, locale)}
            </strong>
          </span>
          <span>
            {isId ? 'Mutasi Kredit:' : 'Period Credit:'}{' '}
            <strong className="font-money text-slate-900 dark:text-slate-100">
              {formatCurrency(trialBalanceTotals.periodCredit, baseCurrency, locale)}
            </strong>
          </span>
          <StatusBadge
            status={trialBalanceTotals.isBalanced ? 'POSTED' : 'REJECTED'}
            label={
              trialBalanceTotals.isBalanced
                ? isId
                  ? 'Seimbang'
                  : 'Balanced'
                : isId
                  ? 'Selisih'
                  : 'Out of Balance'
            }
          />
        </div>
      </div>

      {!selectedTbLedgerId || !selectedTbPeriodId ? (
        <EmptyState
          title={isId ? 'Pilih Ledger & Periode Fiskal' : 'Select Ledger & Fiscal Period'}
          description={
            isId
              ? 'Neraca saldo membutuhkan Ledger dan Periode Fiskal dari CoA Service.'
              : 'Trial balance requires both an active Ledger and Fiscal Period from CoA Service.'
          }
        />
      ) : (
        <VirtualizedTable
          data={enrichedTrialBalanceRows}
          columns={trialBalanceColumns}
          getRowId={(row) => row.id}
          isLoading={trialBalanceQuery.isLoading}
          error={trialBalanceQuery.error}
          onRetry={() => void trialBalanceQuery.refetch()}
          emptyTitle={isId ? 'Belum Ada Saldo Akun' : 'No Account Balances Yet'}
          emptyDescription={
            isId
              ? 'Belum ada jurnal yang diposting pada ledger dan periode fiskal terpilih.'
              : 'No posted journal activity exists for the selected ledger and fiscal period.'
          }
          toolbar={{
            onExportCsv: handleExportTrialBalanceCsv,
          }}
        />
      )}
    </>
  );
}
