import { useState } from 'react';
import { CheckCheck, Coins, Plus } from 'lucide-react';
import { toast } from 'sonner';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { AppDialog } from '../../components/ui/AppDialog';
import { Button } from '../../components/ui/Button';
import { FormField } from '../../components/ui/FormField';
import { Input } from '../../components/ui/Input';
import { Select } from '../../components/ui/Select';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { Decimal, formatCurrency } from '@/lib/decimal';
import {
  useCreateInternalOrderMutation,
  useInternalOrdersQuery,
  usePostInternalOrderCostMutation,
  useSettleInternalOrderMutation,
  type CostCenterDto,
  type InternalOrderDto,
} from './dimension-api';

export interface InternalOrdersTabProps {
  orgId?: string;
  isActive: boolean;
  canWrite: boolean;
  currencyCode: string;
  locale: 'id' | 'en';
  costCenters: CostCenterDto[];
}

function clampPctWidth(pctStr: string): number {
  const val = new Decimal(pctStr || '0', 2);
  if (val.isNegative() || val.isZero()) return 0;
  if (val.gt(new Decimal('100', 2))) return 100;
  return Number(val.toRawString());
}

export function InternalOrdersTab({
  orgId,
  isActive,
  canWrite,
  currencyCode,
  locale,
  costCenters,
}: InternalOrdersTabProps) {
  const isId = locale === 'id';
  const ordersQuery = useInternalOrdersQuery(orgId, isActive);
  const createMutation = useCreateInternalOrderMutation();
  const postCostMutation = usePostInternalOrderCostMutation();
  const settleMutation = useSettleInternalOrderMutation();

  const [createOpen, setCreateOpen] = useState(false);
  const [costOrder, setCostOrder] = useState<InternalOrderDto | null>(null);

  const [orderNo, setOrderNo] = useState('');
  const [name, setName] = useState('');
  const [orderType, setOrderType] = useState('Event');
  const [ccId, setCcId] = useState('');
  const [budgetAmount, setBudgetAmount] = useState('50000000');
  const [costAmount, setCostAmount] = useState('1000000');

  const orders = ordersQuery.data?.items ?? [];

  const columns: ColumnDef<InternalOrderDto>[] = [
    {
      header: isId ? 'No. Order' : 'Order No',
      accessorKey: 'orderNo',
      width: '14%',
      cell: (r) => <span className="font-mono font-semibold text-brand-700 dark:text-brand-400">{r.orderNo}</span>,
    },
    {
      header: isId ? 'Nama & Tipe' : 'Name / Type',
      accessorKey: 'name',
      width: '24%',
      cell: (r) => (
        <div className="text-xs">
          <div className="font-semibold text-ink-primary">{r.name}</div>
          <div className="text-ink-muted">{r.orderType}</div>
        </div>
      ),
    },
    {
      header: 'Budget',
      accessorKey: 'budgetAmount',
      width: '15%',
      align: 'right',
      cell: (r) => <span className="font-mono tabular-nums">{formatCurrency(r.budgetAmount, currencyCode, locale)}</span>,
    },
    {
      header: isId ? 'Aktual & Serapan' : 'Actual / Utilization',
      accessorKey: 'actualAmount',
      width: '23%',
      cell: (r) => {
        const pct = clampPctWidth(r.utilizationPct);
        const over = new Decimal(r.actualAmount || '0', 4).gt(new Decimal(r.budgetAmount || '0', 4));
        return (
          <div className="space-y-1">
            <div className="flex items-center justify-between text-xs font-mono tabular-nums">
              <span>{formatCurrency(r.actualAmount, currencyCode, locale)}</span>
              <span className={over ? 'text-rose-600 font-semibold' : 'text-ink-muted'}>{r.utilizationPct}%</span>
            </div>
            <div className="h-1.5 w-full overflow-hidden rounded-full bg-surface-subtle">
              <div
                className={over ? 'h-full bg-rose-500' : 'h-full bg-brand-600'}
                style={{ width: `${pct}%` }}
              />
            </div>
          </div>
        );
      },
    },
    {
      header: 'Status',
      accessorKey: 'status',
      width: '10%',
      cell: (r) => (
        <StatusBadge
          status={r.status}
          tone={r.status === 'Settled' ? 'success' : r.status === 'Closed' ? 'neutral' : 'info'}
        />
      ),
    },
    {
      header: isId ? 'Aksi' : 'Action',
      accessorKey: 'id',
      width: '14%',
      align: 'right',
      cell: (r) =>
        canWrite && r.status !== 'Settled' && r.status !== 'Closed' ? (
          <div className="flex justify-end gap-1.5">
            <Button
              variant="outline"
              size="sm"
              leftIcon={<Coins className="h-3.5 w-3.5" />}
              onClick={() => {
                setCostOrder(r);
                setCostAmount('1000000');
              }}
            >
              Cost
            </Button>
            <Button
              variant="ghost"
              size="sm"
              leftIcon={<CheckCheck className="h-3.5 w-3.5" />}
              isLoading={settleMutation.isPending}
              onClick={() => {
                settleMutation.mutate(r.id, {
                  onSuccess: () => toast.success(`Order ${r.orderNo} settled`),
                  onError: (e) => toast.error(e instanceof Error ? e.message : 'Settle failed'),
                });
              }}
            >
              Settle
            </Button>
          </div>
        ) : (
          <span className="text-xs text-ink-muted">—</span>
        ),
    },
  ];

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <p className="text-xs text-ink-secondary">
          {isId
            ? 'Pelacakan anggaran & realisasi proyek internal, event, R&D, serta settlement akhir periode.'
            : 'Internal order budget tracking vs actual cost accumulation and period settlement.'}
        </p>
        {canWrite ? (
          <Button variant="primary" size="sm" leftIcon={<Plus className="h-4 w-4" />} onClick={() => setCreateOpen(true)}>
            {isId ? 'Buat Internal Order' : 'New Internal Order'}
          </Button>
        ) : null}
      </div>

      <VirtualizedTable
        data={orders}
        columns={columns}
        getRowId={(r) => r.id}
        isLoading={ordersQuery.isLoading}
        error={ordersQuery.error}
        onRetry={() => void ordersQuery.refetch()}
        emptyTitle={isId ? 'Belum Ada Internal Order' : 'No Internal Orders'}
        emptyDescription={isId ? 'Buat internal order untuk melacak biaya proyek atau kampanye.' : 'Create an internal order to track event, R&D, or CapEx costs.'}
      />

      <AppDialog open={createOpen} onOpenChange={setCreateOpen} title={isId ? 'Buat Internal Order (CO)' : 'New Internal Order'} size="md">
        <form
          onSubmit={(e) => {
            e.preventDefault();
            createMutation.mutate(
              {
                orderNo: orderNo.trim(),
                name: name.trim(),
                orderType,
                responsibleCostCenterId: ccId || undefined,
                budgetAmount,
              },
              {
                onSuccess: () => {
                  toast.success(isId ? 'Internal Order dibuat' : 'Internal Order created');
                  setCreateOpen(false);
                  setOrderNo('');
                  setName('');
                },
                onError: (err) => toast.error(err instanceof Error ? err.message : 'Create failed'),
              }
            );
          }}
          className="space-y-4"
        >
          <div className="grid grid-cols-2 gap-3">
            <FormField label={isId ? 'No. Order' : 'Order No'} htmlFor="ioNo" required>
              <Input id="ioNo" value={orderNo} onChange={(e) => setOrderNo(e.target.value)} placeholder="IO-EVT-2601" required />
            </FormField>
            <FormField label={isId ? 'Tipe' : 'Order Type'} htmlFor="ioType">
              <Select
                id="ioType"
                value={orderType}
                onValueChange={setOrderType}
                options={[
                  { value: 'Event', label: 'Event' },
                  { value: 'R&D', label: 'R&D' },
                  { value: 'CapEx', label: 'CapEx' },
                  { value: 'Maintenance', label: 'Maintenance' },
                  { value: 'Campaign', label: 'Campaign' },
                ]}
              />
            </FormField>
          </div>
          <FormField label={isId ? 'Nama Order' : 'Order Name'} htmlFor="ioName" required>
            <Input id="ioName" value={name} onChange={(e) => setName(e.target.value)} placeholder="Pameran Industri Q4" required />
          </FormField>
          <div className="grid grid-cols-2 gap-3">
            <FormField label="Cost Center" htmlFor="ioCc">
              <Select
                id="ioCc"
                value={ccId}
                onValueChange={setCcId}
                options={[{ value: '', label: '—' }, ...costCenters.map((c) => ({ value: c.id, label: `${c.code} · ${c.name}` }))]}
              />
            </FormField>
            <FormField label={isId ? 'Anggaran (Budget)' : 'Budget Amount'} htmlFor="ioBudget" required>
              <Input id="ioBudget" type="number" step="0.01" value={budgetAmount} onChange={(e) => setBudgetAmount(e.target.value)} required />
            </FormField>
          </div>
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" onClick={() => setCreateOpen(false)}>Cancel</Button>
            <Button type="submit" variant="primary" isLoading={createMutation.isPending}>Save</Button>
          </div>
        </form>
      </AppDialog>

      <AppDialog open={costOrder !== null} onOpenChange={(o) => !o && setCostOrder(null)} title={`Post Actual Cost — ${costOrder?.orderNo ?? ''}`} size="sm">
        <form
          onSubmit={(e) => {
            e.preventDefault();
            if (!costOrder) return;
            postCostMutation.mutate(
              { id: costOrder.id, amount: costAmount },
              {
                onSuccess: () => {
                  toast.success('Actual cost posted');
                  setCostOrder(null);
                },
                onError: (err) => toast.error(err instanceof Error ? err.message : 'Post cost failed'),
              }
            );
          }}
          className="space-y-4"
        >
          <FormField label={isId ? 'Nominal Biaya' : 'Cost Amount'} htmlFor="ioPostAmt" required>
            <Input id="ioPostAmt" type="number" step="0.01" value={costAmount} onChange={(e) => setCostAmount(e.target.value)} required />
          </FormField>
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" onClick={() => setCostOrder(null)}>Cancel</Button>
            <Button type="submit" variant="primary" isLoading={postCostMutation.isPending}>Post Cost</Button>
          </div>
        </form>
      </AppDialog>
    </div>
  );
}
