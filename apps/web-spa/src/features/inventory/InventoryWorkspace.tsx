import { useCallback, useMemo, useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import {
  ArrowLeftRight,
  Boxes,
  ClipboardList,
  PackageCheck,
  Plus,
  RefreshCw,
  ShieldAlert,
  Warehouse,
} from 'lucide-react';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { PageHeader } from '../../components/layout/PageHeader';
import { Button } from '../../components/ui/Button';
import { DomainErrorBoundary } from '../../components/ui/DomainErrorBoundary';
import { KpiCard } from '../../components/ui/KpiCard';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../../components/ui/Tabs';
import { toast } from 'sonner';
import { Decimal, formatCurrency, formatNumber, multiplyDecimals } from '@/lib/decimal';
import { formatCodeName, indexById } from '@/lib/feature-utils';
import { hasUserPermission } from '@/lib/permissions';
import { useBarcodeScanner } from '@/lib/use-barcode-scanner';
import { useAuthStore } from '@/store/auth-store';
import { useUiStore } from '@/store/ui-store';
import {
  listInventoryItemLookups,
  listReservations,
  listStockBalances,
  listStockMovements,
  listWarehouses,
} from './api';
import { CreateReservationDialog } from './ReservationDialogs';
import { EwmBinsBatchesTab } from './EwmBinsBatchesTab';
import { PhysicalInventoryTab } from './PhysicalInventoryTab';
import { QualityInspectionTab } from './QualityInspectionTab';
import { ReservationsTab } from './ReservationsTab';
import { RfScannerTab } from './RfScannerTab';
import { StockBalancesTab } from './StockBalancesTab';
import { StockMovementDialog } from './StockMovementDialog';
import { StockMovementsTab } from './StockMovementsTab';
import type { WarehouseRecord } from './types';
import { CreateWarehouseDialog } from './WarehouseDialog';

function InventoryContent() {
  const { user, activeOrg } = useAuthStore();
  const { locale } = useUiStore();
  const queryClient = useQueryClient();
  const activeOrgId = activeOrg?.id ?? 'default-org';
  const currencyCode = activeOrg?.functionalCurrency ?? 'IDR';
  const canWrite = hasUserPermission(user, 'inventory:write');

  const [activeTab, setActiveTab] = useState<
    'balances' | 'warehouses' | 'movements' | 'reservations' | 'opname' | 'ewm-bins' | 'qm-lots' | 'rf-scanner'
  >('balances');

  // Pagination & server-side filters
  const [balancePage, setBalancePage] = useState(1);
  const [balanceWarehouseFilter, setBalanceWarehouseFilter] = useState('ALL');
  const [balanceItemFilter, setBalanceItemFilter] = useState('');
  const [warehousePage, setWarehousePage] = useState(1);
  const [warehouseSearch, setWarehouseSearch] = useState('');
  const [movementPage, setMovementPage] = useState(1);
  const [movementWarehouseFilter, setMovementWarehouseFilter] = useState('ALL');
  const [reservationPage, setReservationPage] = useState(1);

  // Header-triggered dialog state
  const [warehouseDialogOpen, setWarehouseDialogOpen] = useState(false);
  const [movementDialogOpen, setMovementDialogOpen] = useState(false);
  const [reservationDialogOpen, setReservationDialogOpen] = useState(false);

  // Core inventory-service queries (fail loudly with ErrorState, zero silent mocks)
  const balancesQuery = useQuery({
    queryKey: ['stock-balances', activeOrgId, balancePage, balanceWarehouseFilter, balanceItemFilter],
    queryFn: () =>
      listStockBalances({
        page: balancePage,
        size: 50,
        warehouseId: balanceWarehouseFilter,
        itemId: balanceItemFilter || undefined,
      }),
  });
  const warehousesQuery = useQuery({
    queryKey: ['warehouses', activeOrgId, warehousePage],
    queryFn: () => listWarehouses(warehousePage, 100),
  });
  const movementsQuery = useQuery({
    queryKey: ['stock-movements', activeOrgId, movementPage, movementWarehouseFilter],
    queryFn: () => listStockMovements({ page: movementPage, size: 50, warehouseId: movementWarehouseFilter }),
  });
  const reservationsQuery = useQuery({
    queryKey: ['reservations', activeOrgId, reservationPage],
    queryFn: () => listReservations(reservationPage, 50),
  });
  const itemLookupQuery = useQuery({
    queryKey: ['inventory-items', 'lookup', activeOrgId],
    queryFn: listInventoryItemLookups,
    staleTime: 60_000,
  });

  const rawBalances = useMemo(() => balancesQuery.data?.items ?? [], [balancesQuery.data?.items]);
  const rawWarehouses = useMemo(() => warehousesQuery.data?.items ?? [], [warehousesQuery.data?.items]);
  const rawMovements = useMemo(() => movementsQuery.data?.items ?? [], [movementsQuery.data?.items]);
  const rawReservations = useMemo(() => reservationsQuery.data?.items ?? [], [reservationsQuery.data?.items]);

  const warehouseMap = useMemo(() => indexById(rawWarehouses), [rawWarehouses]);
  const itemMap = useMemo(() => indexById(itemLookupQuery.data ?? []), [itemLookupQuery.data]);
  const formatWarehouseLabel = useCallback((whId: string) => formatCodeName(warehouseMap, whId), [warehouseMap]);
  const formatItemLabel = useCallback((itemId: string) => formatCodeName(itemMap, itemId), [itemMap]);

  useBarcodeScanner(
    (code) => {
      const needle = code.toLowerCase();
      if (activeTab === 'warehouses') {
        setWarehouseSearch(code);
        toast.info(`Filter warehouse: ${code}`);
        return;
      }
      const matchedItem = (itemLookupQuery.data ?? []).find(
        (it) =>
          it.id.toLowerCase() === needle ||
          it.code.toLowerCase() === needle ||
          it.name.toLowerCase().includes(needle)
      );
      if (matchedItem) {
        setBalanceItemFilter(matchedItem.id);
        setBalancePage(1);
        toast.info(`Stock filtered for ${matchedItem.code}`);
      } else {
        toast.info(`Scanned barcode: ${code}`);
      }
    },
    activeTab !== 'rf-scanner'
  );

  const invalidateInventory = useCallback(() => {
    void queryClient.invalidateQueries({ queryKey: ['stock-balances'] });
    void queryClient.invalidateQueries({ queryKey: ['warehouses'] });
    void queryClient.invalidateQueries({ queryKey: ['stock-movements'] });
    void queryClient.invalidateQueries({ queryKey: ['reservations'] });
  }, [queryClient]);

  const filteredWarehouses = useMemo(() => {
    const q = warehouseSearch.trim().toLowerCase();
    if (!q) return rawWarehouses;
    return rawWarehouses.filter((w) => w.code.toLowerCase().includes(q) || w.name.toLowerCase().includes(q));
  }, [rawWarehouses, warehouseSearch]);

  // Exact fixed-point Decimal KPIs
  const totalValuation = useMemo(() => {
    const lineValues = rawBalances.map((row) => multiplyDecimals(row.onHandQty || '0', row.avgCost || '0', 4));
    return Decimal.sum(lineValues, 2).toRawString();
  }, [rawBalances]);
  const totalOnHandUnits = useMemo(
    () => Decimal.sum(rawBalances.map((r) => r.onHandQty || '0'), 2).toRawString(),
    [rawBalances]
  );
  const activeReservationsCount = rawReservations.filter((r) => r.status === 'Reserved').length;

  const warehouseSelectOptions = useMemo(
    () => rawWarehouses.map((w) => ({ value: w.id, label: `${w.code} — ${w.name}` })),
    [rawWarehouses]
  );
  const itemComboboxOptions = useMemo(
    () =>
      (itemLookupQuery.data ?? []).map((i) => ({
        value: i.id,
        label: `${i.code} — ${i.name}`,
        subtitle: `${i.itemType.toUpperCase()} · ${i.baseUom}`,
        keywords: [i.code, i.name, i.baseUom],
      })),
    [itemLookupQuery.data]
  );

  const warehouseColumns: ColumnDef<WarehouseRecord>[] = [
    {
      header: 'Code',
      accessorKey: 'code',
      width: '22%',
      cell: (row) => <span className="font-mono font-semibold text-brand-700 dark:text-brand-400">{row.code}</span>,
    },
    {
      header: 'Warehouse Name',
      accessorKey: 'name',
      width: '44%',
      cell: (row) => <span className="font-medium">{row.name}</span>,
    },
    {
      header: 'Organization Ref',
      accessorKey: 'organizationRefId',
      width: '24%',
      cell: (row) => <span className="font-mono text-xs text-ink-muted">{row.organizationRefId}</span>,
    },
    {
      header: 'Version',
      accessorKey: 'rowVersion',
      width: '10%',
      align: 'center',
      cell: (row) => <span className="font-mono text-xs text-ink-muted">v{row.rowVersion}</span>,
    },
  ];

  const defaultWarehouseId = rawWarehouses[0]?.id ?? '';

  return (
    <div className="space-y-6">
      <PageHeader
        breadcrumbs={[{ label: 'MM / PP' }, { label: 'Inventory Management' }]}
        title="Inventory Management"
        moduleCode="MM-IM"
        badges={
          !canWrite ? (
            <span className="inline-flex items-center gap-1 rounded-md border border-border bg-surface-muted px-2 py-0.5 text-xs font-medium text-ink-2">
                  <ShieldAlert className="h-3 w-3" /> Read-only
            </span>
          ) : undefined
        }
        subtitle="Real-time stock balances, multi-warehouse locations, stock movements, and allocations."
        actions={
          <>
            <Button
            variant="outline"
            size="sm"
            leftIcon={<RefreshCw className="h-3.5 w-3.5" />}
              onClick={invalidateInventory}
            >
              Refresh
            </Button>
            {canWrite ? (
              <>
                <Button
            variant="outline"
            size="sm"
                leftIcon={<Warehouse className="h-3.5 w-3.5" />}
                  onClick={() => setWarehouseDialogOpen(true)}
                >
                  New Warehouse
                </Button>
                <Button
            variant="outline"
            size="sm"
                leftIcon={<ClipboardList className="h-3.5 w-3.5" />}
                  onClick={() => setReservationDialogOpen(true)}
                >
                  New Reservation
                </Button>
                <Button
                variant="primary"
            size="sm"
                leftIcon={<Plus className="h-4 w-4" />}
                  onClick={() => setMovementDialogOpen(true)}
                >
                  Record Movement
                </Button>
              </>
            ) : null}
          </>
        }
      />

      <div className="grid grid-cols-1 gap-3.5 sm:grid-cols-2 lg:grid-cols-4">
        <KpiCard
          label="Inventory Valuation"
          value={formatCurrency(totalValuation, currencyCode, locale, 2)}
          subtitle={`On-hand qty: ${formatNumber(totalOnHandUnits, 2, locale)} units`}
          icon={<Boxes className="h-4 w-4" />}
          accent="brand"
          isLoading={balancesQuery.isLoading}
          onClick={() => setActiveTab('balances')}
        />
        <KpiCard
          label="Active Warehouses"
          value={String(warehousesQuery.data?.page.totalElements ?? rawWarehouses.length)}
          subtitle="Storage locations"
          icon={<Warehouse className="h-4 w-4" />}
          accent="sky"
          isLoading={warehousesQuery.isLoading}
          onClick={() => setActiveTab('warehouses')}
        />
        <KpiCard
          label="Stock Movements"
          value={String(movementsQuery.data?.page.totalElements ?? rawMovements.length)}
          subtitle="Receipts, issues & adjustments"
          icon={<ArrowLeftRight className="h-4 w-4" />}
          accent="emerald"
          isLoading={movementsQuery.isLoading}
          onClick={() => setActiveTab('movements')}
        />
        <KpiCard
          label="Open Reservations"
          value={String(activeReservationsCount)}
          subtitle={`Total records: ${reservationsQuery.data?.page.totalElements ?? rawReservations.length}`}
          icon={<PackageCheck className="h-4 w-4" />}
          accent="amber"
          isLoading={reservationsQuery.isLoading}
          onClick={() => setActiveTab('reservations')}
        />
      </div>

      <Tabs
        value={activeTab}
        onValueChange={(v) =>
          setActiveTab(
            v as
              | 'balances'
              | 'warehouses'
              | 'movements'
              | 'reservations'
              | 'opname'
              | 'ewm-bins'
              | 'qm-lots'
              | 'rf-scanner'
          )
        }
      >
        <TabsList>
          <TabsTrigger value="balances">
            Stock Balances ({balancesQuery.data?.page.totalElements ?? rawBalances.length})
          </TabsTrigger>
          <TabsTrigger value="warehouses">
            Warehouses ({warehousesQuery.data?.page.totalElements ?? rawWarehouses.length})
          </TabsTrigger>
          <TabsTrigger value="movements">
            Stock Movements ({movementsQuery.data?.page.totalElements ?? rawMovements.length})
          </TabsTrigger>
          <TabsTrigger value="reservations">
            Reservations ({reservationsQuery.data?.page.totalElements ?? rawReservations.length})
          </TabsTrigger>
          <TabsTrigger value="opname">
            Stock Opname
          </TabsTrigger>
          <TabsTrigger value="ewm-bins">
            Storage Bins & Batches (EWM)
          </TabsTrigger>
          <TabsTrigger value="qm-lots">
            Quality Inspection (QM)
          </TabsTrigger>
          <TabsTrigger value="rf-scanner">
            RF / Barcode Scanner
          </TabsTrigger>
        </TabsList>

        <TabsContent value="balances">
          <StockBalancesTab
            balances={rawBalances}
            pageMeta={balancesQuery.data?.page}
            page={balancePage}
            onPageChange={setBalancePage}
            warehouseFilter={balanceWarehouseFilter}
            onWarehouseFilterChange={setBalanceWarehouseFilter}
            itemFilter={balanceItemFilter}
            onItemFilterChange={setBalanceItemFilter}
            isLoading={balancesQuery.isLoading}
            error={balancesQuery.error}
            onRetry={() => void balancesQuery.refetch()}
            currencyCode={currencyCode}
            locale={locale}
            itemMap={itemMap}
            warehouseSelectOptions={warehouseSelectOptions}
            itemComboboxOptions={itemComboboxOptions}
            formatWarehouseLabel={formatWarehouseLabel}
            formatItemLabel={formatItemLabel}
          />
        </TabsContent>

        <TabsContent value="warehouses">
          <VirtualizedTable
            data={filteredWarehouses}
            columns={warehouseColumns}
            getRowId={(r) => r.id}
            isLoading={warehousesQuery.isLoading}
            error={warehousesQuery.error}
            onRetry={() => void warehousesQuery.refetch()}
            emptyTitle="No Warehouses Configured"
            emptyDescription="Create a warehouse location before receiving or issuing inventory."
            toolbar={{
              searchValue: warehouseSearch,
              onSearchChange: setWarehouseSearch,
              searchPlaceholder: 'Search warehouse code or name...',
              actions: canWrite ? (
                <Button
                variant="primary"
            size="sm"
                  leftIcon={<Plus className="h-3.5 w-3.5" />}
                  onClick={() => setWarehouseDialogOpen(true)}
                >
                  Create Warehouse
                </Button>
              ) : undefined,
            }}
            pagination={
              warehousesQuery.data
                ? {
                    page: warehousePage,
                    size: warehousesQuery.data.page.size || 100,
                    totalElements: warehousesQuery.data.page.totalElements,
                    totalPages: Math.max(warehousesQuery.data.page.totalPages, 1),
                    pageBase: 1,
                    onPageChange: setWarehousePage,
                  }
                : undefined
            }
          />
        </TabsContent>

        <TabsContent value="movements">
          <StockMovementsTab
            movements={rawMovements}
            pageMeta={movementsQuery.data?.page}
            page={movementPage}
            onPageChange={setMovementPage}
            warehouseFilter={movementWarehouseFilter}
            onWarehouseFilterChange={setMovementWarehouseFilter}
            isLoading={movementsQuery.isLoading}
            error={movementsQuery.error}
            onRetry={() => void movementsQuery.refetch()}
            locale={locale}
            warehouseSelectOptions={warehouseSelectOptions}
            formatWarehouseLabel={formatWarehouseLabel}
            formatItemLabel={formatItemLabel}
          />
        </TabsContent>

        <TabsContent value="reservations">
          <ReservationsTab
            reservations={rawReservations}
            pageMeta={reservationsQuery.data?.page}
            page={reservationPage}
            onPageChange={setReservationPage}
            isLoading={reservationsQuery.isLoading}
            error={reservationsQuery.error}
            onRetry={() => void reservationsQuery.refetch()}
            canWrite={canWrite}
            locale={locale}
            formatWarehouseLabel={formatWarehouseLabel}
            formatItemLabel={formatItemLabel}
            onMutated={invalidateInventory}
          />
        </TabsContent>

        <TabsContent value="opname">
          <PhysicalInventoryTab
            activeOrgId={activeOrgId}
            canWrite={canWrite}
            locale={locale}
            defaultWarehouseId={defaultWarehouseId}
            warehouseSelectOptions={warehouseSelectOptions}
            formatWarehouseLabel={formatWarehouseLabel}
            formatItemLabel={formatItemLabel}
            onPosted={invalidateInventory}
          />
        </TabsContent>

        <TabsContent value="ewm-bins">
          <EwmBinsBatchesTab
            activeOrgId={activeOrgId}
            isActive={activeTab === 'ewm-bins'}
            canWrite={canWrite}
            locale={locale}
            defaultWarehouseId={defaultWarehouseId}
            warehouseSelectOptions={warehouseSelectOptions}
            itemComboboxOptions={itemComboboxOptions}
            formatWarehouseLabel={formatWarehouseLabel}
            formatItemLabel={formatItemLabel}
          />
        </TabsContent>

        <TabsContent value="qm-lots">
          <QualityInspectionTab
            activeOrgId={activeOrgId}
            isActive={activeTab === 'qm-lots'}
            canWrite={canWrite}
            locale={locale}
            defaultWarehouseId={defaultWarehouseId}
            warehouseSelectOptions={warehouseSelectOptions}
            itemComboboxOptions={itemComboboxOptions}
            formatWarehouseLabel={formatWarehouseLabel}
            formatItemLabel={formatItemLabel}
          />
        </TabsContent>

        <TabsContent value="rf-scanner">
          <RfScannerTab
            canWrite={canWrite}
            locale={locale}
            defaultWarehouseId={defaultWarehouseId}
            warehouseSelectOptions={warehouseSelectOptions}
            itemComboboxOptions={itemComboboxOptions}
            onPosted={invalidateInventory}
          />
        </TabsContent>
      </Tabs>

      <CreateWarehouseDialog
        open={warehouseDialogOpen}
        onOpenChange={setWarehouseDialogOpen}
        organizationRefId={activeOrg?.id}
        onCreated={() => {
          setWarehouseDialogOpen(false);
          invalidateInventory();
        }}
      />

      <StockMovementDialog
        open={movementDialogOpen}
        onOpenChange={setMovementDialogOpen}
        currencyCode={currencyCode}
        defaultWarehouseId={defaultWarehouseId}
        warehouseSelectOptions={warehouseSelectOptions}
        itemComboboxOptions={itemComboboxOptions}
        onRecorded={() => {
          setMovementDialogOpen(false);
          invalidateInventory();
        }}
      />

      <CreateReservationDialog
        open={reservationDialogOpen}
        onOpenChange={setReservationDialogOpen}
        defaultWarehouseId={defaultWarehouseId}
        warehouseSelectOptions={warehouseSelectOptions}
        itemComboboxOptions={itemComboboxOptions}
        onCreated={() => {
          setReservationDialogOpen(false);
          invalidateInventory();
        }}
      />
    </div>
  );
}

export function InventoryWorkspace() {
  const activeOrgId = useAuthStore((s) => s.activeOrg?.id ?? 'default-org');
  return (
    <DomainErrorBoundary resetKey={activeOrgId}>
      <InventoryContent />
    </DomainErrorBoundary>
  );
}
