import { useMemo, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Award, FileSignature, MinusCircle, Plus } from 'lucide-react';
import { toast } from 'sonner';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { AppDialog } from '../../components/ui/AppDialog';
import { Button } from '../../components/ui/Button';
import { FormField } from '../../components/ui/FormField';
import { Input } from '../../components/ui/Input';
import { Select } from '../../components/ui/Select';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { formatCurrency } from '@/lib/decimal';
import {
  consumeOutlineAgreement,
  createOutlineAgreement,
  createSupplierEvaluation,
  listOutlineAgreements,
  listSupplierEvaluations,
  type OutlineAgreementRecord,
  type SupplierEvaluationRecord,
} from './api';

export interface ContractsVendorScoreTabProps {
  activeOrgId: string;
  isActive: boolean;
  canWrite: boolean;
  defaultCurrency: string;
  locale: 'id' | 'en';
  vendorOptions: Array<{ value: string; label: string }>;
  formatVendor: (id: string) => string;
}

export function ContractsVendorScoreTab({
  activeOrgId,
  isActive,
  canWrite,
  defaultCurrency,
  locale,
  vendorOptions,
  formatVendor,
}: ContractsVendorScoreTabProps) {
  const qc = useQueryClient();
  const isId = locale === 'id';

  const [agOpen, setAgOpen] = useState(false);
  const [consumeAg, setConsumeAg] = useState<OutlineAgreementRecord | null>(null);
  const [evalOpen, setEvalOpen] = useState(false);

  const [agNo, setAgNo] = useState('');
  const [agVendor, setAgVendor] = useState('');
  const [agType, setAgType] = useState('Contract');
  const [agFrom, setAgFrom] = useState('2026-01-01');
  const [agTo, setAgTo] = useState('2026-12-31');
  const [agTarget, setAgTarget] = useState('100000000');
  const [consumeAmt, setConsumeAmt] = useState('5000000');

  const [evVendor, setEvVendor] = useState('');
  const [evPeriod, setEvPeriod] = useState('2026-Q4');
  const [evOtd, setEvOtd] = useState('90');
  const [evQual, setEvQual] = useState('85');
  const [evPrice, setEvPrice] = useState('80');
  const [evNotes, setEvNotes] = useState('');

  const agreementsQ = useQuery({
    queryKey: ['outline-agreements', activeOrgId],
    queryFn: () => listOutlineAgreements(),
    enabled: Boolean(activeOrgId) && isActive,
    retry: false,
  });

  const evalsQ = useQuery({
    queryKey: ['supplier-evaluations', activeOrgId],
    queryFn: () => listSupplierEvaluations(),
    enabled: Boolean(activeOrgId) && isActive,
    retry: false,
  });

  const agreements = useMemo(() => agreementsQ.data?.items ?? [], [agreementsQ.data?.items]);
  const evals = useMemo(() => evalsQ.data?.items ?? [], [evalsQ.data?.items]);
  const defaultVendor = vendorOptions[0]?.value ?? '';

  const createAgMutation = useMutation({
    mutationFn: createOutlineAgreement,
    onSuccess: () => {
      toast.success(isId ? 'Kontrak / Agreement dibuat' : 'Outline Agreement created');
      setAgOpen(false);
      setAgNo('');
      void qc.invalidateQueries({ queryKey: ['outline-agreements'] });
    },
    onError: (err) => toast.error(err instanceof Error ? err.message : 'Failed'),
  });

  const consumeMutation = useMutation({
    mutationFn: ({ id, amount }: { id: string; amount: string }) => consumeOutlineAgreement(id, amount),
    onSuccess: () => {
      toast.success(isId ? 'Realisasi kontrak diperbarui' : 'Agreement drawdown recorded');
      setConsumeAg(null);
      void qc.invalidateQueries({ queryKey: ['outline-agreements'] });
    },
    onError: (err) => toast.error(err instanceof Error ? err.message : 'Consume failed'),
  });

  const createEvalMutation = useMutation({
    mutationFn: createSupplierEvaluation,
    onSuccess: () => {
      toast.success(isId ? 'Evaluasi vendor disimpan' : 'Supplier evaluation recorded');
      setEvalOpen(false);
      void qc.invalidateQueries({ queryKey: ['supplier-evaluations'] });
    },
    onError: (err) => toast.error(err instanceof Error ? err.message : 'Failed'),
  });

  const agCols: ColumnDef<OutlineAgreementRecord>[] = [
    {
      header: isId ? 'No. Kontrak' : 'Agreement No',
      accessorKey: 'agreementNo',
      width: '16%',
      cell: (r) => <span className="font-mono font-semibold text-brand-700 dark:text-brand-400">{r.agreementNo}</span>,
    },
    {
      header: 'Vendor',
      accessorKey: 'vendorId',
      width: '24%',
      cell: (r) => <span>{formatVendor(r.vendorId)}</span>,
    },
    {
      header: isId ? 'Berlaku' : 'Validity',
      accessorKey: 'validFrom',
      width: '16%',
      cell: (r) => <span className="font-mono text-xs">{r.validFrom} → {r.validTo}</span>,
    },
    {
      header: isId ? 'Target / Sisa' : 'Target / Remaining',
      accessorKey: 'targetValue',
      width: '20%',
      align: 'right',
      cell: (r) => (
        <div className="text-xs font-mono tabular-nums">
          <div className="font-semibold">{formatCurrency(r.targetValue, r.currencyCode, locale)}</div>
          <div className="text-ink-muted">Rem: {formatCurrency(r.remainingValue, r.currencyCode, locale)}</div>
        </div>
      ),
    },
    {
      header: 'Status',
      accessorKey: 'status',
      width: '12%',
      cell: (r) => <StatusBadge status={r.status} tone={r.status === 'Active' ? 'success' : 'neutral'} />,
    },
    {
      header: isId ? 'Aksi' : 'Action',
      accessorKey: 'id',
      width: '12%',
      align: 'right',
      cell: (r) =>
        canWrite && r.status === 'Active' ? (
          <Button variant="outline" size="sm" leftIcon={<MinusCircle className="h-3.5 w-3.5" />} onClick={() => setConsumeAg(r)}>
            Drawdown
          </Button>
        ) : (
          <span className="text-xs text-ink-muted">—</span>
        ),
    },
  ];

  const evalCols: ColumnDef<SupplierEvaluationRecord>[] = [
    {
      header: 'Vendor',
      accessorKey: 'vendorId',
      width: '26%',
      cell: (r) => <span className="font-medium">{formatVendor(r.vendorId)}</span>,
    },
    {
      header: isId ? 'Periode' : 'Period',
      accessorKey: 'evalPeriod',
      width: '14%',
      cell: (r) => <span className="font-mono text-xs">{r.evalPeriod}</span>,
    },
    {
      header: 'OTD / Quality / Price',
      accessorKey: 'otdScore',
      width: '28%',
      cell: (r) => <span className="font-mono text-xs tabular-nums">{r.otdScore} / {r.qualityScore} / {r.priceScore}</span>,
    },
    {
      header: 'Overall',
      accessorKey: 'overallScore',
      width: '16%',
      align: 'right',
      cell: (r) => <span className="font-mono font-bold tabular-nums">{r.overallScore}</span>,
    },
    {
      header: 'Grade',
      accessorKey: 'grade',
      width: '16%',
      cell: (r) => (
        <StatusBadge
          status={`GRADE ${r.grade}`}
          label={`Grade ${r.grade}`}
          tone={r.grade === 'A' ? 'success' : r.grade === 'B' ? 'info' : 'warning'}
        />
      ),
    },
  ];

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
                setEvVendor(defaultVendor);
                setEvalOpen(true);
              }}
            >
              {isId ? 'Nilai Vendor' : 'Evaluate Supplier'}
            </Button>
            <Button
              variant="primary"
              size="sm"
              leftIcon={<FileSignature className="h-4 w-4" />}
              onClick={() => {
                setAgVendor(defaultVendor);
                setAgOpen(true);
              }}
            >
              {isId ? 'Buat Kontrak / Agreement' : 'New Outline Agreement'}
            </Button>
          </>
        ) : null}
      </div>

      <div className="space-y-3">
        <div className="flex items-center gap-2 text-sm font-semibold text-ink-primary">
          <FileSignature className="h-4 w-4 text-brand-600" />
          <span>{isId ? 'Outline Agreements (Kontrak Payung & Scheduling)' : 'Outline Agreements & Blanket Contracts'}</span>
        </div>
        <VirtualizedTable
          data={agreements}
          columns={agCols}
          getRowId={(r) => r.id}
          isLoading={agreementsQ.isLoading}
          error={agreementsQ.error}
          onRetry={() => void agreementsQ.refetch()}
          emptyTitle={isId ? 'Belum Ada Kontrak Vendor' : 'No Outline Agreements'}
          emptyDescription={isId ? 'Catat kontrak jangka panjang atau blanket PO untuk kontrol realisasi.' : 'Define long-term vendor contracts and track cumulative spend.'}
        />
      </div>

      <div className="space-y-3">
        <div className="flex items-center gap-2 text-sm font-semibold text-ink-primary">
          <Award className="h-4 w-4 text-emerald-600" />
          <span>{isId ? 'Evaluasi Performa Supplier (OTD, Mutu, Harga)' : 'Supplier Performance Scorecard'}</span>
        </div>
        <VirtualizedTable
          data={evals}
          columns={evalCols}
          getRowId={(r) => r.id}
          isLoading={evalsQ.isLoading}
          error={evalsQ.error}
          onRetry={() => void evalsQ.refetch()}
          emptyTitle={isId ? 'Belum Ada Evaluasi Supplier' : 'No Supplier Evaluations'}
          emptyDescription={isId ? 'Nilai ketepatan waktu, kualitas QM, dan harga pemasok.' : 'Score suppliers on delivery timeliness, quality, and pricing.'}
        />
      </div>

      <AppDialog open={agOpen} onOpenChange={setAgOpen} title={isId ? 'Buat Outline Agreement' : 'Create Outline Agreement'} size="md">
        <form
          onSubmit={(e) => {
            e.preventDefault();
            createAgMutation.mutate({
              agreementNo: agNo.trim(),
              vendorId: agVendor || defaultVendor,
              agreementType: agType,
              validFrom: agFrom,
              validTo: agTo,
              targetValue: agTarget,
              currencyCode: defaultCurrency,
            });
          }}
          className="space-y-4"
        >
          <div className="grid grid-cols-2 gap-3">
            <FormField label={isId ? 'No. Kontrak' : 'Agreement No'} htmlFor="oaNo" required>
              <Input id="oaNo" value={agNo} onChange={(e) => setAgNo(e.target.value)} placeholder="OA-2612-01" required />
            </FormField>
            <FormField label="Type" htmlFor="oaType">
              <Select
                id="oaType"
                value={agType}
                onValueChange={setAgType}
                options={[
                  { value: 'Contract', label: 'Contract' },
                  { value: 'SchedulingAgreement', label: 'SchedulingAgreement' },
                  { value: 'BlanketPO', label: 'BlanketPO' },
                ]}
              />
            </FormField>
          </div>
          <FormField label="Vendor" htmlFor="oaVendor" required>
            <Select id="oaVendor" value={agVendor || defaultVendor} onValueChange={setAgVendor} options={vendorOptions} />
          </FormField>
          <div className="grid grid-cols-3 gap-3">
            <FormField label="Valid From" htmlFor="oaFrom" required>
              <Input id="oaFrom" type="date" value={agFrom} onChange={(e) => setAgFrom(e.target.value)} required />
            </FormField>
            <FormField label="Valid To" htmlFor="oaTo" required>
              <Input id="oaTo" type="date" value={agTo} onChange={(e) => setAgTo(e.target.value)} required />
            </FormField>
            <FormField label="Target Value" htmlFor="oaTarget" required>
              <Input id="oaTarget" type="number" step="0.01" value={agTarget} onChange={(e) => setAgTarget(e.target.value)} required />
            </FormField>
          </div>
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" onClick={() => setAgOpen(false)}>Cancel</Button>
            <Button type="submit" variant="primary" isLoading={createAgMutation.isPending}>Save</Button>
          </div>
        </form>
      </AppDialog>

      <AppDialog open={consumeAg !== null} onOpenChange={(o) => !o && setConsumeAg(null)} title={`Drawdown — ${consumeAg?.agreementNo ?? ''}`} size="sm">
        <form
          onSubmit={(e) => {
            e.preventDefault();
            if (consumeAg) consumeMutation.mutate({ id: consumeAg.id, amount: consumeAmt });
          }}
          className="space-y-4"
        >
          <FormField label={isId ? 'Nominal Realisasi' : 'Drawdown Amount'} htmlFor="oaConsumeAmt" required>
            <Input id="oaConsumeAmt" type="number" step="0.01" value={consumeAmt} onChange={(e) => setConsumeAmt(e.target.value)} required />
          </FormField>
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" onClick={() => setConsumeAg(null)}>Cancel</Button>
            <Button type="submit" variant="primary" isLoading={consumeMutation.isPending}>Apply</Button>
          </div>
        </form>
      </AppDialog>

      <AppDialog open={evalOpen} onOpenChange={setEvalOpen} title={isId ? 'Evaluasi Performa Supplier' : 'Evaluate Supplier'} size="md">
        <form
          onSubmit={(e) => {
            e.preventDefault();
            createEvalMutation.mutate({
              vendorId: evVendor || defaultVendor,
              evalPeriod: evPeriod.trim(),
              otdScore: evOtd,
              qualityScore: evQual,
              priceScore: evPrice,
              notes: evNotes.trim() || undefined,
            });
          }}
          className="space-y-4"
        >
          <div className="grid grid-cols-2 gap-3">
            <FormField label="Vendor" htmlFor="evVendor" required>
              <Select id="evVendor" value={evVendor || defaultVendor} onValueChange={setEvVendor} options={vendorOptions} />
            </FormField>
            <FormField label="Period" htmlFor="evPeriod" required>
              <Input id="evPeriod" value={evPeriod} onChange={(e) => setEvPeriod(e.target.value)} placeholder="2026-Q4" required />
            </FormField>
          </div>
          <div className="grid grid-cols-3 gap-3">
            <FormField label="OTD (40%)" htmlFor="evOtd" required>
              <Input id="evOtd" type="number" min="0" max="100" value={evOtd} onChange={(e) => setEvOtd(e.target.value)} required />
            </FormField>
            <FormField label="Quality (35%)" htmlFor="evQual" required>
              <Input id="evQual" type="number" min="0" max="100" value={evQual} onChange={(e) => setEvQual(e.target.value)} required />
            </FormField>
            <FormField label="Price (25%)" htmlFor="evPrice" required>
              <Input id="evPrice" type="number" min="0" max="100" value={evPrice} onChange={(e) => setEvPrice(e.target.value)} required />
            </FormField>
          </div>
          <FormField label="Notes" htmlFor="evNotes">
            <Input id="evNotes" value={evNotes} onChange={(e) => setEvNotes(e.target.value)} />
          </FormField>
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" onClick={() => setEvalOpen(false)}>Cancel</Button>
            <Button type="submit" variant="primary" isLoading={createEvalMutation.isPending}>Save Score</Button>
          </div>
        </form>
      </AppDialog>
    </div>
  );
}
