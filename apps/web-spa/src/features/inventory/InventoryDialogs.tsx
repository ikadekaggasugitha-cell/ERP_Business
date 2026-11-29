import { useEffect } from 'react';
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
import { Select, type SelectOption } from '../../components/ui/Select';
import { SideDrawer } from '../../components/ui/SideDrawer';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { applyApiErrorsToForm } from '../../lib/api';
import { formatNumber } from '../../lib/decimal';
import { createReservation, createWarehouse, issueReservation, releaseReservation } from './api';
import { RESERVATION_BADGE_TONE, shortId, showInventoryError } from './helpers';
import {
  issueReservationFormSchema,
  reservationFormSchema,
  warehouseFormSchema,
  type IssueReservationFormValues,
  type ReservationFormValues,
  type WarehouseFormValues,
} from './schemas';
import type { ReservationRecord } from './types';

export interface CreateWarehouseDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  organizationRefId?: string;
  onCreated: () => void;
}

export function CreateWarehouseDialog({
  open,
  onOpenChange,
  organizationRefId,
  onCreated,
}: CreateWarehouseDialogProps) {
  const warehouseForm = useForm<WarehouseFormValues>({
    resolver: zodResolver(warehouseFormSchema),
    defaultValues: { code: '', name: '' },
  });

  useEffect(() => {
    if (!open) return;
    warehouseForm.reset({ code: '', name: '' });
  }, [open, warehouseForm]);

  const createWarehouseMutation = useMutation({
    mutationFn: (vals: WarehouseFormValues) =>
      createWarehouse({
        code: vals.code,
        name: vals.name,
        organizationRefId,
      }),
    onSuccess: (created) => {
      toast.success(`Warehouse ${created.code} created`);
      warehouseForm.reset();
      onCreated();
    },
    onError: (err) => {
      if (applyApiErrorsToForm(err, warehouseForm.setError) === 0) {
        showInventoryError(err, 'Failed to create warehouse');
      }
    },
  });

  return (
    <AppDialog
      open={open}
      onOpenChange={onOpenChange}
      title="New Warehouse"
      description="Register a storage location in Inventory Service."
      size="sm"
      footer={
        <>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            Cancel
          </Button>
          <Button
            variant="primary"
            isLoading={createWarehouseMutation.isPending}
            onClick={warehouseForm.handleSubmit((vals) => createWarehouseMutation.mutate(vals))}
          >
            Create Warehouse
          </Button>
        </>
      }
    >
      <form
        className="space-y-4"
        onSubmit={warehouseForm.handleSubmit((vals) => createWarehouseMutation.mutate(vals))}
      >
        <FormField
          label="Warehouse Code"
          htmlFor="wh-code"
          required
          error={warehouseForm.formState.errors.code?.message}
        >
          <Input
            id="wh-code"
            placeholder="e.g. WH-JKT-01"
            error={Boolean(warehouseForm.formState.errors.code)}
            {...warehouseForm.register('code')}
          />
        </FormField>
        <FormField
          label="Warehouse Name"
          htmlFor="wh-name"
          required
          error={warehouseForm.formState.errors.name?.message}
        >
          <Input
            id="wh-name"
            placeholder="e.g. Jakarta Main Distribution Center"
            error={Boolean(warehouseForm.formState.errors.name)}
            {...warehouseForm.register('name')}
          />
        </FormField>
      </form>
    </AppDialog>
  );
}

export interface CreateReservationDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  defaultWarehouseId: string;
  warehouseSelectOptions: SelectOption[];
  itemComboboxOptions: ComboboxOption[];
  onCreated: () => void;
}

export function CreateReservationDialog({
  open,
  onOpenChange,
  defaultWarehouseId,
  warehouseSelectOptions,
  itemComboboxOptions,
  onCreated,
}: CreateReservationDialogProps) {
  const reservationForm = useForm<ReservationFormValues>({
    resolver: zodResolver(reservationFormSchema),
    defaultValues: {
      warehouseId: '',
      itemId: '',
      reservedQty: '1.0000',
      salesOrderRef: '',
    },
  });

  useEffect(() => {
    if (!open) return;
    reservationForm.reset({
      warehouseId: defaultWarehouseId,
      itemId: '',
      reservedQty: '1.0000',
      salesOrderRef: '',
    });
  }, [open, defaultWarehouseId, reservationForm]);

  const createReservationMutation = useMutation({
    mutationFn: (vals: ReservationFormValues) =>
      createReservation({
        warehouseId: vals.warehouseId,
        itemId: vals.itemId,
        reservedQty: vals.reservedQty,
        salesOrderRef: vals.salesOrderRef?.trim() || undefined,
      }),
    onSuccess: () => {
      toast.success('Stock reservation created');
      reservationForm.reset();
      onCreated();
    },
    onError: (err) => {
      if (applyApiErrorsToForm(err, reservationForm.setError) === 0) {
        showInventoryError(err, 'Failed to create reservation');
      }
    },
  });

  return (
    <AppDialog
      open={open}
      onOpenChange={onOpenChange}
      title="New Stock Reservation"
      description="Lock available warehouse stock for a sales or manufacturing demand."
      size="md"
      footer={
        <>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            Cancel
          </Button>
          <Button
            variant="primary"
            isLoading={createReservationMutation.isPending}
            onClick={reservationForm.handleSubmit((vals) => createReservationMutation.mutate(vals))}
          >
            Reserve Stock
          </Button>
        </>
      }
    >
      <form
        className="space-y-4"
        onSubmit={reservationForm.handleSubmit((vals) => createReservationMutation.mutate(vals))}
      >
        <FormField
          label="Warehouse"
          required
          error={reservationForm.formState.errors.warehouseId?.message}
        >
          <Controller
            control={reservationForm.control}
            name="warehouseId"
            render={({ field }) => (
              <Select
                value={field.value}
                onValueChange={field.onChange}
                placeholder="Select warehouse..."
                options={warehouseSelectOptions}
                error={Boolean(reservationForm.formState.errors.warehouseId)}
              />
            )}
          />
        </FormField>

        <FormField
          label="Item / SKU"
          required
          error={reservationForm.formState.errors.itemId?.message}
        >
          {itemComboboxOptions.length > 0 ? (
            <Controller
              control={reservationForm.control}
              name="itemId"
              render={({ field }) => (
                <Combobox
                  value={field.value}
                  onValueChange={field.onChange}
                  options={itemComboboxOptions}
                  placeholder="Select item..."
                  error={Boolean(reservationForm.formState.errors.itemId)}
                />
              )}
            />
          ) : (
            <Input
              placeholder="Paste Item UUID..."
              error={Boolean(reservationForm.formState.errors.itemId)}
              {...reservationForm.register('itemId')}
            />
          )}
        </FormField>

        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <FormField
            label="Reserved Quantity"
            required
            error={reservationForm.formState.errors.reservedQty?.message}
          >
            <Controller
              control={reservationForm.control}
              name="reservedQty"
              render={({ field }) => (
                <MoneyInput
                  currency=""
                  precision={4}
                  value={field.value}
                  onValueChange={field.onChange}
                  error={Boolean(reservationForm.formState.errors.reservedQty)}
                />
              )}
            />
          </FormField>

          <FormField
            label="Sales Order Ref"
            error={reservationForm.formState.errors.salesOrderRef?.message}
          >
            <Input placeholder="e.g. SO-2026-0042" {...reservationForm.register('salesOrderRef')} />
          </FormField>
        </div>
      </form>
    </AppDialog>
  );
}

export interface IssueReservationDialogProps {
  issuingReservation: ReservationRecord | null;
  onClose: () => void;
  formatItemLabel: (itemId: string) => string;
  formatWarehouseLabel: (whId: string) => string;
  onIssued: () => void;
}

export function IssueReservationDialog({
  issuingReservation,
  onClose,
  formatItemLabel,
  formatWarehouseLabel,
  onIssued,
}: IssueReservationDialogProps) {
  const issueForm = useForm<IssueReservationFormValues>({
    resolver: zodResolver(issueReservationFormSchema),
    defaultValues: { amount: '' },
  });

  const resvId = issuingReservation?.id;
  const resvQty = issuingReservation?.reservedQty;

  useEffect(() => {
    if (!resvId) return;
    issueForm.reset({ amount: resvQty ?? '' });
  }, [resvId, resvQty, issueForm]);

  const issueReservationMutation = useMutation({
    mutationFn: ({ resv, amount }: { resv: ReservationRecord; amount?: string }) =>
      issueReservation(resv.id, resv.rowVersion, { amount }),
    onSuccess: (updated) => {
      toast.success(`Reservation updated to ${updated.status}`);
      issueForm.reset();
      onIssued();
    },
    onError: (err) => showInventoryError(err, 'Failed to issue reserved stock'),
  });

  return (
    <AppDialog
      open={Boolean(issuingReservation)}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title="Issue Reserved Stock"
      description={
        issuingReservation
          ? `Consume reserved stock for ${formatItemLabel(issuingReservation.itemId)} at ${formatWarehouseLabel(issuingReservation.warehouseId)}.`
          : undefined
      }
      size="sm"
      footer={
        <>
          <Button variant="outline" onClick={onClose}>
            Cancel
          </Button>
          <Button
            variant="primary"
            isLoading={issueReservationMutation.isPending}
            onClick={issueForm.handleSubmit((vals) => {
              if (issuingReservation) {
                issueReservationMutation.mutate({
                  resv: issuingReservation,
                  amount: vals.amount,
                });
              }
            })}
          >
            Confirm Issue
          </Button>
        </>
      }
    >
      <form
        className="space-y-4"
        onSubmit={issueForm.handleSubmit((vals) => {
          if (issuingReservation) {
            issueReservationMutation.mutate({
              resv: issuingReservation,
              amount: vals.amount,
            });
          }
        })}
      >
        <FormField
          label="Issue Quantity"
          hint={`Reserved quantity: ${issuingReservation?.reservedQty ?? '0'}`}
          error={issueForm.formState.errors.amount?.message}
        >
          <Controller
            control={issueForm.control}
            name="amount"
            render={({ field }) => (
              <MoneyInput
                currency=""
                precision={4}
                value={field.value ?? ''}
                onValueChange={field.onChange}
                error={Boolean(issueForm.formState.errors.amount)}
              />
            )}
          />
        </FormField>
      </form>
    </AppDialog>
  );
}

export interface ReleaseReservationDialogProps {
  releasingReservation: ReservationRecord | null;
  onClose: () => void;
  formatItemLabel: (itemId: string) => string;
  onReleased: () => void;
}

export function ReleaseReservationDialog({
  releasingReservation,
  onClose,
  formatItemLabel,
  onReleased,
}: ReleaseReservationDialogProps) {
  const releaseReservationMutation = useMutation({
    mutationFn: (resv: ReservationRecord) => releaseReservation(resv.id, resv.rowVersion),
    onSuccess: (updated) => {
      toast.success(`Reservation ${updated.status}`);
      onReleased();
    },
    onError: (err) => showInventoryError(err, 'Failed to release reservation'),
  });

  return (
    <AppDialog
      open={Boolean(releasingReservation)}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title="Release Stock Reservation"
      description="Return reserved quantity back to available stock?"
      size="sm"
      footer={
        <>
          <Button variant="outline" onClick={onClose}>
            Cancel
          </Button>
          <Button
            variant="danger"
            isLoading={releaseReservationMutation.isPending}
            onClick={() =>
              releasingReservation && releaseReservationMutation.mutate(releasingReservation)
            }
          >
            Release Reservation
          </Button>
        </>
      }
    >
      {releasingReservation ? (
        <p className="text-sm text-slate-600 dark:text-slate-300">
          Item: <strong>{formatItemLabel(releasingReservation.itemId)}</strong> · Qty:{' '}
          <strong className="font-money">{releasingReservation.reservedQty}</strong>
        </p>
      ) : null}
    </AppDialog>
  );
}

export interface ReservationDetailDrawerProps {
  selectedReservation: ReservationRecord | null;
  onClose: () => void;
  canWrite: boolean;
  locale: 'id' | 'en';
  formatItemLabel: (itemId: string) => string;
  formatWarehouseLabel: (whId: string) => string;
  onRelease: (resv: ReservationRecord) => void;
  onIssue: (resv: ReservationRecord) => void;
}

export function ReservationDetailDrawer({
  selectedReservation,
  onClose,
  canWrite,
  locale,
  formatItemLabel,
  formatWarehouseLabel,
  onRelease,
  onIssue,
}: ReservationDetailDrawerProps) {
  return (
    <SideDrawer
      open={Boolean(selectedReservation)}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title="Reservation Details"
      description={selectedReservation ? `ID ${shortId(selectedReservation.id)}` : undefined}
      footer={
        selectedReservation && canWrite && selectedReservation.status === 'Reserved' ? (
          <>
            <Button variant="outline" size="sm" onClick={() => onRelease(selectedReservation)}>
              Release
            </Button>
            <Button variant="primary" size="sm" onClick={() => onIssue(selectedReservation)}>
              Issue Stock
            </Button>
          </>
        ) : undefined
      }
    >
      {selectedReservation ? (
        <div className="space-y-3 rounded-xl border border-slate-200 bg-slate-50 p-4 text-sm dark:border-slate-800 dark:bg-slate-900">
          <div className="flex justify-between">
            <span className="text-xs text-slate-500">Status</span>
            <StatusBadge
              status={selectedReservation.status.toUpperCase()}
              label={selectedReservation.status}
              tone={RESERVATION_BADGE_TONE[selectedReservation.status] ?? 'neutral'}
            />
          </div>
          <div>
            <span className="text-xs text-slate-500">Item</span>
            <p className="font-medium">{formatItemLabel(selectedReservation.itemId)}</p>
          </div>
          <div>
            <span className="text-xs text-slate-500">Warehouse</span>
            <p className="font-medium">{formatWarehouseLabel(selectedReservation.warehouseId)}</p>
          </div>
          <div className="flex justify-between">
            <span className="text-xs text-slate-500">Reserved Quantity</span>
            <span className="font-money font-semibold">
              {formatNumber(selectedReservation.reservedQty, 4, locale)}
            </span>
          </div>
          <div className="flex justify-between">
            <span className="text-xs text-slate-500">Sales Order Ref</span>
            <span className="font-mono text-xs">{selectedReservation.salesOrderRef || '—'}</span>
          </div>
          <div className="flex justify-between">
            <span className="text-xs text-slate-500">Concurrency Version</span>
            <span className="font-mono text-xs">v{selectedReservation.rowVersion}</span>
          </div>
        </div>
      ) : null}
    </SideDrawer>
  );
}
