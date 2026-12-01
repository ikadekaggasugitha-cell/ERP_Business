import { useEffect, useMemo } from 'react';
import { Controller, useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import { AppDialog } from '../../components/ui/AppDialog';
import { Button } from '../../components/ui/Button';
import { FormField } from '../../components/ui/FormField';
import { Input } from '../../components/ui/Input';
import { Select } from '../../components/ui/Select';
import { applyApiErrorsToForm } from '../../lib/api';
import { showApiError, todayIso } from '@/lib/feature-utils';
import { createExchangeRate, currencyQueryKeys, updateExchangeRate } from './api';
import { exchangeRateFormSchema, type ExchangeRateFormValues } from './schemas';
import type { CurrencyDto, ExchangeRateDto, ExchangeRateTypeDto } from './types';

export interface ExchangeRateFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  editingRate: ExchangeRateDto | null;
  currencies: CurrencyDto[];
  rateTypes: ExchangeRateTypeDto[];
}

const DEFAULT_CURRENCY_LIST = ['USD', 'IDR', 'EUR', 'SGD', 'JPY', 'GBP'];

export function ExchangeRateFormDialog({
  open,
  onOpenChange,
  editingRate,
  currencies,
  rateTypes,
}: ExchangeRateFormDialogProps) {
  const queryClient = useQueryClient();
  const isEdit = Boolean(editingRate);

  const currencyOptions = useMemo(() => {
    const active = currencies.filter((c) => c.isActive);
    if (active.length > 0) {
      return active.map((c) => ({ value: c.code, label: `${c.code} — ${c.name}` }));
    }
    return DEFAULT_CURRENCY_LIST.map((code) => ({ value: code, label: code }));
  }, [currencies]);

  const rateTypeOptions = useMemo(
    () =>
      rateTypes.length > 0
        ? rateTypes.map((rt) => ({ value: rt.id, label: `${rt.code} — ${rt.name}` }))
        : [
            { value: 'SPOT', label: 'SPOT — Spot Rate' },
            { value: 'CLOSING', label: 'CLOSING — Period Closing' },
            { value: 'AVERAGE', label: 'AVERAGE — Period Average' },
          ],
    [rateTypes],
  );

  const form = useForm<ExchangeRateFormValues>({
    resolver: zodResolver(exchangeRateFormSchema),
    defaultValues: {
      fromCurrency: 'USD',
      toCurrency: 'IDR',
      rateTypeId: '',
      rate: '15800.000000',
      validFrom: todayIso(),
      validTo: '',
    },
  });

  useEffect(() => {
    if (!open) return;
    if (editingRate) {
      form.reset({
        fromCurrency: editingRate.fromCurrency,
        toCurrency: editingRate.toCurrency,
        rateTypeId: editingRate.rateTypeId || editingRate.rateTypeCode,
        rate: editingRate.rate,
        validFrom: editingRate.validFrom.slice(0, 10),
        validTo: editingRate.validTo ? editingRate.validTo.slice(0, 10) : '',
      });
    } else {
      form.reset({
        fromCurrency: 'USD',
        toCurrency: 'IDR',
        rateTypeId: rateTypes[0]?.id ?? 'SPOT',
        rate: '15800.000000',
        validFrom: todayIso(),
        validTo: '',
      });
    }
  }, [open, editingRate, rateTypes, form]);

  const mutation = useMutation({
    mutationFn: async (values: ExchangeRateFormValues) => {
      if (editingRate) {
        return updateExchangeRate(editingRate.id, editingRate.rowVersion, {
          rate: values.rate,
          validTo: values.validTo || undefined,
        });
      }
      return createExchangeRate({
        fromCurrency: values.fromCurrency,
        toCurrency: values.toCurrency,
        rateTypeId: values.rateTypeId,
        rate: values.rate,
        validFrom: values.validFrom,
        validTo: values.validTo || undefined,
      });
    },
    onSuccess: async (saved) => {
      await queryClient.invalidateQueries({ queryKey: currencyQueryKeys.ratesAll });
      toast.success(
        isEdit
          ? `FX quote ${saved.fromCurrency}/${saved.toCurrency} updated`
          : `FX quote ${saved.fromCurrency}/${saved.toCurrency} published`,
      );
      onOpenChange(false);
    },
    onError: (err) => {
      applyApiErrorsToForm(err, form.setError);
      showApiError(err, 'Unable to save exchange rate');
    },
  });

  return (
    <AppDialog
      open={open}
      onOpenChange={onOpenChange}
      size="lg"
      title={
        isEdit
          ? `Edit FX Quote · ${editingRate?.fromCurrency}/${editingRate?.toCurrency}`
          : 'Publish Exchange Rate'
      }
      description="Rates support up to 6-decimal precision and effective date windows."
      footer={
        <>
          <Button
            variant="secondary"
            onClick={() => onOpenChange(false)}
            disabled={mutation.isPending}
          >
            Cancel
          </Button>
          <Button type="submit" form="fx-rate-form" isLoading={mutation.isPending}>
            {isEdit ? 'Update FX Rate' : 'Publish FX Rate'}
          </Button>
        </>
      }
    >
      <form
        id="fx-rate-form"
        className="space-y-4"
        onSubmit={form.handleSubmit((values) => mutation.mutate(values))}
        noValidate
      >
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
          <FormField
            label="From Currency"
            htmlFor="fx-from"
            required
            error={form.formState.errors.fromCurrency?.message}
          >
            <Controller
              control={form.control}
              name="fromCurrency"
              render={({ field }) => (
                <Select
                  id="fx-from"
                  value={field.value}
                  onValueChange={field.onChange}
                  disabled={isEdit}
                  options={currencyOptions}
                  error={Boolean(form.formState.errors.fromCurrency)}
                />
              )}
            />
          </FormField>

          <FormField
            label="To Currency"
            htmlFor="fx-to"
            required
            error={form.formState.errors.toCurrency?.message}
          >
            <Controller
              control={form.control}
              name="toCurrency"
              render={({ field }) => (
                <Select
                  id="fx-to"
                  value={field.value}
                  onValueChange={field.onChange}
                  disabled={isEdit}
                  options={currencyOptions}
                  error={Boolean(form.formState.errors.toCurrency)}
                />
              )}
            />
          </FormField>

          <FormField
            label="Rate Type"
            htmlFor="fx-type"
            required
            error={form.formState.errors.rateTypeId?.message}
          >
            <Controller
              control={form.control}
              name="rateTypeId"
              render={({ field }) => (
                <Select
                  id="fx-type"
                  value={field.value}
                  onValueChange={field.onChange}
                  disabled={isEdit}
                  options={rateTypeOptions}
                  error={Boolean(form.formState.errors.rateTypeId)}
                />
              )}
            />
          </FormField>
        </div>

        <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
          <FormField
            label="Spot / Conversion Rate"
            htmlFor="fx-rate"
            required
            error={form.formState.errors.rate?.message}
          >
            <Input
              id="fx-rate"
              numeric
              placeholder="15850.000000"
              className="font-mono"
              error={Boolean(form.formState.errors.rate)}
              {...form.register('rate')}
            />
          </FormField>

          <FormField
            label="Valid From"
            htmlFor="fx-valid-from"
            required
            error={form.formState.errors.validFrom?.message}
          >
            <Input
              id="fx-valid-from"
              type="date"
              disabled={isEdit}
              error={Boolean(form.formState.errors.validFrom)}
              {...form.register('validFrom')}
            />
          </FormField>

          <FormField
            label="Valid To (Optional)"
            htmlFor="fx-valid-to"
            error={form.formState.errors.validTo?.message}
          >
            <Input
              id="fx-valid-to"
              type="date"
              error={Boolean(form.formState.errors.validTo)}
              {...form.register('validTo')}
            />
          </FormField>
        </div>
      </form>
    </AppDialog>
  );
}
