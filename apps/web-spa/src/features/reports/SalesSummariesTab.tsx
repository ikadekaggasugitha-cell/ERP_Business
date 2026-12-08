import { useMemo } from 'react';
import { BarChart3, Scale, Table2, TrendingUp } from 'lucide-react';
import {
  Area,
  AreaChart,
  CartesianGrid,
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
import { Select, type SelectOption } from '../../components/ui/Select';
import { CardSkeleton } from '../../components/ui/Skeleton';
import { formatCurrency, formatDateTime } from '../../lib/decimal';
import { formatShortRef } from '../../lib/format';
import { summarizeSalesReport, type SalesSummaryDto } from './reports-types';

interface ChartTooltipEntry<T> {
  payload?: T;
}

function SalesReportTooltip({
  active,
  payload,
  currency,
  locale,
}: {
  active?: boolean;
  payload?: Array<ChartTooltipEntry<{ period: string; revenue: string; orders: number }>>;
  currency: string;
  locale: 'id' | 'en';
}) {
  if (!active || !payload?.length || !payload[0]?.payload) return null;
  const item = payload[0].payload;
  return (
    <div className="rounded-lg border border-border bg-surface px-3 py-2 text-xs shadow-lg">
      <p className="font-mono font-semibold text-ink">{item.period}</p>
      <p className="mt-1 font-money font-bold text-emerald-700 dark:text-emerald-400">
        {formatCurrency(item.revenue, currency, locale)}
      </p>
      <p className="text-xs text-ink-muted">
        {item.orders} {locale === 'id' ? 'pesanan' : 'orders'}
      </p>
    </div>
  );
}

export interface SalesSummariesTabProps {
  canReadReporting: boolean;
  rawRows: SalesSummaryDto[];
  rows: SalesSummaryDto[];
  isLoading: boolean;
  error: unknown;
  onRetry: () => void;
  search: string;
  onSearchChange: (value: string) => void;
  yearFilter: string;
  onYearFilterChange: (value: string) => void;
  showChartTable: boolean;
  onToggleChartTable: () => void;
  onExportCsv?: () => void;
  baseCurrency: string;
  locale: 'id' | 'en';
  isId: boolean;
}

export function SalesSummariesTab({
  canReadReporting,
  rawRows,
  rows,
  isLoading,
  error,
  onRetry,
  search,
  onSearchChange,
  yearFilter,
  onYearFilterChange,
  showChartTable,
  onToggleChartTable,
  onExportCsv,
  baseCurrency,
  locale,
  isId,
}: SalesSummariesTabProps) {
  const salesMetrics = useMemo(() => summarizeSalesReport(rows), [rows]);

  const salesYearOptions: SelectOption[] = useMemo(() => {
    const years = Array.from(new Set(rawRows.map((r) => r.periodYear))).sort((a, b) => b - a);
    return [
      { value: 'ALL', label: isId ? 'Semua Tahun' : 'All Years' },
      ...years.map((y) => ({ value: String(y), label: String(y) })),
    ];
  }, [rawRows, isId]);

  const salesColumns: ColumnDef<SalesSummaryDto>[] = useMemo(
    () => [
      {
        header: isId ? 'Periode' : 'Period',
        width: '120px',
        cell: (r) => (
          <span className="font-mono font-semibold">
            {r.periodYear}-{String(r.periodMonth).padStart(2, '0')}
          </span>
        ),
      },
      {
        header: isId ? 'ID Pelanggan' : 'Customer ID',
        width: '150px',
        cell: (r) => (
          <span title={r.customerId} className="font-mono text-xs">
            {formatShortRef(r.customerId)}
          </span>
        ),
      },
      {
        header: isId ? 'Jml Pesanan' : 'Orders',
        align: 'right',
        width: '120px',
        cell: (r) => <span className="font-money">{r.orderCount}</span>,
      },
      {
        header: isId ? 'Total Penjualan' : 'Total Sales',
        align: 'right',
        width: '180px',
        cell: (r) => (
          <span className="font-money font-semibold text-emerald-700 dark:text-emerald-400">
            {formatCurrency(r.totalSalesAmount, baseCurrency, locale)}
          </span>
        ),
      },
      {
        header: isId ? 'Diperbarui' : 'Refreshed At',
        width: '180px',
        cell: (r) => (
          <span className="text-xs text-ink-muted">{formatDateTime(r.refreshedAt, locale)}</span>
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
          label={isId ? 'Total Penjualan BI' : 'Total BI Sales Revenue'}
          value={formatCurrency(salesMetrics.totalRevenue, baseCurrency, locale)}
          accent="emerald"
          icon={<TrendingUp className="h-5 w-5" />}
          isLoading={isLoading}
        />
        <KpiCard
          label={isId ? 'Total Pesanan' : 'Total Orders'}
          value={String(salesMetrics.totalOrders)}
          accent="brand"
          icon={<BarChart3 className="h-5 w-5" />}
          isLoading={isLoading}
        />
        <KpiCard
          label={isId ? 'Rata-rata Nilai Pesanan' : 'Average Order Value'}
          value={formatCurrency(salesMetrics.averageOrderValue, baseCurrency, locale)}
          accent="sky"
          icon={<Scale className="h-5 w-5" />}
          isLoading={isLoading}
        />
      </div>

      <article className="rounded-xl border border-border bg-surface p-4 shadow-[var(--shadow-card)]">
        <div className="mb-3 flex items-center justify-between gap-2">
          <h2 className="text-sm font-semibold text-ink">
            {isId ? 'Tren Penjualan Bulanan' : 'Monthly Sales Revenue Trend'}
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
        ) : salesMetrics.monthlySeries.length === 0 ? (
          <EmptyState
            title={isId ? 'Belum Ada Data Penjualan' : 'No Sales Data'}
            onResetFilters={() => {
              onSearchChange('');
          onYearFilterChange('ALL');
            }}
          />
        ) : showChartTable ? (
          <div className="overflow-x-auto">
            <table className="w-full border-collapse text-left text-xs">
              <thead>
                <tr className="border-b border-border text-ink-muted">
                  <th scope="col" className="py-2 font-semibold">
                    {isId ? 'Periode' : 'Period'}
                  </th>
                  <th scope="col" className="py-2 text-right font-semibold">
                    {isId ? 'Pesanan' : 'Orders'}
                  </th>
                  <th scope="col" className="py-2 text-right font-semibold">
                    {isId ? 'Pendapatan' : 'Revenue'}
                  </th>
                </tr>
              </thead>
              <tbody>
                {salesMetrics.monthlySeries.map((m) => (
                  <tr key={m.period} className="border-b border-border-subtle">
                    <td className="py-2 font-mono">{m.period}</td>
                    <td className="py-2 text-right font-money">{m.orders}</td>
                    <td className="py-2 text-right font-money font-semibold">
                      {formatCurrency(m.revenue, baseCurrency, locale)}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : (
          <div className="h-[240px] w-full">
            <ResponsiveContainer width="100%" height={240} minWidth={220}>
              <AreaChart data={salesMetrics.monthlySeries}>
                <CartesianGrid strokeDasharray="3 3" stroke="var(--erp-border)" opacity={0.7} />
                <XAxis dataKey="period" tick={{ fontSize: 12, fill: 'var(--erp-ink-muted)' }} />
                <YAxis tick={{ fontSize: 12, fill: 'var(--erp-ink-muted)' }} width={56} />
                <Tooltip content={<SalesReportTooltip currency={baseCurrency} locale={locale} />} />
                <Area
                  type="monotone"
                  dataKey="chartRevenue"
                  stroke="var(--erp-chart-revenue)"
                  strokeWidth={2}
                  fill="var(--erp-chart-revenue)"
                  fillOpacity={0.2}
                />
              </AreaChart>
            </ResponsiveContainer>
          </div>
        )}
      </article>

      <VirtualizedTable
        data={rows}
        columns={salesColumns}
        getRowId={(r) => r.id}
        isLoading={isLoading}
        error={error}
        onRetry={onRetry}
        emptyTitle={isId ? 'Belum Ada Ringkasan Penjualan' : 'No Sales Summaries'}
        onResetFilters={() => {
          onSearchChange('');
              onYearFilterChange('ALL');
        }}
        toolbar={{
          searchValue: search,
          onSearchChange,
          searchPlaceholder: isId ? 'Cari ID pelanggan...' : 'Search customer ID...',
          filters: (
            <div className="w-40">
              <Select
                aria-label={isId ? 'Filter Tahun' : 'Filter Year'}
                value={yearFilter}
                onValueChange={onYearFilterChange}
                options={salesYearOptions}
              />
            </div>
          ),
          onExportCsv,
        }}
      />
    </>
  );
}
