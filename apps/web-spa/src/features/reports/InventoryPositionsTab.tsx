import { useMemo } from 'react';
import { Boxes, Table2 } from 'lucide-react';
import {
  Bar,
  BarChart,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { Button } from '../../components/ui/Button';
import { EmptyState } from '../../components/ui/EmptyState';
import { ErrorState } from '../../components/ui/ErrorState';
import { KpiCard } from '../../components/ui/KpiCard';
import { Select, type SelectOption } from '../../components/ui/Select';
import { CardSkeleton } from '../../components/ui/Skeleton';
import { formatDateTime, formatNumber } from '../../lib/decimal';
import { summarizeInventoryReport, type InventoryPositionDto } from './reports-types';

interface ChartTooltipEntry<T> {
  payload?: T;
}

function InventoryReportTooltip({
  active,
  payload,
  locale,
}: {
  active?: boolean;
  payload?: Array<
    ChartTooltipEntry<{ warehouseCode: string; onHand: string; available: string }>
  >;
  locale: 'id' | 'en';
}) {
  if (!active || !payload?.length || !payload[0]?.payload) return null;
  const item = payload[0].payload;
  return (
    <div className="rounded-lg border border-slate-200 bg-white px-3 py-2 text-xs shadow-lg dark:border-slate-700 dark:bg-slate-900">
      <p className="font-mono font-semibold text-slate-900 dark:text-slate-100">
        {item.warehouseCode}
      </p>
      <p className="mt-1 text-slate-700 dark:text-slate-300">
        On Hand: <span className="font-money font-semibold">{formatNumber(item.onHand, 2, locale)}</span>
      </p>
      <p className="text-emerald-700 dark:text-emerald-400">
        Available:{' '}
        <span className="font-money font-semibold">{formatNumber(item.available, 2, locale)}</span>
      </p>
    </div>
  );
}

export interface InventoryPositionsTabProps {
  canReadReporting: boolean;
  rawRows: InventoryPositionDto[];
  rows: InventoryPositionDto[];
  isLoading: boolean;
  error: unknown;
  onRetry: () => void;
  search: string;
  onSearchChange: (value: string) => void;
  warehouseFilter: string;
  onWarehouseFilterChange: (value: string) => void;
  showChartTable: boolean;
  onToggleChartTable: () => void;
  onExportCsv: () => void;
  locale: 'id' | 'en';
  isId: boolean;
}

export function InventoryPositionsTab({
  canReadReporting,
  rawRows,
  rows,
  isLoading,
  error,
  onRetry,
  search,
  onSearchChange,
  warehouseFilter,
  onWarehouseFilterChange,
  showChartTable,
  onToggleChartTable,
  onExportCsv,
  locale,
  isId,
}: InventoryPositionsTabProps) {
  const inventoryMetrics = useMemo(() => summarizeInventoryReport(rows), [rows]);

  const warehouseOptions: SelectOption[] = useMemo(() => {
    const codes = Array.from(new Set(rawRows.map((r) => r.warehouseCode))).sort();
    return [
      { value: 'ALL', label: isId ? 'Semua Gudang' : 'All Warehouses' },
      ...codes.map((w) => ({ value: w, label: w })),
    ];
  }, [rawRows, isId]);

  const inventoryColumns: ColumnDef<InventoryPositionDto>[] = useMemo(
    () => [
      {
        header: isId ? 'Gudang' : 'Warehouse',
        width: '150px',
        cell: (r) => <span className="font-mono font-semibold">{r.warehouseCode}</span>,
      },
      {
        header: isId ? 'Kode Item' : 'Item Code',
        width: '180px',
        cell: (r) => <span className="font-mono">{r.itemCode}</span>,
      },
      {
        header: isId ? 'Stok Fisik' : 'On Hand Qty',
        align: 'right',
        width: '150px',
        cell: (r) => <span className="font-money">{formatNumber(r.onHandQty, 2, locale)}</span>,
      },
      {
        header: isId ? 'Tersedia' : 'Available Qty',
        align: 'right',
        width: '150px',
        cell: (r) => (
          <span className="font-money font-semibold text-emerald-700 dark:text-emerald-400">
            {formatNumber(r.availableQty, 2, locale)}
          </span>
        ),
      },
      {
        header: isId ? 'Diperbarui' : 'Refreshed At',
        width: '180px',
        cell: (r) => (
          <span className="text-xs text-slate-500">{formatDateTime(r.refreshedAt, locale)}</span>
        ),
      },
    ],
    [isId, locale]
  );

  if (!canReadReporting) {
    return (
      <ErrorState
        title={isId ? 'Izin Pelaporan Diperlukan' : 'Reporting Permission Required'}
        message={isId ? 'Dibutuhkan izin reporting.read.' : 'Requires reporting.read permission.'}
      />
    );
  }

  return (
    <>
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
        <KpiCard
          label={isId ? 'Total Stok Fisik' : 'Total On-Hand Qty'}
          value={formatNumber(inventoryMetrics.totalOnHand, 2, locale)}
          subtitle={`${inventoryMetrics.skuCount} ${isId ? 'baris SKU' : 'SKU positions'}`}
          accent="sky"
          icon={<Boxes className="h-5 w-5" />}
          isLoading={isLoading}
        />
        <KpiCard
          label={isId ? 'Total Stok Tersedia' : 'Total Available Qty'}
          value={formatNumber(inventoryMetrics.totalAvailable, 2, locale)}
          accent="emerald"
          icon={<Boxes className="h-5 w-5" />}
          isLoading={isLoading}
        />
        <KpiCard
          label={isId ? 'Stok Direservasi' : 'Reserved Qty'}
          value={formatNumber(inventoryMetrics.totalReserved, 2, locale)}
          accent="amber"
          icon={<Boxes className="h-5 w-5" />}
          isLoading={isLoading}
        />
      </div>

      <article className="rounded-xl border border-slate-200 bg-white p-4 shadow-2xs dark:border-slate-800 dark:bg-slate-900">
        <div className="mb-3 flex items-center justify-between gap-2">
          <h2 className="text-sm font-semibold text-slate-900 dark:text-slate-100">
            {isId ? 'Stok Fisik vs Tersedia per Gudang' : 'On-Hand vs Available by Warehouse'}
          </h2>
          <Button
            variant="outline"
            size="xs"
            aria-pressed={showChartTable}
            leftIcon={<Table2 className="h-3.5 w-3.5" />}
            onClick={onToggleChartTable}
          >
            {showChartTable ? (isId ? 'Grafik' : 'Chart') : isId ? 'Tabel' : 'Table'}
          </Button>
        </div>

        {isLoading ? (
          <CardSkeleton />
        ) : error ? (
          <ErrorState error={error} onRetry={onRetry} />
        ) : inventoryMetrics.warehouseSeries.length === 0 ? (
          <EmptyState
            title={isId ? 'Belum Ada Posisi Persediaan' : 'No Inventory Positions'}
            onResetFilters={() => {
              onSearchChange('');
              onWarehouseFilterChange('ALL');
            }}
          />
        ) : showChartTable ? (
          <div className="overflow-x-auto">
            <table className="w-full border-collapse text-left text-xs">
              <thead>
                <tr className="border-b border-slate-200 text-slate-500 dark:border-slate-800">
                  <th scope="col" className="py-2 font-semibold">
                    {isId ? 'Gudang' : 'Warehouse'}
                  </th>
                  <th scope="col" className="py-2 text-right font-semibold">
                    {isId ? 'Fisik' : 'On Hand'}
                  </th>
                  <th scope="col" className="py-2 text-right font-semibold">
                    {isId ? 'Tersedia' : 'Available'}
                  </th>
                </tr>
              </thead>
              <tbody>
                {inventoryMetrics.warehouseSeries.map((w) => (
                  <tr
                    key={w.warehouseCode}
                    className="border-b border-slate-100 dark:border-slate-800/70"
                  >
                    <td className="py-2 font-mono">{w.warehouseCode}</td>
                    <td className="py-2 text-right font-money">
                      {formatNumber(w.onHand, 2, locale)}
                    </td>
                    <td className="py-2 text-right font-money font-semibold">
                      {formatNumber(w.available, 2, locale)}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : (
          <div className="h-[240px] w-full">
            <ResponsiveContainer width="100%" height={240} minWidth={220}>
              <BarChart data={inventoryMetrics.warehouseSeries}>
                <CartesianGrid strokeDasharray="3 3" stroke="#cbd5e1" opacity={0.45} />
                <XAxis dataKey="warehouseCode" tick={{ fontSize: 11, fill: '#64748b' }} />
                <YAxis tick={{ fontSize: 11, fill: '#64748b' }} width={52} />
                <Tooltip content={<InventoryReportTooltip locale={locale} />} />
                <Bar dataKey="chartOnHand" fill="#0284c7" radius={[4, 4, 0, 0]} />
                <Bar dataKey="chartAvailable" fill="#0f766e" radius={[4, 4, 0, 0]} />
              </BarChart>
            </ResponsiveContainer>
          </div>
        )}
      </article>

      <VirtualizedTable
        data={rows}
        columns={inventoryColumns}
        getRowId={(r) => r.id}
        isLoading={isLoading}
        error={error}
        onRetry={onRetry}
        emptyTitle={isId ? 'Persediaan Kosong' : 'No Inventory Positions'}
        onResetFilters={() => {
          onSearchChange('');
          onWarehouseFilterChange('ALL');
        }}
        toolbar={{
          searchValue: search,
          onSearchChange,
          searchPlaceholder: isId
            ? 'Cari kode item atau gudang...'
            : 'Search item or warehouse...',
          filters: (
            <div className="w-48">
              <Select
                aria-label={isId ? 'Filter Gudang' : 'Filter Warehouse'}
                value={warehouseFilter}
                onValueChange={onWarehouseFilterChange}
                options={warehouseOptions}
              />
            </div>
          ),
          onExportCsv,
        }}
      />
    </>
  );
}
