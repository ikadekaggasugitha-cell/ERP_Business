import { useMemo, useState } from 'react';
import { useMutation } from '@tanstack/react-query';
import { CheckCircle, Send } from 'lucide-react';
import { toast } from 'sonner';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { Button } from '../../components/ui/Button';
import { Select } from '../../components/ui/Select';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { formatDate } from '@/lib/decimal';
import { showApiError } from '@/lib/feature-utils';
import type { PageMeta } from '@/types';
import { approvePurchaseRequisition, submitPurchaseRequisition } from './api';
import { PR_STATUS_TONE } from './helpers';
import { RequisitionDetailDrawer } from './ProcurementDrawers';
import type { PurchaseRequisitionRecord } from './types';

export interface RequisitionsTabProps {
  activeOrgId: string;
  requisitions: PurchaseRequisitionRecord[];
  pageMeta?: PageMeta;
  page: number;
  onPageChange: (page: number) => void;
  statusFilter: string;
  onStatusFilterChange: (status: string) => void;
  isLoading: boolean;
  error: unknown;
  onRetry: () => void;
  canWrite: boolean;
  canApprove: boolean;
  locale: 'id' | 'en';
  formatItem: (id: string) => string;
  onMutated: () => void;
}

export function RequisitionsTab({
  activeOrgId,
  requisitions,
  pageMeta,
  page,
  onPageChange,
  statusFilter,
  onStatusFilterChange,
  isLoading,
  error,
  onRetry,
  canWrite,
  canApprove,
  locale,
  formatItem,
  onMutated,
}: RequisitionsTabProps) {
  const [search, setSearch] = useState('');
  const [selectedPrId, setSelectedPrId] = useState<string | null>(null);

  const submitPrMutation = useMutation({
    mutationFn: (pr: PurchaseRequisitionRecord) => submitPurchaseRequisition(pr.id, pr.rowVersion),
    onSuccess: (updated) => {
      toast.success(`Requisition ${updated.prNo} submitted`);
      onMutated();
    },
    onError: (err) => showApiError(err, 'Failed to submit requisition'),
  });

  const approvePrMutation = useMutation({
    mutationFn: (pr: PurchaseRequisitionRecord) => approvePurchaseRequisition(pr.id, pr.rowVersion),
    onSuccess: (updated) => {
      toast.success(`Requisition ${updated.prNo} approved`);
      onMutated();
    },
    onError: (err) => showApiError(err, 'Failed to approve requisition'),
  });

  const filteredRequisitions = useMemo(() => {
    const q = search.trim().toLowerCase();
    if (!q) return requisitions;
    return requisitions.filter(
      (pr) =>
        pr.prNo.toLowerCase().includes(q) ||
        (pr.workflowRef ?? '').toLowerCase().includes(q) ||
        pr.status.toLowerCase().includes(q)
    );
  }, [requisitions, search]);

  const columns: ColumnDef<PurchaseRequisitionRecord>[] = [
    {
      header: 'PR Number',
      accessorKey: 'prNo',
      width: '18%',
      cell: (row) => (
        <span className="font-mono font-semibold text-brand-700 dark:text-brand-400">
          {row.prNo}
        </span>
      ),
    },
    {
      header: 'Needed Date',
      accessorKey: 'neededDate',
      width: '15%',
      cell: (row) => (
        <span className="font-mono text-xs">
          {row.neededDate ? formatDate(row.neededDate, locale) : '—'}
        </span>
      ),
    },
    {
      header: 'Workflow Ref',
      accessorKey: 'workflowRef',
      width: '25%',
      cell: (row) => <span className="text-xs text-ink-muted">{row.workflowRef || '—'}</span>,
    },
    {
      header: 'Status',
      accessorKey: 'status',
      width: '15%',
      cell: (row) => (
        <StatusBadge
          status={row.status.toUpperCase()}
          label={row.status}
          tone={PR_STATUS_TONE[row.status] ?? 'neutral'}
        />
      ),
    },
    {
      header: 'Actions',
      width: '27%',
      align: 'right',
      cell: (row) => (
        <div
          className="inline-flex items-center justify-end gap-1"
          onClick={(e) => e.stopPropagation()}
        >
          {canWrite && row.status === 'Draft' ? (
            <Button
              variant="outline"
              size="xs"
              aria-label={`Submit PR ${row.prNo}`}
              leftIcon={<Send className="h-3 w-3" />}
              isLoading={submitPrMutation.isPending}
              onClick={() => submitPrMutation.mutate(row)}
            >
              Submit
            </Button>
          ) : canApprove && row.status === 'Submitted' ? (
            <Button
              variant="primary"
              size="xs"
              aria-label={`Approve PR ${row.prNo}`}
              leftIcon={<CheckCircle className="h-3 w-3" />}
              isLoading={approvePrMutation.isPending}
              onClick={() => approvePrMutation.mutate(row)}
            >
              Approve
            </Button>
          ) : (
            <span className="text-[11px] text-ink-muted">{row.status}</span>
          )}
        </div>
      ),
    },
  ];

  return (
    <>
      <VirtualizedTable
        data={filteredRequisitions}
        columns={columns}
        getRowId={(r) => r.id}
        isLoading={isLoading}
        error={error}
        onRetry={onRetry}
        onRowClick={(row) => setSelectedPrId(row.id)}
        emptyTitle="No Purchase Requisitions"
        emptyDescription="Submit internal material requests for review and approval before issuing POs."
        onResetFilters={
          search || statusFilter !== 'ALL'
            ? () => {
                setSearch('');
                onStatusFilterChange('ALL');
                onPageChange(1);
              }
            : undefined
        }
        toolbar={{
          searchValue: search,
          onSearchChange: setSearch,
          searchPlaceholder: 'Search PR number or workflow ref...',
          filters: (
            <div className="w-40">
              <Select
                aria-label="Filter PR status"
                value={statusFilter}
                onValueChange={(v) => {
                  onStatusFilterChange(v);
                  onPageChange(1);
                }}
                options={[
                  { value: 'ALL', label: 'All Statuses' },
                  { value: 'Draft', label: 'Draft' },
                  { value: 'Submitted', label: 'Submitted' },
                  { value: 'Approved', label: 'Approved' },
                ]}
              />
            </div>
          ),
        }}
        pagination={
          pageMeta
            ? {
                page,
                size: pageMeta.size || 50,
                totalElements: pageMeta.totalElements,
                totalPages: Math.max(pageMeta.totalPages, 1),
                pageBase: 1,
                onPageChange,
              }
            : undefined
        }
      />

      <RequisitionDetailDrawer
        activeOrgId={activeOrgId}
        selectedPrId={selectedPrId}
        onClose={() => setSelectedPrId(null)}
        canWrite={canWrite}
        canApprove={canApprove}
        locale={locale}
        formatItem={formatItem}
        isSubmittingPr={submitPrMutation.isPending}
        isApprovingPr={approvePrMutation.isPending}
        onSubmitPr={(pr) => submitPrMutation.mutate(pr)}
        onApprovePr={(pr) => approvePrMutation.mutate(pr)}
      />
    </>
  );
}
