import { Table2 } from 'lucide-react';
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
import {
  formatCompactAxisTick,
  type SalesInventorySummary,
  type SalesPeriodDatum,
  type WarehouseStockDatum,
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
    <div className="rounded border border-border bg-surface px-3 py-2 text-xs text-ink shadow-[var(--shadow-popover)]">
      <div className="flex items-center justify-between gap-3">
        <span className="font-mono font-medium text-ink-2">{item.periodKey}</span>
        <span className="font-medium text-ok">
          {item.orderCount} {locale === 'id' ? 'pesanan' : 'orders'}
        </span>
      </div>
      <p className="mt-1 font-money text-sm font-semibold text-ink">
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
    <div className="rounded border border-border bg-surface px-3 py-2 text-xs text-ink shadow-[var(--shadow-popover)]">
      <p className="font-mono font-medium text-ink">{item.warehouseCode}</p>
      <p className="mt-1 text-ink-2">
        {locale === 'id' ? 'Fisik' : 'On Hand'}:{' '}
        <span className="font-money font-medium text-ink">
          {formatNumber(item.onHandQty, 2, locale)}
        </span>
      </p>
      <p className="text-ok">
        {locale === 'id' ? 'Tersedia' : 'Available'}:{' '}
        <span className="font-money font-medium">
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
    <article className="rounded-xl border border-border bg-surface shadow-[var(--shadow-card)] overflow-hidden">
      <div className="flex flex-wrap items-center justify-between gap-2 border-b border-border bg-surface-alt px-4 py-2.5">
        <div className="min-w-0">
          <div className="flex items-center gap-2">
            <h2 className="text-[13px] font-semibold text-ink truncate">
            {opsChartMode === 'sales'
                ? isId
                  ? 'Tren Penjualan per Periode'
                  : 'Sales Revenue by Period'
                : isId
                  ? 'Posisi Stok per Gudang'
                  : 'Inventory Position by Warehouse'}
            </h2>
            <span className="font-mono text-[10px] text-ink-muted shrink-0">
              {opsChartMode === 'sales' ? 'SD' : 'MM-IM'}
            </span>
          </div>
          <p className="text-[11px] text-ink-muted truncate">
              {opsChartMode === 'sales'
              ? isId
                ? 'Pendapatan penjualan per periode'
                : 'Sales revenue trend by period'
              : isId
                ? 'Perbandingan stok fisik dan stok tersedia'
                : 'On-hand vs available stock by warehouse'}
          </p>
        </div>
        <div className="flex items-center gap-1.5 shrink-0">
          <div className="inline-flex items-center rounded border border-border bg-surface-muted p-0.5">
            <button
              type="button"
              onClick={() => onOpsChartModeChange('sales')}
              className={`rounded-[3px] px-2 py-0.5 text-[11px] font-medium transition-colors cursor-pointer ${
                opsChartMode === 'sales'
                  ? 'bg-surface text-ink border border-border'
                  : 'border border-transparent text-ink-muted hover:text-ink'
              }`}
            >
              {isId ? 'Penjualan' : 'Sales'}
            </button>
            <button
              type="button"
              onClick={() => onOpsChartModeChange('inventory')}
              className={`rounded-[3px] px-2 py-0.5 text-[11px] font-medium transition-colors cursor-pointer ${
                opsChartMode === 'inventory'
                  ? 'bg-surface text-ink border border-border'
                  : 'border border-transparent text-ink-muted hover:text-ink'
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

      <div className="p-4">
        {isLoading ? (
          <CardSkeleton className="border-0 p-0" />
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
                <tr className="border-b border-border text-ink-muted">
                  <th scope="col" className="py-2 pr-3 font-medium">
                      {isId ? 'Periode' : 'Period'}
                    </th>
                  <th scope="col" className="py-2 px-3 text-right font-medium">
                      {isId ? 'Pesanan' : 'Orders'}
                    </th>
                  <th scope="col" className="py-2 pl-3 text-right font-medium">
                      {isId ? 'Total Penjualan' : 'Total Sales'}
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {salesInvSummary.salesSeries.map((row) => (
                    <tr
                      key={row.periodKey}
                    className="border-b border-border-subtle last:border-b-0"
                    >
                    <td className="py-2 pr-3 font-mono font-medium text-ink">
                        {row.periodKey}
                      </td>
                      <td className="py-2 px-3 text-right font-money text-ink-muted">
                        {row.orderCount}
                      </td>
                      <td className="py-2 pl-3 text-right font-money font-medium text-ink">
                        {formatCurrency(row.totalSalesAmount, baseCurrency, locale)}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          ) : (
          <div className="h-[220px] w-full">
              <ResponsiveContainer width="100%" height={220} minWidth={220}>
                <AreaChart
                  data={salesInvSummary.salesSeries}
                  margin={{ top: 8, right: 8, left: 0, bottom: 2 }}
                >
                <CartesianGrid strokeDasharray="3 3" stroke="var(--erp-border)" opacity={0.7} vertical={false} />
                  <XAxis
                    dataKey="periodKey"
                  tick={{ fontSize: 11, fill: 'var(--erp-ink-muted)' }}
                    axisLine={false}
                    tickLine={false}
                  />
                  <YAxis
                  tick={{ fontSize: 11, fill: 'var(--erp-ink-muted)' }}
                    tickFormatter={(v: number) => formatCompactAxisTick(v, locale)}
                    axisLine={false}
                    tickLine={false}
                    width={56}
                  />
                  <Tooltip content={<SalesTooltip currency={baseCurrency} locale={locale} />} />
                  <Area
                    type="monotone"
                    dataKey="chartSales"
                    stroke="var(--erp-chart-revenue)"
                    strokeWidth={2}
                    activeDot={{
                      r: 4,
                      fill: 'var(--erp-chart-revenue)',
                      stroke: 'var(--erp-surface)',
                      strokeWidth: 2,
                    }}
                  fill="var(--erp-chart-revenue)"
                    fillOpacity={0.12}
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
                  <tr className="border-b border-border text-ink-muted">
                    <th scope="col" className="py-2 pr-3 font-medium">
                    {isId ? 'Gudang' : 'Warehouse'}
                  </th>
                    <th scope="col" className="py-2 px-3 text-right font-medium">
                    {isId ? 'Stok Fisik' : 'On Hand'}
                  </th>
                    <th scope="col" className="py-2 pl-3 text-right font-medium">
                    {isId ? 'Tersedia' : 'Available'}
                  </th>
                </tr>
              </thead>
              <tbody>
                {salesInvSummary.warehouseSeries.map((row) => (
                  <tr
                    key={row.warehouseCode}
                      className="border-b border-border-subtle last:border-b-0"
                  >
                      <td className="py-2 pr-3 font-mono font-medium text-ink">
                      {row.warehouseCode}
                    </td>
                    <td className="py-2 px-3 text-right font-money text-ink-2">
                      {formatNumber(row.onHandQty, 2, locale)}
                    </td>
                    <td className="py-2 pl-3 text-right font-money font-medium text-ok">
                      {formatNumber(row.availableQty, 2, locale)}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : (
            <div className="h-[220px] w-full">
            <ResponsiveContainer width="100%" height={220} minWidth={220}>
              <BarChart
                data={salesInvSummary.warehouseSeries}
                margin={{ top: 8, right: 8, left: 0, bottom: 2 }}
              >
                  <CartesianGrid strokeDasharray="3 3" stroke="var(--erp-border)" opacity={0.7} vertical={false} />
                <XAxis
                  dataKey="warehouseCode"
                    tick={{ fontSize: 11, fill: 'var(--erp-ink-muted)' }}
                  axisLine={false}
                  tickLine={false}
                />
                <YAxis
                    tick={{ fontSize: 11, fill: 'var(--erp-ink-muted)' }}
                  tickFormatter={(v: number) => formatCompactAxisTick(v, locale)}
                  axisLine={false}
                  tickLine={false}
                  width={56}
                />
                <Tooltip content={<InventoryTooltip locale={locale} />} />
                <Bar
                  dataKey="chartOnHand"
                  name={isId ? 'Stok Fisik' : 'On Hand'}
                  fill="var(--erp-chart-asset)"
                  radius={[3, 3, 0, 0]}
                />
                <Bar
                  dataKey="chartAvailable"
                  name={isId ? 'Tersedia' : 'Available'}
                    fill="var(--erp-chart-revenue)"
                  radius={[3, 3, 0, 0]}
                />
              </BarChart>
            </ResponsiveContainer>
          </div>
        )}
      </div>
    </article>
  );
}
