import { useMemo, useState } from 'react';
import { Building2, Layers, Plus } from 'lucide-react';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { Button } from '../../components/ui/Button';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { indexById } from '@/lib/feature-utils';
import { useUiStore } from '../../store/ui-store';
import { LedgerFinOrgDialogs } from './LedgerFinOrgDialogs';
import type {
  ChartOfAccountsDto,
  CoaCurrencyLookupDto,
  FinancialOrganizationDto,
  FiscalCalendarDto,
  LedgerDto,
  OrgUnitLookupDto,
} from './coa-types';

export interface LedgersFinOrgsTabProps {
  financialOrgs: FinancialOrganizationDto[];
  ledgers: LedgerDto[];
  charts: ChartOfAccountsDto[];
  calendars: FiscalCalendarDto[];
  currencies: CoaCurrencyLookupDto[];
  orgUnits: OrgUnitLookupDto[];
  isLoading: boolean;
  error: unknown;
  onRetry: () => void;
  canWrite: boolean;
}

export function LedgersFinOrgsTab({
  financialOrgs,
  ledgers,
  charts,
  calendars,
  currencies,
  orgUnits,
  isLoading,
  error,
  onRetry,
  canWrite,
}: LedgersFinOrgsTabProps) {
  const locale = useUiStore((s) => s.locale);
  const isId = locale === 'id';

  const [finOrgDialogOpen, setFinOrgDialogOpen] = useState(false);
  const [ledgerDialogOpen, setLedgerDialogOpen] = useState(false);

  const finOrgById = useMemo(() => indexById(financialOrgs), [financialOrgs]);
  const chartById = useMemo(() => indexById(charts), [charts]);
  const calendarById = useMemo(() => indexById(calendars), [calendars]);

  const finOrgColumns: ColumnDef<FinancialOrganizationDto>[] = useMemo(
    () => [
      {
        header: isId ? 'Kode' : 'Code',
        width: '120px',
        cell: (r) => (
          <span className="font-mono font-semibold text-slate-900 dark:text-slate-100">
            {r.code}
          </span>
        ),
      },
      {
        header: isId ? 'Nama Entitas Keuangan' : 'Financial Org Name',
        width: '230px',
        cell: (r) => <span className="font-medium text-slate-800 dark:text-slate-200">{r.name}</span>,
      },
      {
        header: isId ? 'Mata Uang' : 'Functional CCY',
        width: '120px',
        cell: (r) => <span className="font-mono font-semibold">{r.functionalCurrencyCode}</span>,
      },
      {
        header: 'Chart of Accounts',
        width: '180px',
        cell: (r) => {
          const coa = chartById.get(r.chartOfAccountsId);
          return (
            <span className="text-xs text-slate-600 dark:text-slate-300">
              {coa ? `${coa.code} — ${coa.name}` : r.chartOfAccountsId.slice(0, 8)}
            </span>
          );
        },
      },
      {
        header: isId ? 'Kalender Fiskal' : 'Fiscal Calendar',
        width: '180px',
        cell: (r) => {
          const cal = calendarById.get(r.fiscalCalendarId);
          return (
            <span className="text-xs text-slate-600 dark:text-slate-300">
              {cal ? `${cal.code} (${cal.periodType})` : r.fiscalCalendarId.slice(0, 8)}
            </span>
          );
        },
      },
    ],
    [isId, chartById, calendarById]
  );

  const ledgerColumns: ColumnDef<LedgerDto>[] = useMemo(
    () => [
      {
        header: isId ? 'Kode Ledger' : 'Ledger Code',
        width: '150px',
        cell: (r) => (
          <span className="font-mono font-semibold text-slate-900 dark:text-slate-100">
            {r.code}
          </span>
        ),
      },
      {
        header: isId ? 'Tipe Ledger' : 'Ledger Type',
        width: '150px',
        cell: (r) => <StatusBadge status="ACTIVE" label={r.ledgerType} tone="info" />,
      },
      {
        header: isId ? 'Entitas Keuangan' : 'Financial Org',
        width: '240px',
        cell: (r) => {
          const fin = finOrgById.get(r.financialOrganizationId);
          return (
            <span className="text-slate-800 dark:text-slate-200">
              {fin ? `${fin.code} — ${fin.name}` : r.financialOrganizationId.slice(0, 8)}
            </span>
          );
        },
      },
      {
        header: isId ? 'Mata Uang' : 'Currency',
        width: '110px',
        cell: (r) => <span className="font-mono font-semibold">{r.currencyCode}</span>,
      },
    ],
    [isId, finOrgById]
  );

  return (
    <div className="space-y-6">
      <section className="space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div>
            <h2 className="flex items-center gap-2 text-base font-semibold text-slate-900 dark:text-slate-100">
              <Building2 className="h-4 w-4 text-brand-600 dark:text-brand-400" aria-hidden="true" />
              {isId ? 'Entitas Keuangan (Financial Organizations)' : 'Financial Organizations'}
            </h2>
            <p className="text-xs text-slate-500 dark:text-slate-400">
              {isId
                ? 'Menghubungkan unit organisasi dengan mata uang fungsional, Bagan Akun, dan Kalender Fiskal.'
                : 'Links organization units with functional currency, Chart of Accounts, and Fiscal Calendar.'}
            </p>
          </div>
          {canWrite ? (
            <Button
              variant="outline"
              size="sm"
              leftIcon={<Plus className="h-3.5 w-3.5" />}
              onClick={() => setFinOrgDialogOpen(true)}
            >
              {isId ? 'Tambah Entitas Keuangan' : 'New Financial Org'}
            </Button>
          ) : null}
        </div>

        <VirtualizedTable
          data={financialOrgs}
          columns={finOrgColumns}
          getRowId={(r) => r.id}
          tableHeight={260}
          isLoading={isLoading}
          error={error}
          onRetry={onRetry}
          emptyTitle={isId ? 'Belum Ada Entitas Keuangan' : 'No Financial Organizations'}
          emptyDescription={
            isId
              ? 'Buat entitas keuangan untuk mulai menyiapkan buku besar (Ledger).'
              : 'Create a financial organization before configuring accounting ledgers.'
          }
        />
      </section>

      <section className="space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div>
            <h2 className="flex items-center gap-2 text-base font-semibold text-slate-900 dark:text-slate-100">
              <Layers className="h-4 w-4 text-emerald-600 dark:text-emerald-400" aria-hidden="true" />
              {isId ? 'Buku Besar Akuntansi (Ledgers)' : 'Accounting Ledgers'}
            </h2>
            <p className="text-xs text-slate-500 dark:text-slate-400">
              {isId
                ? 'Ledger Primer, Sekunder, dan Konsolidasi yang dipilih pada saat pencatatan Jurnal GL.'
                : 'Primary, Secondary, and Consolidation ledgers used when recording GL journals.'}
            </p>
          </div>
          {canWrite ? (
            <Button
              variant="primary"
              size="sm"
              disabled={financialOrgs.length === 0}
              leftIcon={<Plus className="h-3.5 w-3.5" />}
              onClick={() => setLedgerDialogOpen(true)}
            >
              {isId ? 'Tambah Ledger' : 'New Ledger'}
            </Button>
          ) : null}
        </div>

        <VirtualizedTable
          data={ledgers}
          columns={ledgerColumns}
          getRowId={(r) => r.id}
          tableHeight={280}
          isLoading={isLoading}
          error={error}
          onRetry={onRetry}
          emptyTitle={isId ? 'Belum Ada Buku Besar' : 'No Ledgers Found'}
          emptyDescription={
            isId
              ? 'Tambahkan minimal satu Ledger Primer untuk entitas keuangan Anda.'
              : 'Create at least one Primary ledger for your financial organization.'
          }
        />
      </section>

      <LedgerFinOrgDialogs
        isId={isId}
        financialOrgs={financialOrgs}
        charts={charts}
        calendars={calendars}
        currencies={currencies}
        orgUnits={orgUnits}
        finOrgDialogOpen={finOrgDialogOpen}
        onFinOrgDialogOpenChange={setFinOrgDialogOpen}
        ledgerDialogOpen={ledgerDialogOpen}
        onLedgerDialogOpenChange={setLedgerDialogOpen}
      />
    </div>
  );
}
