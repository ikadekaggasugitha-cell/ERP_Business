import { useState } from 'react';
import { ShieldAlert, ShieldCheck } from 'lucide-react';
import { toast } from 'sonner';
import { Button } from '../../components/ui/Button';
import { FormField } from '../../components/ui/FormField';
import { Input } from '../../components/ui/Input';
import { Select } from '../../components/ui/Select';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { formatCurrency } from '@/lib/decimal';
import {
  useProjectBudgetCheckMutation,
  useProjectBudgetsQuery,
  useProjectCostsQuery,
  useProjectWbsQuery,
  type ProjectBudgetCheckResult,
  type ProjectDto,
} from './project-api';

export interface ProjectAvcTabProps {
  orgId?: string;
  isActive: boolean;
  currency: string;
  locale: 'id' | 'en';
  projects: ProjectDto[];
}

function avcTone(status: string): 'success' | 'warning' | 'danger' | 'neutral' {
  if (status === 'ALLOWED') return 'success';
  if (status === 'WARNING') return 'warning';
  if (status === 'BLOCKED') return 'danger';
  return 'neutral';
}

export function ProjectAvcTab({
  orgId,
  isActive,
  currency,
  locale,
  projects,
}: ProjectAvcTabProps) {
  const isId = locale === 'id';
  const [selectedProjectId, setSelectedProjectId] = useState('');
  const [wbsId, setWbsId] = useState('ALL');
  const [requestedAmount, setRequestedAmount] = useState('5000000');
  const [checkResult, setCheckResult] = useState<ProjectBudgetCheckResult | null>(null);

  const resolvedProjectId = selectedProjectId || projects[0]?.id || '';

  const wbsQ = useProjectWbsQuery(orgId, isActive ? resolvedProjectId : undefined);
  const budgetsQ = useProjectBudgetsQuery(orgId, resolvedProjectId, isActive && Boolean(resolvedProjectId));
  const costsQ = useProjectCostsQuery(orgId, resolvedProjectId, isActive && Boolean(resolvedProjectId));
  const checkMutation = useProjectBudgetCheckMutation();

  const wbsList = wbsQ.data ?? [];
  const budgets = budgetsQ.data ?? [];
  const costs = costsQ.data ?? [];

  const handleRunAvc = () => {
    if (!resolvedProjectId) return;
    checkMutation.mutate(
      { projectId: resolvedProjectId, wbsElementId: wbsId, requestedAmount },
      {
        onSuccess: (res) => {
          setCheckResult(res);
          if (res.controlStatus === 'BLOCKED') {
            toast.error(isId ? 'Anggaran WBS tidak mencukupi (BLOCKED)' : 'Budget exceeded (BLOCKED)');
          } else {
            toast.success(`AVC Check: ${res.controlStatus}`);
          }
        },
        onError: (err) => toast.error(err instanceof Error ? err.message : 'AVC check failed'),
      }
    );
  };

  return (
    <div className="space-y-5">
      <div className="rounded-xl border border-border-default bg-surface-base p-4 space-y-4">
        <div className="flex items-center gap-2 text-sm font-semibold text-ink-primary">
          <ShieldAlert className="h-4 w-4 text-brand-600" />
          <span>{isId ? 'Availability Control (AVC) Anggaran Proyek & WBS' : 'Project & WBS Budget Availability Control'}</span>
        </div>

        <div className="grid grid-cols-1 gap-3 sm:grid-cols-4 items-end">
          <FormField label={isId ? 'Proyek' : 'Project'} htmlFor="avcProj">
            <Select
              id="avcProj"
              value={resolvedProjectId}
              onValueChange={(v) => {
                setSelectedProjectId(v);
                setWbsId('ALL');
                setCheckResult(null);
              }}
              options={projects.length > 0 ? projects.map((p) => ({ value: p.id, label: `${p.code} · ${p.name}` })) : [{ value: '', label: 'No Project' }]}
            />
          </FormField>
          <FormField label="WBS Element" htmlFor="avcWbs">
            <Select
              id="avcWbs"
              value={wbsId}
              onValueChange={setWbsId}
              options={[{ value: 'ALL', label: isId ? 'Semua WBS' : 'All WBS' }, ...wbsList.map((w) => ({ value: w.id, label: `${w.code} · ${w.name}` }))]}
            />
          </FormField>
          <FormField label={isId ? 'Nominal PR/PO Baru' : 'Requested Commitment'} htmlFor="avcAmt">
            <Input
              id="avcAmt"
              type="number"
              step="0.01"
              value={requestedAmount}
              onChange={(e) => setRequestedAmount(e.target.value)}
            />
          </FormField>
          <Button
            variant="primary"
            size="sm"
            leftIcon={<ShieldCheck className="h-4 w-4" />}
            isLoading={checkMutation.isPending}
            disabled={!resolvedProjectId}
            onClick={handleRunAvc}
          >
            {isId ? 'Cek Ketersediaan (AVC)' : 'Run AVC Check'}
          </Button>
        </div>

        {checkResult ? (
          <div className="rounded-lg border border-border-subtle bg-surface-subtle p-4 space-y-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <span className="text-xs font-semibold text-ink-secondary">
                {isId ? 'Hasil Availability Control:' : 'Availability Control Decision:'}
              </span>
              <StatusBadge status={checkResult.controlStatus} tone={avcTone(checkResult.controlStatus)} />
            </div>
            <div className="grid grid-cols-2 gap-3 sm:grid-cols-4 text-xs font-mono tabular-nums">
              <div>
                <div className="text-ink-muted">Budget Total</div>
                <div className="font-semibold">{formatCurrency(checkResult.budgetTotal, currency, locale)}</div>
              </div>
              <div>
                <div className="text-ink-muted">Actual Spent</div>
                <div className="font-semibold">{formatCurrency(checkResult.actualSpent, currency, locale)}</div>
              </div>
              <div>
                <div className="text-ink-muted">Available Budget</div>
                <div className="font-semibold text-emerald-600">{formatCurrency(checkResult.availableBudget, currency, locale)}</div>
              </div>
              <div>
                <div className="text-ink-muted">Projected Utilization</div>
                <div className="font-bold">{checkResult.utilizationPct}%</div>
              </div>
            </div>
          </div>
        ) : null}
      </div>

      <div className="grid grid-cols-1 gap-4 md:grid-cols-2 text-xs">
        <div className="rounded-xl border border-border-default bg-surface-base p-4 space-y-2">
          <div className="font-semibold text-ink-primary">{isId ? `Anggaran Proyek (${budgets.length})` : `Project Budgets (${budgets.length})`}</div>
          {budgets.length === 0 ? (
            <p className="text-ink-muted">{isId ? 'Belum ada anggaran untuk proyek ini.' : 'No budgets defined.'}</p>
          ) : (
            <div className="divide-y divide-border-subtle font-mono tabular-nums">
              {budgets.map((b) => (
                <div key={b.id} className="flex items-center justify-between py-1.5">
                  <span>v{b.version} ({b.status})</span>
                  <span className="font-semibold">{formatCurrency(b.budgetAmount, currency, locale)}</span>
                </div>
              ))}
            </div>
          )}
        </div>
        <div className="rounded-xl border border-border-default bg-surface-base p-4 space-y-2">
          <div className="font-semibold text-ink-primary">{isId ? `Realisasi Biaya (${costs.length})` : `Recorded Costs (${costs.length})`}</div>
          {costs.length === 0 ? (
            <p className="text-ink-muted">{isId ? 'Belum ada biaya tercatat.' : 'No costs posted.'}</p>
          ) : (
            <div className="divide-y divide-border-subtle font-mono tabular-nums">
              {costs.map((c) => (
                <div key={c.id} className="flex items-center justify-between py-1.5">
                  <span>{c.postingDate} · {c.costType}</span>
                  <span className="font-semibold">{formatCurrency(c.amount, currency, locale)}</span>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
