import { Boxes, Table2 } from 'lucide-react';
import {
  Area,
  AreaChart,
  Bar,
  BarChart,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts';
import { Button } from '../../components/ui/Button';
import { EmptyState } from '../../components/ui/EmptyState';
import { CardSkeleton } from '../../components/ui/Skeleton';
import { formatCurrency, formatNumber } from '../../lib/decimal';
import type {
  SalesInventorySummary,
  SalesPeriodDatum,
  WarehouseStockDatum,
} from './dashboard-utils';

interface TooltipPayloadEntry<T> {
  payload?: T;
}

interface CustomTooltipProps<T> {
  active?: boolean;
  payload?: Array<TooltipPayloadEntry<T>>;
  currency: string;
  locale: 'id' | 'en';
}

function SalesTooltip({
  active,
  payload,
  currency,
  locale,
}: CustomTooltipProps<SalesPeriodDatum>) {
  if (!active || !payload?.length || !payload[0]?.payload) return null;
  const item = payload[0].payload;
  return (
    <div className="rounded-xl border border-slate-800 bg-slate-900 px-3 py-2.5 text-xs text-slate-50 shadow-[var(--shadow-popover)]">
      <div className="flex items-center justify-between gap-3">
        <span className="font-mono font-semibold text-slate-300">{item.periodKey}</span>
        <span className="font-semibold text-emerald-400">
          {item.orderCount} {locale === 'id' ? 'pesanan' : 'orders'}
        </span>
      </div>
      <p className="mt-1 font-money text-sm font-bold text-white">
        {formatCurrency(item.totalSalesAmount, currency, locale)}
      </p>
    </div>
  );
}

function InventoryTooltip({
  active,
  payload,
  locale,
}: Omit<CustomTooltipProps<WarehouseStockDatum>, 'currency'>) {
  if (!active || !payload?.length || !payload[0]?.payload) return null;
  const item = payload[0].payload;
  return (
    <div className="rounded-xl border border-slate-800 bg-slate-900 px-3 py-2.5 text-xs text-slate-50 shadow-[var(--shadow-popover)]">
      <p className="font-mono font-semibold text-white">{item.warehouseCode}</p>
      <p className="mt-1 text-slate-300">
        {locale === 'id' ? 'Fisik' : 'On Hand'}:{' '}
        <span className="font-money font-semibold text-white">
          {formatNumber(item.onHandQty, 2, locale)}
        </span>
      </p>
      <p className="text-emerald-400">
        {locale === 'id' ? 'Tersedia' : 'Available'}:{' '}
        <span className="font-money font-semibold">
          {formatNumber(item.availableQty, 2, locale)}
        </span>
      </p>
    </div>
  );
}

export interface SalesInventoryChartPanelProps {
  salesInvSummary: SalesInventorySummary;
  isLoading: boolean;
  canReadReporting: boolean;
  opsChartMode: 'sales' | 'inventory';
  onOpsChartModeChange: (mode: 'sales' | 'inventory') => void;
  showTable: boolean;
  onToggleTable: () => void;
  baseCurrency: string;
  locale: 'id' | 'en';
  isId: boolean;
}

export function SalesInventoryChartPanel({
  salesInvSummary,
  isLoading,
  canReadReporting,
  opsChartMode,
  onOpsChartModeChange,
  showTable,
  onToggleTable,
  baseCurrency,
  locale,
  isId,
}: SalesInventoryChartPanelProps) {
  return (
    <article className="rounded-xl border border-border bg-surface p-5 shadow-[var(--shadow-card)]">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 className="flex items-center gap-2 text-sm sm:text-base font-bold text-slate-900 dark:text-slate-100">
            <Boxes className="h-4 w-4 text-emerald-600 dark:text-emerald-400" aria-hidden="true" />
            {opsChartMode === 'sales'
              ? isId
                ? 'Tren Penjualan per Periode'
                : 'Sales Revenue by Period'
              : isId
                ? 'Posisi Stok per Gudang'
                : 'Inventory Position by Warehouse'}
          </h2>
          <p className="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
            {opsChartMode === 'sales'
              ? isId
                ? 'Pendapatan penjualan live dari /sales-summaries'
                : 'Live sales summary trend from /sales-summaries'
              : isId
                ? 'Perbandingan stok fisik vs tersedia dari /inventory-positions'
                : 'On-hand vs available stock from /inventory-positions'}
          </p>
        </div>
        <div className="flex items-center gap-1.5">
          <div className="inline-flex items-center rounded-lg border border-border bg-surface-muted p-0.5">
            <button
              type="button"
              onClick={() => onOpsChartModeChange('sales')}
              className={`rounded-md px-2.5 py-1 text-[11px] font-semibold transition-colors cursor-pointer ${
                opsChartMode === 'sales'
                  ? 'bg-surface text-slate-900 shadow-2xs dark:text-slate-100'
                  : 'text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200'
              }`}
            >
              {isId ? 'Penjualan' : 'Sales'}
            </button>
            <button
              type="button"
              onClick={() => onOpsChartModeChange('inventory')}
              className={`rounded-md px-2.5 py-1 text-[11px] font-semibold transition-colors cursor-pointer ${
                opsChartMode === 'inventory'
                  ? 'bg-surface text-slate-900 shadow-2xs dark:text-slate-100'
                  : 'text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200'
              }`}
            >
              {isId ? 'Persediaan' : 'Inventory'}
            </button>
          </div>
          <Button
            variant="outline"
            size="xs"
            aria-pressed={showTable}
            onClick={onToggleTable}
            leftIcon={<Table2 className="h-3.5 w-3.5" />}
          >
            {showTable
              ? isId
                ? 'Grafik'
                : 'Chart'
              : isId
                ? 'Tabel'
                : 'Table'}
          </Button>
        </div>
      </div>

      <div className="mt-4">
        {isLoading ? (
          <CardSkeleton />
        ) : !canReadReporting ? (
          <EmptyState
            title={isId ? 'Izin Pelaporan Diperlukan' : 'Reporting Permission Required'}
            description={
              isId
                ? 'Akun Anda tidak memiliki izin reporting.read untuk melihat metrik penjualan & stok.'
                : 'Your role does not have reporting.read permission for sales & inventory analytics.'
            }
          />
        ) : opsChartMode === 'sales' ? (
          salesInvSummary.salesSeries.length === 0 ? (
            <EmptyState
              title={isId ? 'Belum Ada Data Ringkasan Penjualan' : 'No Sales Summaries Yet'}
              description={
                isId
                  ? 'Ringkasan penjualan akan muncul setelah pesanan penjualan disinkronkan ke modul BI.'
                  : 'Sales summaries appear once sales orders synchronize to BI reporting.'
              }
            />
          ) : showTable ? (
            <div className="overflow-x-auto">
              <table
                className="w-full border-collapse text-left text-xs"
                aria-label={isId ? 'Tabel Ringkasan Penjualan' : 'Sales Summary Table'}
              >
                <thead>
                  <tr className="border-b border-border text-slate-500 dark:text-slate-400">
                    <th scope="col" className="py-2 pr-3 font-semibold">
                      {isId ? 'Periode' : 'Period'}
                    </th>
                    <th scope="col" className="py-2 px-3 text-right font-semibold">
                      {isId ? 'Pesanan' : 'Orders'}
                    </th>
                    <th scope="col" className="py-2 pl-3 text-right font-semibold">
                      {isId ? 'Total Penjualan' : 'Total Sales'}
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {salesInvSummary.salesSeries.map((row) => (
                    <tr
                      key={row.periodKey}
                      className="border-b border-border-subtle last:border-b-0 dark:border-slate-800/70"
                    >
                      <td className="py-2.5 pr-3 font-mono font-medium text-slate-800 dark:text-slate-200">
                        {row.periodKey}
                      </td>
                      <td className="py-2.5 px-3 text-right font-money text-slate-600 dark:text-slate-400">
                        {row.orderCount}
                      </td>
                      <td className="py-2.5 pl-3 text-right font-money font-semibold text-slate-900 dark:text-slate-100">
                        {formatCurrency(row.totalSalesAmount, baseCurrency, locale)}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          ) : (
            <div className="h-[252px] w-full">
              <ResponsiveContainer width="100%" height={252} minWidth={220}>
                <AreaChart
                  data={salesInvSummary.salesSeries}
                  margin={{ top: 10, right: 12, left: 4, bottom: 4 }}
                >
                  <defs>
                    <linearGradient id="erpSalesAreaGrad" x1="0" y1="0" x2="0" y2="1">
                      <stop offset="0%" stopColor="#14b8a6" stopOpacity={0.28} />
                      <stop offset="100%" stopColor="#14b8a6" stopOpacity={0.01} />
                    </linearGradient>
                  </defs>
                  <CartesianGrid strokeDasharray="3 3" stroke="#cbd5e1" opacity={0.35} vertical={false} />
                  <XAxis
                    dataKey="periodKey"
                    tick={{ fontSize: 11, fill: '#64748b' }}
                    axisLine={false}
                    tickLine={false}
                  />
                  <YAxis
                    tick={{ fontSize: 11, fill: '#64748b' }}
                    axisLine={false}
                    tickLine={false}
                    width={56}
                  />
                  <Tooltip content={<SalesTooltip currency={baseCurrency} locale={locale} />} />
                  <Area
                    type="monotone"
                    dataKey="chartSales"
                    stroke="#0f766e"
                    strokeWidth={2.5}
                    activeDot={{ r: 5, fill: '#0f766e', stroke: '#ffffff', strokeWidth: 2 }}
                    fill="url(#erpSalesAreaGrad)"
                  />
                </AreaChart>
              </ResponsiveContainer>
            </div>
          )
        ) : salesInvSummary.warehouseSeries.length === 0 ? (
          <EmptyState
            title={isId ? 'Belum Ada Posisi Persediaan' : 'No Inventory Positions Yet'}
            description={
              isId
                ? 'Data stok per gudang akan tampil setelah snapshot persediaan tersedia.'
                : 'Warehouse stock balances appear once inventory snapshots are refreshed.'
            }
          />
        ) : showTable ? (
          <div className="overflow-x-auto">
            <table
              className="w-full border-collapse text-left text-xs"
              aria-label={isId ? 'Tabel Stok per Gudang' : 'Warehouse Stock Summary Table'}
            >
              <thead>
                <tr className="border-b border-border text-slate-500 dark:text-slate-400">
                  <th scope="col" className="py-2 pr-3 font-semibold">
                    {isId ? 'Gudang' : 'Warehouse'}
                  </th>
                  <th scope="col" className="py-2 px-3 text-right font-semibold">
                    {isId ? 'Stok Fisik' : 'On Hand'}
                  </th>
                  <th scope="col" className="py-2 pl-3 text-right font-semibold">
                    {isId ? 'Tersedia' : 'Available'}
                  </th>
                </tr>
              </thead>
              <tbody>
                {salesInvSummary.warehouseSeries.map((row) => (
                  <tr
                    key={row.warehouseCode}
                    className="border-b border-border-subtle last:border-b-0 dark:border-slate-800/70"
                  >
                    <td className="py-2.5 pr-3 font-mono font-medium text-slate-800 dark:text-slate-200">
                      {row.warehouseCode}
                    </td>
                    <td className="py-2.5 px-3 text-right font-money text-slate-700 dark:text-slate-300">
                      {formatNumber(row.onHandQty, 2, locale)}
                    </td>
                    <td className="py-2.5 pl-3 text-right font-money font-semibold text-emerald-700 dark:text-emerald-400">
                      {formatNumber(row.availableQty, 2, locale)}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : (
          <div className="h-[252px] w-full">
            <ResponsiveContainer width="100%" height={252} minWidth={220}>
              <BarChart
                data={salesInvSummary.warehouseSeries}
                margin={{ top: 10, right: 12, left: 4, bottom: 4 }}
              >
                <CartesianGrid strokeDasharray="3 3" stroke="#cbd5e1" opacity={0.35} vertical={false} />
                <XAxis
                  dataKey="warehouseCode"
                  tick={{ fontSize: 11, fill: '#64748b' }}
                  axisLine={false}
                  tickLine={false}
                />
                <YAxis
                  tick={{ fontSize: 11, fill: '#64748b' }}
                  axisLine={false}
                  tickLine={false}
                  width={52}
                />
                <Tooltip content={<InventoryTooltip locale={locale} />} />
                <Bar
                  dataKey="chartOnHand"
                  name={isId ? 'Stok Fisik' : 'On Hand'}
                  fill="#0284c7"
                  radius={[5, 5, 0, 0]}
                />
                <Bar
                  dataKey="chartAvailable"
                  name={isId ? 'Tersedia' : 'Available'}
                  fill="#0f766e"
                  radius={[5, 5, 0, 0]}
                />
              </BarChart>
            </ResponsiveContainer>
          </div>
        )}
      </div>
    </article>
  );
}
