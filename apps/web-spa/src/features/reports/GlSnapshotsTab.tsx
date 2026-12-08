import { useMemo } from 'react';
import { BarChart3, FileSpreadsheet, Scale, Table2 } from 'lucide-react';
import {
  Bar,
  BarChart,
  CartesianGrid,
  Cell,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { Button } from '../../components/ui/Button';
import { EmptyState } from '../../components/ui/EmptyState';
import { ErrorState } from '../../components/ui/ErrorState';
import { KpiCard } from '../../components/ui/KpiCard';
import { CardSkeleton } from '../../components/ui/Skeleton';
import { formatCurrency, formatDateTime } from '../../lib/decimal';
import { shortenEmbeddedUuids } from '../../lib/format';
import {
  summarizeGlReport,
  type GlBalanceSnapshotDto,
  type GlCategoryReportDatum,
} from './reports-types';

interface ChartTooltipEntry<T> {
  payload?: T;
}

function GlReportTooltip({
  active,
  payload,
  currency,
  locale,
}: {
  active?: boolean;
  payload?: Array<ChartTooltipEntry<GlCategoryReportDatum>>;
  currency: string;
  locale: 'id' | 'en';
}) {
  if (!active || !payload?.length || !payload[0]?.payload) return null;
  const item = payload[0].payload;
  return (
    <div className="rounded-lg border border-border bg-surface px-3 py-2 text-xs shadow-lg">
      <p className="font-semibold text-ink">{item.category}</p>
      <p className="mt-1 font-money font-bold text-ink">
        {formatCurrency(item.closingTotal, currency, locale)}
      </p>
      <p className="text-xs text-ink-muted">{item.count} accounts</p>
    </div>
  );
}

export interface GlSnapshotsTabProps {
  canReadReporting: boolean;
  rows: GlBalanceSnapshotDto[];
  isLoading: boolean;
  error: unknown;
  onRetry: () => void;
  search: string;
  onSearchChange: (value: string) => void;
  showChartTable: boolean;
  onToggleChartTable: () => void;
  onExportCsv?: () => void;
  baseCurrency: string;
  locale: 'id' | 'en';
  isId: boolean;
}

export function GlSnapshotsTab({
  canReadReporting,
  rows,
  isLoading,
  error,
  onRetry,
  search,
  onSearchChange,
  showChartTable,
  onToggleChartTable,
  onExportCsv,
  baseCurrency,
  locale,
  isId,
}: GlSnapshotsTabProps) {
  const glMetrics = useMemo(() => summarizeGlReport(rows), [rows]);

  const glColumns: ColumnDef<GlBalanceSnapshotDto>[] = useMemo(
    () => [
      {
        header: isId ? 'Kode Akun' : 'Account Code',
        width: '185px',
        cell: (r) => (
          <span title={r.accountCode} className="font-mono font-semibold">
            {shortenEmbeddedUuids(r.accountCode)}
          </span>
        ),
      },
      {
        header: isId ? 'ID Periode Fiskal' : 'Fiscal Period ID',
        width: '160px',
        cell: (r) => (
          <span
            title={r.fiscalPeriodId}
            className="font-mono text-xs text-ink-2"
          >
            {r.fiscalPeriodId ? `FP-${r.fiscalPeriodId.slice(0, 8)}` : '-'}
          </span>
        ),
      },
      {
        header: isId ? 'Saldo Akhir' : 'Closing Balance',
        align: 'right',
        width: '180px',
        cell: (r) => (
          <span className="font-money font-semibold text-ink">
            {formatCurrency(r.closingBalance, baseCurrency, locale)}
          </span>
        ),
      },
      {
        header: isId ? 'Diperbarui' : 'Refreshed At',
        width: '180px',
        cell: (r) => (
          <span className="text-xs text-ink-muted">
            {formatDateTime(r.refreshedAt, locale)}
          </span>
        ),
      },
    ],
    [baseCurrency, isId, locale]
  );

  if (!canReadReporting) {
    return (
      <ErrorState
        title={isId ? 'Izin Pelaporan Diperlukan' : 'Reporting Permission Required'}
        message={isId ? 'Dibutuhkan izin reporting.read.' : 'Requires reporting.read permission.'}
      />
    );
  }

  return (
    <>
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
        <KpiCard
          label={isId ? 'Total Baris Snapshot' : 'Snapshot Rows'}
          value={String(rows.length)}
          accent="brand"
          icon={<BarChart3 className="h-5 w-5" />}
          isLoading={isLoading}
        />
        <KpiCard
          label={isId ? 'Kategori Akun Aktif' : 'Active Categories'}
          value={String(glMetrics.series.length)}
          accent="sky"
          icon={<FileSpreadsheet className="h-5 w-5" />}
          isLoading={isLoading}
        />
        <KpiCard
          label={isId ? 'Saldo Bersih Snapshot' : 'Net Snapshot Total'}
          value={formatCurrency(glMetrics.netClosing, baseCurrency, locale)}
          accent="emerald"
          icon={<Scale className="h-5 w-5" />}
          isLoading={isLoading}
        />
      </div>

      <article className="rounded-xl border border-border bg-surface p-4 shadow-[var(--shadow-card)]">
        <div className="mb-3 flex items-center justify-between gap-2">
          <h2 className="text-sm font-semibold text-ink">
            {isId ? 'Distribusi Saldo Snapshot per Kategori' : 'Snapshot Balance by Category'}
          </h2>
          <Button
            variant="outline"
            size="xs"
            aria-pressed={showChartTable}
            leftIcon={<Table2 className="h-3.5 w-3.5" />}
            onClick={onToggleChartTable}
          >
            {showChartTable ? (isId ? 'Grafik' : 'Chart') : isId ? 'Tabel' : 'Table'}
          </Button>
        </div>

        {isLoading ? (
          <CardSkeleton />
        ) : error ? (
          <ErrorState error={error} onRetry={onRetry} />
        ) : glMetrics.series.length === 0 ? (
          <EmptyState
            title={isId ? 'Belum Ada Snapshot GL' : 'No GL Snapshots'}
            onResetFilters={() => onSearchChange('')}
          />
        ) : showChartTable ? (
          <div className="overflow-x-auto">
            <table className="w-full border-collapse text-left text-xs">
              <thead>
                <tr className="border-b border-border text-ink-muted">
                  <th scope="col" className="py-2 font-semibold">
                    {isId ? 'Kategori' : 'Category'}
                  </th>
                  <th scope="col" className="py-2 text-right font-semibold">
                    {isId ? 'Akun' : 'Count'}
                  </th>
                  <th scope="col" className="py-2 text-right font-semibold">
                    {isId ? 'Total' : 'Total'}
                  </th>
                </tr>
              </thead>
              <tbody>
                {glMetrics.series.map((s) => (
                  <tr key={s.category} className="border-b border-border-subtle">
                    <td className="py-2 font-medium">{s.category}</td>
                    <td className="py-2 text-right font-money">{s.count}</td>
                    <td className="py-2 text-right font-money font-semibold">
                      {formatCurrency(s.closingTotal, baseCurrency, locale)}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : (
          <div className="h-[240px] w-full">
            <ResponsiveContainer width="100%" height={240} minWidth={220}>
              <BarChart data={glMetrics.series}>
                <CartesianGrid strokeDasharray="3 3" stroke="var(--erp-border)" opacity={0.7} />
                <XAxis dataKey="category" tick={{ fontSize: 12, fill: 'var(--erp-ink-muted)' }} />
                <YAxis tick={{ fontSize: 12, fill: 'var(--erp-ink-muted)' }} width={56} />
                <Tooltip content={<GlReportTooltip currency={baseCurrency} locale={locale} />} />
                <Bar dataKey="chartValue" radius={[6, 6, 0, 0]} maxBarSize={48}>
                  {glMetrics.series.map((e) => (
                    <Cell key={e.category} fill={e.color} />
                  ))}
                </Bar>
              </BarChart>
            </ResponsiveContainer>
          </div>
        )}
      </article>

      <VirtualizedTable
        data={rows}
        columns={glColumns}
        getRowId={(r) => r.id}
        isLoading={isLoading}
        error={error}
        onRetry={onRetry}
        emptyTitle={isId ? 'Snapshot GL Kosong' : 'No GL Snapshots'}
        onResetFilters={() => onSearchChange('')}
        toolbar={{
          searchValue: search,
          onSearchChange,
          searchPlaceholder: isId
            ? 'Cari kode akun atau periode...'
            : 'Search account code or period...',
          onExportCsv,
        }}
      />
    </>
  );
}
