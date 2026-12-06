import { VirtualizedTable, type ColumnDef } from '@/components/data-table/VirtualizedTable';
import { Select } from '@/components/ui/Select';
import { StatusBadge } from '@/components/ui/StatusBadge';
import { formatCurrency, type SupportedLocale } from '@/lib/decimal';
import { formatShortRef, shortenEmbeddedUuids } from '@/lib/format';
import type { PageMeta } from '@/types';
import { efakturTone } from './helpers';
import type { TaxCodeDto, TaxInvoiceDto } from './types';

interface TaxInvoicesTabProps {
  data: TaxInvoiceDto[];
  taxCodeById: Map<string, TaxCodeDto>;
  isLoading: boolean;
  error: unknown;
  onRetry: () => void;
  numberLocale: SupportedLocale;
  page: number;
  pageMeta: PageMeta;
  onPageChange: (page: number) => void;
  searchValue: string;
  onSearchChange: (val: string) => void;
  statusFilter: string;
  onStatusFilterChange: (val: string) => void;
  onResetFilters: () => void;
  onSelectInvoice: (invoice: TaxInvoiceDto) => void;
  onExportCsv: () => void;
}

export function TaxInvoicesTab({
  data,
  taxCodeById,
  isLoading,
  error,
  onRetry,
  numberLocale,
  page,
  pageMeta,
  onPageChange,
  searchValue,
  onSearchChange,
  statusFilter,
  onStatusFilterChange,
  onResetFilters,
  onSelectInvoice,
  onExportCsv,
}: TaxInvoicesTabProps) {
  const columns: ColumnDef<TaxInvoiceDto>[] = [
    {
      header: 'Source Document',
      accessorKey: 'sourceDocumentRef',
      width: '185px',
      cell: (row) => (
        <span title={row.sourceDocumentRef} className="font-mono text-xs font-semibold text-ink">
          {shortenEmbeddedUuids(row.sourceDocumentRef)}
        </span>
      ),
    },
    {
      header: 'e-Faktur No (NSFP)',
      width: '185px',
      cell: (row) =>
        row.efakturNo ? (
          <span title={row.efakturNo} className="font-mono text-xs text-ink-2">
            {shortenEmbeddedUuids(row.efakturNo)}
          </span>
        ) : (
          <span className="text-xs italic text-ink-muted">Unassigned</span>
        ),
    },
    {
      header: 'Tax Code',
      width: '165px',
      cell: (row) => {
        const code = taxCodeById.get(row.taxCodeId);
        return code ? (
          <div>
            <p className="text-xs font-semibold text-ink">{code.code}</p>
            <p className="text-[11px] text-ink-muted">
              {code.taxType} · {code.rate}%
            </p>
          </div>
        ) : (
          <span title={row.taxCodeId} className="font-mono text-xs text-ink-muted">
            {formatShortRef(row.taxCodeId)}
          </span>
        );
      },
    },
    {
      header: 'DPP / Base',
      align: 'right',
      width: '160px',
      cell: (row) => (
        <span className="font-mono text-xs text-ink-2 tabular-nums">
          {formatCurrency(row.baseAmount, 'IDR', numberLocale)}
        </span>
      ),
    },
    {
      header: 'Tax Amount',
      align: 'right',
      width: '155px',
      cell: (row) => (
        <span className="font-mono text-xs font-semibold text-ink tabular-nums">
          {formatCurrency(row.taxAmount, 'IDR', numberLocale)}
        </span>
      ),
    },
    {
      header: 'DJP Status',
      width: '130px',
      cell: (row) => (
        <StatusBadge
          status={row.efakturStatus}
          label={row.efakturStatus}
          tone={efakturTone(row.efakturStatus)}
        />
      ),
    },
  ];

  return (
    <VirtualizedTable
      data={data}
      columns={columns}
      isLoading={isLoading}
      error={error}
      onRetry={onRetry}
      emptyTitle="No tax invoices recorded"
      emptyDescription="Create an e-Faktur entry linked to an AP or AR document to compute DPP & tax."
      onResetFilters={searchValue || statusFilter !== 'ALL' ? onResetFilters : undefined}
      onRowClick={onSelectInvoice}
      pagination={{
        page: pageMeta.number || page,
        size: pageMeta.size || 25,
        totalElements: pageMeta.totalElements,
        totalPages: pageMeta.totalPages || 1,
        pageBase: 1,
        onPageChange,
      }}
      toolbar={{
        searchValue,
        onSearchChange,
        searchPlaceholder: 'Search source ref, e-Faktur NSFP, tax code...',
        onExportCsv: data.length > 0 ? onExportCsv : undefined,
        filters: (
          <Select
            aria-label="Filter e-Faktur status"
            className="w-40"
            value={statusFilter}
            onValueChange={onStatusFilterChange}
            options={[
              { value: 'ALL', label: 'All Statuses' },
              { value: 'Draft', label: 'Draft' },
              { value: 'Reported', label: 'Reported' },
            ]}
          />
        ),
      }}
    />
  );
}
