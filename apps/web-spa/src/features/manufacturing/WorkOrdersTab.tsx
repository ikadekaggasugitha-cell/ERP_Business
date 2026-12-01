import { useMemo, useState } from 'react';
import { useMutation } from '@tanstack/react-query';
import { CheckCircle2, Edit3, Play, Trash2 } from 'lucide-react';
import { toast } from 'sonner';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { Button } from '../../components/ui/Button';
import { Select } from '../../components/ui/Select';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { formatNumber } from '../../lib/decimal';
import { exportToCsv } from '../../lib/export';
import type { PageMeta } from '../../types';
import { releaseWorkOrder } from './api';
import { shortId, showApiError } from '../../lib/feature-utils';
import { WO_STATUS_TONE } from './helpers';
import { WorkOrderDetailDrawer } from './ManufacturingDrawers';
import type { BomRecord, WorkOrderRecord } from './types';
import { CompleteWorkOrderDialog, DeleteWorkOrderDialog } from './WorkOrderDialogs';

export interface WorkOrdersTabProps {
  activeOrgId: string;
  workOrders: WorkOrderRecord[];
  pageMeta?: PageMeta;
  page: number;
  onPageChange: (page: number) => void;
  statusFilter: string;
  onStatusFilterChange: (status: string) => void;
  isLoading: boolean;
  error: unknown;
  onRetry: () => void;
  canWrite: boolean;
  locale: 'id' | 'en';
  bomMap: Map<string, BomRecord>;
  formatItem: (id: string) => string;
  onEditWo: (wo: WorkOrderRecord) => void;
  onMutated: () => void;
}

export function WorkOrdersTab({
  activeOrgId,
  workOrders,
  pageMeta,
  page,
  onPageChange,
  statusFilter,
  onStatusFilterChange,
  isLoading,
  error,
  onRetry,
  canWrite,
  locale,
  bomMap,
  formatItem,
  onEditWo,
  onMutated,
}: WorkOrdersTabProps) {
  const [search, setSearch] = useState('');
  const [selectedWo, setSelectedWo] = useState<WorkOrderRecord | null>(null);
  const [completingWo, setCompletingWo] = useState<WorkOrderRecord | null>(null);
  const [deletingWo, setDeletingWo] = useState<WorkOrderRecord | null>(null);

  const releaseWoMutation = useMutation({
    mutationFn: (wo: WorkOrderRecord) => releaseWorkOrder(wo.id, wo.rowVersion),
    onSuccess: (updated) => {
      toast.success(`Work order ${updated.woNo} released to shop floor`);
      setSelectedWo(null);
      onMutated();
    },
    onError: (err) => showApiError(err, 'Failed to release work order'),
  });

  const filteredWorkOrders = useMemo(() => {
    const q = search.trim().toLowerCase();
    if (!q) return workOrders;
    return workOrders.filter(
      (wo) =>
        wo.woNo.toLowerCase().includes(q) ||
        formatItem(wo.productItemId).toLowerCase().includes(q) ||
        (wo.salesOrderRef ?? '').toLowerCase().includes(q) ||
        wo.status.toLowerCase().includes(q)
    );
  }, [workOrders, search, formatItem]);

  const columns: ColumnDef<WorkOrderRecord>[] = [
    {
      header: 'WO Number',
      accessorKey: 'woNo',
      width: '14%',
      cell: (row) => (
        <span className="font-mono font-semibold text-brand-700 dark:text-brand-400">
          {row.woNo}
        </span>
      ),
    },
    {
      header: 'Finished Product',
      accessorKey: 'productItemId',
      width: '25%',
      cell: (row) => <span className="font-medium">{formatItem(row.productItemId)}</span>,
    },
    {
      header: 'BOM',
      accessorKey: 'bomId',
      width: '13%',
      cell: (row) => {
        const bom = bomMap.get(row.bomId);
        return (
          <span className="font-mono text-xs text-slate-600 dark:text-slate-300">
            {bom ? `${bom.code} v${bom.version}` : shortId(row.bomId)}
          </span>
        );
      },
    },
    {
      header: 'Planned',
      accessorKey: 'plannedQty',
      width: '10%',
      align: 'right',
      cell: (row) => <span className="font-money">{formatNumber(row.plannedQty, 2, locale)}</span>,
    },
    {
      header: 'Produced',
      accessorKey: 'producedQty',
      width: '10%',
      align: 'right',
      cell: (row) => (
        <span className="font-money font-semibold text-emerald-700 dark:text-emerald-300">
          {formatNumber(row.producedQty, 2, locale)}
        </span>
      ),
    },
    {
      header: 'Status',
      accessorKey: 'status',
      width: '11%',
      cell: (row) => (
        <StatusBadge
          status={row.status.toUpperCase()}
          label={row.status}
          tone={WO_STATUS_TONE[row.status] ?? 'neutral'}
        />
      ),
    },
    {
      header: 'Actions',
      width: '17%',
      align: 'right',
      cell: (row) => (
        <div
          className="inline-flex items-center justify-end gap-1"
          onClick={(e) => e.stopPropagation()}
        >
          {canWrite && row.status === 'Planned' ? (
            <>
              <Button
                variant="outline"
                size="xs"
                aria-label={`Release ${row.woNo}`}
                leftIcon={<Play className="h-3 w-3 text-brand-600" />}
                isLoading={releaseWoMutation.isPending}
                onClick={() => releaseWoMutation.mutate(row)}
              >
                Release
              </Button>
              <Button
                variant="ghost"
                size="xs"
                aria-label={`Edit WO ${row.woNo}`}
                onClick={() => onEditWo(row)}
              >
                <Edit3 className="h-3.5 w-3.5" />
              </Button>
              <Button
                variant="ghost"
                size="xs"
                aria-label={`Delete WO ${row.woNo}`}
                className="text-rose-600"
                onClick={() => setDeletingWo(row)}
              >
                <Trash2 className="h-3.5 w-3.5" />
              </Button>
            </>
          ) : canWrite && row.status === 'Released' ? (
            <Button
              variant="primary"
              size="xs"
              aria-label={`Complete ${row.woNo}`}
              leftIcon={<CheckCircle2 className="h-3 w-3" />}
              onClick={() => setCompletingWo(row)}
            >
              Complete
            </Button>
          ) : (
            <span className="text-[11px] text-slate-400">Closed</span>
          )}
        </div>
      ),
    },
  ];

  return (
    <>
      <VirtualizedTable
        data={filteredWorkOrders}
        columns={columns}
        getRowId={(r) => r.id}
        isLoading={isLoading}
        error={error}
        onRetry={onRetry}
        onRowClick={setSelectedWo}
        emptyTitle="No Work Orders Found"
        emptyDescription="Create a work order linked to an active Bill of Materials to schedule production."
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
          searchPlaceholder: 'Search WO number, product, or sales ref...',
          filters: (
            <div className="w-40">
              <Select
                aria-label="Filter work order status"
                value={statusFilter}
                onValueChange={(v) => {
                  onStatusFilterChange(v);
                  onPageChange(1);
                }}
                options={[
                  { value: 'ALL', label: 'All Statuses' },
                  { value: 'Planned', label: 'Planned' },
                  { value: 'Released', label: 'Released' },
                  { value: 'Completed', label: 'Completed' },
                ]}
              />
            </div>
          ),
          onExportCsv: () =>
            exportToCsv(
              filteredWorkOrders,
              [
                { header: 'WO Number', accessor: (r) => r.woNo },
                { header: 'Product', accessor: (r) => formatItem(r.productItemId) },
                { header: 'BOM ID', accessor: (r) => r.bomId },
                { header: 'Planned Qty', accessor: (r) => r.plannedQty },
                { header: 'Produced Qty', accessor: (r) => r.producedQty },
                { header: 'Status', accessor: (r) => r.status },
              ],
              'manufacturing-work-orders.csv'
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

      <CompleteWorkOrderDialog
        completingWo={completingWo}
        onClose={() => setCompletingWo(null)}
        onCompleted={() => {
          setCompletingWo(null);
          setSelectedWo(null);
          onMutated();
        }}
      />

      <DeleteWorkOrderDialog
        deletingWo={deletingWo}
        onClose={() => setDeletingWo(null)}
        onDeleted={() => {
          setDeletingWo(null);
          setSelectedWo(null);
          onMutated();
        }}
      />

      <WorkOrderDetailDrawer
        activeOrgId={activeOrgId}
        selectedWo={selectedWo}
        onClose={() => setSelectedWo(null)}
        canWrite={canWrite}
        locale={locale}
        formatItem={formatItem}
        isReleasingWo={releaseWoMutation.isPending}
        onDeleteWo={setDeletingWo}
        onEditWo={onEditWo}
        onReleaseWo={(wo) => releaseWoMutation.mutate(wo)}
        onCompleteWo={setCompletingWo}
      />
    </>
  );
}
