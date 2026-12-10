import { useMemo, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { CheckCircle2, Layers, Plus, RotateCcw } from 'lucide-react';
import { toast } from 'sonner';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { AppDialog } from '../../components/ui/AppDialog';
import { Button } from '../../components/ui/Button';
import { FormField } from '../../components/ui/FormField';
import { Input } from '../../components/ui/Input';
import { Select } from '../../components/ui/Select';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { formatCurrency, formatNumber } from '@/lib/decimal';
import {
  createSalesReturn,
  listSalesReturns,
  runAatpCheck,
  transitionSalesReturn,
  type AatpCheckResponse,
  type SalesReturnRecord,
} from './api';
import type { SalesOrderRecord } from './types';

export interface SalesReturnsAatpTabProps {
  activeOrgId: string;
  isActive: boolean;
  canWrite: boolean;
  locale: 'id' | 'en';
  defaultCurrency: string;
  orders: SalesOrderRecord[];
  customerOptions: Array<{ value: string; label: string }>;
  formatCustomer: (id: string) => string;
  onMutated: () => void;
}

export function SalesReturnsAatpTab({
  activeOrgId,
  isActive,
  canWrite,
  locale,
  defaultCurrency,
  orders,
  customerOptions,
  formatCustomer,
  onMutated,
}: SalesReturnsAatpTabProps) {
  const qc = useQueryClient();
  const isId = locale === 'id';

  const [createOpen, setCreateOpen] = useState(false);
  const [rmaNo, setRmaNo] = useState('');
  const [returnType, setReturnType] = useState<'RMA' | 'CreditMemo' | 'DebitMemo'>('RMA');
  const [customerId, setCustomerId] = useState('');
  const [salesOrderId, setSalesOrderId] = useState('');
  const [taxInvoiceNo, setTaxInvoiceNo] = useState('');
  const [reason, setReason] = useState('');
  const [totalAmount, setTotalAmount] = useState('0');

  const [defaultAvailQty, setDefaultAvailQty] = useState('100');
  const [aatpResult, setAatpResult] = useState<AatpCheckResponse | null>(null);

  const returnsQ = useQuery({
    queryKey: ['sales-returns', activeOrgId],
    queryFn: () => listSalesReturns(),
    enabled: Boolean(activeOrgId) && isActive,
    retry: false,
  });

  const createMutation = useMutation({
    mutationFn: createSalesReturn,
    onSuccess: () => {
      toast.success(isId ? 'Dokumen RMA / Memo dibuat' : 'Sales Return created');
      setCreateOpen(false);
      setRmaNo('');
      setReason('');
      void qc.invalidateQueries({ queryKey: ['sales-returns'] });
      onMutated();
    },
    onError: (err) => toast.error(err instanceof Error ? err.message : 'Failed'),
  });

  const transitionMutation = useMutation({
    mutationFn: ({ id, action }: { id: string; action: 'approve' | 'complete' }) =>
      transitionSalesReturn(id, action),
    onSuccess: () => {
      toast.success(isId ? 'Status RMA / Memo diperbarui' : 'Return status updated');
      void qc.invalidateQueries({ queryKey: ['sales-returns'] });
      onMutated();
    },
    onError: (err) => toast.error(err instanceof Error ? err.message : 'Action failed'),
  });

  const aatpMutation = useMutation({
    mutationFn: runAatpCheck,
    onSuccess: (res) => {
      setAatpResult(res);
      toast.success(isId ? `aATP mengevaluasi ${res.evaluatedOrders} SO` : `Evaluated ${res.evaluatedOrders} orders`);
    },
    onError: (err) => toast.error(err instanceof Error ? err.message : 'aATP check failed'),
  });

  const returns = useMemo(() => returnsQ.data?.items ?? [], [returnsQ.data?.items]);
  const defaultCustomer = customerOptions[0]?.value ?? '';

  const cols: ColumnDef<SalesReturnRecord>[] = [
    {
      header: 'RMA / Memo',
      accessorKey: 'rmaNo',
      width: '16%',
      cell: (r) => (
        <div className="text-xs">
          <div className="font-mono font-semibold text-brand-700 dark:text-brand-400">{r.rmaNo}</div>
          <div className="text-ink-muted">{r.returnType}</div>
        </div>
      ),
    },
    {
      header: isId ? 'Pelanggan & Faktur Pajak' : 'Customer & Tax Ref',
      accessorKey: 'customerId',
      width: '28%',
      cell: (r) => (
        <div className="text-xs">
          <div className="font-medium text-ink-primary">{formatCustomer(r.customerId)}</div>
          <div className="text-ink-muted font-mono">{r.taxInvoiceNo ? `Tax: ${r.taxInvoiceNo}` : r.reason || '—'}</div>
        </div>
      ),
    },
    {
      header: isId ? 'Nilai' : 'Amount',
      accessorKey: 'totalAmount',
      width: '18%',
      align: 'right',
      cell: (r) => <span className="font-mono tabular-nums">{formatCurrency(r.totalAmount, r.currencyCode || defaultCurrency, locale)}</span>,
    },
    {
      header: 'Status',
      accessorKey: 'status',
      width: '14%',
      cell: (r) => (
        <StatusBadge
          status={r.status}
          tone={r.status === 'Completed' ? 'success' : r.status === 'Approved' ? 'info' : 'neutral'}
        />
      ),
    },
    {
      header: isId ? 'Aksi' : 'Action',
      accessorKey: 'id',
      width: '24%',
      align: 'right',
      cell: (r) =>
        canWrite && r.status === 'Draft' ? (
          <Button
            variant="outline"
            size="sm"
            leftIcon={<CheckCircle2 className="h-3.5 w-3.5" />}
            onClick={() => transitionMutation.mutate({ id: r.id, action: 'approve' })}
          >
            Approve
          </Button>
        ) : canWrite && r.status === 'Approved' ? (
          <Button
            variant="primary"
            size="sm"
            onClick={() => transitionMutation.mutate({ id: r.id, action: 'complete' })}
          >
            Complete
          </Button>
        ) : (
          <span className="text-xs text-ink-muted">—</span>
        ),
    },
  ];

  return (
    <div className="space-y-6 pt-2">
      <div className="rounded-xl border border-border-default bg-surface-base p-4 space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex items-center gap-2 text-sm font-semibold text-ink-primary">
            <Layers className="h-4 w-4 text-brand-600" />
            <span>{isId ? 'aATP & Alokasi Backorder Sales Order' : 'Advanced ATP & Backorder Check'}</span>
          </div>
          <div className="flex items-center gap-2">
            <div className="w-40">
              <Input
                id="aatpDefaultAvail"
                type="number"
                step="1"
                value={defaultAvailQty}
                onChange={(e) => setDefaultAvailQty(e.target.value)}
                placeholder="Default Stock Pool"
              />
            </div>
            <Button
              variant="outline"
              size="sm"
              isLoading={aatpMutation.isPending}
              onClick={() => aatpMutation.mutate({ defaultAvailableQty: defaultAvailQty })}
            >
              {isId ? 'Simulasi aATP' : 'Run aATP Check'}
            </Button>
          </div>
        </div>
        {aatpResult ? (
          <div className="rounded-lg border border-border-subtle bg-surface-subtle p-3 space-y-2 text-xs">
            <div className="flex flex-wrap gap-6 font-mono tabular-nums">
              <span>Evaluated SOs: <strong>{aatpResult.evaluatedOrders}</strong></span>
              <span>Backorder / Partial: <strong className={aatpResult.backorderOrders > 0 ? 'text-amber-600' : 'text-emerald-600'}>{aatpResult.backorderOrders}</strong></span>
            </div>
            {aatpResult.data.length === 0 ? (
              <p className="text-ink-muted">{isId ? 'Tidak ada SO Draft/Confirmed terbuka.' : 'No open Draft/Confirmed orders to evaluate.'}</p>
            ) : (
              <div className="divide-y divide-border-subtle">
                {aatpResult.data.map((o) => (
                  <div key={o.salesOrderId} className="flex flex-wrap items-center justify-between py-1.5 font-mono tabular-nums">
                    <span><strong>{o.soNo}</strong> ({o.orderStatus})</span>
                    <div className="flex items-center gap-3">
                      <span>Alloc {formatNumber(o.allocatedQty, 2, locale)} / {formatNumber(o.requestedQty, 2, locale)}</span>
                      <StatusBadge
                        status={o.atpStatus}
                        tone={o.atpStatus === 'FullATP' ? 'success' : o.atpStatus === 'PartialATP' ? 'warning' : 'danger'}
                      />
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        ) : null}
      </div>

      <div className="space-y-3">
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-2 text-sm font-semibold text-ink-primary">
            <RotateCcw className="h-4 w-4 text-amber-600" />
            <span>{isId ? 'Retur Pelanggan (RMA), Credit Memo & Debit Memo' : 'Sales Returns (RMA), Credit & Debit Memos'}</span>
          </div>
          {canWrite ? (
            <Button
              variant="primary"
              size="sm"
              leftIcon={<Plus className="h-4 w-4" />}
              onClick={() => {
                setCustomerId(defaultCustomer);
                setCreateOpen(true);
              }}
            >
              {isId ? 'Buat RMA / Memo' : 'New RMA / Memo'}
            </Button>
          ) : null}
        </div>

        <VirtualizedTable
          data={returns}
          columns={cols}
          getRowId={(r) => r.id}
          isLoading={returnsQ.isLoading}
          error={returnsQ.error}
          onRetry={() => void returnsQ.refetch()}
          emptyTitle={isId ? 'Belum Ada Retur / Credit Memo' : 'No Sales Returns'}
          emptyDescription={isId ? 'Ajukan RMA atau Credit/Debit Memo dengan referensi Faktur Pajak.' : 'Issue RMAs, Credit Memos, or Debit Memos against customer orders.'}
        />
      </div>

      <AppDialog open={createOpen} onOpenChange={setCreateOpen} title={isId ? 'Buat RMA / Credit-Debit Memo' : 'Create Sales Return / Memo'} size="md">
        <form
          onSubmit={(e) => {
            e.preventDefault();
            createMutation.mutate({
              rmaNo: rmaNo.trim(),
              salesOrderId: salesOrderId || undefined,
              customerId: customerId || defaultCustomer,
              returnType,
              reason: reason.trim(),
              taxInvoiceNo: taxInvoiceNo.trim() || undefined,
              totalAmount,
              currencyCode: defaultCurrency,
            });
          }}
          className="space-y-4"
        >
          <div className="grid grid-cols-2 gap-3">
            <FormField label="RMA / Memo No" htmlFor="sdRmaNo" required>
              <Input id="sdRmaNo" value={rmaNo} onChange={(e) => setRmaNo(e.target.value)} placeholder="RMA-2612-01" required />
            </FormField>
            <FormField label="Type" htmlFor="sdRmaType">
              <Select
                id="sdRmaType"
                value={returnType}
                onValueChange={(v) => setReturnType(v as typeof returnType)}
                options={[
                  { value: 'RMA', label: 'RMA (Retur Barang)' },
                  { value: 'CreditMemo', label: 'CreditMemo' },
                  { value: 'DebitMemo', label: 'DebitMemo' },
                ]}
              />
            </FormField>
          </div>
          <div className="grid grid-cols-2 gap-3">
            <FormField label={isId ? 'Pelanggan' : 'Customer'} htmlFor="sdRmaCust" required>
              <Select id="sdRmaCust" value={customerId || defaultCustomer} onValueChange={setCustomerId} options={customerOptions} />
            </FormField>
            <FormField label="Sales Order (Opsional)" htmlFor="sdRmaSo">
              <Select
                id="sdRmaSo"
                value={salesOrderId}
                onValueChange={setSalesOrderId}
                options={[{ value: '', label: '—' }, ...orders.map((o) => ({ value: o.id, label: o.soNo }))]}
              />
            </FormField>
          </div>
          <div className="grid grid-cols-2 gap-3">
            <FormField label={isId ? 'No. Faktur Pajak' : 'Tax Invoice No'} htmlFor="sdTaxNo">
              <Input id="sdTaxNo" value={taxInvoiceNo} onChange={(e) => setTaxInvoiceNo(e.target.value)} placeholder="010.000-26.00000001" />
            </FormField>
            <FormField label={isId ? 'Nominal' : 'Total Amount'} htmlFor="sdRmaAmt" required>
              <Input id="sdRmaAmt" type="number" step="0.01" value={totalAmount} onChange={(e) => setTotalAmount(e.target.value)} required />
            </FormField>
          </div>
          <FormField label={isId ? 'Alasan' : 'Reason'} htmlFor="sdRmaReason">
            <Input id="sdRmaReason" value={reason} onChange={(e) => setReason(e.target.value)} placeholder="Barang rusak / selisih harga" />
          </FormField>
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" onClick={() => setCreateOpen(false)}>Cancel</Button>
            <Button type="submit" variant="primary" isLoading={createMutation.isPending}>Save</Button>
          </div>
        </form>
      </AppDialog>
    </div>
  );
}
