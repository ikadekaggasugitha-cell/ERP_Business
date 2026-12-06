import { useEffect, useMemo, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Download, FileJson, Printer } from 'lucide-react';
import { Breadcrumbs } from '../../components/ui/Breadcrumbs';
import { Button } from '../../components/ui/Button';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../../components/ui/Tabs';
import { apiClient, unwrapListResponse } from '../../lib/api';
import { triggerPrint } from '../../lib/export';
import { hasUserPermission } from '../../lib/permissions';
import { useAuthStore } from '../../store/auth-store';
import { useUiStore } from '../../store/ui-store';
import type { ListEnvelope } from '../../types';
import { FinancialStatementView } from './FinancialStatementSection';
import { GlSnapshotsTab } from './GlSnapshotsTab';
import { InventoryPositionsTab } from './InventoryPositionsTab';
import {
  exportActiveReportCsv,
  exportActiveReportJson,
  useFinancialStatementQuery,
  type ReportTab,
} from './reports-api';
import type {
  EnrichedTrialBalanceItem,
  GlBalanceSnapshotDto,
  InventoryPositionDto,
  ReportAccountLookupDto,
  ReportFiscalPeriodLookupDto,
  ReportLedgerLookupDto,
  ReportsTrialBalanceDto,
  SalesSummaryDto,
} from './reports-types';
import { SalesSummariesTab } from './SalesSummariesTab';
import { TrialBalanceTab } from './TrialBalanceTab';

export function ReportsWorkspace() {
  const locale = useUiStore((s) => s.locale);
  const isId = locale === 'id';
  const activeOrg = useAuthStore((s) => s.activeOrg);
  const user = useAuthStore((s) => s.user);
  const orgId = activeOrg?.id ?? 'default';
  const baseCurrency = activeOrg?.functionalCurrency || 'IDR';

  const [activeTab, setActiveTab] = useState<ReportTab>('gl-snapshots');
  const [glSearch, setGlSearch] = useState('');
  const [salesSearch, setSalesSearch] = useState('');
  const [salesYearFilter, setSalesYearFilter] = useState('ALL');
  const [invSearch, setInvSearch] = useState('');
  const [invWarehouseFilter, setInvWarehouseFilter] = useState('ALL');
  const [selectedTbLedgerId, setSelectedTbLedgerId] = useState('');
  const [selectedTbPeriodId, setSelectedTbPeriodId] = useState('');
  const [showChartTable, setShowChartTable] = useState(false);

  const canReadReporting = hasUserPermission(user, ['reporting.read', 'reporting:read']);
  const canReadGl = hasUserPermission(user, ['gl:read', 'gl.read', 'gl.*']);
  const canReadCoa = hasUserPermission(user, ['coa:read', 'coa.read', 'coa.*']);

  const glQuery = useQuery({
    queryKey: ['gl-balances', 'reports', orgId],
    enabled: canReadReporting,
    queryFn: async () => {
      const res = await apiClient<ListEnvelope<GlBalanceSnapshotDto> | GlBalanceSnapshotDto[]>(
        '/gl-balance-snapshots',
        { query: { page: 1, size: 100 } }
      );
      return unwrapListResponse(res).items;
    },
  });

  const salesQuery = useQuery({
    queryKey: ['balances', 'sales-summaries', 'reports', orgId],
    enabled: canReadReporting,
    queryFn: async () => {
      const res = await apiClient<ListEnvelope<SalesSummaryDto> | SalesSummaryDto[]>(
        '/sales-summaries',
        { query: { page: 1, size: 100 } }
      );
      return unwrapListResponse(res).items;
    },
  });

  const inventoryQuery = useQuery({
    queryKey: ['balances', 'inventory-positions', 'reports', orgId],
    enabled: canReadReporting,
    queryFn: async () => {
      const res = await apiClient<ListEnvelope<InventoryPositionDto> | InventoryPositionDto[]>(
        '/inventory-positions',
        { query: { page: 1, size: 100 } }
      );
      return unwrapListResponse(res).items;
    },
  });

  const ledgersQuery = useQuery({
    queryKey: ['ledgers', 'reports-lookup', orgId],
    enabled: canReadGl && canReadCoa,
    queryFn: async () => {
      const res = await apiClient<ListEnvelope<ReportLedgerLookupDto> | ReportLedgerLookupDto[]>(
        '/ledgers',
        { query: { page: 1, size: 100 } }
      );
      return unwrapListResponse(res).items;
    },
  });

  const periodsQuery = useQuery({
    queryKey: ['fiscal-periods', 'reports-lookup', orgId],
    enabled: canReadGl && canReadCoa,
    queryFn: async () => {
      const res = await apiClient<
        ListEnvelope<ReportFiscalPeriodLookupDto> | ReportFiscalPeriodLookupDto[]
      >('/fiscal-periods', { query: { page: 1, size: 100 } });
      return unwrapListResponse(res).items;
    },
  });

  const accountsQuery = useQuery({
    queryKey: ['coa-accounts', 'reports-lookup', orgId],
    enabled: canReadGl && canReadCoa,
    queryFn: async () => {
      const res = await apiClient<ListEnvelope<ReportAccountLookupDto> | ReportAccountLookupDto[]>(
        '/accounts',
        { query: { page: 1, size: 100 } }
      );
      return unwrapListResponse(res).items;
    },
  });

  const ledgers = useMemo(() => ledgersQuery.data ?? [], [ledgersQuery.data]);
  const periods = useMemo(() => periodsQuery.data ?? [], [periodsQuery.data]);
  const accounts = useMemo(() => accountsQuery.data ?? [], [accountsQuery.data]);

  useEffect(() => {
    if (!selectedTbLedgerId && ledgers.length > 0) setSelectedTbLedgerId(ledgers[0].id);
  }, [selectedTbLedgerId, ledgers]);

  useEffect(() => {
    if (!selectedTbPeriodId && periods.length > 0) {
      const openPeriod =
        periods.find((p) => p.status.trim().toUpperCase() === 'OPEN') ?? periods[0];
      setSelectedTbPeriodId(openPeriod.id);
    }
  }, [selectedTbPeriodId, periods]);

  const incomeStatementQuery = useFinancialStatementQuery(
    orgId,
    'income-statement',
    canReadReporting && activeTab === 'income-statement'
  );
  const balanceSheetQuery = useFinancialStatementQuery(
    orgId,
    'balance-sheet',
    canReadReporting && activeTab === 'balance-sheet'
  );
  const cashFlowQuery = useFinancialStatementQuery(
    orgId,
    'cash-flow',
    canReadReporting && activeTab === 'cash-flow'
  );

  const trialBalanceQuery = useQuery({
    queryKey: ['gl-balances', 'reports-tb', orgId, selectedTbLedgerId, selectedTbPeriodId],
    enabled: canReadGl && Boolean(selectedTbLedgerId && selectedTbPeriodId),
    queryFn: async () => {
      const res = await apiClient<ListEnvelope<ReportsTrialBalanceDto> | ReportsTrialBalanceDto[]>(
        '/trial-balance',
        {
          query: new URLSearchParams({
            ledgerId: selectedTbLedgerId,
            fiscalPeriodId: selectedTbPeriodId,
            page: '1',
            size: '100',
          }),
        }
      );
      return unwrapListResponse(res).items;
    },
  });

  const glRows = useMemo(() => {
    const raw = glQuery.data ?? [];
    const term = glSearch.trim().toLowerCase();
    if (!term) return raw;
    return raw.filter(
      (r) =>
        r.accountCode.toLowerCase().includes(term) ||
        r.fiscalPeriodId.toLowerCase().includes(term)
    );
  }, [glQuery.data, glSearch]);

  const rawSalesRows = useMemo(() => salesQuery.data ?? [], [salesQuery.data]);
  const salesRows = useMemo(() => {
    const term = salesSearch.trim().toLowerCase();
    return rawSalesRows.filter((r) => {
      if (salesYearFilter !== 'ALL' && String(r.periodYear) !== salesYearFilter) return false;
      if (!term) return true;
      return r.customerId.toLowerCase().includes(term);
    });
  }, [rawSalesRows, salesSearch, salesYearFilter]);

  const rawInventoryRows = useMemo(() => inventoryQuery.data ?? [], [inventoryQuery.data]);
  const inventoryRows = useMemo(() => {
    const term = invSearch.trim().toLowerCase();
    return rawInventoryRows.filter((r) => {
      if (invWarehouseFilter !== 'ALL' && r.warehouseCode !== invWarehouseFilter) return false;
      if (!term) return true;
      return (
        r.itemCode.toLowerCase().includes(term) ||
        r.warehouseCode.toLowerCase().includes(term)
      );
    });
  }, [rawInventoryRows, invSearch, invWarehouseFilter]);

  const accountsById = useMemo(() => {
    const map = new Map<string, ReportAccountLookupDto>();
    for (const acc of accounts) map.set(acc.id, acc);
    return map;
  }, [accounts]);

  const enrichedTbRows: EnrichedTrialBalanceItem[] = useMemo(
    () =>
      (trialBalanceQuery.data ?? []).map((row) => {
        const acc = accountsById.get(row.accountId);
        return {
          ...row,
          accountCode: acc?.code ?? row.accountId.slice(0, 8),
          accountName: acc?.name ?? (isId ? 'Akun Tidak Ditemukan' : 'Unknown Account'),
          accountType: acc?.accountType ?? '—',
        };
      }),
    [trialBalanceQuery.data, accountsById, isId]
  );

  const exportPayload = { activeTab, glRows, salesRows, inventoryRows, enrichedTbRows };
  const handleExportActiveCsv = () => exportActiveReportCsv(exportPayload);
  const handleExportActiveJson = () => exportActiveReportJson(exportPayload);

  return (
    <div className="space-y-6">
      <header className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <Breadcrumbs
            items={[{ label: isId ? 'Laporan Keuangan & BI' : 'BI Financial Reporting' }]}
          />
          <div className="mt-2 flex flex-wrap items-center gap-2.5">
            <h1 className="text-2xl font-bold tracking-tight text-slate-900 dark:text-slate-100">
              {isId ? 'Portal Pelaporan Keuangan & BI' : 'BI Financial Reporting Portal'}
            </h1>
            <StatusBadge status="REPORTED" label="reporting.erp.example" dot={false} />
          </div>
          <p className="mt-1 text-sm text-slate-500 dark:text-slate-400">
            {isId
              ? 'Snapshot Buku Besar, ringkasan penjualan, posisi persediaan gudang, serta neraca saldo siap ekspor.'
              : 'GL balance snapshots, sales summaries, warehouse inventory positions, and exportable trial balance.'}
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2 print:hidden">
          <Button
            variant="outline"
            size="sm"
            leftIcon={<Download className="h-3.5 w-3.5" />}
            onClick={handleExportActiveCsv}
          >
            {isId ? 'Ekspor CSV' : 'Export CSV'}
          </Button>
          <Button
            variant="outline"
            size="sm"
            leftIcon={<FileJson className="h-3.5 w-3.5" />}
            onClick={handleExportActiveJson}
          >
            {isId ? 'Ekspor JSON' : 'Export JSON'}
          </Button>
          <Button
            variant="outline"
            size="sm"
            leftIcon={<Printer className="h-3.5 w-3.5" />}
            onClick={() => triggerPrint()}
          >
            {isId ? 'Cetak' : 'Print'}
          </Button>
        </div>
      </header>

      <Tabs value={activeTab} onValueChange={(v) => setActiveTab(v as ReportTab)}>
        <TabsList>
          <TabsTrigger value="gl-snapshots">
            {isId ? 'Snapshot Saldo GL' : 'GL Balance Snapshots'}
          </TabsTrigger>
          <TabsTrigger value="sales-summaries">
            {isId ? 'Ringkasan Penjualan' : 'Sales Summaries'}
          </TabsTrigger>
          <TabsTrigger value="inventory-positions">
            {isId ? 'Posisi Persediaan' : 'Inventory Positions'}
          </TabsTrigger>
          <TabsTrigger value="trial-balance">
            {isId ? 'Neraca Saldo' : 'Trial Balance'}
          </TabsTrigger>
          <TabsTrigger value="income-statement">
            {isId ? 'Laba Rugi (P&L)' : 'Income Statement (P&L)'}
          </TabsTrigger>
          <TabsTrigger value="balance-sheet">
            {isId ? 'Neraca' : 'Balance Sheet'}
          </TabsTrigger>
          <TabsTrigger value="cash-flow">
            {isId ? 'Arus Kas' : 'Cash Flow'}
          </TabsTrigger>
        </TabsList>

        <TabsContent value="gl-snapshots" className="space-y-4 min-h-[560px]">
          <GlSnapshotsTab
            canReadReporting={canReadReporting}
            rows={glRows}
            isLoading={glQuery.isLoading}
            error={glQuery.error}
            onRetry={() => void glQuery.refetch()}
            search={glSearch}
            onSearchChange={setGlSearch}
            showChartTable={showChartTable}
            onToggleChartTable={() => setShowChartTable((p) => !p)}
            onExportCsv={handleExportActiveCsv}
            baseCurrency={baseCurrency}
            locale={locale}
            isId={isId}
          />
        </TabsContent>

        <TabsContent value="sales-summaries" className="space-y-4 min-h-[560px]">
          <SalesSummariesTab
            canReadReporting={canReadReporting}
            rawRows={rawSalesRows}
            rows={salesRows}
            isLoading={salesQuery.isLoading}
            error={salesQuery.error}
            onRetry={() => void salesQuery.refetch()}
            search={salesSearch}
            onSearchChange={setSalesSearch}
            yearFilter={salesYearFilter}
            onYearFilterChange={setSalesYearFilter}
            showChartTable={showChartTable}
            onToggleChartTable={() => setShowChartTable((p) => !p)}
            onExportCsv={handleExportActiveCsv}
            baseCurrency={baseCurrency}
            locale={locale}
            isId={isId}
          />
        </TabsContent>

        <TabsContent value="inventory-positions" className="space-y-4 min-h-[560px]">
          <InventoryPositionsTab
            canReadReporting={canReadReporting}
            rawRows={rawInventoryRows}
            rows={inventoryRows}
            isLoading={inventoryQuery.isLoading}
            error={inventoryQuery.error}
            onRetry={() => void inventoryQuery.refetch()}
            search={invSearch}
            onSearchChange={setInvSearch}
            warehouseFilter={invWarehouseFilter}
            onWarehouseFilterChange={setInvWarehouseFilter}
            showChartTable={showChartTable}
            onToggleChartTable={() => setShowChartTable((p) => !p)}
            onExportCsv={handleExportActiveCsv}
            locale={locale}
            isId={isId}
          />
        </TabsContent>

        <TabsContent value="trial-balance" className="space-y-4 min-h-[560px]">
          <TrialBalanceTab
            canReadGl={canReadGl}
            ledgers={ledgers}
            periods={periods}
            selectedLedgerId={selectedTbLedgerId}
            onSelectLedgerId={setSelectedTbLedgerId}
            selectedPeriodId={selectedTbPeriodId}
            onSelectPeriodId={setSelectedTbPeriodId}
            rows={enrichedTbRows}
            isLoading={trialBalanceQuery.isLoading}
            error={trialBalanceQuery.error}
            onRetry={() => void trialBalanceQuery.refetch()}
            onExportCsv={handleExportActiveCsv}
            baseCurrency={baseCurrency}
            locale={locale}
            isId={isId}
          />
        </TabsContent>

        <TabsContent value="income-statement" className="space-y-4 min-h-[560px]">
          <FinancialStatementView
            canReadReporting={canReadReporting}
            kind="income-statement"
            title={isId ? 'Laporan Laba Rugi (P&L)' : 'Income Statement (P&L)'}
            data={incomeStatementQuery.data}
            isLoading={incomeStatementQuery.isLoading}
            error={incomeStatementQuery.error}
            onRetry={() => void incomeStatementQuery.refetch()}
            fallbackCurrency={baseCurrency}
            locale={locale}
            isId={isId}
          />
        </TabsContent>

        <TabsContent value="balance-sheet" className="space-y-4 min-h-[560px]">
          <FinancialStatementView
            canReadReporting={canReadReporting}
            kind="balance-sheet"
            title={isId ? 'Laporan Posisi Keuangan (Neraca)' : 'Balance Sheet'}
            data={balanceSheetQuery.data}
            isLoading={balanceSheetQuery.isLoading}
            error={balanceSheetQuery.error}
            onRetry={() => void balanceSheetQuery.refetch()}
            fallbackCurrency={baseCurrency}
            locale={locale}
            isId={isId}
          />
        </TabsContent>

        <TabsContent value="cash-flow" className="space-y-4 min-h-[560px]">
          <FinancialStatementView
            canReadReporting={canReadReporting}
            kind="cash-flow"
            title={isId ? 'Laporan Arus Kas' : 'Cash Flow Statement'}
            data={cashFlowQuery.data}
            isLoading={cashFlowQuery.isLoading}
            error={cashFlowQuery.error}
            onRetry={() => void cashFlowQuery.refetch()}
            fallbackCurrency={baseCurrency}
            locale={locale}
            isId={isId}
          />
        </TabsContent>
      </Tabs>
    </div>
  );
}
