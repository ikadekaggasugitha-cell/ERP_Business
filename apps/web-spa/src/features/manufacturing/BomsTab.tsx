import { useMemo, useState } from 'react';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { exportToCsv } from '../../lib/export';
import type { PageMeta } from '../../types';
import { BomDetailDrawer } from './ManufacturingDrawers';
import type { BomRecord } from './types';

export interface BomsTabProps {
  activeOrgId: string;
  boms: BomRecord[];
  pageMeta?: PageMeta;
  page: number;
  onPageChange: (page: number) => void;
  isLoading: boolean;
  error: unknown;
  onRetry: () => void;
  locale: 'id' | 'en';
  formatItem: (id: string) => string;
}

export function BomsTab({
  activeOrgId,
  boms,
  pageMeta,
  page,
  onPageChange,
  isLoading,
  error,
  onRetry,
  locale,
  formatItem,
}: BomsTabProps) {
  const [search, setSearch] = useState('');
  const [selectedBomId, setSelectedBomId] = useState<string | null>(null);

  const filteredBoms = useMemo(() => {
    const q = search.trim().toLowerCase();
    if (!q) return boms;
    return boms.filter(
      (b) => b.code.toLowerCase().includes(q) || formatItem(b.productItemId).toLowerCase().includes(q)
    );
  }, [boms, search, formatItem]);

  const columns: ColumnDef<BomRecord>[] = [
    {
      header: 'BOM Code',
      accessorKey: 'code',
      width: '20%',
      cell: (row) => (
        <span className="font-mono font-semibold text-brand-700 dark:text-brand-400">
          {row.code}
        </span>
      ),
    },
    {
      header: 'Product Item',
      accessorKey: 'productItemId',
      width: '40%',
      cell: (row) => <span className="font-medium">{formatItem(row.productItemId)}</span>,
    },
    {
      header: 'Version',
      accessorKey: 'version',
      width: '13%',
      align: 'center',
      cell: (row) => <span className="font-mono text-xs font-semibold">v{row.version}</span>,
    },
    {
      header: 'Status',
      accessorKey: 'isActive',
      width: '14%',
      cell: (row) => (
        <StatusBadge
          status={row.isActive ? 'ACTIVE' : 'INACTIVE'}
          label={row.isActive ? 'Active' : 'Inactive'}
          tone={row.isActive ? 'success' : 'neutral'}
        />
      ),
    },
    {
      header: 'Row Ver',
      accessorKey: 'rowVersion',
      width: '13%',
      align: 'center',
      cell: (row) => <span className="font-mono text-xs text-slate-500">v{row.rowVersion}</span>,
    },
  ];

  return (
    <>
      <VirtualizedTable
        data={filteredBoms}
        columns={columns}
        getRowId={(r) => r.id}
        isLoading={isLoading}
        error={error}
        onRetry={onRetry}
        onRowClick={(row) => setSelectedBomId(row.id)}
        emptyTitle="No Bills of Materials"
        emptyDescription="Define product recipes with component quantities and units of measure."
        toolbar={{
          searchValue: search,
          onSearchChange: setSearch,
          searchPlaceholder: 'Search BOM code or product...',
          onExportCsv: () =>
            exportToCsv(
              filteredBoms,
              [
                { header: 'BOM Code', accessor: (r) => r.code },
                { header: 'Product', accessor: (r) => formatItem(r.productItemId) },
                { header: 'Version', accessor: (r) => r.version },
                { header: 'Active', accessor: (r) => (r.isActive ? 'Yes' : 'No') },
              ],
              'manufacturing-boms.csv'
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

      <BomDetailDrawer
        activeOrgId={activeOrgId}
        selectedBomId={selectedBomId}
        onClose={() => setSelectedBomId(null)}
        locale={locale}
        formatItem={formatItem}
      />
    </>
  );
}
