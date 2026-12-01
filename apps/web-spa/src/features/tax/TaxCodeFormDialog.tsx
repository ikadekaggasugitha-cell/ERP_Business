import { useEffect, useMemo, useState } from 'react';
import { Controller, useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import { AppDialog } from '@/components/ui/AppDialog';
import { Button } from '@/components/ui/Button';
import { Combobox } from '@/components/ui/Combobox';
import { FormField } from '@/components/ui/FormField';
import { Input } from '@/components/ui/Input';
import { Select } from '@/components/ui/Select';
import { applyApiErrorsToForm } from '@/lib/api';
import { showApiError } from '@/lib/feature-utils';
import { createTaxCode, taxQueryKeys } from './api';
import { taxCodeFormSchema, type TaxCodeFormValues } from './schemas';
import type { TaxAccountLookupDto } from './types';

interface CreateTaxCodeDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  accounts: TaxAccountLookupDto[];
}

export function CreateTaxCodeDialog({
  open,
  onOpenChange,
  accounts,
}: CreateTaxCodeDialogProps) {
  const queryClient = useQueryClient();
  const [manualGlUuid, setManualGlUuid] = useState(false);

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

  const form = useForm<TaxCodeFormValues>({
    resolver: zodResolver(taxCodeFormSchema),
    defaultValues: {
      code: '',
      rate: '11.0000',
      taxType: 'VAT',
      glAccountId: '',
    },
  });

  useEffect(() => {
    if (!open) return;
    setManualGlUuid(accountOptions.length === 0);
    form.reset({
      code: '',
      rate: '11.0000',
      taxType: 'VAT',
      glAccountId: '',
    });
  }, [open, form, accountOptions.length]);

  const mutation = useMutation({
    mutationFn: (values: TaxCodeFormValues) =>
      createTaxCode({
        code: values.code,
        rate: values.rate,
        taxType: values.taxType,
        glAccountId: values.glAccountId,
      }),
    onSuccess: async (created) => {
      await queryClient.invalidateQueries({ queryKey: taxQueryKeys.codesAll });
      toast.success(`Tax code ${created.code} (${created.rate}%) created`);
      onOpenChange(false);
    },
    onError: (err) => {
      applyApiErrorsToForm(err, form.setError);
      showApiError(err, 'Unable to create tax code');
    },
  });

  return (
    <AppDialog
      open={open}
      onOpenChange={onOpenChange}
      size="md"
      title="New Tax Code"
      description="Configure PPN/VAT or PPh withholding tax rule."
      footer={
        <>
          <Button
            variant="secondary"
            onClick={() => onOpenChange(false)}
            disabled={mutation.isPending}
          >
            Cancel
          </Button>
          <Button type="submit" form="create-tax-code-form" isLoading={mutation.isPending}>
            Save Tax Code
          </Button>
        </>
      }
    >
      <form
        id="create-tax-code-form"
        className="space-y-4"
        onSubmit={form.handleSubmit((values) => mutation.mutate(values))}
        noValidate
      >
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <FormField
            label="Tax Code"
            htmlFor="tax-code-input"
            required
            error={form.formState.errors.code?.message}
          >
            <Input
              id="tax-code-input"
              placeholder="PPN-11"
              className="font-mono uppercase"
              error={Boolean(form.formState.errors.code)}
              {...form.register('code')}
            />
          </FormField>

          <FormField
            label="Tax Rate (%)"
            htmlFor="tax-rate-input"
            required
            error={form.formState.errors.rate?.message}
          >
            <Input
              id="tax-rate-input"
              numeric
              placeholder="11.0000"
              error={Boolean(form.formState.errors.rate)}
              {...form.register('rate')}
            />
          </FormField>
        </div>

        <FormField
          label="Tax Type"
          htmlFor="tax-type-select"
          required
          error={form.formState.errors.taxType?.message}
        >
          <Controller
            control={form.control}
            name="taxType"
            render={({ field }) => (
              <Select
                id="tax-type-select"
                value={field.value}
                onValueChange={field.onChange}
                options={[
                  { value: 'VAT', label: 'VAT / PPN (Output/Input)' },
                  { value: 'PPN', label: 'PPN (Indonesian VAT)' },
                  { value: 'PPH21', label: 'PPh Pasal 21' },
                  { value: 'PPH23', label: 'PPh Pasal 23' },
                  { value: 'PPH4_2', label: 'PPh Pasal 4(2) Final' },
                  { value: 'WITHHOLDING', label: 'General Withholding Tax' },
                ]}
                error={Boolean(form.formState.errors.taxType)}
              />
            )}
          />
        </FormField>

        <FormField
          label="GL Tax Account (Optional)"
          htmlFor="tax-gl-account"
          error={form.formState.errors.glAccountId?.message}
        >
          <div className="space-y-1.5">
            {!manualGlUuid && accountOptions.length > 0 ? (
              <Controller
                control={form.control}
                name="glAccountId"
                render={({ field }) => (
                  <Combobox
                    id="tax-gl-account"
                    value={field.value ?? ''}
                    onValueChange={field.onChange}
                    options={accountOptions}
                    allowClear
                    placeholder="Optional GL tax liability/asset account..."
                    searchPlaceholder="Search account code or name..."
                    error={Boolean(form.formState.errors.glAccountId)}
                  />
                )}
              />
            ) : (
              <Input
                id="tax-gl-account"
                placeholder="Optional GL Account UUID"
                className="font-mono text-xs"
                error={Boolean(form.formState.errors.glAccountId)}
                {...form.register('glAccountId')}
              />
            )}
            {accountOptions.length > 0 && (
              <button
                type="button"
                className="text-xs font-medium text-brand-700 hover:underline"
                onClick={() => setManualGlUuid((prev) => !prev)}
              >
                {manualGlUuid ? 'Select from CoA' : 'Enter UUID manually'}
              </button>
            )}
          </div>
        </FormField>
      </form>
    </AppDialog>
  );
}
