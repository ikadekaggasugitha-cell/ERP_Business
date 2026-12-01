import { useMemo, useState } from 'react';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { formatDate } from '../../lib/decimal';
import { exportToCsv } from '../../lib/export';
import type { PageMeta } from '../../types';
import { indexById, shortId } from '../../lib/feature-utils';
import { DeliveryDetailDrawer } from './SalesDrawers';
import type { DeliveryRecord, SalesOrderRecord } from './types';

export interface DeliveriesTabProps {
  activeOrgId: string;
  deliveries: DeliveryRecord[];
  orders: SalesOrderRecord[];
  pageMeta?: PageMeta;
  page: number;
  onPageChange: (page: number) => void;
  isLoading: boolean;
  error: unknown;
  onRetry: () => void;
  locale: 'id' | 'en';
  formatWarehouse: (id: string) => string;
  formatItem: (id: string) => string;
}

export function DeliveriesTab({
  activeOrgId,
  deliveries,
  orders,
  pageMeta,
  page,
  onPageChange,
  isLoading,
  error,
  onRetry,
  locale,
  formatWarehouse,
  formatItem,
}: DeliveriesTabProps) {
  const [search, setSearch] = useState('');
  const [selectedDeliveryId, setSelectedDeliveryId] = useState<string | null>(null);

  const filteredDeliveries = useMemo(() => {
    const q = search.trim().toLowerCase();
    if (!q) return deliveries;
    return deliveries.filter(
      (d) =>
        d.deliveryNo.toLowerCase().includes(q) ||
        formatWarehouse(d.warehouseId).toLowerCase().includes(q) ||
        d.salesOrderId.toLowerCase().includes(q)
    );
  }, [deliveries, search, formatWarehouse]);

  const orderById = useMemo(() => indexById(orders), [orders]);

  const columns: ColumnDef<DeliveryRecord>[] = [
    {
      header: 'Delivery No',
      accessorKey: 'deliveryNo',
      width: '20%',
      cell: (row) => (
        <span className="font-mono font-semibold text-brand-700 dark:text-brand-400">
          {row.deliveryNo}
        </span>
      ),
    },
    {
      header: 'Sales Order',
      accessorKey: 'salesOrderId',
      width: '22%',
      cell: (row) => {
        const matched = orderById.get(row.salesOrderId);
        return (
          <span className="font-mono text-xs">
            {matched ? matched.soNo : shortId(row.salesOrderId)}
          </span>
        );
      },
    },
    {
      header: 'Warehouse',
      accessorKey: 'warehouseId',
      width: '25%',
      cell: (row) => <span>{formatWarehouse(row.warehouseId)}</span>,
    },
    {
      header: 'Delivery Date',
      accessorKey: 'deliveryDate',
      width: '16%',
      cell: (row) => <span className="font-mono text-xs">{formatDate(row.deliveryDate, locale)}</span>,
    },
    {
      header: 'Status',
      accessorKey: 'status',
      width: '17%',
      cell: (row) => <StatusBadge status="DELIVERED" label={row.status} tone="success" />,
    },
  ];

  return (
    <>
      <VirtualizedTable
        data={filteredDeliveries}
        columns={columns}
        getRowId={(r) => r.id}
        isLoading={isLoading}
        error={error}
        onRetry={onRetry}
        onRowClick={(row) => setSelectedDeliveryId(row.id)}
        emptyTitle="No Deliveries Posted"
        emptyDescription="Confirm a Sales Order and create a delivery to ship ordered goods."
        toolbar={{
          searchValue: search,
          onSearchChange: setSearch,
          searchPlaceholder: 'Search delivery no or warehouse...',
          onExportCsv: () =>
            exportToCsv(
              filteredDeliveries,
              [
                { header: 'Delivery No', accessor: (r) => r.deliveryNo },
                { header: 'Sales Order ID', accessor: (r) => r.salesOrderId },
                { header: 'Warehouse', accessor: (r) => formatWarehouse(r.warehouseId) },
                { header: 'Delivery Date', accessor: (r) => r.deliveryDate },
                { header: 'Status', accessor: (r) => r.status },
              ],
              'sales-deliveries.csv'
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

      <DeliveryDetailDrawer
        activeOrgId={activeOrgId}
        selectedDeliveryId={selectedDeliveryId}
        onClose={() => setSelectedDeliveryId(null)}
        locale={locale}
        formatWarehouse={formatWarehouse}
        formatItem={formatItem}
      />
    </>
  );
}
