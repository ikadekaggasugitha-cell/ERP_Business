import { useMemo, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { BadgeCheck, Clock, FileSpreadsheet, Plus, Wallet } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { VirtualizedTable, type ColumnDef } from '@/components/data-table/VirtualizedTable';
import { PageHeader } from '@/components/layout/PageHeader';
import { Button } from '@/components/ui/Button';
import { KpiCard } from '@/components/ui/KpiCard';
import { Select } from '@/components/ui/Select';
import { StatusBadge } from '@/components/ui/StatusBadge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/Tabs';
import { Decimal, formatCurrency, formatDate } from '@/lib/decimal';
import { exportToCsv } from '@/lib/export';
import { formatShortRef, shortenEmbeddedUuids } from '@/lib/format';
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
import { ArDunningTab } from './ArDunningTab';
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
      width: '175px',
      cell: (row) => (
        <span title={row.invoiceNo} className="font-mono text-xs font-semibold text-ink">
          {shortenEmbeddedUuids(row.invoiceNo)}
        </span>
      ),
    },
    {
          header: 'Customer',
      width: '230px',
      cell: (row) => {
        const party = partyById.get(row.customerId);
        return party ? (
          <div className="min-w-0">
            <p className="truncate text-sm font-medium text-ink">{party.name}</p>
            <p className="truncate font-mono text-xs text-ink-muted">{party.code}</p>
          </div>
        ) : (
          <span title={row.customerId} className="font-mono text-xs text-ink-muted">
            {formatShortRef(row.customerId)}
          </span>
        );
      },
    },
    {
      header: 'Invoice Date',
      width: '125px',
      cell: (row) => (
        <span className="text-xs text-ink-muted">{formatDate(row.invoiceDate, numberLocale)}</span>
      ),
    },
    {
      header: 'Due Date',
      width: '125px',
      cell: (row) => (
        <span className="text-xs text-ink-muted">{formatDate(row.dueDate, numberLocale)}</span>
      ),
    },
    {
      header: 'Total',
      align: 'right',
      width: '160px',
      cell: (row) => (
        <span className="font-mono text-xs font-semibold text-ink tabular-nums">
          {formatCurrency(row.totalAmount, row.currencyCode, numberLocale)}
        </span>
      ),
    },
    {
      header: 'Outstanding',
      align: 'right',
      width: '160px',
      cell: (row) => (
        <span className="font-mono text-xs text-ink-2 tabular-nums">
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
      <PageHeader
        breadcrumbs={[{ label: 'FI' }, { label: t('nav.ar') }]}
        title={t('nav.ar')}
        moduleCode="FI-AR"
        subtitle="Customer invoicing, receivable collections, and payment settlement."
        actions={
          canWrite ? (
          <Button leftIcon={<Plus className="h-4 w-4" />} onClick={() => setFormOpen(true)}>
              Issue Customer Invoice
            </Button>
          ) : undefined
        }
      />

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

      <Tabs defaultValue="invoices">
        <TabsList>
          <TabsTrigger value="invoices">Customer Invoices</TabsTrigger>
          <TabsTrigger value="dunning">Dunning Runs</TabsTrigger>
        </TabsList>

        <TabsContent value="invoices">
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
        </TabsContent>

        <TabsContent value="dunning">
          <ArDunningTab canWrite={canWrite} numberLocale={numberLocale} />
        </TabsContent>
      </Tabs>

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
