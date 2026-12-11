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
import { PageHeader } from '../../components/layout/PageHeader';
import { Button } from '../../components/ui/Button';
import { DomainErrorBoundary } from '../../components/ui/DomainErrorBoundary';
import { KpiCard } from '../../components/ui/KpiCard';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../../components/ui/Tabs';
import { toast } from 'sonner';
import { Decimal, formatCurrency } from '../../lib/decimal';
import { hasUserPermission } from '../../lib/permissions';
import { useBarcodeScanner } from '../../lib/use-barcode-scanner';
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
import { FreightOrdersTab } from './FreightOrdersTab';
import { SalesReturnsAatpTab } from './SalesReturnsAatpTab';
import { formatCodeName, indexById, showApiError } from '../../lib/feature-utils';
import { PricingConditionsTab } from './PricingConditionsTab';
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

  const [activeTab, setActiveTab] = useState<'orders' | 'deliveries' | 'pricing' | 'freight' | 'returns-aatp'>('orders');
  const [soPage, setSoPage] = useState(1);
  const [soStatusFilter, setSoStatusFilter] = useState('ALL');
  const [soSearch, setSoSearch] = useState('');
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

  useBarcodeScanner((code) => {
    const needle = code.toLowerCase();
    const matchedOrder = rawOrders.find(
      (o) => o.id.toLowerCase() === needle || o.soNo.toLowerCase() === needle
    );
    if (matchedOrder) {
      setSoSearch(matchedOrder.soNo);
      toast.info(`Sales Order matched: ${matchedOrder.soNo}`);
      return;
    }
    const matchedItem = (itemsLookupQuery.data ?? []).find(
      (it) =>
        it.id.toLowerCase() === needle ||
        it.code.toLowerCase() === needle ||
        it.name.toLowerCase().includes(needle)
    );
    setSoSearch(matchedItem ? matchedItem.code : code);
    toast.info(matchedItem ? `Barcode SKU matched: ${matchedItem.code}` : `Barcode scanned: ${code}`);
  });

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
      <PageHeader
        breadcrumbs={[{ label: 'SD / CX' }, { label: 'Sales & Distribution' }]}
        title="Sales & Distribution"
        moduleCode="SD"
        badges={
          !canWrite ? (
            <span className="inline-flex items-center gap-1 rounded-md border border-border bg-surface-muted px-2 py-0.5 text-xs font-medium text-ink-2">
                  <ShieldAlert className="h-3 w-3" /> Read-only
            </span>
          ) : undefined
        }
        subtitle="Customer sales orders, order confirmation, inventory allocation, and outbound deliveries."
        actions={
          <>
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
          </>
        }
      />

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

      <Tabs value={activeTab} onValueChange={(v) => setActiveTab(v as 'orders' | 'deliveries' | 'pricing' | 'freight' | 'returns-aatp')}>
        <TabsList>
          <TabsTrigger value="orders">
            Sales Orders ({salesOrdersQuery.data?.page.totalElements ?? rawOrders.length})
          </TabsTrigger>
          <TabsTrigger value="deliveries">
            Deliveries ({deliveriesQuery.data?.page.totalElements ?? rawDeliveries.length})
          </TabsTrigger>
          <TabsTrigger value="pricing">Pricing Conditions</TabsTrigger>
          <TabsTrigger value="freight">Freight Orders (TM)</TabsTrigger>
          <TabsTrigger value="returns-aatp">Returns (RMA) & aATP</TabsTrigger>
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
            search={soSearch}
            onSearchChange={setSoSearch}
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

        <TabsContent value="pricing">
          <PricingConditionsTab canWrite={canWrite} locale={locale} />
        </TabsContent>

        <TabsContent value="freight">
          <FreightOrdersTab
            activeOrgId={activeOrgId}
            isActive={activeTab === 'freight'}
            canWrite={canWrite}
            locale={locale}
            defaultCurrency={defaultCurrency}
            defaultWarehouseId={(warehousesLookupQuery.data ?? [])[0]?.id ?? ''}
            deliveries={rawDeliveries}
            warehouseOptions={warehouseOptions}
            onMutated={invalidateSales}
          />
        </TabsContent>

        <TabsContent value="returns-aatp">
          <SalesReturnsAatpTab
            activeOrgId={activeOrgId}
            isActive={activeTab === 'returns-aatp'}
            canWrite={canWrite}
            locale={locale}
            defaultCurrency={defaultCurrency}
            orders={rawOrders}
            customerOptions={customerOptions}
            formatCustomer={formatCustomer}
            onMutated={invalidateSales}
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
