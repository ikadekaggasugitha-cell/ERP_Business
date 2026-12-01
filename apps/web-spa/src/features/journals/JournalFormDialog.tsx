import { useEffect, useMemo, useState } from 'react';
import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { AlertCircle, CheckCircle2, Scale } from 'lucide-react';
import { useFieldArray, useForm, useWatch } from 'react-hook-form';
import { toast } from 'sonner';
import { AppDialog } from '../../components/ui/AppDialog';
import { Button } from '../../components/ui/Button';
import type { ComboboxOption } from '../../components/ui/Combobox';
import type { SelectOption } from '../../components/ui/Select';
import { apiClient, applyApiErrorsToForm, unwrapListResponse } from '../../lib/api';
import { formatCurrency } from '@/lib/decimal';
import { buildSearchParams, cleanOptional, showApiError, todayIso } from '@/lib/feature-utils';
import { useUiStore } from '../../store/ui-store';
import type { ListEnvelope } from '../../types';
import { JournalHeaderFields } from './JournalHeaderFields';
import { JournalLinesEditor } from './JournalLinesEditor';
import {
  computeFunctionalAmount,
  computeJournalTotals,
  generateDefaultJournalNo,
  journalFormSchema,
  type AccountLookupDto,
  type CurrencyLookupDto,
  type FiscalPeriodLookupDto,
  type JournalEntryDto,
  type JournalFormValues,
  type LedgerLookupDto,
} from './journals-types';

export interface JournalFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  editingEntry?: JournalEntryDto | null;
  onSaved?: (entry: JournalEntryDto) => void;
}

function createEmptyLines(): JournalFormValues['lines'] {
  return [
    { accountId: '', debitAmount: '0.00', creditAmount: '0.00', description: '' },
    { accountId: '', debitAmount: '0.00', creditAmount: '0.00', description: '' },
  ];
}

export function JournalFormDialog({
  open,
  onOpenChange,
  editingEntry = null,
  onSaved,
}: JournalFormDialogProps) {
  const locale = useUiStore((s) => s.locale);
  const isId = locale === 'id';
  const queryClient = useQueryClient();
  const [submitError, setSubmitError] = useState<string | null>(null);
  const isEditing = Boolean(editingEntry);

  const ledgersQuery = useQuery({
    queryKey: ['ledgers', 'lookup'],
    enabled: open,
    queryFn: async () => {
      const res = await apiClient<ListEnvelope<LedgerLookupDto> | LedgerLookupDto[]>('/ledgers', {
        query: { page: 1, size: 100 },
      });
      return unwrapListResponse(res).items;
    },
  });

  const periodsQuery = useQuery({
    queryKey: ['fiscal-periods', 'lookup'],
    enabled: open,
    queryFn: async () => {
      const res = await apiClient<ListEnvelope<FiscalPeriodLookupDto> | FiscalPeriodLookupDto[]>(
        '/fiscal-periods',
        { query: { page: 1, size: 100 } }
      );
      return unwrapListResponse(res).items;
    },
  });

  const currenciesQuery = useQuery({
    queryKey: ['currencies', 'lookup'],
    enabled: open,
    queryFn: async () => {
      const res = await apiClient<ListEnvelope<CurrencyLookupDto> | CurrencyLookupDto[]>(
        '/currencies',
        { query: buildSearchParams({ isActive: true, page: 1, size: 100 }) }
      );
      return unwrapListResponse(res).items;
    },
  });

  const accountsQuery = useQuery({
    queryKey: ['coa-accounts', 'postable'],
    enabled: open,
    queryFn: async () => {
      const res = await apiClient<ListEnvelope<AccountLookupDto> | AccountLookupDto[]>(
        '/accounts',
        { query: { page: 1, size: 100 } }
      );
      return unwrapListResponse(res).items;
    },
  });

  const ledgers = useMemo(() => ledgersQuery.data ?? [], [ledgersQuery.data]);
  const periods = useMemo(() => periodsQuery.data ?? [], [periodsQuery.data]);
  const currencies = useMemo(() => currenciesQuery.data ?? [], [currenciesQuery.data]);
  const accounts = useMemo(() => accountsQuery.data ?? [], [accountsQuery.data]);

  const postableAccounts = useMemo(
    () => accounts.filter((acc) => acc.allowPosting),
    [accounts]
  );

  const ledgerOptions: ComboboxOption[] = useMemo(
    () =>
      ledgers.map((l) => ({
        value: l.id,
        label: `${l.code} (${l.currencyCode})`,
        subtitle: l.ledgerType,
        keywords: [l.code, l.ledgerType, l.currencyCode],
      })),
    [ledgers]
  );

  const periodOptions: ComboboxOption[] = useMemo(
    () =>
      periods.map((p) => ({
        value: p.id,
        label: `${isId ? 'Periode' : 'Period'} #${p.periodNo} (${p.startDate} → ${p.endDate})`,
        subtitle: p.status,
        keywords: [String(p.periodNo), p.startDate, p.endDate, p.status],
      })),
    [periods, isId]
  );

  const currencyOptions: SelectOption[] = useMemo(() => {
    if (currencies.length === 0) {
      return [{ value: editingEntry?.currencyCode || 'IDR', label: editingEntry?.currencyCode || 'IDR' }];
    }
    return currencies.map((c) => ({
      value: c.code,
      label: `${c.code} — ${c.name}`,
    }));
  }, [currencies, editingEntry?.currencyCode]);

  const accountOptions: ComboboxOption[] = useMemo(
    () =>
      postableAccounts.map((acc) => ({
        value: acc.id,
        label: `${acc.code} — ${acc.name}`,
        subtitle: acc.accountType,
        keywords: [acc.code, acc.name, acc.accountType],
      })),
    [postableAccounts]
  );

  const form = useForm<JournalFormValues>({
    resolver: zodResolver(journalFormSchema),
    mode: 'onChange',
    defaultValues: {
      journalNo: generateDefaultJournalNo(),
      financialOrganizationId: '',
      ledgerId: '',
      fiscalPeriodId: '',
      postingDate: todayIso(),
      journalSource: 'Manual',
      currencyCode: 'IDR',
      exchangeRate: '1.0000',
      sourceDocumentRef: '',
      lines: createEmptyLines(),
    },
  });

  const { control, handleSubmit, register, reset, setValue, setError, formState } = form;
  const { fields, append, remove } = useFieldArray({ control, name: 'lines' });

  const watchedLines = useWatch({ control, name: 'lines' });
  const watchedCurrency = useWatch({ control, name: 'currencyCode' }) || 'IDR';
  const watchedExchangeRate = useWatch({ control, name: 'exchangeRate' }) || '1.0000';

  const activeCurrencyPrecision = useMemo(() => {
    const matched = currencies.find((c) => c.code === watchedCurrency);
    return matched ? Math.min(Math.max(matched.precision, 0), 4) : 2;
  }, [currencies, watchedCurrency]);

  const totals = useMemo(() => computeJournalTotals(watchedLines ?? []), [watchedLines]);

  useEffect(() => {
    if (!open) return;
    setSubmitError(null);

    if (editingEntry) {
      const mappedLines =
        editingEntry.lines && editingEntry.lines.length >= 2
          ? editingEntry.lines.map((l) => ({
              accountId: l.accountId,
              debitAmount: l.debitAmount || '0.00',
              creditAmount: l.creditAmount || '0.00',
              description: l.description ?? '',
            }))
          : createEmptyLines();

      reset({
        journalNo: editingEntry.journalNo,
        financialOrganizationId: editingEntry.financialOrganizationId,
        ledgerId: editingEntry.ledgerId,
        fiscalPeriodId: editingEntry.fiscalPeriodId,
        postingDate: editingEntry.postingDate.slice(0, 10),
        journalSource: editingEntry.journalSource || 'Manual',
        currencyCode: editingEntry.currencyCode || 'IDR',
        exchangeRate: editingEntry.exchangeRate || '1.0000',
        sourceDocumentRef: editingEntry.sourceDocumentRef ?? '',
        lines: mappedLines,
      });
    } else {
      const firstLedger = ledgers[0];
      const preferredPeriod =
        periods.find((p) => p.status.trim().toUpperCase() === 'OPEN') ?? periods[0];

      reset({
        journalNo: generateDefaultJournalNo(),
        financialOrganizationId: firstLedger?.financialOrganizationId ?? '',
        ledgerId: firstLedger?.id ?? '',
        fiscalPeriodId: preferredPeriod?.id ?? '',
        postingDate: todayIso(),
        journalSource: 'Manual',
        currencyCode: firstLedger?.currencyCode ?? currencies[0]?.code ?? 'IDR',
        exchangeRate: '1.0000',
        sourceDocumentRef: '',
        lines: createEmptyLines(),
      });
    }
  }, [open, editingEntry, reset, ledgers, periods, currencies]);

  // Populate initial ledger/period asynchronously once lookups finish when creating
  useEffect(() => {
    if (!open || editingEntry) return;
    const currentLedger = form.getValues('ledgerId');
    if (!currentLedger && ledgers.length > 0) {
      const first = ledgers[0];
      setValue('ledgerId', first.id, { shouldValidate: true });
      setValue('financialOrganizationId', first.financialOrganizationId, { shouldValidate: true });
      setValue('currencyCode', first.currencyCode || 'IDR', { shouldValidate: true });
    }
    const currentPeriod = form.getValues('fiscalPeriodId');
    if (!currentPeriod && periods.length > 0) {
      const preferred =
        periods.find((p) => p.status.trim().toUpperCase() === 'OPEN') ?? periods[0];
      setValue('fiscalPeriodId', preferred.id, { shouldValidate: true });
    }
  }, [open, editingEntry, ledgers, periods, form, setValue]);

  const handleLedgerSelect = (nextLedgerId: string) => {
    setValue('ledgerId', nextLedgerId, { shouldValidate: true });
    const matched = ledgers.find((l) => l.id === nextLedgerId);
    if (matched) {
      setValue('financialOrganizationId', matched.financialOrganizationId, {
        shouldValidate: true,
      });
      if (!isEditing && matched.currencyCode) {
        setValue('currencyCode', matched.currencyCode, { shouldValidate: true });
      }
    }
  };

  const mutation = useMutation({
    mutationFn: async (values: JournalFormValues) => {
      const formattedLines = values.lines.map((line, index) => ({
        lineNo: index + 1,
        accountId: line.accountId,
        debitAmount: line.debitAmount,
        creditAmount: line.creditAmount,
        functionalAmount: computeFunctionalAmount(
          line.debitAmount,
          line.creditAmount,
          values.exchangeRate
        ),
        description: cleanOptional(line.description),
      }));

      if (editingEntry) {
        return apiClient<JournalEntryDto>(`/journal-entries/${editingEntry.id}`, {
          method: 'PUT',
          ifMatch: String(editingEntry.rowVersion),
          body: JSON.stringify({
            currencyCode: values.currencyCode,
            exchangeRate: values.exchangeRate,
            sourceDocumentRef: cleanOptional(values.sourceDocumentRef),
            lines: formattedLines,
          }),
        });
      }

      return apiClient<JournalEntryDto>('/journal-entries', {
        method: 'POST',
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify({
          journalNo: values.journalNo.trim(),
          financialOrganizationId: values.financialOrganizationId,
          ledgerId: values.ledgerId,
          fiscalPeriodId: values.fiscalPeriodId,
          postingDate: values.postingDate,
          journalSource: values.journalSource || 'Manual',
          currencyCode: values.currencyCode,
          exchangeRate: values.exchangeRate,
          sourceDocumentRef: cleanOptional(values.sourceDocumentRef),
          lines: formattedLines,
        }),
      });
    },
    onSuccess: (saved) => {
      void queryClient.invalidateQueries({ queryKey: ['journals'] });
      void queryClient.invalidateQueries({ queryKey: ['balances'] });
      void queryClient.invalidateQueries({ queryKey: ['gl-balances'] });
      void queryClient.invalidateQueries({ queryKey: ['dashboard-metrics'] });
      toast.success(
        isEditing
          ? isId
            ? `Draf jurnal ${saved.journalNo} diperbarui.`
            : `Journal draft ${saved.journalNo} updated.`
          : isId
            ? `Draf jurnal ${saved.journalNo} berhasil dibuat.`
            : `Journal draft ${saved.journalNo} created.`
      );
      onSaved?.(saved);
      onOpenChange(false);
    },
    onError: (err) => {
      const applied = applyApiErrorsToForm(err, setError);
      const fallback = isId ? 'Gagal menyimpan entri jurnal.' : 'Failed to save journal entry.';
      const msg = err instanceof Error && err.message ? err.message : fallback;
      setSubmitError(
        applied > 0
          ? `${msg} (${isId ? 'Periksa kolom yang ditandai' : 'Check highlighted fields'})`
          : msg
      );
      showApiError(err, fallback);
    },
  });

  const missingLookups =
    !ledgersQuery.isLoading &&
    !periodsQuery.isLoading &&
    (ledgers.length === 0 || periods.length === 0);

  const linesRootError =
    typeof formState.errors.lines?.message === 'string'
      ? formState.errors.lines.message
      : typeof formState.errors.lines?.root?.message === 'string'
        ? formState.errors.lines.root.message
        : undefined;

  return (
    <AppDialog
      open={open}
      onOpenChange={onOpenChange}
      size="2xl"
      title={
        isEditing
          ? `${isId ? 'Ubah Draf Jurnal' : 'Edit Journal Draft'} — ${editingEntry?.journalNo}`
          : isId
            ? 'Buat Entri Jurnal Double-Entry'
            : 'Create Double-Entry Journal'
      }
      description={
        isId
          ? 'Pilih Ledger dan Periode Fiskal aktif dari CoA Service. Semua nominal dihitung secara presisi desimal tetap.'
          : 'Select live Ledger and Fiscal Period from CoA Service. All amounts use fixed-point decimal arithmetic.'
      }
      footer={
        <div className="flex w-full flex-wrap items-center justify-between gap-3">
          <div className="flex items-center gap-2 text-xs">
            <Scale
              className={`h-4 w-4 ${totals.canSubmit ? 'text-emerald-600' : 'text-rose-600'}`}
              aria-hidden="true"
            />
            <span className="text-slate-600 dark:text-slate-300">
              {isId ? 'Debit:' : 'Debit:'}{' '}
              <strong className="font-money text-slate-900 dark:text-slate-100">
                {formatCurrency(totals.totalDebit, watchedCurrency, locale)}
              </strong>
            </span>
            <span className="text-slate-400">·</span>
            <span className="text-slate-600 dark:text-slate-300">
              {isId ? 'Kredit:' : 'Credit:'}{' '}
              <strong className="font-money text-slate-900 dark:text-slate-100">
                {formatCurrency(totals.totalCredit, watchedCurrency, locale)}
              </strong>
            </span>
            <span
              className={`inline-flex items-center gap-1 rounded-full px-2 py-0.5 font-semibold ${
                totals.canSubmit
                  ? 'bg-emerald-50 text-emerald-700 dark:bg-emerald-950/60 dark:text-emerald-300'
                  : 'bg-rose-50 text-rose-700 dark:bg-rose-950/60 dark:text-rose-300'
              }`}
            >
              {totals.canSubmit ? (
                <>
                  <CheckCircle2 className="h-3.5 w-3.5" aria-hidden="true" />
                  {isId ? 'Seimbang' : 'Balanced'}
                </>
              ) : (
                <>
                  <AlertCircle className="h-3.5 w-3.5" aria-hidden="true" />
                  {isId ? `Selisih ${totals.difference}` : `Diff ${totals.difference}`}
                </>
              )}
            </span>
          </div>

          <div className="flex items-center gap-2">
            <Button
              variant="outline"
              onClick={() => onOpenChange(false)}
              disabled={mutation.isPending}
            >
              {isId ? 'Batal' : 'Cancel'}
            </Button>
            <Button
              type="submit"
              form="journal-entry-form"
              variant="primary"
              isLoading={mutation.isPending}
              disabled={!totals.canSubmit || missingLookups}
            >
              {isEditing
                ? isId
                  ? 'Simpan Perubahan'
                  : 'Save Draft Changes'
                : isId
                  ? 'Simpan sebagai Draf'
                  : 'Save as Draft'}
            </Button>
          </div>
        </div>
      }
    >
      <form
        id="journal-entry-form"
        onSubmit={handleSubmit((vals) => {
          setSubmitError(null);
          mutation.mutate(vals);
        })}
        className="space-y-4"
        noValidate
      >
        {missingLookups ? (
          <div
            role="alert"
            className="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-amber-200 bg-amber-50 p-3 text-xs text-amber-800 dark:border-amber-800/70 dark:bg-amber-950/50 dark:text-amber-300"
          >
            <span>
              {isId
                ? 'Ledger atau Periode Fiskal belum tersedia di backend. Buat terlebih dahulu sebelum mencatat jurnal.'
                : 'Ledgers or Fiscal Periods are not configured yet. Create them before recording journals.'}
            </span>
            <Link
              to={'/coa' as never}
              className="font-semibold underline hover:text-amber-950 dark:hover:text-amber-100"
            >
              {isId ? 'Buka Bagan Akun & Periode →' : 'Go to CoA & Fiscal Periods →'}
            </Link>
          </div>
        ) : null}

        {submitError ? (
          <div
            role="alert"
            className="flex items-start gap-2 rounded-lg border border-rose-200 bg-rose-50 p-3 text-xs text-rose-700 dark:border-rose-800/70 dark:bg-rose-950/50 dark:text-rose-300"
          >
            <AlertCircle className="mt-0.5 h-4 w-4 shrink-0" aria-hidden="true" />
            <span>{submitError}</span>
          </div>
        ) : null}

        <JournalHeaderFields
          control={control}
          register={register}
          errors={formState.errors}
          isEditing={isEditing}
          isId={isId}
          ledgerOptions={ledgerOptions}
          periodOptions={periodOptions}
          currencyOptions={currencyOptions}
          onLedgerSelect={handleLedgerSelect}
        />

        <JournalLinesEditor
          control={control}
          register={register}
          errors={formState.errors}
          fields={fields}
          append={append}
          remove={remove}
          watchedLines={watchedLines}
          watchedCurrency={watchedCurrency}
          watchedExchangeRate={watchedExchangeRate}
          activeCurrencyPrecision={activeCurrencyPrecision}
          accountOptions={accountOptions}
          showNoPostableAccountsWarning={accountsQuery.isSuccess && postableAccounts.length === 0}
          linesRootError={linesRootError}
          totals={totals}
          locale={locale}
          isId={isId}
        />
      </form>
    </AppDialog>
  );
}
