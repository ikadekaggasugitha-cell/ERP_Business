import { useMemo, useState } from 'react';
import { VirtualizedTable, type ColumnDef } from '@/components/data-table/VirtualizedTable';
import { AppDialog } from '@/components/ui/AppDialog';
import { Button } from '@/components/ui/Button';
import { exportToCsv } from '@/lib/export';
import { indexById } from '@/lib/feature-utils';
import type { PageMeta } from '@/types';
import type { HrEmployee, HrPosition } from './hr-api';
import type { HrText } from './hr-i18n';

interface HrPositionsTabProps {
  positions: HrPosition[];
  pageMeta: PageMeta | undefined;
  page: number;
  onPageChange: (page: number) => void;
  isLoading: boolean;
  error: unknown;
  onRetry: () => void;
  txt: HrText;
}

export function HrPositionsTab({
  positions,
  pageMeta,
  page,
  onPageChange,
  isLoading,
  error,
  onRetry,
  txt,
}: HrPositionsTabProps) {
  const [posSearch, setPosSearch] = useState('');

  const filteredPositions = useMemo(() => {
    const q = posSearch.trim().toLowerCase();
    if (!q) return positions;
    return positions.filter(
      (p) => p.code.toLowerCase().includes(q) || p.title.toLowerCase().includes(q),
    );
  }, [positions, posSearch]);

  const positionById = useMemo(() => indexById(positions), [positions]);

  const positionColumns = useMemo<ColumnDef<HrPosition>[]>(
    () => [
      {
        accessorKey: 'code',
        header: txt.colPositionCode,
        cell: (row) => (
          <span className="font-mono text-xs font-semibold text-[var(--text-primary)]">
            {row.code}
          </span>
        ),
      },
      {
        accessorKey: 'title',
        header: txt.colPositionTitle,
      },
      {
        accessorKey: 'parentPositionId',
        header: txt.colParentPosition,
        cell: (row) => {
          const parent = row.parentPositionId ? positionById.get(row.parentPositionId) : undefined;
          return (
            <span className="text-xs text-[var(--text-secondary)]">
              {parent ? `${parent.code} — ${parent.title}` : row.parentPositionId ?? '—'}
            </span>
          );
        },
      },
      {
        accessorKey: 'organizationRefId',
        header: txt.colOrgRef,
        cell: (row) => (
          <span className="font-mono text-xs text-[var(--text-muted)]">
            {row.organizationRefId}
          </span>
        ),
      },
    ],
    [positionById, txt],
  );

  return (
    <VirtualizedTable
      data={filteredPositions}
      columns={positionColumns}
      getRowId={(row) => row.id}
      isLoading={isLoading}
      error={error}
      onRetry={onRetry}
      emptyTitle={txt.emptyPositionsTitle}
      emptyDescription={txt.emptyPositionsDesc}
      onResetFilters={() => {
        setPosSearch('');
        onPageChange(1);
      }}
      pagination={{
        page,
        size: 100,
        totalElements: pageMeta?.totalElements ?? filteredPositions.length,
        totalPages: Math.max(1, pageMeta?.totalPages ?? 1),
        pageBase: 1,
        onPageChange,
      }}
      toolbar={{
        searchValue: posSearch,
        onSearchChange: setPosSearch,
        searchPlaceholder: 'Search positions...',
        onExportCsv: () =>
          exportToCsv(
            filteredPositions,
            [
              { header: txt.colPositionCode, accessor: (r) => r.code },
              { header: txt.colPositionTitle, accessor: (r) => r.title },
              { header: txt.colOrgRef, accessor: (r) => r.organizationRefId },
            ],
            'hr-positions.csv',
          ),
      }}
    />
  );
}

interface TerminateEmployeeDialogProps {
  target: HrEmployee | null;
  isPending: boolean;
  onClose: () => void;
  onConfirm: () => void;
  txt: HrText;
}

export function TerminateEmployeeDialog({
  target,
  isPending,
  onClose,
  onConfirm,
  txt,
}: TerminateEmployeeDialogProps) {
  return (
    <AppDialog
      open={Boolean(target)}
      onOpenChange={(nextOpen) => {
        if (!nextOpen) onClose();
      }}
      title={txt.terminateTitle}
      description={txt.terminateDescription}
      size="sm"
      footer={
        <div className="flex justify-end gap-2">
          <Button variant="secondary" onClick={onClose} disabled={isPending}>
            {txt.cancel}
          </Button>
          <Button variant="danger" onClick={onConfirm} disabled={isPending}>
            {txt.terminateConfirm}
          </Button>
        </div>
      }
    >
      {target && (
        <div className="rounded-lg border border-rose-500/20 bg-rose-500/5 p-3 text-sm">
          <div className="font-semibold text-[var(--text-primary)]">{target.fullName}</div>
          <div className="font-mono text-xs text-[var(--text-secondary)]">
            {target.employeeNo} · v{target.rowVersion}
          </div>
        </div>
      )}
    </AppDialog>
  );
}
