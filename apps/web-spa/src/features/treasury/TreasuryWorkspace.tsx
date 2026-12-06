import { useMemo, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import {
  Building2,
  CheckCircle2,
  CreditCard,
  GitCompareArrows,
  Plus,
  ReceiptText,
} from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { Button } from '../../components/ui/Button';
import { KpiCard } from '../../components/ui/KpiCard';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../../components/ui/Tabs';
import { Decimal } from '../../lib/decimal';
import { indexById } from '@/lib/feature-utils';
import { formatCurrency } from '../../lib/utils';
import { useAuthStore } from '../../store/auth-store';
import { useUiStore } from '../../store/ui-store';
import {
  fetchBankAccounts,
  fetchBankStatementLines,
  fetchPayments,
  fetchTreasuryAccountsLookup,
  fetchTreasuryCurrenciesLookup,
  fetchTreasuryPartiesLookup,
  treasuryQueryKeys,
} from './api';
import { PaymentsTab } from './PaymentsTab';
import { StatementsTab } from './StatementsTab';
import {
  CreateBankAccountDialog,
  PaymentFormDialog,
  StatementLinesDialog,
} from './TreasuryDialogs';
import { BankAccountDetailDrawer, PaymentDetailDrawer } from './TreasuryDrawers';
import type { BankAccountDto, PaymentDto } from './types';

export function TreasuryWorkspace() {
  const { t } = useTranslation();
  const locale = useUiStore((s) => s.locale);
  const numberLocale = locale === 'id' ? 'id-ID' : 'en-US';
  const canWrite = useAuthStore((s) => s.hasPermission)('treasury:write');
  const canApprove = useAuthStore((s) => s.hasPermission)(['treasury:approve', 'treasury.approve']);

  const [activeTab, setActiveTab] = useState('accounts');

  const [bankPage, setBankPage] = useState(1);
  const [bankSearch, setBankSearch] = useState('');
  const [bankDialogOpen, setBankDialogOpen] = useState(false);
  const [selectedBankAccount, setSelectedBankAccount] = useState<BankAccountDto | null>(null);

  const [paymentPage, setPaymentPage] = useState(1);
  const [paymentStatusFilter, setPaymentStatusFilter] = useState('ALL');
  const [paymentDialogOpen, setPaymentDialogOpen] = useState(false);
  const [editingPayment, setEditingPayment] = useState<PaymentDto | null>(null);
  const [selectedPaymentId, setSelectedPaymentId] = useState<string | null>(null);

  const [statementPage, setStatementPage] = useState(1);
  const [statementBankFilter, setStatementBankFilter] = useState('ALL');
  const [statementReconciledFilter, setStatementReconciledFilter] = useState('ALL');
  const [statementDialogOpen, setStatementDialogOpen] = useState(false);

  const bankAccountsQuery = useQuery({
    queryKey: treasuryQueryKeys.bankAccountsList({ page: bankPage, size: 50 }),
    queryFn: () => fetchBankAccounts({ page: bankPage, size: 50 }),
  });

  const paymentsQuery = useQuery({
    queryKey: treasuryQueryKeys.paymentsList({
      page: paymentPage,
      size: 25,
      status: paymentStatusFilter,
    }),
    queryFn: () =>
      fetchPayments({
        page: paymentPage,
        size: 25,
        status: paymentStatusFilter,
      }),
  });

  const statementLinesQuery = useQuery({
    queryKey: treasuryQueryKeys.statementLinesList({
      page: statementPage,
      size: 25,
      bankAccountId: statementBankFilter,
      isReconciled: statementReconciledFilter,
    }),
    queryFn: () =>
      fetchBankStatementLines({
        page: statementPage,
        size: 25,
        bankAccountId: statementBankFilter,
        isReconciled: statementReconciledFilter,
      }),
  });

  const partiesQuery = useQuery({
    queryKey: treasuryQueryKeys.parties,
    queryFn: fetchTreasuryPartiesLookup,
    retry: false,
  });

  const accountsQuery = useQuery({
    queryKey: treasuryQueryKeys.accounts,
    queryFn: fetchTreasuryAccountsLookup,
    retry: false,
  });

  const currenciesQuery = useQuery({
    queryKey: treasuryQueryKeys.currencies,
    queryFn: fetchTreasuryCurrenciesLookup,
    retry: false,
  });

  const bankAccounts = useMemo(() => bankAccountsQuery.data?.items ?? [], [bankAccountsQuery.data]);
  const bankPageMeta = bankAccountsQuery.data?.page ?? { number: bankPage, size: 50, totalElements: bankAccounts.length, totalPages: 1 };

  const payments = useMemo(() => paymentsQuery.data?.items ?? [], [paymentsQuery.data]);
  const paymentPageMeta = paymentsQuery.data?.page ?? { number: paymentPage, size: 25, totalElements: payments.length, totalPages: 1 };

  const statementLines = useMemo(() => statementLinesQuery.data?.items ?? [], [statementLinesQuery.data]);
  const statementPageMeta = statementLinesQuery.data?.page ?? { number: statementPage, size: 25, totalElements: statementLines.length, totalPages: 1 };

  const parties = useMemo(() => partiesQuery.data ?? [], [partiesQuery.data]);
  const coaAccounts = useMemo(() => accountsQuery.data ?? [], [accountsQuery.data]);
  const currencies = useMemo(() => currenciesQuery.data ?? [], [currenciesQuery.data]);

  const bankById = useMemo(() => indexById(bankAccounts), [bankAccounts]);
  const partyById = useMemo(() => indexById(parties), [parties]);
  const coaById = useMemo(() => indexById(coaAccounts), [coaAccounts]);

  const filteredBanks = useMemo(() => {
    const q = bankSearch.trim().toLowerCase();
    if (!q) return bankAccounts;
    return bankAccounts.filter(
      (b) =>
        b.code.toLowerCase().includes(q) ||
        b.bankName.toLowerCase().includes(q) ||
        b.accountNo.toLowerCase().includes(q) ||
        b.currencyCode.toLowerCase().includes(q),
    );
  }, [bankAccounts, bankSearch]);

  const kpis = useMemo(() => {
    const primaryCurrency = bankAccounts[0]?.currencyCode || 'IDR';
    const paymentSum = Decimal.sum(
      payments.map((p) => p.amount || '0'),
      2,
    );
    const settledCount = payments.filter((p) => p.status.toUpperCase() === 'SETTLED').length;
    const unreconciledCount = statementLines.filter((l) => !l.isReconciled).length;
    return {
      primaryCurrency,
      paymentVolume: formatCurrency(paymentSum.toRawString(), primaryCurrency, numberLocale),
      settledCount,
      unreconciledCount,
    };
  }, [bankAccounts, payments, statementLines, numberLocale]);

  const bankColumns: ColumnDef<BankAccountDto>[] = [
    {
      header: 'Bank Code',
      accessorKey: 'code',
      width: '150px',
      cell: (row) => (
        <span className="font-mono text-xs font-semibold text-slate-900">{row.code}</span>
      ),
    },
    {
      header: 'Bank Name',
      accessorKey: 'bankName',
      width: '220px',
      cell: (row) => <span className="text-sm font-medium text-slate-900">{row.bankName}</span>,
    },
    {
      header: 'Account No',
      accessorKey: 'accountNo',
      width: '175px',
      cell: (row) => <span className="font-mono text-xs text-slate-700">{row.accountNo}</span>,
    },
    {
      header: 'Currency',
      width: '100px',
      cell: (row) => (
        <span className="inline-flex items-center rounded-md bg-slate-100 px-2 py-0.5 font-mono text-xs font-semibold text-slate-700">
          {row.currencyCode}
        </span>
      ),
    },
    {
      header: 'GL Control Account',
      width: '240px',
      cell: (row) => {
        const acc = coaById.get(row.glAccountId);
        return acc ? (
          <span className="text-xs text-slate-700">
            <span className="font-mono font-semibold">{acc.code}</span> {acc.name}
          </span>
        ) : (
          <span className="font-mono text-xs text-slate-500">{row.glAccountId}</span>
        );
      },
    },
    {
      header: 'Status',
      width: '115px',
      cell: (row) => (
        <StatusBadge status="Active" label={`Active · v${row.rowVersion}`} tone="success" />
      ),
    },
  ];

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <div className="flex items-center gap-2.5">
            <h1 className="text-2xl font-bold tracking-tight text-slate-900">
              {t('nav.treasury')} · Cash & Bank
            </h1>
            <span className="inline-flex items-center gap-1.5 rounded-full bg-slate-100 px-2.5 py-0.5 text-xs font-semibold text-slate-700">
              <span
                className={`h-1.5 w-1.5 rounded-full ${
                  bankAccountsQuery.isError || paymentsQuery.isError || statementLinesQuery.isError
                    ? 'bg-rose-500'
                    : bankAccountsQuery.isFetching || paymentsQuery.isFetching
                      ? 'bg-amber-500'
                      : 'bg-emerald-500'
                }`}
              />
              SVC-006 · TREASURY
            </span>
          </div>
          <p className="mt-1 text-sm text-slate-500">
            Corporate bank accounts, cash disbursements & receipts, statement import, and auto-reconciliation.
          </p>
        </div>

        {canWrite && (
          <div className="flex flex-wrap items-center gap-2">
            <Button
              variant="outline"
              leftIcon={<Building2 className="h-4 w-4" />}
              onClick={() => setBankDialogOpen(true)}
            >
              Add Bank Account
            </Button>
            <Button
              variant="outline"
              leftIcon={<ReceiptText className="h-4 w-4" />}
              onClick={() => setStatementDialogOpen(true)}
            >
              Add Statement Lines
            </Button>
            <Button
              leftIcon={<Plus className="h-4 w-4" />}
              onClick={() => {
                setEditingPayment(null);
                setPaymentDialogOpen(true);
              }}
            >
              New Payment
            </Button>
          </div>
        )}
      </div>

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <KpiCard
          label="Bank Accounts"
          value={bankPageMeta.totalElements}
          subtitle="Active cash/bank ledgers"
          accent="brand"
          icon={<Building2 className="h-4 w-4" />}
          isLoading={bankAccountsQuery.isLoading}
        />
        <KpiCard
          label="Page Payment Volume"
          value={kpis.paymentVolume}
          subtitle={`${kpis.settledCount} settled on page`}
          accent="sky"
          icon={<CreditCard className="h-4 w-4" />}
          isLoading={paymentsQuery.isLoading}
        />
        <KpiCard
          label="Statement Lines"
          value={statementPageMeta.totalElements}
          subtitle="Bank feed entries"
          accent="emerald"
          icon={<CheckCircle2 className="h-4 w-4" />}
          isLoading={statementLinesQuery.isLoading}
        />
        <KpiCard
          label="Unreconciled Lines"
          value={kpis.unreconciledCount}
          subtitle="On current page"
          accent="amber"
          icon={<GitCompareArrows className="h-4 w-4" />}
          isLoading={statementLinesQuery.isLoading}
        />
      </div>

      <Tabs value={activeTab} onValueChange={setActiveTab}>
        <TabsList variant="underline">
          <TabsTrigger value="accounts" variant="underline">
            Bank Accounts ({bankPageMeta.totalElements})
          </TabsTrigger>
          <TabsTrigger value="payments" variant="underline">
            Payments ({paymentPageMeta.totalElements})
          </TabsTrigger>
          <TabsTrigger value="statements" variant="underline">
            Bank Statement Lines ({statementPageMeta.totalElements})
          </TabsTrigger>
        </TabsList>

        <TabsContent value="accounts">
          <VirtualizedTable
            data={filteredBanks}
            columns={bankColumns}
            isLoading={bankAccountsQuery.isLoading}
            error={bankAccountsQuery.error}
            onRetry={() => void bankAccountsQuery.refetch()}
            emptyTitle="No bank accounts registered"
            emptyDescription="Register a corporate bank account linked to a Cash/Bank GL account."
            onResetFilters={bankSearch ? () => setBankSearch('') : undefined}
            onRowClick={(row) => setSelectedBankAccount(row)}
            pagination={{
              page: bankPageMeta.number || bankPage,
              size: bankPageMeta.size || 50,
              totalElements: bankPageMeta.totalElements,
              totalPages: bankPageMeta.totalPages || 1,
              pageBase: 1,
              onPageChange: setBankPage,
            }}
            toolbar={{
              searchValue: bankSearch,
              onSearchChange: setBankSearch,
              searchPlaceholder: 'Search bank code, bank name, account no...',
            }}
          />
        </TabsContent>

        <TabsContent value="payments">
          <PaymentsTab
            payments={payments}
            pageMeta={paymentPageMeta}
            page={paymentPage}
            onPageChange={setPaymentPage}
            statusFilter={paymentStatusFilter}
            onStatusFilterChange={setPaymentStatusFilter}
            isLoading={paymentsQuery.isLoading}
            error={paymentsQuery.error}
            onRetry={() => void paymentsQuery.refetch()}
            bankById={bankById}
            partyById={partyById}
            numberLocale={numberLocale}
            onSelectPayment={setSelectedPaymentId}
          />
        </TabsContent>

        <TabsContent value="statements">
          <StatementsTab
            statementLines={statementLines}
            pageMeta={statementPageMeta}
            page={statementPage}
            onPageChange={setStatementPage}
            bankFilter={statementBankFilter}
            onBankFilterChange={setStatementBankFilter}
            reconciledFilter={statementReconciledFilter}
            onReconciledFilterChange={setStatementReconciledFilter}
            isLoading={statementLinesQuery.isLoading}
            error={statementLinesQuery.error}
            onRetry={() => void statementLinesQuery.refetch()}
            bankAccounts={bankAccounts}
            bankById={bankById}
            numberLocale={numberLocale}
          />
        </TabsContent>
      </Tabs>

      <BankAccountDetailDrawer
        bankAccount={selectedBankAccount}
        onClose={() => setSelectedBankAccount(null)}
        coaById={coaById}
        canWrite={canWrite}
        numberLocale={numberLocale}
      />

      <PaymentDetailDrawer
        paymentId={selectedPaymentId}
        payments={payments}
        bankById={bankById}
        partyById={partyById}
        canWrite={canWrite}
        canApprove={canApprove}
        numberLocale={numberLocale}
        onClose={() => setSelectedPaymentId(null)}
        onEditDraft={(payment) => {
          setEditingPayment(payment);
          setPaymentDialogOpen(true);
        }}
      />

      <CreateBankAccountDialog
        open={bankDialogOpen}
        onOpenChange={setBankDialogOpen}
        accounts={coaAccounts}
        currencies={currencies}
      />

      <PaymentFormDialog
        open={paymentDialogOpen}
        onOpenChange={setPaymentDialogOpen}
        editingPayment={editingPayment}
        bankAccounts={bankAccounts}
        parties={parties}
      />

      <StatementLinesDialog
        open={statementDialogOpen}
        onOpenChange={setStatementDialogOpen}
        bankAccounts={bankAccounts}
      />
    </div>
  );
}
