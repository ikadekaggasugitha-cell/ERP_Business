import { useMemo, useState } from 'react';
import { useNavigate } from '@tanstack/react-router';
import { useQuery } from '@tanstack/react-query';
import { Coins, Plus, RefreshCw } from 'lucide-react';
import { Breadcrumbs } from '../../components/ui/Breadcrumbs';
import { Button } from '../../components/ui/Button';
import { apiClient, unwrapListResponse } from '../../lib/api';
import { hasUserPermission } from '../../lib/permissions';
import { cn } from '../../lib/utils';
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

type MeshState = 'ok' | 'syncing' | 'error' | 'restricted' | 'polling';

function resolveQueryMeshState(
  enabled: boolean,
  isFetching: boolean,
  hasError: boolean
): MeshState {
  if (!enabled) return 'restricted';
  if (hasError) return 'error';
  if (isFetching) return 'syncing';
  return 'ok';
}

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

  const serviceMesh: Array<{
    code: string;
    label: string;
    state: MeshState;
    to?: string;
  }> = [
    {
      code: 'BC-GW',
      label: 'Event Bus',
      state: isRealtimeConnected ? 'ok' : 'polling',
    },
    {
      code: 'FIN-REP',
      label: isId ? 'Analitik & Laporan' : 'Financial Analytics',
      state: resolveQueryMeshState(canReadReporting, isReportingLoading, Boolean(reportingError)),
      to: '/reports',
    },
    {
      code: 'FI-GL',
      label: isId ? 'Buku Besar' : 'General Ledger',
      state: resolveQueryMeshState(
        canReadGl,
        journalsQuery.isFetching,
        Boolean(journalsQuery.error)
      ),
      to: '/journals',
    },
    {
      code: 'BC-WF',
      label: isId ? 'Alur Persetujuan' : 'Workflows',
      state: resolveQueryMeshState(
        canReadWorkflow,
        workflowTasksQuery.isFetching,
        Boolean(workflowTasksQuery.error)
      ),
      to: '/workflow',
    },
    {
      code: 'FI-FX',
      label: isId ? 'Mata Uang & Kurs' : 'Currency & FX',
      state: resolveQueryMeshState(
        canReadCurrencies,
        currenciesQuery.isFetching,
        Boolean(currenciesQuery.error)
      ),
      to: '/currency',
    },
  ];

  const meshStateLabel = (state: MeshState) => {
    switch (state) {
      case 'ok':
        return isId ? 'Aktif' : 'Online';
      case 'syncing':
        return isId ? 'Sinkron' : 'Syncing';
      case 'error':
        return 'Error';
      case 'restricted':
        return isId ? 'Terbatas' : 'Restricted';
      case 'polling':
        return 'Polling';
    }
  };

  return (
    <div className="space-y-4">
      {/* Control-Plane Header */}
      <header className="flex flex-col gap-3 border-b border-border pb-3.5 lg:flex-row lg:items-end lg:justify-between">
        <div className="min-w-0">
          <Breadcrumbs items={[{ label: isId ? 'Ringkasan Eksekutif' : 'Overview Dashboard' }]} />
          <div className="mt-1 flex flex-wrap items-center gap-2">
            <h1 className="text-lg sm:text-xl font-semibold tracking-tight text-ink">
              {isId ? 'Ringkasan Eksekutif' : 'Overview Dashboard'}
            </h1>
            {activeOrg ? (
              <span className="inline-flex items-center gap-1.5 whitespace-nowrap shrink-0 rounded-[3px] border border-border bg-surface-alt px-2 py-0.5 text-[11px] font-mono text-ink-2">
                <span>{activeOrg.code}</span>
                <span className="text-ink-muted">{baseCurrency}</span>
              </span>
            ) : null}
          </div>
          <p className="mt-0.5 text-xs text-ink-muted truncate">
            {isId
              ? 'Ikhtisar keuangan konsolidasi & antrean persetujuan layanan'
              : 'Consolidated financial overview & active service approval queue'}
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-1.5 shrink-0">
          <div className="inline-flex h-8 items-center gap-1.5 rounded border border-border bg-surface px-2.5 text-xs">
            <Coins className="h-3.5 w-3.5 text-ink-muted shrink-0" aria-hidden="true" />
            <span className="text-ink-muted">{isId ? 'Valas:' : 'CCY:'}</span>
            <span className="font-mono font-medium text-ink">
              {activeCurrencyCodes.join(', ')}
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

      {/* Live Microservice Mesh Strip */}
      <section
        aria-label={isId ? 'Status layanan mikro' : 'Microservice runtime status'}
        className="rounded-md border border-border bg-surface flex items-stretch divide-x divide-border overflow-x-auto no-scrollbar"
      >
        {serviceMesh.map((svc) => {
          const content = (
            <div className="flex items-center justify-between gap-3 px-3 py-2 min-w-[152px] sm:min-w-0 flex-1">
              <div className="flex items-center gap-2 min-w-0">
                <span
                  className={cn(
                    'h-1.5 w-1.5 rounded-full shrink-0',
                    svc.state === 'ok' && 'bg-ok',
                    svc.state === 'syncing' && 'bg-cool',
                    svc.state === 'error' && 'bg-bad',
                    (svc.state === 'polling' || svc.state === 'restricted') && 'bg-ink-muted'
                  )}
                  aria-hidden="true"
                />
                <span className="font-mono text-[11px] font-medium text-ink shrink-0">
                  {svc.code}
                </span>
                <span className="text-xs text-ink-muted truncate">{svc.label}</span>
              </div>
              <span
                className={cn(
                  'text-[11px] font-medium shrink-0',
                  svc.state === 'ok' && 'text-ok',
                  svc.state === 'syncing' && 'text-cool',
                  svc.state === 'error' && 'text-bad',
                  (svc.state === 'polling' || svc.state === 'restricted') && 'text-ink-muted'
                )}
              >
                {meshStateLabel(svc.state)}
              </span>
            </div>
          );

          if (!svc.to) {
            return (
              <div key={svc.code} className="flex-1 flex">
                {content}
              </div>
            );
          }

          return (
            <button
              key={svc.code}
              type="button"
              onClick={() => handleNavigate(svc.to!)}
              className="flex-1 flex text-left hover:bg-surface-alt cursor-pointer transition-colors"
            >
              {content}
            </button>
          );
        })}
      </section>

      {/* Band 2: 4-Cell Hairline Ledger KPI Strip */}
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

      {/* Band 3: Asymmetric 12-Column Operational Workspace */}
      <div className="grid grid-cols-1 gap-4 xl:grid-cols-12 items-start">
        <div className="xl:col-span-8 space-y-4">
          <section className="grid grid-cols-1 gap-4 lg:grid-cols-2">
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

          <PendingApprovalsPanel
            canReadWorkflow={canReadWorkflow}
            pendingTasks={pendingTasks}
            isLoading={workflowTasksQuery.isLoading}
            error={workflowTasksQuery.error}
            onRetry={() => void workflowTasksQuery.refetch()}
            isId={isId}
          />
        </div>

        <div className="xl:col-span-4">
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
        </div>
      </div>

      <JournalFormDialog open={journalFormOpen} onOpenChange={setJournalFormOpen} />
    </div>
  );
}
