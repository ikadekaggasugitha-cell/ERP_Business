import { useEffect } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Controller, useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { toast } from 'sonner';
import { AppDialog } from '../../components/ui/AppDialog';
import { Button } from '../../components/ui/Button';
import { FormField } from '../../components/ui/FormField';
import { Input } from '../../components/ui/Input';
import { Select } from '../../components/ui/Select';
import { Switch } from '../../components/ui/Switch';
import { applyApiErrorsToForm } from '../../lib/api';
import { createItem, createParty, deleteItem, deleteParty, updateItem, updateParty } from './api';
import { showMutationError } from './masterdata-helpers';
import {
  itemFormSchema,
  partyFormSchema,
  type ItemFormValues,
  type PartyFormValues,
} from './schemas';
import type { ItemRecord, PartyRecord } from './types';

export interface PartyFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  editingParty: PartyRecord | null;
  onSaved: () => void;
}

export function PartyFormDialog({
  open,
  onOpenChange,
  editingParty,
  onSaved,
}: PartyFormDialogProps) {
  const queryClient = useQueryClient();

  const partyForm = useForm<PartyFormValues>({
    resolver: zodResolver(partyFormSchema),
    defaultValues: {
      code: '',
      name: '',
      partyType: 'vendor',
      taxId: '',
      isShared: false,
      includePrimaryAddress: false,
      addressType: 'billing',
      line1: '',
      city: '',
      postalCode: '',
      countryCode: 'ID',
    },
  });

  useEffect(() => {
    if (!open) return;
    if (editingParty) {
      partyForm.reset({
        code: editingParty.code,
        name: editingParty.name,
        partyType: editingParty.partyType,
        taxId: editingParty.taxId ?? '',
        isShared: editingParty.isShared,
        includePrimaryAddress: false,
        addressType: 'billing',
        line1: '',
        city: '',
        postalCode: '',
        countryCode: 'ID',
      });
    } else {
      partyForm.reset({
        code: '',
        name: '',
        partyType: 'vendor',
        taxId: '',
        isShared: false,
        includePrimaryAddress: false,
        addressType: 'billing',
        line1: '',
        city: '',
        postalCode: '',
        countryCode: 'ID',
      });
    }
  }, [open, editingParty, partyForm]);

  const savePartyMutation = useMutation({
    mutationFn: async (values: PartyFormValues) => {
      if (editingParty) {
        return updateParty(editingParty.id, editingParty.rowVersion, {
          code: values.code,
          name: values.name,
          partyType: values.partyType,
          taxId: values.taxId?.trim() || undefined,
          isShared: values.isShared,
        });
      }
      return createParty({
        code: values.code,
        name: values.name,
        partyType: values.partyType,
        taxId: values.taxId?.trim() || undefined,
        isShared: values.isShared,
        addresses: values.includePrimaryAddress
          ? [
              {
                addressType: values.addressType,
                line1: values.line1.trim(),
                city: values.city?.trim() || undefined,
                postalCode: values.postalCode?.trim() || undefined,
                countryCode: values.countryCode?.trim() || undefined,
                isPrimary: true,
              },
            ]
          : undefined,
      });
    },
    onSuccess: (saved) => {
      toast.success(editingParty ? `Party ${saved.code} updated` : `Party ${saved.code} created`);
      onSaved();
      void queryClient.invalidateQueries({ queryKey: ['business-partners'] });
    },
    onError: (err) => {
      const mapped = applyApiErrorsToForm(err, partyForm.setError);
      if (mapped === 0) {
        showMutationError(err, 'Failed to save business partner');
      }
    },
  });

  const includeAddress = partyForm.watch('includePrimaryAddress');

  return (
    <AppDialog
      open={open}
      onOpenChange={onOpenChange}
      title={editingParty ? `Edit Partner: ${editingParty.code}` : 'New Business Partner'}
      description={
        editingParty
          ? 'Update partner profile using optimistic concurrency.'
          : 'Register a vendor, customer, or dual-role partner in Master Data.'
      }
      size="lg"
      footer={
        <>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            Cancel
          </Button>
          <Button
            variant="primary"
            isLoading={savePartyMutation.isPending}
            onClick={partyForm.handleSubmit((vals) => savePartyMutation.mutate(vals))}
          >
            {editingParty ? 'Save Changes' : 'Create Partner'}
          </Button>
        </>
      }
    >
      <form
        className="space-y-4"
        onSubmit={partyForm.handleSubmit((vals) => savePartyMutation.mutate(vals))}
      >
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <FormField
            label="Partner Code"
            htmlFor="party-code"
            required
            error={partyForm.formState.errors.code?.message}
          >
            <Input
              id="party-code"
              placeholder="e.g. VND-001"
              disabled={Boolean(editingParty)}
              error={Boolean(partyForm.formState.errors.code)}
              {...partyForm.register('code')}
            />
          </FormField>

          <FormField
            label="Partner Role"
            htmlFor="party-type"
            required
            error={partyForm.formState.errors.partyType?.message}
          >
            <Controller
              control={partyForm.control}
              name="partyType"
              render={({ field }) => (
                <Select
                  id="party-type"
                  value={field.value}
                  onValueChange={field.onChange}
                  options={[
                    { value: 'vendor', label: 'Vendor (Supplier)' },
                    { value: 'customer', label: 'Customer (Buyer)' },
                    { value: 'both', label: 'Both (Vendor & Customer)' },
                  ]}
                />
              )}
            />
          </FormField>
        </div>

        <FormField
          label="Legal Name"
          htmlFor="party-name"
          required
          error={partyForm.formState.errors.name?.message}
        >
          <Input
            id="party-name"
            placeholder="e.g. PT Baja Nusantara"
            error={Boolean(partyForm.formState.errors.name)}
            {...partyForm.register('name')}
          />
        </FormField>

        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <FormField
            label="Tax ID (NPWP)"
            htmlFor="party-taxId"
            error={partyForm.formState.errors.taxId?.message}
          >
            <Input
              id="party-taxId"
              placeholder="01.234.567.8-901.000"
              error={Boolean(partyForm.formState.errors.taxId)}
              {...partyForm.register('taxId')}
            />
          </FormField>

          <FormField label="Cross-Entity Visibility">
            <div className="flex h-9 items-center rounded-lg border border-slate-200 px-3 dark:border-slate-700">
              <Controller
                control={partyForm.control}
                name="isShared"
                render={({ field }) => (
                  <Switch
                    checked={field.value}
                    onCheckedChange={field.onChange}
                    label="Share across organizations"
                  />
                )}
              />
            </div>
          </FormField>
        </div>

        {!editingParty ? (
          <div className="space-y-3 rounded-xl border border-slate-200 bg-slate-50/70 p-4 dark:border-slate-800 dark:bg-slate-900/60">
            <Controller
              control={partyForm.control}
              name="includePrimaryAddress"
              render={({ field }) => (
                <Switch
                  checked={field.value}
                  onCheckedChange={field.onChange}
                  label="Attach primary address on creation"
                />
              )}
            />

            {includeAddress ? (
              <div className="grid grid-cols-1 gap-3 pt-2 sm:grid-cols-2">
                <FormField label="Address Type">
                  <Controller
                    control={partyForm.control}
                    name="addressType"
                    render={({ field }) => (
                      <Select
                        value={field.value}
                        onValueChange={field.onChange}
                        options={[
                          { value: 'billing', label: 'Billing' },
                          { value: 'shipping', label: 'Shipping' },
                          { value: 'headquarters', label: 'Headquarters' },
                        ]}
                      />
                    )}
                  />
                </FormField>
                <FormField label="Country Code">
                  <Input placeholder="ID" {...partyForm.register('countryCode')} />
                </FormField>
                <FormField
                  label="Address Line 1"
                  required
                  className="sm:col-span-2"
                  error={partyForm.formState.errors.line1?.message}
                >
                  <Input
                    placeholder="Jl. Jend. Sudirman Kav. 52-53"
                    error={Boolean(partyForm.formState.errors.line1)}
                    {...partyForm.register('line1')}
                  />
                </FormField>
                <FormField label="City">
                  <Input placeholder="Jakarta Selatan" {...partyForm.register('city')} />
                </FormField>
                <FormField label="Postal Code">
                  <Input placeholder="12190" {...partyForm.register('postalCode')} />
                </FormField>
              </div>
            ) : null}
          </div>
        ) : null}
      </form>
    </AppDialog>
  );
}

export interface ItemFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  editingItem: ItemRecord | null;
  onSaved: () => void;
}

export function ItemFormDialog({
  open,
  onOpenChange,
  editingItem,
  onSaved,
}: ItemFormDialogProps) {
  const queryClient = useQueryClient();

  const itemForm = useForm<ItemFormValues>({
    resolver: zodResolver(itemFormSchema),
    defaultValues: {
      code: '',
      name: '',
      itemType: 'stock',
      baseUom: 'PCS',
    },
  });

  useEffect(() => {
    if (!open) return;
    if (editingItem) {
      itemForm.reset({
        code: editingItem.code,
        name: editingItem.name,
        itemType: editingItem.itemType,
        baseUom: editingItem.baseUom,
      });
    } else {
      itemForm.reset({
        code: '',
        name: '',
        itemType: 'stock',
        baseUom: 'PCS',
      });
    }
  }, [open, editingItem, itemForm]);

  const saveItemMutation = useMutation({
    mutationFn: async (values: ItemFormValues) => {
      if (editingItem) {
        return updateItem(editingItem.id, editingItem.rowVersion, {
          code: values.code,
          name: values.name,
          itemType: values.itemType,
          baseUom: values.baseUom,
        });
      }
      return createItem({
        code: values.code,
        name: values.name,
        itemType: values.itemType,
        baseUom: values.baseUom,
      });
    },
    onSuccess: (saved) => {
      toast.success(editingItem ? `Item ${saved.code} updated` : `Item ${saved.code} created`);
      onSaved();
      void queryClient.invalidateQueries({ queryKey: ['inventory-items'] });
    },
    onError: (err) => {
      const mapped = applyApiErrorsToForm(err, itemForm.setError);
      if (mapped === 0) {
        showMutationError(err, 'Failed to save item');
      }
    },
  });

  return (
    <AppDialog
      open={open}
      onOpenChange={onOpenChange}
      title={editingItem ? `Edit Item: ${editingItem.code}` : 'New Item / Material'}
      description="Register a stock SKU, service, or asset with its base unit of measure."
      size="md"
      footer={
        <>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            Cancel
          </Button>
          <Button
            variant="primary"
            isLoading={saveItemMutation.isPending}
            onClick={itemForm.handleSubmit((vals) => saveItemMutation.mutate(vals))}
          >
            {editingItem ? 'Save Changes' : 'Create Item'}
          </Button>
        </>
      }
    >
      <form
        className="space-y-4"
        onSubmit={itemForm.handleSubmit((vals) => saveItemMutation.mutate(vals))}
      >
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <FormField
            label="SKU Code"
            htmlFor="item-code"
            required
            error={itemForm.formState.errors.code?.message}
          >
            <Input
              id="item-code"
              placeholder="e.g. RM-STL-01"
              disabled={Boolean(editingItem)}
              error={Boolean(itemForm.formState.errors.code)}
              {...itemForm.register('code')}
            />
          </FormField>

          <FormField
            label="Item Type"
            htmlFor="item-type"
            required
            error={itemForm.formState.errors.itemType?.message}
          >
            <Controller
              control={itemForm.control}
              name="itemType"
              render={({ field }) => (
                <Select
                  id="item-type"
                  value={field.value}
                  onValueChange={field.onChange}
                  options={[
                    { value: 'stock', label: 'Stock (Physical Inventory)' },
                    { value: 'service', label: 'Service (Non-stock)' },
                    { value: 'asset', label: 'Asset (Capital Item)' },
                  ]}
                />
              )}
            />
          </FormField>
        </div>

        <FormField
          label="Item Name"
          htmlFor="item-name"
          required
          error={itemForm.formState.errors.name?.message}
        >
          <Input
            id="item-name"
            placeholder="e.g. Steel Coil 2mm Grade A"
            error={Boolean(itemForm.formState.errors.name)}
            {...itemForm.register('name')}
          />
        </FormField>

        <FormField
          label="Base UOM"
          htmlFor="item-uom"
          required
          hint="Unit code is normalized uppercase (e.g. PCS, KG, BOX, LTR)."
          error={itemForm.formState.errors.baseUom?.message}
        >
          <Input
            id="item-uom"
            placeholder="PCS"
            error={Boolean(itemForm.formState.errors.baseUom)}
            {...itemForm.register('baseUom')}
          />
        </FormField>
      </form>
    </AppDialog>
  );
}

export interface DeletePartyDialogProps {
  party: PartyRecord | null;
  onClose: () => void;
  onDeleted: () => void;
}

export function DeletePartyDialog({ party, onClose, onDeleted }: DeletePartyDialogProps) {
  const queryClient = useQueryClient();

  const deletePartyMutation = useMutation({
    mutationFn: (target: PartyRecord) => deleteParty(target.id, target.rowVersion),
    onSuccess: () => {
      toast.success('Business partner deleted');
      onDeleted();
      void queryClient.invalidateQueries({ queryKey: ['business-partners'] });
    },
    onError: (err) => showMutationError(err, 'Failed to delete business partner'),
  });

  return (
    <AppDialog
      open={Boolean(party)}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title="Delete Business Partner"
      description={
        party
          ? `Permanently delete ${party.code} (${party.name})? Active orders referencing this partner may block deletion.`
          : undefined
      }
      size="sm"
      footer={
        <>
          <Button variant="outline" onClick={onClose}>
            Cancel
          </Button>
          <Button
            variant="danger"
            isLoading={deletePartyMutation.isPending}
            onClick={() => party && deletePartyMutation.mutate(party)}
          >
            Delete Partner
          </Button>
        </>
      }
    >
      <p className="text-sm text-slate-600 dark:text-slate-300">
        This action sends an <code className="font-mono text-xs">If-Match: &quot;{party?.rowVersion}&quot;</code>{' '}
        precondition to prevent conflicting modifications.
      </p>
    </AppDialog>
  );
}

export interface DeleteItemDialogProps {
  item: ItemRecord | null;
  onClose: () => void;
  onDeleted: () => void;
}

export function DeleteItemDialog({ item, onClose, onDeleted }: DeleteItemDialogProps) {
  const queryClient = useQueryClient();

  const deleteItemMutation = useMutation({
    mutationFn: (target: ItemRecord) => deleteItem(target.id, target.rowVersion),
    onSuccess: () => {
      toast.success('Item deleted');
      onDeleted();
      void queryClient.invalidateQueries({ queryKey: ['inventory-items'] });
    },
    onError: (err) => showMutationError(err, 'Failed to delete item'),
  });

  return (
    <AppDialog
      open={Boolean(item)}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title="Delete Catalog Item"
      description={
        item ? `Permanently delete ${item.code} (${item.name})?` : undefined
      }
      size="sm"
      footer={
        <>
          <Button variant="outline" onClick={onClose}>
            Cancel
          </Button>
          <Button
            variant="danger"
            isLoading={deleteItemMutation.isPending}
            onClick={() => item && deleteItemMutation.mutate(item)}
          >
            Delete Item
          </Button>
        </>
      }
    >
      <p className="text-sm text-slate-600 dark:text-slate-300">
        Concurrency check: <code className="font-mono text-xs">v{item?.rowVersion}</code>.
      </p>
    </AppDialog>
  );
}
