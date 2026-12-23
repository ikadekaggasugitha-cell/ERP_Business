import { Building2, Edit3, Globe, Trash2 } from 'lucide-react';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { Button } from '../../components/ui/Button';
import { Select } from '../../components/ui/Select';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { formatCurrency } from '@/lib/decimal';
import { exportToCsv } from '../../lib/export';
import type { PageMeta } from '../../types';
import { PARTY_TYPE_BADGE } from './masterdata-helpers';
import type { PartyRecord } from './types';

export interface PartiesTabProps {
  parties: PartyRecord[];
  pageMeta?: PageMeta;
  page: number;
  onPageChange: (page: number) => void;
  typeFilter: string;
  onTypeFilterChange: (value: string) => void;
  search: string;
  onSearchChange: (value: string) => void;
  isLoading: boolean;
  error: unknown;
  onRetry: () => void;
  canWrite: boolean;
  onSelectParty: (id: string) => void;
  onEditParty: (party: PartyRecord) => void;
  onDeleteParty: (party: PartyRecord) => void;
}

export function PartiesTab({
  parties,
  pageMeta,
  page,
  onPageChange,
  typeFilter,
  onTypeFilterChange,
  search,
  onSearchChange,
  isLoading,
  error,
  onRetry,
  canWrite,
  onSelectParty,
  onEditParty,
  onDeleteParty,
}: PartiesTabProps) {
  const partyColumns: ColumnDef<PartyRecord>[] = [
    {
      header: 'Code',
      accessorKey: 'code',
      width: '15%',
      cell: (row) => (
        <span className="font-mono font-semibold text-brand-700 dark:text-brand-400">
          {row.code}
        </span>
      ),
    },
    {
      header: 'Partner Name',
      accessorKey: 'name',
      width: '28%',
      cell: (row) => (
        <span className="font-medium text-ink">{row.name}</span>
      ),
    },
    {
      header: 'Type',
      accessorKey: 'partyType',
      width: '14%',
      cell: (row) => {
        const cfg = PARTY_TYPE_BADGE[row.partyType] ?? {
          label: row.partyType,
          tone: 'neutral' as const,
        };
        return (
          <StatusBadge status={row.partyType.toUpperCase()} label={cfg.label} tone={cfg.tone} />
        );
      },
    },
    {
      header: 'Tax ID (NPWP)',
      accessorKey: 'taxId',
      width: '15%',
      cell: (row) => (
        <span className="font-mono text-xs text-ink-2">
          {row.taxId || '—'}
        </span>
      ),
    },
    {
      header: 'Credit & Terms',
      accessorKey: 'creditLimit',
      width: '18%',
      align: 'right',
      cell: (row) => (
        <div className="flex flex-col items-end gap-0.5">
          <span className="font-money text-xs text-ink tabular-nums">
            {formatCurrency(row.creditLimit ?? '0', row.currencyCode ?? 'IDR', 'id')}
          </span>
          <span className="text-xs text-ink-muted">
            Net {row.paymentTermsDays ?? 30}d
            {row.isCreditBlocked ? ' · HOLD' : ''}
          </span>
        </div>
      ),
    },
    {
      header: 'Scope',
      accessorKey: 'isShared',
      width: '10%',
      cell: (row) => (
        <span className="inline-flex items-center gap-1 text-xs text-ink-2">
          {row.isShared ? (
            <>
              <Globe className="h-3.5 w-3.5 text-brand-600" /> Shared
            </>
          ) : (
            <>
              <Building2 className="h-3.5 w-3.5 text-ink-muted" /> Org
            </>
          )}
        </span>
      ),
    },
    {
      header: 'Actions',
      width: '13%',
      align: 'right',
      cell: (row) => (
        <div
          className="inline-flex items-center justify-end gap-1"
          onClick={(e) => e.stopPropagation()}
        >
          {canWrite ? (
            <>
              <Button
                variant="ghost"
                size="xs"
                aria-label={`Edit party ${row.code}`}
                onClick={() => onEditParty(row)}
              >
                <Edit3 className="h-3.5 w-3.5" />
              </Button>
              <Button
                variant="ghost"
                size="xs"
                aria-label={`Delete party ${row.code}`}
                className="text-rose-600 hover:bg-rose-50 hover:text-rose-700"
                onClick={() => onDeleteParty(row)}
              >
                <Trash2 className="h-3.5 w-3.5" />
              </Button>
            </>
          ) : (
            <span className="text-xs text-ink-muted">Read only</span>
          )}
        </div>
      ),
    },
  ];

  return (
    <VirtualizedTable
      data={parties}
      columns={partyColumns}
      tableKey="masterdata.parties"
      filterValues={{ search, typeFilter }}
      onApplyFilters={(filters) => {
        onSearchChange(typeof filters.search === 'string' ? filters.search : '');
        onTypeFilterChange(typeof filters.typeFilter === 'string' ? filters.typeFilter : 'ALL');
        onPageChange(1);
      }}
      getRowId={(r) => r.id}
      isLoading={isLoading}
      error={error}
      onRetry={onRetry}
      onRowClick={(row) => onSelectParty(row.id)}
      emptyTitle="No Business Partners Found"
      emptyDescription="Create a customer or vendor record to enable procurement and sales flows."
      onResetFilters={
        search || typeFilter !== 'ALL'
          ? () => {
              onSearchChange('');
              onTypeFilterChange('ALL');
              onPageChange(1);
            }
          : undefined
      }
      toolbar={{
        searchValue: search,
        onSearchChange,
        searchPlaceholder: 'Search by code, name, or Tax ID...',
        filters: (
          <div className="w-40">
            <Select
              aria-label="Filter party type"
              value={typeFilter}
              onValueChange={(v) => {
                onTypeFilterChange(v);
                onPageChange(1);
              }}
              options={[
                { value: 'ALL', label: 'All Types' },
                { value: 'vendor', label: 'Vendor' },
                { value: 'customer', label: 'Customer' },
                { value: 'both', label: 'Both' },
              ]}
            />
          </div>
        ),
        onExportCsv: () =>
          exportToCsv(
            parties,
            [
              { header: 'Code', accessor: (r) => r.code },
              { header: 'Name', accessor: (r) => r.name },
              { header: 'Party Type', accessor: (r) => r.partyType },
              { header: 'Tax ID', accessor: (r) => r.taxId ?? '' },
              { header: 'Shared', accessor: (r) => (r.isShared ? 'Yes' : 'No') },
            ],
            'masterdata-parties.csv'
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
  );
}
