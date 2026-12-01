import { useMemo } from 'react';
import { VirtualizedTable, type ColumnDef } from '@/components/data-table/VirtualizedTable';
import { Input } from '@/components/ui/Input';
import { StatusBadge } from '@/components/ui/StatusBadge';
import type { PageMeta } from '@/types';
import type { WorkflowDefinition } from './workflow-api';
import type { WorkflowText } from './workflow-i18n';

interface WorkflowDefinitionsTabProps {
  definitions: WorkflowDefinition[];
  pageMeta: PageMeta | undefined;
  page: number;
  docTypeFilter: string;
  isLoading: boolean;
  error: unknown;
  onPageChange: (page: number) => void;
  onDocTypeFilterChange: (val: string) => void;
  onRetry: () => void;
  txt: WorkflowText;
}

export function WorkflowDefinitionsTab({
  definitions,
  pageMeta,
  page,
  docTypeFilter,
  isLoading,
  error,
  onPageChange,
  onDocTypeFilterChange,
  onRetry,
  txt,
}: WorkflowDefinitionsTabProps) {
  const definitionColumns = useMemo<ColumnDef<WorkflowDefinition>[]>(
    () => [
      {
        accessorKey: 'code',
        header: 'Code',
        cell: (row) => (
          <span className="font-mono text-xs font-semibold text-[var(--text-primary)]">
            {row.code}
          </span>
        ),
      },
      {
        accessorKey: 'documentType',
        header: 'Document Type',
        cell: (row) => <span className="font-mono text-xs">{row.documentType}</span>,
      },
      {
        accessorKey: 'version',
        header: 'Version',
        cell: (row) => <span className="font-mono text-xs">v{row.version}</span>,
      },
      {
        accessorKey: 'isActive',
        header: 'State',
        cell: (row) => <StatusBadge status={row.isActive ? 'ACTIVE' : 'INACTIVE'} />,
      },
    ],
    [],
  );

  return (
    <VirtualizedTable
      data={definitions}
      columns={definitionColumns}
      getRowId={(row) => row.id}
      isLoading={isLoading}
      error={error}
      onRetry={onRetry}
      emptyTitle={txt.emptyDefinitionsTitle}
      emptyDescription={txt.emptyDefinitionsDesc}
      onResetFilters={() => {
        onDocTypeFilterChange('');
        onPageChange(1);
      }}
      pagination={{
        page,
        size: 50,
        totalElements: pageMeta?.totalElements ?? definitions.length,
        totalPages: Math.max(1, pageMeta?.totalPages ?? 1),
        pageBase: 1,
        onPageChange,
      }}
      toolbar={{
        filters: (
          <div className="w-60">
            <Input
              value={docTypeFilter}
              onChange={(e) => {
                onDocTypeFilterChange(e.target.value);
                onPageChange(1);
              }}
              placeholder="Filter exact documentType..."
            />
          </div>
        ),
      }}
    />
  );
}
