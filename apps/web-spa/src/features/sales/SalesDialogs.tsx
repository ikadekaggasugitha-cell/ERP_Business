import { useEffect } from 'react';
import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation } from '@tanstack/react-query';
import { Controller, useForm } from 'react-hook-form';
import { toast } from 'sonner';
import { AppDialog } from '../../components/ui/AppDialog';
import { Button } from '../../components/ui/Button';
import { FormField } from '../../components/ui/FormField';
import { Input } from '../../components/ui/Input';
import { Select, type SelectOption } from '../../components/ui/Select';
import { applyApiErrorsToForm } from '../../lib/api';
import { confirmSalesOrder, createDelivery, deleteSalesOrder } from './api';
import { showApiError } from '../../lib/feature-utils';
import {
  confirmSalesOrderFormSchema,
  createDeliveryFormSchema,
  type ConfirmSalesOrderFormValues,
  type CreateDeliveryFormValues,
} from './schemas';
import type { SalesOrderRecord } from './types';

export interface ConfirmSalesOrderDialogProps {
  confirmingSo: SalesOrderRecord | null;
  onClose: () => void;
  warehouseOptions: SelectOption[];
  defaultWarehouseId: string;
  onConfirmed: () => void;
}

export function ConfirmSalesOrderDialog({
  confirmingSo,
  onClose,
  warehouseOptions,
  defaultWarehouseId,
  onConfirmed,
}: ConfirmSalesOrderDialogProps) {
  const confirmForm = useForm<ConfirmSalesOrderFormValues>({
    resolver: zodResolver(confirmSalesOrderFormSchema),
    defaultValues: { warehouseId: '', overrideCredit: false },
  });

  const soId = confirmingSo?.id;
  useEffect(() => {
    if (!soId) return;
    confirmForm.reset({ warehouseId: defaultWarehouseId, overrideCredit: false });
  }, [soId, defaultWarehouseId, confirmForm]);

  const confirmSoMutation = useMutation({
    mutationFn: ({
      so,
      warehouseId,
      overrideCredit,
    }: {
      so: SalesOrderRecord;
      warehouseId?: string;
      overrideCredit?: boolean;
    }) =>
      confirmSalesOrder(so.id, so.rowVersion, {
        warehouseId: warehouseId?.trim() || undefined,
        overrideCredit: Boolean(overrideCredit),
      }),
    onSuccess: (updated) => {
      toast.success(`Sales order ${updated.soNo} confirmed`);
      onConfirmed();
    },
    onError: (err) => showApiError(err, 'Failed to confirm sales order'),
  });

  return (
    <AppDialog
      open={Boolean(confirmingSo)}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title={confirmingSo ? `Confirm Order: ${confirmingSo.soNo}` : 'Confirm Sales Order'}
      description="Lock customer order and optionally specify fulfillment warehouse."
      size="sm"
      footer={
        <>
          <Button variant="outline" onClick={onClose}>
            Cancel
          </Button>
          <Button
            variant="primary"
            isLoading={confirmSoMutation.isPending}
            onClick={confirmForm.handleSubmit((vals) => {
              if (confirmingSo) {
                confirmSoMutation.mutate({
                  so: confirmingSo,
                  warehouseId: vals.warehouseId,
                  overrideCredit: vals.overrideCredit,
                });
              }
            })}
          >
            Confirm Sales Order
          </Button>
        </>
      }
    >
      <form
        className="space-y-4"
        onSubmit={confirmForm.handleSubmit((vals) => {
          if (confirmingSo) {
            confirmSoMutation.mutate({
              so: confirmingSo,
              warehouseId: vals.warehouseId,
              overrideCredit: vals.overrideCredit,
            });
          }
        })}
      >
        <FormField label="Fulfillment Warehouse (Optional)">
          {warehouseOptions.length > 0 ? (
            <Controller
              control={confirmForm.control}
              name="warehouseId"
              render={({ field }) => (
                <Select
                  value={field.value || 'NONE'}
                  onValueChange={(v) => field.onChange(v === 'NONE' ? '' : v)}
                  options={[
                    { value: 'NONE', label: 'Default / Specify at Delivery' },
                    ...warehouseOptions,
                  ]}
                />
              )}
            />
          ) : (
            <Input
              placeholder="Optional Warehouse UUID..."
              {...confirmForm.register('warehouseId')}
            />
          )}
        </FormField>

        <label className="flex items-center gap-2 rounded-lg border border-border bg-surface-alt px-3 py-2 text-xs text-ink cursor-pointer">
          <input type="checkbox" {...confirmForm.register('overrideCredit')} />
          <span>Override Customer Credit Hold / Limit Check (Supervisor)</span>
        </label>
      </form>
    </AppDialog>
  );
}

export interface CreateDeliveryDialogProps {
  deliveringSo: SalesOrderRecord | null;
  onClose: () => void;
  warehouseOptions: SelectOption[];
  defaultWarehouseId: string;
  onDelivered: () => void;
}

export function CreateDeliveryDialog({
  deliveringSo,
  onClose,
  warehouseOptions,
  defaultWarehouseId,
  onDelivered,
}: CreateDeliveryDialogProps) {
  const deliveryForm = useForm<CreateDeliveryFormValues>({
    resolver: zodResolver(createDeliveryFormSchema),
    defaultValues: {
      deliveryNo: '',
      warehouseId: '',
      deliveryDate: new Date().toISOString().slice(0, 10),
    },
  });

  const soId = deliveringSo?.id;
  const soNo = deliveringSo?.soNo;
  useEffect(() => {
    if (!soId || !soNo) return;
    deliveryForm.reset({
      deliveryNo: `DO-${soNo}`,
      warehouseId: defaultWarehouseId,
      deliveryDate: new Date().toISOString().slice(0, 10),
    });
  }, [soId, soNo, defaultWarehouseId, deliveryForm]);

  const createDeliveryMutation = useMutation({
    mutationFn: ({
      so,
      vals,
    }: {
      so: SalesOrderRecord;
      vals: CreateDeliveryFormValues;
    }) =>
      createDelivery(so.id, so.rowVersion, {
        deliveryNo: vals.deliveryNo?.trim() || undefined,
        warehouseId: vals.warehouseId?.trim() || undefined,
        deliveryDate: vals.deliveryDate,
      }),
    onSuccess: (del) => {
      toast.success(`Delivery ${del.deliveryNo} created`);
      onDelivered();
    },
    onError: (err) => {
      if (applyApiErrorsToForm(err, deliveryForm.setError) === 0) {
        showApiError(err, 'Failed to create delivery');
      }
    },
  });

  return (
    <AppDialog
      open={Boolean(deliveringSo)}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title={deliveringSo ? `Create Delivery: ${deliveringSo.soNo}` : 'Create Delivery'}
      description="Dispatch goods from warehouse and transition sales order to Delivered."
      size="md"
      footer={
        <>
          <Button variant="outline" onClick={onClose}>
            Cancel
          </Button>
          <Button
            variant="primary"
            isLoading={createDeliveryMutation.isPending}
            onClick={deliveryForm.handleSubmit((vals) => {
              if (deliveringSo) {
                createDeliveryMutation.mutate({ so: deliveringSo, vals });
              }
            })}
          >
            Post Delivery
          </Button>
        </>
      }
    >
      <form
        className="space-y-4"
        onSubmit={deliveryForm.handleSubmit((vals) => {
          if (deliveringSo) {
            createDeliveryMutation.mutate({ so: deliveringSo, vals });
          }
        })}
      >
        <FormField
          label="Dispatch Warehouse"
          error={deliveryForm.formState.errors.warehouseId?.message}
        >
          {warehouseOptions.length > 0 ? (
            <Controller
              control={deliveryForm.control}
              name="warehouseId"
              render={({ field }) => (
                <Select
                  value={field.value || 'NONE'}
                  onValueChange={(v) => field.onChange(v === 'NONE' ? '' : v)}
                  options={[{ value: 'NONE', label: 'Use Default Warehouse' }, ...warehouseOptions]}
                />
              )}
            />
          ) : (
            <Input
              placeholder="Optional Warehouse UUID..."
              {...deliveryForm.register('warehouseId')}
            />
          )}
        </FormField>

        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <FormField
            label="Delivery Number"
            error={deliveryForm.formState.errors.deliveryNo?.message}
          >
            <Input placeholder="DO-2026-001" {...deliveryForm.register('deliveryNo')} />
          </FormField>
          <FormField
            label="Delivery Date"
            required
            error={deliveryForm.formState.errors.deliveryDate?.message}
          >
            <Input
              type="date"
              error={Boolean(deliveryForm.formState.errors.deliveryDate)}
              {...deliveryForm.register('deliveryDate')}
            />
          </FormField>
        </div>
      </form>
    </AppDialog>
  );
}

export interface DeleteSalesOrderDialogProps {
  deletingSo: SalesOrderRecord | null;
  onClose: () => void;
  onDeleted: () => void;
}

export function DeleteSalesOrderDialog({
  deletingSo,
  onClose,
  onDeleted,
}: DeleteSalesOrderDialogProps) {
  const deleteSoMutation = useMutation({
    mutationFn: (so: SalesOrderRecord) => deleteSalesOrder(so.id, so.rowVersion),
    onSuccess: () => {
      toast.success('Draft sales order deleted');
      onDeleted();
    },
    onError: (err) => showApiError(err, 'Failed to delete sales order'),
  });

  return (
    <AppDialog
      open={Boolean(deletingSo)}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title="Delete Draft Sales Order"
      description={deletingSo ? `Delete draft sales order ${deletingSo.soNo}?` : undefined}
      size="sm"
      footer={
        <>
          <Button variant="outline" onClick={onClose}>
            Cancel
          </Button>
          <Button
            variant="danger"
            isLoading={deleteSoMutation.isPending}
            onClick={() => deletingSo && deleteSoMutation.mutate(deletingSo)}
          >
            Delete SO
          </Button>
        </>
      }
    >
      <p className="text-sm text-ink-2">
        Optimistic concurrency check:{' '}
        <code className="font-mono text-xs">v{deletingSo?.rowVersion}</code>.
      </p>
    </AppDialog>
  );
}
