import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Banknote, CheckCircle2, Download, Play } from 'lucide-react';
import { toast } from 'sonner';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { Select } from '@/components/ui/Select';
import { StatusBadge } from '@/components/ui/StatusBadge';
import { apiClient, resolveApiBaseUrl, unwrapListResponse } from '@/lib/api';
import { formatCurrency, formatDate, type SupportedLocale } from '@/lib/decimal';
import { exportToCsv } from '@/lib/export';
import { formatShortRef } from '@/lib/format';
import { showApiError, todayIso } from '@/lib/feature-utils';
import { useAuthStore } from '@/store/auth-store';
import type { ListEnvelope } from '@/types';

export interface PaymentRunItemDto {
  id: string;
  paymentRunId: string;
  apInvoiceId: string;
  invoiceDate: string;
  invoiceNo: string;
  vendorId: string;
  dueDate: string;
  payAmount: string;
  selected: boolean;
  rowVersion: number;
}

export interface PaymentRunDto {
  id: string;
  runNo: string;
  runDate: string;
  dueDateCutoff: string;
  currencyCode: string;
  status: string;
  totalAmount: string;
  invoiceCount: number;
  rowVersion: number;
  items?: PaymentRunItemDto[];
}

export interface ApPaymentRunsTabProps {
  canWrite: boolean;
  canApprove: boolean;
  numberLocale: SupportedLocale;
}

export function ApPaymentRunsTab({
  canWrite,
  canApprove,
  numberLocale,
}: ApPaymentRunsTabProps) {
  const queryClient = useQueryClient();
  const [dueDateCutoff, setDueDateCutoff] = useState(todayIso());
  const [currencyCode, setCurrencyCode] = useState('IDR');
  const [selectedRunId, setSelectedRunId] = useState<string | null>(null);

  const runsQuery = useQuery({
    queryKey: ['ap-payment-runs'],
    retry: false,
    queryFn: async () => {
      const res = await apiClient<ListEnvelope<PaymentRunDto> | PaymentRunDto[]>('/payment-runs', {
        query: { page: 1, size: 25 },
      });
      return unwrapListResponse(res).items;
    },
  });

  const detailQuery = useQuery({
    queryKey: ['ap-payment-runs', 'detail', selectedRunId],
    enabled: Boolean(selectedRunId),
    retry: false,
    queryFn: () => apiClient<PaymentRunDto>(`/payment-runs/${encodeURIComponent(selectedRunId!)}`),
  });

  const createMutation = useMutation({
    mutationFn: () =>
      apiClient<PaymentRunDto>('/payment-runs', {
        method: 'POST',
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify({ dueDateCutoff, currencyCode }),
      }),
    onSuccess: (created) => {
      toast.success(`Payment proposal ${created.runNo} created (${created.invoiceCount} bills)`);
      setSelectedRunId(created.id);
      void queryClient.invalidateQueries({ queryKey: ['ap-payment-runs'] });
    },
    onError: (err) => showApiError(err, 'Failed to create payment proposal'),
  });

  const toggleMutation = useMutation({
    mutationFn: ({ runId, itemId, selected }: { runId: string; itemId: string; selected: boolean }) =>
      apiClient<PaymentRunDto>(
        `/payment-runs/${encodeURIComponent(runId)}/items/${encodeURIComponent(itemId)}`,
        {
          method: 'PATCH',
          body: JSON.stringify({ selected }),
        }
      ),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['ap-payment-runs'] });
      void detailQuery.refetch();
    },
    onError: (err) => showApiError(err, 'Failed to toggle proposal item'),
  });

  const approveMutation = useMutation({
    mutationFn: (run: PaymentRunDto) =>
      apiClient<PaymentRunDto>(`/payment-runs/${encodeURIComponent(run.id)}/approve`, {
        method: 'POST',
        ifMatch: String(run.rowVersion),
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify({}),
      }),
    onSuccess: (updated) => {
      toast.success(`Payment run ${updated.runNo} approved`);
      void queryClient.invalidateQueries({ queryKey: ['ap-payment-runs'] });
      void detailQuery.refetch();
    },
    onError: (err) => showApiError(err, 'Failed to approve payment run'),
  });

  const executeMutation = useMutation({
    mutationFn: (run: PaymentRunDto) =>
      apiClient<PaymentRunDto>(`/payment-runs/${encodeURIComponent(run.id)}/execute`, {
        method: 'POST',
        ifMatch: String(run.rowVersion),
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify({}),
      }),
    onSuccess: (updated) => {
      toast.success(`Payment run ${updated.runNo} executed & AP bills settled`);
      void queryClient.invalidateQueries({ queryKey: ['ap-payment-runs'] });
      void queryClient.invalidateQueries({ queryKey: ['ap-invoices'] });
      void detailQuery.refetch();
    },
    onError: (err) => showApiError(err, 'Failed to execute payment run'),
  });

  const runs = runsQuery.data ?? [];
  const activeRun = detailQuery.data ?? runs.find((r) => r.id === selectedRunId) ?? null;

  const handleExportBatchCsv = async () => {
    if (!activeRun) return;
    const rows = (activeRun.items ?? []).filter((it) => it.selected);
    const { token, activeOrg } = useAuthStore.getState();
    if (token) {
      try {
        const res = await fetch(
          `${resolveApiBaseUrl()}/payment-runs/${encodeURIComponent(activeRun.id)}/export-bank`,
          {
            headers: {
              Authorization: `Bearer ${token}`,
              ...(activeOrg?.id ? { 'X-Organization-Id': activeOrg.id } : {}),
            },
          }
        );
        if (res.ok) {
          const csvText = await res.text();
          const blob = new Blob([csvText], { type: 'text/csv;charset=utf-8;' });
          const url = URL.createObjectURL(blob);
          const a = document.createElement('a');
          a.href = url;
          a.download = `bifast-${activeRun.runNo}.csv`;
          a.click();
          URL.revokeObjectURL(url);
          toast.success(`Exported ${rows.length} BI-FAST items from server`);
          return;
        }
      } catch {
        // Fallback to local CSV generation below
      }
    }
    exportToCsv(
      rows,
      [
        { header: 'Run No', accessor: () => activeRun.runNo },
        { header: 'Invoice No', accessor: (r) => r.invoiceNo },
        { header: 'Vendor ID', accessor: (r) => r.vendorId },
        { header: 'Due Date', accessor: (r) => r.dueDate },
        { header: 'Currency', accessor: () => activeRun.currencyCode },
        { header: 'Pay Amount', accessor: (r) => r.payAmount },
      ],
      `${activeRun.runNo}_bank_batch.csv`
    );
    toast.success(`Exported ${rows.length} payment items to CSV`);
  };

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-border bg-surface p-4">
        <div>
          <h2 className="text-sm font-semibold text-ink">Automatic Payment Program (F110)</h2>
          <p className="text-xs text-ink-muted">
            Select due vendor bills up to cutoff date, approve payment proposal, export bank batch CSV, and settle AP balances atomically.
          </p>
        </div>
        {canWrite ? (
          <div className="flex flex-wrap items-center gap-2">
            <Input
              aria-label="Due Date Cutoff"
              type="date"
              className="w-40"
              value={dueDateCutoff}
              onChange={(e) => setDueDateCutoff(e.target.value)}
            />
            <Select
              aria-label="Payment Run Currency"
              className="w-28"
              value={currencyCode}
              onValueChange={setCurrencyCode}
              options={[
                { value: 'IDR', label: 'IDR' },
                { value: 'USD', label: 'USD' },
                { value: 'SGD', label: 'SGD' },
                { value: 'EUR', label: 'EUR' },
              ]}
            />
            <Button
              variant="primary"
              leftIcon={<Banknote className="h-4 w-4" />}
              isLoading={createMutation.isPending}
              onClick={() => createMutation.mutate()}
            >
              Create Proposal (F110)
            </Button>
          </div>
        ) : null}
      </div>

      <div className="grid grid-cols-1 gap-4 lg:grid-cols-12">
        <div className="rounded-xl border border-border bg-surface lg:col-span-5">
          <div className="border-b border-border px-4 py-2.5 text-xs font-semibold text-ink-2">
            Payment Proposals ({runs.length})
          </div>
          {runsQuery.isLoading ? (
            <p className="p-4 text-xs text-ink-muted">Loading payment runs…</p>
          ) : runs.length === 0 ? (
            <p className="p-4 text-xs text-ink-muted">No F110 payment runs created yet.</p>
          ) : (
            <div className="divide-y divide-border">
              {runs.map((run) => (
                <button
                  key={run.id}
                  type="button"
                  onClick={() => setSelectedRunId(run.id)}
                  className={`flex w-full items-center justify-between gap-3 px-4 py-3 text-left text-xs transition-colors hover:bg-bg-hover cursor-pointer ${
                    activeRun?.id === run.id ? 'bg-bg-selected' : ''
                  }`}
                >
                  <div>
                    <div className="font-mono font-semibold text-ink">{run.runNo}</div>
                    <div className="mt-0.5 text-ink-muted">
                      Cutoff {formatDate(run.dueDateCutoff, numberLocale)} · {run.invoiceCount} bills
                    </div>
                  </div>
                  <div className="flex flex-col items-end gap-1">
                    <StatusBadge status={run.status.toUpperCase()} label={run.status} />
                    <span className="font-money font-semibold text-ink tabular-nums">
                      {formatCurrency(run.totalAmount, run.currencyCode, numberLocale)}
                    </span>
                  </div>
                </button>
              ))}
            </div>
          )}
        </div>

        <div className="rounded-xl border border-border bg-surface lg:col-span-7">
          <div className="flex flex-wrap items-center justify-between gap-2 border-b border-border px-4 py-2.5">
            <span className="text-xs font-semibold text-ink-2">
              {activeRun ? `Proposal Items — ${activeRun.runNo}` : 'Select a Payment Run'}
            </span>
            {activeRun ? (
              <div className="flex items-center gap-2">
                {(activeRun.items ?? []).some((i) => i.selected) ? (
                  <Button
                    size="xs"
                    variant="outline"
                    leftIcon={<Download className="h-3.5 w-3.5" />}
                    onClick={() => void handleExportBatchCsv()}
                  >
                    Export Bank CSV
                  </Button>
                ) : null}
                {canApprove && activeRun.status === 'Proposal' ? (
                  <Button
                    size="xs"
                    variant="primary"
                    leftIcon={<CheckCircle2 className="h-3.5 w-3.5" />}
                    isLoading={approveMutation.isPending}
                    onClick={() => approveMutation.mutate(activeRun)}
                  >
                    Approve Run
                  </Button>
                ) : null}
                {canApprove && activeRun.status === 'Approved' ? (
                  <Button
                    size="xs"
                    variant="success"
                    leftIcon={<Play className="h-3.5 w-3.5" />}
                    isLoading={executeMutation.isPending}
                    onClick={() => executeMutation.mutate(activeRun)}
                  >
                    Execute Batch
                  </Button>
                ) : null}
              </div>
            ) : null}
          </div>

          {!activeRun ? (
            <p className="p-6 text-xs text-ink-muted">
              Select a payment proposal on the left to inspect included vendor bills or execute batch settlement.
            </p>
          ) : (activeRun.items ?? []).length === 0 ? (
            <p className="p-6 text-xs text-ink-muted">No due recorded AP invoices matched this cutoff.</p>
          ) : (
            <div className="divide-y divide-border">
              {(activeRun.items ?? []).map((it) => (
                <label
                  key={it.id}
                  className="flex flex-wrap items-center justify-between gap-3 px-4 py-2.5 text-xs hover:bg-bg-hover cursor-pointer"
                >
                  <div className="flex items-center gap-3">
                    <input
                      type="checkbox"
                      checked={it.selected}
                      disabled={!canWrite || activeRun.status !== 'Proposal' || toggleMutation.isPending}
                      onChange={(e) =>
                        toggleMutation.mutate({
                          runId: activeRun.id,
                          itemId: it.id,
                          selected: e.target.checked,
                        })
                      }
                    />
                    <div>
                      <div className="font-mono font-semibold text-ink">{it.invoiceNo}</div>
                      <div className="text-ink-muted">
                        Vendor {formatShortRef(it.vendorId)} · Due {formatDate(it.dueDate, numberLocale)}
                      </div>
                    </div>
                  </div>
                  <span className="font-money font-semibold text-ink tabular-nums">
                    {formatCurrency(it.payAmount, activeRun.currencyCode, numberLocale)}
                  </span>
                </label>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
