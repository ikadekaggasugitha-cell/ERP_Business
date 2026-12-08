import { useEffect } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Controller, useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { toast } from 'sonner';
import { AppDialog } from '@/components/ui/AppDialog';
import { Button } from '@/components/ui/Button';
import { FormField } from '@/components/ui/FormField';
import { Input } from '@/components/ui/Input';
import { MoneyInput } from '@/components/ui/MoneyInput';
import { Select } from '@/components/ui/Select';
import { Switch } from '@/components/ui/Switch';
import { applyApiErrorsToForm } from '@/lib/api';
import { cleanOptional, showApiError } from '@/lib/feature-utils';
import { createParty, deleteParty, updateParty } from './api';
import { partyFormSchema, type PartyFormValues } from './schemas';
import type { PartyRecord } from './types';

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
      creditLimit: '0',
      paymentTermsDays: 30,
      currencyCode: 'IDR',
      isCreditBlocked: false,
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
        creditLimit: editingParty.creditLimit ?? '0',
        paymentTermsDays: editingParty.paymentTermsDays ?? 30,
        currencyCode: editingParty.currencyCode ?? 'IDR',
        isCreditBlocked: Boolean(editingParty.isCreditBlocked),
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
        creditLimit: '0',
        paymentTermsDays: 30,
        currencyCode: 'IDR',
        isCreditBlocked: false,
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
          taxId: cleanOptional(values.taxId),
          isShared: values.isShared,
          creditLimit: values.creditLimit || '0',
          paymentTermsDays: values.paymentTermsDays,
          currencyCode: values.currencyCode || 'IDR',
          isCreditBlocked: values.isCreditBlocked,
        });
      }
      return createParty({
        code: values.code,
        name: values.name,
        partyType: values.partyType,
        taxId: cleanOptional(values.taxId),
        isShared: values.isShared,
        creditLimit: values.creditLimit || '0',
        paymentTermsDays: values.paymentTermsDays,
        currencyCode: values.currencyCode || 'IDR',
        isCreditBlocked: values.isCreditBlocked,
        addresses: values.includePrimaryAddress
          ? [
              {
                addressType: values.addressType,
                line1: values.line1.trim(),
                city: cleanOptional(values.city),
                postalCode: cleanOptional(values.postalCode),
                countryCode: cleanOptional(values.countryCode),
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
        showApiError(err, 'Failed to save business partner');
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
            <div className="flex h-9 items-center rounded-lg border border-border px-3">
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

        <div className="grid grid-cols-1 gap-4 rounded-xl border border-border bg-surface-alt/60 p-3.5 sm:grid-cols-2">
          <FormField
            label="Credit Limit"
            htmlFor="party-creditLimit"
            error={partyForm.formState.errors.creditLimit?.message}
          >
            <Controller
              control={partyForm.control}
              name="creditLimit"
              render={({ field }) => (
                <MoneyInput
                  id="party-creditLimit"
                  currency={partyForm.watch('currencyCode') || 'IDR'}
                  precision={2}
                  value={field.value ?? '0'}
                  onValueChange={field.onChange}
                  error={Boolean(partyForm.formState.errors.creditLimit)}
                />
              )}
            />
          </FormField>

          <div className="grid grid-cols-2 gap-3">
            <FormField
              label="Terms (Days)"
              htmlFor="party-terms"
              error={partyForm.formState.errors.paymentTermsDays?.message}
            >
              <Input
                id="party-terms"
                type="number"
                min={0}
                {...partyForm.register('paymentTermsDays')}
              />
            </FormField>

            <FormField
              label="Currency"
              htmlFor="party-currency"
              error={partyForm.formState.errors.currencyCode?.message}
            >
              <Controller
                control={partyForm.control}
                name="currencyCode"
                render={({ field }) => (
                  <Select
                    id="party-currency"
                    value={field.value || 'IDR'}
                    onValueChange={field.onChange}
                    options={[
                      { value: 'IDR', label: 'IDR' },
                      { value: 'USD', label: 'USD' },
                      { value: 'SGD', label: 'SGD' },
                      { value: 'EUR', label: 'EUR' },
                    ]}
                  />
                )}
              />
            </FormField>
          </div>

          <div className="sm:col-span-2">
            <Controller
              control={partyForm.control}
              name="isCreditBlocked"
              render={({ field }) => (
                <Switch
                  checked={field.value}
                  onCheckedChange={field.onChange}
                  label="Credit Hold (block new sales order confirmations)"
                />
              )}
            />
          </div>
        </div>

        {!editingParty ? (
          <div className="space-y-3 rounded-xl border border-border bg-surface-alt p-4">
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
    onError: (err) => showApiError(err, 'Failed to delete business partner'),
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
      <p className="text-sm text-ink-2">
        This action sends an <code className="font-mono text-xs">If-Match: &quot;{party?.rowVersion}&quot;</code>{' '}
        precondition to prevent conflicting modifications.
      </p>
    </AppDialog>
  );
}
