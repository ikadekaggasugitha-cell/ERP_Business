import { useEffect, useMemo, useState } from 'react';
import { Controller, useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import { AppDialog } from '../../components/ui/AppDialog';
import { Button } from '../../components/ui/Button';
import { Combobox } from '../../components/ui/Combobox';
import { FormField } from '../../components/ui/FormField';
import { Input } from '../../components/ui/Input';
import { Select } from '../../components/ui/Select';
import { applyApiErrorsToForm } from '../../lib/api';
import { showApiError } from '@/lib/feature-utils';
import { createBankAccount, treasuryQueryKeys } from './api';
import { bankAccountFormSchema, type BankAccountFormValues } from './schemas';
import type { TreasuryAccountLookupDto, TreasuryCurrencyLookupDto } from './types';

const FALLBACK_CURRENCIES = ['IDR', 'USD', 'EUR', 'SGD'];

export interface CreateBankAccountDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  accounts: TreasuryAccountLookupDto[];
  currencies: TreasuryCurrencyLookupDto[];
}

export function CreateBankAccountDialog({
  open,
  onOpenChange,
  accounts,
  currencies,
}: CreateBankAccountDialogProps) {
  const queryClient = useQueryClient();
  const [manualGlUuid, setManualGlUuid] = useState(false);

  const glOptions = useMemo(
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

  const currencyOptions = useMemo(
    () =>
      currencies.length > 0
        ? currencies.map((c) => ({ value: c.code, label: `${c.code} — ${c.name}` }))
        : FALLBACK_CURRENCIES.map((code) => ({ value: code, label: code })),
    [currencies],
  );

  const form = useForm<BankAccountFormValues>({
    resolver: zodResolver(bankAccountFormSchema),
    defaultValues: {
      code: '',
      bankName: '',
      accountNo: '',
      currencyCode: 'IDR',
      glAccountId: '',
    },
  });

  useEffect(() => {
    if (!open) return;
    setManualGlUuid(glOptions.length === 0);
    form.reset({
      code: '',
      bankName: '',
      accountNo: '',
      currencyCode: 'IDR',
      glAccountId: '',
    });
  }, [open, form, glOptions.length]);

  const mutation = useMutation({
    mutationFn: (values: BankAccountFormValues) => createBankAccount(values),
    onSuccess: async (created) => {
      await queryClient.invalidateQueries({ queryKey: treasuryQueryKeys.bankAccountsAll });
      toast.success(`Bank account ${created.code} (${created.bankName}) registered`);
      onOpenChange(false);
    },
    onError: (err) => {
      applyApiErrorsToForm(err, form.setError);
      showApiError(err, 'Unable to register bank account');
    },
  });

  return (
    <AppDialog
      open={open}
      onOpenChange={onOpenChange}
      size="lg"
      title="Register Bank Account"
      description="Link a corporate cash/bank treasury account to its controlling General Ledger account."
      footer={
        <>
          <Button
            variant="secondary"
            onClick={() => onOpenChange(false)}
            disabled={mutation.isPending}
          >
            Cancel
          </Button>
          <Button type="submit" form="create-bank-account-form" isLoading={mutation.isPending}>
            Save Bank Account
          </Button>
        </>
      }
    >
      <form
        id="create-bank-account-form"
        className="space-y-4"
        onSubmit={form.handleSubmit((values) => mutation.mutate(values))}
        noValidate
      >
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <FormField
            label="Bank Code"
            htmlFor="bank-code"
            required
            error={form.formState.errors.code?.message}
          >
            <Input
              id="bank-code"
              placeholder="BCA-IDR-OPS"
              className="uppercase font-mono"
              error={Boolean(form.formState.errors.code)}
              {...form.register('code')}
            />
          </FormField>

          <FormField
            label="Currency"
            htmlFor="bank-currency"
            required
            error={form.formState.errors.currencyCode?.message}
          >
            <Controller
              control={form.control}
              name="currencyCode"
              render={({ field }) => (
                <Select
                  id="bank-currency"
                  value={field.value}
                  onValueChange={field.onChange}
                  options={currencyOptions}
                  error={Boolean(form.formState.errors.currencyCode)}
                />
              )}
            />
          </FormField>
        </div>

        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <FormField
            label="Bank Name"
            htmlFor="bank-name"
            required
            error={form.formState.errors.bankName?.message}
          >
            <Input
              id="bank-name"
              placeholder="Bank Central Asia"
              error={Boolean(form.formState.errors.bankName)}
              {...form.register('bankName')}
            />
          </FormField>

          <FormField
            label="Account Number"
            htmlFor="bank-account-no"
            required
            error={form.formState.errors.accountNo?.message}
          >
            <Input
              id="bank-account-no"
              placeholder="5210987654"
              className="font-mono"
              error={Boolean(form.formState.errors.accountNo)}
              {...form.register('accountNo')}
            />
          </FormField>
        </div>

        <FormField
          label="Controlling GL Account"
          htmlFor="bank-gl-account"
          required
          error={form.formState.errors.glAccountId?.message}
          hint={
            glOptions.length === 0
              ? 'Enter valid CoA Cash/Bank GL Account UUID'
              : undefined
          }
        >
          <div className="space-y-1.5">
            {!manualGlUuid && glOptions.length > 0 ? (
              <Controller
                control={form.control}
                name="glAccountId"
                render={({ field }) => (
                  <Combobox
                    id="bank-gl-account"
                    value={field.value}
                    onValueChange={field.onChange}
                    options={glOptions}
                    placeholder="Select GL cash/bank account..."
                    searchPlaceholder="Search GL code or name..."
                    error={Boolean(form.formState.errors.glAccountId)}
                  />
                )}
              />
            ) : (
              <Input
                id="bank-gl-account"
                placeholder="00000000-0000-0000-0000-000000000000"
                className="font-mono text-xs"
                error={Boolean(form.formState.errors.glAccountId)}
                {...form.register('glAccountId')}
              />
            )}
            {glOptions.length > 0 && (
              <button
                type="button"
                className="text-xs font-medium text-brand-700 hover:underline"
                onClick={() => setManualGlUuid((prev) => !prev)}
              >
                {manualGlUuid ? 'Select from CoA' : 'Enter GL Account UUID manually'}
              </button>
            )}
          </div>
        </FormField>
      </form>
    </AppDialog>
  );
}
