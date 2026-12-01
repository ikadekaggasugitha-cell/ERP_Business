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
import { apQueryKeys, createVendorInvoice, updateVendorInvoice } from './api';
import { ApInvoiceLinesEditor } from './ApInvoiceLinesEditor';
import {
  apInvoiceFormSchema,
  computeLinesTotal,
  type ApInvoiceFormValues,
} from './schemas';
import type {
  CoaAccountLookupDto,
  CurrencyLookupDto,
  PartyLookupDto,
  VendorInvoiceDto,
} from './types';

interface ApInvoiceFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  editingInvoice: VendorInvoiceDto | null;
  vendors: PartyLookupDto[];
  accounts: CoaAccountLookupDto[];
  currencies: CurrencyLookupDto[];
}

const DEFAULT_CURRENCY_CODES = ['IDR', 'USD', 'EUR', 'SGD'];

export function ApInvoiceFormDialog({
  open,
  onOpenChange,
  editingInvoice,
  vendors,
  accounts,
  currencies,
}: ApInvoiceFormDialogProps) {
  const queryClient = useQueryClient();
  const locale = useUiStore((s) => s.locale);
  const isEdit = Boolean(editingInvoice);
  const [manualVendorUuid, setManualVendorUuid] = useState(false);
  const [manualAccountLines, setManualAccountLines] = useState<Record<number, boolean>>({});

  const vendorOptions = useMemo(
    () =>
      vendors
        .filter((p) => p.partyType === 'vendor' || p.partyType === 'both' || !p.partyType)
        .map((p) => ({
          value: p.id,
          label: p.name,
          subtitle: `${p.code}${p.taxId ? ` · NPWP ${p.taxId}` : ''}`,
          keywords: [p.code, p.name, p.taxId ?? ''],
        })),
    [vendors],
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
        : DEFAULT_CURRENCY_CODES.map((code) => ({ value: code, label: code })),
    [currencies],
  );

  const form = useForm<ApInvoiceFormValues>({
    resolver: zodResolver(apInvoiceFormSchema),
    defaultValues: {
      invoiceNo: '',
      vendorId: '',
      invoiceDate: todayIso(),
      dueDate: addDaysIso(30),
      currencyCode: 'IDR',
      totalAmount: '0',
      goodsReceiptRef: '',
      lines: [{ accountId: '', amount: '0', description: '' }],
    },
  });

  const { fields, append, remove } = useFieldArray({
    control: form.control,
    name: 'lines',
  });

  useEffect(() => {
    if (!open) return;
    setManualVendorUuid(vendorOptions.length === 0);
    setManualAccountLines({});

    if (editingInvoice) {
      form.reset({
        invoiceNo: editingInvoice.invoiceNo,
        vendorId: editingInvoice.vendorId,
        invoiceDate: editingInvoice.invoiceDate.slice(0, 10),
        dueDate: editingInvoice.dueDate.slice(0, 10),
        currencyCode: editingInvoice.currencyCode || 'IDR',
        totalAmount: editingInvoice.totalAmount,
        goodsReceiptRef: editingInvoice.goodsReceiptRef ?? '',
        lines:
          editingInvoice.lines && editingInvoice.lines.length > 0
            ? editingInvoice.lines.map((line) => ({
                accountId: line.accountId,
                amount: line.amount,
                description: line.description,
              }))
            : [{ accountId: '', amount: editingInvoice.totalAmount, description: 'Vendor payable' }],
      });
    } else {
      form.reset({
        invoiceNo: `BILL-${new Date().getFullYear()}-${String(Date.now()).slice(-4)}`,
        vendorId: '',
        invoiceDate: todayIso(),
        dueDate: addDaysIso(30),
        currencyCode: 'IDR',
        totalAmount: '0',
        goodsReceiptRef: '',
        lines: [{ accountId: '', amount: '0', description: '' }],
      });
    }
  }, [open, editingInvoice, form, vendorOptions.length]);

  const watchedLines = form.watch('lines');
  const watchedTotal = form.watch('totalAmount');
  const watchedCurrency = form.watch('currencyCode') || 'IDR';
  const computedLinesSum = computeLinesTotal(watchedLines || []);

  // `form.watch('lines')` mutates in place, so compute balance directly per render.
  const linesBalanced = new Decimal(watchedTotal || '0').equals(
    new Decimal(computedLinesSum || '0'),
  );

  const mutation = useMutation({
    mutationFn: async (values: ApInvoiceFormValues) => {
      const normalizedLines = values.lines.map((line, index) => ({
        lineNo: index + 1,
        accountId: line.accountId.trim(),
        amount: line.amount.trim(),
        description: line.description.trim(),
      }));

      if (editingInvoice) {
        return updateVendorInvoice(editingInvoice.id, editingInvoice.rowVersion, {
          vendorId: values.vendorId.trim(),
          dueDate: values.dueDate,
          currencyCode: values.currencyCode,
          totalAmount: values.totalAmount.trim(),
          goodsReceiptRef: cleanOptional(values.goodsReceiptRef),
          lines: normalizedLines,
        });
      }

      return createVendorInvoice({
        invoiceNo: values.invoiceNo.trim(),
        vendorId: values.vendorId.trim(),
        invoiceDate: values.invoiceDate,
        dueDate: values.dueDate,
        currencyCode: values.currencyCode,
        totalAmount: values.totalAmount.trim(),
        goodsReceiptRef: cleanOptional(values.goodsReceiptRef),
        lines: normalizedLines,
      });
    },
    onSuccess: async (saved) => {
      await queryClient.invalidateQueries({ queryKey: apQueryKeys.all });
      toast.success(
        isEdit
          ? `Vendor invoice ${saved.invoiceNo} updated`
          : `Vendor invoice ${saved.invoiceNo} created`,
      );
      onOpenChange(false);
    },
    onError: (err) => {
      applyApiErrorsToForm(err, form.setError);
      showApiError(err, 'Unable to save vendor invoice');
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
      title={isEdit ? `Edit Vendor Invoice · ${editingInvoice?.invoiceNo}` : 'New Vendor Invoice'}
      description="Enter supplier bill details and balanced GL expense/asset distribution lines."
      footer={
        <>
          <Button
            variant="secondary"
            onClick={() => onOpenChange(false)}
            disabled={mutation.isPending}
          >
            Cancel
          </Button>
          <Button type="submit" form="ap-invoice-form" isLoading={mutation.isPending}>
            {isEdit ? 'Save Changes' : 'Create Draft Bill'}
          </Button>
        </>
      }
    >
      <form
        id="ap-invoice-form"
        className="space-y-5"
        onSubmit={form.handleSubmit((values) => mutation.mutate(values))}
        noValidate
      >
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
          <FormField
            label="Invoice Number"
            htmlFor="ap-invoice-no"
            required
            error={form.formState.errors.invoiceNo?.message}
          >
            <Input
              id="ap-invoice-no"
              placeholder="BILL-2026-0001"
              disabled={isEdit}
              error={Boolean(form.formState.errors.invoiceNo)}
              {...form.register('invoiceNo')}
            />
          </FormField>

          <FormField
            label="Invoice Date"
            htmlFor="ap-invoice-date"
            required
            error={form.formState.errors.invoiceDate?.message}
          >
            <Input
              id="ap-invoice-date"
              type="date"
              disabled={isEdit}
              error={Boolean(form.formState.errors.invoiceDate)}
              {...form.register('invoiceDate')}
            />
          </FormField>

          <FormField
            label="Due Date"
            htmlFor="ap-due-date"
            required
            error={form.formState.errors.dueDate?.message}
          >
            <Input
              id="ap-due-date"
              type="date"
              error={Boolean(form.formState.errors.dueDate)}
              {...form.register('dueDate')}
            />
          </FormField>
        </div>

        <div className="grid grid-cols-1 gap-4 lg:grid-cols-12">
          <div className="lg:col-span-6">
            <FormField
              label="Vendor"
              htmlFor="ap-vendor-id"
              required
              error={form.formState.errors.vendorId?.message}
              hint={
                vendorOptions.length === 0
                  ? 'Enter Vendor UUID (Masterdata lookup unavailable or empty)'
                  : undefined
              }
            >
              <div className="space-y-1.5">
                {!manualVendorUuid && vendorOptions.length > 0 ? (
                  <Controller
                    control={form.control}
                    name="vendorId"
                    render={({ field }) => (
                      <Combobox
                        id="ap-vendor-id"
                        value={field.value}
                        onValueChange={field.onChange}
                        options={vendorOptions}
                        placeholder="Select vendor..."
                        searchPlaceholder="Search vendor name, code, NPWP..."
                        error={Boolean(form.formState.errors.vendorId)}
                      />
                    )}
                  />
                ) : (
                  <Input
                    id="ap-vendor-id"
                    placeholder="00000000-0000-0000-0000-000000000000"
                    className="font-mono text-xs"
                    error={Boolean(form.formState.errors.vendorId)}
                    {...form.register('vendorId')}
                  />
                )}
                {vendorOptions.length > 0 && (
                  <button
                    type="button"
                    className="text-xs font-medium text-brand-700 hover:underline"
                    onClick={() => setManualVendorUuid((prev) => !prev)}
                  >
                    {manualVendorUuid
                      ? 'Use vendor directory selector'
                      : 'Enter Vendor UUID manually'}
                  </button>
                )}
              </div>
            </FormField>
          </div>

          <div className="lg:col-span-3">
            <FormField
              label="Currency"
              htmlFor="ap-currency-code"
              required
              error={form.formState.errors.currencyCode?.message}
            >
              <Controller
                control={form.control}
                name="currencyCode"
                render={({ field }) => (
                  <Select
                    id="ap-currency-code"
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
              label="Goods Receipt Ref"
              htmlFor="ap-gr-ref"
              error={form.formState.errors.goodsReceiptRef?.message}
            >
              <Input
                id="ap-gr-ref"
                placeholder="GR-2026-014"
                error={Boolean(form.formState.errors.goodsReceiptRef)}
                {...form.register('goodsReceiptRef')}
              />
            </FormField>
          </div>
        </div>

        <ApInvoiceLinesEditor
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

        <div className="grid grid-cols-1 items-end gap-4 sm:grid-cols-2">
          <div className="rounded-lg border border-slate-200 bg-slate-50 px-4 py-3 text-xs text-slate-600">
            All totals use exact fixed-point string arithmetic (`decimal.ts`) matching Go backend
            4-decimal validation.
          </div>
          <FormField
            label="Total Invoice Amount"
            htmlFor="ap-total-amount"
            required
            error={form.formState.errors.totalAmount?.message}
          >
            <Controller
              control={form.control}
              name="totalAmount"
              render={({ field }) => (
                <MoneyInput
                  id="ap-total-amount"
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
