import { Download } from 'lucide-react';
import { EmptyState } from '../../components/ui/EmptyState';
import { ErrorState } from '../../components/ui/ErrorState';
import { CardSkeleton } from '../../components/ui/Skeleton';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { formatCurrency } from '../../lib/decimal';
import {
  buildFinancialStatementCsvUrl,
  type FinancialStatementKind,
  type FinancialStatementResponse,
} from './reports-api';

export interface FinancialStatementViewProps {
  canReadReporting: boolean;
  kind: FinancialStatementKind;
  title: string;
  data?: FinancialStatementResponse;
  isLoading: boolean;
  error: unknown;
  onRetry: () => void;
  fallbackCurrency: string;
  locale: 'id' | 'en';
  isId: boolean;
}

export function FinancialStatementView({
  canReadReporting,
  kind,
  title,
  data,
  isLoading,
  error,
  onRetry,
  fallbackCurrency,
  locale,
  isId,
}: FinancialStatementViewProps) {
  if (!canReadReporting) {
    return (
      <ErrorState
        title={isId ? 'Izin Pelaporan Diperlukan' : 'Reporting Permission Required'}
        message={isId ? 'Dibutuhkan izin reporting.read.' : 'Requires reporting.read permission.'}
      />
    );
  }
  if (isLoading) return <CardSkeleton />;
  if (error) return <ErrorState error={error} onRetry={onRetry} />;
  if (!data || data.sections.length === 0) {
    return (
      <EmptyState
        title={isId ? `Belum ada data ${title}` : `No ${title} data available`}
        description={
          isId
            ? 'Posting jurnal pada Buku Besar terlebih dahulu untuk menghasilkan laporan keuangan.'
            : 'Post journal entries in General Ledger to generate structured financial statements.'
        }
      />
    );
  }

  const ccy = data.currency || fallbackCurrency;
  const csvUrl = buildFinancialStatementCsvUrl(kind);

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-slate-200 bg-white px-4 py-3 dark:border-slate-800 dark:bg-slate-900">
        <div className="space-y-0.5">
          <div className="flex items-center gap-2">
            <h2 className="text-sm font-bold text-slate-900 dark:text-slate-100">{title}</h2>
            {typeof data.isBalanced === 'boolean' ? (
              <StatusBadge
                status={data.isBalanced ? 'POSTED' : 'REJECTED'}
                label={
                  data.isBalanced
                    ? isId
                      ? 'Seimbang'
                      : 'Balanced'
                    : isId
                      ? 'Tidak Seimbang'
                      : 'Out of Balance'
                }
              />
            ) : null}
          </div>
          <p className="text-xs text-slate-500 dark:text-slate-400">
            {data.period ? `${isId ? 'Periode' : 'Period'}: ${data.period}` : null}
            {data.period && data.asOfDate ? ' · ' : null}
            {data.asOfDate ? `${isId ? 'Per tanggal' : 'As of'}: ${data.asOfDate}` : null}
            {' · '}
            <span className="font-mono">{ccy}</span>
          </p>
        </div>

        <a
          href={csvUrl}
          target="_blank"
          rel="noreferrer"
          className="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200"
        >
          <Download className="h-3.5 w-3.5" />
          <span>{isId ? 'Ekspor CSV (?format=csv)' : 'Export CSV (?format=csv)'}</span>
        </a>
      </div>

      <div className="space-y-3">
        {data.sections.map((section) => (
          <section
            key={section.code}
            className="overflow-hidden rounded-xl border border-slate-200 bg-white dark:border-slate-800 dark:bg-slate-900"
          >
            <div className="flex items-center justify-between border-b border-slate-200 bg-slate-50/80 px-4 py-2.5 dark:border-slate-800 dark:bg-slate-800/40">
              <span className="text-xs font-bold uppercase tracking-wider text-slate-700 dark:text-slate-200">
                {section.name}
              </span>
              <span className="font-mono text-xs font-bold tabular-nums text-slate-900 dark:text-slate-100">
                {formatCurrency(section.subtotal, ccy, locale)}
              </span>
            </div>
            <div className="divide-y divide-slate-100 dark:divide-slate-800/70">
              {section.items.length === 0 ? (
                <div className="px-4 py-3 text-xs text-slate-500">
                  {isId ? 'Tidak ada akun pada bagian ini.' : 'No accounts in this section.'}
                </div>
              ) : (
                section.items.map((item) => (
                  <div
                    key={`${section.code}-${item.accountCode}`}
                    className="flex items-center justify-between gap-4 px-4 py-2 text-xs"
                  >
                    <div className="flex items-center gap-2.5 min-w-0">
                      <span className="font-mono text-slate-500 shrink-0">{item.accountCode}</span>
                      <span className="truncate font-medium text-slate-800 dark:text-slate-200">
                        {item.accountName}
                      </span>
                    </div>
                    <span className="font-mono tabular-nums font-semibold text-slate-900 dark:text-slate-100 shrink-0">
                      {formatCurrency(item.amount, ccy, locale)}
                    </span>
                  </div>
                ))
              )}
            </div>
          </section>
        ))}
      </div>

      {Object.keys(data.totals ?? {}).length > 0 ? (
        <div className="rounded-xl border border-brand-200 bg-brand-50/50 p-4 dark:border-brand-900/60 dark:bg-brand-950/30">
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
            {Object.entries(data.totals).map(([key, val]) => (
              <div key={key} className="space-y-0.5">
                <p className="text-[11px] font-semibold uppercase tracking-wider text-slate-500 dark:text-slate-400">
                  {key.replace(/([A-Z])/g, ' $1').trim()}
                </p>
                <p className="font-mono text-sm font-bold tabular-nums text-slate-900 dark:text-slate-100">
                  {formatCurrency(val, ccy, locale)}
                </p>
              </div>
            ))}
          </div>
        </div>
      ) : null}
    </div>
  );
}
