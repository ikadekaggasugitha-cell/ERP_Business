import { useMemo, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { CheckCircle2, ClipboardCheck, Plus, ShieldCheck } from 'lucide-react';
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
  createInspectionLot,
  createInspectionPlan,
  decideInspectionLot,
  listInspectionLots,
  listInspectionPlans,
  type InspectionLotRecord,
  type InspectionPlanRecord,
} from './api';

export interface QualityInspectionTabProps {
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

function lotTone(status: string): 'success' | 'warning' | 'danger' | 'info' | 'neutral' {
  if (status === 'Passed') return 'success';
  if (status === 'Rejected') return 'danger';
  if (status === 'Partial') return 'warning';
  if (status === 'InInspection' || status === 'Open') return 'info';
  return 'neutral';
}

export function QualityInspectionTab({
  activeOrgId,
  isActive,
  canWrite,
  locale,
  defaultWarehouseId,
  warehouseSelectOptions,
  itemComboboxOptions,
  formatWarehouseLabel,
  formatItemLabel,
}: QualityInspectionTabProps) {
  const qc = useQueryClient();
  const isId = locale === 'id';

  const [planOpen, setPlanOpen] = useState(false);
  const [lotOpen, setLotOpen] = useState(false);
  const [decisionLot, setDecisionLot] = useState<InspectionLotRecord | null>(null);

  const [planCode, setPlanCode] = useState('');
  const [planItemId, setPlanItemId] = useState('');
  const [planStage, setPlanStage] = useState('Inbound');
  const [planCriteria, setPlanCriteria] = useState('Visual, Moisture <= 12%');
  const [planSample, setPlanSample] = useState('10');

  const [lotNo, setLotNo] = useState('');
  const [lotWhId, setLotWhId] = useState(defaultWarehouseId);
  const [lotItemId, setLotItemId] = useState('');
  const [lotRef, setLotRef] = useState('');
  const [lotQty, setLotQty] = useState('100');

  const [udChoice, setUdChoice] = useState<'ReleaseUnrestricted' | 'ReturnToVendor' | 'Scrap'>('ReleaseUnrestricted');
  const [udPassed, setUdPassed] = useState('100');
  const [udRejected, setUdRejected] = useState('0');
  const [udNotes, setUdNotes] = useState('');

  const plansQuery = useQuery({
    queryKey: ['qm-plans', activeOrgId],
    queryFn: () => listInspectionPlans(),
    enabled: Boolean(activeOrgId) && isActive,
    retry: false,
  });

  const lotsQuery = useQuery({
    queryKey: ['qm-lots', activeOrgId],
    queryFn: () => listInspectionLots(),
    enabled: Boolean(activeOrgId) && isActive,
    retry: false,
  });

  const plans = useMemo(() => plansQuery.data?.items ?? [], [plansQuery.data?.items]);
  const lots = useMemo(() => lotsQuery.data?.items ?? [], [lotsQuery.data?.items]);

  const createPlanMutation = useMutation({
    mutationFn: createInspectionPlan,
    onSuccess: () => {
      toast.success(isId ? 'Inspection Plan dibuat' : 'Inspection Plan created');
      setPlanOpen(false);
      setPlanCode('');
      void qc.invalidateQueries({ queryKey: ['qm-plans'] });
    },
    onError: (err) => toast.error(err instanceof Error ? err.message : 'Failed'),
  });

  const createLotMutation = useMutation({
    mutationFn: createInspectionLot,
    onSuccess: () => {
      toast.success(isId ? 'Inspection Lot dibuat' : 'Inspection Lot created');
      setLotOpen(false);
      setLotNo('');
      void qc.invalidateQueries({ queryKey: ['qm-lots'] });
    },
    onError: (err) => toast.error(err instanceof Error ? err.message : 'Failed'),
  });

  const decideMutation = useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: Parameters<typeof decideInspectionLot>[1] }) =>
      decideInspectionLot(id, payload),
    onSuccess: () => {
      toast.success(isId ? 'Usage Decision (UD) dicatat' : 'Usage Decision recorded');
      setDecisionLot(null);
      void qc.invalidateQueries({ queryKey: ['qm-lots'] });
      void qc.invalidateQueries({ queryKey: ['ewm-batches'] });
    },
    onError: (err) => toast.error(err instanceof Error ? err.message : 'Decision failed'),
  });

  const planColumns: ColumnDef<InspectionPlanRecord>[] = [
    {
      header: isId ? 'Kode Plan' : 'Plan Code',
      accessorKey: 'code',
      width: '18%',
      cell: (r) => <span className="font-mono font-semibold text-brand-700 dark:text-brand-400">{r.code}</span>,
    },
    {
      header: 'Item / SKU',
      accessorKey: 'itemId',
      width: '26%',
      cell: (r) => <span>{formatItemLabel(r.itemId)}</span>,
    },
    {
      header: 'Stage',
      accessorKey: 'inspectionStage',
      width: '14%',
      cell: (r) => <StatusBadge status={r.inspectionStage} tone="info" />,
    },
    {
      header: isId ? 'Kriteria' : 'Criteria',
      accessorKey: 'checkCriteria',
      width: '28%',
      cell: (r) => <span className="text-xs text-ink-secondary">{r.checkCriteria}</span>,
    },
    {
      header: 'Sample %',
      accessorKey: 'sampleSizePct',
      width: '14%',
      align: 'right',
      cell: (r) => <span className="font-mono tabular-nums">{formatNumber(r.sampleSizePct, 2, locale)}%</span>,
    },
  ];

  const lotColumns: ColumnDef<InspectionLotRecord>[] = [
    {
      header: 'Lot No',
      accessorKey: 'lotNo',
      width: '16%',
      cell: (r) => <span className="font-mono font-semibold">{r.lotNo}</span>,
    },
    {
      header: 'Item / Warehouse',
      accessorKey: 'itemId',
      width: '26%',
      cell: (r) => (
        <div className="text-xs">
          <div className="font-medium text-ink-primary">{formatItemLabel(r.itemId)}</div>
          <div className="text-ink-muted">{formatWarehouseLabel(r.warehouseId)}</div>
        </div>
      ),
    },
    {
      header: isId ? 'Qty Diperiksa' : 'Inspected',
      accessorKey: 'inspectedQty',
      width: '14%',
      align: 'right',
      cell: (r) => <span className="font-mono tabular-nums">{formatNumber(r.inspectedQty, 2, locale)}</span>,
    },
    {
      header: 'Status',
      accessorKey: 'status',
      width: '14%',
      cell: (r) => <StatusBadge status={r.status} tone={lotTone(r.status)} />,
    },
    {
      header: 'Usage Decision',
      accessorKey: 'usageDecision',
      width: '16%',
      cell: (r) => <span className="font-mono text-xs">{r.usageDecision}</span>,
    },
    {
      header: isId ? 'Aksi' : 'Action',
      accessorKey: 'id',
      width: '14%',
      align: 'right',
      cell: (r) =>
        canWrite && r.usageDecision === 'Pending' ? (
          <Button
            variant="outline"
            size="sm"
            leftIcon={<CheckCircle2 className="h-3.5 w-3.5" />}
            onClick={(e) => {
              e.stopPropagation();
              setDecisionLot(r);
              setUdChoice('ReleaseUnrestricted');
              setUdPassed(r.inspectedQty);
              setUdRejected('0');
              setUdNotes('');
            }}
          >
            UD
          </Button>
        ) : (
          <span className="text-xs text-ink-muted">—</span>
        ),
    },
  ];

  const resolvedItem = itemComboboxOptions[0]?.value ?? '';
  const resolvedWh = defaultWarehouseId || warehouseSelectOptions.find((o) => o.value !== 'ALL')?.value || '';

  return (
    <div className="space-y-6 pt-2">
      <div className="flex flex-wrap items-center justify-end gap-2">
        {canWrite ? (
          <>
            <Button
              variant="outline"
              size="sm"
              leftIcon={<Plus className="h-4 w-4" />}
              onClick={() => {
                setPlanItemId(resolvedItem);
                setPlanOpen(true);
              }}
            >
              {isId ? 'Buat Inspection Plan' : 'New Inspection Plan'}
            </Button>
            <Button
              variant="primary"
              size="sm"
              leftIcon={<ClipboardCheck className="h-4 w-4" />}
              onClick={() => {
                setLotWhId(resolvedWh);
                setLotItemId(resolvedItem);
                setLotOpen(true);
              }}
            >
              {isId ? 'Buat Inspection Lot' : 'New Inspection Lot'}
            </Button>
          </>
        ) : null}
      </div>

      <div className="space-y-3">
        <div className="flex items-center gap-2 text-sm font-semibold text-ink-primary">
          <ShieldCheck className="h-4 w-4 text-brand-600" />
          <span>{isId ? 'Rencana Inspeksi Kualitas (QM Plans)' : 'Quality Inspection Plans'}</span>
        </div>
        <VirtualizedTable
          data={plans}
          columns={planColumns}
          getRowId={(r) => r.id}
          isLoading={plansQuery.isLoading}
          error={plansQuery.error}
          onRetry={() => void plansQuery.refetch()}
          emptyTitle={isId ? 'Belum Ada Inspection Plan' : 'No Inspection Plans'}
          emptyDescription={isId ? 'Tetapkan kriteria sampling inbound, in-process, atau outbound.' : 'Configure sampling criteria for Inbound, InProcess, or Outbound QC.'}
        />
      </div>

      <div className="space-y-3">
        <div className="flex items-center gap-2 text-sm font-semibold text-ink-primary">
          <ClipboardCheck className="h-4 w-4 text-emerald-600" />
          <span>{isId ? 'Antrean Inspection Lot & Usage Decision' : 'Inspection Lots & Usage Decision'}</span>
        </div>
        <VirtualizedTable
          data={lots}
          columns={lotColumns}
          getRowId={(r) => r.id}
          isLoading={lotsQuery.isLoading}
          error={lotsQuery.error}
          onRetry={() => void lotsQuery.refetch()}
          emptyTitle={isId ? 'Belum Ada Inspection Lot' : 'No Inspection Lots'}
          emptyDescription={isId ? 'Buat inspection lot untuk memeriksa barang masuk atau hasil produksi.' : 'Create an inspection lot to evaluate incoming goods or finished stock.'}
        />
      </div>

      <AppDialog open={planOpen} onOpenChange={setPlanOpen} title={isId ? 'Buat Inspection Plan (QM)' : 'Create Inspection Plan'} size="md">
        <form
          onSubmit={(e) => {
            e.preventDefault();
            createPlanMutation.mutate({
              code: planCode.trim(),
              itemId: planItemId || resolvedItem,
              inspectionStage: planStage,
              checkCriteria: planCriteria.trim(),
              sampleSizePct: planSample,
            });
          }}
          className="space-y-4"
        >
          <div className="grid grid-cols-2 gap-3">
            <FormField label={isId ? 'Kode Plan' : 'Plan Code'} htmlFor="qmPlanCode" required>
              <Input id="qmPlanCode" value={planCode} onChange={(e) => setPlanCode(e.target.value)} placeholder="QP-INB-01" required />
            </FormField>
            <FormField label="Stage" htmlFor="qmPlanStage">
              <Select
                id="qmPlanStage"
                value={planStage}
                onValueChange={setPlanStage}
                options={[
                  { value: 'Inbound', label: 'Inbound' },
                  { value: 'InProcess', label: 'InProcess' },
                  { value: 'Outbound', label: 'Outbound' },
                ]}
              />
            </FormField>
          </div>
          <FormField label="Item / SKU" htmlFor="qmPlanItem" required>
            <Select id="qmPlanItem" value={planItemId || resolvedItem} onValueChange={setPlanItemId} options={itemComboboxOptions} />
          </FormField>
          <div className="grid grid-cols-3 gap-3">
            <div className="col-span-2">
              <FormField label={isId ? 'Kriteria QC' : 'Criteria'} htmlFor="qmCriteria">
                <Input id="qmCriteria" value={planCriteria} onChange={(e) => setPlanCriteria(e.target.value)} />
              </FormField>
            </div>
            <FormField label="Sample %" htmlFor="qmSample">
              <Input id="qmSample" type="number" step="0.01" value={planSample} onChange={(e) => setPlanSample(e.target.value)} />
            </FormField>
          </div>
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" onClick={() => setPlanOpen(false)}>Cancel</Button>
            <Button type="submit" variant="primary" isLoading={createPlanMutation.isPending}>Save</Button>
          </div>
        </form>
      </AppDialog>

      <AppDialog open={lotOpen} onOpenChange={setLotOpen} title={isId ? 'Buat Inspection Lot' : 'Create Inspection Lot'} size="md">
        <form
          onSubmit={(e) => {
            e.preventDefault();
            createLotMutation.mutate({
              lotNo: lotNo.trim(),
              warehouseId: lotWhId || resolvedWh,
              itemId: lotItemId || resolvedItem,
              sourceDocumentRef: lotRef.trim() || undefined,
              inspectedQty: lotQty,
            });
          }}
          className="space-y-4"
        >
          <div className="grid grid-cols-2 gap-3">
            <FormField label="Lot No" htmlFor="qmLotNo" required>
              <Input id="qmLotNo" value={lotNo} onChange={(e) => setLotNo(e.target.value)} placeholder="ILOT-2612-01" required />
            </FormField>
            <FormField label={isId ? 'Qty Diperiksa' : 'Inspected Qty'} htmlFor="qmLotQty" required>
              <Input id="qmLotQty" type="number" step="0.01" value={lotQty} onChange={(e) => setLotQty(e.target.value)} required />
            </FormField>
          </div>
          <FormField label={isId ? 'Gudang' : 'Warehouse'} htmlFor="qmLotWh" required>
            <Select
              id="qmLotWh"
              value={lotWhId || resolvedWh}
              onValueChange={setLotWhId}
              options={warehouseSelectOptions.filter((o) => o.value !== 'ALL')}
            />
          </FormField>
          <FormField label="Item / SKU" htmlFor="qmLotItem" required>
            <Select id="qmLotItem" value={lotItemId || resolvedItem} onValueChange={setLotItemId} options={itemComboboxOptions} />
          </FormField>
          <FormField label={isId ? 'Ref Dokumen (GR/WO)' : 'Source Doc Ref'} htmlFor="qmLotRef">
            <Input id="qmLotRef" value={lotRef} onChange={(e) => setLotRef(e.target.value)} placeholder="GR-2026-001" />
          </FormField>
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" onClick={() => setLotOpen(false)}>Cancel</Button>
            <Button type="submit" variant="primary" isLoading={createLotMutation.isPending}>Save</Button>
          </div>
        </form>
      </AppDialog>

      <AppDialog
        open={decisionLot !== null}
        onOpenChange={(o) => !o && setDecisionLot(null)}
        title={`Usage Decision — ${decisionLot?.lotNo ?? ''}`}
        size="md"
      >
        <form
          onSubmit={(e) => {
            e.preventDefault();
            if (!decisionLot) return;
            decideMutation.mutate({
              id: decisionLot.id,
              payload: {
                usageDecision: udChoice,
                passedQty: udPassed,
                rejectedQty: udRejected,
                capaNotes: udNotes.trim() || undefined,
              },
            });
          }}
          className="space-y-4"
        >
          <FormField label="Usage Decision" htmlFor="udSelect" required>
            <Select
              id="udSelect"
              value={udChoice}
              onValueChange={(v) => setUdChoice(v as typeof udChoice)}
              options={[
                { value: 'ReleaseUnrestricted', label: 'ReleaseUnrestricted (Accept Stock)' },
                { value: 'ReturnToVendor', label: 'ReturnToVendor (RTV)' },
                { value: 'Scrap', label: 'Scrap' },
              ]}
            />
          </FormField>
          <div className="grid grid-cols-2 gap-3">
            <FormField label="Passed Qty" htmlFor="udPass" required>
              <Input id="udPass" type="number" step="0.01" value={udPassed} onChange={(e) => setUdPassed(e.target.value)} required />
            </FormField>
            <FormField label="Rejected Qty" htmlFor="udRej" required>
              <Input id="udRej" type="number" step="0.01" value={udRejected} onChange={(e) => setUdRejected(e.target.value)} required />
            </FormField>
          </div>
          <FormField label="CAPA Notes" htmlFor="udCapa">
            <Input id="udCapa" value={udNotes} onChange={(e) => setUdNotes(e.target.value)} placeholder="Corrective action notes..." />
          </FormField>
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" onClick={() => setDecisionLot(null)}>Cancel</Button>
            <Button type="submit" variant="primary" isLoading={decideMutation.isPending}>Confirm UD</Button>
          </div>
        </form>
      </AppDialog>
    </div>
  );
}
