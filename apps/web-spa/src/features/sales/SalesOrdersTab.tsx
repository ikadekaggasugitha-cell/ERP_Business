import { useMemo, useState } from 'react';
import { CheckCircle2, Edit3, Trash2, Truck } from 'lucide-react';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { Button } from '../../components/ui/Button';
import { Select, type SelectOption } from '../../components/ui/Select';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { formatCurrency, formatDate } from '../../lib/decimal';
import { exportToCsv } from '../../lib/export';
import type { PageMeta } from '../../types';
import { SO_STATUS_TONE } from './helpers';
import {
  ConfirmSalesOrderDialog,
  CreateDeliveryDialog,
  DeleteSalesOrderDialog,
} from './SalesDialogs';
import { SalesOrderDetailDrawer } from './SalesDrawers';
import type { SalesOrderRecord } from './types';

export interface SalesOrdersTabProps {
  activeOrgId: string;
  orders: SalesOrderRecord[];
  pageMeta?: PageMeta;
  page: number;
  onPageChange: (page: number) => void;
  statusFilter: string;
  onStatusFilterChange: (status: string) => void;
  isLoading: boolean;
  error: unknown;
  onRetry: () => void;
  canWrite: boolean;
  locale: 'id' | 'en';
  warehouseOptions: SelectOption[];
  defaultWarehouseId: string;
  formatCustomer: (id: string) => string;
  formatItem: (id: string) => string;
  loadingEditSoId: string | null;
  onEditSo: (so: SalesOrderRecord) => void;
  onMutated: () => void;
  search?: string;
  onSearchChange?: (search: string) => void;
}

export function SalesOrdersTab({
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
  locale,
  warehouseOptions,
  defaultWarehouseId,
  formatCustomer,
  formatItem,
  loadingEditSoId,
  onEditSo,
  onMutated,
  search: controlledSearch,
  onSearchChange,
}: SalesOrdersTabProps) {
  const [localSearch, setLocalSearch] = useState('');
  const search = controlledSearch ?? localSearch;
  const setSearch = onSearchChange ?? setLocalSearch;
  const [selectedSoId, setSelectedSoId] = useState<string | null>(null);
  const [deletingSo, setDeletingSo] = useState<SalesOrderRecord | null>(null);
  const [confirmingSo, setConfirmingSo] = useState<SalesOrderRecord | null>(null);
  const [deliveringSo, setDeliveringSo] = useState<SalesOrderRecord | null>(null);

  const filteredOrders = useMemo(() => {
    const q = search.trim().toLowerCase();
    if (!q) return orders;
    return orders.filter(
      (so) =>
        so.soNo.toLowerCase().includes(q) ||
        formatCustomer(so.customerId).toLowerCase().includes(q) ||
        so.status.toLowerCase().includes(q)
    );
  }, [orders, search, formatCustomer]);

  const columns: ColumnDef<SalesOrderRecord>[] = [
    {
      header: 'SO Number',
      accessorKey: 'soNo',
      width: '15%',
      cell: (row) => (
        <span className="font-mono font-semibold text-brand-700 dark:text-brand-400">
          {row.soNo}
        </span>
      ),
    },
    {
      header: 'Customer',
      accessorKey: 'customerId',
      width: '25%',
      cell: (row) => <span className="font-medium">{formatCustomer(row.customerId)}</span>,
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
        <div className="flex flex-wrap items-center gap-1">
          <StatusBadge
            status={row.status.toUpperCase()}
            label={row.status}
            tone={SO_STATUS_TONE[row.status] ?? 'neutral'}
          />
          {row.creditCheckStatus && row.creditCheckStatus !== 'Passed' ? (
            <StatusBadge
              status={row.creditCheckStatus === 'Blocked' ? 'FAILED' : 'PENDING'}
              label={`Credit: ${row.creditCheckStatus}`}
              tone={row.creditCheckStatus === 'Blocked' ? 'danger' : 'warning'}
            />
          ) : null}
        </div>
      ),
    },
    {
      header: 'Actions',
      width: '18%',
      align: 'right',
      cell: (row) => (
        <div
          className="inline-flex items-center justify-end gap-1"
          onClick={(e) => e.stopPropagation()}
        >
          {canWrite && row.status === 'Draft' ? (
            <>
              <Button
                variant="outline"
              size="xs"
                aria-label={`Confirm ${row.soNo}`}
                leftIcon={<CheckCircle2 className="h-3 w-3 text-emerald-600" />}
                onClick={() => setConfirmingSo(row)}
              >
                Confirm
              </Button>
              <Button
                variant="ghost"
              size="xs"
                aria-label={`Edit SO ${row.soNo}`}
                isLoading={loadingEditSoId === row.id}
                onClick={() => onEditSo(row)}
              >
                <Edit3 className="h-3.5 w-3.5" />
              </Button>
              <Button
                variant="ghost"
              size="xs"
                aria-label={`Delete SO ${row.soNo}`}
                className="text-rose-600"
                onClick={() => setDeletingSo(row)}
              >
                <Trash2 className="h-3.5 w-3.5" />
              </Button>
            </>
          ) : canWrite && row.status === 'Confirmed' ? (
            <Button
              variant="primary"
                size="xs"
              aria-label={`Deliver ${row.soNo}`}
              leftIcon={<Truck className="h-3 w-3" />}
              onClick={() => setDeliveringSo(row)}
            >
              Deliver
            </Button>
          ) : (
            <span className="text-xs text-ink-muted">Closed</span>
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
        onRowClick={(row) => setSelectedSoId(row.id)}
        emptyTitle="No Sales Orders Found"
        emptyDescription="Create a customer sales order to track fulfillment and shipping deliveries."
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
          searchPlaceholder: 'Search SO number or customer...',
          filters: (
            <div className="w-40">
              <Select
                aria-label="Filter SO status"
                value={statusFilter}
                onValueChange={(v) => {
                  onStatusFilterChange(v);
                  onPageChange(1);
                }}
                options={[
                  { value: 'ALL', label: 'All Statuses' },
                  { value: 'Draft', label: 'Draft' },
                  { value: 'Confirmed', label: 'Confirmed' },
                  { value: 'Delivered', label: 'Delivered' },
                  { value: 'Cancelled', label: 'Cancelled' },
                ]}
              />
            </div>
          ),
          onExportCsv: () =>
            exportToCsv(
              filteredOrders,
              [
                { header: 'SO Number', accessor: (r) => r.soNo },
                { header: 'Customer', accessor: (r) => formatCustomer(r.customerId) },
                { header: 'Order Date', accessor: (r) => r.orderDate },
                { header: 'Currency', accessor: (r) => r.currencyCode },
                { header: 'Total Amount', accessor: (r) => r.totalAmount },
                { header: 'Status', accessor: (r) => r.status },
              ],
              'sales-orders.csv'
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

      <ConfirmSalesOrderDialog
        confirmingSo={confirmingSo}
        onClose={() => setConfirmingSo(null)}
        warehouseOptions={warehouseOptions}
        defaultWarehouseId={defaultWarehouseId}
        onConfirmed={() => {
          setConfirmingSo(null);
          onMutated();
        }}
      />

      <CreateDeliveryDialog
        deliveringSo={deliveringSo}
        onClose={() => setDeliveringSo(null)}
        warehouseOptions={warehouseOptions}
        defaultWarehouseId={defaultWarehouseId}
        onDelivered={() => {
          setDeliveringSo(null);
          setSelectedSoId(null);
          onMutated();
        }}
      />

      <DeleteSalesOrderDialog
        deletingSo={deletingSo}
        onClose={() => setDeletingSo(null)}
        onDeleted={() => {
          setDeletingSo(null);
          setSelectedSoId(null);
          onMutated();
        }}
      />

      <SalesOrderDetailDrawer
        activeOrgId={activeOrgId}
        selectedSoId={selectedSoId}
        onClose={() => setSelectedSoId(null)}
        canWrite={canWrite}
        locale={locale}
        formatCustomer={formatCustomer}
        formatItem={formatItem}
        onDeleteSo={setDeletingSo}
        onEditSo={onEditSo}
        onConfirmSo={setConfirmingSo}
        onDeliverSo={setDeliveringSo}
      />
    </>
  );
}
