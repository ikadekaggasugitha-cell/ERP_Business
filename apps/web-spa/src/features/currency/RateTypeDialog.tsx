import { useEffect } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import { AppDialog } from '../../components/ui/AppDialog';
import { Button } from '../../components/ui/Button';
import { FormField } from '../../components/ui/FormField';
import { Input } from '../../components/ui/Input';
import { applyApiErrorsToForm } from '../../lib/api';
import { showApiError } from '@/lib/feature-utils';
import { createExchangeRateType, currencyQueryKeys } from './api';
import { rateTypeFormSchema, type RateTypeFormValues } from './schemas';

export interface RateTypeFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

export function RateTypeFormDialog({ open, onOpenChange }: RateTypeFormDialogProps) {
  const queryClient = useQueryClient();

  const form = useForm<RateTypeFormValues>({
    resolver: zodResolver(rateTypeFormSchema),
    defaultValues: {
      code: '',
      name: '',
    },
  });

  useEffect(() => {
    if (!open) return;
    form.reset({ code: '', name: '' });
  }, [open, form]);

  const mutation = useMutation({
    mutationFn: (values: RateTypeFormValues) => createExchangeRateType(values),
    onSuccess: async (created) => {
      await queryClient.invalidateQueries({ queryKey: currencyQueryKeys.rateTypesAll });
      toast.success(`Exchange rate type ${created.code} created`);
      onOpenChange(false);
    },
    onError: (err) => {
      applyApiErrorsToForm(err, form.setError);
      showApiError(err, 'Unable to create rate type');
    },
  });

  return (
    <AppDialog
      open={open}
      onOpenChange={onOpenChange}
      size="sm"
      title="New Exchange Rate Type"
      description="Define a custom FX valuation tier (e.g. TAX_DJP, BUDGET, CONTRACT)."
      footer={
        <>
          <Button
            variant="secondary"
            onClick={() => onOpenChange(false)}
            disabled={mutation.isPending}
          >
            Cancel
          </Button>
          <Button type="submit" form="rate-type-form" isLoading={mutation.isPending}>
            Create Rate Type
          </Button>
        </>
      }
    >
      <form
        id="rate-type-form"
        className="space-y-4"
        onSubmit={form.handleSubmit((values) => mutation.mutate(values))}
        noValidate
      >
        <FormField
          label="Code"
          htmlFor="rt-code"
          required
          error={form.formState.errors.code?.message}
        >
          <Input
            id="rt-code"
            placeholder="TAX_DJP"
            className="uppercase font-mono"
            error={Boolean(form.formState.errors.code)}
            {...form.register('code')}
          />
        </FormField>

        <FormField
          label="Display Name"
          htmlFor="rt-name"
          required
          error={form.formState.errors.name?.message}
        >
          <Input
            id="rt-name"
            placeholder="Kurs Pajak DJP Mingguan"
            error={Boolean(form.formState.errors.name)}
            {...form.register('name')}
          />
        </FormField>
      </form>
    </AppDialog>
  );
}
