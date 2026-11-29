import { useMemo, useState } from 'react';
import { toast } from 'sonner';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { Select } from '../../components/ui/Select';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { exportToCsv } from '../../lib/export';
import { formatCurrency, formatDate } from '../../lib/utils';
import type { PageMeta } from '../../types';
import type { BankAccountDto, BankStatementLineDto } from './types';

export interface StatementsTabProps {
  statementLines: BankStatementLineDto[];
  pageMeta: PageMeta;
  page: number;
  onPageChange: (page: number) => void;
  bankFilter: string;
  onBankFilterChange: (value: string) => void;
  reconciledFilter: string;
  onReconciledFilterChange: (value: string) => void;
  isLoading: boolean;
  error: unknown;
  onRetry: () => void;
  bankAccounts: BankAccountDto[];
  bankById: Map<string, BankAccountDto>;
  numberLocale: 'id-ID' | 'en-US';
}

export function StatementsTab({
  statementLines,
  pageMeta,
  page,
  onPageChange,
  bankFilter,
  onBankFilterChange,
  reconciledFilter,
  onReconciledFilterChange,
  isLoading,
  error,
  onRetry,
  bankAccounts,
  bankById,
  numberLocale,
}: StatementsTabProps) {
  const [statementSearch, setStatementSearch] = useState('');

  const filteredStatements = useMemo(() => {
    const q = statementSearch.trim().toLowerCase();
    if (!q) return statementLines;
    return statementLines.filter(
      (s) =>
        s.description.toLowerCase().includes(q) ||
        (s.externalRef ?? '').toLowerCase().includes(q) ||
        (bankById.get(s.bankAccountId)?.code.toLowerCase().includes(q) ?? false),
    );
  }, [statementLines, statementSearch, bankById]);

  const statementColumns: ColumnDef<BankStatementLineDto>[] = [
    {
      header: 'Statement Date',
      width: '130px',
      cell: (row) => (
        <span className="text-xs text-slate-700">
          {formatDate(row.statementDate, numberLocale)}
        </span>
      ),
    },
    {
      header: 'Bank Account',
      width: '170px',
      cell: (row) => {
        const bank = bankById.get(row.bankAccountId);
        return (
          <span className="font-mono text-xs font-medium text-slate-800">
            {bank ? bank.code : `${row.bankAccountId.slice(0, 12)}…`}
          </span>
        );
      },
    },
    {
      header: 'Description',
      accessorKey: 'description',
      width: '270px',
      cell: (row) => <span className="text-xs text-slate-800">{row.description}</span>,
    },
    {
      header: 'External Ref',
      width: '150px',
      cell: (row) => (
        <span className="font-mono text-xs text-slate-500">{row.externalRef || '—'}</span>
      ),
    },
    {
      header: 'Amount (+Cr / -Dr)',
      align: 'right',
      width: '175px',
      cell: (row) => {
        const currency = bankById.get(row.bankAccountId)?.currencyCode || 'IDR';
        const isNegative = row.amount.trim().startsWith('-');
        return (
          <span
            className={`font-mono text-xs font-semibold tabular-nums ${
              isNegative ? 'text-rose-700' : 'text-emerald-700'
            }`}
          >
            {formatCurrency(row.amount, currency, numberLocale)}
          </span>
        );
      },
    },
    {
      header: 'Reconciliation',
      width: '140px',
      cell: (row) => (
        <StatusBadge
          status={row.isReconciled ? 'RECONCILED' : 'PENDING'}
          label={row.isReconciled ? 'Reconciled' : 'Unreconciled'}
          tone={row.isReconciled ? 'success' : 'warning'}
        />
      ),
    },
  ];

  const handleExportStatements = () => {
    exportToCsv(
      filteredStatements,
      [
        { header: 'Statement Date', accessor: (r) => r.statementDate },
        {
          header: 'Bank Code',
          accessor: (r) => bankById.get(r.bankAccountId)?.code ?? r.bankAccountId,
        },
        { header: 'Description', accessor: (r) => r.description },
        { header: 'External Ref', accessor: (r) => r.externalRef ?? '' },
        { header: 'Amount', accessor: (r) => r.amount },
        { header: 'Reconciled', accessor: (r) => (r.isReconciled ? 'Yes' : 'No') },
        { header: 'Matched Payment ID', accessor: (r) => r.matchedPaymentId ?? '' },
      ],
      'bank-statement-lines.csv',
    );
    toast.success('Bank statement lines exported to CSV');
  };

  return (
    <VirtualizedTable
      data={filteredStatements}
      columns={statementColumns}
      isLoading={isLoading}
      error={error}
      onRetry={onRetry}
      emptyTitle="No bank statement lines imported"
      emptyDescription="Import single or batch statement lines to run automated reconciliation."
      onResetFilters={
        statementSearch || bankFilter !== 'ALL' || reconciledFilter !== 'ALL'
          ? () => {
              setStatementSearch('');
              onBankFilterChange('ALL');
              onReconciledFilterChange('ALL');
              onPageChange(1);
            }
          : undefined
      }
      pagination={{
        page: pageMeta.number || page,
        size: pageMeta.size || 25,
        totalElements: pageMeta.totalElements,
        totalPages: pageMeta.totalPages || 1,
        pageBase: 1,
        onPageChange,
      }}
      toolbar={{
        searchValue: statementSearch,
        onSearchChange: setStatementSearch,
        searchPlaceholder: 'Search narration, external ref...',
        onExportCsv: filteredStatements.length > 0 ? handleExportStatements : undefined,
        filters: (
          <div className="flex flex-wrap items-center gap-2">
            <Select
              aria-label="Filter statement bank account"
              className="w-44"
              value={bankFilter}
              onValueChange={(value) => {
                onBankFilterChange(value);
                onPageChange(1);
              }}
              options={[
                { value: 'ALL', label: 'All Bank Accounts' },
                ...bankAccounts.map((b) => ({
                  value: b.id,
                  label: `${b.code} (${b.currencyCode})`,
                })),
              ]}
            />
            <Select
              aria-label="Filter statement reconciled status"
              className="w-40"
              value={reconciledFilter}
              onValueChange={(value) => {
                onReconciledFilterChange(value);
                onPageChange(1);
              }}
              options={[
                { value: 'ALL', label: 'All Lines' },
                { value: 'false', label: 'Unreconciled' },
                { value: 'true', label: 'Reconciled' },
              ]}
            />
          </div>
        ),
      }}
    />
  );
}
