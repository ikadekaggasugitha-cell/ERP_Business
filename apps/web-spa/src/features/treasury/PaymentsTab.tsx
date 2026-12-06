import { useMemo, useState } from 'react';
import { ArrowDownLeft, ArrowUpRight } from 'lucide-react';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { Select } from '../../components/ui/Select';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { formatCurrency, formatDate } from '../../lib/utils';
import type { PageMeta } from '../../types';
import { paymentStatusTone } from './treasury-helpers';
import type { BankAccountDto, PaymentDto, TreasuryPartyLookupDto } from './types';

export interface PaymentsTabProps {
  payments: PaymentDto[];
  pageMeta: PageMeta;
  page: number;
  onPageChange: (page: number) => void;
  statusFilter: string;
  onStatusFilterChange: (value: string) => void;
  isLoading: boolean;
  error: unknown;
  onRetry: () => void;
  bankById: Map<string, BankAccountDto>;
  partyById: Map<string, TreasuryPartyLookupDto>;
  numberLocale: 'id-ID' | 'en-US';
  onSelectPayment: (paymentId: string) => void;
}

export function PaymentsTab({
  payments,
  pageMeta,
  page,
  onPageChange,
  statusFilter,
  onStatusFilterChange,
  isLoading,
  error,
  onRetry,
  bankById,
  partyById,
  numberLocale,
  onSelectPayment,
}: PaymentsTabProps) {
  const [paymentSearch, setPaymentSearch] = useState('');

  const filteredPayments = useMemo(() => {
    const q = paymentSearch.trim().toLowerCase();
    if (!q) return payments;
    return payments.filter((p) => {
      const bank = bankById.get(p.bankAccountId);
      const party = p.partyId ? partyById.get(p.partyId) : undefined;
      return (
        p.paymentNo.toLowerCase().includes(q) ||
        p.paymentType.toLowerCase().includes(q) ||
        (p.externalRef ?? '').toLowerCase().includes(q) ||
        (bank?.code.toLowerCase().includes(q) ?? false) ||
        (party?.name.toLowerCase().includes(q) ?? false)
      );
    });
  }, [payments, paymentSearch, bankById, partyById]);

  const paymentColumns: ColumnDef<PaymentDto>[] = [
    {
      header: 'Payment No',
      accessorKey: 'paymentNo',
      width: '165px',
      cell: (row) => (
        <span className="font-mono text-xs font-semibold text-ink">{row.paymentNo}</span>
      ),
    },
    {
      header: 'Direction',
      width: '130px',
      cell: (row) => {
        const incoming = row.paymentType === 'Incoming';
        return (
          <span
            className={`inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium ${
              incoming ? 'bg-ok-soft text-ok ring-1 ring-ok-border' : 'bg-warn-soft text-warn ring-1 ring-warn-border'
            }`}
          >
            {incoming ? (
              <ArrowDownLeft className="h-3 w-3" />
            ) : (
              <ArrowUpRight className="h-3 w-3" />
            )}
            {row.paymentType}
          </span>
        );
      },
    },
    {
      header: 'Bank Account',
      width: '185px',
      cell: (row) => {
        const bank = bankById.get(row.bankAccountId);
        return bank ? (
          <div>
            <p className="text-xs font-semibold text-ink">{bank.code}</p>
            <p className="text-[11px] text-ink-muted">{bank.bankName}</p>
          </div>
        ) : (
          <span className="font-mono text-xs text-ink-muted">
            {row.bankAccountId.slice(0, 12)}…
          </span>
        );
      },
    },
    {
      header: 'Counterparty',
      width: '190px',
      cell: (row) => {
        if (!row.partyId) return <span className="text-xs text-ink-muted">-</span>;
        const party = partyById.get(row.partyId);
        return party ? (
          <span className="text-xs font-medium text-ink-2">{party.name}</span>
        ) : (
          <span className="font-mono text-xs text-ink-muted">{row.partyId.slice(0, 12)}…</span>
        );
      },
    },
    {
      header: 'Date',
      width: '120px',
      cell: (row) => (
        <span className="text-xs text-ink-muted">{formatDate(row.paymentDate, numberLocale)}</span>
      ),
    },
    {
      header: 'Amount',
      align: 'right',
      width: '160px',
      cell: (row) => {
        const currency = bankById.get(row.bankAccountId)?.currencyCode || 'IDR';
        return (
          <span className="font-mono text-xs font-semibold text-ink tabular-nums">
            {formatCurrency(row.amount, currency, numberLocale)}
          </span>
        );
      },
    },
    {
      header: 'Status',
      width: '125px',
      cell: (row) => (
        <StatusBadge
          status={row.status}
          label={row.status}
          tone={paymentStatusTone(row.status)}
        />
      ),
    },
  ];

  return (
    <VirtualizedTable
      data={filteredPayments}
      columns={paymentColumns}
      isLoading={isLoading}
      error={error}
      onRetry={onRetry}
      emptyTitle="No payments recorded"
      emptyDescription="Create an incoming receipt or outgoing vendor disbursement."
      onResetFilters={
        paymentSearch || statusFilter !== 'ALL'
          ? () => {
              setPaymentSearch('');
              onStatusFilterChange('ALL');
              onPageChange(1);
            }
          : undefined
      }
      onRowClick={(row) => onSelectPayment(row.id)}
      pagination={{
        page: pageMeta.number || page,
        size: pageMeta.size || 25,
        totalElements: pageMeta.totalElements,
        totalPages: pageMeta.totalPages || 1,
        pageBase: 1,
        onPageChange,
      }}
      toolbar={{
        searchValue: paymentSearch,
        onSearchChange: setPaymentSearch,
        searchPlaceholder: 'Search payment number, bank, counterparty...',
        filters: (
          <Select
            aria-label="Filter payment status"
            className="w-40"
            value={statusFilter}
            onValueChange={(value) => {
              onStatusFilterChange(value);
              onPageChange(1);
            }}
            options={[
              { value: 'ALL', label: 'All Statuses' },
              { value: 'Draft', label: 'Draft' },
              { value: 'Settled', label: 'Settled' },
              { value: 'Reconciled', label: 'Reconciled' },
            ]}
          />
        ),
      }}
    />
  );
}
