import { useEffect, useMemo, useState } from 'react';
import { Controller, useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import { AppDialog } from '@/components/ui/AppDialog';
import { Button } from '@/components/ui/Button';
import { Combobox } from '@/components/ui/Combobox';
import { FormField } from '@/components/ui/FormField';
import { Input } from '@/components/ui/Input';
import { MoneyInput } from '@/components/ui/MoneyInput';
import { Switch } from '@/components/ui/Switch';
import { applyApiErrorsToForm } from '@/lib/api';
import { formatCurrency } from '@/lib/decimal';
import { indexById, showApiError } from '@/lib/feature-utils';
import { useUiStore } from '@/store/ui-store';
import { createTaxInvoice, taxQueryKeys } from './api';
import {
  computeTaxPreview,
  taxInvoiceFormSchema,
  type TaxInvoiceFormValues,
} from './schemas';
import type { TaxCodeDto } from './types';

interface CreateTaxInvoiceDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  taxCodes: TaxCodeDto[];
}

export function CreateTaxInvoiceDialog({
  open,
  onOpenChange,
  taxCodes,
}: CreateTaxInvoiceDialogProps) {
  const queryClient = useQueryClient();
  const locale = useUiStore((s) => s.locale);
  const [manualCodeUuid, setManualCodeUuid] = useState(false);
  const [overrideTaxAmount, setOverrideTaxAmount] = useState(false);

  const taxCodeOptions = useMemo(
    () =>
      taxCodes.map((code) => ({
        value: code.id,
        label: `${code.code} (${code.rate}%)`,
        subtitle: code.taxType,
        keywords: [code.code, code.taxType, code.rate],
      })),
    [taxCodes],
  );

  const taxCodeById = useMemo(() => indexById(taxCodes), [taxCodes]);

  const form = useForm<TaxInvoiceFormValues>({
    resolver: zodResolver(taxInvoiceFormSchema),
    defaultValues: {
      sourceDocumentRef: '',
      taxCodeId: '',
      baseAmount: '0',
      taxAmount: '',
      efakturNo: '',
    },
  });

  useEffect(() => {
    if (!open) return;
    setManualCodeUuid(taxCodes.length === 0);
    setOverrideTaxAmount(false);
    form.reset({
      sourceDocumentRef: '',
      taxCodeId: taxCodes[0]?.id ?? '',
      baseAmount: '0',
      taxAmount: '',
      efakturNo: '',
    });
  }, [open, taxCodes, form]);

  const watchedBase = form.watch('baseAmount');
  const watchedTaxCodeId = form.watch('taxCodeId');
  const selectedCode = taxCodeById.get(watchedTaxCodeId);
  const previewTax = useMemo(
    () => computeTaxPreview(watchedBase, selectedCode?.rate ?? '0'),
    [watchedBase, selectedCode],
  );

  const mutation = useMutation({
    mutationFn: (values: TaxInvoiceFormValues) =>
      createTaxInvoice({
        sourceDocumentRef: values.sourceDocumentRef,
        taxCodeId: values.taxCodeId,
        baseAmount: values.baseAmount,
        taxAmount: overrideTaxAmount ? values.taxAmount : undefined,
        efakturNo: values.efakturNo,
      }),
    onSuccess: async (created) => {
      await queryClient.invalidateQueries({ queryKey: taxQueryKeys.invoicesAll });
      toast.success(`Tax invoice for ${created.sourceDocumentRef} created`);
      onOpenChange(false);
    },
    onError: (err) => {
      applyApiErrorsToForm(err, form.setError);
      showApiError(err, 'Unable to create tax invoice');
    },
  });

  return (
    <AppDialog
      open={open}
      onOpenChange={onOpenChange}
      size="lg"
      title="New e-Faktur / Tax Invoice"
      description="Register PPN or PPh tax base and tax calculation against a source document."
      footer={
        <>
          <Button
            variant="secondary"
            onClick={() => onOpenChange(false)}
            disabled={mutation.isPending}
          >
            Cancel
          </Button>
          <Button type="submit" form="create-tax-invoice-form" isLoading={mutation.isPending}>
            Create Tax Invoice
          </Button>
        </>
      }
    >
      <form
        id="create-tax-invoice-form"
        className="space-y-4"
        onSubmit={form.handleSubmit((values) => mutation.mutate(values))}
        noValidate
      >
        <FormField
          label="Source Document Ref"
          htmlFor="tax-source-ref"
          required
          error={form.formState.errors.sourceDocumentRef?.message}
        >
          <Input
            id="tax-source-ref"
            placeholder="INV-2026-0001 or BILL-2026-0014"
            error={Boolean(form.formState.errors.sourceDocumentRef)}
            {...form.register('sourceDocumentRef')}
          />
        </FormField>

        <FormField
          label="Tax Code"
          htmlFor="tax-code-select"
          required
          error={form.formState.errors.taxCodeId?.message}
          hint={
            taxCodes.length === 0
              ? 'Create a Tax Code first or enter UUID manually'
              : undefined
          }
        >
          <div className="space-y-1.5">
            {!manualCodeUuid && taxCodeOptions.length > 0 ? (
              <Controller
                control={form.control}
                name="taxCodeId"
                render={({ field }) => (
                  <Combobox
                    id="tax-code-select"
                    value={field.value}
                    onValueChange={field.onChange}
                    options={taxCodeOptions}
                    placeholder="Select tax code..."
                    searchPlaceholder="Search tax code or type..."
                    error={Boolean(form.formState.errors.taxCodeId)}
                  />
                )}
              />
            ) : (
              <Input
                id="tax-code-select"
                placeholder="Tax Code UUID"
                className="font-mono text-xs"
                error={Boolean(form.formState.errors.taxCodeId)}
                {...form.register('taxCodeId')}
              />
            )}
            {taxCodes.length > 0 && (
              <button
                type="button"
                className="text-xs font-medium text-brand-700 hover:underline"
                onClick={() => setManualCodeUuid((prev) => !prev)}
              >
                {manualCodeUuid ? 'Use tax code list' : 'Enter Tax Code UUID manually'}
              </button>
            )}
          </div>
        </FormField>

        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <FormField
            label="DPP / Base Amount"
            htmlFor="tax-base-amount"
            required
            error={form.formState.errors.baseAmount?.message}
          >
            <Controller
              control={form.control}
              name="baseAmount"
              render={({ field }) => (
                <MoneyInput
                  id="tax-base-amount"
                  value={field.value}
                  onValueChange={field.onChange}
                  currency="IDR"
                  error={Boolean(form.formState.errors.baseAmount)}
                />
              )}
            />
          </FormField>

          <FormField
            label="e-Faktur NSFP (Optional)"
            htmlFor="tax-efaktur-no"
            error={form.formState.errors.efakturNo?.message}
          >
            <Input
              id="tax-efaktur-no"
              placeholder="010.002-26.00000001"
              className="font-mono text-xs"
              error={Boolean(form.formState.errors.efakturNo)}
              {...form.register('efakturNo')}
            />
          </FormField>
        </div>

        <div className="space-y-3 rounded-xl border border-slate-200 bg-slate-50 p-4">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div>
              <p className="text-xs font-semibold text-slate-700">
                Estimated Tax ({selectedCode ? `${selectedCode.rate}%` : '—'})
              </p>
              <p className="font-mono text-sm font-bold text-slate-900 tabular-nums">
                {formatCurrency(previewTax, 'IDR', locale === 'id' ? 'id-ID' : 'en-US')}
              </p>
            </div>
            <Switch
              checked={overrideTaxAmount}
              onCheckedChange={setOverrideTaxAmount}
              label="Override calculated tax"
            />
          </div>

          {overrideTaxAmount && (
            <FormField
              label="Custom Tax Amount"
              htmlFor="tax-custom-amount"
              error={form.formState.errors.taxAmount?.message}
            >
              <Controller
                control={form.control}
                name="taxAmount"
                render={({ field }) => (
                  <MoneyInput
                    id="tax-custom-amount"
                    value={field.value || '0'}
                    onValueChange={field.onChange}
                    currency="IDR"
                    error={Boolean(form.formState.errors.taxAmount)}
                  />
                )}
              />
            </FormField>
          )}
        </div>
      </form>
    </AppDialog>
  );
}
