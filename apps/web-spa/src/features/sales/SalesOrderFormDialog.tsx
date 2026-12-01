import { useEffect, useMemo } from 'react';
import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation } from '@tanstack/react-query';
import { Plus, Trash2 } from 'lucide-react';
import { Controller, useFieldArray, useForm } from 'react-hook-form';
import { toast } from 'sonner';
import { AppDialog } from '../../components/ui/AppDialog';
import { Button } from '../../components/ui/Button';
import { Combobox, type ComboboxOption } from '../../components/ui/Combobox';
import { FormField } from '../../components/ui/FormField';
import { Input } from '../../components/ui/Input';
import { MoneyInput } from '../../components/ui/MoneyInput';
import { applyApiErrorsToForm } from '../../lib/api';
import { formatCurrency, multiplyDecimals } from '../../lib/decimal';
import { createSalesOrder, updateSalesOrder } from './api';
import { showApiError } from '../../lib/feature-utils';
import {
  computeSalesOrderTotalDecimal,
  salesOrderFormSchema,
  type SalesOrderFormValues,
} from './schemas';
import type { SalesOrderDetailRecord } from './types';

export interface SalesOrderFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  editingSo: SalesOrderDetailRecord | null;
  defaultCurrency: string;
  locale: 'id' | 'en';
  customerOptions: ComboboxOption[];
  itemOptions: ComboboxOption[];
  onSaved: () => void;
}

export function SalesOrderFormDialog({
  open,
  onOpenChange,
  editingSo,
  defaultCurrency,
  locale,
  customerOptions,
  itemOptions,
  onSaved,
}: SalesOrderFormDialogProps) {
  const soForm = useForm<SalesOrderFormValues>({
    resolver: zodResolver(salesOrderFormSchema),
    defaultValues: {
      soNo: '',
      customerId: '',
      orderDate: new Date().toISOString().slice(0, 10),
      currencyCode: defaultCurrency,
      lines: [{ itemId: '', orderQty: '1.00', unitPrice: '0.00' }],
    },
  });

  const soLinesArray = useFieldArray({
    control: soForm.control,
    name: 'lines',
  });

  useEffect(() => {
    if (!open) return;
    if (editingSo) {
      soForm.reset({
        soNo: editingSo.soNo,
        customerId: editingSo.customerId,
        orderDate: editingSo.orderDate,
        currencyCode: editingSo.currencyCode,
        lines:
          editingSo.lines.length > 0
            ? editingSo.lines.map((l) => ({
                itemId: l.itemId,
                orderQty: l.orderQty,
                unitPrice: l.unitPrice,
              }))
            : [{ itemId: '', orderQty: '1.00', unitPrice: '0.00' }],
      });
    } else {
      soForm.reset({
        soNo: `SO-${new Date().getFullYear()}-${String(Math.floor(100 + Math.random() * 900))}`,
        customerId: '',
        orderDate: new Date().toISOString().slice(0, 10),
        currencyCode: defaultCurrency,
        lines: [{ itemId: '', orderQty: '1.00', unitPrice: '0.00' }],
      });
    }
  }, [open, editingSo, defaultCurrency, soForm]);

  const watchedSoLines = soForm.watch('lines');
  const watchedSoCurrency = soForm.watch('currencyCode') || defaultCurrency;
  const computedSoTotal = useMemo(
    () => computeSalesOrderTotalDecimal(watchedSoLines ?? []),
    [watchedSoLines]
  );

  const saveSoMutation = useMutation({
    mutationFn: (vals: SalesOrderFormValues) => {
      const totalAmount = computeSalesOrderTotalDecimal(vals.lines);
      const payload = {
        soNo: vals.soNo,
        customerId: vals.customerId,
        orderDate: vals.orderDate,
        currencyCode: vals.currencyCode,
        totalAmount,
        lines: vals.lines.map((l, idx) => ({
          lineNo: idx + 1,
          itemId: l.itemId,
          orderQty: l.orderQty,
          unitPrice: l.unitPrice,
        })),
      };
      if (editingSo) {
        return updateSalesOrder(editingSo.id, editingSo.rowVersion, payload);
      }
      return createSalesOrder(payload);
    },
    onSuccess: (saved) => {
      toast.success(
        editingSo ? `Sales order ${saved.soNo} updated` : `Sales order ${saved.soNo} created`
      );
      onSaved();
    },
    onError: (err) => {
      if (applyApiErrorsToForm(err, soForm.setError) === 0) {
        showApiError(err, 'Failed to save sales order');
      }
    },
  });

  return (
    <AppDialog
      open={open}
      onOpenChange={onOpenChange}
      title={editingSo ? `Edit Draft SO: ${editingSo.soNo}` : 'New Sales Order'}
      description="Totals are calculated automatically using fixed-point arithmetic."
      size="xl"
      footer={
        <>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            Cancel
          </Button>
          <Button
            variant="primary"
            isLoading={saveSoMutation.isPending}
            onClick={soForm.handleSubmit((vals) => saveSoMutation.mutate(vals))}
          >
            {editingSo ? 'Update Sales Order' : 'Create Sales Order'}
          </Button>
        </>
      }
    >
      <form
        className="space-y-4"
        onSubmit={soForm.handleSubmit((vals) => saveSoMutation.mutate(vals))}
      >
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
          <FormField label="SO Number" required error={soForm.formState.errors.soNo?.message}>
            <Input
              disabled={Boolean(editingSo)}
              error={Boolean(soForm.formState.errors.soNo)}
              {...soForm.register('soNo')}
            />
          </FormField>
          <FormField
            label="Order Date"
            required
            error={soForm.formState.errors.orderDate?.message}
          >
            <Input
              type="date"
              error={Boolean(soForm.formState.errors.orderDate)}
              {...soForm.register('orderDate')}
            />
          </FormField>
          <FormField
            label="Currency (ISO 3)"
            required
            error={soForm.formState.errors.currencyCode?.message}
          >
            <Input
              maxLength={3}
              error={Boolean(soForm.formState.errors.currencyCode)}
              {...soForm.register('currencyCode')}
            />
          </FormField>
        </div>

        <FormField label="Customer" required error={soForm.formState.errors.customerId?.message}>
          {customerOptions.length > 0 ? (
            <Controller
              control={soForm.control}
              name="customerId"
              render={({ field }) => (
                <Combobox
                  value={field.value}
                  onValueChange={field.onChange}
                  options={customerOptions}
                  placeholder="Select customer..."
                  error={Boolean(soForm.formState.errors.customerId)}
                />
              )}
            />
          ) : (
            <Input
              placeholder="Paste Customer UUID..."
              error={Boolean(soForm.formState.errors.customerId)}
              {...soForm.register('customerId')}
            />
          )}
        </FormField>

        <div className="space-y-3 rounded-xl border border-slate-200 bg-slate-50/70 p-4 dark:border-slate-800 dark:bg-slate-900/60">
          <div className="flex items-center justify-between">
            <h3 className="text-xs font-semibold uppercase tracking-wider text-slate-600 dark:text-slate-300">
              Order Line Items
            </h3>
            <Button
              type="button"
              variant="outline"
              size="xs"
              leftIcon={<Plus className="h-3.5 w-3.5" />}
              onClick={() => soLinesArray.append({ itemId: '', orderQty: '1.00', unitPrice: '0.00' })}
            >
              Add Line
            </Button>
          </div>

          <div className="space-y-2.5">
            {soLinesArray.fields.map((fieldItem, idx) => {
              const lineQty = watchedSoLines?.[idx]?.orderQty ?? '0';
              const linePrice = watchedSoLines?.[idx]?.unitPrice ?? '0';
              const lineSubtotal = multiplyDecimals(lineQty || '0', linePrice || '0', 2);
              const lineErr = soForm.formState.errors.lines?.[idx];
              return (
                <div
                  key={fieldItem.id}
                  className="grid grid-cols-1 items-end gap-2 rounded-lg border border-slate-200 bg-white p-3 dark:border-slate-800 dark:bg-slate-900 sm:grid-cols-12"
                >
                  <FormField
                    label={`Item #${idx + 1}`}
                    required
                    className="sm:col-span-5"
                    error={lineErr?.itemId?.message}
                  >
                    {itemOptions.length > 0 ? (
                      <Controller
                        control={soForm.control}
                        name={`lines.${idx}.itemId`}
                        render={({ field }) => (
                          <Combobox
                            value={field.value}
                            onValueChange={field.onChange}
                            options={itemOptions}
                            placeholder="Select item..."
                            error={Boolean(lineErr?.itemId)}
                          />
                        )}
                      />
                    ) : (
                      <Input
                        placeholder="Item UUID..."
                        error={Boolean(lineErr?.itemId)}
                        {...soForm.register(`lines.${idx}.itemId`)}
                      />
                    )}
                  </FormField>

                  <FormField
                    label="Qty"
                    required
                    className="sm:col-span-2"
                    error={lineErr?.orderQty?.message}
                  >
                    <Controller
                      control={soForm.control}
                      name={`lines.${idx}.orderQty`}
                      render={({ field }) => (
                        <MoneyInput
                          currency=""
                          precision={2}
                          value={field.value}
                          onValueChange={field.onChange}
                          error={Boolean(lineErr?.orderQty)}
                        />
                      )}
                    />
                  </FormField>

                  <FormField
                    label="Unit Price"
                    required
                    className="sm:col-span-3"
                    error={lineErr?.unitPrice?.message}
                  >
                    <Controller
                      control={soForm.control}
                      name={`lines.${idx}.unitPrice`}
                      render={({ field }) => (
                        <MoneyInput
                          currency={watchedSoCurrency}
                          precision={2}
                          value={field.value}
                          onValueChange={field.onChange}
                          error={Boolean(lineErr?.unitPrice)}
                        />
                      )}
                    />
                  </FormField>

                  <div className="flex items-center justify-between gap-2 sm:col-span-2 sm:justify-end">
                    <span className="font-money text-xs font-semibold text-slate-600 dark:text-slate-300">
                      {formatCurrency(lineSubtotal, watchedSoCurrency, locale, 2)}
                    </span>
                    {soLinesArray.fields.length > 1 ? (
                      <Button
                        type="button"
                        variant="ghost"
                        size="xs"
                        className="text-rose-600"
                        onClick={() => soLinesArray.remove(idx)}
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                      </Button>
                    ) : null}
                  </div>
                </div>
              );
            })}
          </div>

          <div className="flex items-center justify-between border-t border-slate-200 pt-3 dark:border-slate-800">
            <span className="text-xs font-medium text-slate-500">Exact SO Total</span>
            <span className="font-money text-base font-bold text-slate-900 dark:text-slate-100">
              {formatCurrency(computedSoTotal, watchedSoCurrency, locale, 2)}
            </span>
          </div>
        </div>
      </form>
    </AppDialog>
  );
}
