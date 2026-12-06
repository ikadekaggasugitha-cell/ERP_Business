import { Link } from '@tanstack/react-router';
import { ChevronRight } from 'lucide-react';
import { EmptyState } from '../../components/ui/EmptyState';
import { ErrorState } from '../../components/ui/ErrorState';
import { CardSkeleton } from '../../components/ui/Skeleton';
import { StatusBadge } from '../../components/ui/StatusBadge';
import type { WorkflowTaskDto } from './dashboard-utils';

const UUID_REGEX = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

function formatActorRef(value: string, isId: boolean): string {
  const clean = value?.trim();
  if (!clean) return '—';
  if (UUID_REGEX.test(clean)) {
    return `${isId ? 'Pengguna' : 'User'} #${clean.slice(-4).toUpperCase()}`;
  }
  return clean;
}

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
    <article className="rounded-xl border border-border bg-surface shadow-[var(--shadow-card)] overflow-hidden">
      <div className="flex flex-wrap items-center justify-between gap-3 border-b border-border bg-surface-alt px-4 py-2.5">
                  <div className="flex flex-wrap items-center gap-2">
          <h2 className="text-[13px] font-semibold text-ink">
            {isId ? 'Antrean Persetujuan Workflow Tertunda' : 'Pending Workflow Approvals'}
          </h2>
          <span className="font-mono text-[10px] text-ink-muted">BC-WF</span>
          {canReadWorkflow ? (
            <StatusBadge
              status="PENDING"
              label={`${pendingTasks.length} ${isId ? 'Menunggu' : 'Pending'}`}
            />
          ) : null}
        </div>
        <Link
                  to={'/workflow' as never}
          className="inline-flex items-center gap-1 text-xs font-medium text-cool hover:underline underline-offset-2"
        >
          {isId ? 'Buka Antrean Otorisasi' : 'Open Workflow Queue'}
          <ChevronRight className="h-3.5 w-3.5" aria-hidden="true" />
        </Link>
      </div>

      <div>
        {!canReadWorkflow ? (
          <div className="p-4">
            <EmptyState
              title={isId ? 'Izin Workflow Diperlukan' : 'Workflow Permission Required'}
              description={
                isId
                  ? 'Anda memerlukan izin workflow:read untuk melihat tugas persetujuan.'
                  : 'Requires workflow:read permission to list pending tasks.'
              }
            />
          </div>
        ) : isLoading ? (
          <div className="p-4">
            <CardSkeleton className="border-0 p-0" />
          </div>
        ) : error ? (
          <div className="p-4">
            <ErrorState
              error={error}
              title={isId ? 'Gagal Memuat Antrean Persetujuan' : 'Failed to Load Approval Tasks'}
              onRetry={onRetry}
            />
          </div>
        ) : pendingTasks.length === 0 ? (
          <div className="p-4">
            <EmptyState
              title={isId ? 'Tidak Ada Persetujuan Tertunda' : 'No Pending Approvals'}
              description={
                isId
                  ? 'Semua dokumen persetujuan untuk entitas ini telah diproses.'
                  : 'All approval workflow tasks for this entity have been processed.'
              }
            />
          </div>
        ) : (
          <ul className="divide-y divide-border-subtle">
            {pendingTasks.slice(0, 6).map((task) => (
              <li
                key={task.id}
                className="flex flex-wrap items-center justify-between gap-3 px-4 py-2.5 hover:bg-surface-alt transition-colors"
              >
                <div className="min-w-0">
        <div className="flex flex-wrap items-center gap-2">
                    <span className="font-mono text-xs font-medium text-ink">
                      {task.documentRef}
                    </span>
                    <StatusBadge status={task.instanceStatus || 'PENDING'} />
                  </div>
                  <p className="mt-0.5 text-xs text-ink-muted truncate">
                    {isId ? 'Pengaju:' : 'Requested by:'}{' '}
                    <span className="font-medium text-ink-2" title={task.createdBy}>
                      {formatActorRef(task.createdBy, isId)}
                    </span>
                    {', '}
                    {isId ? 'Otorisator:' : 'Assignee:'}{' '}
                    <span className="font-mono text-ink-2" title={task.assigneeId}>
                      {formatActorRef(task.assigneeId, isId)}
                    </span>
                  </p>
                </div>

                <Link
          to={'/workflow' as never}
                  className="inline-flex h-7 items-center gap-1 rounded border border-border bg-surface px-2.5 text-xs font-medium text-ink hover:bg-surface-muted transition-colors"
                >
                  {isId ? 'Tinjau' : 'Review'}
                  <ChevronRight className="h-3.5 w-3.5 text-ink-muted" aria-hidden="true" />
                </Link>
              </li>
            ))}
          </ul>
        )}
      </div>
    </article>
  );
}
