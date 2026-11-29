import { BookOpen, Landmark, Receipt, TrendingUp } from 'lucide-react';
import { ErrorState } from '../../components/ui/ErrorState';
import { KpiCard } from '../../components/ui/KpiCard';
import { KpiSkeleton } from '../../components/ui/Skeleton';
import { formatCurrency, formatNumber } from '../../lib/decimal';
import type { GlDashboardSummary, SalesInventorySummary } from './dashboard-utils';

export interface DashboardKpiStripProps {
  isLoading: boolean;
  error: unknown;
  onRetry: () => void;
  canReadReporting: boolean;
  canReadGl: boolean;
  canReadWorkflow: boolean;
  glSummary: GlDashboardSummary;
  salesInvSummary: SalesInventorySummary;
  journalStats: { total: number; draftCount: number };
  pendingTasksCount: number;
  activeCurrencyCodes: string[];
  baseCurrency: string;
  locale: 'id' | 'en';
  isId: boolean;
  onNavigate: (to: string) => void;
}

export function DashboardKpiStrip({
  isLoading,
  error,
  onRetry,
  canReadReporting,
  canReadGl,
  canReadWorkflow,
  glSummary,
  salesInvSummary,
  journalStats,
  pendingTasksCount,
  activeCurrencyCodes,
  baseCurrency,
  locale,
  isId,
  onNavigate,
}: DashboardKpiStripProps) {
  if (isLoading) {
    return (
      <section
        aria-label={isId ? 'Memuat indikator utama' : 'Loading key metrics'}
        className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4"
      >
        <KpiSkeleton />
        <KpiSkeleton />
        <KpiSkeleton />
        <KpiSkeleton />
      </section>
    );
  }

  if (error) {
    return (
      <ErrorState
        error={error}
        title={
          isId
            ? 'Gagal Memuat Snapshot BI Dashboard'
            : 'Failed to Load Dashboard BI Snapshots'
        }
        onRetry={onRetry}
      />
    );
  }

  return (
    <section
      aria-label={isId ? 'Indikator kinerja keuangan' : 'Financial key metrics'}
      className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4"
    >
      <KpiCard
        label={isId ? 'Total Aset Buku Besar (GL)' : 'GL Total Assets'}
        value={
          canReadReporting
            ? formatCurrency(glSummary.assetsTotal, baseCurrency, locale)
            : isId
              ? 'Akses Dibatasi'
              : 'Restricted'
        }
        badge={
          canReadGl
            ? `${journalStats.total} ${isId ? 'Jurnal' : 'Journals'}`
            : `${glSummary.snapshotCount} ${isId ? 'Akun' : 'Accounts'}`
        }
        badgeTone="info"
        subtitle={
          canReadGl
            ? `${journalStats.draftCount} ${isId ? 'draf aktif' : 'active drafts'}`
            : undefined
        }
        accent="brand"
        icon={<BookOpen className="h-4 w-4" />}
        onClick={() => onNavigate('/journals')}
      />

      <KpiCard
        label={isId ? 'Kewajiban & Hutang (AP)' : 'Liabilities & Payables (AP)'}
        value={
          canReadReporting
            ? formatCurrency(glSummary.liabilitiesTotal, baseCurrency, locale)
            : isId
              ? 'Akses Dibatasi'
              : 'Restricted'
        }
        badge={
          canReadWorkflow
            ? `${pendingTasksCount} ${isId ? 'Tertunda' : 'Pending'}`
            : isId
              ? 'Modul AP'
              : 'AP Module'
        }
        badgeTone={pendingTasksCount > 0 ? 'warning' : 'neutral'}
        subtitle={
          canReadReporting
            ? `${isId ? 'Ekuitas' : 'Equity'} ${formatCurrency(glSummary.equityTotal, baseCurrency, locale)}`
            : isId
              ? 'Membutuhkan izin reporting.read'
              : 'Requires reporting.read'
        }
        accent="amber"
        icon={<Receipt className="h-4 w-4" />}
        onClick={() => onNavigate('/ap')}
      />

      <KpiCard
        label={isId ? 'Pendapatan & Piutang (AR)' : 'Revenue & Receivables (AR)'}
        value={
          canReadReporting
            ? formatCurrency(salesInvSummary.totalSalesAmount, baseCurrency, locale)
            : isId
              ? 'Akses Dibatasi'
              : 'Restricted'
        }
        badge={`${salesInvSummary.totalOrders} ${isId ? 'Pesanan' : 'Orders'}`}
        badgeTone="success"
        subtitle={`${isId ? 'Laba GL' : 'GL Margin'} ${formatCurrency(glSummary.netOperatingMargin, baseCurrency, locale)}`}
        accent="emerald"
        icon={<TrendingUp className="h-4 w-4" />}
        onClick={() => onNavigate('/ar')}
      />

      <KpiCard
        label={isId ? 'Kas, Valas & Persediaan' : 'Treasury, FX & Inventory'}
        value={
          canReadReporting
            ? `${formatNumber(salesInvSummary.totalAvailableQty, 2, locale)} Unit`
            : activeCurrencyCodes.join(' / ')
        }
        badge={`${activeCurrencyCodes.length} ${isId ? 'Valas Aktif' : 'Currencies'}`}
        badgeTone="brand"
        subtitle={`${isId ? 'Fisik' : 'On-Hand'} ${formatNumber(salesInvSummary.totalOnHandQty, 2, locale)} · ${activeCurrencyCodes.slice(0, 3).join('/')}`}
        accent="sky"
        icon={<Landmark className="h-4 w-4" />}
        onClick={() => onNavigate('/treasury')}
      />
    </section>
  );
}
