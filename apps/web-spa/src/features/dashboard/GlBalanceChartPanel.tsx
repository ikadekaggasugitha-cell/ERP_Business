import { Table2 } from 'lucide-react';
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
import {
  formatCompactAxisTick,
  type CategoryBreakdownDatum,
  type GlDashboardSummary,
} from './dashboard-utils';

interface TooltipPayloadEntry<T> {
  payload?: T;
}

interface CustomTooltipProps<T> {
  active?: boolean;
  payload?: Array<TooltipPayloadEntry<T>>;
  currency: string;
  locale: 'id' | 'en';
}

function GlCategoryTooltip({
  active,
  payload,
  currency,
  locale,
}: CustomTooltipProps<CategoryBreakdownDatum>) {
  if (!active || !payload?.length || !payload[0]?.payload) return null;
  const item = payload[0].payload;
  return (
    <div className="rounded border border-border bg-surface px-3 py-2 text-xs text-ink shadow-[var(--shadow-popover)]">
      <p className="font-medium text-ink-2">
        {locale === 'id' ? item.labelId : item.labelEn}
      </p>
      <p className="mt-1 font-money text-sm font-semibold text-ink">
        {formatCurrency(item.amount, currency, locale)}
      </p>
      <p className="mt-0.5 text-[11px] text-ink-muted">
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
    <article className="rounded-xl border border-border bg-surface shadow-[var(--shadow-card)] overflow-hidden">
      <div className="flex flex-wrap items-center justify-between gap-2 border-b border-border bg-surface-alt px-4 py-2.5">
        <div className="min-w-0">
          <div className="flex items-center gap-2">
            <h2 className="text-[13px] font-semibold text-ink truncate">
              {isId ? 'Saldo Buku Besar per Kategori Akun' : 'GL Balance by Account Category'}
            </h2>
            <span className="font-mono text-[10px] text-ink-muted shrink-0">FIN-REP</span>
          </div>
          <p className="text-[11px] text-ink-muted truncate">
            {isId
              ? 'Neraca & Laba Rugi konsolidasi (A = L + E)'
              : 'Consolidated Balance Sheet & P&L (A = L + E)'}
          </p>
        </div>
        <div className="flex items-center gap-1.5 shrink-0">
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

      <div className="p-4">
        {isLoading ? (
          <CardSkeleton className="border-0 p-0" />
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
                <tr className="border-b border-border text-ink-muted">
                  <th scope="col" className="py-2 pr-3 font-medium">
                    {isId ? 'Kategori' : 'Category'}
                  </th>
                  <th scope="col" className="py-2 px-3 text-right font-medium">
                    {isId ? 'Akun' : 'Accounts'}
                  </th>
                  <th scope="col" className="py-2 pl-3 text-right font-medium">
                    {isId ? 'Total Saldo' : 'Closing Balance'}
                  </th>
                </tr>
              </thead>
              <tbody>
                {glSummary.categorySeries.map((row) => (
                  <tr
                    key={row.category}
                    className="border-b border-border-subtle last:border-b-0"
                  >
                    <td className="py-2 pr-3 font-medium text-ink">
                      <span className="inline-flex items-center gap-2">
                        <span
                          className="h-2.5 w-2.5 rounded-[2px]"
                          style={{ backgroundColor: row.color }}
                          aria-hidden="true"
                        />
                        {isId ? row.labelId : row.labelEn}
                      </span>
                    </td>
                    <td className="py-2 px-3 text-right font-money text-ink-muted">
                      {row.accountCount}
                    </td>
                    <td className="py-2 pl-3 text-right font-money font-medium text-ink">
                      {formatCurrency(row.amount, baseCurrency, locale)}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : (
          <div className="h-[220px] w-full" aria-label={isId ? 'Grafik Saldo GL' : 'GL Balance Chart'}>
            <ResponsiveContainer width="100%" height={220} minWidth={220}>
              <BarChart
                data={glSummary.categorySeries}
                margin={{ top: 8, right: 8, left: 0, bottom: 2 }}
              >
                <CartesianGrid strokeDasharray="3 3" stroke="var(--erp-border)" opacity={0.7} vertical={false} />
                <XAxis
                  dataKey={isId ? 'labelId' : 'labelEn'}
                  tick={{ fontSize: 11, fill: 'var(--erp-ink-muted)', fontWeight: 500 }}
                  axisLine={false}
                  tickLine={false}
                />
                <YAxis
                  tick={{ fontSize: 11, fill: 'var(--erp-ink-muted)' }}
                  tickFormatter={(v: number) => formatCompactAxisTick(v, locale)}
                  axisLine={false}
                  tickLine={false}
                  width={56}
                />
                <Tooltip
                  cursor={{ fill: 'var(--erp-surface-muted)', opacity: 0.6 }}
                  content={<GlCategoryTooltip currency={baseCurrency} locale={locale} />}
                />
                <Bar dataKey="chartValue" radius={[3, 3, 0, 0]} maxBarSize={44}>
                  {glSummary.categorySeries.map((entry) => (
                    <Cell key={entry.category} fill={entry.color} />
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
