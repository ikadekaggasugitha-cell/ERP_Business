import { useEffect } from 'react';
import { Controller, useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import { AppDialog } from '../../components/ui/AppDialog';
import { Button } from '../../components/ui/Button';
import { FormField } from '../../components/ui/FormField';
import { Input } from '../../components/ui/Input';
import { Select } from '../../components/ui/Select';
import { Switch } from '../../components/ui/Switch';
import { applyApiErrorsToForm } from '../../lib/api';
import { showApiError } from '@/lib/feature-utils';
import { createCurrency, currencyQueryKeys, updateCurrency } from './api';
import { currencyFormSchema, type CurrencyFormValues } from './schemas';
import type { CurrencyDto } from './types';

export interface CurrencyFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  editingCurrency: CurrencyDto | null;
}

export function CurrencyFormDialog({
  open,
  onOpenChange,
  editingCurrency,
}: CurrencyFormDialogProps) {
  const queryClient = useQueryClient();
  const isEdit = Boolean(editingCurrency);

  const form = useForm<CurrencyFormValues>({
    resolver: zodResolver(currencyFormSchema),
    defaultValues: {
      code: '',
      numericCode: '',
      name: '',
      precision: 2,
      isActive: true,
    },
  });

  useEffect(() => {
    if (!open) return;
    if (editingCurrency) {
      form.reset({
        code: editingCurrency.code,
        numericCode: editingCurrency.numericCode ?? '',
        name: editingCurrency.name,
        precision: editingCurrency.precision,
        isActive: editingCurrency.isActive,
      });
    } else {
      form.reset({
        code: '',
        numericCode: '',
        name: '',
        precision: 2,
        isActive: true,
      });
    }
  }, [open, editingCurrency, form]);

  const mutation = useMutation({
    mutationFn: async (values: CurrencyFormValues) => {
      if (editingCurrency) {
        return updateCurrency(editingCurrency.id, editingCurrency.rowVersion, {
          code: values.code,
          numericCode: values.numericCode,
          name: values.name,
          precision: values.precision,
          isActive: values.isActive,
        });
      }
      return createCurrency(values);
    },
    onSuccess: async (saved) => {
      await queryClient.invalidateQueries({ queryKey: currencyQueryKeys.currenciesAll });
      toast.success(
        isEdit
          ? `Currency ${saved.code} updated`
          : `Currency ${saved.code} (${saved.name}) added`,
      );
      onOpenChange(false);
    },
    onError: (err) => {
      applyApiErrorsToForm(err, form.setError);
      showApiError(err, 'Unable to save currency (global system currencies are read-only)');
    },
  });

  return (
    <AppDialog
      open={open}
      onOpenChange={onOpenChange}
      size="md"
      title={isEdit ? `Edit Currency · ${editingCurrency?.code}` : 'Add Currency'}
      description="Configure ISO-4217 currency precision and active ledger status."
      footer={
        <>
          <Button
            variant="secondary"
            onClick={() => onOpenChange(false)}
            disabled={mutation.isPending}
          >
            Cancel
          </Button>
          <Button type="submit" form="currency-form" isLoading={mutation.isPending}>
            {isEdit ? 'Save Currency' : 'Create Currency'}
          </Button>
        </>
      }
    >
      <form
        id="currency-form"
        className="space-y-4"
        onSubmit={form.handleSubmit((values) => mutation.mutate(values))}
        noValidate
      >
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
          <FormField
            label="ISO Code"
            htmlFor="curr-code"
            required
            error={form.formState.errors.code?.message}
          >
            <Input
              id="curr-code"
              maxLength={3}
              placeholder="THB"
              className="uppercase font-mono"
              disabled={isEdit}
              error={Boolean(form.formState.errors.code)}
              {...form.register('code')}
            />
          </FormField>

          <FormField
            label="Numeric Code"
            htmlFor="curr-numeric-code"
            error={form.formState.errors.numericCode?.message}
          >
            <Input
              id="curr-numeric-code"
              maxLength={3}
              numeric
              placeholder="764"
              className="font-mono"
              error={Boolean(form.formState.errors.numericCode)}
              {...form.register('numericCode')}
            />
          </FormField>

          <FormField
            label="Decimal Precision"
            htmlFor="curr-precision"
            required
            error={form.formState.errors.precision?.message}
          >
            <Controller
              control={form.control}
              name="precision"
              render={({ field }) => (
                <Select
                  id="curr-precision"
                  value={String(field.value)}
                  onValueChange={(val) => field.onChange(Number.parseInt(val, 10))}
                  options={[
                    { value: '0', label: '0 (JPY / Zero-decimal)' },
                    { value: '2', label: '2 (Standard)' },
                    { value: '3', label: '3 (BHD / KWD)' },
                    { value: '4', label: '4 (High precision)' },
                  ]}
                  error={Boolean(form.formState.errors.precision)}
                />
              )}
            />
          </FormField>
        </div>

        <FormField
          label="Currency Name"
          htmlFor="curr-name"
          required
          error={form.formState.errors.name?.message}
        >
          <Input
            id="curr-name"
            placeholder="Thai Baht"
            error={Boolean(form.formState.errors.name)}
            {...form.register('name')}
          />
        </FormField>

        <Controller
          control={form.control}
          name="isActive"
          render={({ field }) => (
            <Switch
              checked={field.value}
              onCheckedChange={field.onChange}
              label="Active for transactions and FX triangulation"
            />
          )}
        />
      </form>
    </AppDialog>
  );
}
