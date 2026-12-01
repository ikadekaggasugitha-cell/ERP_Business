import { useMemo, useState } from 'react';
import { CheckCircle2, Undo2 } from 'lucide-react';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { Button } from '../../components/ui/Button';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { formatNumber } from '../../lib/decimal';
import type { PageMeta } from '../../types';
import { RESERVATION_BADGE_TONE } from './helpers';
import {
  IssueReservationDialog,
  ReleaseReservationDialog,
  ReservationDetailDrawer,
} from './ReservationDialogs';
import type { ReservationRecord } from './types';

export interface ReservationsTabProps {
  reservations: ReservationRecord[];
  pageMeta?: PageMeta;
  page: number;
  onPageChange: (page: number) => void;
  isLoading: boolean;
  error: unknown;
  onRetry: () => void;
  canWrite: boolean;
  locale: 'id' | 'en';
  formatWarehouseLabel: (whId: string) => string;
  formatItemLabel: (itemId: string) => string;
  onMutated: () => void;
}

export function ReservationsTab({
  reservations,
  pageMeta,
  page,
  onPageChange,
  isLoading,
  error,
  onRetry,
  canWrite,
  locale,
  formatWarehouseLabel,
  formatItemLabel,
  onMutated,
}: ReservationsTabProps) {
  const [search, setSearch] = useState('');
  const [selectedReservation, setSelectedReservation] = useState<ReservationRecord | null>(null);
  const [issuingReservation, setIssuingReservation] = useState<ReservationRecord | null>(null);
  const [releasingReservation, setReleasingReservation] = useState<ReservationRecord | null>(null);

  const filteredReservations = useMemo(() => {
    const q = search.trim().toLowerCase();
    if (!q) return reservations;
    return reservations.filter((r) => {
      const itemText = formatItemLabel(r.itemId).toLowerCase();
      const whText = formatWarehouseLabel(r.warehouseId).toLowerCase();
      return (
        itemText.includes(q) ||
        whText.includes(q) ||
        r.salesOrderRef.toLowerCase().includes(q) ||
        r.status.toLowerCase().includes(q)
      );
    });
  }, [reservations, search, formatItemLabel, formatWarehouseLabel]);

  const columns: ColumnDef<ReservationRecord>[] = [
    {
      header: 'Item',
      accessorKey: 'itemId',
      width: '24%',
      cell: (row) => <span>{formatItemLabel(row.itemId)}</span>,
    },
    {
      header: 'Warehouse',
      accessorKey: 'warehouseId',
      width: '19%',
      cell: (row) => <span>{formatWarehouseLabel(row.warehouseId)}</span>,
    },
    {
      header: 'Reserved Qty',
      accessorKey: 'reservedQty',
      width: '13%',
      align: 'right',
      cell: (row) => (
        <span className="font-money font-semibold">{formatNumber(row.reservedQty, 4, locale)}</span>
      ),
    },
    {
      header: 'Sales Order Ref',
      accessorKey: 'salesOrderRef',
      width: '18%',
      cell: (row) => (
        <span className="font-mono text-xs text-slate-600 dark:text-slate-300">
          {row.salesOrderRef || '—'}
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
          tone={RESERVATION_BADGE_TONE[row.status] ?? 'neutral'}
        />
      ),
    },
    {
      header: 'Actions',
      width: '15%',
      align: 'right',
      cell: (row) => (
        <div
          className="inline-flex items-center justify-end gap-1"
          onClick={(e) => e.stopPropagation()}
        >
          {canWrite && row.status === 'Reserved' ? (
            <>
              <Button
                variant="outline"
                size="xs"
                aria-label={`Issue reservation ${row.salesOrderRef || row.id}`}
                leftIcon={<CheckCircle2 className="h-3 w-3 text-emerald-600" />}
                onClick={() => setIssuingReservation(row)}
              >
                Issue
              </Button>
              <Button
                variant="ghost"
                size="xs"
                aria-label={`Release reservation ${row.salesOrderRef || row.id}`}
                leftIcon={<Undo2 className="h-3 w-3 text-amber-600" />}
                onClick={() => setReleasingReservation(row)}
              >
                Release
              </Button>
            </>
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
        data={filteredReservations}
        columns={columns}
        getRowId={(r) => r.id}
        isLoading={isLoading}
        error={error}
        onRetry={onRetry}
        onRowClick={setSelectedReservation}
        emptyTitle="No Stock Reservations"
        emptyDescription="Reserve available warehouse stock for upcoming sales or production orders."
        toolbar={{
          searchValue: search,
          onSearchChange: setSearch,
          searchPlaceholder: 'Search by item, status, or sales order ref...',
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

      <IssueReservationDialog
        issuingReservation={issuingReservation}
        onClose={() => setIssuingReservation(null)}
        formatItemLabel={formatItemLabel}
        formatWarehouseLabel={formatWarehouseLabel}
        onIssued={() => {
          setIssuingReservation(null);
          setSelectedReservation(null);
          onMutated();
        }}
      />

      <ReleaseReservationDialog
        releasingReservation={releasingReservation}
        onClose={() => setReleasingReservation(null)}
        formatItemLabel={formatItemLabel}
        onReleased={() => {
          setReleasingReservation(null);
          setSelectedReservation(null);
          onMutated();
        }}
      />

      <ReservationDetailDrawer
        selectedReservation={selectedReservation}
        onClose={() => setSelectedReservation(null)}
        canWrite={canWrite}
        locale={locale}
        formatItemLabel={formatItemLabel}
        formatWarehouseLabel={formatWarehouseLabel}
        onRelease={setReleasingReservation}
        onIssue={setIssuingReservation}
      />
    </>
  );
}
