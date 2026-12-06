import { useMemo, useState } from 'react';
import { Check, ShieldAlert, X } from 'lucide-react';
import { VirtualizedTable, type ColumnDef } from '@/components/data-table/VirtualizedTable';
import { Button } from '@/components/ui/Button';
import { Select } from '@/components/ui/Select';
import { StatusBadge } from '@/components/ui/StatusBadge';
import { formatShortRef } from '@/lib/format';
import type { PageMeta } from '@/types';
import type { WorkflowTask } from './workflow-api';
import type { WorkflowText } from './workflow-i18n';

interface WorkflowTasksTabProps {
  tasks: WorkflowTask[];
  pageMeta: PageMeta | undefined;
  page: number;
  statusFilter: string;
  isLoading: boolean;
  error: unknown;
  canApprove: boolean;
  currentUserId: string | undefined;
  onPageChange: (page: number) => void;
  onStatusFilterChange: (status: string) => void;
  onRetry: () => void;
  onOpenDecision: (mode: 'Approve' | 'Reject', task: WorkflowTask) => void;
  onInspectInstance: (instanceId: string) => void;
  txt: WorkflowText;
}

export function WorkflowTasksTab({
  tasks,
  pageMeta,
  page,
  statusFilter,
  isLoading,
  error,
  canApprove,
  currentUserId,
  onPageChange,
  onStatusFilterChange,
  onRetry,
  onOpenDecision,
  onInspectInstance,
  txt,
}: WorkflowTasksTabProps) {
  const [taskSearch, setTaskSearch] = useState('');

  const filteredTasks = useMemo(() => {
    const q = taskSearch.trim().toLowerCase();
    if (!q) return tasks;
    return tasks.filter(
      (t) =>
        t.documentRef.toLowerCase().includes(q) ||
        t.assigneeId.toLowerCase().includes(q) ||
        t.instanceId.toLowerCase().includes(q),
    );
  }, [tasks, taskSearch]);

  const taskColumns = useMemo<ColumnDef<WorkflowTask>[]>(
    () => [
      {
        accessorKey: 'documentRef',
        header: 'Document Ref',
        cell: (row) => (
          <div>
            <div className="font-mono text-xs font-semibold text-[var(--text-primary)]">
              {row.documentRef}
            </div>
            <div className="font-mono text-[11px] text-[var(--text-muted)]">
              inst: {row.instanceId.slice(0, 8)}
            </div>
          </div>
        ),
      },
      {
        accessorKey: 'assigneeId',
        header: 'Assignee',
        cell: (row) => (
          <span title={row.assigneeId} className="font-mono text-xs text-[var(--text-secondary)]">
            {formatShortRef(row.assigneeId)}
          </span>
        ),
      },
      {
        accessorKey: 'decision',
        header: 'Decision',
        cell: (row) => <StatusBadge status={row.decision ?? 'Pending'} />,
      },
      {
        accessorKey: 'instanceStatus',
        header: 'Instance Status',
        cell: (row) => <StatusBadge status={row.instanceStatus} />,
      },
      {
        header: 'SoD Guard',
        cell: (row) => {
          const isSelf = Boolean(currentUserId && row.createdBy === currentUserId);
          return isSelf ? (
            <span className="inline-flex items-center gap-1 rounded-md border border-warn-border bg-warn-soft px-2 py-0.5 text-xs font-medium text-warn">
              <ShieldAlert className="h-3 w-3" />
              {txt.sodBadge}
            </span>
          ) : (
            <span className="text-xs text-[var(--text-muted)]">Eligible</span>
          );
        },
      },
      {
        header: 'Actions',
        cell: (task) => {
          const isPending = !task.decision;
          return (
            <div className="flex items-center gap-1.5" onClick={(e) => e.stopPropagation()}>
              {canApprove && isPending && (
                <>
                  <Button size="sm" onClick={() => onOpenDecision('Approve', task)}>
                    <Check className="mr-1 h-3.5 w-3.5" />
                    {txt.approve}
                  </Button>
                  <Button size="sm" variant="danger" onClick={() => onOpenDecision('Reject', task)}>
                    <X className="mr-1 h-3.5 w-3.5" />
                    {txt.reject}
                  </Button>
                </>
              )}
              <Button size="sm" variant="outline" onClick={() => onInspectInstance(task.instanceId)}>
                {txt.inspectTimeline}
              </Button>
            </div>
          );
        },
      },
    ],
    [canApprove, currentUserId, onInspectInstance, onOpenDecision, txt],
  );

  return (
    <VirtualizedTable
      data={filteredTasks}
      columns={taskColumns}
      getRowId={(row) => row.id}
      isLoading={isLoading}
      error={error}
      onRetry={onRetry}
      onRowClick={(row) => onInspectInstance(row.instanceId)}
      emptyTitle={txt.emptyTasksTitle}
      emptyDescription={txt.emptyTasksDesc}
      onResetFilters={() => {
        onStatusFilterChange('ALL');
        setTaskSearch('');
        onPageChange(1);
      }}
      pagination={{
        page,
        size: 25,
        totalElements: pageMeta?.totalElements ?? filteredTasks.length,
        totalPages: Math.max(1, pageMeta?.totalPages ?? 1),
        pageBase: 1,
        onPageChange,
      }}
      toolbar={{
        searchValue: taskSearch,
        onSearchChange: setTaskSearch,
        searchPlaceholder: 'Search document ref or assignee...',
        filters: (
          <div className="w-44">
            <Select
              value={statusFilter}
              onValueChange={(next) => {
                onStatusFilterChange(next);
                onPageChange(1);
              }}
              options={[
                { value: 'pending', label: txt.filterPending },
                { value: 'ALL', label: txt.filterAll },
                { value: 'decided', label: txt.filterDecided },
              ]}
            />
          </div>
        ),
      }}
    />
  );
}
