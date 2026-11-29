import { useMemo, useState } from 'react';
import { useNavigate } from '@tanstack/react-router';
import { useQuery } from '@tanstack/react-query';
import { Activity, Coins, Plus, RefreshCw } from 'lucide-react';
import { Breadcrumbs } from '../../components/ui/Breadcrumbs';
import { Button } from '../../components/ui/Button';
import { apiClient, unwrapListResponse } from '../../lib/api';
import { hasUserPermission } from '../../lib/permissions';
import { useAuthStore } from '../../store/auth-store';
import { useUiStore } from '../../store/ui-store';
import type { ListEnvelope } from '../../types';
import { JournalFormDialog } from '../journals/JournalFormDialog';
import { DashboardKpiStrip } from './DashboardKpiStrip';
import {
  pickLatestTimestamp,
  summarizeGlSnapshots,
  summarizeSalesAndInventory,
  type DashboardCurrencyDto,
  type DashboardJournalSummaryDto,
  type GlBalanceSnapshotDto,
  type InventoryPositionDto,
  type SalesSummaryDto,
  type WorkflowTaskDto,
} from './dashboard-utils';
import { GlBalanceChartPanel } from './GlBalanceChartPanel';
import { PendingApprovalsPanel } from './PendingApprovalsPanel';
import { QuickActionsSyncPanel } from './QuickActionsSyncPanel';
import { SalesInventoryChartPanel } from './SalesInventoryChartPanel';

export function DashboardWorkspace() {
  const navigate = useNavigate();
  const locale = useUiStore((s) => s.locale);
  const isRealtimeConnected = useUiStore((s) => s.isRealtimeConnected);
  const activeOrg = useAuthStore((s) => s.activeOrg);
  const user = useAuthStore((s) => s.user);
  const orgId = activeOrg?.id ?? 'default';
  const baseCurrency = activeOrg?.functionalCurrency || 'IDR';
  const isId = locale === 'id';

  const [showGlTable, setShowGlTable] = useState(false);
  const [showOpsTable, setShowOpsTable] = useState(false);
  const [opsChartMode, setOpsChartMode] = useState<'sales' | 'inventory'>('sales');
  const [journalFormOpen, setJournalFormOpen] = useState(false);

  const canReadReporting = hasUserPermission(user, ['reporting.read', 'reporting:read']);
  const canReadGl = hasUserPermission(user, ['gl:read', 'gl.read', 'gl.*']);
  const canCreateGl = hasUserPermission(user, ['gl:create', 'gl.create', 'gl.*']);
  const canReadWorkflow = hasUserPermission(user, ['workflow:read', 'workflow.read', 'workflow.*']);
  const canReadCurrencies = hasUserPermission(user, ['currency:read', 'currency.read', 'currency.*']);

  const glSnapshotQuery = useQuery({
    queryKey: ['gl-balances', 'dashboard', orgId],
    enabled: canReadReporting,
    queryFn: async () => {
      const res = await apiClient<ListEnvelope<GlBalanceSnapshotDto> | GlBalanceSnapshotDto[]>(
        '/gl-balance-snapshots',
        { query: { page: 1, size: 100 } }
      );
      return unwrapListResponse(res);
    },
  });

  const salesSummaryQuery = useQuery({
    queryKey: ['balances', 'sales-summaries', 'dashboard', orgId],
    enabled: canReadReporting,
    queryFn: async () => {
      const res = await apiClient<ListEnvelope<SalesSummaryDto> | SalesSummaryDto[]>(
        '/sales-summaries',
        { query: { page: 1, size: 100 } }
      );
      return unwrapListResponse(res);
    },
  });

  const inventoryPositionQuery = useQuery({
    queryKey: ['balances', 'inventory-positions', 'dashboard', orgId],
    enabled: canReadReporting,
    queryFn: async () => {
      const res = await apiClient<ListEnvelope<InventoryPositionDto> | InventoryPositionDto[]>(
        '/inventory-positions',
        { query: { page: 1, size: 100 } }
      );
      return unwrapListResponse(res);
    },
  });

  const journalsQuery = useQuery({
    queryKey: ['journals', 'dashboard', orgId],
    enabled: canReadGl,
    queryFn: async () => {
      const res = await apiClient<
        ListEnvelope<DashboardJournalSummaryDto> | DashboardJournalSummaryDto[]
      >('/journal-entries', { query: { page: 1, size: 25 } });
      return unwrapListResponse(res);
    },
  });

  const workflowTasksQuery = useQuery({
    queryKey: ['approvals', 'dashboard', orgId],
    enabled: canReadWorkflow,
    queryFn: async () => {
      const res = await apiClient<ListEnvelope<WorkflowTaskDto> | WorkflowTaskDto[]>(
        '/workflow-tasks',
        { query: new URLSearchParams({ status: 'PENDING', page: '1', size: '10' }) }
      );
      return unwrapListResponse(res);
    },
  });

  const currenciesQuery = useQuery({
    queryKey: ['currencies', 'dashboard', orgId],
    enabled: canReadCurrencies,
    queryFn: async () => {
      const res = await apiClient<ListEnvelope<DashboardCurrencyDto> | DashboardCurrencyDto[]>(
        '/currencies',
        { query: new URLSearchParams({ isActive: 'true', page: '1', size: '20' }) }
      );
      return unwrapListResponse(res);
    },
  });

  const glSummary = useMemo(
    () => summarizeGlSnapshots(glSnapshotQuery.data?.items ?? []),
    [glSnapshotQuery.data?.items]
  );

  const salesInvSummary = useMemo(
    () =>
      summarizeSalesAndInventory(
        salesSummaryQuery.data?.items ?? [],
        inventoryPositionQuery.data?.items ?? []
      ),
    [salesSummaryQuery.data?.items, inventoryPositionQuery.data?.items]
  );

  const activeCurrencyCodes = useMemo(() => {
    const rows = currenciesQuery.data?.items ?? [];
    if (rows.length === 0) return [baseCurrency];
    return rows.slice(0, 4).map((c) => c.code);
  }, [currenciesQuery.data?.items, baseCurrency]);

  const journalStats = useMemo(() => {
    const items = journalsQuery.data?.items ?? [];
    const total = journalsQuery.data?.page.totalElements ?? items.length;
    const draftCount = items.filter((j) => j.status.trim().toUpperCase() === 'DRAFT').length;
    return { total, draftCount };
  }, [journalsQuery.data]);

  const pendingTasks = workflowTasksQuery.data?.items ?? [];
  const lastRefreshedIso = pickLatestTimestamp([
    glSummary.lastRefreshedAt,
    salesInvSummary.lastRefreshedAt,
  ]);

  const isReportingLoading =
    canReadReporting &&
    (glSnapshotQuery.isLoading ||
      salesSummaryQuery.isLoading ||
      inventoryPositionQuery.isLoading);

  const reportingError =
    glSnapshotQuery.error ?? salesSummaryQuery.error ?? inventoryPositionQuery.error;

  const isRefreshing =
    glSnapshotQuery.isFetching ||
    salesSummaryQuery.isFetching ||
    inventoryPositionQuery.isFetching ||
    journalsQuery.isFetching ||
    workflowTasksQuery.isFetching;

  const handleRefreshAll = () => {
    if (canReadReporting) {
      void glSnapshotQuery.refetch();
      void salesSummaryQuery.refetch();
      void inventoryPositionQuery.refetch();
    }
    if (canReadGl) void journalsQuery.refetch();
    if (canReadWorkflow) void workflowTasksQuery.refetch();
    if (canReadCurrencies) void currenciesQuery.refetch();
  };

  const handleNavigate = (to: string) => {
    void navigate({ to: to as never });
  };

  return (
    <div className="space-y-5">
      <header className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <Breadcrumbs items={[{ label: isId ? 'Dashboard Eksekutif' : 'Executive Dashboard' }]} />
          <div className="mt-1.5 flex flex-wrap items-center gap-2.5">
            <h1 className="text-2xl font-bold tracking-tight text-slate-900 dark:text-slate-100">
              {isId ? 'Dashboard Eksekutif' : 'Executive Dashboard'}
            </h1>
            <span
              className={`inline-flex items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-[11px] font-semibold ${
                isRealtimeConnected
                  ? 'border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-800/70 dark:bg-emerald-950/50 dark:text-emerald-300'
                  : 'border-border bg-surface-muted text-slate-600 dark:text-slate-300'
              }`}
            >
              <Activity className="h-3 w-3" aria-hidden="true" />
              {isRealtimeConnected
                ? isId
                  ? 'SSE Real-time Aktif'
                  : 'SSE Live'
                : isId
                  ? 'Mode Polling API'
                  : 'API Polling'}
            </span>
          </div>
          <p className="mt-1 text-xs sm:text-sm text-slate-500 dark:text-slate-400">
            {isId
              ? 'Ikhtisar keuangan konsolidasi & persetujuan operasional'
              : 'Consolidated financial overview & pending approvals'}{' '}
            ·{' '}
            <span className="font-medium text-slate-700 dark:text-slate-300">
              {activeOrg ? `${activeOrg.code} — ${activeOrg.name}` : 'Enterprise ERP'}
            </span>{' '}
            ·{' '}
            <span className="font-mono font-semibold text-slate-700 dark:text-slate-200">
              {baseCurrency}
            </span>
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <div className="inline-flex h-8 items-center gap-1.5 rounded-lg border border-border bg-surface px-2.5 text-xs shadow-2xs">
            <Coins className="h-3.5 w-3.5 text-brand-600 dark:text-brand-400 shrink-0" aria-hidden="true" />
            <span className="text-slate-500 dark:text-slate-400">
              {isId ? 'Valas:' : 'CCY:'}
            </span>
            <span className="font-mono font-semibold text-slate-800 dark:text-slate-200">
              {activeCurrencyCodes.join(' · ')}
            </span>
          </div>

          <Button
            variant="outline"
            size="sm"
            onClick={handleRefreshAll}
            isLoading={isRefreshing}
            leftIcon={<RefreshCw className="h-3.5 w-3.5" />}
          >
            {isId ? 'Segarkan Data' : 'Refresh'}
          </Button>

          {canCreateGl ? (
            <Button
              variant="primary"
              size="sm"
              leftIcon={<Plus className="h-3.5 w-3.5" />}
              onClick={() => setJournalFormOpen(true)}
            >
              {isId ? 'Buat Jurnal' : 'New Journal'}
            </Button>
          ) : null}
        </div>
      </header>

      <DashboardKpiStrip
        isLoading={isReportingLoading}
        error={reportingError}
        onRetry={handleRefreshAll}
        canReadReporting={canReadReporting}
        canReadGl={canReadGl}
        canReadWorkflow={canReadWorkflow}
        glSummary={glSummary}
        salesInvSummary={salesInvSummary}
        journalStats={journalStats}
        pendingTasksCount={pendingTasks.length}
        activeCurrencyCodes={activeCurrencyCodes}
        baseCurrency={baseCurrency}
        locale={locale}
        isId={isId}
        onNavigate={handleNavigate}
      />

      <section className="grid grid-cols-1 gap-5 lg:grid-cols-2">
        <GlBalanceChartPanel
          glSummary={glSummary}
          isLoading={isReportingLoading}
          canReadReporting={canReadReporting}
          showTable={showGlTable}
          onToggleTable={() => setShowGlTable((prev) => !prev)}
          onOpenJournals={() => handleNavigate('/journals')}
          baseCurrency={baseCurrency}
          locale={locale}
          isId={isId}
        />

        <SalesInventoryChartPanel
          salesInvSummary={salesInvSummary}
          isLoading={isReportingLoading}
          canReadReporting={canReadReporting}
          opsChartMode={opsChartMode}
          onOpsChartModeChange={setOpsChartMode}
          showTable={showOpsTable}
          onToggleTable={() => setShowOpsTable((prev) => !prev)}
          baseCurrency={baseCurrency}
          locale={locale}
          isId={isId}
        />
      </section>

      <section className="grid grid-cols-1 gap-5 lg:grid-cols-3">
        <PendingApprovalsPanel
          canReadWorkflow={canReadWorkflow}
          pendingTasks={pendingTasks}
          isLoading={workflowTasksQuery.isLoading}
          error={workflowTasksQuery.error}
          onRetry={() => void workflowTasksQuery.refetch()}
          isId={isId}
        />

        <QuickActionsSyncPanel
          canCreateGl={canCreateGl}
          activeCurrencyCodes={activeCurrencyCodes}
          baseCurrency={baseCurrency}
          draftJournalCount={journalStats.draftCount}
          isRealtimeConnected={isRealtimeConnected}
          lastRefreshedIso={lastRefreshedIso}
          locale={locale}
          isId={isId}
          onOpenJournalDialog={() => setJournalFormOpen(true)}
          onNavigate={handleNavigate}
        />
      </section>

      <JournalFormDialog open={journalFormOpen} onOpenChange={setJournalFormOpen} />
    </div>
  );
}
