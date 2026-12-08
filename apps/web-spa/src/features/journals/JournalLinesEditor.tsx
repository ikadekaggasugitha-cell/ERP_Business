import { AlertCircle, CheckCircle2, Plus, Trash2 } from 'lucide-react';
import {
  Controller,
  type Control,
  type FieldArrayWithId,
  type FieldErrors,
  type UseFieldArrayAppend,
  type UseFieldArrayRemove,
  type UseFormRegister,
} from 'react-hook-form';
import { Button } from '../../components/ui/Button';
import { Combobox, type ComboboxOption } from '../../components/ui/Combobox';
import { FormField } from '../../components/ui/FormField';
import { Input } from '../../components/ui/Input';
import { MoneyInput } from '../../components/ui/MoneyInput';
import { formatCurrency } from '@/lib/decimal';
import type { AppLocale } from '../../types';
import {
  computeFunctionalAmount,
  type JournalFormValues,
  type JournalTotalsSummary,
} from './journals-types';

export interface JournalLinesEditorProps {
  control: Control<JournalFormValues>;
  register: UseFormRegister<JournalFormValues>;
  errors: FieldErrors<JournalFormValues>;
  fields: FieldArrayWithId<JournalFormValues, 'lines', 'id'>[];
  append: UseFieldArrayAppend<JournalFormValues, 'lines'>;
  remove: UseFieldArrayRemove;
  watchedLines: JournalFormValues['lines'] | undefined;
  watchedCurrency: string;
  watchedExchangeRate: string;
  activeCurrencyPrecision: number;
  accountOptions: ComboboxOption[];
  profitCenterOptions?: ComboboxOption[];
  businessPartnerOptions?: ComboboxOption[];
  showNoPostableAccountsWarning: boolean;
  linesRootError?: string;
  totals: JournalTotalsSummary;
  locale: AppLocale;
  isId: boolean;
}

export function JournalLinesEditor({
  control,
  register,
  errors,
  fields,
  append,
  remove,
  watchedLines,
  watchedCurrency,
  watchedExchangeRate,
  activeCurrencyPrecision,
  accountOptions,
  profitCenterOptions = [],
  businessPartnerOptions = [],
  showNoPostableAccountsWarning,
  linesRootError,
  totals,
  locale,
  isId,
}: JournalLinesEditorProps) {
  return (
    <>
      <section className="space-y-3 rounded-xl border border-border bg-surface-alt/70 p-3.5">
        <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex items-center gap-2">
            <h3 className="text-xs font-bold text-ink">
              {isId ? 'Baris Entri Jurnal' : 'Journal Entry Lines'}
            </h3>
            <span className="inline-flex items-center rounded-md border border-border bg-surface px-2 py-0.5 text-xs font-semibold text-ink-2">
              {fields.length} {isId ? 'Baris' : 'Lines'}
            </span>
            {showNoPostableAccountsWarning ? (
              <p className="text-xs text-amber-600 dark:text-amber-400">
                {isId
                  ? 'Tidak ada akun dengan allowPosting=true ditemukan di Bagan Akun.'
                  : 'No postable accounts (allowPosting=true) found in Chart of Accounts.'}
              </p>
            ) : null}
          </div>
          <Button
                    type="button"
            variant="outline"
            size="xs"
            leftIcon={<Plus className="h-3.5 w-3.5" />}
            onClick={() =>
              append({
                accountId: '',
                debitAmount: '0.00',
                creditAmount: '0.00',
                profitCenterId: '',
                businessPartnerId: '',
                description: '',
              })
            }
          >
            {isId ? 'Tambah Baris' : 'Add Line'}
          </Button>
        </div>

        {linesRootError ? (
          <p role="alert" className="text-xs font-medium text-rose-600 dark:text-rose-400">
            {linesRootError}
          </p>
        ) : null}

        <div className="space-y-2">
          {fields.map((fieldItem, index) => {
            const lineErrors = errors.lines?.[index];
            const lineVal = watchedLines?.[index];
            const lineFunctional = computeFunctionalAmount(
              lineVal?.debitAmount || '0',
              lineVal?.creditAmount || '0',
              watchedExchangeRate
            );
            return (
              <div
                key={fieldItem.id}
                className="grid grid-cols-1 gap-2.5 rounded-xl border border-border bg-surface p-3 shadow-[var(--shadow-card)] sm:grid-cols-12 sm:items-start"
              >
                <div className="sm:col-span-4">
                  <FormField
                    label={index === 0 ? (isId ? 'Akun GL' : 'GL Account') : undefined}
                    htmlFor={`journal-line-account-${index}`}
                    error={lineErrors?.accountId?.message}
                  >
                    <Controller
                      control={control}
                      name={`lines.${index}.accountId`}
                      render={({ field }) => (
                        <Combobox
                          id={`journal-line-account-${index}`}
                          value={field.value}
                          onValueChange={field.onChange}
                          options={accountOptions}
                          error={Boolean(lineErrors?.accountId)}
                          placeholder={isId ? `Akun Baris #${index + 1}` : `Account #${index + 1}`}
                        />
                      )}
                    />
                  </FormField>
                </div>

                <div className="sm:col-span-3">
                  <FormField
                    label={index === 0 ? (isId ? 'Debit' : 'Debit') : undefined}
                    error={lineErrors?.debitAmount?.message}
                  >
                    <Controller
                      control={control}
                      name={`lines.${index}.debitAmount`}
                      render={({ field }) => (
                        <MoneyInput
                          aria-label={`${isId ? 'Debit Baris' : 'Line Debit'} ${index + 1}`}
                          currency={watchedCurrency}
                          precision={activeCurrencyPrecision}
                          value={field.value}
                          onValueChange={field.onChange}
                          error={Boolean(lineErrors?.debitAmount)}
                        />
                      )}
                    />
                  </FormField>
                </div>

                <div className="sm:col-span-3">
                  <FormField
                    label={index === 0 ? (isId ? 'Kredit' : 'Credit') : undefined}
                    error={lineErrors?.creditAmount?.message}
                  >
                    <Controller
                      control={control}
                      name={`lines.${index}.creditAmount`}
                      render={({ field }) => (
                        <MoneyInput
                          aria-label={`${isId ? 'Kredit Baris' : 'Line Credit'} ${index + 1}`}
                          currency={watchedCurrency}
                          precision={activeCurrencyPrecision}
                          value={field.value}
                          onValueChange={field.onChange}
                          error={Boolean(lineErrors?.creditAmount)}
                        />
                      )}
                    />
                  </FormField>
                </div>

                <div className="flex items-end gap-1.5 sm:col-span-2">
                  <div className="flex-1 min-w-0">
                    <FormField label={index === 0 ? (isId ? 'Catatan' : 'Memo') : undefined}>
                      <Input
                        aria-label={`${isId ? 'Catatan Baris' : 'Line Memo'} ${index + 1}`}
                        placeholder={isId ? 'Opsional' : 'Optional'}
                        {...register(`lines.${index}.description`)}
                      />
                    </FormField>
                    <p className="mt-1 text-right font-mono text-xs text-ink-muted truncate">
                      ≈ {formatCurrency(lineFunctional, 'IDR', locale)}
                    </p>
                  </div>
                  <Button
            type="button"
                    variant="ghost"
                    size="icon"
                    disabled={fields.length <= 2}
                    aria-label={`${isId ? 'Hapus baris' : 'Remove line'} ${index + 1}`}
                    onClick={() => remove(index)}
                    className="text-ink-muted hover:bg-rose-50 hover:text-rose-600 dark:hover:bg-rose-950/50"
                  >
                    <Trash2 className="h-4 w-4" aria-hidden="true" />
                  </Button>
                </div>

                {(profitCenterOptions.length > 0 || businessPartnerOptions.length > 0) ? (
                  <div className="grid grid-cols-1 gap-2 border-t border-border-subtle pt-2 sm:col-span-12 sm:grid-cols-2">
                    <FormField
                      label={isId ? 'Profit Center (Opsional)' : 'Profit Center (Optional)'}
                      htmlFor={`journal-line-pc-${index}`}
                    >
                      <Controller
                        control={control}
                        name={`lines.${index}.profitCenterId`}
                        render={({ field }) => (
                          <Combobox
                            id={`journal-line-pc-${index}`}
                            value={field.value ?? ''}
                            onValueChange={field.onChange}
                            options={profitCenterOptions}
                            placeholder={isId ? '— Profit Center —' : '— Profit Center —'}
                          />
                        )}
                      />
                    </FormField>

                    <FormField
                      label={isId ? 'Business Partner (Opsional)' : 'Business Partner (Optional)'}
                      htmlFor={`journal-line-bp-${index}`}
                    >
                      <Controller
                        control={control}
                        name={`lines.${index}.businessPartnerId`}
                        render={({ field }) => (
                          <Combobox
                            id={`journal-line-bp-${index}`}
                            value={field.value ?? ''}
                            onValueChange={field.onChange}
                            options={businessPartnerOptions}
                            placeholder={isId ? '— Business Partner —' : '— Business Partner —'}
                          />
                        )}
                      />
                    </FormField>
                  </div>
                ) : null}
              </div>
            );
          })}
        </div>
      </section>

      <div
        role="status"
        className={`flex flex-wrap items-center justify-between gap-2 rounded-xl border px-3.5 py-2.5 text-xs ${
          totals.canSubmit
            ? 'border-emerald-200 bg-emerald-50 text-emerald-800 dark:border-emerald-800/70 dark:bg-emerald-950/40 dark:text-emerald-200'
            : totals.isPositive
              ? 'border-rose-200 bg-rose-50 text-rose-800 dark:border-rose-800/70 dark:bg-rose-950/40 dark:text-rose-200'
              : 'border-border bg-surface-alt text-ink-2'
        }`}
      >
          <div className="flex items-center gap-2">
          {totals.canSubmit ? (
            <CheckCircle2 className="h-4 w-4 text-emerald-600 dark:text-emerald-400 shrink-0" aria-hidden="true" />
          ) : (
            <AlertCircle
              className={`h-4 w-4 shrink-0 ${totals.isPositive ? 'text-rose-600 dark:text-rose-400' : 'text-ink-muted'}`}
              aria-hidden="true"
            />
          )}
          <span className="font-medium">
            {totals.canSubmit
              ? isId
                ? 'Validasi keseimbangan lolos: Total Debit = Total Kredit (selisih 0,00).'
                : 'Balance check passed: Total Debit = Total Credit (difference 0.00).'
              : totals.isPositive
                ? isId
                  ? `Entri belum seimbang (Selisih ${formatCurrency(totals.difference, watchedCurrency, locale)}).`
                  : `Entry out of balance (Diff ${formatCurrency(totals.difference, watchedCurrency, locale)}).`
                : isId
                  ? 'Lengkapi nominal debit dan kredit yang seimbang pada minimal 2 baris.'
                  : 'Enter balanced debit and credit amounts across at least 2 lines.'}
          </span>
        </div>
        <span className="font-mono text-xs font-semibold">
          {totals.canSubmit ? 'Fixed-Point Verified' : 'ADR-014 Decimal'}
        </span>
      </div>
    </>
  );
}
