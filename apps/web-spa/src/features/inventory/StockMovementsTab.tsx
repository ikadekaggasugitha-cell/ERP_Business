import { useMemo, useState } from 'react';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { Select, type SelectOption } from '../../components/ui/Select';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { formatDate, formatNumber } from '../../lib/decimal';
import { exportToCsv } from '../../lib/export';
import type { PageMeta } from '../../types';
import { MOVEMENT_BADGE_TONE } from './helpers';
import type { StockMovementRecord } from './types';

export interface StockMovementsTabProps {
  movements: StockMovementRecord[];
  pageMeta?: PageMeta;
  page: number;
  onPageChange: (page: number) => void;
  warehouseFilter: string;
  onWarehouseFilterChange: (warehouseId: string) => void;
  isLoading: boolean;
  error: unknown;
  onRetry: () => void;
  locale: 'id' | 'en';
  warehouseSelectOptions: SelectOption[];
  formatWarehouseLabel: (whId: string) => string;
  formatItemLabel: (itemId: string) => string;
}

export function StockMovementsTab({
  movements,
  pageMeta,
  page,
  onPageChange,
  warehouseFilter,
  onWarehouseFilterChange,
  isLoading,
  error,
  onRetry,
  locale,
  warehouseSelectOptions,
  formatWarehouseLabel,
  formatItemLabel,
}: StockMovementsTabProps) {
  const [search, setSearch] = useState('');

  const filteredMovements = useMemo(() => {
    const q = search.trim().toLowerCase();
    if (!q) return movements;
    return movements.filter((m) => {
      const itemText = formatItemLabel(m.itemId).toLowerCase();
      const whText = formatWarehouseLabel(m.warehouseId).toLowerCase();
      return (
        itemText.includes(q) ||
        whText.includes(q) ||
        m.movementType.toLowerCase().includes(q) ||
        (m.sourceDocumentRef ?? '').toLowerCase().includes(q)
      );
    });
  }, [movements, search, formatItemLabel, formatWarehouseLabel]);

  const columns: ColumnDef<StockMovementRecord>[] = [
    {
      header: 'Date',
      accessorKey: 'movementDate',
      width: '13%',
      cell: (row) => <span className="font-mono text-xs">{formatDate(row.movementDate, locale)}</span>,
    },
    {
      header: 'Type',
      accessorKey: 'movementType',
      width: '13%',
      cell: (row) => (
        <StatusBadge
          status={row.movementType.toUpperCase()}
          label={row.movementType}
          tone={MOVEMENT_BADGE_TONE[row.movementType] ?? 'neutral'}
        />
      ),
    },
    {
      header: 'Item',
      accessorKey: 'itemId',
      width: '25%',
      cell: (row) => <span>{formatItemLabel(row.itemId)}</span>,
    },
    {
      header: 'Warehouse',
      accessorKey: 'warehouseId',
      width: '20%',
      cell: (row) => <span>{formatWarehouseLabel(row.warehouseId)}</span>,
    },
    {
      header: 'Quantity',
      accessorKey: 'quantity',
      width: '13%',
      align: 'right',
      cell: (row) => (
        <span className="font-money font-semibold">{formatNumber(row.quantity, 4, locale)}</span>
      ),
    },
    {
      header: 'Source Ref',
      accessorKey: 'sourceDocumentRef',
      width: '16%',
      cell: (row) => (
        <span className="font-mono text-xs text-slate-600 dark:text-slate-300">
          {row.sourceDocumentRef || '—'}
        </span>
      ),
    },
  ];

  return (
    <VirtualizedTable
      data={filteredMovements}
      columns={columns}
      getRowId={(r) => r.id}
      isLoading={isLoading}
      error={error}
      onRetry={onRetry}
      emptyTitle="No Stock Movements Recorded"
      emptyDescription="Use Record Movement to post receipts, issues, adjustments, or transfers."
      toolbar={{
        searchValue: search,
        onSearchChange: setSearch,
        searchPlaceholder: 'Search item, warehouse, or source ref...',
        filters: (
          <div className="w-48">
            <Select
              aria-label="Filter stock movements by warehouse"
              value={warehouseFilter}
              onValueChange={(v) => {
                onWarehouseFilterChange(v);
                onPageChange(1);
              }}
              options={[{ value: 'ALL', label: 'All Warehouses' }, ...warehouseSelectOptions]}
            />
          </div>
        ),
        onExportCsv: () =>
          exportToCsv(
            filteredMovements,
            [
              { header: 'Date', accessor: (r) => r.movementDate },
              { header: 'Type', accessor: (r) => r.movementType },
              { header: 'Item', accessor: (r) => formatItemLabel(r.itemId) },
              { header: 'Warehouse', accessor: (r) => formatWarehouseLabel(r.warehouseId) },
              { header: 'Quantity', accessor: (r) => r.quantity },
              { header: 'Source Ref', accessor: (r) => r.sourceDocumentRef ?? '' },
            ],
            'inventory-stock-movements.csv'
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
  );
}
