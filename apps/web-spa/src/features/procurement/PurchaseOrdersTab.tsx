import { useMemo, useState } from 'react';
import { useMutation } from '@tanstack/react-query';
import { Edit3, PackageCheck, Trash2 } from 'lucide-react';
import { toast } from 'sonner';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { Button } from '../../components/ui/Button';
import { Select, type SelectOption } from '../../components/ui/Select';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { formatCurrency, formatDate } from '../../lib/decimal';
import { exportToCsv } from '@/lib/export';
import { showApiError } from '@/lib/feature-utils';
import type { PageMeta } from '@/types';
import { approvePurchaseOrder } from './api';
import { PO_STATUS_TONE } from './helpers';
import { DeletePurchaseOrderDialog, ReceiveGoodsDialog } from './ProcurementDialogs';
import { PurchaseOrderDetailDrawer } from './ProcurementDrawers';
import type { PurchaseOrderRecord } from './types';

export interface PurchaseOrdersTabProps {
  activeOrgId: string;
  orders: PurchaseOrderRecord[];
  pageMeta?: PageMeta;
  page: number;
  onPageChange: (page: number) => void;
  statusFilter: string;
  onStatusFilterChange: (status: string) => void;
  isLoading: boolean;
  error: unknown;
  onRetry: () => void;
  canWrite: boolean;
  canApprove: boolean;
  locale: 'id' | 'en';
  warehouseOptions: SelectOption[];
  defaultWarehouseId: string;
  formatVendor: (id: string) => string;
  formatItem: (id: string) => string;
  loadingEditPoId: string | null;
  onEditPo: (po: PurchaseOrderRecord) => void;
  onMutated: () => void;
}

export function PurchaseOrdersTab({
  activeOrgId,
  orders,
  pageMeta,
  page,
  onPageChange,
  statusFilter,
  onStatusFilterChange,
  isLoading,
  error,
  onRetry,
  canWrite,
  canApprove,
  locale,
  warehouseOptions,
  defaultWarehouseId,
  formatVendor,
  formatItem,
  loadingEditPoId,
  onEditPo,
  onMutated,
}: PurchaseOrdersTabProps) {
  const [search, setSearch] = useState('');
  const [selectedPoId, setSelectedPoId] = useState<string | null>(null);
  const [deletingPo, setDeletingPo] = useState<PurchaseOrderRecord | null>(null);
  const [receivingPo, setReceivingPo] = useState<PurchaseOrderRecord | null>(null);

  const approvePoMutation = useMutation({
    mutationFn: (po: PurchaseOrderRecord) => approvePurchaseOrder(po.id, po.rowVersion),
    onSuccess: (updated) => {
      toast.success(`Purchase order ${updated.poNo} approved`);
      onMutated();
    },
    onError: (err) => showApiError(err, 'Failed to approve purchase order'),
  });

  const filteredOrders = useMemo(() => {
    const q = search.trim().toLowerCase();
    if (!q) return orders;
    return orders.filter(
      (po) =>
        po.poNo.toLowerCase().includes(q) ||
        formatVendor(po.vendorId).toLowerCase().includes(q) ||
        po.status.toLowerCase().includes(q)
    );
  }, [orders, search, formatVendor]);

  const columns: ColumnDef<PurchaseOrderRecord>[] = [
    {
      header: 'PO Number',
      accessorKey: 'poNo',
      width: '15%',
      cell: (row) => (
        <span className="font-mono font-semibold text-brand-700 dark:text-brand-400">
          {row.poNo}
        </span>
      ),
    },
    {
      header: 'Vendor',
      accessorKey: 'vendorId',
      width: '24%',
      cell: (row) => <span className="font-medium">{formatVendor(row.vendorId)}</span>,
    },
    {
      header: 'Order Date',
      accessorKey: 'orderDate',
      width: '12%',
      cell: (row) => <span className="font-mono text-xs">{formatDate(row.orderDate, locale)}</span>,
    },
    {
      header: 'Total Amount',
      accessorKey: 'totalAmount',
      width: '18%',
      align: 'right',
      cell: (row) => (
        <span className="font-money font-semibold">
          {formatCurrency(row.totalAmount, row.currencyCode, locale, 2)}
        </span>
      ),
    },
    {
      header: 'Status',
      accessorKey: 'status',
      width: '12%',
      cell: (row) => (
        <StatusBadge
          status={row.status.toUpperCase()}
          label={row.status}
          tone={PO_STATUS_TONE[row.status] ?? 'neutral'}
        />
      ),
    },
    {
      header: 'Actions',
      width: '19%',
      align: 'right',
      cell: (row) => (
        <div
          className="inline-flex items-center justify-end gap-1"
          onClick={(e) => e.stopPropagation()}
        >
          {(canWrite || canApprove) && row.status === 'Draft' ? (
            <>
              {canApprove ? (
                <Button
                  variant="outline"
                    size="xs"
                  aria-label={`Approve PO ${row.poNo}`}
                  isLoading={approvePoMutation.isPending}
                  onClick={() => approvePoMutation.mutate(row)}
                >
                  Approve
                </Button>
              ) : null}
              {canWrite ? (
                <>
                  <Button
                    variant="ghost"
                  size="xs"
                    aria-label={`Edit PO ${row.poNo}`}
                    isLoading={loadingEditPoId === row.id}
                    onClick={() => onEditPo(row)}
                  >
                    <Edit3 className="h-3.5 w-3.5" />
                  </Button>
                  <Button
                    variant="ghost"
                  size="xs"
                    aria-label={`Delete PO ${row.poNo}`}
                    className="text-rose-600 hover:bg-rose-50 hover:text-rose-700"
                    onClick={() => setDeletingPo(row)}
                  >
                    <Trash2 className="h-3.5 w-3.5" />
                  </Button>
                </>
              ) : null}
            </>
          ) : canWrite && row.status === 'Approved' ? (
            <Button
              variant="primary"
                  size="xs"
              aria-label={`Receive ${row.poNo}`}
              leftIcon={<PackageCheck className="h-3 w-3" />}
              onClick={() => setReceivingPo(row)}
            >
              Receive
            </Button>
          ) : (
            <span className="text-[11px] text-ink-muted">View only</span>
          )}
        </div>
      ),
    },
  ];

  return (
    <>
      <VirtualizedTable
        data={filteredOrders}
        columns={columns}
        getRowId={(r) => r.id}
        isLoading={isLoading}
        error={error}
        onRetry={onRetry}
        onRowClick={(row) => setSelectedPoId(row.id)}
        emptyTitle="No Purchase Orders Found"
        emptyDescription="Create a supplier purchase order to track purchasing commitments and receipts."
        onResetFilters={
          search || statusFilter !== 'ALL'
            ? () => {
                setSearch('');
                onStatusFilterChange('ALL');
                onPageChange(1);
              }
            : undefined
        }
        toolbar={{
          searchValue: search,
          onSearchChange: setSearch,
          searchPlaceholder: 'Search PO number or vendor...',
          filters: (
            <div className="w-40">
              <Select
                aria-label="Filter PO status"
                value={statusFilter}
                onValueChange={(v) => {
                  onStatusFilterChange(v);
                  onPageChange(1);
                }}
                options={[
                  { value: 'ALL', label: 'All Statuses' },
                  { value: 'Draft', label: 'Draft' },
                  { value: 'Approved', label: 'Approved' },
                  { value: 'Received', label: 'Received' },
                ]}
              />
            </div>
          ),
          onExportCsv: () =>
            exportToCsv(
              filteredOrders,
              [
                { header: 'PO Number', accessor: (r) => r.poNo },
                { header: 'Vendor', accessor: (r) => formatVendor(r.vendorId) },
                { header: 'Order Date', accessor: (r) => r.orderDate },
                { header: 'Currency', accessor: (r) => r.currencyCode },
                { header: 'Total Amount', accessor: (r) => r.totalAmount },
                { header: 'Status', accessor: (r) => r.status },
              ],
              'procurement-purchase-orders.csv'
            ),
        }}
        pagination={
          pageMeta
            ? {
                page,
                size: pageMeta.size || 50,
                totalElements: pageMeta.totalElements,
                totalPages: Math.max(pageMeta.totalPages, 1),
                pageBase: 1,
                onPageChange,
              }
            : undefined
        }
      />

      <ReceiveGoodsDialog
        activeOrgId={activeOrgId}
        receivingPo={receivingPo}
        onClose={() => setReceivingPo(null)}
        warehouseOptions={warehouseOptions}
        defaultWarehouseId={defaultWarehouseId}
        locale={locale}
        formatItem={formatItem}
        onReceived={() => {
          setReceivingPo(null);
          setSelectedPoId(null);
          onMutated();
        }}
      />

      <DeletePurchaseOrderDialog
        deletingPo={deletingPo}
        onClose={() => setDeletingPo(null)}
        onDeleted={() => {
          setDeletingPo(null);
          setSelectedPoId(null);
          onMutated();
        }}
      />

      <PurchaseOrderDetailDrawer
        activeOrgId={activeOrgId}
        selectedPoId={selectedPoId}
        onClose={() => setSelectedPoId(null)}
        canWrite={canWrite}
        canApprove={canApprove}
        locale={locale}
        formatVendor={formatVendor}
        formatItem={formatItem}
        isApprovingPo={approvePoMutation.isPending}
        onDeletePo={setDeletingPo}
        onEditPo={onEditPo}
        onApprovePo={(po) => approvePoMutation.mutate(po)}
        onReceivePo={setReceivingPo}
      />
    </>
  );
}
