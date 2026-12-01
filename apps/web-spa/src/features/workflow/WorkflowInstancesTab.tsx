import { useMemo, useState } from 'react';
import { VirtualizedTable, type ColumnDef } from '@/components/data-table/VirtualizedTable';
import { Button } from '@/components/ui/Button';
import { Select } from '@/components/ui/Select';
import { StatusBadge } from '@/components/ui/StatusBadge';
import type { PageMeta } from '@/types';
import type { WorkflowInstance } from './workflow-api';
import type { WorkflowText } from './workflow-i18n';

interface WorkflowInstancesTabProps {
  instances: WorkflowInstance[];
  pageMeta: PageMeta | undefined;
  page: number;
  statusFilter: string;
  isLoading: boolean;
  error: unknown;
  onPageChange: (page: number) => void;
  onStatusFilterChange: (status: string) => void;
  onRetry: () => void;
  onInspectInstance: (instanceId: string) => void;
  txt: WorkflowText;
}

export function WorkflowInstancesTab({
  instances,
  pageMeta,
  page,
  statusFilter,
  isLoading,
  error,
  onPageChange,
  onStatusFilterChange,
  onRetry,
  onInspectInstance,
  txt,
}: WorkflowInstancesTabProps) {
  const [instSearch, setInstSearch] = useState('');

  const filteredInstances = useMemo(() => {
    const q = instSearch.trim().toLowerCase();
    if (!q) return instances;
    return instances.filter(
      (i) => i.documentRef.toLowerCase().includes(q) || i.status.toLowerCase().includes(q),
    );
  }, [instances, instSearch]);

  const instanceColumns = useMemo<ColumnDef<WorkflowInstance>[]>(
    () => [
      {
        accessorKey: 'documentRef',
        header: 'Document Ref',
        cell: (row) => (
          <span className="font-mono text-xs font-semibold text-[var(--text-primary)]">
            {row.documentRef}
          </span>
        ),
      },
      {
        accessorKey: 'status',
        header: 'Status',
        cell: (row) => <StatusBadge status={row.status} />,
      },
      {
        accessorKey: 'currentStep',
        header: 'Step',
        cell: (row) => <span className="font-mono text-xs">{row.currentStep ?? 1}</span>,
      },
      {
        accessorKey: 'definitionId',
        header: 'Definition ID',
        cell: (row) => (
          <span className="font-mono text-xs text-[var(--text-muted)]">{row.definitionId}</span>
        ),
      },
      {
        header: 'Actions',
        cell: (row) => (
          <div onClick={(e) => e.stopPropagation()}>
            <Button size="sm" variant="outline" onClick={() => onInspectInstance(row.id)}>
              {txt.inspectTimeline}
            </Button>
          </div>
        ),
      },
    ],
    [onInspectInstance, txt.inspectTimeline],
  );

  return (
    <VirtualizedTable
      data={filteredInstances}
      columns={instanceColumns}
      getRowId={(row) => row.id}
      isLoading={isLoading}
      error={error}
      onRetry={onRetry}
      onRowClick={(row) => onInspectInstance(row.id)}
      emptyTitle={txt.emptyInstancesTitle}
      emptyDescription={txt.emptyInstancesDesc}
      onResetFilters={() => {
        onStatusFilterChange('ALL');
        setInstSearch('');
        onPageChange(1);
      }}
      pagination={{
        page,
        size: 25,
        totalElements: pageMeta?.totalElements ?? filteredInstances.length,
        totalPages: Math.max(1, pageMeta?.totalPages ?? 1),
        pageBase: 1,
        onPageChange,
      }}
      toolbar={{
        searchValue: instSearch,
        onSearchChange: setInstSearch,
        searchPlaceholder: 'Search instances...',
        filters: (
          <div className="w-40">
            <Select
              value={statusFilter}
              onValueChange={(next) => {
                onStatusFilterChange(next);
                onPageChange(1);
              }}
              options={[
                { value: 'ALL', label: 'All Statuses' },
                { value: 'Pending', label: 'Pending' },
                { value: 'Approved', label: 'Approved' },
                { value: 'Rejected', label: 'Rejected' },
              ]}
            />
          </div>
        ),
      }}
    />
  );
}
