import type { Dispatch, SetStateAction } from 'react';
import {
  Controller,
  type FieldArrayWithId,
  type UseFormReturn,
} from 'react-hook-form';
import { Plus, Sparkles, Trash2 } from 'lucide-react';
import { Button } from '@/components/ui/Button';
import { Combobox, type ComboboxOption } from '@/components/ui/Combobox';
import { FormField } from '@/components/ui/FormField';
import { Input } from '@/components/ui/Input';
import { MoneyInput } from '@/components/ui/MoneyInput';
import { formatCurrency } from '@/lib/decimal';
import type { AppLocale } from '@/types';
import type { ApInvoiceFormValues } from './schemas';

interface ApInvoiceLinesEditorProps {
  form: UseFormReturn<ApInvoiceFormValues>;
  fields: FieldArrayWithId<ApInvoiceFormValues, 'lines', 'id'>[];
  onAppend: () => void;
  onRemove: (index: number) => void;
  accountOptions: ComboboxOption[];
  manualAccountLines: Record<number, boolean>;
  setManualAccountLines: Dispatch<SetStateAction<Record<number, boolean>>>;
  computedLinesSum: string;
  linesBalanced: boolean;
  currencyCode: string;
  locale: AppLocale;
  onMatchLineSum: () => void;
}

export function ApInvoiceLinesEditor({
  form,
  fields,
  onAppend,
  onRemove,
  accountOptions,
  manualAccountLines,
  setManualAccountLines,
  computedLinesSum,
  linesBalanced,
  currencyCode,
  locale,
  onMatchLineSum,
}: ApInvoiceLinesEditorProps) {
  return (
    <div className="rounded-xl border border-slate-200 bg-slate-50/70 p-4">
      <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
        <div>
          <h3 className="text-sm font-semibold text-slate-900">Distribution Lines</h3>
          <p className="text-xs text-slate-500">
            Allocate bill amounts across posting GL accounts. Line sum must match Total Amount.
          </p>
        </div>
        <div className="flex items-center gap-2">
          <span
            className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium tabular-nums ${
              linesBalanced
                ? 'bg-emerald-50 text-emerald-700 ring-1 ring-emerald-200'
                : 'bg-amber-50 text-amber-800 ring-1 ring-amber-200'
            }`}
          >
            Lines: {formatCurrency(computedLinesSum, currencyCode, locale === 'id' ? 'id-ID' : 'en-US')}
          </span>
          <Button
            type="button"
            variant="outline"
            size="xs"
            leftIcon={<Sparkles className="h-3 w-3" />}
            onClick={onMatchLineSum}
          >
            Match Line Sum
          </Button>
          <Button
            type="button"
            variant="outline"
            size="xs"
            leftIcon={<Plus className="h-3.5 w-3.5" />}
            onClick={onAppend}
          >
            Add Line
          </Button>
        </div>
      </div>

      <div className="space-y-3">
        {fields.map((fieldItem, idx) => {
          const useManualAcc = manualAccountLines[idx] ?? accountOptions.length === 0;
          const lineErrors = form.formState.errors.lines?.[idx];
          return (
            <div
              key={fieldItem.id}
              className="grid grid-cols-1 gap-3 rounded-lg border border-slate-200 bg-white p-3 lg:grid-cols-12"
            >
              <div className="lg:col-span-5">
                <FormField
                  label={`Line ${idx + 1} Account`}
                  required
                  error={lineErrors?.accountId?.message}
                >
                  <div className="space-y-1">
                    {!useManualAcc ? (
                      <Controller
                        control={form.control}
                        name={`lines.${idx}.accountId`}
                        render={({ field }) => (
                          <Combobox
                            value={field.value}
                            onValueChange={field.onChange}
                            options={accountOptions}
                            placeholder="Choose GL account..."
                            searchPlaceholder="Search account code or name..."
                            error={Boolean(lineErrors?.accountId)}
                          />
                        )}
                      />
                    ) : (
                      <Input
                        placeholder="Account UUID"
                        className="font-mono text-xs"
                        error={Boolean(lineErrors?.accountId)}
                        {...form.register(`lines.${idx}.accountId`)}
                      />
                    )}
                    {accountOptions.length > 0 && (
                      <button
                        type="button"
                        className="text-[11px] font-medium text-brand-700 hover:underline"
                        onClick={() =>
                          setManualAccountLines((prev) => ({ ...prev, [idx]: !useManualAcc }))
                        }
                      >
                        {useManualAcc ? 'Select from CoA' : 'Enter Account UUID'}
                      </button>
                    )}
                  </div>
                </FormField>
              </div>

              <div className="lg:col-span-3">
                <FormField label="Amount" required error={lineErrors?.amount?.message}>
                  <Controller
                    control={form.control}
                    name={`lines.${idx}.amount`}
                    render={({ field }) => (
                      <MoneyInput
                        value={field.value}
                        onValueChange={field.onChange}
                        currency={currencyCode}
                        error={Boolean(lineErrors?.amount)}
                      />
                    )}
                  />
                </FormField>
              </div>

              <div className="lg:col-span-3">
                <FormField label="Description" required error={lineErrors?.description?.message}>
                  <Input
                    placeholder="Expense description"
                    error={Boolean(lineErrors?.description)}
                    {...form.register(`lines.${idx}.description`)}
                  />
                </FormField>
              </div>

              <div className="flex items-end justify-end lg:col-span-1">
                <Button
                  type="button"
                  variant="ghost"
                  size="icon"
                  aria-label={`Remove line ${idx + 1}`}
                  disabled={fields.length <= 1}
                  onClick={() => onRemove(idx)}
                >
                  <Trash2 className="h-4 w-4 text-slate-400 hover:text-rose-600" />
                </Button>
              </div>
            </div>
          );
        })}
      </div>

      {form.formState.errors.lines?.root?.message && (
        <p className="mt-2 text-xs text-rose-600" role="alert">
          {form.formState.errors.lines.root.message}
        </p>
      )}
    </div>
  );
}
