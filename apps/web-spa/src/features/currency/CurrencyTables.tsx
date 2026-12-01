import { toast } from 'sonner';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { Select } from '../../components/ui/Select';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { exportToCsv } from '../../lib/export';
import { formatDate, formatRate } from '../../lib/utils';
import type { CurrencyDto, ExchangeRateDto, ExchangeRateTypeDto } from './types';

const CORE_ISO_CODES = new Set(['IDR', 'USD', 'EUR', 'SGD', 'JPY', 'GBP', 'AUD', 'CNY', 'MYR']);

interface PageMetaLite {
  number: number;
  size: number;
  totalElements: number;
  totalPages: number;
}

interface CurrenciesTabProps {
  currencies: CurrencyDto[];
  isLoading: boolean;
  error: unknown;
  onRetry: () => void;
  search: string;
  onSearchChange: (v: string) => void;
  activeFilter: string;
  onActiveFilterChange: (v: string) => void;
  page: number;
  pageMeta: PageMetaLite;
  onPageChange: (p: number) => void;
  onSelect: (c: CurrencyDto) => void;
}

export function CurrenciesTab({
  currencies,
  isLoading,
  error,
  onRetry,
  search,
  onSearchChange,
  activeFilter,
  onActiveFilterChange,
  page,
  pageMeta,
  onPageChange,
  onSelect,
}: CurrenciesTabProps) {
  const columns: ColumnDef<CurrencyDto>[] = [
    {
      header: 'Code',
      accessorKey: 'code',
      width: '140px',
      cell: (row) => (
        <div className="flex items-center gap-2">
          <span className="font-mono text-xs font-bold text-slate-900">{row.code}</span>
          {CORE_ISO_CODES.has(row.code) && (
            <span className="rounded bg-slate-100 px-1.5 py-0.5 text-[10px] font-semibold text-slate-600">
              ISO
            </span>
          )}
        </div>
      ),
    },
    {
      header: 'Numeric',
      width: '100px',
      cell: (row) => (
        <span className="font-mono text-xs text-slate-600">{row.numericCode || '—'}</span>
      ),
    },
    {
      header: 'Currency Name',
      accessorKey: 'name',
      width: '260px',
      cell: (row) => <span className="text-sm font-medium text-slate-900">{row.name}</span>,
    },
    {
      header: 'Precision',
      align: 'right',
      width: '110px',
      cell: (row) => (
        <span className="font-mono text-xs text-slate-700">{row.precision} decimals</span>
      ),
    },
    {
      header: 'Status',
      width: '120px',
      cell: (row) => (
        <StatusBadge
          status={row.isActive ? 'ACTIVE' : 'INACTIVE'}
          label={row.isActive ? 'Active' : 'Inactive'}
          tone={row.isActive ? 'success' : 'neutral'}
        />
      ),
    },
  ];

  return (
    <>
      <div className="mb-3 rounded-xl border border-slate-200 bg-slate-50 px-4 py-2.5 text-xs text-slate-600">
        Global ISO-4217 currencies are transparently shared alongside your organization&apos;s
        custom currencies via system-scope resolution.
      </div>

      <VirtualizedTable
        data={currencies}
        columns={columns}
        isLoading={isLoading}
        error={error}
        onRetry={onRetry}
        emptyTitle="No currencies available"
        emptyDescription="Add an ISO-4217 currency to enable multi-currency transactions and FX rates."
        onResetFilters={
          search || activeFilter !== 'ALL'
            ? () => {
                onSearchChange('');
                onActiveFilterChange('ALL');
                onPageChange(1);
              }
            : undefined
        }
        onRowClick={onSelect}
        pagination={{
          page: pageMeta.number || page,
          size: pageMeta.size || 50,
          totalElements: pageMeta.totalElements,
          totalPages: pageMeta.totalPages || 1,
          pageBase: 1,
          onPageChange,
        }}
        toolbar={{
          searchValue: search,
          onSearchChange,
          searchPlaceholder: 'Search currency code, numeric code, name...',
          filters: (
            <Select
              aria-label="Filter active currencies"
              className="w-40"
              value={activeFilter}
              onValueChange={(value) => {
                onActiveFilterChange(value);
                onPageChange(1);
              }}
              options={[
                { value: 'ALL', label: 'All Currencies' },
                { value: 'true', label: 'Active Only' },
                { value: 'false', label: 'Inactive Only' },
              ]}
            />
          ),
        }}
      />
    </>
  );
}

interface ExchangeRatesTabProps {
  rates: ExchangeRateDto[];
  rateTypes: ExchangeRateTypeDto[];
  numberLocale: 'id-ID' | 'en-US';
  isLoading: boolean;
  error: unknown;
  onRetry: () => void;
  search: string;
  onSearchChange: (v: string) => void;
  typeFilter: string;
  onTypeFilterChange: (v: string) => void;
  page: number;
  pageMeta: PageMetaLite;
  onPageChange: (p: number) => void;
  onSelect: (r: ExchangeRateDto) => void;
}

export function ExchangeRatesTab({
  rates,
  rateTypes,
  numberLocale,
  isLoading,
  error,
  onRetry,
  search,
  onSearchChange,
  typeFilter,
  onTypeFilterChange,
  page,
  pageMeta,
  onPageChange,
  onSelect,
}: ExchangeRatesTabProps) {
  const columns: ColumnDef<ExchangeRateDto>[] = [
    {
      header: 'Currency Pair',
      width: '170px',
      cell: (row) => (
        <span className="font-mono text-xs font-bold text-slate-900">
          {row.fromCurrency} → {row.toCurrency}
        </span>
      ),
    },
    {
      header: 'Rate Type',
      width: '150px',
      cell: (row) => (
        <div>
          <span className="inline-flex items-center rounded bg-brand-50 px-2 py-0.5 font-mono text-xs font-semibold text-brand-700">
            {row.rateTypeCode}
          </span>
        </div>
      ),
    },
    {
      header: 'Rate',
      align: 'right',
      width: '180px',
      cell: (row) => (
        <span className="font-mono text-xs font-semibold text-slate-900 tabular-nums">
          {formatRate(row.rate, numberLocale)}
        </span>
      ),
    },
    {
      header: 'Valid From',
      width: '130px',
      cell: (row) => (
        <span className="text-xs text-slate-700">{formatDate(row.validFrom, numberLocale)}</span>
      ),
    },
    {
      header: 'Valid To',
      width: '130px',
      cell: (row) => (
        <span className="text-xs text-slate-500">
          {row.validTo ? formatDate(row.validTo, numberLocale) : 'Open-ended'}
        </span>
      ),
    },
    {
      header: 'Version',
      align: 'right',
      width: '90px',
      cell: (row) => <span className="font-mono text-xs text-slate-500">v{row.rowVersion}</span>,
    },
  ];

  const handleExportRates = () => {
    exportToCsv(
      rates,
      [
        { header: 'From', accessor: (r) => r.fromCurrency },
        { header: 'To', accessor: (r) => r.toCurrency },
        { header: 'Rate Type', accessor: (r) => r.rateTypeCode },
        { header: 'Rate', accessor: (r) => r.rate },
        { header: 'Valid From', accessor: (r) => r.validFrom },
        { header: 'Valid To', accessor: (r) => r.validTo ?? '' },
      ],
      'exchange-rates.csv',
    );
    toast.success('Exchange rates exported to CSV');
  };

  return (
    <>
      <div className="mb-4 flex flex-wrap items-center gap-2 rounded-xl border border-slate-200 bg-white p-3">
        <span className="text-xs font-semibold text-slate-600">Rate Types:</span>
        {rateTypes.length > 0 ? (
          rateTypes.map((rt) => (
            <span
              key={rt.id}
              className="inline-flex items-center gap-1.5 rounded-full bg-slate-100 px-2.5 py-0.5 text-xs font-medium text-slate-800"
            >
              <span className="font-mono font-bold">{rt.code}</span>
              <span className="text-slate-500">{rt.name}</span>
            </span>
          ))
        ) : (
          <span className="text-xs text-slate-400">No rate types loaded</span>
        )}
      </div>

      <VirtualizedTable
        data={rates}
        columns={columns}
        isLoading={isLoading}
        error={error}
        onRetry={onRetry}
        emptyTitle="No exchange rates published"
        emptyDescription="Publish SPOT, CLOSING, or AVERAGE exchange rates to enable FX triangulation."
        onResetFilters={
          search || typeFilter !== 'ALL'
            ? () => {
                onSearchChange('');
                onTypeFilterChange('ALL');
                onPageChange(1);
              }
            : undefined
        }
        onRowClick={onSelect}
        pagination={{
          page: pageMeta.number || page,
          size: pageMeta.size || 25,
          totalElements: pageMeta.totalElements,
          totalPages: pageMeta.totalPages || 1,
          pageBase: 1,
          onPageChange,
        }}
        toolbar={{
          searchValue: search,
          onSearchChange,
          searchPlaceholder: 'Search currency pair, rate type...',
          onExportCsv: rates.length > 0 ? handleExportRates : undefined,
          filters: (
            <Select
              aria-label="Filter rate type"
              className="w-44"
              value={typeFilter}
              onValueChange={(value) => {
                onTypeFilterChange(value);
                onPageChange(1);
              }}
              options={[
                { value: 'ALL', label: 'All Rate Types' },
                ...(rateTypes.length > 0
                  ? rateTypes.map((rt) => ({ value: rt.code, label: rt.code }))
                  : [
                      { value: 'SPOT', label: 'SPOT' },
                      { value: 'CLOSING', label: 'CLOSING' },
                      { value: 'AVERAGE', label: 'AVERAGE' },
                    ]),
              ]}
            />
          ),
        }}
      />
    </>
  );
}
