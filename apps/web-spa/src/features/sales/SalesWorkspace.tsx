import { useCallback, useMemo, useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import {
  Edit3,
  PackageCheck,
  Plus,
  RefreshCw,
  ShieldAlert,
  ShoppingBag,
  Truck,
} from 'lucide-react';
import { Button } from '../../components/ui/Button';
import { DomainErrorBoundary } from '../../components/ui/DomainErrorBoundary';
import { KpiCard } from '../../components/ui/KpiCard';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../../components/ui/Tabs';
import { Decimal, formatCurrency } from '../../lib/decimal';
import { hasUserPermission } from '../../lib/permissions';
import { useAuthStore } from '../../store/auth-store';
import { useUiStore } from '../../store/ui-store';
import {
  getSalesOrder,
  listCustomerLookups,
  listDeliveries,
  listSalesItemLookups,
  listSalesOrders,
  listSalesWarehouseLookups,
} from './api';
import { DeliveriesTab } from './DeliveriesTab';
import { formatCodeName, indexById, showApiError } from '../../lib/feature-utils';
import { SalesOrderFormDialog } from './SalesOrderFormDialog';
import { SalesOrdersTab } from './SalesOrdersTab';
import type { SalesOrderDetailRecord, SalesOrderRecord } from './types';

function SalesContent() {
  const { user, activeOrg } = useAuthStore();
  const { locale } = useUiStore();
  const queryClient = useQueryClient();
  const activeOrgId = activeOrg?.id ?? 'default-org';
  const defaultCurrency = activeOrg?.functionalCurrency ?? 'IDR';
  const canWrite = hasUserPermission(user, 'sales:write');

  const [activeTab, setActiveTab] = useState<'orders' | 'deliveries'>('orders');
  const [soPage, setSoPage] = useState(1);
  const [soStatusFilter, setSoStatusFilter] = useState('ALL');
  const [delPage, setDelPage] = useState(1);

  const [soDialogOpen, setSoDialogOpen] = useState(false);
  const [editingSo, setEditingSo] = useState<SalesOrderDetailRecord | null>(null);
  const [loadingEditSoId, setLoadingEditSoId] = useState<string | null>(null);

  // Core Queries
  const salesOrdersQuery = useQuery({
    queryKey: ['sales-orders', activeOrgId, soPage, soStatusFilter],
    queryFn: () => listSalesOrders({ page: soPage, size: 50, status: soStatusFilter }),
  });

  const deliveriesQuery = useQuery({
    queryKey: ['sales-deliveries', activeOrgId, delPage],
    queryFn: () => listDeliveries(delPage, 50),
  });

  // Lookup Queries
  const customersLookupQuery = useQuery({
    queryKey: ['business-partners', 'customers', activeOrgId],
    queryFn: listCustomerLookups,
    staleTime: 60_000,
  });

  const itemsLookupQuery = useQuery({
    queryKey: ['inventory-items', 'lookup', activeOrgId],
    queryFn: listSalesItemLookups,
    staleTime: 60_000,
  });

  const warehousesLookupQuery = useQuery({
    queryKey: ['warehouses', 'lookup', activeOrgId],
    queryFn: listSalesWarehouseLookups,
    staleTime: 60_000,
  });

  const customerMap = useMemo(
    () => indexById(customersLookupQuery.data ?? []),
    [customersLookupQuery.data]
  );
  const itemMap = useMemo(() => indexById(itemsLookupQuery.data ?? []), [itemsLookupQuery.data]);
  const warehouseMap = useMemo(
    () => indexById(warehousesLookupQuery.data ?? []),
    [warehousesLookupQuery.data]
  );

  const formatCustomer = useCallback((id: string) => formatCodeName(customerMap, id), [customerMap]);
  const formatItem = useCallback((id: string) => formatCodeName(itemMap, id), [itemMap]);
  const formatWarehouse = useCallback(
    (id: string) => formatCodeName(warehouseMap, id),
    [warehouseMap]
  );

  const invalidateSales = useCallback(() => {
    void queryClient.invalidateQueries({ queryKey: ['sales-orders'] });
    void queryClient.invalidateQueries({ queryKey: ['sales-deliveries'] });
    void queryClient.invalidateQueries({ queryKey: ['stock-balances'] });
    void queryClient.invalidateQueries({ queryKey: ['reservations'] });
  }, [queryClient]);

  const openCreateSo = () => {
    setEditingSo(null);
    setSoDialogOpen(true);
  };

  const openEditSo = async (so: SalesOrderRecord) => {
    setLoadingEditSoId(so.id);
    try {
      const detail = await getSalesOrder(so.id);
      setEditingSo(detail);
      setSoDialogOpen(true);
    } catch (err) {
      showApiError(err, 'Failed to load sales order lines');
    } finally {
      setLoadingEditSoId(null);
    }
  };

  const rawOrders = useMemo(() => salesOrdersQuery.data?.items ?? [], [salesOrdersQuery.data?.items]);
  const rawDeliveries = useMemo(
    () => deliveriesQuery.data?.items ?? [],
    [deliveriesQuery.data?.items]
  );

  // Exact fixed-point Decimal KPI
  const totalSalesPipeline = useMemo(
    () =>
      Decimal.sum(
        rawOrders.map((o) => o.totalAmount || '0'),
        2
      ).toRawString(),
    [rawOrders]
  );
  const draftCount = rawOrders.filter((o) => o.status === 'Draft').length;
  const confirmedCount = rawOrders.filter((o) => o.status === 'Confirmed').length;

  const customerOptions = useMemo(
    () =>
      (customersLookupQuery.data ?? []).map((c) => ({
        value: c.id,
        label: `${c.code} — ${c.name}`,
        keywords: [c.code, c.name],
      })),
    [customersLookupQuery.data]
  );

  const itemOptions = useMemo(
    () =>
      (itemsLookupQuery.data ?? []).map((i) => ({
        value: i.id,
        label: `${i.code} — ${i.name}`,
        subtitle: i.baseUom,
        keywords: [i.code, i.name, i.baseUom],
      })),
    [itemsLookupQuery.data]
  );

  const warehouseOptions = useMemo(
    () => (warehousesLookupQuery.data ?? []).map((w) => ({ value: w.id, label: `${w.code} — ${w.name}` })),
    [warehousesLookupQuery.data]
  );

  return (
    <div className="space-y-6">
      <header className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="flex items-start gap-3">
          <div className="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl bg-brand-600/10 text-brand-700 dark:bg-brand-500/20 dark:text-brand-300">
            <ShoppingBag className="h-5 w-5" />
          </div>
          <div>
            <div className="flex flex-wrap items-center gap-2">
              <h1 className="text-xl font-bold tracking-tight text-slate-900 dark:text-slate-100">
                Sales &amp; Order Fulfillment
              </h1>
              {!canWrite ? (
                <span className="inline-flex items-center gap-1 rounded-full bg-slate-100 px-2.5 py-0.5 text-[11px] font-medium text-slate-600 dark:bg-slate-800 dark:text-slate-300">
                  <ShieldAlert className="h-3 w-3" /> Read-only
                </span>
              ) : null}
            </div>
            <p className="text-sm text-slate-500 dark:text-slate-400">
              Customer sales orders, order confirmation, inventory allocation, and outbound deliveries.
            </p>
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <Button
            variant="outline"
            size="sm"
            leftIcon={<RefreshCw className="h-3.5 w-3.5" />}
            onClick={invalidateSales}
          >
            Refresh
          </Button>
          {canWrite ? (
            <Button
              variant="primary"
              size="sm"
              leftIcon={<Plus className="h-4 w-4" />}
              onClick={openCreateSo}
            >
              New Sales Order
            </Button>
          ) : null}
        </div>
      </header>

      <div className="grid grid-cols-1 gap-3.5 sm:grid-cols-2 lg:grid-cols-4">
        <KpiCard
          label="Order Book (Page)"
          value={formatCurrency(totalSalesPipeline, defaultCurrency, locale, 2)}
          subtitle={`Total orders: ${salesOrdersQuery.data?.page.totalElements ?? rawOrders.length}`}
          icon={<ShoppingBag className="h-4 w-4" />}
          accent="brand"
          isLoading={salesOrdersQuery.isLoading}
          onClick={() => setActiveTab('orders')}
        />
        <KpiCard
          label="Draft Orders"
          value={String(draftCount)}
          subtitle="Awaiting confirmation"
          icon={<Edit3 className="h-4 w-4" />}
          accent="amber"
          isLoading={salesOrdersQuery.isLoading}
          onClick={() => setActiveTab('orders')}
        />
        <KpiCard
          label="Ready to Deliver"
          value={String(confirmedCount)}
          subtitle="Confirmed customer orders"
          icon={<PackageCheck className="h-4 w-4" />}
          accent="sky"
          isLoading={salesOrdersQuery.isLoading}
          onClick={() => setActiveTab('orders')}
        />
        <KpiCard
          label="Outbound Deliveries"
          value={String(deliveriesQuery.data?.page.totalElements ?? rawDeliveries.length)}
          subtitle="Posted shipments"
          icon={<Truck className="h-4 w-4" />}
          accent="emerald"
          isLoading={deliveriesQuery.isLoading}
          onClick={() => setActiveTab('deliveries')}
        />
      </div>

      <Tabs value={activeTab} onValueChange={(v) => setActiveTab(v as 'orders' | 'deliveries')}>
        <TabsList>
          <TabsTrigger value="orders">
            Sales Orders ({salesOrdersQuery.data?.page.totalElements ?? rawOrders.length})
          </TabsTrigger>
          <TabsTrigger value="deliveries">
            Deliveries ({deliveriesQuery.data?.page.totalElements ?? rawDeliveries.length})
          </TabsTrigger>
        </TabsList>

        <TabsContent value="orders">
          <SalesOrdersTab
            activeOrgId={activeOrgId}
            orders={rawOrders}
            pageMeta={salesOrdersQuery.data?.page}
            page={soPage}
            onPageChange={setSoPage}
            statusFilter={soStatusFilter}
            onStatusFilterChange={setSoStatusFilter}
            isLoading={salesOrdersQuery.isLoading}
            error={salesOrdersQuery.error}
            onRetry={() => void salesOrdersQuery.refetch()}
            canWrite={canWrite}
            locale={locale}
            warehouseOptions={warehouseOptions}
            defaultWarehouseId={(warehousesLookupQuery.data ?? [])[0]?.id ?? ''}
            formatCustomer={formatCustomer}
            formatItem={formatItem}
            loadingEditSoId={loadingEditSoId}
            onEditSo={(so) => void openEditSo(so)}
            onMutated={invalidateSales}
          />
        </TabsContent>

        <TabsContent value="deliveries">
          <DeliveriesTab
            activeOrgId={activeOrgId}
            deliveries={rawDeliveries}
            orders={rawOrders}
            pageMeta={deliveriesQuery.data?.page}
            page={delPage}
            onPageChange={setDelPage}
            isLoading={deliveriesQuery.isLoading}
            error={deliveriesQuery.error}
            onRetry={() => void deliveriesQuery.refetch()}
            locale={locale}
            formatWarehouse={formatWarehouse}
            formatItem={formatItem}
          />
        </TabsContent>
      </Tabs>

      <SalesOrderFormDialog
        open={soDialogOpen}
        onOpenChange={setSoDialogOpen}
        editingSo={editingSo}
        defaultCurrency={defaultCurrency}
        locale={locale}
        customerOptions={customerOptions}
        itemOptions={itemOptions}
        onSaved={() => {
          setSoDialogOpen(false);
          setEditingSo(null);
          invalidateSales();
        }}
      />
    </div>
  );
}

export function SalesWorkspace() {
  const activeOrgId = useAuthStore((s) => s.activeOrg?.id ?? 'default-org');
  return (
    <DomainErrorBoundary resetKey={activeOrgId}>
      <SalesContent />
    </DomainErrorBoundary>
  );
}
