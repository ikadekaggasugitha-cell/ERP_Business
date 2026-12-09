import { useMemo, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Boxes, MapPin, Plus, Route } from 'lucide-react';
import { toast } from 'sonner';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { AppDialog } from '../../components/ui/AppDialog';
import { Button } from '../../components/ui/Button';
import { FormField } from '../../components/ui/FormField';
import { Input } from '../../components/ui/Input';
import { Select } from '../../components/ui/Select';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { formatNumber } from '@/lib/decimal';
import {
  buildPickPlan,
  createStockBatch,
  createStorageBin,
  listStockBatches,
  listStorageBins,
  type PickPlanResult,
  type StockBatchRecord,
  type StorageBinRecord,
} from './api';

export interface EwmBinsBatchesTabProps {
  activeOrgId: string;
  isActive: boolean;
  canWrite: boolean;
  locale: 'id' | 'en';
  defaultWarehouseId: string;
  warehouseSelectOptions: Array<{ value: string; label: string }>;
  itemComboboxOptions: Array<{ value: string; label: string }>;
  formatWarehouseLabel: (id: string) => string;
  formatItemLabel: (id: string) => string;
}

function batchTone(status: string): 'success' | 'warning' | 'danger' | 'neutral' {
  if (status === 'Unrestricted') return 'success';
  if (status === 'QualityInspection') return 'warning';
  if (status === 'Blocked' || status === 'Expired') return 'danger';
  return 'neutral';
}

export function EwmBinsBatchesTab({
  activeOrgId,
  isActive,
  canWrite,
  locale,
  defaultWarehouseId,
  warehouseSelectOptions,
  itemComboboxOptions,
  formatWarehouseLabel,
  formatItemLabel,
}: EwmBinsBatchesTabProps) {
  const qc = useQueryClient();
  const isId = locale === 'id';
  const [whFilter, setWhFilter] = useState('ALL');
  const [binOpen, setBinOpen] = useState(false);
  const [batchOpen, setBatchOpen] = useState(false);
  const [pickOpen, setPickOpen] = useState(false);

  const [binWhId, setBinWhId] = useState(defaultWarehouseId);
  const [binCode, setBinCode] = useState('');
  const [binZone, setBinZone] = useState('Pick');
  const [binAisle, setBinAisle] = useState('A1');
  const [binRack, setBinRack] = useState('R1');
  const [binMaxCap, setBinMaxCap] = useState('1000');

  const [batchWhId, setBatchWhId] = useState(defaultWarehouseId);
  const [batchBinId, setBatchBinId] = useState('');
  const [batchItemId, setBatchItemId] = useState('');
  const [batchNo, setBatchNo] = useState('');
  const [batchExpiry, setBatchExpiry] = useState('');
  const [batchQty, setBatchQty] = useState('100');

  const [pickWhId, setPickWhId] = useState(defaultWarehouseId);
  const [pickItemId, setPickItemId] = useState('');
  const [pickQty, setPickQty] = useState('50');
  const [pickStrategy, setPickStrategy] = useState<'FEFO' | 'FIFO'>('FEFO');
  const [pickResult, setPickResult] = useState<PickPlanResult | null>(null);

  const binsQuery = useQuery({
    queryKey: ['ewm-bins', activeOrgId, whFilter],
    queryFn: () => listStorageBins(whFilter),
    enabled: Boolean(activeOrgId) && isActive,
    retry: false,
  });

  const batchesQuery = useQuery({
    queryKey: ['ewm-batches', activeOrgId, whFilter],
    queryFn: () => listStockBatches(whFilter),
    enabled: Boolean(activeOrgId) && isActive,
    retry: false,
  });

  const bins = useMemo(() => binsQuery.data?.items ?? [], [binsQuery.data?.items]);
  const batches = useMemo(() => batchesQuery.data?.items ?? [], [batchesQuery.data?.items]);

  const binOptions = useMemo(
    () => bins.map((b) => ({ value: b.id, label: `${b.code} (${b.zone})` })),
    [bins]
  );

  const createBinMutation = useMutation({
    mutationFn: createStorageBin,
    onSuccess: () => {
      toast.success(isId ? 'Storage Bin dibuat' : 'Storage Bin created');
      setBinOpen(false);
      setBinCode('');
      void qc.invalidateQueries({ queryKey: ['ewm-bins'] });
    },
    onError: (err) => toast.error(err instanceof Error ? err.message : 'Failed'),
  });

  const createBatchMutation = useMutation({
    mutationFn: createStockBatch,
    onSuccess: () => {
      toast.success(isId ? 'Batch / Serial ditambahkan' : 'Stock Batch created');
      setBatchOpen(false);
      setBatchNo('');
      void qc.invalidateQueries({ queryKey: ['ewm-batches'] });
    },
    onError: (err) => toast.error(err instanceof Error ? err.message : 'Failed'),
  });

  const pickPlanMutation = useMutation({
    mutationFn: buildPickPlan,
    onSuccess: (res) => setPickResult(res),
    onError: (err) => toast.error(err instanceof Error ? err.message : 'Pick plan failed'),
  });

  const binColumns: ColumnDef<StorageBinRecord>[] = [
    {
      header: isId ? 'Kode Bin' : 'Bin Code',
      accessorKey: 'code',
      width: '18%',
      cell: (r) => <span className="font-mono font-semibold text-brand-700 dark:text-brand-400">{r.code}</span>,
    },
    {
      header: isId ? 'Gudang' : 'Warehouse',
      accessorKey: 'warehouseId',
      width: '28%',
      cell: (r) => <span>{formatWarehouseLabel(r.warehouseId)}</span>,
    },
    {
      header: 'Zone',
      accessorKey: 'zone',
      width: '16%',
      cell: (r) => <StatusBadge status={r.zone} tone="info" />,
    },
    {
      header: isId ? 'Aisle / Rack' : 'Location',
      accessorKey: 'aisle',
      width: '18%',
      cell: (r) => (
        <span className="font-mono text-xs text-ink-muted">
          {[r.aisle, r.rack, r.binLevel].filter(Boolean).join('-') || '—'}
        </span>
      ),
    },
    {
      header: isId ? 'Kapasitas Max' : 'Max Capacity',
      accessorKey: 'maxCapacity',
      width: '20%',
      align: 'right',
      cell: (r) => <span className="font-mono tabular-nums">{formatNumber(r.maxCapacity, 2, locale)}</span>,
    },
  ];

  const batchColumns: ColumnDef<StockBatchRecord>[] = [
    {
      header: isId ? 'No. Batch' : 'Batch No',
      accessorKey: 'batchNo',
      width: '18%',
      cell: (r) => <span className="font-mono font-semibold">{r.batchNo}</span>,
    },
    {
      header: 'Item / SKU',
      accessorKey: 'itemId',
      width: '24%',
      cell: (r) => <span>{formatItemLabel(r.itemId)}</span>,
    },
    {
      header: isId ? 'Kedaluwarsa' : 'Expiry Date',
      accessorKey: 'expiryDate',
      width: '14%',
      cell: (r) => <span className="font-mono text-xs tabular-nums">{r.expiryDate || '—'}</span>,
    },
    {
      header: 'On Hand',
      accessorKey: 'onHandQty',
      width: '14%',
      align: 'right',
      cell: (r) => <span className="font-mono font-semibold tabular-nums">{formatNumber(r.onHandQty, 2, locale)}</span>,
    },
    {
      header: isId ? 'Karantina' : 'Quarantine',
      accessorKey: 'quarantineQty',
      width: '14%',
      align: 'right',
      cell: (r) => <span className="font-mono text-xs tabular-nums text-amber-600">{formatNumber(r.quarantineQty, 2, locale)}</span>,
    },
    {
      header: 'Status',
      accessorKey: 'status',
      width: '16%',
      cell: (r) => <StatusBadge status={r.status} tone={batchTone(r.status)} />,
    },
  ];

  const resolvedItem = itemComboboxOptions[0]?.value ?? '';
  const resolvedWh = defaultWarehouseId || warehouseSelectOptions.find((o) => o.value !== 'ALL')?.value || '';

  return (
    <div className="space-y-6 pt-2">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="w-60">
          <Select
            id="ewmWhFilter"
            value={whFilter}
            onValueChange={setWhFilter}
            options={warehouseSelectOptions}
          />
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Button
            variant="outline"
            size="sm"
            leftIcon={<Route className="h-4 w-4" />}
            onClick={() => {
              setPickWhId(resolvedWh);
              setPickItemId(resolvedItem);
              setPickResult(null);
              setPickOpen(true);
            }}
          >
            {isId ? 'Simulasi Pick FEFO/FIFO' : 'FEFO/FIFO Pick Plan'}
          </Button>
          {canWrite ? (
            <>
              <Button
                variant="outline"
                size="sm"
                leftIcon={<MapPin className="h-4 w-4" />}
                onClick={() => {
                  setBinWhId(resolvedWh);
                  setBinOpen(true);
                }}
              >
                {isId ? 'Tambah Storage Bin' : 'New Storage Bin'}
              </Button>
              <Button
                variant="primary"
                size="sm"
                leftIcon={<Plus className="h-4 w-4" />}
                onClick={() => {
                  setBatchWhId(resolvedWh);
                  setBatchItemId(resolvedItem);
                  setBatchOpen(true);
                }}
              >
                {isId ? 'Registrasi Batch' : 'Register Batch'}
              </Button>
            </>
          ) : null}
        </div>
      </div>

      <div className="space-y-3">
        <div className="flex items-center gap-2 text-sm font-semibold text-ink-primary">
          <MapPin className="h-4 w-4 text-brand-600" />
          <span>{isId ? 'Lokasi Rak Gudang (EWM Storage Bins)' : 'Warehouse Storage Bins'}</span>
        </div>
        <VirtualizedTable
          data={bins}
          columns={binColumns}
          getRowId={(r) => r.id}
          isLoading={binsQuery.isLoading}
          error={binsQuery.error}
          onRetry={() => void binsQuery.refetch()}
          emptyTitle={isId ? 'Belum Ada Storage Bin' : 'No Storage Bins'}
          emptyDescription={isId ? 'Tambahkan koordinat zona, aisle, dan rack gudang.' : 'Define warehouse zone, aisle, and rack bins.'}
        />
      </div>

      <div className="space-y-3">
        <div className="flex items-center gap-2 text-sm font-semibold text-ink-primary">
          <Boxes className="h-4 w-4 text-emerald-600" />
          <span>{isId ? 'Batch & Serial Persediaan' : 'Stock Batches & Serials'}</span>
        </div>
        <VirtualizedTable
          data={batches}
          columns={batchColumns}
          getRowId={(r) => r.id}
          isLoading={batchesQuery.isLoading}
          error={batchesQuery.error}
          onRetry={() => void batchesQuery.refetch()}
          emptyTitle={isId ? 'Belum Ada Batch Stok' : 'No Stock Batches'}
          emptyDescription={isId ? 'Registrasikan nomor batch/lot beserta tanggal kedaluwarsa untuk FEFO.' : 'Register batch numbers and expiry dates for FEFO tracking.'}
        />
      </div>

      <AppDialog
        open={binOpen}
        onOpenChange={setBinOpen}
        title={isId ? 'Buat Storage Bin (EWM)' : 'Create Storage Bin'}
        size="md"
      >
        <form
          onSubmit={(e) => {
            e.preventDefault();
            createBinMutation.mutate({
              warehouseId: binWhId || resolvedWh,
              code: binCode.trim(),
              zone: binZone,
              aisle: binAisle.trim() || undefined,
              rack: binRack.trim() || undefined,
              maxCapacity: binMaxCap,
            });
          }}
          className="space-y-4"
        >
          <FormField label={isId ? 'Gudang' : 'Warehouse'} htmlFor="binWh" required>
            <Select
              id="binWh"
              value={binWhId || resolvedWh}
              onValueChange={setBinWhId}
              options={warehouseSelectOptions.filter((o) => o.value !== 'ALL')}
            />
          </FormField>
          <div className="grid grid-cols-2 gap-3">
            <FormField label={isId ? 'Kode Bin' : 'Bin Code'} htmlFor="binCode" required>
              <Input id="binCode" value={binCode} onChange={(e) => setBinCode(e.target.value)} placeholder="BIN-A01-01" required />
            </FormField>
            <FormField label="Zone" htmlFor="binZone" required>
              <Select
                id="binZone"
                value={binZone}
                onValueChange={setBinZone}
                options={[
                  { value: 'Pick', label: 'Pick' },
                  { value: 'Bulk', label: 'Bulk' },
                  { value: 'Receiving', label: 'Receiving' },
                  { value: 'Quarantine', label: 'Quarantine' },
                  { value: 'Shipping', label: 'Shipping' },
                ]}
              />
            </FormField>
          </div>
          <div className="grid grid-cols-3 gap-3">
            <FormField label="Aisle" htmlFor="binAisle">
              <Input id="binAisle" value={binAisle} onChange={(e) => setBinAisle(e.target.value)} />
            </FormField>
            <FormField label="Rack" htmlFor="binRack">
              <Input id="binRack" value={binRack} onChange={(e) => setBinRack(e.target.value)} />
            </FormField>
            <FormField label={isId ? 'Kapasitas Max' : 'Max Cap'} htmlFor="binCap">
              <Input id="binCap" type="number" step="0.01" value={binMaxCap} onChange={(e) => setBinMaxCap(e.target.value)} />
            </FormField>
          </div>
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" onClick={() => setBinOpen(false)}>Cancel</Button>
            <Button type="submit" variant="primary" isLoading={createBinMutation.isPending}>Save</Button>
          </div>
        </form>
      </AppDialog>

      <AppDialog
        open={batchOpen}
        onOpenChange={setBatchOpen}
        title={isId ? 'Registrasi Stock Batch' : 'Register Stock Batch'}
        size="md"
      >
        <form
          onSubmit={(e) => {
            e.preventDefault();
            createBatchMutation.mutate({
              warehouseId: batchWhId || resolvedWh,
              storageBinId: batchBinId || undefined,
              itemId: batchItemId || resolvedItem,
              batchNo: batchNo.trim(),
              expiryDate: batchExpiry || undefined,
              onHandQty: batchQty,
              status: 'Unrestricted',
            });
          }}
          className="space-y-4"
        >
          <div className="grid grid-cols-2 gap-3">
            <FormField label={isId ? 'Gudang' : 'Warehouse'} htmlFor="batchWh" required>
              <Select
                id="batchWh"
                value={batchWhId || resolvedWh}
                onValueChange={setBatchWhId}
                options={warehouseSelectOptions.filter((o) => o.value !== 'ALL')}
              />
            </FormField>
            <FormField label="Storage Bin" htmlFor="batchBin">
              <Select
                id="batchBin"
                value={batchBinId}
                onValueChange={setBatchBinId}
                options={[{ value: '', label: '—' }, ...binOptions]}
              />
            </FormField>
          </div>
          <FormField label="Item / SKU" htmlFor="batchItem" required>
            <Select
              id="batchItem"
              value={batchItemId || resolvedItem}
              onValueChange={setBatchItemId}
              options={itemComboboxOptions}
            />
          </FormField>
          <div className="grid grid-cols-3 gap-3">
            <FormField label={isId ? 'No. Batch' : 'Batch No'} htmlFor="batchNo" required>
              <Input id="batchNo" value={batchNo} onChange={(e) => setBatchNo(e.target.value)} placeholder="BATCH-2612-01" required />
            </FormField>
            <FormField label={isId ? 'Tgl Kedaluwarsa' : 'Expiry Date'} htmlFor="batchExp">
              <Input id="batchExp" type="date" value={batchExpiry} onChange={(e) => setBatchExpiry(e.target.value)} />
            </FormField>
            <FormField label="Qty" htmlFor="batchQty" required>
              <Input id="batchQty" type="number" step="0.01" value={batchQty} onChange={(e) => setBatchQty(e.target.value)} required />
            </FormField>
          </div>
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" onClick={() => setBatchOpen(false)}>Cancel</Button>
            <Button type="submit" variant="primary" isLoading={createBatchMutation.isPending}>Save</Button>
          </div>
        </form>
      </AppDialog>

      <AppDialog
        open={pickOpen}
        onOpenChange={setPickOpen}
        title={isId ? 'Simulasi Pick Plan FEFO / FIFO' : 'FEFO / FIFO Pick Plan Simulator'}
        size="lg"
      >
        <div className="space-y-4">
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-4">
            <FormField label={isId ? 'Gudang' : 'Warehouse'} htmlFor="pickWh">
              <Select
                id="pickWh"
                value={pickWhId || resolvedWh}
                onValueChange={setPickWhId}
                options={warehouseSelectOptions.filter((o) => o.value !== 'ALL')}
              />
            </FormField>
            <FormField label="Item" htmlFor="pickItem">
              <Select
                id="pickItem"
                value={pickItemId || resolvedItem}
                onValueChange={setPickItemId}
                options={itemComboboxOptions}
              />
            </FormField>
            <FormField label="Qty" htmlFor="pickQty">
              <Input id="pickQty" type="number" step="0.01" value={pickQty} onChange={(e) => setPickQty(e.target.value)} />
            </FormField>
            <FormField label="Strategy" htmlFor="pickStrat">
              <Select
                id="pickStrat"
                value={pickStrategy}
                onValueChange={(v) => setPickStrategy(v as 'FEFO' | 'FIFO')}
                options={[
                  { value: 'FEFO', label: 'FEFO (Expiry First)' },
                  { value: 'FIFO', label: 'FIFO (Oldest First)' },
                ]}
              />
            </FormField>
          </div>
          <div className="flex justify-end">
            <Button
              variant="primary"
              size="sm"
              isLoading={pickPlanMutation.isPending}
              onClick={() =>
                pickPlanMutation.mutate({
                  warehouseId: pickWhId || resolvedWh,
                  itemId: pickItemId || resolvedItem,
                  requiredQty: pickQty,
                  strategy: pickStrategy,
                })
              }
            >
              {isId ? 'Hitung Rute Pick' : 'Compute Pick Plan'}
            </Button>
          </div>
          {pickResult ? (
            <div className="rounded-lg border border-border-default bg-surface-subtle p-4 space-y-3">
              <div className="flex flex-wrap gap-6 text-xs font-mono tabular-nums">
                <span>Strategy: <strong>{pickResult.strategy}</strong></span>
                <span>Allocated: <strong className="text-emerald-600">{formatNumber(pickResult.allocatedQty, 2, locale)}</strong></span>
                <span>Shortage: <strong className="text-rose-600">{formatNumber(pickResult.shortageQty, 2, locale)}</strong></span>
              </div>
              <div className="space-y-1 text-xs">
                {pickResult.lines.length === 0 ? (
                  <p className="text-ink-muted">{isId ? 'Tidak ada batch unrestricted yang tersedia.' : 'No unrestricted batches available.'}</p>
                ) : (
                  pickResult.lines.map((l) => (
                    <div key={l.batchId} className="flex items-center justify-between rounded border border-border-subtle bg-surface-base px-3 py-1.5 font-mono tabular-nums">
                      <span>{l.batchNo} {l.expiryDate ? `(Exp: ${l.expiryDate})` : ''}</span>
                      <span>Pick: <strong>{formatNumber(l.pickQty, 2, locale)}</strong> / {formatNumber(l.availableQty, 2, locale)}</span>
                    </div>
                  ))
                )}
              </div>
            </div>
          ) : null}
        </div>
      </AppDialog>
    </div>
  );
}
