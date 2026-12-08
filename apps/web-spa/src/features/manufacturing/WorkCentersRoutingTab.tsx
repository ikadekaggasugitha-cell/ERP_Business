import { useMemo, useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Cog, Plus, Trash2 } from 'lucide-react';
import { toast } from 'sonner';
import { VirtualizedTable, type ColumnDef } from '@/components/data-table/VirtualizedTable';
import { AppDialog } from '@/components/ui/AppDialog';
import { Button } from '@/components/ui/Button';
import { FormField } from '@/components/ui/FormField';
import { Input } from '@/components/ui/Input';
import { Select } from '@/components/ui/Select';
import { StatusBadge } from '@/components/ui/StatusBadge';
import { formatCurrency, formatNumber } from '@/lib/decimal';
import { indexById, showApiError } from '@/lib/feature-utils';
import {
  createRoutingStep,
  createWorkCenter,
  deleteRoutingStep,
  deleteWorkCenter,
  listRoutings,
  listWorkCenters,
  type RoutingStepRecord,
  type WorkCenterRecord,
} from './api';
import type { BomRecord } from './types';

interface WorkCentersRoutingTabProps {
  activeOrgId: string;
  canWrite: boolean;
  currencyCode: string;
  locale: 'id' | 'en';
  boms: BomRecord[];
}

export function WorkCentersRoutingTab({
  activeOrgId,
  canWrite,
  currencyCode,
  locale,
  boms,
}: WorkCentersRoutingTabProps) {
  const qc = useQueryClient();
  const [bomFilter, setBomFilter] = useState('ALL');
  const [wcOpen, setWcOpen] = useState(false);
  const [rtOpen, setRtOpen] = useState(false);
  const [saving, setSaving] = useState(false);

  const [wcCode, setWcCode] = useState('');
  const [wcName, setWcName] = useState('');
  const [wcCap, setWcCap] = useState('8');
  const [wcRate, setWcRate] = useState('150000');

  const [rtBomId, setRtBomId] = useState('');
  const [rtWcId, setRtWcId] = useState('');
  const [rtStepNo, setRtStepNo] = useState('10');
  const [rtOpName, setRtOpName] = useState('');
  const [rtSetupMin, setRtSetupMin] = useState('15');
  const [rtRunMin, setRtRunMin] = useState('5');

  const wcQ = useQuery({
    queryKey: ['work-centers', activeOrgId],
    queryFn: () => listWorkCenters(1, 100),
    retry: false,
  });

  const rtQ = useQuery({
    queryKey: ['routings', activeOrgId, bomFilter],
    queryFn: () => listRoutings(bomFilter),
    retry: false,
  });

  const workCenters = useMemo(() => wcQ.data?.items ?? [], [wcQ.data?.items]);
  const routings = rtQ.data?.items ?? [];
  const wcMap = useMemo(() => indexById(workCenters), [workCenters]);
  const bomMap = useMemo(() => indexById(boms), [boms]);

  const wcOptions = useMemo(
    () => workCenters.map((w) => ({ value: w.id, label: `${w.code} — ${w.name}` })),
    [workCenters]
  );
  const bomOptions = useMemo(
    () => boms.map((b) => ({ value: b.id, label: `${b.code} (v${b.version})` })),
    [boms]
  );

  const wcCols: ColumnDef<WorkCenterRecord>[] = [
    {
      header: 'Code',
      accessorKey: 'code',
      width: '18%',
      cell: (r) => <span className="font-mono font-semibold text-brand-700 dark:text-brand-400">{r.code}</span>,
    },
    { header: 'Work Center', accessorKey: 'name', width: '32%' },
    {
      header: 'Cap (h/day)',
      width: '16%',
      align: 'right',
      cell: (r) => <span className="font-mono tabular-nums">{formatNumber(r.capacityHoursPerDay, 2, locale)}</span>,
    },
    {
      header: 'Hourly Rate',
      width: '18%',
      align: 'right',
      cell: (r) => <span className="font-mono tabular-nums">{formatCurrency(r.hourlyRate, currencyCode, locale, 2)}</span>,
    },
    {
      header: 'Status',
      width: '10%',
      cell: (r) => <StatusBadge status={r.isActive ? 'ACTIVE' : 'INACTIVE'} label={r.isActive ? 'Active' : 'Inactive'} />,
    },
    {
      header: '',
      width: '6%',
      align: 'right',
      cell: (r) =>
        canWrite ? (
          <Button
            size="sm"
            variant="ghost"
            aria-label={`Delete ${r.code}`}
            onClick={() =>
              void deleteWorkCenter(r.id).then(
                () => {
                  toast.success(`Work center ${r.code} removed`);
                  void qc.invalidateQueries({ queryKey: ['work-centers'] });
                },
                (err) => showApiError(err, 'Delete failed')
              )
            }
          >
            <Trash2 className="h-3.5 w-3.5 text-rose-500" />
          </Button>
        ) : null,
    },
  ];

  const rtCols: ColumnDef<RoutingStepRecord>[] = [
    {
      header: 'BOM',
      width: '20%',
      cell: (r) => <span className="font-mono text-xs font-semibold">{bomMap.get(r.bomId)?.code ?? r.bomId}</span>,
    },
    {
      header: 'Step',
      width: '10%',
      align: 'center',
      cell: (r) => <span className="font-mono font-semibold">{r.stepNo}</span>,
    },
    { header: 'Operation', accessorKey: 'operationName', width: '24%' },
    {
      header: 'Work Center',
      width: '22%',
      cell: (r) => {
        const wc = wcMap.get(r.workCenterId);
        return <span>{wc ? `${wc.code} — ${wc.name}` : r.workCenterId}</span>;
      },
    },
    {
      header: 'Setup (m)',
      width: '9%',
      align: 'right',
      cell: (r) => <span className="font-mono tabular-nums">{formatNumber(r.setupMinutes, 2, locale)}</span>,
    },
    {
      header: 'Run/Unit (m)',
      width: '9%',
      align: 'right',
      cell: (r) => <span className="font-mono tabular-nums">{formatNumber(r.runMinutesPerUnit, 2, locale)}</span>,
    },
    {
      header: '',
      width: '6%',
      align: 'right',
      cell: (r) =>
        canWrite ? (
          <Button
            size="sm"
            variant="ghost"
            aria-label={`Delete step ${r.stepNo}`}
            onClick={() =>
              void deleteRoutingStep(r.id).then(
                () => {
                  toast.success(`Routing step ${r.stepNo} removed`);
                  void qc.invalidateQueries({ queryKey: ['routings'] });
                },
                (err) => showApiError(err, 'Delete failed')
              )
            }
          >
            <Trash2 className="h-3.5 w-3.5 text-rose-500" />
          </Button>
        ) : null,
    },
  ];

  const handleCreateWc = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaving(true);
    try {
      await createWorkCenter({
        code: wcCode.trim(),
        name: wcName.trim(),
        capacityHoursPerDay: wcCap.trim(),
        hourlyRate: wcRate.trim(),
      });
      toast.success(`Work center ${wcCode} created`);
      setWcOpen(false);
      setWcCode('');
      setWcName('');
      void qc.invalidateQueries({ queryKey: ['work-centers'] });
    } catch (err) {
      showApiError(err, 'Failed to create work center');
    } finally {
      setSaving(false);
    }
  };

  const handleCreateRt = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaving(true);
    try {
      await createRoutingStep({
        bomId: rtBomId || bomOptions[0]?.value || '',
        stepNo: Number(rtStepNo) || 10,
        workCenterId: rtWcId || wcOptions[0]?.value || '',
        operationName: rtOpName.trim(),
        setupMinutes: rtSetupMin.trim(),
        runMinutesPerUnit: rtRunMin.trim(),
      });
      toast.success(`Routing step ${rtStepNo} added`);
      setRtOpen(false);
      setRtOpName('');
      void qc.invalidateQueries({ queryKey: ['routings'] });
    } catch (err) {
      showApiError(err, 'Failed to create routing step');
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="space-y-6">
      <div className="space-y-3">
        <div className="flex items-center gap-2">
          <Cog className="h-4 w-4 text-brand-600" />
          <h3 className="text-sm font-semibold text-ink-1">Work Centers</h3>
        </div>
        <VirtualizedTable
          data={workCenters}
          columns={wcCols}
          getRowId={(r) => r.id}
          isLoading={wcQ.isLoading}
          error={wcQ.error}
          onRetry={() => void wcQ.refetch()}
          emptyTitle="No Work Centers"
          emptyDescription="Define manufacturing stations/machines and hourly cost rates."
          toolbar={{
            actions: canWrite ? (
              <Button size="sm" variant="primary" leftIcon={<Plus className="h-3.5 w-3.5" />} onClick={() => setWcOpen(true)}>
                New Work Center
              </Button>
            ) : undefined,
          }}
        />
      </div>

      <div className="space-y-3">
        <h3 className="text-sm font-semibold text-ink-1">Production Routing Steps</h3>
        <VirtualizedTable
          data={routings}
          columns={rtCols}
          getRowId={(r) => r.id}
          isLoading={rtQ.isLoading}
          error={rtQ.error}
          onRetry={() => void rtQ.refetch()}
          emptyTitle="No Routing Steps"
          emptyDescription="Attach sequential shop-floor operations and standard setup/run minutes to a BOM."
          toolbar={{
            filters: (
              <div className="w-56">
                <Select
                  value={bomFilter}
                  onValueChange={setBomFilter}
                  options={[{ value: 'ALL', label: 'All BOMs' }, ...bomOptions]}
                />
              </div>
            ),
            actions:
              canWrite && wcOptions.length > 0 && bomOptions.length > 0 ? (
                <Button size="sm" variant="outline" leftIcon={<Plus className="h-3.5 w-3.5" />} onClick={() => setRtOpen(true)}>
                  Add Routing Step
                </Button>
              ) : undefined,
          }}
        />
      </div>

      <AppDialog open={wcOpen} onOpenChange={setWcOpen} title="Create Work Center" size="md">
        <form onSubmit={handleCreateWc} className="space-y-4">
          <div className="grid grid-cols-2 gap-3">
            <FormField label="Work Center Code" htmlFor="wcCode" required>
              <Input id="wcCode" value={wcCode} onChange={(e) => setWcCode(e.target.value)} placeholder="WC-ASM-01" required />
            </FormField>
            <FormField label="Capacity (Hours/Day)" htmlFor="wcCap" required>
              <Input id="wcCap" value={wcCap} onChange={(e) => setWcCap(e.target.value)} required />
            </FormField>
          </div>
          <FormField label="Name" htmlFor="wcName" required>
            <Input id="wcName" value={wcName} onChange={(e) => setWcName(e.target.value)} placeholder="Final Assembly Line 1" required />
          </FormField>
          <FormField label="Hourly Rate" htmlFor="wcRate" required>
            <Input id="wcRate" value={wcRate} onChange={(e) => setWcRate(e.target.value)} required />
          </FormField>
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" onClick={() => setWcOpen(false)}>Cancel</Button>
            <Button type="submit" variant="primary" isLoading={saving}>Create</Button>
          </div>
        </form>
      </AppDialog>

      <AppDialog open={rtOpen} onOpenChange={setRtOpen} title="Add Routing Step" size="md">
        <form onSubmit={handleCreateRt} className="space-y-4">
          <FormField label="Bill of Materials" htmlFor="rtBom" required>
            <Select id="rtBom" value={rtBomId || bomOptions[0]?.value || ''} onValueChange={setRtBomId} options={bomOptions} />
          </FormField>
          <FormField label="Work Center" htmlFor="rtWc" required>
            <Select id="rtWc" value={rtWcId || wcOptions[0]?.value || ''} onValueChange={setRtWcId} options={wcOptions} />
          </FormField>
          <div className="grid grid-cols-2 gap-3">
            <FormField label="Step No" htmlFor="rtStep" required>
              <Input id="rtStep" type="number" min={1} value={rtStepNo} onChange={(e) => setRtStepNo(e.target.value)} required />
            </FormField>
            <FormField label="Operation Name" htmlFor="rtOp" required>
              <Input id="rtOp" value={rtOpName} onChange={(e) => setRtOpName(e.target.value)} placeholder="Cutting & Drilling" required />
            </FormField>
          </div>
          <div className="grid grid-cols-2 gap-3">
            <FormField label="Setup Minutes" htmlFor="rtSetup">
              <Input id="rtSetup" value={rtSetupMin} onChange={(e) => setRtSetupMin(e.target.value)} />
            </FormField>
            <FormField label="Run Minutes / Unit" htmlFor="rtRun">
              <Input id="rtRun" value={rtRunMin} onChange={(e) => setRtRunMin(e.target.value)} />
            </FormField>
          </div>
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" onClick={() => setRtOpen(false)}>Cancel</Button>
            <Button type="submit" variant="primary" isLoading={saving}>Save Step</Button>
          </div>
        </form>
      </AppDialog>
    </div>
  );
}
