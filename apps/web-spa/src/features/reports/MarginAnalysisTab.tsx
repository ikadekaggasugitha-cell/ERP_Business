import { BarChart3, DollarSign, Percent, RefreshCw, TrendingUp } from 'lucide-react';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { Button } from '../../components/ui/Button';
import { ErrorState } from '../../components/ui/ErrorState';
import { Input } from '../../components/ui/Input';
import { KpiCard } from '../../components/ui/KpiCard';
import { Select } from '../../components/ui/Select';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { Decimal, formatCurrency } from '@/lib/decimal';
import type { MarginRowDto, ProfitabilityResponse } from './reports-api';

export interface MarginAnalysisTabProps {
  canReadReporting: boolean;
  data?: ProfitabilityResponse;
  isLoading: boolean;
  error: unknown;
  onRetry: () => void;
  yearFilter: string;
  onYearFilterChange: (v: string) => void;
  monthFilter: string;
  onMonthFilterChange: (v: string) => void;
  profitCenterFilter: string;
  onProfitCenterFilterChange: (v: string) => void;
  baseCurrency: string;
  locale: 'id' | 'en';
  isId: boolean;
  onRefreshProjection?: () => void;
  isRefreshingProjection?: boolean;
}

export function MarginAnalysisTab({
  canReadReporting,
  data,
  isLoading,
  error,
  onRetry,
  yearFilter,
  onYearFilterChange,
  monthFilter,
  onMonthFilterChange,
  profitCenterFilter,
  onProfitCenterFilterChange,
  baseCurrency,
  locale,
  isId,
  onRefreshProjection,
  isRefreshingProjection = false,
}: MarginAnalysisTabProps) {
  if (!canReadReporting) {
    return (
      <ErrorState
        title={isId ? 'Akses CO-PA Dibatasi' : 'Access Restricted'}
        message={isId ? 'Anda memerlukan izin reporting.read untuk melihat analisis margin.' : 'reporting.read permission required to view Profitability Analysis.'}
      />
    );
  }

  const rows = data?.data ?? [];
  const summary = data?.summary ?? {
    totalRevenue: '0.0000',
    totalCogs: '0.0000',
    totalFreight: '0.0000',
    totalGrossMargin: '0.0000',
    avgMarginPct: '0.00',
  };

  const columns: ColumnDef<MarginRowDto>[] = [
    {
      header: isId ? 'Periode' : 'Period',
      accessorKey: 'periodYear',
      width: '12%',
      cell: (r) => (
        <span className="font-mono text-xs font-semibold tabular-nums">
          {r.periodYear}-{String(r.periodMonth).padStart(2, '0')}
        </span>
      ),
    },
    {
      header: 'Profit Center',
      accessorKey: 'profitCenterCode',
      width: '14%',
      cell: (r) => <span className="font-mono text-xs font-medium">{r.profitCenterCode}</span>,
    },
    {
      header: 'Item / SKU',
      accessorKey: 'itemCode',
      width: '14%',
      cell: (r) => <span className="font-mono text-xs text-ink-secondary">{r.itemCode}</span>,
    },
    {
      header: isId ? 'Pendapatan' : 'Revenue',
      accessorKey: 'revenueAmount',
      width: '16%',
      align: 'right',
      cell: (r) => <span className="font-mono tabular-nums">{formatCurrency(r.revenueAmount, baseCurrency, locale)}</span>,
    },
    {
      header: 'COGS',
      accessorKey: 'cogsAmount',
      width: '15%',
      align: 'right',
      cell: (r) => <span className="font-mono tabular-nums text-ink-secondary">{formatCurrency(r.cogsAmount, baseCurrency, locale)}</span>,
    },
    {
      header: isId ? 'Ongkir (TM)' : 'Freight',
      accessorKey: 'freightCost',
      width: '13%',
      align: 'right',
      cell: (r) => <span className="font-mono text-xs tabular-nums text-ink-muted">{formatCurrency(r.freightCost, baseCurrency, locale)}</span>,
    },
    {
      header: isId ? 'Margin Kotor & %' : 'Gross Margin & %',
      accessorKey: 'grossMargin',
      width: '16%',
      align: 'right',
      cell: (r) => {
        const neg = new Decimal(r.grossMargin || '0', 4).isNegative();
        return (
          <div className="text-right font-mono tabular-nums">
            <div className={neg ? 'font-semibold text-rose-600' : 'font-semibold text-emerald-600'}>
              {formatCurrency(r.grossMargin, baseCurrency, locale)}
            </div>
            <div className="text-[11px] text-ink-muted">{r.marginPct}%</div>
          </div>
        );
      },
    },
  ];

  return (
    <div className="space-y-4 pt-2">
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <KpiCard
          label={isId ? 'Total Pendapatan' : 'Total Revenue'}
          value={formatCurrency(summary.totalRevenue, baseCurrency, locale)}
          icon={<DollarSign className="h-4 w-4" />}
          accent="brand"
          isLoading={isLoading}
        />
        <KpiCard
          label="Total COGS + Freight"
          value={formatCurrency(new Decimal(summary.totalCogs, 4).add(summary.totalFreight, 4).toRawString(), baseCurrency, locale)}
          icon={<BarChart3 className="h-4 w-4" />}
          accent="amber"
          isLoading={isLoading}
        />
        <KpiCard
          label={isId ? 'Gross Margin' : 'Gross Margin'}
          value={formatCurrency(summary.totalGrossMargin, baseCurrency, locale)}
          icon={<TrendingUp className="h-4 w-4" />}
          accent="emerald"
          isLoading={isLoading}
        />
        <KpiCard
          label={isId ? 'Rata-rata Margin %' : 'Average Margin %'}
          value={`${summary.avgMarginPct}%`}
          icon={<Percent className="h-4 w-4" />}
          accent="sky"
          isLoading={isLoading}
        />
      </div>

      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-2">
          <div className="w-32">
            <Select
              id="copaYear"
              value={yearFilter}
              onValueChange={onYearFilterChange}
              options={[
                { value: 'ALL', label: isId ? 'Semua Tahun' : 'All Years' },
                { value: '2026', label: '2026' },
                { value: '2025', label: '2025' },
              ]}
            />
          </div>
          <div className="w-36">
            <Select
              id="copaMonth"
              value={monthFilter}
              onValueChange={onMonthFilterChange}
              options={[
                { value: 'ALL', label: isId ? 'Semua Bulan' : 'All Months' },
                ...Array.from({ length: 12 }, (_, idx) => ({
                  value: String(idx + 1),
                  label: `${isId ? 'Bulan' : 'Month'} ${idx + 1}`,
                })),
              ]}
            />
          </div>
          <div className="w-44">
            <Input
              id="copaPcFilter"
              value={profitCenterFilter}
              onChange={(e) => onProfitCenterFilterChange(e.target.value)}
              placeholder="Profit Center (e.g. DEFAULT)"
            />
          </div>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          {data?.source ? (
            <StatusBadge
              status={data.source === 'projection' ? 'PROJECTION' : 'DERIVED'}
              label={data.source === 'projection' ? 'Source: rpt.margin_analysis' : 'Source: Derived (Sales + GL COGS)'}
              tone={data.source === 'projection' ? 'success' : 'info'}
            />
          ) : null}
          {onRefreshProjection ? (
            <Button
              variant="outline"
              size="sm"
              leftIcon={<RefreshCw className="h-3.5 w-3.5" />}
              isLoading={isRefreshingProjection}
              onClick={onRefreshProjection}
            >
              {isId ? 'Materialisasi CO-PA' : 'Materialize CO-PA'}
            </Button>
          ) : null}
        </div>
      </div>

      <VirtualizedTable
        data={rows}
        columns={columns}
        getRowId={(r) => `${r.id}-${r.profitCenterCode}-${r.itemCode}`}
        isLoading={isLoading}
        error={error}
        onRetry={onRetry}
        emptyTitle={isId ? 'Belum Ada Data Profitabilitas' : 'No Profitability Data'}
        emptyDescription={isId ? 'Posting penjualan atau snapshot GL 5xxx untuk menganalisis margin.' : 'Post sales or GL 5xxx snapshots to analyze gross margin.'}
      />
    </div>
  );
}
