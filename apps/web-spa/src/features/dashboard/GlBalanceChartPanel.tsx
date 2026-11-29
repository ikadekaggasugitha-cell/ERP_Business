import { BarChart3, Table2 } from 'lucide-react';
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
import { Button } from '../../components/ui/Button';
import { EmptyState } from '../../components/ui/EmptyState';
import { CardSkeleton } from '../../components/ui/Skeleton';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { formatCurrency } from '../../lib/decimal';
import type { CategoryBreakdownDatum, GlDashboardSummary } from './dashboard-utils';

interface TooltipPayloadEntry<T> {
  payload?: T;
}

interface CustomTooltipProps<T> {
  active?: boolean;
  payload?: Array<TooltipPayloadEntry<T>>;
  currency: string;
  locale: 'id' | 'en';
}

const BAR_GRADIENTS: Record<string, { top: string; bottom: string }> = {
  Asset: { top: '#0ea5e9', bottom: '#0284c7' },
  Liability: { top: '#f59e0b', bottom: '#d97706' },
  Equity: { top: '#6366f1', bottom: '#4338ca' },
  Revenue: { top: '#14b8a6', bottom: '#0f766e' },
  Expense: { top: '#f43f5e', bottom: '#be123c' },
  Other: { top: '#94a3b8', bottom: '#64748b' },
};

function GlCategoryTooltip({
  active,
  payload,
  currency,
  locale,
}: CustomTooltipProps<CategoryBreakdownDatum>) {
  if (!active || !payload?.length || !payload[0]?.payload) return null;
  const item = payload[0].payload;
  return (
    <div className="rounded-xl border border-slate-800 bg-slate-900 px-3 py-2.5 text-xs text-slate-50 shadow-[var(--shadow-popover)]">
      <p className="font-semibold text-slate-300">
        {locale === 'id' ? item.labelId : item.labelEn}
      </p>
      <p className="mt-1 font-money text-sm font-bold text-white">
        {formatCurrency(item.amount, currency, locale)}
      </p>
      <p className="mt-0.5 text-[11px] text-slate-400">
        {item.accountCount} {locale === 'id' ? 'akun snapshot' : 'snapshot accounts'}
      </p>
    </div>
  );
}

export interface GlBalanceChartPanelProps {
  glSummary: GlDashboardSummary;
  isLoading: boolean;
  canReadReporting: boolean;
  showTable: boolean;
  onToggleTable: () => void;
  onOpenJournals: () => void;
  baseCurrency: string;
  locale: 'id' | 'en';
  isId: boolean;
}

export function GlBalanceChartPanel({
  glSummary,
  isLoading,
  canReadReporting,
  showTable,
  onToggleTable,
  onOpenJournals,
  baseCurrency,
  locale,
  isId,
}: GlBalanceChartPanelProps) {
  return (
    <article className="rounded-xl border border-border bg-surface p-5 shadow-[var(--shadow-card)]">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 className="flex items-center gap-2 text-sm sm:text-base font-bold text-slate-900 dark:text-slate-100">
            <BarChart3 className="h-4 w-4 text-brand-600 dark:text-brand-400" aria-hidden="true" />
            {isId ? 'Saldo Buku Besar per Kategori Akun' : 'GL Balance by Account Category'}
          </h2>
          <p className="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
            {isId
              ? 'Neraca & Laba Rugi konsolidasi · A = L + E'
              : 'Consolidated Balance Sheet & P&L · A = L + E'}
          </p>
        </div>
        <div className="flex items-center gap-2">
          {canReadReporting && glSummary.snapshotCount > 0 ? (
            <StatusBadge
              status={glSummary.isAccountingEquationBalanced ? 'ISSUED' : 'OPEN'}
              tone={glSummary.isAccountingEquationBalanced ? 'brand' : 'neutral'}
              label={
                glSummary.isAccountingEquationBalanced
                  ? 'A = L + E · Valid'
                  : `${glSummary.snapshotCount} ${isId ? 'Akun' : 'Accts'}`
              }
            />
          ) : null}
          <Button
            variant="outline"
            size="xs"
            aria-pressed={showTable}
            onClick={onToggleTable}
            leftIcon={<Table2 className="h-3.5 w-3.5" />}
          >
            {showTable
              ? isId
                ? 'Lihat Grafik'
                : 'View Chart'
              : isId
                ? 'Ringkasan Tabel'
                : 'Summary Table'}
          </Button>
        </div>
      </div>

      <div className="mt-4">
        {isLoading ? (
          <CardSkeleton />
        ) : !canReadReporting ? (
          <EmptyState
            title={isId ? 'Izin Pelaporan Diperlukan' : 'Reporting Permission Required'}
            description={
              isId
                ? 'Akun Anda tidak memiliki izin reporting.read untuk menampilkan grafik BI.'
                : 'Your role does not have reporting.read permission to view BI charts.'
            }
          />
        ) : glSummary.categorySeries.length === 0 ? (
          <EmptyState
            title={isId ? 'Belum Ada Snapshot GL' : 'No GL Snapshots Yet'}
            description={
              isId
                ? 'Posting jurnal di modul Buku Besar atau sinkronkan laporan snapshot BI.'
                : 'Post journal entries in General Ledger or refresh BI balance snapshots.'
            }
            action={
              <Button size="sm" variant="outline" onClick={onOpenJournals}>
                {isId ? 'Buka Jurnal GL' : 'Open GL Journals'}
              </Button>
            }
          />
        ) : showTable ? (
          <div className="overflow-x-auto">
            <table
              className="w-full border-collapse text-left text-xs"
              aria-label={
                isId ? 'Tabel Ringkasan Saldo GL per Kategori' : 'GL Balance Category Summary Table'
              }
            >
              <thead>
                <tr className="border-b border-border text-slate-500 dark:text-slate-400">
                  <th scope="col" className="py-2 pr-3 font-semibold">
                    {isId ? 'Kategori' : 'Category'}
                  </th>
                  <th scope="col" className="py-2 px-3 text-right font-semibold">
                    {isId ? 'Akun' : 'Accounts'}
                  </th>
                  <th scope="col" className="py-2 pl-3 text-right font-semibold">
                    {isId ? 'Total Saldo' : 'Closing Balance'}
                  </th>
                </tr>
              </thead>
              <tbody>
                {glSummary.categorySeries.map((row) => (
                  <tr
                    key={row.category}
                    className="border-b border-border-subtle last:border-b-0 dark:border-slate-800/70"
                  >
                    <td className="py-2.5 pr-3 font-medium text-slate-800 dark:text-slate-200">
                      <span className="inline-flex items-center gap-2">
                        <span
                          className="h-2.5 w-2.5 rounded-full"
                          style={{ backgroundColor: row.color }}
                          aria-hidden="true"
                        />
                        {isId ? row.labelId : row.labelEn}
                      </span>
                    </td>
                    <td className="py-2.5 px-3 text-right font-money text-slate-600 dark:text-slate-400">
                      {row.accountCount}
                    </td>
                    <td className="py-2.5 pl-3 text-right font-money font-semibold text-slate-900 dark:text-slate-100">
                      {formatCurrency(row.amount, baseCurrency, locale)}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : (
          <div className="h-[252px] w-full" aria-label={isId ? 'Grafik Saldo GL' : 'GL Balance Chart'}>
            <ResponsiveContainer width="100%" height={252} minWidth={220}>
              <BarChart
                data={glSummary.categorySeries}
                margin={{ top: 10, right: 12, left: 4, bottom: 4 }}
              >
                <defs>
                  {Object.entries(BAR_GRADIENTS).map(([cat, grad]) => (
                    <linearGradient key={cat} id={`glBarGrad-${cat}`} x1="0" y1="0" x2="0" y2="1">
                      <stop offset="0%" stopColor={grad.top} stopOpacity={0.96} />
                      <stop offset="100%" stopColor={grad.bottom} stopOpacity={1} />
                    </linearGradient>
                  ))}
                </defs>
                <CartesianGrid strokeDasharray="3 3" stroke="#cbd5e1" opacity={0.35} vertical={false} />
                <XAxis
                  dataKey={isId ? 'labelId' : 'labelEn'}
                  tick={{ fontSize: 11, fill: '#64748b', fontWeight: 500 }}
                  axisLine={false}
                  tickLine={false}
                />
                <YAxis
                  tick={{ fontSize: 11, fill: '#64748b' }}
                  axisLine={false}
                  tickLine={false}
                  width={56}
                />
                <Tooltip
                  cursor={{ fill: 'rgba(148, 163, 184, 0.1)' }}
                  content={<GlCategoryTooltip currency={baseCurrency} locale={locale} />}
                />
                <Bar dataKey="chartValue" radius={[7, 7, 0, 0]} maxBarSize={52}>
                  {glSummary.categorySeries.map((entry) => (
                    <Cell
                      key={entry.category}
                      fill={`url(#glBarGrad-${entry.category in BAR_GRADIENTS ? entry.category : 'Other'})`}
                    />
                  ))}
                </Bar>
              </BarChart>
            </ResponsiveContainer>
          </div>
        )}
      </div>
    </article>
  );
}
