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
import { Select, type SelectOption } from '../../components/ui/Select';
import { applyApiErrorsToForm } from '../../lib/api';
import { formatCurrency, multiplyDecimals } from '../../lib/decimal';
import { createPurchaseOrder, updatePurchaseOrder } from './api';
import { showProcurementError } from './helpers';
import {
  computeOrderTotalDecimal,
  purchaseOrderFormSchema,
  type PurchaseOrderFormValues,
} from './schemas';
import type { PurchaseOrderDetailRecord } from './types';

export interface PurchaseOrderFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  editingPo: PurchaseOrderDetailRecord | null;
  defaultCurrency: string;
  locale: 'id' | 'en';
  vendorOptions: ComboboxOption[];
  itemOptions: ComboboxOption[];
  approvedPrOptions: SelectOption[];
  onSaved: () => void;
}

export function PurchaseOrderFormDialog({
  open,
  onOpenChange,
  editingPo,
  defaultCurrency,
  locale,
  vendorOptions,
  itemOptions,
  approvedPrOptions,
  onSaved,
}: PurchaseOrderFormDialogProps) {
  const poForm = useForm<PurchaseOrderFormValues>({
    resolver: zodResolver(purchaseOrderFormSchema),
    defaultValues: {
      poNo: '',
      vendorId: '',
      purchaseRequisitionId: '',
      orderDate: new Date().toISOString().slice(0, 10),
      currencyCode: defaultCurrency,
      lines: [{ itemId: '', orderQty: '1.00', unitPrice: '0.00' }],
    },
  });

  const poLinesArray = useFieldArray({
    control: poForm.control,
    name: 'lines',
  });

  useEffect(() => {
    if (!open) return;
    if (editingPo) {
      poForm.reset({
        poNo: editingPo.poNo,
        vendorId: editingPo.vendorId,
        purchaseRequisitionId: editingPo.purchaseRequisitionId ?? '',
        orderDate: editingPo.orderDate,
        currencyCode: editingPo.currencyCode,
        lines:
          editingPo.lines.length > 0
            ? editingPo.lines.map((l) => ({
                itemId: l.itemId,
                orderQty: l.orderQty,
                unitPrice: l.unitPrice,
              }))
            : [{ itemId: '', orderQty: '1.00', unitPrice: '0.00' }],
      });
    } else {
      poForm.reset({
        poNo: `PO-${new Date().getFullYear()}-${String(Math.floor(100 + Math.random() * 900))}`,
        vendorId: '',
        purchaseRequisitionId: '',
        orderDate: new Date().toISOString().slice(0, 10),
        currencyCode: defaultCurrency,
        lines: [{ itemId: '', orderQty: '1.00', unitPrice: '0.00' }],
      });
    }
  }, [open, editingPo, defaultCurrency, poForm]);

  const watchedPoLines = poForm.watch('lines');
  const watchedPoCurrency = poForm.watch('currencyCode') || defaultCurrency;
  const computedPoTotal = useMemo(
    () => computeOrderTotalDecimal(watchedPoLines ?? []),
    [watchedPoLines]
  );

  const savePoMutation = useMutation({
    mutationFn: async (vals: PurchaseOrderFormValues) => {
      const totalAmount = computeOrderTotalDecimal(vals.lines);
      const payload = {
        poNo: vals.poNo,
        vendorId: vals.vendorId,
        purchaseRequisitionId: vals.purchaseRequisitionId?.trim() || undefined,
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
      if (editingPo) {
        return updatePurchaseOrder(editingPo.id, editingPo.rowVersion, payload);
      }
      return createPurchaseOrder(payload);
    },
    onSuccess: (saved) => {
      toast.success(
        editingPo ? `Purchase order ${saved.poNo} updated` : `Purchase order ${saved.poNo} created`
      );
      onSaved();
    },
    onError: (err) => {
      if (applyApiErrorsToForm(err, poForm.setError) === 0) {
        showProcurementError(err, 'Failed to save purchase order');
      }
    },
  });

  return (
    <AppDialog
      open={open}
      onOpenChange={onOpenChange}
      title={editingPo ? `Edit Draft PO: ${editingPo.poNo}` : 'New Purchase Order'}
      description="Totals are calculated with exact fixed-point decimal precision."
      size="xl"
      footer={
        <>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            Cancel
          </Button>
          <Button
            variant="primary"
            isLoading={savePoMutation.isPending}
            onClick={poForm.handleSubmit((vals) => savePoMutation.mutate(vals))}
          >
            {editingPo ? 'Update Purchase Order' : 'Create Purchase Order'}
          </Button>
        </>
      }
    >
      <form
        className="space-y-4"
        onSubmit={poForm.handleSubmit((vals) => savePoMutation.mutate(vals))}
      >
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
          <FormField
            label="PO Number"
            htmlFor="po-number"
            required
            error={poForm.formState.errors.poNo?.message}
          >
            <Input
              id="po-number"
              error={Boolean(poForm.formState.errors.poNo)}
              {...poForm.register('poNo')}
            />
          </FormField>
          <FormField
            label="Order Date"
            htmlFor="po-date"
            required
            error={poForm.formState.errors.orderDate?.message}
          >
            <Input
              id="po-date"
              type="date"
              error={Boolean(poForm.formState.errors.orderDate)}
              {...poForm.register('orderDate')}
            />
          </FormField>
          <FormField
            label="Currency (ISO 3)"
            htmlFor="po-currency"
            required
            error={poForm.formState.errors.currencyCode?.message}
          >
            <Input
              id="po-currency"
              maxLength={3}
              error={Boolean(poForm.formState.errors.currencyCode)}
              {...poForm.register('currencyCode')}
            />
          </FormField>
        </div>

        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <FormField label="Vendor" required error={poForm.formState.errors.vendorId?.message}>
            {vendorOptions.length > 0 ? (
              <Controller
                control={poForm.control}
                name="vendorId"
                render={({ field }) => (
                  <Combobox
                    value={field.value}
                    onValueChange={field.onChange}
                    options={vendorOptions}
                    placeholder="Select supplier..."
                    error={Boolean(poForm.formState.errors.vendorId)}
                  />
                )}
              />
            ) : (
              <Input
                placeholder="Paste Vendor UUID..."
                error={Boolean(poForm.formState.errors.vendorId)}
                {...poForm.register('vendorId')}
              />
            )}
          </FormField>

          <FormField label="Linked Purchase Requisition (Optional)">
            {approvedPrOptions.length > 0 ? (
              <Controller
                control={poForm.control}
                name="purchaseRequisitionId"
                render={({ field }) => (
                  <Select
                    value={field.value || 'NONE'}
                    onValueChange={(v) => field.onChange(v === 'NONE' ? '' : v)}
                    options={[
                      { value: 'NONE', label: 'None (Direct PO)' },
                      ...approvedPrOptions,
                    ]}
                  />
                )}
              />
            ) : (
              <Input
                placeholder="Optional PR UUID..."
                {...poForm.register('purchaseRequisitionId')}
              />
            )}
          </FormField>
        </div>

        <div className="space-y-3 rounded-xl border border-slate-200 bg-slate-50/70 p-4 dark:border-slate-800 dark:bg-slate-900/60">
          <div className="flex items-center justify-between">
            <h3 className="text-xs font-semibold uppercase tracking-wider text-slate-600 dark:text-slate-300">
              Line Items
            </h3>
            <Button
              type="button"
              variant="outline"
              size="xs"
              leftIcon={<Plus className="h-3.5 w-3.5" />}
              onClick={() => poLinesArray.append({ itemId: '', orderQty: '1.00', unitPrice: '0.00' })}
            >
              Add Line
            </Button>
          </div>

          <div className="space-y-2.5">
            {poLinesArray.fields.map((fieldItem, idx) => {
              const lineQty = watchedPoLines?.[idx]?.orderQty ?? '0';
              const linePrice = watchedPoLines?.[idx]?.unitPrice ?? '0';
              const lineSubtotal = multiplyDecimals(lineQty || '0', linePrice || '0', 2);
              const lineErr = poForm.formState.errors.lines?.[idx];
              return (
                <div
                  key={fieldItem.id}
                  className="grid grid-cols-1 items-end gap-2 rounded-lg border border-slate-200 bg-white p-3 dark:border-slate-800 dark:bg-slate-900 sm:grid-cols-12"
                >
                  <FormField
                    label={`Line #${idx + 1} Item`}
                    required
                    className="sm:col-span-5"
                    error={lineErr?.itemId?.message}
                  >
                    {itemOptions.length > 0 ? (
                      <Controller
                        control={poForm.control}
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
                        {...poForm.register(`lines.${idx}.itemId`)}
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
                      control={poForm.control}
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
                      control={poForm.control}
                      name={`lines.${idx}.unitPrice`}
                      render={({ field }) => (
                        <MoneyInput
                          currency={watchedPoCurrency}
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
                      {formatCurrency(lineSubtotal, watchedPoCurrency, locale, 2)}
                    </span>
                    {poLinesArray.fields.length > 1 ? (
                      <Button
                        type="button"
                        variant="ghost"
                        size="xs"
                        aria-label={`Remove line ${idx + 1}`}
                        className="text-rose-600"
                        onClick={() => poLinesArray.remove(idx)}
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
            <span className="text-xs font-medium text-slate-500">Exact PO Total</span>
            <span className="font-money text-base font-bold text-slate-900 dark:text-slate-100">
              {formatCurrency(computedPoTotal, watchedPoCurrency, locale, 2)}
            </span>
          </div>
        </div>
      </form>
    </AppDialog>
  );
}
