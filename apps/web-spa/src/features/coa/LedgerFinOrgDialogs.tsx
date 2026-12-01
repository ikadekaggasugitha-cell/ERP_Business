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
import { Select, type SelectOption } from '../../components/ui/Select';
import { apiClient, applyApiErrorsToForm } from '../../lib/api';
import { showApiError } from '@/lib/feature-utils';
import {
  financialOrgSchema,
  ledgerFormSchema,
  type ChartOfAccountsDto,
  type CoaCurrencyLookupDto,
  type FinancialOrganizationDto,
  type FinancialOrgFormValues,
  type FiscalCalendarDto,
  type LedgerDto,
  type LedgerFormValues,
  type OrgUnitLookupDto,
} from './coa-types';

export interface LedgerFinOrgDialogsProps {
  isId: boolean;
  financialOrgs: FinancialOrganizationDto[];
  charts: ChartOfAccountsDto[];
  calendars: FiscalCalendarDto[];
  currencies: CoaCurrencyLookupDto[];
  orgUnits: OrgUnitLookupDto[];
  finOrgDialogOpen: boolean;
  onFinOrgDialogOpenChange: (open: boolean) => void;
  ledgerDialogOpen: boolean;
  onLedgerDialogOpenChange: (open: boolean) => void;
}

export function LedgerFinOrgDialogs({
  isId,
  financialOrgs,
  charts,
  calendars,
  currencies,
  orgUnits,
  finOrgDialogOpen,
  onFinOrgDialogOpenChange,
  ledgerDialogOpen,
  onLedgerDialogOpenChange,
}: LedgerFinOrgDialogsProps) {
  const queryClient = useQueryClient();
  const [submitError, setSubmitError] = useState<string | null>(null);

  const orgUnitOptions: ComboboxOption[] = useMemo(
    () =>
      orgUnits.map((o) => ({
        value: o.id,
        label: `${o.code} — ${o.name}`,
        keywords: [o.code, o.name],
      })),
    [orgUnits]
  );

  const currencyOptions: SelectOption[] = useMemo(
    () =>
      currencies.length > 0
        ? currencies.map((c) => ({ value: c.code, label: `${c.code} — ${c.name}` }))
        : [{ value: 'IDR', label: 'IDR — Indonesian Rupiah' }],
    [currencies]
  );

  const finOrgForm = useForm<FinancialOrgFormValues>({
    resolver: zodResolver(financialOrgSchema),
    defaultValues: {
      code: '',
      name: '',
      organizationRefId: '',
      functionalCurrencyCode: 'IDR',
      chartOfAccountsId: '',
      fiscalCalendarId: '',
    },
  });

  const ledgerForm = useForm<LedgerFormValues>({
    resolver: zodResolver(ledgerFormSchema),
    defaultValues: {
      financialOrganizationId: '',
      code: '',
      ledgerType: 'Primary',
      currencyCode: 'IDR',
    },
  });

  useEffect(() => {
    if (!finOrgDialogOpen) return;
    setSubmitError(null);
    finOrgForm.reset({
      code: '',
      name: '',
      organizationRefId: orgUnits[0]?.id ?? '',
      functionalCurrencyCode: currencies[0]?.code ?? 'IDR',
      chartOfAccountsId: charts[0]?.id ?? '',
      fiscalCalendarId: calendars[0]?.id ?? '',
    });
  }, [finOrgDialogOpen, orgUnits, currencies, charts, calendars, finOrgForm]);

  useEffect(() => {
    if (!ledgerDialogOpen) return;
    setSubmitError(null);
    const defaultFinOrg = financialOrgs[0];
    ledgerForm.reset({
      financialOrganizationId: defaultFinOrg?.id ?? '',
      code: '',
      ledgerType: 'Primary',
      currencyCode: defaultFinOrg?.functionalCurrencyCode ?? currencies[0]?.code ?? 'IDR',
    });
  }, [ledgerDialogOpen, financialOrgs, currencies, ledgerForm]);

  const invalidateMaster = () => {
    void queryClient.invalidateQueries({ queryKey: ['coa-accounts'] });
    void queryClient.invalidateQueries({ queryKey: ['ledgers'] });
    void queryClient.invalidateQueries({ queryKey: ['fiscal-periods'] });
  };

  const createFinOrgMutation = useMutation({
    mutationFn: async (vals: FinancialOrgFormValues) =>
      apiClient<FinancialOrganizationDto>('/financial-organizations', {
        method: 'POST',
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify(vals),
      }),
    onSuccess: (created) => {
      invalidateMaster();
      onFinOrgDialogOpenChange(false);
      toast.success(
        isId
          ? `Entitas Keuangan ${created.code} berhasil dibuat.`
          : `Financial Org ${created.code} created.`
      );
    },
    onError: (err) => {
      applyApiErrorsToForm(err, finOrgForm.setError);
      const fallback = 'Failed to create financial organization';
      setSubmitError(err instanceof Error && err.message ? err.message : fallback);
      showApiError(err, fallback);
    },
  });

  const createLedgerMutation = useMutation({
    mutationFn: async (vals: LedgerFormValues) =>
      apiClient<LedgerDto>('/ledgers', {
        method: 'POST',
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify(vals),
      }),
    onSuccess: (created) => {
      invalidateMaster();
      onLedgerDialogOpenChange(false);
      toast.success(
        isId ? `Ledger ${created.code} berhasil dibuat.` : `Ledger ${created.code} created.`
      );
    },
    onError: (err) => {
      applyApiErrorsToForm(err, ledgerForm.setError);
      const fallback = 'Failed to create ledger';
      setSubmitError(err instanceof Error && err.message ? err.message : fallback);
      showApiError(err, fallback);
    },
  });

  return (
    <>
      <AppDialog
        open={finOrgDialogOpen}
        onOpenChange={onFinOrgDialogOpenChange}
        size="lg"
        title={isId ? 'Buat Entitas Keuangan Baru' : 'Create Financial Organization'}
        footer={
          <>
            <Button variant="outline" onClick={() => onFinOrgDialogOpenChange(false)}>
              {isId ? 'Batal' : 'Cancel'}
            </Button>
            <Button
              type="submit"
              form="finorg-create-form"
              isLoading={createFinOrgMutation.isPending}
            >
              {isId ? 'Simpan Entitas' : 'Save Financial Org'}
            </Button>
          </>
        }
      >
        <form
          id="finorg-create-form"
          onSubmit={finOrgForm.handleSubmit((vals) => {
            setSubmitError(null);
            createFinOrgMutation.mutate(vals);
          })}
          className="space-y-3"
          noValidate
        >
          {submitError ? (
            <div
              role="alert"
              className="flex items-center gap-2 rounded-lg border border-rose-200 bg-rose-50 p-2.5 text-xs text-rose-700 dark:border-rose-800/70 dark:bg-rose-950/50 dark:text-rose-300"
            >
              <AlertCircle className="h-4 w-4 shrink-0" aria-hidden="true" />
              <span>{submitError}</span>
            </div>
          ) : null}

          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <FormField
              label={isId ? 'Kode Entitas' : 'Code'}
              required
              error={finOrgForm.formState.errors.code?.message}
            >
              <Input placeholder="FIN-HLD-01" {...finOrgForm.register('code')} />
            </FormField>
            <FormField
              label={isId ? 'Nama Entitas Keuangan' : 'Name'}
              required
              error={finOrgForm.formState.errors.name?.message}
            >
              <Input placeholder="PT Sinergi Holding Accounting" {...finOrgForm.register('name')} />
            </FormField>
            <FormField
              label={isId ? 'Unit Organisasi' : 'Organization Unit'}
              required
              error={finOrgForm.formState.errors.organizationRefId?.message}
            >
              <Controller
                control={finOrgForm.control}
                name="organizationRefId"
                render={({ field }) => (
                  <Combobox
                    value={field.value}
                    onValueChange={field.onChange}
                    options={orgUnitOptions}
                    placeholder={isId ? 'Pilih unit organisasi...' : 'Select org unit...'}
                  />
                )}
              />
            </FormField>
            <FormField
              label={isId ? 'Mata Uang Fungsional' : 'Functional Currency'}
              required
              error={finOrgForm.formState.errors.functionalCurrencyCode?.message}
            >
              <Controller
                control={finOrgForm.control}
                name="functionalCurrencyCode"
                render={({ field }) => (
                  <Select
                    value={field.value}
                    onValueChange={field.onChange}
                    options={currencyOptions}
                  />
                )}
              />
            </FormField>
            <FormField
              label="Chart of Accounts"
              required
              error={finOrgForm.formState.errors.chartOfAccountsId?.message}
            >
              <Controller
                control={finOrgForm.control}
                name="chartOfAccountsId"
                render={({ field }) => (
                  <Select
                    value={field.value}
                    onValueChange={field.onChange}
                    options={charts.map((c) => ({ value: c.id, label: `${c.code} — ${c.name}` }))}
                    placeholder={isId ? 'Pilih CoA...' : 'Select CoA...'}
                  />
                )}
              />
            </FormField>
            <FormField
              label={isId ? 'Kalender Fiskal' : 'Fiscal Calendar'}
              required
              error={finOrgForm.formState.errors.fiscalCalendarId?.message}
            >
              <Controller
                control={finOrgForm.control}
                name="fiscalCalendarId"
                render={({ field }) => (
                  <Select
                    value={field.value}
                    onValueChange={field.onChange}
                    options={calendars.map((c) => ({ value: c.id, label: `${c.code} — ${c.name}` }))}
                    placeholder={isId ? 'Pilih Kalender...' : 'Select Calendar...'}
                  />
                )}
              />
            </FormField>
          </div>
        </form>
      </AppDialog>

      <AppDialog
        open={ledgerDialogOpen}
        onOpenChange={onLedgerDialogOpenChange}
        size="md"
        title={isId ? 'Buat Buku Besar (Ledger)' : 'Create Accounting Ledger'}
        footer={
          <>
            <Button variant="outline" onClick={() => onLedgerDialogOpenChange(false)}>
              {isId ? 'Batal' : 'Cancel'}
            </Button>
            <Button
              type="submit"
              form="ledger-create-form"
              isLoading={createLedgerMutation.isPending}
            >
              {isId ? 'Simpan Ledger' : 'Save Ledger'}
            </Button>
          </>
        }
      >
        <form
          id="ledger-create-form"
          onSubmit={ledgerForm.handleSubmit((vals) => {
            setSubmitError(null);
            createLedgerMutation.mutate(vals);
          })}
          className="space-y-3"
          noValidate
        >
          {submitError ? (
            <div
              role="alert"
              className="flex items-center gap-2 rounded-lg border border-rose-200 bg-rose-50 p-2.5 text-xs text-rose-700 dark:border-rose-800/70 dark:bg-rose-950/50 dark:text-rose-300"
            >
              <AlertCircle className="h-4 w-4 shrink-0" aria-hidden="true" />
              <span>{submitError}</span>
            </div>
          ) : null}

          <FormField
            label={isId ? 'Entitas Keuangan' : 'Financial Organization'}
            required
            error={ledgerForm.formState.errors.financialOrganizationId?.message}
          >
            <Controller
              control={ledgerForm.control}
              name="financialOrganizationId"
              render={({ field }) => (
                <Select
                  value={field.value}
                  onValueChange={field.onChange}
                  options={financialOrgs.map((f) => ({ value: f.id, label: `${f.code} — ${f.name}` }))}
                />
              )}
            />
          </FormField>

          <FormField
            label={isId ? 'Kode Ledger' : 'Ledger Code'}
            required
            error={ledgerForm.formState.errors.code?.message}
          >
            <Input placeholder="LEDGER-PRIMARY-IDR" {...ledgerForm.register('code')} />
          </FormField>

          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <FormField
              label={isId ? 'Tipe Ledger' : 'Ledger Type'}
              required
              error={ledgerForm.formState.errors.ledgerType?.message}
            >
              <Controller
                control={ledgerForm.control}
                name="ledgerType"
                render={({ field }) => (
                  <Select
                    value={field.value}
                    onValueChange={field.onChange}
                    options={[
                      { value: 'Primary', label: 'Primary' },
                      { value: 'Secondary', label: 'Secondary' },
                      { value: 'Consolidation', label: 'Consolidation' },
                    ]}
                  />
                )}
              />
            </FormField>

            <FormField
              label={isId ? 'Mata Uang' : 'Currency'}
              required
              error={ledgerForm.formState.errors.currencyCode?.message}
            >
              <Controller
                control={ledgerForm.control}
                name="currencyCode"
                render={({ field }) => (
                  <Select
                    value={field.value}
                    onValueChange={field.onChange}
                    options={currencyOptions}
                  />
                )}
              />
            </FormField>
          </div>
        </form>
      </AppDialog>
    </>
  );
}
