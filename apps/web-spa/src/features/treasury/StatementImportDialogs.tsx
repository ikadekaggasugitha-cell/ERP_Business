import { useEffect, useMemo, useState } from 'react';
import { Controller, useFieldArray, useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Plus, Trash2 } from 'lucide-react';
import { toast } from 'sonner';
import { AppDialog } from '../../components/ui/AppDialog';
import { Button } from '../../components/ui/Button';
import { Combobox } from '../../components/ui/Combobox';
import { FormField } from '../../components/ui/FormField';
import { Input } from '../../components/ui/Input';
import { MoneyInput } from '../../components/ui/MoneyInput';
import { Switch } from '../../components/ui/Switch';
import { applyApiErrorsToForm } from '../../lib/api';
import { showApiError, todayIso } from '@/lib/feature-utils';
import {
  createBatchStatementLines,
  createSingleStatementLine,
  treasuryQueryKeys,
} from './api';
import { statementLinesFormSchema, type StatementLinesFormValues } from './schemas';
import type { BankAccountDto } from './types';

export interface StatementLinesDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  bankAccounts: BankAccountDto[];
}

export function StatementLinesDialog({
  open,
  onOpenChange,
  bankAccounts,
}: StatementLinesDialogProps) {
  const queryClient = useQueryClient();
  const [batchMode, setBatchMode] = useState(false);

  const bankOptions = useMemo(
    () =>
      bankAccounts.map((b) => ({
        value: b.id,
        label: `${b.code} — ${b.bankName} (${b.currencyCode})`,
        subtitle: b.accountNo,
      })),
    [bankAccounts],
  );

  const form = useForm<StatementLinesFormValues>({
    resolver: zodResolver(statementLinesFormSchema),
    defaultValues: {
      bankAccountId: '',
      lines: [{ statementDate: todayIso(), description: '', amount: '0', externalRef: '' }],
    },
  });

  const { fields, append, remove, replace } = useFieldArray({
    control: form.control,
    name: 'lines',
  });

  useEffect(() => {
    if (!open) return;
    setBatchMode(false);
    form.reset({
      bankAccountId: bankAccounts[0]?.id ?? '',
      lines: [{ statementDate: todayIso(), description: '', amount: '0', externalRef: '' }],
    });
  }, [open, bankAccounts, form]);

  const handleToggleBatchMode = (nextBatch: boolean) => {
    setBatchMode(nextBatch);
    if (!nextBatch && fields.length > 1) {
      const first = form.getValues('lines.0');
      replace([first]);
    } else if (nextBatch && fields.length === 1) {
      append({ statementDate: todayIso(), description: '', amount: '0', externalRef: '' });
    }
  };

  const selectedBankId = form.watch('bankAccountId');
  const activeCurrency =
    bankAccounts.find((b) => b.id === selectedBankId)?.currencyCode || 'IDR';

  const mutation = useMutation({
    mutationFn: async (values: StatementLinesFormValues) => {
      if (!batchMode && values.lines.length === 1) {
        const line = values.lines[0];
        await createSingleStatementLine({
          bankAccountId: values.bankAccountId,
          statementDate: line.statementDate,
          description: line.description,
          amount: line.amount,
          externalRef: line.externalRef,
        });
        return { importedCount: 1 };
      }
      return createBatchStatementLines({
        bankAccountId: values.bankAccountId,
        lines: values.lines,
      });
    },
    onSuccess: async (result) => {
      await queryClient.invalidateQueries({ queryKey: treasuryQueryKeys.statementLinesAll });
      toast.success(
        result.importedCount === 1
          ? 'Bank statement line recorded'
          : `${result.importedCount} bank statement lines imported`,
      );
      onOpenChange(false);
    },
    onError: (err) => {
      applyApiErrorsToForm(err, form.setError);
      showApiError(err, 'Unable to save statement lines');
    },
  });

  return (
    <AppDialog
      open={open}
      onOpenChange={onOpenChange}
      size="2xl"
      title={batchMode ? 'Batch Import Bank Statement Lines' : 'New Bank Statement Line'}
      description="Positive amounts represent inflows/credits; negative amounts represent outflows/debits."
      footer={
        <>
          <Button
            variant="secondary"
            onClick={() => onOpenChange(false)}
            disabled={mutation.isPending}
          >
            Cancel
          </Button>
          <Button type="submit" form="statement-lines-form" isLoading={mutation.isPending}>
            {batchMode ? `Import ${fields.length} Statement Lines` : 'Save Statement Line'}
          </Button>
        </>
      }
    >
      <form
        id="statement-lines-form"
        className="space-y-4"
        onSubmit={form.handleSubmit((values) => mutation.mutate(values))}
        noValidate
      >
        <div className="flex flex-wrap items-end justify-between gap-4">
          <div className="min-w-[260px] flex-1">
            <FormField
              label="Bank Account"
              htmlFor="stmt-bank-id"
              required
              error={form.formState.errors.bankAccountId?.message}
            >
              {bankOptions.length > 0 ? (
                <Controller
                  control={form.control}
                  name="bankAccountId"
                  render={({ field }) => (
                    <Combobox
                      id="stmt-bank-id"
                      value={field.value}
                      onValueChange={field.onChange}
                      options={bankOptions}
                      placeholder="Select bank account..."
                      error={Boolean(form.formState.errors.bankAccountId)}
                    />
                  )}
                />
              ) : (
                <Input
                  id="stmt-bank-id"
                  placeholder="Bank Account UUID"
                  className="font-mono text-xs"
                  error={Boolean(form.formState.errors.bankAccountId)}
                  {...form.register('bankAccountId')}
                />
              )}
            </FormField>
          </div>

          <div className="pb-2">
            <Switch
              checked={batchMode}
              onCheckedChange={handleToggleBatchMode}
              label="Batch multi-line mode"
            />
          </div>
        </div>

        <div className="space-y-3 rounded-xl border border-slate-200 bg-slate-50/70 p-4">
          <div className="flex items-center justify-between">
            <h3 className="text-sm font-semibold text-slate-900">
              Statement Entries ({fields.length})
            </h3>
            {batchMode && (
              <Button
                type="button"
                variant="outline"
                size="xs"
                leftIcon={<Plus className="h-3.5 w-3.5" />}
                onClick={() =>
                  append({ statementDate: todayIso(), description: '', amount: '0', externalRef: '' })
                }
              >
                Add Row
              </Button>
            )}
          </div>

          {fields.map((item, idx) => {
            const lineErr = form.formState.errors.lines?.[idx];
            return (
              <div
                key={item.id}
                className="grid grid-cols-1 gap-3 rounded-lg border border-slate-200 bg-white p-3 lg:grid-cols-12"
              >
                <div className="lg:col-span-3">
                  <FormField label="Statement Date" required error={lineErr?.statementDate?.message}>
                    <Input
                      type="date"
                      error={Boolean(lineErr?.statementDate)}
                      {...form.register(`lines.${idx}.statementDate`)}
                    />
                  </FormField>
                </div>

                <div className="lg:col-span-4">
                  <FormField label="Description" required error={lineErr?.description?.message}>
                    <Input
                      placeholder="Bank transfer / BI-FAST narration"
                      error={Boolean(lineErr?.description)}
                      {...form.register(`lines.${idx}.description`)}
                    />
                  </FormField>
                </div>

                <div className="lg:col-span-2">
                  <FormField label="External Ref" error={lineErr?.externalRef?.message}>
                    <Input
                      placeholder="TRF-001"
                      className="font-mono text-xs"
                      error={Boolean(lineErr?.externalRef)}
                      {...form.register(`lines.${idx}.externalRef`)}
                    />
                  </FormField>
                </div>

                <div className={batchMode ? 'lg:col-span-2' : 'lg:col-span-3'}>
                  <FormField
                    label="Signed Amount"
                    required
                    error={lineErr?.amount?.message}
                  >
                    <Controller
                      control={form.control}
                      name={`lines.${idx}.amount`}
                      render={({ field }) => (
                        <MoneyInput
                          value={field.value}
                          onValueChange={field.onChange}
                          currency={activeCurrency}
                          allowNegative
                          error={Boolean(lineErr?.amount)}
                        />
                      )}
                    />
                  </FormField>
                </div>

                {batchMode && (
                  <div className="flex items-end justify-end lg:col-span-1">
                    <Button
                      type="button"
                      variant="ghost"
                      size="icon"
                      aria-label={`Remove statement line ${idx + 1}`}
                      disabled={fields.length <= 1}
                      onClick={() => remove(idx)}
                    >
                      <Trash2 className="h-4 w-4 text-slate-400 hover:text-rose-600" />
                    </Button>
                  </div>
                )}
              </div>
            );
          })}
        </div>
      </form>
    </AppDialog>
  );
}
