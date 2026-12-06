import { BookOpen, ChevronRight, Coins, FileSpreadsheet, FolderTree } from 'lucide-react';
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
  lastRefreshedIso,
  locale,
  isId,
  onOpenJournalDialog,
  onNavigate,
}: QuickActionsSyncPanelProps) {
  return (
    <aside className="space-y-4">
      <div className="rounded-xl border border-border bg-surface shadow-[var(--shadow-card)] overflow-hidden">
        <div className="flex items-center justify-between border-b border-border bg-surface-alt px-4 py-2.5">
          <h2 className="text-[13px] font-semibold text-ink">
            {isId ? 'Aksi Cepat & Pintasan Modul' : 'Quick Actions & Module Shortcuts'}
          </h2>
          <span className="font-mono text-[10px] text-ink-muted">OVP</span>
        </div>
        <div className="divide-y divide-border-subtle">
          <button
            type="button"
            onClick={() => (canCreateGl ? onOpenJournalDialog() : onNavigate('/journals'))}
            className="flex w-full items-center justify-between gap-3 px-4 py-2.5 text-left transition-colors hover:bg-surface-alt cursor-pointer"
          >
            <div className="flex items-center gap-2.5 min-w-0">
              <span className="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg border border-accent-border bg-accent-soft text-accent">
                <BookOpen className="h-3.5 w-3.5" aria-hidden="true" />
              </span>
              <div className="min-w-0">
                <p className="text-xs font-medium text-ink truncate">
                  {isId ? 'Entri Jurnal GL' : 'GL Journal Entry'}
                </p>
                <p className="text-[11px] text-ink-muted truncate">
                  {isId ? 'Posting jurnal multi-valas' : 'Multi-currency journal posting'}
                </p>
              </div>
            </div>
            <div className="flex items-center gap-1.5 shrink-0">
              <span className="font-mono text-[10px] text-ink-muted">FI-GL</span>
              <ChevronRight className="h-3.5 w-3.5 text-ink-muted" />
            </div>
          </button>

          <button
            type="button"
            onClick={() => onNavigate('/coa')}
            className="flex w-full items-center justify-between gap-3 px-4 py-2.5 text-left transition-colors hover:bg-surface-alt cursor-pointer"
          >
            <div className="flex items-center gap-2.5 min-w-0">
              <span className="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg border border-accent-border bg-accent-soft text-accent">
                <FolderTree className="h-3.5 w-3.5" aria-hidden="true" />
              </span>
              <div className="min-w-0">
                <p className="text-xs font-medium text-ink truncate">
                  {isId ? 'Bagan Akun & Fiskal' : 'Chart of Accounts'}
                </p>
                <p className="text-[11px] text-ink-muted truncate">
                  {isId ? 'Struktur akun & tutup buku' : 'Account tree & fiscal periods'}
                </p>
              </div>
            </div>
            <div className="flex items-center gap-1.5 shrink-0">
              <span className="font-mono text-[10px] text-ink-muted">FI-GL-MD</span>
              <ChevronRight className="h-3.5 w-3.5 text-ink-muted" />
            </div>
          </button>

          <button
            type="button"
            onClick={() => onNavigate('/currency')}
            className="flex w-full items-center justify-between gap-3 px-4 py-2.5 text-left transition-colors hover:bg-surface-alt cursor-pointer"
          >
            <div className="flex items-center gap-2.5 min-w-0">
              <span className="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg border border-accent-border bg-accent-soft text-accent">
                <Coins className="h-3.5 w-3.5" aria-hidden="true" />
              </span>
              <div className="min-w-0">
                <p className="text-xs font-medium text-ink truncate">
                  {isId ? 'Mata Uang & Kurs' : 'Currency & FX Rates'}
                </p>
                <p className="text-[11px] text-ink-muted font-mono truncate">
                  {activeCurrencyCodes.join(', ')}
                </p>
              </div>
            </div>
            <div className="flex items-center gap-1.5 shrink-0">
              <span className="font-mono text-[10px] text-ink-muted">FI-FX</span>
              <ChevronRight className="h-3.5 w-3.5 text-ink-muted" />
            </div>
          </button>

          <button
            type="button"
            onClick={() => onNavigate('/reports')}
            className="flex w-full items-center justify-between gap-3 px-4 py-2.5 text-left transition-colors hover:bg-surface-alt cursor-pointer"
          >
            <div className="flex items-center gap-2.5 min-w-0">
              <span className="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg border border-accent-border bg-accent-soft text-accent">
                <FileSpreadsheet className="h-3.5 w-3.5" aria-hidden="true" />
              </span>
              <div className="min-w-0">
                <p className="text-xs font-medium text-ink truncate">
                  {isId ? 'Laporan BI & Ekspor' : 'BI Reporting & Exports'}
                </p>
                <p className="text-[11px] text-ink-muted truncate">
                  {isId ? 'Neraca, Laba Rugi, Neraca Saldo' : 'Balance Sheet, P&L, Trial Balance'}
                </p>
              </div>
            </div>
            <div className="flex items-center gap-1.5 shrink-0">
          <span className="font-mono text-[10px] text-ink-muted">FIN-REP</span>
              <ChevronRight className="h-3.5 w-3.5 text-ink-muted" />
            </div>
          </button>
        </div>
      </div>

      <div className="rounded-xl border border-border bg-surface shadow-[var(--shadow-card)] overflow-hidden">
        <div className="flex items-center justify-between border-b border-border bg-surface-alt px-4 py-2.5">
          <h3 className="text-[13px] font-semibold text-ink">
            {isId ? 'Status Sinkronisasi & BI' : 'Synchronization & BI Status'}
          </h3>
              <span className="font-mono text-[10px] text-ink-muted">FIN-REP</span>
        </div>

        <dl className="divide-y divide-border-subtle px-4 text-xs">
          <div className="flex items-center justify-between gap-2 py-2.5">
            <dt className="text-ink-muted">
              {isId ? 'Snapshot BI Terakhir' : 'Latest BI Snapshot'}
            </dt>
            <dd className="font-money font-medium text-ink">
              {lastRefreshedIso
                ? formatDateTime(lastRefreshedIso, locale)
                : isId
                  ? 'Menunggu'
                  : 'Pending'}
            </dd>
          </div>
          <div className="flex items-center justify-between gap-2 py-2.5">
            <dt className="text-ink-muted">
              {isId ? 'Entri Jurnal Draf' : 'Draft Journal Queue'}
            </dt>
            <dd className="font-money font-medium text-ink">
              {draftJournalCount} {isId ? 'draf' : 'drafts'}
            </dd>
          </div>
          <div className="flex items-center justify-between gap-2 py-2.5">
            <dt className="text-ink-muted">
              {isId ? 'Mata Uang Entitas' : 'Entity Currency'}
            </dt>
            <dd className="font-money font-medium text-ink">
              {baseCurrency} ({activeCurrencyCodes.length} {isId ? 'aktif' : 'active'})
            </dd>
          </div>
        </dl>
      </div>
    </aside>
  );
}
