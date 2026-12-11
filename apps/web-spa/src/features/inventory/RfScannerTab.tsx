import { useState } from 'react';
import { useMutation } from '@tanstack/react-query';
import { Barcode, CheckCircle2, ScanLine } from 'lucide-react';
import { toast } from 'sonner';
import { Button } from '../../components/ui/Button';
import { FormField } from '../../components/ui/FormField';
import { Input } from '../../components/ui/Input';
import { Select } from '../../components/ui/Select';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { useBarcodeScanner } from '../../lib/use-barcode-scanner';
import { createStockMovement } from './api';
import type { MovementType } from './types';

export interface RfScannerTabProps {
  canWrite: boolean;
  locale: 'id' | 'en';
  defaultWarehouseId: string;
  warehouseSelectOptions: Array<{ value: string; label: string }>;
  itemComboboxOptions: Array<{ value: string; label: string }>;
  onPosted: () => void;
}

type RfMode = 'Putaway' | 'Picking' | 'CycleCount';

const MODE_TO_MOVEMENT: Record<RfMode, MovementType> = {
  Putaway: 'Receipt',
  Picking: 'Issue',
  CycleCount: 'Adjustment',
};

interface ScanLogItem {
  id: string;
  mode: RfMode;
  barcode: string;
  qty: string;
  timestamp: string;
}

export function RfScannerTab({
  canWrite,
  locale,
  defaultWarehouseId,
  warehouseSelectOptions,
  itemComboboxOptions,
  onPosted,
}: RfScannerTabProps) {
  const isId = locale === 'id';
  const [mode, setMode] = useState<RfMode>('Putaway');
  const [warehouseId, setWarehouseId] = useState(defaultWarehouseId);
  const [itemId, setItemId] = useState('');
  const [barcode, setBarcode] = useState('');
  const [binCode, setBinCode] = useState('');
  const [qty, setQty] = useState('1');
  const [scanLogs, setScanLogs] = useState<ScanLogItem[]>([]);

  const resolvedWh = warehouseId || defaultWarehouseId || warehouseSelectOptions.find((w) => w.value !== 'ALL')?.value || '';
  const resolvedItem = itemId || itemComboboxOptions[0]?.value || '';

  useBarcodeScanner((code) => {
    setBarcode(code);
    const needle = code.toLowerCase();
    const matched = itemComboboxOptions.find(
      (i) => i.value.toLowerCase() === needle || i.label.toLowerCase().includes(needle)
    );
    if (matched) {
      setItemId(matched.value);
    }
    toast.info(isId ? `Barcode dipindai: ${code}` : `Barcode scanned: ${code}`);
  });

  const postMutation = useMutation({
    mutationFn: createStockMovement,
    onSuccess: (_res, vars) => {
      const entry: ScanLogItem = {
        id: crypto.randomUUID(),
        mode,
        barcode: barcode.trim() || vars.itemId,
        qty: vars.quantity,
        timestamp: new Date().toLocaleTimeString(),
      };
      setScanLogs((prev) => [entry, ...prev].slice(0, 12));
      setBarcode('');
      toast.success(isId ? `Scan ${mode} berhasil diposting` : `RF ${mode} posted`);
      onPosted();
    },
    onError: (err) => toast.error(err instanceof Error ? err.message : 'Scan post failed'),
  });

  const handleScanSubmit = (e?: React.FormEvent) => {
    e?.preventDefault();
    if (!canWrite) {
      toast.error(isId ? 'Izin inventory:write dibutuhkan' : 'inventory:write required');
      return;
    }
    const cleanScan = barcode.trim();
    const matched = cleanScan
      ? itemComboboxOptions.find(
          (i) =>
            i.value === cleanScan ||
            i.label.toLowerCase().includes(cleanScan.toLowerCase())
        )
      : undefined;
    const targetItem = matched?.value ?? resolvedItem;
    if (!resolvedWh || !targetItem) {
      toast.error(isId ? 'Pilih gudang dan SKU terlebih dahulu' : 'Select warehouse and item');
      return;
    }
    postMutation.mutate({
      warehouseId: resolvedWh,
      itemId: targetItem,
      movementType: MODE_TO_MOVEMENT[mode],
      quantity: qty,
      sourceDocumentRef: `RF-${mode.toUpperCase()}${binCode ? `@${binCode.trim()}` : ''}${cleanScan ? `:${cleanScan}` : ''}`,
    });
  };

  return (
    <div className="space-y-5 pt-2 max-w-2xl">
      <div className="rounded-xl border border-border-default bg-surface-base p-4 space-y-4">
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-2 text-sm font-semibold text-ink-primary">
            <ScanLine className="h-5 w-5 text-brand-600" />
            <span>{isId ? 'RF / Barcode Mobile Scanner Gudang' : 'RF / Barcode Handheld Mode'}</span>
          </div>
          <StatusBadge status={mode.toUpperCase()} label={`Mode: ${mode}`} tone="info" />
        </div>

        <div className="grid grid-cols-3 gap-2">
          {(['Putaway', 'Picking', 'CycleCount'] as RfMode[]).map((m) => (
            <button
              key={m}
              type="button"
              onClick={() => setMode(m)}
              className={`min-h-[44px] rounded-lg border px-3 text-xs font-semibold transition-colors cursor-pointer ${
                mode === m
                  ? 'border-brand-600 bg-brand-600 text-white'
                  : 'border-border-default bg-surface-subtle text-ink-primary hover:bg-bg-hover'
              }`}
            >
              {m}
            </button>
          ))}
        </div>

        <form onSubmit={handleScanSubmit} className="space-y-4">
          <FormField label={isId ? 'Scan Barcode SKU / Batch (Tekan Enter)' : 'Scan SKU / Batch Barcode (Enter)'} htmlFor="rfBarcode">
            <div className="relative">
              <Barcode className="pointer-events-none absolute left-3 top-3.5 h-4 w-4 text-ink-muted" />
              <Input
                id="rfBarcode"
                className="min-h-[44px] pl-9 font-mono text-sm"
                value={barcode}
                onChange={(e) => setBarcode(e.target.value)}
                placeholder={isId ? 'Scan kode SKU / nomor batch...' : 'Scan SKU / batch barcode...'}
              />
            </div>
          </FormField>

          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <FormField label={isId ? 'Gudang' : 'Warehouse'} htmlFor="rfWh">
              <Select
                id="rfWh"
                value={resolvedWh}
                onValueChange={setWarehouseId}
                options={warehouseSelectOptions.filter((o) => o.value !== 'ALL')}
              />
            </FormField>
            <FormField label="Storage Bin" htmlFor="rfBin">
              <Input
                id="rfBin"
                className="min-h-[40px] font-mono"
                value={binCode}
                onChange={(e) => setBinCode(e.target.value)}
                placeholder="BIN-A01-01"
              />
            </FormField>
          </div>

          <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
            <div className="sm:col-span-2">
              <FormField label="Item / SKU" htmlFor="rfItem">
                <Select
                  id="rfItem"
                  value={resolvedItem}
                  onValueChange={setItemId}
                  options={itemComboboxOptions}
                />
              </FormField>
            </div>
            <FormField label="Qty" htmlFor="rfQty">
              <Input
                id="rfQty"
                type="number"
                step="0.01"
                min="0.01"
                className="min-h-[40px] font-mono"
                value={qty}
                onChange={(e) => setQty(e.target.value)}
                required
              />
            </FormField>
          </div>

          <Button
            type="submit"
            variant="primary"
            className="w-full min-h-[44px]"
            isLoading={postMutation.isPending}
            disabled={!canWrite}
            leftIcon={<CheckCircle2 className="h-4 w-4" />}
          >
            {isId ? `Konfirmasi Scan (${mode})` : `Confirm RF ${mode}`}
          </Button>
        </form>
      </div>

      {scanLogs.length > 0 ? (
        <div className="rounded-xl border border-border-default bg-surface-base p-4 space-y-2">
          <div className="text-xs font-semibold text-ink-secondary">
            {isId ? 'Riwayat Scan Sesi Ini' : 'Session Scan Log'}
          </div>
          <div className="divide-y divide-border-subtle text-xs font-mono tabular-nums">
            {scanLogs.map((log) => (
              <div key={log.id} className="flex items-center justify-between py-1.5">
                <span>[{log.timestamp}] {log.mode} · {log.barcode}</span>
                <span className="font-semibold text-emerald-600">Qty {log.qty}</span>
              </div>
            ))}
          </div>
        </div>
      ) : null}
    </div>
  );
}
