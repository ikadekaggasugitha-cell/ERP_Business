import { useEffect, useMemo } from 'react';
import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation } from '@tanstack/react-query';
import { Controller, useForm } from 'react-hook-form';
import { toast } from 'sonner';
import { AppDialog } from '../../components/ui/AppDialog';
import { Button } from '../../components/ui/Button';
import { Combobox, type ComboboxOption } from '../../components/ui/Combobox';
import { FormField } from '../../components/ui/FormField';
import { Input } from '../../components/ui/Input';
import { MoneyInput } from '../../components/ui/MoneyInput';
import { Select } from '../../components/ui/Select';
import { applyApiErrorsToForm } from '../../lib/api';
import { completeWorkOrder, createWorkOrder, deleteWorkOrder, updateWorkOrder } from './api';
import { showManufacturingError } from './helpers';
import {
  completeWorkOrderFormSchema,
  workOrderFormSchema,
  type CompleteWorkOrderFormValues,
  type WorkOrderFormValues,
} from './schemas';
import type { BomRecord, WorkOrderRecord } from './types';

export interface WorkOrderFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  editingWo: WorkOrderRecord | null;
  boms: BomRecord[];
  itemOptions: ComboboxOption[];
  formatItem: (id: string) => string;
  onSaved: () => void;
}

export function WorkOrderFormDialog({
  open,
  onOpenChange,
  editingWo,
  boms,
  itemOptions,
  formatItem,
  onSaved,
}: WorkOrderFormDialogProps) {
  const woForm = useForm<WorkOrderFormValues>({
    resolver: zodResolver(workOrderFormSchema),
    defaultValues: {
      woNo: '',
      productItemId: '',
      bomId: '',
      plannedQty: '1.00',
      salesOrderRef: '',
    },
  });

  const firstBomId = boms[0]?.id ?? '';
  const firstBomProductId = boms[0]?.productItemId ?? '';

  useEffect(() => {
    if (!open) return;
    if (editingWo) {
      woForm.reset({
        woNo: editingWo.woNo,
        productItemId: editingWo.productItemId,
        bomId: editingWo.bomId,
        plannedQty: editingWo.plannedQty,
        salesOrderRef: editingWo.salesOrderRef ?? '',
      });
    } else {
      woForm.reset({
        woNo: `WO-${new Date().getFullYear()}-${String(Math.floor(100 + Math.random() * 900))}`,
        productItemId: firstBomProductId,
        bomId: firstBomId,
        plannedQty: '1.00',
        salesOrderRef: '',
      });
    }
  }, [open, editingWo, firstBomId, firstBomProductId, woForm]);

  const watchedWoProductId = woForm.watch('productItemId');
  const bomSelectOptions = useMemo(() => {
    const matching = watchedWoProductId
      ? boms.filter((b) => b.productItemId === watchedWoProductId)
      : boms;
    const pool = matching.length > 0 ? matching : boms;
    return pool.map((b) => ({
      value: b.id,
      label: `${b.code} (v${b.version}) — ${formatItem(b.productItemId)}`,
    }));
  }, [boms, watchedWoProductId, formatItem]);

  const saveWoMutation = useMutation({
    mutationFn: (vals: WorkOrderFormValues) => {
      const payload = {
        woNo: vals.woNo,
        productItemId: vals.productItemId,
        bomId: vals.bomId,
        plannedQty: vals.plannedQty,
        salesOrderRef: vals.salesOrderRef?.trim() || undefined,
      };
      if (editingWo) {
        return updateWorkOrder(editingWo.id, editingWo.rowVersion, payload);
      }
      return createWorkOrder(payload);
    },
    onSuccess: (saved) => {
      toast.success(
        editingWo ? `Work order ${saved.woNo} updated` : `Work order ${saved.woNo} created`
      );
      onSaved();
    },
    onError: (err) => {
      if (applyApiErrorsToForm(err, woForm.setError) === 0) {
        showManufacturingError(err, 'Failed to save work order');
      }
    },
  });

  return (
    <AppDialog
      open={open}
      onOpenChange={onOpenChange}
      title={editingWo ? `Edit Work Order: ${editingWo.woNo}` : 'New Work Order'}
      description="Schedule manufacturing output against a registered Bill of Materials."
      size="md"
      footer={
        <>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            Cancel
          </Button>
          <Button
            variant="primary"
            isLoading={saveWoMutation.isPending}
            onClick={woForm.handleSubmit((vals) => saveWoMutation.mutate(vals))}
          >
            {editingWo ? 'Update Work Order' : 'Create Work Order'}
          </Button>
        </>
      }
    >
      <form
        className="space-y-4"
        onSubmit={woForm.handleSubmit((vals) => saveWoMutation.mutate(vals))}
      >
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <FormField label="WO Number" required error={woForm.formState.errors.woNo?.message}>
            <Input
              disabled={Boolean(editingWo)}
              error={Boolean(woForm.formState.errors.woNo)}
              {...woForm.register('woNo')}
            />
          </FormField>
          <FormField
            label="Sales Order Ref"
            error={woForm.formState.errors.salesOrderRef?.message}
          >
            <Input placeholder="Optional SO ref..." {...woForm.register('salesOrderRef')} />
          </FormField>
        </div>

        <FormField
          label="Finished Product Item"
          required
          error={woForm.formState.errors.productItemId?.message}
        >
          {itemOptions.length > 0 ? (
            <Controller
              control={woForm.control}
              name="productItemId"
              render={({ field }) => (
                <Combobox
                  value={field.value}
                  onValueChange={(nextProdId) => {
                    field.onChange(nextProdId);
                    const matchedBom = boms.find((b) => b.productItemId === nextProdId);
                    if (matchedBom) {
                      woForm.setValue('bomId', matchedBom.id);
                    }
                  }}
                  options={itemOptions}
                  placeholder="Select product item..."
                  error={Boolean(woForm.formState.errors.productItemId)}
                />
              )}
            />
          ) : (
            <Input
              placeholder="Paste Product Item UUID..."
              error={Boolean(woForm.formState.errors.productItemId)}
              {...woForm.register('productItemId')}
            />
          )}
        </FormField>

        <FormField
          label="Bill of Materials (BOM)"
          required
          error={woForm.formState.errors.bomId?.message}
        >
          {bomSelectOptions.length > 0 ? (
            <Controller
              control={woForm.control}
              name="bomId"
              render={({ field }) => (
                <Select
                  value={field.value}
                  onValueChange={field.onChange}
                  placeholder="Select BOM..."
                  options={bomSelectOptions}
                  error={Boolean(woForm.formState.errors.bomId)}
                />
              )}
            />
          ) : (
            <Input
              placeholder="Paste BOM UUID..."
              error={Boolean(woForm.formState.errors.bomId)}
              {...woForm.register('bomId')}
            />
          )}
        </FormField>

        <FormField
          label="Planned Quantity"
          required
          error={woForm.formState.errors.plannedQty?.message}
        >
          <Controller
            control={woForm.control}
            name="plannedQty"
            render={({ field }) => (
              <MoneyInput
                currency=""
                precision={2}
                value={field.value}
                onValueChange={field.onChange}
                error={Boolean(woForm.formState.errors.plannedQty)}
              />
            )}
          />
        </FormField>
      </form>
    </AppDialog>
  );
}

export interface CompleteWorkOrderDialogProps {
  completingWo: WorkOrderRecord | null;
  onClose: () => void;
  onCompleted: () => void;
}

export function CompleteWorkOrderDialog({
  completingWo,
  onClose,
  onCompleted,
}: CompleteWorkOrderDialogProps) {
  const completeForm = useForm<CompleteWorkOrderFormValues>({
    resolver: zodResolver(completeWorkOrderFormSchema),
    defaultValues: { producedQty: '1.00' },
  });

  const woId = completingWo?.id;
  const plannedQty = completingWo?.plannedQty;
  useEffect(() => {
    if (!woId) return;
    completeForm.reset({ producedQty: plannedQty || '1.00' });
  }, [woId, plannedQty, completeForm]);

  const completeWoMutation = useMutation({
    mutationFn: ({ wo, producedQty }: { wo: WorkOrderRecord; producedQty: string }) =>
      completeWorkOrder(wo.id, wo.rowVersion, { producedQty }),
    onSuccess: (updated) => {
      toast.success(`Work order ${updated.woNo} completed`);
      completeForm.reset();
      onCompleted();
    },
    onError: (err) => {
      if (applyApiErrorsToForm(err, completeForm.setError) === 0) {
        showManufacturingError(err, 'Failed to complete work order');
      }
    },
  });

  return (
    <AppDialog
      open={Boolean(completingWo)}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title={completingWo ? `Complete Work Order: ${completingWo.woNo}` : 'Complete Work Order'}
      description="Record finished output quantity to complete manufacturing."
      size="sm"
      footer={
        <>
          <Button variant="outline" onClick={onClose}>
            Cancel
          </Button>
          <Button
            variant="primary"
            isLoading={completeWoMutation.isPending}
            onClick={completeForm.handleSubmit((vals) => {
              if (completingWo) {
                completeWoMutation.mutate({ wo: completingWo, producedQty: vals.producedQty });
              }
            })}
          >
            Complete Production
          </Button>
        </>
      }
    >
      <form
        className="space-y-4"
        onSubmit={completeForm.handleSubmit((vals) => {
          if (completingWo) {
            completeWoMutation.mutate({ wo: completingWo, producedQty: vals.producedQty });
          }
        })}
      >
        <FormField
          label="Produced Quantity"
          required
          hint={`Planned target: ${completingWo?.plannedQty ?? '0'}`}
          error={completeForm.formState.errors.producedQty?.message}
        >
          <Controller
            control={completeForm.control}
            name="producedQty"
            render={({ field }) => (
              <MoneyInput
                currency=""
                precision={2}
                value={field.value}
                onValueChange={field.onChange}
                error={Boolean(completeForm.formState.errors.producedQty)}
              />
            )}
          />
        </FormField>
      </form>
    </AppDialog>
  );
}

export interface DeleteWorkOrderDialogProps {
  deletingWo: WorkOrderRecord | null;
  onClose: () => void;
  onDeleted: () => void;
}

export function DeleteWorkOrderDialog({
  deletingWo,
  onClose,
  onDeleted,
}: DeleteWorkOrderDialogProps) {
  const deleteWoMutation = useMutation({
    mutationFn: (wo: WorkOrderRecord) => deleteWorkOrder(wo.id, wo.rowVersion),
    onSuccess: () => {
      toast.success('Planned work order deleted');
      onDeleted();
    },
    onError: (err) => showManufacturingError(err, 'Failed to delete work order'),
  });

  return (
    <AppDialog
      open={Boolean(deletingWo)}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title="Delete Planned Work Order"
      description={deletingWo ? `Delete planned WO ${deletingWo.woNo}?` : undefined}
      size="sm"
      footer={
        <>
          <Button variant="outline" onClick={onClose}>
            Cancel
          </Button>
          <Button
            variant="danger"
            isLoading={deleteWoMutation.isPending}
            onClick={() => deletingWo && deleteWoMutation.mutate(deletingWo)}
          >
            Delete WO
          </Button>
        </>
      }
    >
      <p className="text-sm text-slate-600 dark:text-slate-300">
        Optimistic concurrency check:{' '}
        <code className="font-mono text-xs">v{deletingWo?.rowVersion}</code>.
      </p>
    </AppDialog>
  );
}
