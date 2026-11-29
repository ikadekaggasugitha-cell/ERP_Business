import { Edit3, Trash2 } from 'lucide-react';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { Button } from '../../components/ui/Button';
import { Select } from '../../components/ui/Select';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { exportToCsv } from '../../lib/export';
import type { PageMeta } from '../../types';
import { ITEM_TYPE_BADGE } from './masterdata-helpers';
import type { ItemRecord } from './types';

export interface ItemsTabProps {
  items: ItemRecord[];
  pageMeta?: PageMeta;
  page: number;
  onPageChange: (page: number) => void;
  typeFilter: string;
  onTypeFilterChange: (value: string) => void;
  search: string;
  onSearchChange: (value: string) => void;
  isLoading: boolean;
  error: unknown;
  onRetry: () => void;
  canWrite: boolean;
  onSelectItem: (id: string) => void;
  onEditItem: (item: ItemRecord) => void;
  onDeleteItem: (item: ItemRecord) => void;
}

export function ItemsTab({
  items,
  pageMeta,
  page,
  onPageChange,
  typeFilter,
  onTypeFilterChange,
  search,
  onSearchChange,
  isLoading,
  error,
  onRetry,
  canWrite,
  onSelectItem,
  onEditItem,
  onDeleteItem,
}: ItemsTabProps) {
  const itemColumns: ColumnDef<ItemRecord>[] = [
    {
      header: 'SKU Code',
      accessorKey: 'code',
      width: '18%',
      cell: (row) => (
        <span className="font-mono font-semibold text-brand-700 dark:text-brand-400">
          {row.code}
        </span>
      ),
    },
    {
      header: 'Item Name',
      accessorKey: 'name',
      width: '34%',
      cell: (row) => (
        <span className="font-medium text-slate-900 dark:text-slate-100">{row.name}</span>
      ),
    },
    {
      header: 'Type',
      accessorKey: 'itemType',
      width: '16%',
      cell: (row) => {
        const cfg = ITEM_TYPE_BADGE[row.itemType] ?? {
          label: row.itemType,
          tone: 'neutral' as const,
        };
        return (
          <StatusBadge status={row.itemType.toUpperCase()} label={cfg.label} tone={cfg.tone} />
        );
      },
    },
    {
      header: 'Base UOM',
      accessorKey: 'baseUom',
      width: '12%',
      cell: (row) => (
        <span className="inline-flex items-center rounded bg-slate-100 px-2 py-0.5 font-mono text-xs font-semibold text-slate-700 dark:bg-slate-800 dark:text-slate-200">
          {row.baseUom}
        </span>
      ),
    },
    {
      header: 'Ver',
      accessorKey: 'rowVersion',
      width: '7%',
      align: 'center',
      cell: (row) => <span className="font-mono text-xs text-slate-500">v{row.rowVersion}</span>,
    },
    {
      header: 'Actions',
      width: '13%',
      align: 'right',
      cell: (row) => (
        <div
          className="inline-flex items-center justify-end gap-1"
          onClick={(e) => e.stopPropagation()}
        >
          {canWrite ? (
            <>
              <Button
                variant="ghost"
                size="xs"
                aria-label={`Edit item ${row.code}`}
                onClick={() => onEditItem(row)}
              >
                <Edit3 className="h-3.5 w-3.5" />
              </Button>
              <Button
                variant="ghost"
                size="xs"
                aria-label={`Delete item ${row.code}`}
                className="text-rose-600 hover:bg-rose-50 hover:text-rose-700"
                onClick={() => onDeleteItem(row)}
              >
                <Trash2 className="h-3.5 w-3.5" />
              </Button>
            </>
          ) : (
            <span className="text-[11px] text-slate-400">Read only</span>
          )}
        </div>
      ),
    },
  ];

  return (
    <VirtualizedTable
      data={items}
      columns={itemColumns}
      getRowId={(r) => r.id}
      isLoading={isLoading}
      error={error}
      onRetry={onRetry}
      onRowClick={(row) => onSelectItem(row.id)}
      emptyTitle="No Items Registered"
      emptyDescription="Add stockable materials, services, or fixed assets to the catalog."
      onResetFilters={
        search || typeFilter !== 'ALL'
          ? () => {
              onSearchChange('');
              onTypeFilterChange('ALL');
              onPageChange(1);
            }
          : undefined
      }
      toolbar={{
        searchValue: search,
        onSearchChange,
        searchPlaceholder: 'Search by SKU code, name, or UOM...',
        filters: (
          <div className="w-40">
            <Select
              aria-label="Filter item type"
              value={typeFilter}
              onValueChange={(v) => {
                onTypeFilterChange(v);
                onPageChange(1);
              }}
              options={[
                { value: 'ALL', label: 'All Item Types' },
                { value: 'stock', label: 'Stock' },
                { value: 'service', label: 'Service' },
                { value: 'asset', label: 'Asset' },
              ]}
            />
          </div>
        ),
        onExportCsv: () =>
          exportToCsv(
            items,
            [
              { header: 'SKU Code', accessor: (r) => r.code },
              { header: 'Name', accessor: (r) => r.name },
              { header: 'Type', accessor: (r) => r.itemType },
              { header: 'Base UOM', accessor: (r) => r.baseUom },
            ],
            'masterdata-items.csv'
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
