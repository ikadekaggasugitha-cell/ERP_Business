import { useMemo, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { CheckCircle2, FileCheck2, Percent, Plus, Receipt } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { Button } from '@/components/ui/Button';
import { KpiCard } from '@/components/ui/KpiCard';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/Tabs';
import { Decimal, formatCurrency } from '@/lib/decimal';
import { exportToCsv } from '@/lib/export';
import { indexById } from '@/lib/feature-utils';
import { useAuthStore } from '@/store/auth-store';
import { useUiStore } from '@/store/ui-store';
import {
  fetchTaxAccountsLookup,
  fetchTaxCodes,
  fetchTaxInvoices,
  taxQueryKeys,
} from './api';
import { ReportEfakturDialog } from './EfakturReportDialog';
import { CreateTaxCodeDialog } from './TaxCodeFormDialog';
import { TaxCodesTab } from './TaxCodesTab';
import { TaxInvoiceDetailDrawer } from './TaxInvoiceDetailDrawer';
import { CreateTaxInvoiceDialog } from './TaxInvoiceFormDialog';
import { TaxInvoicesTab } from './TaxInvoicesTab';
import type { TaxInvoiceDto } from './types';

export function TaxWorkspace() {
  const { t } = useTranslation();
  const locale = useUiStore((s) => s.locale);
  const numberLocale = locale === 'id' ? 'id-ID' : 'en-US';
  const canWrite = useAuthStore((s) => s.hasPermission)('tax:write');
  const canApprove = useAuthStore((s) => s.hasPermission)(['tax:approve', 'tax.approve']);

  const [activeTab, setActiveTab] = useState('invoices');
  const [invoicePage, setInvoicePage] = useState(1);
  const [statusFilter, setStatusFilter] = useState('ALL');
  const [invoiceSearch, setInvoiceSearch] = useState('');

  const [codePage, setCodePage] = useState(1);
  const [codeSearch, setCodeSearch] = useState('');

  const [createInvoiceOpen, setCreateInvoiceOpen] = useState(false);
  const [createCodeOpen, setCreateCodeOpen] = useState(false);
  const [selectedInvoiceId, setSelectedInvoiceId] = useState<string | null>(null);
  const [reportingInvoice, setReportingInvoice] = useState<TaxInvoiceDto | null>(null);

  const invoicesQuery = useQuery({
    queryKey: taxQueryKeys.invoicesList({
      page: invoicePage,
      size: 25,
      efakturStatus: statusFilter,
    }),
    queryFn: () =>
      fetchTaxInvoices({
        page: invoicePage,
        size: 25,
        efakturStatus: statusFilter,
      }),
  });

  const codesQuery = useQuery({
    queryKey: taxQueryKeys.codesList({ page: codePage, size: 50 }),
    queryFn: () => fetchTaxCodes({ page: codePage, size: 50 }),
  });

  const accountsQuery = useQuery({
    queryKey: taxQueryKeys.accounts,
    queryFn: fetchTaxAccountsLookup,
    retry: false,
  });

  const invoices = useMemo(() => invoicesQuery.data?.items ?? [], [invoicesQuery.data]);
  const invoicePageMeta = invoicesQuery.data?.page ?? {
    number: invoicePage,
    size: 25,
    totalElements: invoices.length,
    totalPages: 1,
  };

  const taxCodes = useMemo(() => codesQuery.data?.items ?? [], [codesQuery.data]);
  const codePageMeta = codesQuery.data?.page ?? {
    number: codePage,
    size: 50,
    totalElements: taxCodes.length,
    totalPages: 1,
  };

  const accounts = useMemo(() => accountsQuery.data ?? [], [accountsQuery.data]);
  const taxCodeById = useMemo(() => indexById(taxCodes), [taxCodes]);
  const accountById = useMemo(() => indexById(accounts), [accounts]);

  const filteredInvoices = useMemo(() => {
    const q = invoiceSearch.trim().toLowerCase();
    if (!q) return invoices;
    return invoices.filter((inv) => {
      const code = taxCodeById.get(inv.taxCodeId);
      return (
        inv.sourceDocumentRef.toLowerCase().includes(q) ||
        (inv.efakturNo ?? '').toLowerCase().includes(q) ||
        (code?.code.toLowerCase().includes(q) ?? false) ||
        inv.efakturStatus.toLowerCase().includes(q)
      );
    });
  }, [invoices, invoiceSearch, taxCodeById]);

  const filteredCodes = useMemo(() => {
    const q = codeSearch.trim().toLowerCase();
    if (!q) return taxCodes;
    return taxCodes.filter(
      (c) =>
        c.code.toLowerCase().includes(q) ||
        c.taxType.toLowerCase().includes(q) ||
        c.rate.toLowerCase().includes(q),
    );
  }, [taxCodes, codeSearch]);

  const kpis = useMemo(() => {
    const totalBase = Decimal.sum(
      invoices.map((i) => i.baseAmount || '0'),
      2,
    );
    const totalTax = Decimal.sum(
      invoices.map((i) => i.taxAmount || '0'),
      2,
    );
    const reportedCount = invoices.filter(
      (i) => i.efakturStatus.toUpperCase() === 'REPORTED',
    ).length;
    return {
      totalBaseFormatted: formatCurrency(totalBase.toRawString(), 'IDR', numberLocale),
      totalTaxFormatted: formatCurrency(totalTax.toRawString(), 'IDR', numberLocale),
      reportedCount,
      draftCount: invoices.length - reportedCount,
    };
  }, [invoices, numberLocale]);

  const fallbackInvoice = useMemo(
    () => invoices.find((item) => item.id === selectedInvoiceId) ?? null,
    [invoices, selectedInvoiceId],
  );

  const handleExportInvoices = () => {
    exportToCsv(
      filteredInvoices,
      [
        { header: 'Source Document', accessor: (r) => r.sourceDocumentRef },
        { header: 'e-Faktur No', accessor: (r) => r.efakturNo ?? '' },
        { header: 'Tax Code', accessor: (r) => taxCodeById.get(r.taxCodeId)?.code ?? r.taxCodeId },
        { header: 'Base Amount', accessor: (r) => r.baseAmount },
        { header: 'Tax Amount', accessor: (r) => r.taxAmount },
        { header: 'Status', accessor: (r) => r.efakturStatus },
      ],
      'tax-efaktur-invoices.csv',
    );
    toast.success('e-Faktur register exported to CSV');
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <div className="flex items-center gap-2.5">
            <h1 className="text-2xl font-bold tracking-tight text-slate-900">
              {t('nav.tax')} & e-Faktur
            </h1>
            <span className="inline-flex items-center gap-1.5 rounded-full bg-slate-100 px-2.5 py-0.5 text-xs font-semibold text-slate-700">
              <span
                className={`h-1.5 w-1.5 rounded-full ${
                  invoicesQuery.isError || codesQuery.isError
                    ? 'bg-rose-500'
                    : invoicesQuery.isFetching
                      ? 'bg-amber-500'
                      : 'bg-emerald-500'
                }`}
              />
              SVC-005 · TAX
            </span>
          </div>
          <p className="mt-1 text-sm text-slate-500">
            PPN & PPh tax codes, DPP calculation, and DJP e-Faktur compliance reporting.
          </p>
        </div>

        {canWrite && (
          <div className="flex items-center gap-2">
            <Button
              variant="outline"
              leftIcon={<Percent className="h-4 w-4" />}
              onClick={() => setCreateCodeOpen(true)}
            >
              New Tax Code
            </Button>
            <Button
              leftIcon={<Plus className="h-4 w-4" />}
              onClick={() => setCreateInvoiceOpen(true)}
            >
              New Tax Invoice
            </Button>
          </div>
        )}
      </div>

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <KpiCard
          label="Tax Invoices"
          value={invoicePageMeta.totalElements}
          subtitle={`${kpis.draftCount} draft · ${kpis.reportedCount} reported`}
          accent="brand"
          icon={<FileCheck2 className="h-4 w-4" />}
          isLoading={invoicesQuery.isLoading}
        />
        <KpiCard
          label="Taxable Base (DPP)"
          value={kpis.totalBaseFormatted}
          subtitle="Current page sum"
          accent="sky"
          icon={<Receipt className="h-4 w-4" />}
          isLoading={invoicesQuery.isLoading}
        />
        <KpiCard
          label="Computed Tax (PPN/PPh)"
          value={kpis.totalTaxFormatted}
          subtitle="Exact fixed-point total"
          accent="amber"
          icon={<Percent className="h-4 w-4" />}
          isLoading={invoicesQuery.isLoading}
        />
        <KpiCard
          label="Active Tax Codes"
          value={codePageMeta.totalElements}
          subtitle="PPN, PPh 21/23/4(2) rules"
          accent="emerald"
          icon={<CheckCircle2 className="h-4 w-4" />}
          isLoading={codesQuery.isLoading}
        />
      </div>

      <Tabs value={activeTab} onValueChange={setActiveTab}>
        <TabsList variant="underline">
          <TabsTrigger value="invoices" variant="underline">
            Tax Invoices / e-Faktur ({invoicePageMeta.totalElements})
          </TabsTrigger>
          <TabsTrigger value="codes" variant="underline">
            Tax Codes ({codePageMeta.totalElements})
          </TabsTrigger>
        </TabsList>

        <TabsContent value="invoices">
          <TaxInvoicesTab
            data={filteredInvoices}
            taxCodeById={taxCodeById}
            isLoading={invoicesQuery.isLoading}
            error={invoicesQuery.error}
            onRetry={() => void invoicesQuery.refetch()}
            numberLocale={numberLocale}
            page={invoicePage}
            pageMeta={invoicePageMeta}
            onPageChange={setInvoicePage}
            searchValue={invoiceSearch}
            onSearchChange={setInvoiceSearch}
            statusFilter={statusFilter}
            onStatusFilterChange={(value) => {
              setStatusFilter(value);
              setInvoicePage(1);
            }}
            onResetFilters={() => {
              setInvoiceSearch('');
              setStatusFilter('ALL');
              setInvoicePage(1);
            }}
            onSelectInvoice={(row) => setSelectedInvoiceId(row.id)}
            onExportCsv={handleExportInvoices}
          />
        </TabsContent>

        <TabsContent value="codes">
          <TaxCodesTab
            data={filteredCodes}
            accountById={accountById}
            isLoading={codesQuery.isLoading}
            error={codesQuery.error}
            onRetry={() => void codesQuery.refetch()}
            page={codePage}
            pageMeta={codePageMeta}
            onPageChange={setCodePage}
            searchValue={codeSearch}
            onSearchChange={setCodeSearch}
          />
        </TabsContent>
      </Tabs>

      <TaxInvoiceDetailDrawer
        selectedInvoiceId={selectedInvoiceId}
        fallbackInvoice={fallbackInvoice}
        taxCodeById={taxCodeById}
        canApprove={canApprove}
        numberLocale={numberLocale}
        onClose={() => setSelectedInvoiceId(null)}
        onReport={setReportingInvoice}
      />

      <CreateTaxInvoiceDialog
        open={createInvoiceOpen}
        onOpenChange={setCreateInvoiceOpen}
        taxCodes={taxCodes}
      />

      <CreateTaxCodeDialog
        open={createCodeOpen}
        onOpenChange={setCreateCodeOpen}
        accounts={accounts}
      />

      <ReportEfakturDialog
        invoice={reportingInvoice}
        onOpenChange={(open) => {
          if (!open) setReportingInvoice(null);
        }}
      />
    </div>
  );
}
