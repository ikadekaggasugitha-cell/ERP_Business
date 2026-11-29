import { Link } from '@tanstack/react-router';
import { CheckSquare, ChevronRight } from 'lucide-react';
import { EmptyState } from '../../components/ui/EmptyState';
import { ErrorState } from '../../components/ui/ErrorState';
import { CardSkeleton } from '../../components/ui/Skeleton';
import { StatusBadge } from '../../components/ui/StatusBadge';
import type { WorkflowTaskDto } from './dashboard-utils';

export interface PendingApprovalsPanelProps {
  canReadWorkflow: boolean;
  pendingTasks: WorkflowTaskDto[];
  isLoading: boolean;
  error: unknown;
  onRetry: () => void;
  isId: boolean;
}

export function PendingApprovalsPanel({
  canReadWorkflow,
  pendingTasks,
  isLoading,
  error,
  onRetry,
  isId,
}: PendingApprovalsPanelProps) {
  return (
    <article className="lg:col-span-2 rounded-xl border border-border bg-surface p-5 shadow-[var(--shadow-card)]">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-2.5">
          <h2 className="flex items-center gap-2 text-sm sm:text-base font-bold text-slate-900 dark:text-slate-100">
            <CheckSquare className="h-4 w-4 text-amber-600 dark:text-amber-400" aria-hidden="true" />
            {isId ? 'Antrean Persetujuan Workflow Tertunda' : 'Pending Workflow Approvals'}
          </h2>
          {canReadWorkflow ? (
            <StatusBadge
              status="PENDING"
              label={`${pendingTasks.length} ${isId ? 'Menunggu' : 'Pending'}`}
            />
          ) : null}
        </div>
        <Link
          to={'/workflow' as never}
          className="inline-flex items-center gap-1 text-xs font-semibold text-brand-700 hover:text-brand-800 dark:text-brand-400 dark:hover:text-brand-300"
        >
          {isId ? 'Buka Antrean Otorisasi' : 'Open Workflow Queue'}
          <ChevronRight className="h-3.5 w-3.5" aria-hidden="true" />
        </Link>
      </div>

      <div className="mt-4">
        {!canReadWorkflow ? (
          <EmptyState
            title={isId ? 'Izin Workflow Diperlukan' : 'Workflow Permission Required'}
            description={
              isId
                ? 'Anda memerlukan izin workflow:read untuk melihat tugas persetujuan.'
                : 'Requires workflow:read permission to list pending tasks.'
            }
          />
        ) : isLoading ? (
          <CardSkeleton />
        ) : error ? (
          <ErrorState
            error={error}
            title={isId ? 'Gagal Memuat Antrean Persetujuan' : 'Failed to Load Approval Tasks'}
            onRetry={onRetry}
          />
        ) : pendingTasks.length === 0 ? (
          <EmptyState
            title={isId ? 'Tidak Ada Persetujuan Tertunda' : 'No Pending Approvals'}
            description={
              isId
                ? 'Semua dokumen persetujuan untuk entitas ini telah diproses.'
                : 'All approval workflow tasks for this entity have been processed.'
            }
          />
        ) : (
          <ul className="space-y-2.5">
            {pendingTasks.slice(0, 6).map((task) => (
              <li
                key={task.id}
                className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-border-subtle bg-surface-alt/70 dark:border-slate-800 dark:bg-slate-800/40 px-4 py-3 transition-colors hover:border-border"
              >
                <div className="flex items-center gap-3 min-w-0">
                  <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg border border-brand-200 bg-brand-50 text-brand-700 dark:border-brand-900 dark:bg-brand-950/60 dark:text-brand-400">
                    <CheckSquare className="h-4 w-4" aria-hidden="true" />
                  </span>
                  <div className="min-w-0">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="font-mono text-xs sm:text-sm font-bold text-slate-900 dark:text-slate-100">
                        {task.documentRef}
                      </span>
                      <StatusBadge status={task.instanceStatus || 'PENDING'} />
                    </div>
                    <p className="mt-0.5 text-xs text-slate-500 dark:text-slate-400 truncate">
                      {isId ? 'Pengaju:' : 'Requested by:'}{' '}
                      <span className="font-medium text-slate-700 dark:text-slate-300">
                        {task.createdBy}
                      </span>{' '}
                      · {isId ? 'Otorisator:' : 'Assignee:'}{' '}
                      <span className="font-mono">{task.assigneeId}</span>
                    </p>
                  </div>
                </div>

                <Link
                  to={'/workflow' as never}
                  className="inline-flex h-8 items-center gap-1 rounded-lg border border-border bg-surface px-3 text-xs font-semibold text-slate-700 shadow-2xs hover:bg-surface-muted dark:text-slate-200"
                >
                  {isId ? 'Tinjau' : 'Review'}
                  <ChevronRight className="h-3.5 w-3.5" aria-hidden="true" />
                </Link>
              </li>
            ))}
          </ul>
        )}
      </div>
    </article>
  );
}
