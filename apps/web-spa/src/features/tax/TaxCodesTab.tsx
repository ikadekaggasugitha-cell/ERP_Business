import { VirtualizedTable, type ColumnDef } from '@/components/data-table/VirtualizedTable';
import type { PageMeta } from '@/types';
import type { TaxAccountLookupDto, TaxCodeDto } from './types';

interface TaxCodesTabProps {
  data: TaxCodeDto[];
  accountById: Map<string, TaxAccountLookupDto>;
  isLoading: boolean;
  error: unknown;
  onRetry: () => void;
  page: number;
  pageMeta: PageMeta;
  onPageChange: (page: number) => void;
  searchValue: string;
  onSearchChange: (val: string) => void;
}

export function TaxCodesTab({
  data,
  accountById,
  isLoading,
  error,
  onRetry,
  page,
  pageMeta,
  onPageChange,
  searchValue,
  onSearchChange,
}: TaxCodesTabProps) {
  const columns: ColumnDef<TaxCodeDto>[] = [
    {
      header: 'Code',
      accessorKey: 'code',
      width: '160px',
      cell: (row) => (
        <span className="font-mono text-xs font-semibold text-slate-900">{row.code}</span>
      ),
    },
    {
      header: 'Tax Type',
      accessorKey: 'taxType',
      width: '180px',
      cell: (row) => (
        <span className="inline-flex items-center rounded-md bg-slate-100 px-2 py-0.5 text-xs font-medium text-slate-700">
          {row.taxType}
        </span>
      ),
    },
    {
      header: 'Rate (%)',
      align: 'right',
      width: '130px',
      cell: (row) => (
        <span className="font-mono text-xs font-semibold text-slate-900 tabular-nums">
          {row.rate}%
        </span>
      ),
    },
    {
      header: 'GL Tax Account',
      width: '260px',
      cell: (row) => {
        if (!row.glAccountId) {
          return <span className="text-xs text-slate-400">—</span>;
        }
        const acc = accountById.get(row.glAccountId);
        return acc ? (
          <span className="text-xs text-slate-700">
            <span className="font-mono font-semibold">{acc.code}</span> {acc.name}
          </span>
        ) : (
          <span className="font-mono text-xs text-slate-600">{row.glAccountId}</span>
        );
      },
    },
    {
      header: 'Version',
      align: 'right',
      width: '100px',
      cell: (row) => <span className="font-mono text-xs text-slate-500">v{row.rowVersion}</span>,
    },
  ];

  return (
    <VirtualizedTable
      data={data}
      columns={columns}
      isLoading={isLoading}
      error={error}
      onRetry={onRetry}
      emptyTitle="No tax codes configured"
      emptyDescription="Add PPN (11%) or PPh withholding tax codes to apply across invoices."
      onResetFilters={searchValue ? () => onSearchChange('') : undefined}
      pagination={{
        page: pageMeta.number || page,
        size: pageMeta.size || 50,
        totalElements: pageMeta.totalElements,
        totalPages: pageMeta.totalPages || 1,
        pageBase: 1,
        onPageChange,
      }}
      toolbar={{
        searchValue,
        onSearchChange,
        searchPlaceholder: 'Search tax code, type, rate...',
      }}
    />
  );
}
