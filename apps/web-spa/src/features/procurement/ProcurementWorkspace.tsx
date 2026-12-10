import { useCallback, useMemo, useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import {
  ClipboardCheck,
  Edit3,
  FilePlus2,
  PackageCheck,
  Plus,
  RefreshCw,
  ShieldAlert,
  ShoppingCart,
} from 'lucide-react';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { PageHeader } from '../../components/layout/PageHeader';
import { Button } from '../../components/ui/Button';
import { DomainErrorBoundary } from '../../components/ui/DomainErrorBoundary';
import { KpiCard } from '../../components/ui/KpiCard';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../../components/ui/Tabs';
import { Decimal, formatCurrency, formatDate } from '@/lib/decimal';
import { exportToCsv } from '@/lib/export';
import { formatCodeName, indexById, shortId, showApiError } from '@/lib/feature-utils';
import { hasUserPermission } from '@/lib/permissions';
import { useAuthStore } from '@/store/auth-store';
import { useUiStore } from '@/store/ui-store';
import {
  getPurchaseOrder,
  listGoodsReceipts,
  listProcurementItemLookups,
  listPurchaseOrders,
  listPurchaseRequisitions,
  listVendorLookups,
  listWarehouseLookups,
} from './api';
import { RequisitionFormDialog } from './ProcurementDialogs';
import { GoodsReceiptDetailDrawer } from './ProcurementDrawers';
import { PurchaseOrderFormDialog } from './PurchaseOrderFormDialog';
import { ContractsVendorScoreTab } from './ContractsVendorScoreTab';
import { PurchaseOrdersTab } from './PurchaseOrdersTab';
import { ProcurementRfqTab } from './ProcurementRfqTab';
import { RequisitionsTab } from './RequisitionsTab';
import type { GoodsReceiptRecord, PurchaseOrderDetailRecord, PurchaseOrderRecord } from './types';

function ProcurementContent() {
  const { user, activeOrg } = useAuthStore();
  const { locale } = useUiStore();
  const queryClient = useQueryClient();
  const activeOrgId = activeOrg?.id ?? 'default-org';
  const defaultCurrency = activeOrg?.functionalCurrency ?? 'IDR';
  const canWrite = hasUserPermission(user, 'procurement:write');
  const canApprove = hasUserPermission(user, ['procurement:approve', 'procurement.approve']);

  const [activeTab, setActiveTab] = useState<'orders' | 'requisitions' | 'receipts' | 'rfqs' | 'contracts-score'>('orders');
  const [poPage, setPoPage] = useState(1);
  const [poStatusFilter, setPoStatusFilter] = useState('ALL');
  const [prPage, setPrPage] = useState(1);
  const [prStatusFilter, setPrStatusFilter] = useState('ALL');
  const [grPage, setGrPage] = useState(1);
  const [grSearch, setGrSearch] = useState('');

  const [poDialogOpen, setPoDialogOpen] = useState(false);
  const [editingPo, setEditingPo] = useState<PurchaseOrderDetailRecord | null>(null);
  const [loadingEditPoId, setLoadingEditPoId] = useState<string | null>(null);
  const [prDialogOpen, setPrDialogOpen] = useState(false);
  const [selectedGrId, setSelectedGrId] = useState<string | null>(null);

  // Core procurement-service & lookup queries
  const ordersQuery = useQuery({
    queryKey: ['purchase-orders', activeOrgId, poPage, poStatusFilter],
    queryFn: () => listPurchaseOrders({ page: poPage, size: 50, status: poStatusFilter }),
  });
  const requisitionsQuery = useQuery({
    queryKey: ['purchase-requisitions', activeOrgId, prPage, prStatusFilter],
    queryFn: () => listPurchaseRequisitions({ page: prPage, size: 50, status: prStatusFilter }),
  });
  const receiptsQuery = useQuery({
    queryKey: ['goods-receipts', activeOrgId, grPage],
    queryFn: () => listGoodsReceipts(grPage, 50),
  });
  const vendorsLookupQuery = useQuery({
    queryKey: ['business-partners', 'vendors', activeOrgId],
    queryFn: listVendorLookups,
    staleTime: 60_000,
  });
  const itemsLookupQuery = useQuery({
    queryKey: ['inventory-items', 'lookup', activeOrgId],
    queryFn: listProcurementItemLookups,
    staleTime: 60_000,
  });
  const warehousesLookupQuery = useQuery({
    queryKey: ['warehouses', 'lookup', activeOrgId],
    queryFn: listWarehouseLookups,
    staleTime: 60_000,
  });

  const vendorMap = useMemo(() => indexById(vendorsLookupQuery.data ?? []), [vendorsLookupQuery.data]);
  const itemMap = useMemo(() => indexById(itemsLookupQuery.data ?? []), [itemsLookupQuery.data]);
  const warehouseMap = useMemo(() => indexById(warehousesLookupQuery.data ?? []), [warehousesLookupQuery.data]);

  const formatVendor = useCallback((id: string) => formatCodeName(vendorMap, id), [vendorMap]);
  const formatItem = useCallback((id: string) => formatCodeName(itemMap, id), [itemMap]);
  const formatWarehouse = useCallback((id: string) => formatCodeName(warehouseMap, id), [warehouseMap]);

  const invalidateProcurement = useCallback(() => {
    void queryClient.invalidateQueries({ queryKey: ['purchase-orders'] });
    void queryClient.invalidateQueries({ queryKey: ['purchase-requisitions'] });
    void queryClient.invalidateQueries({ queryKey: ['goods-receipts'] });
    void queryClient.invalidateQueries({ queryKey: ['stock-balances'] });
    void queryClient.invalidateQueries({ queryKey: ['stock-movements'] });
  }, [queryClient]);

  const openCreatePo = () => {
    setEditingPo(null);
    setPoDialogOpen(true);
  };

  const openEditPo = async (po: PurchaseOrderRecord) => {
    setLoadingEditPoId(po.id);
    try {
      setEditingPo(await getPurchaseOrder(po.id));
      setPoDialogOpen(true);
    } catch (err) {
      showApiError(err, 'Failed to load purchase order lines for editing');
    } finally {
      setLoadingEditPoId(null);
    }
  };

  const rawOrders = useMemo(() => ordersQuery.data?.items ?? [], [ordersQuery.data?.items]);
  const rawRequisitions = useMemo(() => requisitionsQuery.data?.items ?? [], [requisitionsQuery.data?.items]);
  const rawReceipts = useMemo(() => receiptsQuery.data?.items ?? [], [receiptsQuery.data?.items]);

  const filteredReceipts = useMemo(() => {
    const q = grSearch.trim().toLowerCase();
    if (!q) return rawReceipts;
    return rawReceipts.filter(
      (gr) =>
        gr.grNo.toLowerCase().includes(q) ||
        formatWarehouse(gr.warehouseId).toLowerCase().includes(q) ||
        gr.purchaseOrderId.toLowerCase().includes(q)
    );
  }, [rawReceipts, grSearch, formatWarehouse]);

  // Exact fixed-point Decimal KPIs
  const totalPoExposure = useMemo(
    () => Decimal.sum(rawOrders.map((po) => po.totalAmount || '0'), 2).toRawString(),
    [rawOrders]
  );
  const draftPoCount = rawOrders.filter((po) => po.status === 'Draft').length;
  const approvedPoCount = rawOrders.filter((po) => po.status === 'Approved').length;

  const vendorOptions = useMemo(
    () =>
      (vendorsLookupQuery.data ?? []).map((v) => ({
        value: v.id,
        label: `${v.code} — ${v.name}`,
        keywords: [v.code, v.name],
      })),
    [vendorsLookupQuery.data]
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
  const approvedPrOptions = useMemo(
    () =>
      rawRequisitions
        .filter((pr) => pr.status === 'Approved')
        .map((pr) => ({ value: pr.id, label: `${pr.prNo} (${pr.status})` })),
    [rawRequisitions]
  );

  const orderById = useMemo(() => indexById(rawOrders), [rawOrders]);

  const grColumns: ColumnDef<GoodsReceiptRecord>[] = [
    {
      header: 'GR Number',
      accessorKey: 'grNo',
      width: '20%',
      cell: (row) => <span className="font-mono font-semibold text-brand-700 dark:text-brand-400">{row.grNo}</span>,
    },
    {
      header: 'Purchase Order',
      accessorKey: 'purchaseOrderId',
      width: '22%',
      cell: (row) => {
        const matched = orderById.get(row.purchaseOrderId);
        return <span className="font-mono text-xs">{matched ? matched.poNo : shortId(row.purchaseOrderId)}</span>;
      },
    },
    {
      header: 'Warehouse',
      accessorKey: 'warehouseId',
      width: '25%',
      cell: (row) => <span>{formatWarehouse(row.warehouseId)}</span>,
    },
    {
      header: 'Receipt Date',
      accessorKey: 'receiptDate',
      width: '16%',
      cell: (row) => <span className="font-mono text-xs">{formatDate(row.receiptDate, locale)}</span>,
    },
    {
      header: 'Status',
      accessorKey: 'status',
      width: '17%',
      cell: (row) => <StatusBadge status="RECEIVED" label={row.status} tone="success" />,
    },
  ];

  return (
    <div className="space-y-6">
      <PageHeader
        breadcrumbs={[{ label: 'MM / PP' }, { label: 'Sourcing & Procurement' }]}
        title="Sourcing & Procurement"
        moduleCode="MM-PUR"
        badges={
          !canWrite && !canApprove ? (
            <span className="inline-flex items-center gap-1 rounded-md border border-border bg-surface-muted px-2 py-0.5 text-xs font-medium text-ink-2">
                  <ShieldAlert className="h-3 w-3" /> Read-only
            </span>
          ) : undefined
        }
        subtitle="Purchase requisitions, supplier purchase orders, approvals, and warehouse receiving."
        actions={
          <>
            <Button
            variant="outline"
            size="sm"
            leftIcon={<RefreshCw className="h-3.5 w-3.5" />}
              onClick={invalidateProcurement}
            >
              Refresh
            </Button>
            {canWrite ? (
              <>
                <Button
            variant="outline"
            size="sm"
                leftIcon={<FilePlus2 className="h-3.5 w-3.5" />}
                  onClick={() => setPrDialogOpen(true)}
                >
                  New Requisition
                </Button>
                <Button
                variant="primary"
            size="sm"
                leftIcon={<Plus className="h-4 w-4" />}
                  onClick={openCreatePo}
                >
                  New Purchase Order
                </Button>
              </>
            ) : null}
          </>
        }
      />

      <div className="grid grid-cols-1 gap-3.5 sm:grid-cols-2 lg:grid-cols-4">
        <KpiCard
          label="PO Value (Page)"
          value={formatCurrency(totalPoExposure, defaultCurrency, locale, 2)}
          subtitle={`Total POs: ${ordersQuery.data?.page.totalElements ?? rawOrders.length}`}
          icon={<ShoppingCart className="h-4 w-4" />}
          accent="brand"
          isLoading={ordersQuery.isLoading}
          onClick={() => setActiveTab('orders')}
        />
        <KpiCard
          label="Draft POs"
          value={String(draftPoCount)}
          subtitle="Pending approval"
          icon={<Edit3 className="h-4 w-4" />}
          accent="amber"
          isLoading={ordersQuery.isLoading}
          onClick={() => setActiveTab('orders')}
        />
        <KpiCard
          label="Ready to Receive"
          value={String(approvedPoCount)}
          subtitle="Approved purchase orders"
          icon={<PackageCheck className="h-4 w-4" />}
          accent="sky"
          isLoading={ordersQuery.isLoading}
          onClick={() => setActiveTab('orders')}
        />
        <KpiCard
          label="Goods Receipts"
          value={String(receiptsQuery.data?.page.totalElements ?? rawReceipts.length)}
          subtitle={`Requisitions: ${requisitionsQuery.data?.page.totalElements ?? rawRequisitions.length}`}
          icon={<ClipboardCheck className="h-4 w-4" />}
          accent="emerald"
          isLoading={receiptsQuery.isLoading}
          onClick={() => setActiveTab('receipts')}
        />
      </div>

      <Tabs
        value={activeTab}
        onValueChange={(v) => setActiveTab(v as 'orders' | 'requisitions' | 'receipts' | 'rfqs')}
      >
        <TabsList>
          <TabsTrigger value="orders">
            Purchase Orders ({ordersQuery.data?.page.totalElements ?? rawOrders.length})
          </TabsTrigger>
          <TabsTrigger value="requisitions">
            Purchase Requisitions ({requisitionsQuery.data?.page.totalElements ?? rawRequisitions.length})
          </TabsTrigger>
          <TabsTrigger value="receipts">
            Goods Receipts ({receiptsQuery.data?.page.totalElements ?? rawReceipts.length})
          </TabsTrigger>
          <TabsTrigger value="rfqs">
            RFQ & Quotes
          </TabsTrigger>
          <TabsTrigger value="contracts-score">
            Contracts & Vendor Score
          </TabsTrigger>
        </TabsList>

        <TabsContent value="orders">
          <PurchaseOrdersTab
            activeOrgId={activeOrgId}
            orders={rawOrders}
            pageMeta={ordersQuery.data?.page}
            page={poPage}
            onPageChange={setPoPage}
            statusFilter={poStatusFilter}
            onStatusFilterChange={setPoStatusFilter}
            isLoading={ordersQuery.isLoading}
            error={ordersQuery.error}
            onRetry={() => void ordersQuery.refetch()}
            canWrite={canWrite}
            canApprove={canApprove}
            locale={locale}
            warehouseOptions={warehouseOptions}
            defaultWarehouseId={(warehousesLookupQuery.data ?? [])[0]?.id ?? ''}
            formatVendor={formatVendor}
            formatItem={formatItem}
            loadingEditPoId={loadingEditPoId}
            onEditPo={(po) => void openEditPo(po)}
            onMutated={invalidateProcurement}
          />
        </TabsContent>

        <TabsContent value="requisitions">
          <RequisitionsTab
            activeOrgId={activeOrgId}
            requisitions={rawRequisitions}
            pageMeta={requisitionsQuery.data?.page}
            page={prPage}
            onPageChange={setPrPage}
            statusFilter={prStatusFilter}
            onStatusFilterChange={setPrStatusFilter}
            isLoading={requisitionsQuery.isLoading}
            error={requisitionsQuery.error}
            onRetry={() => void requisitionsQuery.refetch()}
            canWrite={canWrite}
            canApprove={canApprove}
            locale={locale}
            formatItem={formatItem}
            onMutated={invalidateProcurement}
          />
        </TabsContent>

        <TabsContent value="receipts">
          <VirtualizedTable
            data={filteredReceipts}
            columns={grColumns}
            getRowId={(r) => r.id}
            isLoading={receiptsQuery.isLoading}
            error={receiptsQuery.error}
            onRetry={() => void receiptsQuery.refetch()}
            onRowClick={(row) => setSelectedGrId(row.id)}
            emptyTitle="No Goods Receipts Posted"
            emptyDescription="Approve a Purchase Order and receive goods into a warehouse to generate receipts."
            toolbar={{
              searchValue: grSearch,
              onSearchChange: setGrSearch,
              searchPlaceholder: 'Search GR number or warehouse...',
              onExportCsv: () =>
                exportToCsv(
                  filteredReceipts,
                  [
                    { header: 'GR Number', accessor: (r) => r.grNo },
                    { header: 'Purchase Order ID', accessor: (r) => r.purchaseOrderId },
                    { header: 'Warehouse', accessor: (r) => formatWarehouse(r.warehouseId) },
                    { header: 'Receipt Date', accessor: (r) => r.receiptDate },
                    { header: 'Status', accessor: (r) => r.status },
                  ],
                  'procurement-goods-receipts.csv'
                ),
            }}
            pagination={
              receiptsQuery.data
                ? {
                    page: grPage,
                    size: receiptsQuery.data.page.size || 50,
                    totalElements: receiptsQuery.data.page.totalElements,
                    totalPages: Math.max(receiptsQuery.data.page.totalPages, 1),
                    pageBase: 1,
                    onPageChange: setGrPage,
                  }
                : undefined
            }
          />
        </TabsContent>

        <TabsContent value="rfqs">
          <ProcurementRfqTab
            activeOrgId={activeOrgId}
            canWrite={canWrite}
            defaultCurrency={defaultCurrency}
            locale={locale}
            vendorOptions={vendorOptions}
            itemOptions={itemOptions}
            approvedPrOptions={approvedPrOptions}
            formatVendor={formatVendor}
            formatItem={formatItem}
            onPoCreated={invalidateProcurement}
          />
        </TabsContent>

        <TabsContent value="contracts-score">
          <ContractsVendorScoreTab
            activeOrgId={activeOrgId}
            isActive={activeTab === 'contracts-score'}
            canWrite={canWrite}
            defaultCurrency={defaultCurrency}
            locale={locale}
            vendorOptions={vendorOptions}
            formatVendor={formatVendor}
          />
        </TabsContent>
      </Tabs>

      <PurchaseOrderFormDialog
        open={poDialogOpen}
        onOpenChange={setPoDialogOpen}
        editingPo={editingPo}
        defaultCurrency={defaultCurrency}
        locale={locale}
        vendorOptions={vendorOptions}
        itemOptions={itemOptions}
        approvedPrOptions={approvedPrOptions}
        onSaved={() => {
          setPoDialogOpen(false);
          setEditingPo(null);
          invalidateProcurement();
        }}
      />

      <RequisitionFormDialog
        open={prDialogOpen}
        onOpenChange={setPrDialogOpen}
        itemOptions={itemOptions}
        onCreated={() => {
          setPrDialogOpen(false);
          invalidateProcurement();
        }}
      />

      <GoodsReceiptDetailDrawer
        activeOrgId={activeOrgId}
        selectedGrId={selectedGrId}
        onClose={() => setSelectedGrId(null)}
        locale={locale}
        formatWarehouse={formatWarehouse}
      />
    </div>
  );
}

export function ProcurementWorkspace() {
  const activeOrgId = useAuthStore((s) => s.activeOrg?.id ?? 'default-org');
  return (
    <DomainErrorBoundary resetKey={activeOrgId}>
      <ProcurementContent />
    </DomainErrorBoundary>
  );
}
