import { useMemo } from 'react';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { EmptyState } from '../../components/ui/EmptyState';
import { ErrorState } from '../../components/ui/ErrorState';
import { Select } from '../../components/ui/Select';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { formatCurrency } from '../../lib/decimal';
import {
  summarizeTrialBalanceReport,
  type EnrichedTrialBalanceItem,
  type ReportFiscalPeriodLookupDto,
  type ReportLedgerLookupDto,
} from './reports-types';

export interface TrialBalanceTabProps {
  canReadGl: boolean;
  ledgers: ReportLedgerLookupDto[];
  periods: ReportFiscalPeriodLookupDto[];
  selectedLedgerId: string;
  onSelectLedgerId: (value: string) => void;
  selectedPeriodId: string;
  onSelectPeriodId: (value: string) => void;
  rows: EnrichedTrialBalanceItem[];
  isLoading: boolean;
  error: unknown;
  onRetry: () => void;
  onExportCsv: () => void;
  baseCurrency: string;
  locale: 'id' | 'en';
  isId: boolean;
}

export function TrialBalanceTab({
  canReadGl,
  ledgers,
  periods,
  selectedLedgerId,
  onSelectLedgerId,
  selectedPeriodId,
  onSelectPeriodId,
  rows,
  isLoading,
  error,
  onRetry,
  onExportCsv,
  baseCurrency,
  locale,
  isId,
}: TrialBalanceTabProps) {
  const tbMetrics = useMemo(() => summarizeTrialBalanceReport(rows), [rows]);

  const tbColumns: ColumnDef<EnrichedTrialBalanceItem>[] = useMemo(
    () => [
      {
        header: isId ? 'Kode' : 'Code',
        width: '120px',
        cell: (r) => <span className="font-mono font-semibold">{r.accountCode}</span>,
      },
      {
        header: isId ? 'Nama Akun' : 'Account Name',
        width: '240px',
        cell: (r) => (
          <div>
            <span className="font-medium">{r.accountName}</span>
            <p className="text-[11px] text-slate-500">{r.accountType}</p>
          </div>
        ),
      },
      {
        header: isId ? 'Saldo Awal' : 'Opening',
        align: 'right',
        width: '150px',
        cell: (r) => (
          <span className="font-money">{formatCurrency(r.openingBalance, baseCurrency, locale)}</span>
        ),
      },
      {
        header: 'Debit',
        align: 'right',
        width: '150px',
        cell: (r) => (
          <span className="font-money">{formatCurrency(r.periodDebit, baseCurrency, locale)}</span>
        ),
      },
      {
        header: isId ? 'Kredit' : 'Credit',
        align: 'right',
        width: '150px',
        cell: (r) => (
          <span className="font-money">{formatCurrency(r.periodCredit, baseCurrency, locale)}</span>
        ),
      },
      {
        header: isId ? 'Saldo Akhir' : 'Closing',
        align: 'right',
        width: '160px',
        cell: (r) => (
          <span className="font-money font-bold">
            {formatCurrency(r.closingBalance, baseCurrency, locale)}
          </span>
        ),
      },
    ],
    [baseCurrency, isId, locale]
  );

  if (!canReadGl) {
    return (
      <ErrorState
        title={isId ? 'Izin Buku Besar Diperlukan' : 'GL Permission Required'}
        message={isId ? 'Dibutuhkan izin gl:read.' : 'Requires gl:read permission.'}
      />
    );
  }

  return (
    <>
      <div className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-slate-200 bg-white p-4 shadow-2xs dark:border-slate-800 dark:bg-slate-900">
        <div className="flex flex-wrap items-center gap-3">
          <div className="w-56">
            <Select
              aria-label={isId ? 'Pilih Ledger' : 'Select Ledger'}
              value={selectedLedgerId}
              onValueChange={onSelectLedgerId}
              options={ledgers.map((l) => ({
                value: l.id,
                label: `${l.code} (${l.currencyCode})`,
              }))}
              placeholder={isId ? 'Pilih Ledger...' : 'Select Ledger...'}
            />
          </div>
          <div className="w-64">
            <Select
              aria-label={isId ? 'Pilih Periode Fiskal' : 'Select Period'}
              value={selectedPeriodId}
              onValueChange={onSelectPeriodId}
              options={periods.map((p) => ({
                value: p.id,
                label: `#${p.periodNo} (${p.startDate} → ${p.endDate})`,
              }))}
              placeholder={isId ? 'Pilih Periode...' : 'Select Period...'}
            />
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-3 text-xs">
          <span>
            Debit:{' '}
            <strong className="font-money">
              {formatCurrency(tbMetrics.periodDebit, baseCurrency, locale)}
            </strong>
          </span>
          <span>
            {isId ? 'Kredit:' : 'Credit:'}{' '}
            <strong className="font-money">
              {formatCurrency(tbMetrics.periodCredit, baseCurrency, locale)}
            </strong>
          </span>
          <StatusBadge
            status={tbMetrics.isBalanced ? 'POSTED' : 'REJECTED'}
            label={
              tbMetrics.isBalanced
                ? isId
                  ? 'Seimbang'
                  : 'Balanced'
                : isId
                  ? 'Tidak Seimbang'
                  : 'Unbalanced'
            }
          />
        </div>
      </div>

      {!selectedLedgerId || !selectedPeriodId ? (
        <EmptyState
          title={isId ? 'Pilih Ledger & Periode Fiskal' : 'Select Ledger & Period'}
          description={
            isId
              ? 'Silakan pilih Ledger dan Periode Fiskal untuk menampilkan Neraca Saldo.'
              : 'Choose both an active Ledger and Fiscal Period to render Trial Balance.'
          }
        />
      ) : (
        <VirtualizedTable
          data={rows}
          columns={tbColumns}
          getRowId={(r) => r.id}
          isLoading={isLoading}
          error={error}
          onRetry={onRetry}
          emptyTitle={isId ? 'Neraca Saldo Kosong' : 'No Trial Balance Rows'}
          toolbar={{ onExportCsv }}
        />
      )}
    </>
  );
}
