import { useMemo, useState } from 'react';
import { Calculator } from 'lucide-react';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { AppDialog } from '../../components/ui/AppDialog';
import { Button } from '../../components/ui/Button';
import { FormField } from '../../components/ui/FormField';
import { Input } from '../../components/ui/Input';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { formatCurrency } from '../../lib/decimal';
import { exportToCsv } from '../../lib/export';
import type { PageMeta } from '../../types';
import { calculateBomCostRollup, type BomCostRollupResult } from './api';
import { BomDetailDrawer } from './ManufacturingDrawers';
import type { BomRecord } from './types';

export interface BomsTabProps {
  activeOrgId: string;
  boms: BomRecord[];
  pageMeta?: PageMeta;
  page: number;
  onPageChange: (page: number) => void;
  isLoading: boolean;
  error: unknown;
  onRetry: () => void;
  locale: 'id' | 'en';
  currencyCode?: string;
  formatItem: (id: string) => string;
}

export function BomsTab({
  activeOrgId,
  boms,
  pageMeta,
  page,
  onPageChange,
  isLoading,
  error,
  onRetry,
  locale,
  currencyCode = 'IDR',
  formatItem,
}: BomsTabProps) {
  const [search, setSearch] = useState('');
  const [selectedBomId, setSelectedBomId] = useState<string | null>(null);
  const [rollupBom, setRollupBom] = useState<BomRecord | null>(null);
  const [lotSize, setLotSize] = useState('10');
  const [rollupLoading, setRollupLoading] = useState(false);
  const [rollupError, setRollupError] = useState<string | null>(null);
  const [rollupResult, setRollupResult] = useState<BomCostRollupResult | null>(null);

  const runRollup = async (bom: BomRecord, sizeStr: string) => {
    setRollupLoading(true);
    setRollupError(null);
    try {
      const res = await calculateBomCostRollup(bom.id, { lotSize: sizeStr });
      setRollupResult(res);
    } catch (err) {
      setRollupError(err instanceof Error ? err.message : 'Cost roll-up failed');
    } finally {
      setRollupLoading(false);
    }
  };

  const filteredBoms = useMemo(() => {
    const q = search.trim().toLowerCase();
    if (!q) return boms;
    return boms.filter(
      (b) => b.code.toLowerCase().includes(q) || formatItem(b.productItemId).toLowerCase().includes(q)
    );
  }, [boms, search, formatItem]);

  const columns: ColumnDef<BomRecord>[] = [
    {
      header: 'BOM Code',
      accessorKey: 'code',
      width: '20%',
      cell: (row) => (
        <span className="font-mono font-semibold text-brand-700 dark:text-brand-400">
          {row.code}
        </span>
      ),
    },
    {
      header: 'Product Item',
      accessorKey: 'productItemId',
      width: '40%',
      cell: (row) => <span className="font-medium">{formatItem(row.productItemId)}</span>,
    },
    {
      header: 'Version',
      accessorKey: 'version',
      width: '13%',
      align: 'center',
      cell: (row) => <span className="font-mono text-xs font-semibold">v{row.version}</span>,
    },
    {
      header: 'Status',
      accessorKey: 'isActive',
      width: '14%',
      cell: (row) => (
        <StatusBadge
          status={row.isActive ? 'ACTIVE' : 'INACTIVE'}
          label={row.isActive ? 'Active' : 'Inactive'}
          tone={row.isActive ? 'success' : 'neutral'}
        />
      ),
    },
    {
      header: 'Row Ver',
      accessorKey: 'rowVersion',
      width: '10%',
      align: 'center',
      cell: (row) => <span className="font-mono text-xs text-ink-muted">v{row.rowVersion}</span>,
    },
    {
      header: 'CO-PC',
      accessorKey: 'id',
      width: '16%',
      align: 'right',
      cell: (row) => (
        <Button
          variant="outline"
          size="sm"
          leftIcon={<Calculator className="h-3.5 w-3.5" />}
          onClick={(e) => {
            e.stopPropagation();
            setRollupBom(row);
            setRollupResult(null);
            setRollupError(null);
            void runRollup(row, lotSize);
          }}
        >
          Cost Roll-Up
        </Button>
      ),
    },
  ];

  return (
    <>
      <VirtualizedTable
        data={filteredBoms}
        columns={columns}
        getRowId={(r) => r.id}
        isLoading={isLoading}
        error={error}
        onRetry={onRetry}
        onRowClick={(row) => setSelectedBomId(row.id)}
        emptyTitle="No Bills of Materials"
        emptyDescription="Define product recipes with component quantities and units of measure."
        toolbar={{
          searchValue: search,
          onSearchChange: setSearch,
          searchPlaceholder: 'Search BOM code or product...',
          onExportCsv: () =>
            exportToCsv(
              filteredBoms,
              [
                { header: 'BOM Code', accessor: (r) => r.code },
                { header: 'Product', accessor: (r) => formatItem(r.productItemId) },
                { header: 'Version', accessor: (r) => r.version },
                { header: 'Active', accessor: (r) => (r.isActive ? 'Yes' : 'No') },
              ],
              'manufacturing-boms.csv'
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

      <BomDetailDrawer
        activeOrgId={activeOrgId}
        selectedBomId={selectedBomId}
        onClose={() => setSelectedBomId(null)}
        locale={locale}
        formatItem={formatItem}
      />

      <AppDialog
        open={rollupBom !== null}
        onOpenChange={(o) => !o && setRollupBom(null)}
        title={`CO-PC Standard Cost Roll-Up — ${rollupBom?.code ?? ''}`}
        size="lg"
      >
        <div className="space-y-4">
          <div className="flex items-end gap-3">
            <div className="w-44">
              <FormField label={locale === 'id' ? 'Ukuran Lot Produksi' : 'Costing Lot Size'} htmlFor="copcLotSize">
                <Input
                  id="copcLotSize"
                  type="number"
                  step="1"
                  min="1"
                  value={lotSize}
                  onChange={(e) => setLotSize(e.target.value)}
                />
              </FormField>
            </div>
            <Button
              variant="primary"
              size="sm"
              isLoading={rollupLoading}
              onClick={() => rollupBom && void runRollup(rollupBom, lotSize)}
            >
              {locale === 'id' ? 'Hitung Ulang' : 'Recalculate'}
            </Button>
          </div>

          {rollupError ? (
            <p className="rounded border border-rose-200 bg-rose-50 px-3 py-2 text-xs text-rose-700 dark:border-rose-900 dark:bg-rose-950/40 dark:text-rose-300">
              {rollupError}
            </p>
          ) : null}

          {rollupResult ? (
            <div className="space-y-3">
              <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
                <div className="rounded-lg border border-border-default bg-surface-subtle p-3">
                  <div className="text-[11px] text-ink-muted">Material / Unit</div>
                  <div className="mt-1 font-mono text-sm font-semibold tabular-nums">
                    {formatCurrency(rollupResult.materialCostPerUnit, currencyCode, locale)}
                  </div>
                </div>
                <div className="rounded-lg border border-border-default bg-surface-subtle p-3">
                  <div className="text-[11px] text-ink-muted">Conversion / Unit</div>
                  <div className="mt-1 font-mono text-sm font-semibold tabular-nums">
                    {formatCurrency(rollupResult.conversionCostPerUnit, currencyCode, locale)}
                  </div>
                </div>
                <div className="rounded-lg border border-brand-200 bg-brand-50/40 p-3 dark:border-brand-900 dark:bg-brand-950/20">
                  <div className="text-[11px] text-ink-muted">Std Cost / Unit</div>
                  <div className="mt-1 font-mono text-sm font-bold text-brand-700 dark:text-brand-400 tabular-nums">
                    {formatCurrency(rollupResult.totalStandardCostPerUnit, currencyCode, locale)}
                  </div>
                </div>
                <div className="rounded-lg border border-border-default bg-surface-subtle p-3">
                  <div className="text-[11px] text-ink-muted">Lot Total ({rollupResult.lotSize})</div>
                  <div className="mt-1 font-mono text-sm font-semibold tabular-nums">
                    {formatCurrency(rollupResult.lotTotalCost, currencyCode, locale)}
                  </div>
                </div>
              </div>

              <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 text-xs">
                <div className="rounded border border-border-default p-3 space-y-1.5">
                  <div className="font-semibold text-ink-primary">Material Components ({rollupResult.materialLines.length})</div>
                  {rollupResult.materialLines.map((m) => (
                    <div key={m.componentItemId} className="flex justify-between font-mono tabular-nums text-ink-secondary">
                      <span>{formatItem(m.componentItemId)} × {m.qtyPerUnit}</span>
                      <span>{formatCurrency(m.extendedCost, currencyCode, locale)}</span>
                    </div>
                  ))}
                </div>
                <div className="rounded border border-border-default p-3 space-y-1.5">
                  <div className="font-semibold text-ink-primary">Routing Operations ({rollupResult.routingLines.length})</div>
                  {rollupResult.routingLines.map((rt) => (
                    <div key={rt.stepNo} className="flex justify-between font-mono tabular-nums text-ink-secondary">
                      <span>#{rt.stepNo} {rt.operationName} ({rt.workCenterCode})</span>
                      <span>{formatCurrency(rt.costPerUnit, currencyCode, locale)}</span>
                    </div>
                  ))}
                </div>
              </div>
            </div>
          ) : null}
        </div>
      </AppDialog>
    </>
  );
}
