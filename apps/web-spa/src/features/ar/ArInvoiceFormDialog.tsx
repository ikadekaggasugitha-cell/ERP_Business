import { useEffect, useMemo, useState } from 'react';
import { Controller, useFieldArray, useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import { AppDialog } from '@/components/ui/AppDialog';
import { Button } from '@/components/ui/Button';
import { Combobox } from '@/components/ui/Combobox';
import { FormField } from '@/components/ui/FormField';
import { Input } from '@/components/ui/Input';
import { MoneyInput } from '@/components/ui/MoneyInput';
import { Select } from '@/components/ui/Select';
import { applyApiErrorsToForm } from '@/lib/api';
import { Decimal } from '@/lib/decimal';
import { addDaysIso, cleanOptional, showApiError, todayIso } from '@/lib/feature-utils';
import { useUiStore } from '@/store/ui-store';
import { arQueryKeys, createCustomerInvoice } from './api';
import { ArInvoiceLinesEditor } from './ArInvoiceLinesEditor';
import {
  arInvoiceFormSchema,
  computeArLinesTotal,
  type ArInvoiceFormValues,
} from './schemas';
import type { ArAccountLookupDto, ArCurrencyLookupDto, ArPartyLookupDto } from './types';

interface ArInvoiceFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  customers: ArPartyLookupDto[];
  accounts: ArAccountLookupDto[];
  currencies: ArCurrencyLookupDto[];
}

const DEFAULT_CURRENCIES = ['IDR', 'USD', 'EUR', 'SGD'];

export function ArInvoiceFormDialog({
  open,
  onOpenChange,
  customers,
  accounts,
  currencies,
}: ArInvoiceFormDialogProps) {
  const queryClient = useQueryClient();
  const locale = useUiStore((s) => s.locale);
  const [manualCustomerUuid, setManualCustomerUuid] = useState(false);
  const [manualAccountLines, setManualAccountLines] = useState<Record<number, boolean>>({});

  const customerOptions = useMemo(
    () =>
      customers
        .filter((p) => p.partyType === 'customer' || p.partyType === 'both' || !p.partyType)
        .map((p) => ({
          value: p.id,
          label: p.name,
          subtitle: `${p.code}${p.taxId ? ` · NPWP ${p.taxId}` : ''}`,
          keywords: [p.code, p.name, p.taxId ?? ''],
        })),
    [customers],
  );

  const accountOptions = useMemo(
    () =>
      accounts
        .filter((a) => a.allowPosting !== false)
        .map((a) => ({
          value: a.id,
          label: `${a.code} — ${a.name}`,
          subtitle: a.accountType,
          keywords: [a.code, a.name, a.accountType],
        })),
    [accounts],
  );

  const currencyOptions = useMemo(
    () =>
      currencies.length > 0
        ? currencies.map((c) => ({ value: c.code, label: `${c.code} — ${c.name}` }))
        : DEFAULT_CURRENCIES.map((code) => ({ value: code, label: code })),
    [currencies],
  );

  const form = useForm<ArInvoiceFormValues>({
    resolver: zodResolver(arInvoiceFormSchema),
    defaultValues: {
      invoiceNo: '',
      customerId: '',
      invoiceDate: todayIso(),
      dueDate: addDaysIso(30),
      currencyCode: 'IDR',
      totalAmount: '0',
      taxAmount: '0',
      salesOrderRef: '',
      lines: [{ accountId: '', amount: '0', description: '' }],
    },
  });

  const { fields, append, remove } = useFieldArray({
    control: form.control,
    name: 'lines',
  });

  useEffect(() => {
    if (!open) return;
    setManualCustomerUuid(customerOptions.length === 0);
    setManualAccountLines({});
    form.reset({
      invoiceNo: `INV-${new Date().getFullYear()}-${String(Date.now()).slice(-4)}`,
      customerId: '',
      invoiceDate: todayIso(),
      dueDate: addDaysIso(30),
      currencyCode: 'IDR',
      totalAmount: '0',
      taxAmount: '0',
      salesOrderRef: '',
      lines: [{ accountId: '', amount: '0', description: '' }],
    });
  }, [open, form, customerOptions.length]);

  const watchedLines = form.watch('lines');
  const watchedTotal = form.watch('totalAmount');
  const watchedCurrency = form.watch('currencyCode') || 'IDR';
  const computedLinesSum = computeArLinesTotal(watchedLines || []);

  // `form.watch('lines')` mutates in place, so compute balance directly per render.
  const linesBalanced = new Decimal(watchedTotal || '0').equals(
    new Decimal(computedLinesSum || '0'),
  );

  const mutation = useMutation({
    mutationFn: (values: ArInvoiceFormValues) =>
      createCustomerInvoice({
        invoiceNo: values.invoiceNo.trim(),
        customerId: values.customerId.trim(),
        invoiceDate: values.invoiceDate,
        dueDate: values.dueDate,
        currencyCode: values.currencyCode,
        totalAmount: values.totalAmount.trim(),
        taxAmount: cleanOptional(values.taxAmount),
        salesOrderRef: cleanOptional(values.salesOrderRef),
        lines: values.lines.map((line, index) => ({
          lineNo: index + 1,
          accountId: line.accountId.trim(),
          amount: line.amount.trim(),
          description: line.description.trim(),
        })),
      }),
    onSuccess: async (created) => {
      await queryClient.invalidateQueries({ queryKey: arQueryKeys.all });
      toast.success(`Customer invoice ${created.invoiceNo} issued`);
      onOpenChange(false);
    },
    onError: (err) => {
      applyApiErrorsToForm(err, form.setError);
      showApiError(err, 'Unable to issue customer invoice');
    },
  });

  const handleMatchLineSum = () => {
    form.setValue('totalAmount', computedLinesSum, { shouldValidate: true, shouldDirty: true });
  };

  return (
    <AppDialog
      open={open}
      onOpenChange={onOpenChange}
      size="2xl"
      title="Issue Customer Invoice"
      description="Create an Accounts Receivable billing document and emit receivable posting."
      footer={
        <>
          <Button
            variant="secondary"
            onClick={() => onOpenChange(false)}
            disabled={mutation.isPending}
          >
            Cancel
          </Button>
          <Button type="submit" form="ar-invoice-form" isLoading={mutation.isPending}>
            Issue Customer Invoice
          </Button>
        </>
      }
    >
      <form
        id="ar-invoice-form"
        className="space-y-5"
        onSubmit={form.handleSubmit((values) => mutation.mutate(values))}
        noValidate
      >
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
          <FormField
            label="Invoice Number"
            htmlFor="ar-invoice-no"
            required
            error={form.formState.errors.invoiceNo?.message}
          >
            <Input
              id="ar-invoice-no"
              placeholder="INV-2026-0001"
              error={Boolean(form.formState.errors.invoiceNo)}
              {...form.register('invoiceNo')}
            />
          </FormField>

          <FormField
            label="Invoice Date"
            htmlFor="ar-invoice-date"
            required
            error={form.formState.errors.invoiceDate?.message}
          >
            <Input
              id="ar-invoice-date"
              type="date"
              error={Boolean(form.formState.errors.invoiceDate)}
              {...form.register('invoiceDate')}
            />
          </FormField>

          <FormField
            label="Due Date"
            htmlFor="ar-due-date"
            required
            error={form.formState.errors.dueDate?.message}
          >
            <Input
              id="ar-due-date"
              type="date"
              error={Boolean(form.formState.errors.dueDate)}
              {...form.register('dueDate')}
            />
          </FormField>
        </div>

        <div className="grid grid-cols-1 gap-4 lg:grid-cols-12">
          <div className="lg:col-span-6">
            <FormField
              label="Customer"
              htmlFor="ar-customer-id"
              required
              error={form.formState.errors.customerId?.message}
              hint={
                customerOptions.length === 0
                  ? 'Enter Customer UUID (Masterdata lookup unavailable or empty)'
                  : undefined
              }
            >
              <div className="space-y-1.5">
                {!manualCustomerUuid && customerOptions.length > 0 ? (
                  <Controller
                    control={form.control}
                    name="customerId"
                    render={({ field }) => (
                      <Combobox
                        id="ar-customer-id"
                        value={field.value}
                        onValueChange={field.onChange}
                        options={customerOptions}
                        placeholder="Select customer..."
                        searchPlaceholder="Search customer name, code, NPWP..."
                        error={Boolean(form.formState.errors.customerId)}
                      />
                    )}
                  />
                ) : (
                  <Input
                    id="ar-customer-id"
                    placeholder="00000000-0000-0000-0000-000000000000"
                    className="font-mono text-xs"
                    error={Boolean(form.formState.errors.customerId)}
                    {...form.register('customerId')}
                  />
                )}
                {customerOptions.length > 0 && (
                  <button
                    type="button"
                    className="text-xs font-medium text-brand-700 hover:underline"
                    onClick={() => setManualCustomerUuid((prev) => !prev)}
                  >
                    {manualCustomerUuid
                      ? 'Use customer directory selector'
                      : 'Enter Customer UUID manually'}
                  </button>
                )}
              </div>
            </FormField>
          </div>

          <div className="lg:col-span-3">
            <FormField
              label="Currency"
              htmlFor="ar-currency-code"
              required
              error={form.formState.errors.currencyCode?.message}
            >
              <Controller
                control={form.control}
                name="currencyCode"
                render={({ field }) => (
                  <Select
                    id="ar-currency-code"
                    value={field.value}
                    onValueChange={field.onChange}
                    options={currencyOptions}
                    error={Boolean(form.formState.errors.currencyCode)}
                  />
                )}
              />
            </FormField>
          </div>

          <div className="lg:col-span-3">
            <FormField
              label="Sales Order Ref"
              htmlFor="ar-so-ref"
              error={form.formState.errors.salesOrderRef?.message}
            >
              <Input
                id="ar-so-ref"
                placeholder="SO-2026-088"
                error={Boolean(form.formState.errors.salesOrderRef)}
                {...form.register('salesOrderRef')}
              />
            </FormField>
          </div>
        </div>

        <ArInvoiceLinesEditor
          form={form}
          fields={fields}
          onAppend={() => append({ accountId: '', amount: '0', description: '' })}
          onRemove={remove}
          accountOptions={accountOptions}
          manualAccountLines={manualAccountLines}
          setManualAccountLines={setManualAccountLines}
          computedLinesSum={computedLinesSum}
          linesBalanced={linesBalanced}
          currencyCode={watchedCurrency}
          locale={locale}
          onMatchLineSum={handleMatchLineSum}
        />

        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <FormField
            label="Included Tax Amount (Optional)"
            htmlFor="ar-tax-amount"
            error={form.formState.errors.taxAmount?.message}
          >
            <Controller
              control={form.control}
              name="taxAmount"
              render={({ field }) => (
                <MoneyInput
                  id="ar-tax-amount"
                  value={field.value ?? '0'}
                  onValueChange={field.onChange}
                  currency={watchedCurrency}
                  error={Boolean(form.formState.errors.taxAmount)}
                />
              )}
            />
          </FormField>

          <FormField
            label="Total Invoice Amount"
            htmlFor="ar-total-amount"
            required
            error={form.formState.errors.totalAmount?.message}
          >
            <Controller
              control={form.control}
              name="totalAmount"
              render={({ field }) => (
                <MoneyInput
                  id="ar-total-amount"
                  value={field.value}
                  onValueChange={field.onChange}
                  currency={watchedCurrency}
                  error={Boolean(form.formState.errors.totalAmount)}
                />
              )}
            />
          </FormField>
        </div>
      </form>
    </AppDialog>
  );
}
