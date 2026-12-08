import { useMemo, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { CheckCircle2, CreditCard, FileText, Plus, Receipt } from 'lucide-react';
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
import { indexById } from '@/lib/feature-utils';
import { useAuthStore } from '@/store/auth-store';
import { useUiStore } from '@/store/ui-store';
import {
  apQueryKeys,
  fetchCoaAccountsLookup,
  fetchCurrenciesLookup,
  fetchPartiesLookup,
  fetchVendorInvoices,
} from './api';
import { ApInvoiceDetailDrawer } from './ApInvoiceDetailDrawer';
import { ApInvoiceFormDialog } from './ApInvoiceFormDialog';
import { ApPaymentRunsTab } from './ApPaymentRunsTab';
import { apStatusTone } from './helpers';
import type { VendorInvoiceDto } from './types';

export function ApWorkspace() {
  const { t } = useTranslation();
  const locale = useUiStore((s) => s.locale);
  const numberLocale = locale === 'id' ? 'id-ID' : 'en-US';
  const canWrite = useAuthStore((s) => s.hasPermission)('ap:write');
  const canApprove = useAuthStore((s) => s.hasPermission)(['ap:approve', 'ap.approve']);

  const [page, setPage] = useState(1);
  const [statusFilter, setStatusFilter] = useState('ALL');
  const [searchTerm, setSearchTerm] = useState('');
  const [formOpen, setFormOpen] = useState(false);
  const [editingInvoice, setEditingInvoice] = useState<VendorInvoiceDto | null>(null);
  const [selectedId, setSelectedId] = useState<string | null>(null);

  const listQuery = useQuery({
    queryKey: apQueryKeys.list({ page, size: 25, status: statusFilter }),
    queryFn: () => fetchVendorInvoices({ page, size: 25, status: statusFilter }),
  });

  const partiesQuery = useQuery({
    queryKey: apQueryKeys.vendors,
    queryFn: fetchPartiesLookup,
    retry: false,
  });

  const accountsQuery = useQuery({
    queryKey: apQueryKeys.accounts,
    queryFn: fetchCoaAccountsLookup,
    retry: false,
  });

  const currenciesQuery = useQuery({
    queryKey: apQueryKeys.currencies,
    queryFn: fetchCurrenciesLookup,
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
      const vendor = partyById.get(inv.vendorId);
      return (
        inv.invoiceNo.toLowerCase().includes(query) ||
        inv.vendorId.toLowerCase().includes(query) ||
        (vendor?.name.toLowerCase().includes(query) ?? false) ||
        (vendor?.code.toLowerCase().includes(query) ?? false) ||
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
    const draftCount = items.filter((i) => i.status.toUpperCase() === 'DRAFT').length;
    const recordedCount = items.filter((i) => i.status.toUpperCase() === 'RECORDED').length;
    return {
      primaryCurrency,
      totalFormatted: formatCurrency(totalSum.toRawString(), primaryCurrency, numberLocale),
      outstandingFormatted: formatCurrency(
        outstandingSum.toRawString(),
        primaryCurrency,
        numberLocale,
      ),
      draftCount,
      recordedCount,
    };
  }, [items, numberLocale]);

  const fallbackInvoice = useMemo(
    () => items.find((item) => item.id === selectedId) ?? null,
    [items, selectedId],
  );

  const columns: ColumnDef<VendorInvoiceDto>[] = [
    {
      header: 'Invoice No',
      accessorKey: 'invoiceNo',
      width: '140px',
      cell: (row) => (
        <span className="font-mono text-xs font-semibold text-ink">{row.invoiceNo}</span>
      ),
    },
    {
          header: 'Vendor',
      width: '174px',
      cell: (row) => {
        const party = partyById.get(row.vendorId);
        return party ? (
          <div className="min-w-0">
            <p className="truncate text-sm font-medium text-ink">{party.name}</p>
            <p className="truncate font-mono text-xs text-ink-muted">{party.code}</p>
          </div>
        ) : (
          <span title={row.vendorId} className="font-mono text-xs text-ink-muted">
            BP-{row.vendorId.slice(-4).toUpperCase()}
          </span>
        );
      },
    },
    {
      header: 'Invoice Date',
      width: '106px',
      cell: (row) => (
        <span className="text-xs text-ink-muted">{formatDate(row.invoiceDate, numberLocale)}</span>
      ),
    },
    {
      header: 'Due Date',
      width: '106px',
      cell: (row) => (
        <span className="text-xs text-ink-muted">{formatDate(row.dueDate, numberLocale)}</span>
      ),
    },
    {
      header: 'Total',
      align: 'right',
      width: '136px',
      cell: (row) => (
        <span className="font-mono text-xs font-semibold text-ink tabular-nums">
          {formatCurrency(row.totalAmount, row.currencyCode, numberLocale)}
        </span>
      ),
    },
    {
      header: 'Outstanding',
      align: 'right',
      width: '136px',
      cell: (row) => (
        <span className="font-mono text-xs text-ink-2 tabular-nums">
          {formatCurrency(row.outstandingAmount, row.currencyCode, numberLocale)}
        </span>
      ),
    },
    {
      header: 'Status',
      width: '116px',
      cell: (row) => (
        <StatusBadge
          status={row.status}
          label={row.status}
          tone={apStatusTone(row.status)}
        />
      ),
    },
  ];

  const handleOpenCreate = () => {
    setEditingInvoice(null);
    setFormOpen(true);
  };

  const handleOpenEdit = (invoice: VendorInvoiceDto) => {
    setSelectedId(null);
    setEditingInvoice(invoice);
    setFormOpen(true);
  };

  const handleExportCsv = () => {
    exportToCsv(
      filteredItems,
      [
        { header: 'Invoice No', accessor: (r) => r.invoiceNo },
        {
      header: 'Vendor',
          accessor: (r) => partyById.get(r.vendorId)?.name ?? r.vendorId,
        },
        { header: 'Vendor ID', accessor: (r) => r.vendorId },
        { header: 'Invoice Date', accessor: (r) => r.invoiceDate },
        { header: 'Due Date', accessor: (r) => r.dueDate },
        { header: 'Currency', accessor: (r) => r.currencyCode },
        { header: 'Total Amount', accessor: (r) => r.totalAmount },
        { header: 'Outstanding Amount', accessor: (r) => r.outstandingAmount },
        { header: 'Status', accessor: (r) => r.status },
      ],
      'vendor-invoices.csv',
    );
    toast.success('Vendor invoices exported to CSV');
  };

  return (
    <div className="space-y-6">
      <PageHeader
        breadcrumbs={[{ label: 'FI' }, { label: t('nav.ap') }]}
        title={t('nav.ap')}
        moduleCode="FI-AP"
        subtitle="Supplier invoice intake, multi-line GL cost distribution, and General Ledger posting."
        actions={
          canWrite ? (
          <Button leftIcon={<Plus className="h-4 w-4" />} onClick={handleOpenCreate}>
              New Vendor Invoice
            </Button>
          ) : undefined
        }
      />

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <KpiCard
          label="Vendor Invoices"
          value={pageMeta.totalElements}
          subtitle={`${kpis.recordedCount} recorded on page`}
          accent="brand"
          icon={<FileText className="h-4 w-4" />}
          isLoading={listQuery.isLoading}
        />
        <KpiCard
          label="Page Payable Volume"
          value={kpis.totalFormatted}
          subtitle={`Primary currency ${kpis.primaryCurrency}`}
          accent="sky"
          icon={<Receipt className="h-4 w-4" />}
          isLoading={listQuery.isLoading}
        />
        <KpiCard
          label="Outstanding Liability"
          value={kpis.outstandingFormatted}
          subtitle="Open payable balance"
          accent="amber"
          icon={<CreditCard className="h-4 w-4" />}
          isLoading={listQuery.isLoading}
        />
        <KpiCard
          label="Drafts Awaiting Record"
          value={kpis.draftCount}
          subtitle={canApprove ? 'Ready to post' : 'Read-only view'}
          accent="emerald"
          icon={<CheckCircle2 className="h-4 w-4" />}
          isLoading={listQuery.isLoading}
        />
      </div>

      <Tabs defaultValue="invoices">
        <TabsList>
          <TabsTrigger value="invoices">Vendor Invoices</TabsTrigger>
          <TabsTrigger value="payment-runs">Payment Run (F110)</TabsTrigger>
        </TabsList>

        <TabsContent value="invoices">
          <VirtualizedTable
            data={filteredItems}
            columns={columns}
            isLoading={listQuery.isLoading}
            error={listQuery.error}
            onRetry={() => void listQuery.refetch()}
            emptyTitle="No vendor invoices found"
            emptyDescription="Create a supplier bill to track accounts payable obligations and post expense lines."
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
              searchPlaceholder: 'Search invoice, vendor, currency...',
              onExportCsv: filteredItems.length > 0 ? handleExportCsv : undefined,
              filters: (
                <Select
                  aria-label="Filter AP status"
                  className="w-40"
                  value={statusFilter}
                  onValueChange={(value) => {
                    setStatusFilter(value);
                    setPage(1);
                  }}
                  options={[
                    { value: 'ALL', label: 'All Statuses' },
                    { value: 'Draft', label: 'Draft' },
                    { value: 'Recorded', label: 'Recorded' },
                    { value: 'Paid', label: 'Paid' },
                  ]}
                />
              ),
            }}
          />
        </TabsContent>

        <TabsContent value="payment-runs">
          <ApPaymentRunsTab
            canWrite={canWrite}
            canApprove={canApprove}
            numberLocale={numberLocale}
          />
        </TabsContent>
      </Tabs>

      <ApInvoiceDetailDrawer
        selectedId={selectedId}
        fallbackInvoice={fallbackInvoice}
        partyById={partyById}
        accountById={accountById}
        canWrite={canWrite}
        canApprove={canApprove}
        numberLocale={numberLocale}
        onClose={() => setSelectedId(null)}
        onEdit={handleOpenEdit}
      />

      <ApInvoiceFormDialog
        open={formOpen}
        onOpenChange={setFormOpen}
        editingInvoice={editingInvoice}
        vendors={parties}
        accounts={accounts}
        currencies={currencies}
      />
    </div>
  );
}
