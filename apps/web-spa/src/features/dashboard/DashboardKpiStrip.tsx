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
        className="rounded-md border border-border bg-border grid grid-cols-1 gap-px sm:grid-cols-2 xl:grid-cols-4 overflow-hidden"
      >
        <KpiSkeleton className="rounded-none border-0" />
        <KpiSkeleton className="rounded-none border-0" />
        <KpiSkeleton className="rounded-none border-0" />
        <KpiSkeleton className="rounded-none border-0" />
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
      className="rounded-md border border-border bg-border grid grid-cols-1 gap-px sm:grid-cols-2 xl:grid-cols-4 overflow-hidden"
    >
      <KpiCard
        className="rounded-none border-0"
        serviceId="FI-GL"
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
        onClick={() => onNavigate('/journals')}
      />

      <KpiCard
        className="rounded-none border-0"
        serviceId="FI-AP"
        label={isId ? 'Kewajiban & Utang Usaha (FI-AP)' : 'Liabilities & Payables (FI-AP)'}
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
        onClick={() => onNavigate('/ap')}
      />

      <KpiCard
        className="rounded-none border-0"
        serviceId="FI-AR"
        label={isId ? 'Pendapatan & Piutang (FI-AR)' : 'Revenue & Receivables (FI-AR)'}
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
        onClick={() => onNavigate('/ar')}
      />

      <KpiCard
        className="rounded-none border-0"
        serviceId="FI-BL"
        label={isId ? 'Kas, Bank & Persediaan' : 'Cash, Bank & Inventory'}
        value={
          canReadReporting
            ? `${formatNumber(salesInvSummary.totalAvailableQty, 2, locale)} Unit`
            : activeCurrencyCodes.join(' / ')
        }
        badge={`${activeCurrencyCodes.length} ${isId ? 'Valas Aktif' : 'Currencies'}`}
        badgeTone="brand"
        subtitle={`${isId ? 'Fisik' : 'On-Hand'} ${formatNumber(salesInvSummary.totalOnHandQty, 2, locale)} · ${activeCurrencyCodes.slice(0, 3).join('/')}`}
        onClick={() => onNavigate('/treasury')}
      />
    </section>
  );
}
