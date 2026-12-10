import { useState } from 'react';
import { useMutation, useQuery } from '@tanstack/react-query';
import { Activity, Cpu, Play } from 'lucide-react';
import { toast } from 'sonner';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { Button } from '../../components/ui/Button';
import { FormField } from '../../components/ui/FormField';
import { Input } from '../../components/ui/Input';
import { Select } from '../../components/ui/Select';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { formatNumber } from '../../lib/decimal';
import {
  getWorkCenterCapacityLoad,
  runMrpPlan,
  type MrpPlanResult,
  type WorkCenterCapacityItem,
} from './api';
import type { BomRecord } from './types';

export interface MrpCapacityTabProps {
  activeOrgId: string;
  isActive: boolean;
  locale: 'id' | 'en';
  boms: BomRecord[];
  formatItem: (id: string) => string;
}

export function MrpCapacityTab({
  activeOrgId,
  isActive,
  locale,
  boms,
  formatItem,
}: MrpCapacityTabProps) {
  const isId = locale === 'id';
  const [horizonDays, setHorizonDays] = useState('5');
  const [selectedBomId, setSelectedBomId] = useState('');
  const [targetQty, setTargetQty] = useState('25');
  const [mrpResult, setMrpResult] = useState<MrpPlanResult | null>(null);

  const capacityQ = useQuery({
    queryKey: ['wc-capacity-load', activeOrgId, horizonDays],
    queryFn: () => getWorkCenterCapacityLoad(Number(horizonDays) || 5),
    enabled: Boolean(activeOrgId) && isActive,
    retry: false,
  });

  const mrpMutation = useMutation({
    mutationFn: runMrpPlan,
    onSuccess: (res) => {
      setMrpResult(res);
      toast.success(isId ? `MRP Live selesai (${res.shortageItemsCount} item kurang)` : 'MRP Live completed');
    },
    onError: (err) => toast.error(err instanceof Error ? err.message : 'MRP failed'),
  });

  const resolvedBomId = selectedBomId || boms[0]?.id || '';
  const rows = capacityQ.data?.data ?? [];

  const columns: ColumnDef<WorkCenterCapacityItem>[] = [
    {
      header: 'Work Center',
      accessorKey: 'code',
      width: '22%',
      cell: (r) => (
        <div className="text-xs">
          <div className="font-mono font-semibold text-brand-700 dark:text-brand-400">{r.code}</div>
          <div className="text-ink-muted">{r.name}</div>
        </div>
      ),
    },
    {
      header: isId ? 'Kapasitas (Jam)' : 'Available Hrs',
      accessorKey: 'availableHours',
      width: '15%',
      align: 'right',
      cell: (r) => <span className="font-mono tabular-nums">{formatNumber(r.availableHours, 2, locale)}</span>,
    },
    {
      header: isId ? 'Beban WO (Jam)' : 'Required Hrs',
      accessorKey: 'requiredHours',
      width: '15%',
      align: 'right',
      cell: (r) => <span className="font-mono font-semibold tabular-nums">{formatNumber(r.requiredHours, 2, locale)}</span>,
    },
    {
      header: 'Utilisasi %',
      accessorKey: 'utilizationPct',
      width: '14%',
      align: 'right',
      cell: (r) => (
        <span className={r.overloaded ? 'font-mono font-bold text-rose-600 tabular-nums' : 'font-mono text-emerald-600 tabular-nums'}>
          {r.utilizationPct}%
        </span>
      ),
    },
    {
      header: 'Status',
      accessorKey: 'overloaded',
      width: '14%',
      cell: (r) => (
        <StatusBadge
          status={r.overloaded ? 'OVERLOAD' : 'BALANCED'}
          label={r.overloaded ? 'Overloaded' : 'Balanced'}
          tone={r.overloaded ? 'danger' : 'success'}
        />
      ),
    },
    {
      header: isId ? 'Rekomendasi' : 'Recommendation',
      accessorKey: 'recommendation',
      width: '20%',
      cell: (r) => <span className="text-xs text-ink-secondary">{r.recommendation}</span>,
    },
  ];

  return (
    <div className="space-y-6 pt-2">
      <div className="rounded-xl border border-border-default bg-surface-base p-4 space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex items-center gap-2 text-sm font-semibold text-ink-primary">
            <Cpu className="h-4 w-4 text-brand-600" />
            <span>{isId ? 'MRP Live (Simulasi Kebutuhan Material)' : 'MRP Live (Material Requirements)'}</span>
          </div>
        </div>
        <div className="grid grid-cols-1 gap-3 sm:grid-cols-3 items-end">
          <FormField label="Bill of Materials" htmlFor="mrpBom">
            <Select
              id="mrpBom"
              value={resolvedBomId}
              onValueChange={setSelectedBomId}
              options={boms.length > 0 ? boms.map((b) => ({ value: b.id, label: `${b.code} (v${b.version})` })) : [{ value: '', label: 'No BOM' }]}
            />
          </FormField>
          <FormField label={isId ? 'Target Produksi Qty' : 'Target Qty'} htmlFor="mrpQty">
            <Input id="mrpQty" type="number" step="1" min="1" value={targetQty} onChange={(e) => setTargetQty(e.target.value)} />
          </FormField>
          <div>
            <Button
              variant="primary"
              size="sm"
              leftIcon={<Play className="h-3.5 w-3.5" />}
              isLoading={mrpMutation.isPending}
              disabled={!resolvedBomId}
              onClick={() => resolvedBomId && mrpMutation.mutate({ bomId: resolvedBomId, targetQty })}
            >
              {isId ? 'Jalankan MRP Live' : 'Run MRP Live'}
            </Button>
          </div>
        </div>
        {mrpResult ? (
          <div className="rounded-lg border border-border-subtle bg-surface-subtle p-3 space-y-2 text-xs">
            <div className="flex flex-wrap items-center justify-between font-mono">
              <span>BOM: <strong>{mrpResult.bomCode}</strong> · Target: <strong>{mrpResult.targetQty}</strong></span>
              <StatusBadge
                status={mrpResult.shortageItemsCount > 0 ? 'SHORTAGE' : 'OK'}
                label={`Shortages: ${mrpResult.shortageItemsCount}`}
                tone={mrpResult.shortageItemsCount > 0 ? 'warning' : 'success'}
              />
            </div>
            <div className="divide-y divide-border-subtle">
              {mrpResult.requirements.map((req) => (
                <div key={`${req.lineNo}-${req.componentItemId}`} className="flex items-center justify-between py-1.5 font-mono tabular-nums">
                  <span>#{req.lineNo} {formatItem(req.componentItemId)}</span>
                  <span>
                    Req: <strong>{req.requiredQty}</strong> · Shortage: <strong className={req.needsPurchase ? 'text-rose-600' : 'text-emerald-600'}>{req.shortageQty}</strong>
                  </span>
                </div>
              ))}
            </div>
          </div>
        ) : null}
      </div>

      <div className="space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex items-center gap-2 text-sm font-semibold text-ink-primary">
            <Activity className="h-4 w-4 text-emerald-600" />
            <span>{isId ? 'Capacity Leveling (Beban Work Center)' : 'Work Center Capacity Leveling'}</span>
          </div>
          <div className="w-40">
            <Select
              id="capHorizon"
              value={horizonDays}
              onValueChange={setHorizonDays}
              options={[
                { value: '5', label: isId ? 'Horizon 5 Hari' : '5-Day Horizon' },
                { value: '10', label: isId ? 'Horizon 10 Hari' : '10-Day Horizon' },
                { value: '30', label: isId ? 'Horizon 30 Hari' : '30-Day Horizon' },
              ]}
            />
          </div>
        </div>
        <VirtualizedTable
          data={rows}
          columns={columns}
          getRowId={(r) => r.workCenterId}
          isLoading={capacityQ.isLoading}
          error={capacityQ.error}
          onRetry={() => void capacityQ.refetch()}
          emptyTitle={isId ? 'Belum Ada Work Center' : 'No Work Centers'}
          emptyDescription={isId ? 'Tambahkan work center dan routing untuk memantau utilisasi beban.' : 'Define work centers and routing steps to analyze capacity load.'}
        />
      </div>
    </div>
  );
}
