import { useMemo, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { BadgeCheck, Clock, FileSpreadsheet, Plus, Wallet } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { VirtualizedTable, type ColumnDef } from '@/components/data-table/VirtualizedTable';
import { Button } from '@/components/ui/Button';
import { KpiCard } from '@/components/ui/KpiCard';
import { Select } from '@/components/ui/Select';
import { StatusBadge } from '@/components/ui/StatusBadge';
import { Decimal, formatCurrency, formatDate } from '@/lib/decimal';
import { exportToCsv } from '@/lib/export';
import { indexById } from '@/lib/feature-utils';
import { useAuthStore } from '@/store/auth-store';
import { useUiStore } from '@/store/ui-store';
import {
  arQueryKeys,
  fetchArAccountsLookup,
  fetchArCurrenciesLookup,
  fetchArPartiesLookup,
  fetchCustomerInvoices,
} from './api';
import { ArInvoiceDetailDrawer } from './ArInvoiceDetailDrawer';
import { ArInvoiceFormDialog } from './ArInvoiceFormDialog';
import { arStatusTone } from './helpers';
import type { CustomerInvoiceDto } from './types';

export function ArWorkspace() {
  const { t } = useTranslation();
  const locale = useUiStore((s) => s.locale);
  const numberLocale = locale === 'id' ? 'id-ID' : 'en-US';
  const canWrite = useAuthStore((s) => s.hasPermission)('ar:write');
  const canApprove = useAuthStore((s) => s.hasPermission)(['ar:approve', 'ar.approve']);

  const [page, setPage] = useState(1);
  const [statusFilter, setStatusFilter] = useState('ALL');
  const [searchTerm, setSearchTerm] = useState('');
  const [formOpen, setFormOpen] = useState(false);
  const [selectedId, setSelectedId] = useState<string | null>(null);

  const listQuery = useQuery({
    queryKey: arQueryKeys.list({ page, size: 25, status: statusFilter }),
    queryFn: () => fetchCustomerInvoices({ page, size: 25, status: statusFilter }),
  });

  const partiesQuery = useQuery({
    queryKey: arQueryKeys.customers,
    queryFn: fetchArPartiesLookup,
    retry: false,
  });

  const accountsQuery = useQuery({
    queryKey: arQueryKeys.accounts,
    queryFn: fetchArAccountsLookup,
    retry: false,
  });

  const currenciesQuery = useQuery({
    queryKey: arQueryKeys.currencies,
    queryFn: fetchArCurrenciesLookup,
    retry: false,
  });

  const parties = useMemo(() => partiesQuery.data ?? [], [partiesQuery.data]);
  const accounts = useMemo(() => accountsQuery.data ?? [], [accountsQuery.data]);
  const currencies = useMemo(() => currenciesQuery.data ?? [], [currenciesQuery.data]);

  const partyById = useMemo(() => indexById(parties), [parties]);
  const accountById = useMemo(() => indexById(accounts), [accounts]);

  const items = useMemo(() => listQuery.data?.items ?? [], [listQuery.data]);
  const pageMeta = listQuery.data?.page ?? {
    number: page,
    size: 25,
    totalElements: items.length,
    totalPages: 1,
  };

  const filteredItems = useMemo(() => {
    const query = searchTerm.trim().toLowerCase();
    if (!query) return items;
    return items.filter((inv) => {
      const customer = partyById.get(inv.customerId);
      return (
        inv.invoiceNo.toLowerCase().includes(query) ||
        inv.customerId.toLowerCase().includes(query) ||
        (customer?.name.toLowerCase().includes(query) ?? false) ||
        (customer?.code.toLowerCase().includes(query) ?? false) ||
        inv.currencyCode.toLowerCase().includes(query)
      );
    });
  }, [items, searchTerm, partyById]);

  const kpis = useMemo(() => {
    const primaryCurrency = items[0]?.currencyCode || 'IDR';
    const totalSum = Decimal.sum(
      items.map((item) => item.totalAmount || '0'),
      2,
    );
    const outstandingSum = Decimal.sum(
      items.map((item) => item.outstandingAmount || '0'),
      2,
    );
    const issuedCount = items.filter((i) => i.status.toUpperCase() === 'ISSUED').length;
    const paidCount = items.filter((i) => i.status.toUpperCase() === 'PAID').length;
    return {
      primaryCurrency,
      totalFormatted: formatCurrency(totalSum.toRawString(), primaryCurrency, numberLocale),
      outstandingFormatted: formatCurrency(
        outstandingSum.toRawString(),
        primaryCurrency,
        numberLocale,
      ),
      issuedCount,
      paidCount,
    };
  }, [items, numberLocale]);

  const fallbackInvoice = useMemo(
    () => items.find((item) => item.id === selectedId) ?? null,
    [items, selectedId],
  );

  const columns: ColumnDef<CustomerInvoiceDto>[] = [
    {
      header: 'Invoice No',
      accessorKey: 'invoiceNo',
      width: '160px',
      cell: (row) => (
        <span className="font-mono text-xs font-semibold text-slate-900">{row.invoiceNo}</span>
      ),
    },
    {
      header: 'Customer',
      width: '230px',
      cell: (row) => {
        const party = partyById.get(row.customerId);
        return party ? (
          <div className="min-w-0">
            <p className="truncate text-sm font-medium text-slate-900">{party.name}</p>
            <p className="truncate font-mono text-[11px] text-slate-500">{party.code}</p>
          </div>
        ) : (
          <span className="font-mono text-xs text-slate-600">{row.customerId.slice(0, 13)}…</span>
        );
      },
    },
    {
      header: 'Invoice Date',
      width: '125px',
      cell: (row) => (
        <span className="text-xs text-slate-600">{formatDate(row.invoiceDate, numberLocale)}</span>
      ),
    },
    {
      header: 'Due Date',
      width: '125px',
      cell: (row) => (
        <span className="text-xs text-slate-600">{formatDate(row.dueDate, numberLocale)}</span>
      ),
    },
    {
      header: 'Total',
      align: 'right',
      width: '160px',
      cell: (row) => (
        <span className="font-mono text-xs font-semibold text-slate-900 tabular-nums">
          {formatCurrency(row.totalAmount, row.currencyCode, numberLocale)}
        </span>
      ),
    },
    {
      header: 'Outstanding',
      align: 'right',
      width: '160px',
      cell: (row) => (
        <span className="font-mono text-xs text-slate-700 tabular-nums">
          {formatCurrency(row.outstandingAmount, row.currencyCode, numberLocale)}
        </span>
      ),
    },
    {
      header: 'Status',
      width: '120px',
      cell: (row) => (
        <StatusBadge
          status={row.status}
          label={row.status}
          tone={arStatusTone(row.status)}
        />
      ),
    },
  ];

  const handleExportCsv = () => {
    exportToCsv(
      filteredItems,
      [
        { header: 'Invoice No', accessor: (r) => r.invoiceNo },
        {
          header: 'Customer',
          accessor: (r) => partyById.get(r.customerId)?.name ?? r.customerId,
        },
        { header: 'Customer ID', accessor: (r) => r.customerId },
        { header: 'Invoice Date', accessor: (r) => r.invoiceDate },
        { header: 'Due Date', accessor: (r) => r.dueDate },
        { header: 'Currency', accessor: (r) => r.currencyCode },
        { header: 'Total Amount', accessor: (r) => r.totalAmount },
        { header: 'Outstanding Amount', accessor: (r) => r.outstandingAmount },
        { header: 'Status', accessor: (r) => r.status },
      ],
      'customer-invoices.csv',
    );
    toast.success('Customer invoices exported to CSV');
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <div className="flex items-center gap-2.5">
            <h1 className="text-2xl font-bold tracking-tight text-slate-900">
              {t('nav.ar')} · Customer Billing
            </h1>
            <span className="inline-flex items-center gap-1.5 rounded-full bg-slate-100 px-2.5 py-0.5 text-xs font-semibold text-slate-700">
              <span
                className={`h-1.5 w-1.5 rounded-full ${
                  listQuery.isError
                    ? 'bg-rose-500'
                    : listQuery.isFetching
                      ? 'bg-amber-500'
                      : 'bg-emerald-500'
                }`}
              />
              SVC-004 · AR
            </span>
          </div>
          <p className="mt-1 text-sm text-slate-500">
            Customer invoicing, receivable collections, and payment settlement.
          </p>
        </div>

        {canWrite && (
          <Button leftIcon={<Plus className="h-4 w-4" />} onClick={() => setFormOpen(true)}>
            Issue Customer Invoice
          </Button>
        )}
      </div>

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <KpiCard
          label="Customer Invoices"
          value={pageMeta.totalElements}
          subtitle={`${kpis.paidCount} paid on page`}
          accent="brand"
          icon={<FileSpreadsheet className="h-4 w-4" />}
          isLoading={listQuery.isLoading}
        />
        <KpiCard
          label="Billed Volume"
          value={kpis.totalFormatted}
          subtitle={`Primary currency ${kpis.primaryCurrency}`}
          accent="sky"
          icon={<Wallet className="h-4 w-4" />}
          isLoading={listQuery.isLoading}
        />
        <KpiCard
          label="Open Receivables"
          value={kpis.outstandingFormatted}
          subtitle="Awaiting collection"
          accent="amber"
          icon={<Clock className="h-4 w-4" />}
          isLoading={listQuery.isLoading}
        />
        <KpiCard
          label="Issued & Collectible"
          value={kpis.issuedCount}
          subtitle={canApprove ? 'Eligible for Mark Paid' : 'Read-only view'}
          accent="emerald"
          icon={<BadgeCheck className="h-4 w-4" />}
          isLoading={listQuery.isLoading}
        />
      </div>

      <VirtualizedTable
        data={filteredItems}
        columns={columns}
        isLoading={listQuery.isLoading}
        error={listQuery.error}
        onRetry={() => void listQuery.refetch()}
        emptyTitle="No customer invoices found"
        emptyDescription="Issue a customer invoice to track Accounts Receivable and record incoming collections."
        onResetFilters={
          searchTerm || statusFilter !== 'ALL'
            ? () => {
                setSearchTerm('');
                setStatusFilter('ALL');
                setPage(1);
              }
            : undefined
        }
        onRowClick={(row) => setSelectedId(row.id)}
        pagination={{
          page: pageMeta.number || page,
          size: pageMeta.size || 25,
          totalElements: pageMeta.totalElements,
          totalPages: pageMeta.totalPages || 1,
          pageBase: 1,
          onPageChange: setPage,
        }}
        toolbar={{
          searchValue: searchTerm,
          onSearchChange: setSearchTerm,
          searchPlaceholder: 'Search invoice number, customer, currency...',
          onExportCsv: filteredItems.length > 0 ? handleExportCsv : undefined,
          filters: (
            <Select
              aria-label="Filter AR status"
              className="w-40"
              value={statusFilter}
              onValueChange={(value) => {
                setStatusFilter(value);
                setPage(1);
              }}
              options={[
                { value: 'ALL', label: 'All Statuses' },
                { value: 'Issued', label: 'Issued' },
                { value: 'Paid', label: 'Paid' },
                { value: 'Draft', label: 'Draft' },
              ]}
            />
          ),
        }}
      />

      <ArInvoiceDetailDrawer
        selectedId={selectedId}
        fallbackInvoice={fallbackInvoice}
        partyById={partyById}
        accountById={accountById}
        canWrite={canWrite}
        canApprove={canApprove}
        numberLocale={numberLocale}
        onClose={() => setSelectedId(null)}
      />

      <ArInvoiceFormDialog
        open={formOpen}
        onOpenChange={setFormOpen}
        customers={parties}
        accounts={accounts}
        currencies={currencies}
      />
    </div>
  );
}
