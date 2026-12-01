import { useEffect, useMemo, useState } from 'react';
import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { AlertCircle } from 'lucide-react';
import { Controller, useForm } from 'react-hook-form';
import { toast } from 'sonner';
import { AppDialog } from '../../components/ui/AppDialog';
import { Button } from '../../components/ui/Button';
import { Combobox, type ComboboxOption } from '../../components/ui/Combobox';
import { FormField } from '../../components/ui/FormField';
import { Input } from '../../components/ui/Input';
import { Select } from '../../components/ui/Select';
import { Switch } from '../../components/ui/Switch';
import { apiClient, applyApiErrorsToForm } from '../../lib/api';
import { cleanOptional, showApiError } from '@/lib/feature-utils';
import {
  ACCOUNT_TYPES,
  accountFormSchema,
  chartOfAccountsSchema,
  type AccountDto,
  type AccountFormValues,
  type ChartOfAccountsDto,
  type ChartOfAccountsFormValues,
} from './coa-types';

export interface ChartOfAccountsDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  editingCoa: ChartOfAccountsDto | null;
  isId: boolean;
  onSaved: (saved: ChartOfAccountsDto) => void;
}

export function ChartOfAccountsDialog({
  open,
  onOpenChange,
  editingCoa,
  isId,
  onSaved,
}: ChartOfAccountsDialogProps) {
  const queryClient = useQueryClient();
  const [formSubmitError, setFormSubmitError] = useState<string | null>(null);

  const chartForm = useForm<ChartOfAccountsFormValues>({
    resolver: zodResolver(chartOfAccountsSchema),
    defaultValues: { code: '', name: '', structure: '4-Digit' },
  });

  useEffect(() => {
    if (!open) return;
    setFormSubmitError(null);
    if (editingCoa) {
      chartForm.reset({
        code: editingCoa.code,
        name: editingCoa.name,
        structure: editingCoa.structure ?? '',
      });
    } else {
      chartForm.reset({ code: '', name: '', structure: '4-Digit' });
    }
  }, [open, editingCoa, chartForm]);

  const coaMutation = useMutation({
    mutationFn: async (vals: ChartOfAccountsFormValues) => {
      if (editingCoa) {
        return apiClient<ChartOfAccountsDto>(`/charts-of-accounts/${editingCoa.id}`, {
          method: 'PUT',
          ifMatch: String(editingCoa.rowVersion),
          body: JSON.stringify({
            name: vals.name.trim(),
            structure: cleanOptional(vals.structure),
          }),
        });
      }
      return apiClient<ChartOfAccountsDto>('/charts-of-accounts', {
        method: 'POST',
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify({
          code: vals.code.trim(),
          name: vals.name.trim(),
          structure: cleanOptional(vals.structure),
        }),
      });
    },
    onSuccess: (saved) => {
      void queryClient.invalidateQueries({ queryKey: ['coa-accounts'] });
      void queryClient.invalidateQueries({ queryKey: ['dashboard-metrics'] });
      onOpenChange(false);
      onSaved(saved);
      toast.success(
        isId ? `Bagan Akun ${saved.code} berhasil disimpan.` : `Chart of Accounts ${saved.code} saved.`
      );
    },
    onError: (err) => {
      applyApiErrorsToForm(err, chartForm.setError);
      const fallback = 'Failed to save Chart of Accounts';
      setFormSubmitError(err instanceof Error && err.message ? err.message : fallback);
      showApiError(err, fallback);
    },
  });

  return (
    <AppDialog
      open={open}
      onOpenChange={onOpenChange}
      size="md"
      title={
        editingCoa
          ? `${isId ? 'Ubah Bagan Akun' : 'Edit Chart of Accounts'} (${editingCoa.code})`
          : isId
            ? 'Buat Bagan Akun (CoA)'
            : 'Create Chart of Accounts'
      }
      footer={
        <>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            {isId ? 'Batal' : 'Cancel'}
          </Button>
          <Button type="submit" form="coa-master-form" isLoading={coaMutation.isPending}>
            {isId ? 'Simpan CoA' : 'Save CoA'}
          </Button>
        </>
      }
    >
      <form
        id="coa-master-form"
        onSubmit={chartForm.handleSubmit((vals) => {
          setFormSubmitError(null);
          coaMutation.mutate(vals);
        })}
        className="space-y-3"
        noValidate
      >
        {formSubmitError ? (
          <div
            role="alert"
            className="flex items-center gap-2 rounded-lg border border-rose-200 bg-rose-50 p-2.5 text-xs text-rose-700 dark:border-rose-800/70 dark:bg-rose-950/50 dark:text-rose-300"
          >
            <AlertCircle className="h-4 w-4 shrink-0" aria-hidden="true" />
            <span>{formSubmitError}</span>
          </div>
        ) : null}
        <FormField
          label={isId ? 'Kode Bagan Akun' : 'CoA Code'}
          required
          error={chartForm.formState.errors.code?.message}
        >
          <Input disabled={Boolean(editingCoa)} {...chartForm.register('code')} />
        </FormField>
        <FormField
          label={isId ? 'Nama Bagan Akun' : 'CoA Name'}
          required
          error={chartForm.formState.errors.name?.message}
        >
          <Input {...chartForm.register('name')} />
        </FormField>
        <FormField
          label={isId ? 'Struktur Kode' : 'Code Structure'}
          error={chartForm.formState.errors.structure?.message}
        >
          <Input placeholder="4-Digit / PSAK" {...chartForm.register('structure')} />
        </FormField>
      </form>
    </AppDialog>
  );
}

export interface AccountFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  editingAccount: AccountDto | null;
  selectedChartId: string;
  charts: ChartOfAccountsDto[];
  accounts: AccountDto[];
  isId: boolean;
}

export function AccountFormDialog({
  open,
  onOpenChange,
  editingAccount,
  selectedChartId,
  charts,
  accounts,
  isId,
}: AccountFormDialogProps) {
  const queryClient = useQueryClient();
  const [formSubmitError, setFormSubmitError] = useState<string | null>(null);

  const accountForm = useForm<AccountFormValues>({
    resolver: zodResolver(accountFormSchema),
    defaultValues: {
      chartOfAccountsId: '',
      code: '',
      name: '',
      accountType: 'Asset',
      accountClass: '',
      parentId: '',
      isControl: false,
      isMonetary: false,
      allowPosting: true,
    },
  });

  useEffect(() => {
    if (!open) return;
    setFormSubmitError(null);
    if (editingAccount) {
      accountForm.reset({
        chartOfAccountsId: editingAccount.chartOfAccountsId,
        code: editingAccount.code,
        name: editingAccount.name,
        accountType: ACCOUNT_TYPES.includes(
          editingAccount.accountType as AccountFormValues['accountType']
        )
          ? (editingAccount.accountType as AccountFormValues['accountType'])
          : 'Asset',
        accountClass: editingAccount.accountClass ?? '',
        parentId: editingAccount.parentId ?? '',
        isControl: Boolean(editingAccount.isControl),
        isMonetary: Boolean(editingAccount.isMonetary),
        allowPosting: Boolean(editingAccount.allowPosting),
      });
    } else {
      const defaultChartId =
        selectedChartId !== 'ALL' ? selectedChartId : (charts[0]?.id ?? '');
      accountForm.reset({
        chartOfAccountsId: defaultChartId,
        code: '',
        name: '',
        accountType: 'Asset',
        accountClass: '',
        parentId: '',
        isControl: false,
        isMonetary: false,
        allowPosting: true,
      });
    }
  }, [open, editingAccount, selectedChartId, charts, accountForm]);

  const activeChart = accountForm.watch('chartOfAccountsId');
  const parentAccountOptions: ComboboxOption[] = useMemo(
    () =>
      accounts
        .filter(
          (acc) =>
            (!activeChart || acc.chartOfAccountsId === activeChart) &&
            (!editingAccount || acc.id !== editingAccount.id)
        )
        .map((acc) => ({
          value: acc.id,
          label: `${acc.code} — ${acc.name}`,
          subtitle: acc.accountType,
          keywords: [acc.code, acc.name],
        })),
    [accounts, activeChart, editingAccount]
  );

  const accountMutation = useMutation({
    mutationFn: async (vals: AccountFormValues) => {
      const payload = {
        name: vals.name.trim(),
        accountType: vals.accountType,
        accountClass: cleanOptional(vals.accountClass),
        parentId: cleanOptional(vals.parentId),
        isControl: vals.isControl,
        isMonetary: vals.isMonetary,
        allowPosting: vals.allowPosting,
      };
      if (editingAccount) {
        return apiClient<AccountDto>(`/accounts/${editingAccount.id}`, {
          method: 'PUT',
          ifMatch: String(editingAccount.rowVersion),
          body: JSON.stringify(payload),
        });
      }
      return apiClient<AccountDto>('/accounts', {
        method: 'POST',
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify({
          ...payload,
          chartOfAccountsId: vals.chartOfAccountsId,
          code: vals.code.trim(),
        }),
      });
    },
    onSuccess: (saved) => {
      void queryClient.invalidateQueries({ queryKey: ['coa-accounts'] });
      void queryClient.invalidateQueries({ queryKey: ['dashboard-metrics'] });
      onOpenChange(false);
      toast.success(
        isId ? `Akun ${saved.code} — ${saved.name} disimpan.` : `Account ${saved.code} saved.`
      );
    },
    onError: (err) => {
      applyApiErrorsToForm(err, accountForm.setError);
      const fallback = 'Failed to save account';
      setFormSubmitError(err instanceof Error && err.message ? err.message : fallback);
      showApiError(err, fallback);
    },
  });

  return (
    <AppDialog
      open={open}
      onOpenChange={onOpenChange}
      size="lg"
      title={
        editingAccount
          ? `${isId ? 'Ubah Akun GL' : 'Edit GL Account'} (${editingAccount.code})`
          : isId
            ? 'Tambah Akun GL Baru'
            : 'Create GL Account'
      }
      footer={
        <>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            {isId ? 'Batal' : 'Cancel'}
          </Button>
          <Button type="submit" form="coa-account-form" isLoading={accountMutation.isPending}>
            {isId ? 'Simpan Akun' : 'Save Account'}
          </Button>
        </>
      }
    >
      <form
        id="coa-account-form"
        onSubmit={accountForm.handleSubmit((vals) => {
          setFormSubmitError(null);
          accountMutation.mutate(vals);
        })}
        className="space-y-4"
        noValidate
      >
        {formSubmitError ? (
          <div
            role="alert"
            className="flex items-center gap-2 rounded-lg border border-rose-200 bg-rose-50 p-2.5 text-xs text-rose-700 dark:border-rose-800/70 dark:bg-rose-950/50 dark:text-rose-300"
          >
            <AlertCircle className="h-4 w-4 shrink-0" aria-hidden="true" />
            <span>{formSubmitError}</span>
          </div>
        ) : null}

        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <FormField
            label={isId ? 'Bagan Akun (CoA)' : 'Chart of Accounts'}
            required
            error={accountForm.formState.errors.chartOfAccountsId?.message}
          >
            <Controller
              control={accountForm.control}
              name="chartOfAccountsId"
              render={({ field }) => (
                <Select
                  value={field.value}
                  onValueChange={field.onChange}
                  disabled={Boolean(editingAccount)}
                  options={charts.map((c) => ({ value: c.id, label: `${c.code} — ${c.name}` }))}
                />
              )}
            />
          </FormField>

          <FormField
            label={isId ? 'Kode Akun' : 'Account Code'}
            required
            error={accountForm.formState.errors.code?.message}
          >
            <Input
              disabled={Boolean(editingAccount)}
              placeholder="1101"
              {...accountForm.register('code')}
            />
          </FormField>

          <FormField
            label={isId ? 'Nama Akun' : 'Account Name'}
            required
            error={accountForm.formState.errors.name?.message}
          >
            <Input placeholder="Kas & Setara Kas" {...accountForm.register('name')} />
          </FormField>

          <FormField
            label={isId ? 'Tipe Akun' : 'Account Type'}
            required
            error={accountForm.formState.errors.accountType?.message}
          >
            <Controller
              control={accountForm.control}
              name="accountType"
              render={({ field }) => (
                <Select
                  value={field.value}
                  onValueChange={field.onChange}
                  options={ACCOUNT_TYPES.map((t) => ({ value: t, label: t }))}
                />
              )}
            />
          </FormField>

          <FormField
            label={isId ? 'Akun Induk (Opsional)' : 'Parent Account (Optional)'}
            error={accountForm.formState.errors.parentId?.message}
          >
            <Controller
              control={accountForm.control}
              name="parentId"
              render={({ field }) => (
                <Combobox
                  value={field.value}
                  onValueChange={field.onChange}
                  options={parentAccountOptions}
                  allowClear
                  placeholder={isId ? 'Tanpa induk (Root)...' : 'No parent (Root)...'}
                />
              )}
            />
          </FormField>

          <FormField
            label={isId ? 'Kelas Akun' : 'Account Class'}
            error={accountForm.formState.errors.accountClass?.message}
          >
            <Input placeholder="Current Asset / Operating" {...accountForm.register('accountClass')} />
          </FormField>
        </div>

        <div className="grid grid-cols-1 gap-3 rounded-xl border border-slate-200 bg-slate-50/70 p-3 sm:grid-cols-3 dark:border-slate-800 dark:bg-slate-900/60">
          <label className="flex cursor-pointer items-center justify-between gap-2 text-xs font-medium text-slate-700 dark:text-slate-200">
            <span>{isId ? 'Izinkan Posting' : 'Allow Posting'}</span>
            <Controller
              control={accountForm.control}
              name="allowPosting"
              render={({ field }) => (
                <Switch checked={field.value} onCheckedChange={field.onChange} />
              )}
            />
          </label>
          <label className="flex cursor-pointer items-center justify-between gap-2 text-xs font-medium text-slate-700 dark:text-slate-200">
            <span>{isId ? 'Akun Kontrol' : 'Control Account'}</span>
            <Controller
              control={accountForm.control}
              name="isControl"
              render={({ field }) => (
                <Switch checked={field.value} onCheckedChange={field.onChange} />
              )}
            />
          </label>
          <label className="flex cursor-pointer items-center justify-between gap-2 text-xs font-medium text-slate-700 dark:text-slate-200">
            <span>{isId ? 'Akun Moneter' : 'Monetary Account'}</span>
            <Controller
              control={accountForm.control}
              name="isMonetary"
              render={({ field }) => (
                <Switch checked={field.value} onCheckedChange={field.onChange} />
              )}
            />
          </label>
        </div>
      </form>
    </AppDialog>
  );
}
