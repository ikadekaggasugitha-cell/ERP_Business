import { GitCompareArrows } from 'lucide-react';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { ErrorState } from '../../components/ui/ErrorState';
import { KpiCard } from '../../components/ui/KpiCard';
import { Select } from '../../components/ui/Select';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { formatCurrency } from '@/lib/decimal';
import type {
  ParallelLedgerCompareResponse,
  ParallelLedgerRowDto,
} from './reports-api';
import type {
  ReportAccountLookupDto,
  ReportFiscalPeriodLookupDto,
  ReportLedgerLookupDto,
} from './reports-types';

export interface ParallelLedgersTabProps {
  canReadGl: boolean;
  ledgers: ReportLedgerLookupDto[];
  periods: ReportFiscalPeriodLookupDto[];
  accountsById: Map<string, ReportAccountLookupDto>;
  baseLedgerId: string;
  onSelectBaseLedgerId: (id: string) => void;
  compareLedgerId: string;
  onSelectCompareLedgerId: (id: string) => void;
  periodId: string;
  onSelectPeriodId: (id: string) => void;
  data?: ParallelLedgerCompareResponse;
  isLoading: boolean;
  error: unknown;
  onRetry: () => void;
  baseCurrency: string;
  locale: 'id' | 'en';
  isId: boolean;
}

export function ParallelLedgersTab({
  canReadGl,
  ledgers,
  periods,
  accountsById,
  baseLedgerId,
  onSelectBaseLedgerId,
  compareLedgerId,
  onSelectCompareLedgerId,
  periodId,
  onSelectPeriodId,
  data,
  isLoading,
  error,
  onRetry,
  baseCurrency,
  locale,
  isId,
}: ParallelLedgersTabProps) {
  if (!canReadGl) {
    return (
      <ErrorState
        title={isId ? 'Akses Parallel Ledgers Dibatasi' : 'Access Restricted'}
        message={isId ? 'Izin gl:read dibutuhkan untuk komparasi ledger.' : 'gl:read permission required.'}
      />
    );
  }

  const rows = data?.rows ?? [];
  const summary = data?.summary ?? { totalBase: '0.0000', totalCompare: '0.0000', totalVariance: '0.0000' };

  const columns: ColumnDef<ParallelLedgerRowDto>[] = [
    {
      header: isId ? 'Akun GL' : 'GL Account',
      accessorKey: 'accountId',
      width: '32%',
      cell: (r) => {
        const acc = accountsById.get(r.accountId);
        return (
          <span className="font-mono text-xs font-medium">
            {acc ? `${acc.code} · ${acc.name}` : r.accountId}
          </span>
        );
      },
    },
    {
      header: isId ? 'Buku Dasar (PSAK)' : 'Base Ledger',
      accessorKey: 'baseClosing',
      width: '20%',
      align: 'right',
      cell: (r) => <span className="font-mono tabular-nums">{formatCurrency(r.baseClosing, baseCurrency, locale)}</span>,
    },
    {
      header: isId ? 'Buku Pembanding (IFRS/Tax)' : 'Compare Ledger',
      accessorKey: 'compareClosing',
      width: '20%',
      align: 'right',
      cell: (r) => <span className="font-mono tabular-nums">{formatCurrency(r.compareClosing, baseCurrency, locale)}</span>,
    },
    {
      header: isId ? 'Selisih (Variance)' : 'Variance',
      accessorKey: 'variance',
      width: '16%',
      align: 'right',
      cell: (r) => (
        <span className={r.hasAdjustment ? 'font-mono font-semibold text-amber-600 tabular-nums' : 'font-mono text-ink-muted tabular-nums'}>
          {formatCurrency(r.variance, baseCurrency, locale)}
        </span>
      ),
    },
    {
      header: 'Status',
      accessorKey: 'hasAdjustment',
      width: '12%',
      cell: (r) => (
        <StatusBadge
          status={r.hasAdjustment ? 'ADJ' : 'MATCH'}
          label={r.hasAdjustment ? 'Adjustment' : 'Matched'}
          tone={r.hasAdjustment ? 'warning' : 'success'}
        />
      ),
    },
  ];

  const ledgerOpts = ledgers.map((l) => ({ value: l.id, label: `${l.code} · ${l.ledgerType}` }));
  const periodOpts = periods.map((p) => ({
    value: p.id,
    label: `P${p.periodNo} · ${p.startDate} (${p.status})`,
  }));

  return (
    <div className="space-y-4 pt-2">
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
        <KpiCard
          label={isId ? 'Total Buku Dasar' : 'Base Ledger Total'}
          value={formatCurrency(summary.totalBase, baseCurrency, locale)}
          icon={<GitCompareArrows className="h-4 w-4" />}
          accent="brand"
          isLoading={isLoading}
        />
        <KpiCard
          label={isId ? 'Total Buku Pembanding' : 'Compare Ledger Total'}
          value={formatCurrency(summary.totalCompare, baseCurrency, locale)}
          icon={<GitCompareArrows className="h-4 w-4" />}
          accent="sky"
          isLoading={isLoading}
        />
        <KpiCard
          label={isId ? 'Total Selisih Penyesuaian' : 'Total Adjustment Variance'}
          value={formatCurrency(summary.totalVariance, baseCurrency, locale)}
          icon={<GitCompareArrows className="h-4 w-4" />}
          accent="amber"
          isLoading={isLoading}
        />
      </div>

      <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
        <Select
          id="plBaseLedger"
          value={baseLedgerId}
          onValueChange={onSelectBaseLedgerId}
          options={ledgerOpts.length > 0 ? ledgerOpts : [{ value: '', label: 'Select Base Ledger' }]}
        />
        <Select
          id="plCompareLedger"
          value={compareLedgerId}
          onValueChange={onSelectCompareLedgerId}
          options={ledgerOpts.length > 0 ? ledgerOpts : [{ value: '', label: 'Select Compare Ledger' }]}
        />
        <Select
          id="plPeriod"
          value={periodId}
          onValueChange={onSelectPeriodId}
          options={periodOpts.length > 0 ? periodOpts : [{ value: '', label: 'Select Fiscal Period' }]}
        />
      </div>

      <VirtualizedTable
        data={rows}
        columns={columns}
        getRowId={(r) => r.accountId}
        isLoading={isLoading}
        error={error}
        onRetry={onRetry}
        emptyTitle={isId ? 'Tidak Ada Perbedaan / Saldo' : 'No Account Balances'}
        emptyDescription={isId ? 'Pilih dua ledger dan periode fiskal untuk membandingkan PSAK vs IFRS/Pajak.' : 'Select base and compare ledgers for a fiscal period.'}
      />
    </div>
  );
}
