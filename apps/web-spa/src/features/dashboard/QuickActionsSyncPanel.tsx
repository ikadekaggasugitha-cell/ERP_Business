import { BookOpen, ChevronRight, Coins, FileSpreadsheet, FolderTree } from 'lucide-react';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { formatDateTime } from '../../lib/decimal';

export interface QuickActionsSyncPanelProps {
  canCreateGl: boolean;
  activeCurrencyCodes: string[];
  baseCurrency: string;
  draftJournalCount: number;
  isRealtimeConnected: boolean;
  lastRefreshedIso: string | null;
  locale: 'id' | 'en';
  isId: boolean;
  onOpenJournalDialog: () => void;
  onNavigate: (to: string) => void;
}

export function QuickActionsSyncPanel({
  canCreateGl,
  activeCurrencyCodes,
  baseCurrency,
  draftJournalCount,
  isRealtimeConnected,
  lastRefreshedIso,
  locale,
  isId,
  onOpenJournalDialog,
  onNavigate,
}: QuickActionsSyncPanelProps) {
  return (
    <aside className="space-y-4">
      <div className="rounded-xl border border-border bg-surface p-4.5 shadow-[var(--shadow-card)]">
        <h2 className="text-sm font-bold text-slate-900 dark:text-slate-100">
          {isId ? 'Aksi Cepat & Pintasan Modul' : 'Quick Actions & Module Shortcuts'}
        </h2>
        <div className="mt-3 space-y-2">
          <button
            type="button"
            onClick={() => (canCreateGl ? onOpenJournalDialog() : onNavigate('/journals'))}
            className="flex w-full items-center justify-between gap-3 rounded-xl border border-border-subtle bg-surface-alt/80 dark:border-slate-800 dark:bg-slate-800/40 px-3 py-2.5 text-left transition-colors hover:border-brand-300 hover:bg-brand-50/40 dark:hover:bg-slate-800 cursor-pointer"
          >
            <div className="flex items-center gap-2.5 min-w-0">
              <span className="flex h-7 w-7 shrink-0 items-center justify-center rounded-md border border-brand-200 bg-brand-50 text-brand-700 dark:border-brand-900 dark:bg-brand-950/60 dark:text-brand-400">
                <BookOpen className="h-3.5 w-3.5" />
              </span>
              <div className="min-w-0">
                <p className="text-xs font-semibold text-slate-900 dark:text-slate-100 truncate">
                  {isId ? 'Entri Jurnal GL' : 'GL Journal Entry'}
                </p>
                <p className="text-[11px] text-slate-500 dark:text-slate-400 truncate">
                  {isId ? 'Posting multi-valas ADR-014' : 'Multi-currency ADR-014 posting'}
                </p>
              </div>
            </div>
            <ChevronRight className="h-3.5 w-3.5 text-slate-400 shrink-0" />
          </button>

          <button
            type="button"
            onClick={() => onNavigate('/coa')}
            className="flex w-full items-center justify-between gap-3 rounded-xl border border-border-subtle bg-surface-alt/80 dark:border-slate-800 dark:bg-slate-800/40 px-3 py-2.5 text-left transition-colors hover:border-brand-300 hover:bg-brand-50/40 dark:hover:bg-slate-800 cursor-pointer"
          >
            <div className="flex items-center gap-2.5 min-w-0">
              <span className="flex h-7 w-7 shrink-0 items-center justify-center rounded-md border border-sky-200 bg-sky-50 text-sky-600 dark:border-sky-900 dark:bg-sky-950/60 dark:text-sky-400">
                <FolderTree className="h-3.5 w-3.5" />
              </span>
              <div className="min-w-0">
                <p className="text-xs font-semibold text-slate-900 dark:text-slate-100 truncate">
                  {isId ? 'Bagan Akun & Periode' : 'Chart of Accounts & Periods'}
                </p>
                <p className="text-[11px] text-slate-500 dark:text-slate-400 truncate">
                  {isId ? 'Struktur akun & tutup buku' : 'Account tree & fiscal periods'}
                </p>
              </div>
            </div>
            <ChevronRight className="h-3.5 w-3.5 text-slate-400 shrink-0" />
          </button>

          <button
            type="button"
            onClick={() => onNavigate('/currency')}
            className="flex w-full items-center justify-between gap-3 rounded-xl border border-border-subtle bg-surface-alt/80 dark:border-slate-800 dark:bg-slate-800/40 px-3 py-2.5 text-left transition-colors hover:border-brand-300 hover:bg-brand-50/40 dark:hover:bg-slate-800 cursor-pointer"
          >
            <div className="flex items-center gap-2.5 min-w-0">
              <span className="flex h-7 w-7 shrink-0 items-center justify-center rounded-md border border-amber-200 bg-amber-50 text-amber-600 dark:border-amber-900 dark:bg-amber-950/60 dark:text-amber-400">
                <Coins className="h-3.5 w-3.5" />
              </span>
              <div className="min-w-0">
                <p className="text-xs font-semibold text-slate-900 dark:text-slate-100 truncate">
                  {isId ? 'Mata Uang & Kurs FX' : 'Currencies & FX Rates'}
                </p>
                <p className="text-[11px] text-slate-500 dark:text-slate-400 truncate">
                  {activeCurrencyCodes.join(' · ')}
                </p>
              </div>
            </div>
            <ChevronRight className="h-3.5 w-3.5 text-slate-400 shrink-0" />
          </button>

          <button
            type="button"
            onClick={() => onNavigate('/reports')}
            className="flex w-full items-center justify-between gap-3 rounded-xl border border-border-subtle bg-surface-alt/80 dark:border-slate-800 dark:bg-slate-800/40 px-3 py-2.5 text-left transition-colors hover:border-brand-300 hover:bg-brand-50/40 dark:hover:bg-slate-800 cursor-pointer"
          >
            <div className="flex items-center gap-2.5 min-w-0">
              <span className="flex h-7 w-7 shrink-0 items-center justify-center rounded-md border border-emerald-200 bg-emerald-50 text-emerald-600 dark:border-emerald-900 dark:bg-emerald-950/60 dark:text-emerald-400">
                <FileSpreadsheet className="h-3.5 w-3.5" />
              </span>
              <div className="min-w-0">
                <p className="text-xs font-semibold text-slate-900 dark:text-slate-100 truncate">
                  {isId ? 'Laporan BI & Ekspor' : 'BI Reporting & Exports'}
                </p>
                <p className="text-[11px] text-slate-500 dark:text-slate-400 truncate">
                  {isId ? 'Neraca, Laba Rugi, Neraca Saldo' : 'Balance Sheet, P&L, Trial Balance'}
                </p>
              </div>
            </div>
            <ChevronRight className="h-3.5 w-3.5 text-slate-400 shrink-0" />
          </button>
        </div>
      </div>

      <div className="rounded-xl border border-border bg-surface p-4.5 shadow-[var(--shadow-card)] space-y-2.5">
        <div className="flex items-center justify-between gap-2">
          <h3 className="text-xs font-bold text-slate-900 dark:text-slate-100">
            {isId ? 'Status Sinkronisasi & BI' : 'Synchronization & BI Status'}
          </h3>
          <StatusBadge
            status={isRealtimeConnected ? 'POSTED' : 'OPEN'}
            tone={isRealtimeConnected ? 'success' : 'neutral'}
            label={isRealtimeConnected ? (isId ? 'Tersinkron' : 'Synced') : 'Polling'}
          />
        </div>

        <dl className="space-y-1.5 text-xs">
          <div className="flex items-center justify-between gap-2">
            <dt className="text-slate-500 dark:text-slate-400">
              {isId ? 'Snapshot BI Terakhir' : 'Latest BI Snapshot'}
            </dt>
            <dd className="font-money font-semibold text-slate-800 dark:text-slate-200">
              {lastRefreshedIso
                ? formatDateTime(lastRefreshedIso, locale)
                : isId
                  ? 'Menunggu'
                  : 'Pending'}
            </dd>
          </div>
          <div className="flex items-center justify-between gap-2">
            <dt className="text-slate-500 dark:text-slate-400">
              {isId ? 'Entri Jurnal Draf' : 'Draft Journal Queue'}
            </dt>
            <dd className="font-money font-semibold text-slate-800 dark:text-slate-200">
              {draftJournalCount} {isId ? 'draf' : 'drafts'}
            </dd>
          </div>
          <div className="flex items-center justify-between gap-2">
            <dt className="text-slate-500 dark:text-slate-400">
              {isId ? 'Mata Uang Entitas' : 'Entity Currency'}
            </dt>
            <dd className="font-mono font-semibold text-slate-800 dark:text-slate-200">
              {baseCurrency} ({activeCurrencyCodes.length} {isId ? 'aktif' : 'active'})
            </dd>
          </div>
        </dl>
      </div>
    </aside>
  );
}
