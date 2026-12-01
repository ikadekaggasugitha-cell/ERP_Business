import { useMemo, useState } from 'react';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { Combobox, type ComboboxOption } from '../../components/ui/Combobox';
import { Select, type SelectOption } from '../../components/ui/Select';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { Decimal, formatCurrency, formatNumber } from '../../lib/decimal';
import { exportToCsv } from '@/lib/export';
import { shortId } from '@/lib/feature-utils';
import type { PageMeta } from '@/types';
import type { ItemLookupRecord, StockBalanceRecord } from './types';

export interface StockBalancesTabProps {
  balances: StockBalanceRecord[];
  pageMeta?: PageMeta;
  page: number;
  onPageChange: (page: number) => void;
  warehouseFilter: string;
  onWarehouseFilterChange: (warehouseId: string) => void;
  itemFilter: string;
  onItemFilterChange: (itemId: string) => void;
  isLoading: boolean;
  error: unknown;
  onRetry: () => void;
  currencyCode: string;
  locale: 'id' | 'en';
  itemMap: Map<string, ItemLookupRecord>;
  warehouseSelectOptions: SelectOption[];
  itemComboboxOptions: ComboboxOption[];
  formatWarehouseLabel: (whId: string) => string;
  formatItemLabel: (itemId: string) => string;
}

export function StockBalancesTab({
  balances,
  pageMeta,
  page,
  onPageChange,
  warehouseFilter,
  onWarehouseFilterChange,
  itemFilter,
  onItemFilterChange,
  isLoading,
  error,
  onRetry,
  currencyCode,
  locale,
  itemMap,
  warehouseSelectOptions,
  itemComboboxOptions,
  formatWarehouseLabel,
  formatItemLabel,
}: StockBalancesTabProps) {
  const [search, setSearch] = useState('');

  const filteredBalances = useMemo(() => {
    const q = search.trim().toLowerCase();
    if (!q) return balances;
    return balances.filter((row) => {
      const itemText = formatItemLabel(row.itemId).toLowerCase();
      const whText = formatWarehouseLabel(row.warehouseId).toLowerCase();
      return (
        itemText.includes(q) ||
        whText.includes(q) ||
        row.itemId.toLowerCase().includes(q) ||
        row.warehouseId.toLowerCase().includes(q)
      );
    });
  }, [balances, search, formatItemLabel, formatWarehouseLabel]);

  const columns: ColumnDef<StockBalanceRecord>[] = [
    {
      header: 'Item',
      accessorKey: 'itemId',
      width: '24%',
      cell: (row) => {
        const item = itemMap.get(row.itemId);
        return (
          <div className="truncate">
            <span className="font-mono font-semibold text-brand-700 dark:text-brand-400">
              {item ? item.code : shortId(row.itemId)}
            </span>
            {item ? (
              <span className="ml-1.5 text-slate-700 dark:text-slate-300">{item.name}</span>
            ) : null}
          </div>
        );
      },
    },
    {
      header: 'Warehouse',
      accessorKey: 'warehouseId',
      width: '18%',
      cell: (row) => (
        <span className="text-slate-700 dark:text-slate-300">
          {formatWarehouseLabel(row.warehouseId)}
        </span>
      ),
    },
    {
      header: 'On Hand',
      accessorKey: 'onHandQty',
      width: '11%',
      align: 'right',
      cell: (row) => (
        <span className="font-money font-medium">{formatNumber(row.onHandQty, 2, locale)}</span>
      ),
    },
    {
      header: 'Reserved',
      accessorKey: 'reservedQty',
      width: '11%',
      align: 'right',
      cell: (row) => (
        <span className="font-money text-amber-700 dark:text-amber-300">
          {formatNumber(row.reservedQty, 2, locale)}
        </span>
      ),
    },
    {
      header: 'Available',
      accessorKey: 'availableQty',
      width: '11%',
      align: 'right',
      cell: (row) => {
        const avail = new Decimal(row.availableQty || '0');
        return (
          <span
            className={
              avail.lte(0)
                ? 'font-money font-semibold text-rose-600'
                : 'font-money font-semibold text-emerald-700 dark:text-emerald-300'
            }
          >
            {formatNumber(row.availableQty, 2, locale)}
          </span>
        );
      },
    },
    {
      header: 'Avg Cost',
      accessorKey: 'avgCost',
      width: '12%',
      align: 'right',
      cell: (row) => (
        <span className="font-money text-slate-600 dark:text-slate-300">
          {formatCurrency(row.avgCost, currencyCode, locale, 2)}
        </span>
      ),
    },
    {
      header: 'Status',
      width: '13%',
      align: 'center',
      cell: (row) => {
        const avail = new Decimal(row.availableQty || '0');
        const reserved = new Decimal(row.reservedQty || '0');
        if (avail.lte(0)) {
          return <StatusBadge status="OUT_OF_STOCK" label="Empty" tone="danger" />;
        }
        if (reserved.isPositive()) {
          return <StatusBadge status="RESERVED" label="Partial Resv" tone="warning" />;
        }
        return <StatusBadge status="ACTIVE" label="Available" tone="success" />;
      },
    },
  ];

  return (
    <VirtualizedTable
      data={filteredBalances}
      columns={columns}
      getRowId={(r) => r.id}
      isLoading={isLoading}
      error={error}
      onRetry={onRetry}
      emptyTitle="No Stock Balances Recorded"
      emptyDescription="Record a stock receipt movement or goods receipt to initialize warehouse balances."
      onResetFilters={
        search || warehouseFilter !== 'ALL' || itemFilter
          ? () => {
              setSearch('');
              onWarehouseFilterChange('ALL');
              onItemFilterChange('');
              onPageChange(1);
            }
          : undefined
      }
      toolbar={{
        searchValue: search,
        onSearchChange: setSearch,
        searchPlaceholder: 'Filter by SKU or warehouse...',
        filters: (
          <div className="flex flex-wrap items-center gap-2">
            <div className="w-48">
              <Select
                aria-label="Filter stock balances by warehouse"
                value={warehouseFilter}
                onValueChange={(v) => {
                  onWarehouseFilterChange(v);
                  onPageChange(1);
                }}
                options={[{ value: 'ALL', label: 'All Warehouses' }, ...warehouseSelectOptions]}
              />
            </div>
            {itemComboboxOptions.length > 0 ? (
              <div className="w-56">
                <Combobox
                  value={itemFilter}
                  onValueChange={(v) => {
                    onItemFilterChange(v);
                    onPageChange(1);
                  }}
                  options={itemComboboxOptions}
                  placeholder="Filter by item..."
                  allowClear
                />
              </div>
            ) : null}
          </div>
        ),
        onExportCsv: () =>
          exportToCsv(
            filteredBalances,
            [
              { header: 'Item', accessor: (r) => formatItemLabel(r.itemId) },
              { header: 'Warehouse', accessor: (r) => formatWarehouseLabel(r.warehouseId) },
              { header: 'On Hand Qty', accessor: (r) => r.onHandQty },
              { header: 'Reserved Qty', accessor: (r) => r.reservedQty },
              { header: 'Available Qty', accessor: (r) => r.availableQty },
              { header: 'Avg Cost', accessor: (r) => r.avgCost },
            ],
            'inventory-stock-balances.csv'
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
