import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { BellRing, Send } from 'lucide-react';
import { toast } from 'sonner';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { StatusBadge } from '@/components/ui/StatusBadge';
import { apiClient, unwrapListResponse } from '@/lib/api';
import { formatCurrency, formatDate, type SupportedLocale } from '@/lib/decimal';
import { formatShortRef } from '@/lib/format';
import { showApiError, todayIso } from '@/lib/feature-utils';
import type { ListEnvelope } from '@/types';

export interface DunningNoticeDto {
  id: string;
  dunningRunId: string;
  customerId: string;
  arInvoiceId: string;
  invoiceNo: string;
  dueDate: string;
  daysOverdue: number;
  dunningLevel: number;
  overdueAmount: string;
  currencyCode: string;
  status: string;
  rowVersion: number;
}

export interface DunningRunDto {
  id: string;
  runNo: string;
  runDate: string;
  status: string;
  totalNotices: number;
  totalOverdueAmount: string;
  rowVersion: number;
  notices?: DunningNoticeDto[];
}

export interface ArDunningTabProps {
  canWrite: boolean;
  numberLocale: SupportedLocale;
}

const LEVEL_TONE: Record<number, 'warning' | 'danger' | 'info'> = {
  1: 'info',
  2: 'warning',
  3: 'danger',
};

export function ArDunningTab({ canWrite, numberLocale }: ArDunningTabProps) {
  const queryClient = useQueryClient();
  const [runDate, setRunDate] = useState(todayIso());
  const [selectedRunId, setSelectedRunId] = useState<string | null>(null);

  const runsQuery = useQuery({
    queryKey: ['ar-dunning-runs'],
    retry: false,
    queryFn: async () => {
      const res = await apiClient<ListEnvelope<DunningRunDto> | DunningRunDto[]>('/dunning-runs', {
        query: { page: 1, size: 25 },
      });
      return unwrapListResponse(res).items;
    },
  });

  const detailQuery = useQuery({
    queryKey: ['ar-dunning-runs', 'detail', selectedRunId],
    enabled: Boolean(selectedRunId),
    retry: false,
    queryFn: () => apiClient<DunningRunDto>(`/dunning-runs/${encodeURIComponent(selectedRunId!)}`),
  });

  const generateMutation = useMutation({
    mutationFn: () =>
      apiClient<DunningRunDto>('/dunning-runs', {
        method: 'POST',
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify({ runDate }),
      }),
    onSuccess: (created) => {
      toast.success(`Dunning run ${created.runNo} generated (${created.totalNotices} notices)`);
      setSelectedRunId(created.id);
      void queryClient.invalidateQueries({ queryKey: ['ar-dunning-runs'] });
    },
    onError: (err) => showApiError(err, 'Failed to generate dunning run'),
  });

  const sendMutation = useMutation({
    mutationFn: (id: string) =>
      apiClient<DunningRunDto>(`/dunning-runs/${encodeURIComponent(id)}/send`, {
        method: 'POST',
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify({}),
      }),
    onSuccess: (sent) => {
      toast.success(`Dunning notices for ${sent.runNo} marked as Sent`);
      void queryClient.invalidateQueries({ queryKey: ['ar-dunning-runs'] });
      void detailQuery.refetch();
    },
    onError: (err) => showApiError(err, 'Failed to send dunning notices'),
  });

  const runs = runsQuery.data ?? [];
  const activeRun = detailQuery.data ?? runs.find((r) => r.id === selectedRunId) ?? null;

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-border bg-surface p-4">
        <div>
          <h2 className="text-sm font-semibold text-ink">Automated Dunning Runs</h2>
          <p className="text-xs text-ink-muted">
            Scan overdue AR invoices and assign escalation notices (Level 1: 1–30d, Level 2: 31–60d, Level 3: &gt;60d).
          </p>
        </div>
        {canWrite ? (
          <div className="flex items-center gap-2">
            <Input
              aria-label="Dunning Run Date"
              type="date"
              className="w-40"
              value={runDate}
              onChange={(e) => setRunDate(e.target.value)}
            />
            <Button
              variant="primary"
              leftIcon={<BellRing className="h-4 w-4" />}
              isLoading={generateMutation.isPending}
              onClick={() => generateMutation.mutate()}
            >
              Generate Dunning Run
            </Button>
          </div>
        ) : null}
      </div>

      <div className="grid grid-cols-1 gap-4 lg:grid-cols-12">
        <div className="rounded-xl border border-border bg-surface lg:col-span-5">
          <div className="border-b border-border px-4 py-2.5 text-xs font-semibold text-ink-2">
            Dunning Runs ({runs.length})
          </div>
          {runsQuery.isLoading ? (
            <p className="p-4 text-xs text-ink-muted">Loading dunning runs…</p>
          ) : runs.length === 0 ? (
            <p className="p-4 text-xs text-ink-muted">No dunning runs generated yet.</p>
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
                      {formatDate(run.runDate, numberLocale)} · {run.totalNotices} notices
                    </div>
                  </div>
                  <div className="flex flex-col items-end gap-1">
                    <StatusBadge status={run.status.toUpperCase()} label={run.status} />
                    <span className="font-money font-semibold text-ink tabular-nums">
                      {formatCurrency(run.totalOverdueAmount, 'IDR', numberLocale)}
                    </span>
                  </div>
                </button>
              ))}
            </div>
          )}
        </div>

        <div className="rounded-xl border border-border bg-surface lg:col-span-7">
          <div className="flex items-center justify-between gap-2 border-b border-border px-4 py-2.5">
            <span className="text-xs font-semibold text-ink-2">
              {activeRun ? `Notices — ${activeRun.runNo}` : 'Select a Dunning Run'}
            </span>
            {activeRun && canWrite && activeRun.status === 'Draft' ? (
              <Button
                size="xs"
                variant="primary"
                leftIcon={<Send className="h-3.5 w-3.5" />}
                isLoading={sendMutation.isPending}
                onClick={() => sendMutation.mutate(activeRun.id)}
              >
                Send Notices
              </Button>
            ) : null}
          </div>

          {!activeRun ? (
            <p className="p-6 text-xs text-ink-muted">
              Select a dunning run on the left to inspect overdue customer invoices and escalation levels.
            </p>
          ) : (activeRun.notices ?? []).length === 0 ? (
            <p className="p-6 text-xs text-ink-muted">No overdue invoices matched on this run date.</p>
          ) : (
            <div className="divide-y divide-border">
              {(activeRun.notices ?? []).map((n) => (
                <div key={n.id} className="flex flex-wrap items-center justify-between gap-3 px-4 py-2.5 text-xs">
                  <div>
                    <div className="flex items-center gap-2">
                      <span className="font-mono font-semibold text-ink">{n.invoiceNo}</span>
                      <StatusBadge
                        status={n.dunningLevel >= 3 ? 'FAILED' : 'PENDING'}
                        label={`Level ${n.dunningLevel}`}
                        tone={LEVEL_TONE[n.dunningLevel] ?? 'warning'}
                      />
                      <StatusBadge status={n.status.toUpperCase()} label={n.status} />
                    </div>
                    <p className="mt-0.5 text-ink-muted">
                      Customer {formatShortRef(n.customerId)} · Due {formatDate(n.dueDate, numberLocale)} ({n.daysOverdue}d overdue)
                    </p>
                  </div>
                  <span className="font-money font-semibold text-ink tabular-nums">
                    {formatCurrency(n.overdueAmount, n.currencyCode, numberLocale)}
                  </span>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
