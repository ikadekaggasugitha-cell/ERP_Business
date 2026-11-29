import { useEffect } from 'react';
import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation, useQuery } from '@tanstack/react-query';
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
import { formatNumber } from '../../lib/decimal';
import {
  createPurchaseRequisition,
  deletePurchaseOrder,
  getPurchaseOrder,
  receivePurchaseOrder,
} from './api';
import { showProcurementError } from './helpers';
import {
  purchaseRequisitionFormSchema,
  receivePurchaseOrderSchema,
  type PurchaseRequisitionFormValues,
  type ReceivePurchaseOrderFormValues,
} from './schemas';
import type { PurchaseOrderRecord } from './types';

export interface ReceiveGoodsDialogProps {
  activeOrgId: string;
  receivingPo: PurchaseOrderRecord | null;
  onClose: () => void;
  warehouseOptions: SelectOption[];
  defaultWarehouseId: string;
  locale: 'id' | 'en';
  formatItem: (id: string) => string;
  onReceived: () => void;
}

export function ReceiveGoodsDialog({
  activeOrgId,
  receivingPo,
  onClose,
  warehouseOptions,
  defaultWarehouseId,
  locale,
  formatItem,
  onReceived,
}: ReceiveGoodsDialogProps) {
  const receiveForm = useForm<ReceivePurchaseOrderFormValues>({
    resolver: zodResolver(receivePurchaseOrderSchema),
    defaultValues: {
      grNo: '',
      warehouseId: '',
      receiptDate: new Date().toISOString().slice(0, 10),
    },
  });

  const poId = receivingPo?.id;
  const poNo = receivingPo?.poNo;

  useEffect(() => {
    if (!poId || !poNo) return;
    receiveForm.reset({
      grNo: `GR-${poNo}`,
      warehouseId: defaultWarehouseId,
      receiptDate: new Date().toISOString().slice(0, 10),
    });
  }, [poId, poNo, defaultWarehouseId, receiveForm]);

  const poDetailQuery = useQuery({
    queryKey: ['purchase-orders', 'detail', activeOrgId, poId],
    queryFn: () => getPurchaseOrder(poId as string),
    enabled: Boolean(poId),
  });

  const receivePoMutation = useMutation({
    mutationFn: ({
      po,
      vals,
    }: {
      po: PurchaseOrderRecord;
      vals: ReceivePurchaseOrderFormValues;
    }) =>
      receivePurchaseOrder(po.id, po.rowVersion, {
        grNo: vals.grNo?.trim() || undefined,
        warehouseId: vals.warehouseId,
        receiptDate: vals.receiptDate,
      }),
    onSuccess: (gr) => {
      toast.success(`Goods receipt ${gr.grNo} recorded`);
      onReceived();
    },
    onError: (err) => {
      if (applyApiErrorsToForm(err, receiveForm.setError) === 0) {
        showProcurementError(err, 'Failed to receive purchase order');
      }
    },
  });

  return (
    <AppDialog
      open={Boolean(receivingPo)}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title={receivingPo ? `Receive Goods: ${receivingPo.poNo}` : 'Receive Goods'}
      description="Post warehouse goods receipt for all ordered PO lines."
      size="md"
      footer={
        <>
          <Button variant="outline" onClick={onClose}>
            Cancel
          </Button>
          <Button
            variant="primary"
            isLoading={receivePoMutation.isPending}
            onClick={receiveForm.handleSubmit((vals) => {
              if (receivingPo) {
                receivePoMutation.mutate({ po: receivingPo, vals });
              }
            })}
          >
            Confirm Goods Receipt
          </Button>
        </>
      }
    >
      <form
        className="space-y-4"
        onSubmit={receiveForm.handleSubmit((vals) => {
          if (receivingPo) {
            receivePoMutation.mutate({ po: receivingPo, vals });
          }
        })}
      >
        <FormField
          label="Receiving Warehouse"
          required
          error={receiveForm.formState.errors.warehouseId?.message}
        >
          {warehouseOptions.length > 0 ? (
            <Controller
              control={receiveForm.control}
              name="warehouseId"
              render={({ field }) => (
                <Select
                  value={field.value}
                  onValueChange={field.onChange}
                  placeholder="Select warehouse..."
                  options={warehouseOptions}
                  error={Boolean(receiveForm.formState.errors.warehouseId)}
                />
              )}
            />
          ) : (
            <Input
              placeholder="Paste Warehouse UUID..."
              error={Boolean(receiveForm.formState.errors.warehouseId)}
              {...receiveForm.register('warehouseId')}
            />
          )}
        </FormField>

        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <FormField label="Goods Receipt No" error={receiveForm.formState.errors.grNo?.message}>
            <Input placeholder="GR-2026-001" {...receiveForm.register('grNo')} />
          </FormField>
          <FormField
            label="Receipt Date"
            required
            error={receiveForm.formState.errors.receiptDate?.message}
          >
            <Input
              type="date"
              error={Boolean(receiveForm.formState.errors.receiptDate)}
              {...receiveForm.register('receiptDate')}
            />
          </FormField>
        </div>

        {poDetailQuery.data && poDetailQuery.data.id === receivingPo?.id ? (
          <div className="space-y-1.5 rounded-lg border border-slate-200 bg-slate-50 p-3 dark:border-slate-800 dark:bg-slate-900">
            <p className="text-xs font-semibold uppercase tracking-wider text-slate-500">
              PO Ordered Quantities
            </p>
            {poDetailQuery.data.lines.map((line) => (
              <div key={line.id} className="flex justify-between text-xs">
                <span className="truncate pr-2">
                  #{line.lineNo} · {formatItem(line.itemId)}
                </span>
                <span className="font-money font-semibold">
                  {formatNumber(line.orderQty, 2, locale)}
                </span>
              </div>
            ))}
          </div>
        ) : null}
      </form>
    </AppDialog>
  );
}

export interface RequisitionFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  itemOptions: ComboboxOption[];
  onCreated: () => void;
}

export function RequisitionFormDialog({
  open,
  onOpenChange,
  itemOptions,
  onCreated,
}: RequisitionFormDialogProps) {
  const prForm = useForm<PurchaseRequisitionFormValues>({
    resolver: zodResolver(purchaseRequisitionFormSchema),
    defaultValues: {
      prNo: '',
      neededDate: '',
      workflowRef: '',
      lines: [{ itemId: '', requestQty: '1.00', neededDate: '' }],
    },
  });

  const prLinesArray = useFieldArray({
    control: prForm.control,
    name: 'lines',
  });

  useEffect(() => {
    if (!open) return;
    prForm.reset({
      prNo: `PR-${new Date().getFullYear()}-${String(Math.floor(100 + Math.random() * 900))}`,
      neededDate: '',
      workflowRef: '',
      lines: [{ itemId: '', requestQty: '1.00', neededDate: '' }],
    });
  }, [open, prForm]);

  const createPrMutation = useMutation({
    mutationFn: (vals: PurchaseRequisitionFormValues) =>
      createPurchaseRequisition({
        prNo: vals.prNo,
        neededDate: vals.neededDate?.trim() || undefined,
        workflowRef: vals.workflowRef?.trim() || undefined,
        lines: vals.lines.map((l, idx) => ({
          lineNo: idx + 1,
          itemId: l.itemId,
          requestQty: l.requestQty,
          neededDate: l.neededDate?.trim() || undefined,
        })),
      }),
    onSuccess: (created) => {
      toast.success(`Requisition ${created.prNo} created`);
      prForm.reset();
      onCreated();
    },
    onError: (err) => {
      if (applyApiErrorsToForm(err, prForm.setError) === 0) {
        showProcurementError(err, 'Failed to create purchase requisition');
      }
    },
  });

  return (
    <AppDialog
      open={open}
      onOpenChange={onOpenChange}
      title="New Purchase Requisition"
      description="Submit internal material demand lines for procurement approval."
      size="lg"
      footer={
        <>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            Cancel
          </Button>
          <Button
            variant="primary"
            isLoading={createPrMutation.isPending}
            onClick={prForm.handleSubmit((vals) => createPrMutation.mutate(vals))}
          >
            Create Requisition
          </Button>
        </>
      }
    >
      <form
        className="space-y-4"
        onSubmit={prForm.handleSubmit((vals) => createPrMutation.mutate(vals))}
      >
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
          <FormField label="PR Number" required error={prForm.formState.errors.prNo?.message}>
            <Input
              error={Boolean(prForm.formState.errors.prNo)}
              {...prForm.register('prNo')}
            />
          </FormField>
          <FormField label="Needed Date">
            <Input type="date" {...prForm.register('neededDate')} />
          </FormField>
          <FormField label="Workflow Ref">
            <Input placeholder="e.g. CAPEX-Q2" {...prForm.register('workflowRef')} />
          </FormField>
        </div>

        <div className="space-y-2 rounded-xl border border-slate-200 bg-slate-50/70 p-4 dark:border-slate-800 dark:bg-slate-900/60">
          <div className="flex items-center justify-between">
            <h3 className="text-xs font-semibold uppercase tracking-wider text-slate-600 dark:text-slate-300">
              Requested Items
            </h3>
            <Button
              type="button"
              variant="outline"
              size="xs"
              leftIcon={<Plus className="h-3.5 w-3.5" />}
              onClick={() => prLinesArray.append({ itemId: '', requestQty: '1.00', neededDate: '' })}
            >
              Add Line
            </Button>
          </div>
          {prLinesArray.fields.map((fieldItem, idx) => {
            const lineErr = prForm.formState.errors.lines?.[idx];
            return (
              <div
                key={fieldItem.id}
                className="grid grid-cols-1 items-end gap-2 rounded-lg border border-slate-200 bg-white p-3 dark:border-slate-800 dark:bg-slate-900 sm:grid-cols-12"
              >
                <FormField
                  label={`Item #${idx + 1}`}
                  required
                  className="sm:col-span-6"
                  error={lineErr?.itemId?.message}
                >
                  {itemOptions.length > 0 ? (
                    <Controller
                      control={prForm.control}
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
                      {...prForm.register(`lines.${idx}.itemId`)}
                    />
                  )}
                </FormField>
                <FormField
                  label="Qty"
                  required
                  className="sm:col-span-3"
                  error={lineErr?.requestQty?.message}
                >
                  <Controller
                    control={prForm.control}
                    name={`lines.${idx}.requestQty`}
                    render={({ field }) => (
                      <MoneyInput
                        currency=""
                        precision={2}
                        value={field.value}
                        onValueChange={field.onChange}
                        error={Boolean(lineErr?.requestQty)}
                      />
                    )}
                  />
                </FormField>
                <FormField label="Line Date" className="sm:col-span-2">
                  <Input type="date" {...prForm.register(`lines.${idx}.neededDate`)} />
                </FormField>
                <div className="flex justify-end sm:col-span-1">
                  {prLinesArray.fields.length > 1 ? (
                    <Button
                      type="button"
                      variant="ghost"
                      size="xs"
                      className="text-rose-600"
                      onClick={() => prLinesArray.remove(idx)}
                    >
                      <Trash2 className="h-3.5 w-3.5" />
                    </Button>
                  ) : null}
                </div>
              </div>
            );
          })}
        </div>
      </form>
    </AppDialog>
  );
}

export interface DeletePurchaseOrderDialogProps {
  deletingPo: PurchaseOrderRecord | null;
  onClose: () => void;
  onDeleted: () => void;
}

export function DeletePurchaseOrderDialog({
  deletingPo,
  onClose,
  onDeleted,
}: DeletePurchaseOrderDialogProps) {
  const deletePoMutation = useMutation({
    mutationFn: (po: PurchaseOrderRecord) => deletePurchaseOrder(po.id, po.rowVersion),
    onSuccess: () => {
      toast.success('Draft purchase order deleted');
      onDeleted();
    },
    onError: (err) => showProcurementError(err, 'Failed to delete purchase order'),
  });

  return (
    <AppDialog
      open={Boolean(deletingPo)}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title="Delete Draft Purchase Order"
      description={
        deletingPo ? `Delete draft PO ${deletingPo.poNo}? This cannot be undone.` : undefined
      }
      size="sm"
      footer={
        <>
          <Button variant="outline" onClick={onClose}>
            Cancel
          </Button>
          <Button
            variant="danger"
            isLoading={deletePoMutation.isPending}
            onClick={() => deletingPo && deletePoMutation.mutate(deletingPo)}
          >
            Delete PO
          </Button>
        </>
      }
    >
      <p className="text-sm text-slate-600 dark:text-slate-300">
        Optimistic concurrency check:{' '}
        <code className="font-mono text-xs">v{deletingPo?.rowVersion}</code>.
      </p>
    </AppDialog>
  );
}
