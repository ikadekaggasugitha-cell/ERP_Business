import { useEffect, useState } from 'react';
import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { AlertCircle } from 'lucide-react';
import { Controller, useForm } from 'react-hook-form';
import { toast } from 'sonner';
import { AppDialog } from '../../components/ui/AppDialog';
import { Button } from '../../components/ui/Button';
import { FormField } from '../../components/ui/FormField';
import { Input } from '../../components/ui/Input';
import { Select } from '../../components/ui/Select';
import { apiClient, applyApiErrorsToForm } from '../../lib/api';
import { showApiError } from '@/lib/feature-utils';
import {
  fiscalCalendarSchema,
  fiscalPeriodSchema,
  fiscalYearSchema,
  type FiscalCalendarDto,
  type FiscalCalendarFormValues,
  type FiscalPeriodDto,
  type FiscalPeriodFormValues,
  type FiscalYearDto,
  type FiscalYearFormValues,
} from './coa-types';

export interface FiscalPeriodDialogsProps {
  isId: boolean;
  calendars: FiscalCalendarDto[];
  fiscalYears: FiscalYearDto[];
  yearById: Map<string, FiscalYearDto>;
  selectedYearId: string;
  periodsCount: number;
  calendarDialogOpen: boolean;
  onCalendarDialogOpenChange: (open: boolean) => void;
  yearDialogOpen: boolean;
  onYearDialogOpenChange: (open: boolean) => void;
  onYearCreated: (yearId: string) => void;
  periodDialogOpen: boolean;
  onPeriodDialogOpenChange: (open: boolean) => void;
}

export function FiscalPeriodDialogs({
  isId,
  calendars,
  fiscalYears,
  yearById,
  selectedYearId,
  periodsCount,
  calendarDialogOpen,
  onCalendarDialogOpenChange,
  yearDialogOpen,
  onYearDialogOpenChange,
  onYearCreated,
  periodDialogOpen,
  onPeriodDialogOpenChange,
}: FiscalPeriodDialogsProps) {
  const queryClient = useQueryClient();
  const [submitError, setSubmitError] = useState<string | null>(null);

  const calendarForm = useForm<FiscalCalendarFormValues>({
    resolver: zodResolver(fiscalCalendarSchema),
    defaultValues: { code: '', name: '', periodType: 'Monthly' },
  });

  const yearForm = useForm<FiscalYearFormValues>({
    resolver: zodResolver(fiscalYearSchema),
    defaultValues: {
      fiscalCalendarId: '',
      yearNo: new Date().getFullYear(),
      name: `FY ${new Date().getFullYear()}`,
      startDate: `${new Date().getFullYear()}-01-01`,
      endDate: `${new Date().getFullYear()}-12-31`,
    },
  });

  const periodForm = useForm<FiscalPeriodFormValues>({
    resolver: zodResolver(fiscalPeriodSchema),
    defaultValues: {
      fiscalYearId: '',
      periodNo: 1,
      startDate: `${new Date().getFullYear()}-01-01`,
      endDate: `${new Date().getFullYear()}-01-31`,
    },
  });

  useEffect(() => {
    if (!calendarDialogOpen) return;
    setSubmitError(null);
    calendarForm.reset({ code: '', name: '', periodType: 'Monthly' });
  }, [calendarDialogOpen, calendarForm]);

  useEffect(() => {
    if (!yearDialogOpen) return;
    setSubmitError(null);
    const yr = new Date().getFullYear();
    yearForm.reset({
      fiscalCalendarId: calendars[0]?.id ?? '',
      yearNo: yr,
      name: `FY ${yr}`,
      startDate: `${yr}-01-01`,
      endDate: `${yr}-12-31`,
    });
  }, [yearDialogOpen, calendars, yearForm]);

  useEffect(() => {
    if (!periodDialogOpen) return;
    setSubmitError(null);
    const activeYear =
      (selectedYearId !== 'ALL' ? yearById.get(selectedYearId) : undefined) ?? fiscalYears[0];
    const nextPeriodNo = periodsCount + 1;
    periodForm.reset({
      fiscalYearId: activeYear?.id ?? '',
      periodNo: nextPeriodNo,
      startDate: activeYear?.startDate ?? `${new Date().getFullYear()}-01-01`,
      endDate: activeYear?.endDate ?? `${new Date().getFullYear()}-01-31`,
    });
  }, [periodDialogOpen, selectedYearId, yearById, fiscalYears, periodsCount, periodForm]);

  const invalidateFiscal = () => {
    void queryClient.invalidateQueries({ queryKey: ['fiscal-periods'] });
    void queryClient.invalidateQueries({ queryKey: ['coa-accounts'] });
  };

  const createCalendarMutation = useMutation({
    mutationFn: async (vals: FiscalCalendarFormValues) =>
      apiClient<FiscalCalendarDto>('/fiscal-calendars', {
        method: 'POST',
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify(vals),
      }),
    onSuccess: (created) => {
      invalidateFiscal();
      onCalendarDialogOpenChange(false);
      toast.success(
        isId ? `Kalender Fiskal ${created.code} dibuat.` : `Fiscal Calendar ${created.code} created.`
      );
    },
    onError: (err) => {
      applyApiErrorsToForm(err, calendarForm.setError);
      const fallback = 'Failed to create fiscal calendar';
      setSubmitError(err instanceof Error && err.message ? err.message : fallback);
      showApiError(err, fallback);
    },
  });

  const createYearMutation = useMutation({
    mutationFn: async (vals: FiscalYearFormValues) =>
      apiClient<FiscalYearDto>('/fiscal-years', {
        method: 'POST',
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify(vals),
      }),
    onSuccess: (created) => {
      invalidateFiscal();
      onYearDialogOpenChange(false);
      onYearCreated(created.id);
      toast.success(
        isId ? `Tahun Fiskal ${created.name} dibuat.` : `Fiscal Year ${created.name} created.`
      );
    },
    onError: (err) => {
      applyApiErrorsToForm(err, yearForm.setError);
      const fallback = 'Failed to create fiscal year';
      setSubmitError(err instanceof Error && err.message ? err.message : fallback);
      showApiError(err, fallback);
    },
  });

  const createPeriodMutation = useMutation({
    mutationFn: async (vals: FiscalPeriodFormValues) =>
      apiClient<FiscalPeriodDto>('/fiscal-periods', {
        method: 'POST',
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify(vals),
      }),
    onSuccess: (created) => {
      invalidateFiscal();
      onPeriodDialogOpenChange(false);
      toast.success(
        isId ? `Periode #${created.periodNo} dibuat.` : `Fiscal Period #${created.periodNo} created.`
      );
    },
    onError: (err) => {
      applyApiErrorsToForm(err, periodForm.setError);
      const fallback = 'Failed to create fiscal period';
      setSubmitError(err instanceof Error && err.message ? err.message : fallback);
      showApiError(err, fallback);
    },
  });

  return (
    <>
      <AppDialog
        open={calendarDialogOpen}
        onOpenChange={onCalendarDialogOpenChange}
        size="sm"
        title={isId ? 'Buat Kalender Fiskal' : 'Create Fiscal Calendar'}
        footer={
          <>
            <Button variant="outline" onClick={() => onCalendarDialogOpenChange(false)}>
              {isId ? 'Batal' : 'Cancel'}
            </Button>
            <Button
              type="submit"
              form="calendar-create-form"
              isLoading={createCalendarMutation.isPending}
            >
              {isId ? 'Simpan Kalender' : 'Save Calendar'}
            </Button>
          </>
        }
      >
        <form
          id="calendar-create-form"
          onSubmit={calendarForm.handleSubmit((vals) => {
            setSubmitError(null);
            createCalendarMutation.mutate(vals);
          })}
          className="space-y-3"
          noValidate
        >
          {submitError ? (
            <div
              role="alert"
              className="flex items-center gap-2 rounded-lg border border-rose-200 bg-rose-50 p-2 text-xs text-rose-700 dark:border-rose-800/70 dark:bg-rose-950/50 dark:text-rose-300"
            >
              <AlertCircle className="h-4 w-4 shrink-0" aria-hidden="true" />
              <span>{submitError}</span>
            </div>
          ) : null}
          <FormField
            label={isId ? 'Kode' : 'Code'}
            required
            error={calendarForm.formState.errors.code?.message}
          >
            <Input placeholder="CAL-STD" {...calendarForm.register('code')} />
          </FormField>
          <FormField
            label={isId ? 'Nama' : 'Name'}
            required
            error={calendarForm.formState.errors.name?.message}
          >
            <Input placeholder="Kalender Standar Jan-Des" {...calendarForm.register('name')} />
          </FormField>
          <FormField
            label={isId ? 'Frekuensi Periode' : 'Period Type'}
            required
            error={calendarForm.formState.errors.periodType?.message}
          >
            <Controller
              control={calendarForm.control}
              name="periodType"
              render={({ field }) => (
                <Select
                  value={field.value}
                  onValueChange={field.onChange}
                  options={[
                    { value: 'Monthly', label: isId ? 'Bulanan (Monthly)' : 'Monthly' },
                    { value: 'Quarterly', label: isId ? 'Kuartalan (Quarterly)' : 'Quarterly' },
                  ]}
                />
              )}
            />
          </FormField>
        </form>
      </AppDialog>

      <AppDialog
        open={yearDialogOpen}
        onOpenChange={onYearDialogOpenChange}
        size="md"
        title={isId ? 'Buat Tahun Fiskal' : 'Create Fiscal Year'}
        footer={
          <>
            <Button variant="outline" onClick={() => onYearDialogOpenChange(false)}>
              {isId ? 'Batal' : 'Cancel'}
            </Button>
            <Button type="submit" form="year-create-form" isLoading={createYearMutation.isPending}>
              {isId ? 'Simpan Tahun Fiskal' : 'Save Fiscal Year'}
            </Button>
          </>
        }
      >
        <form
          id="year-create-form"
          onSubmit={yearForm.handleSubmit((vals) => {
            setSubmitError(null);
            createYearMutation.mutate(vals);
          })}
          className="space-y-3"
          noValidate
        >
          {submitError ? (
            <div
              role="alert"
              className="flex items-center gap-2 rounded-lg border border-rose-200 bg-rose-50 p-2 text-xs text-rose-700 dark:border-rose-800/70 dark:bg-rose-950/50 dark:text-rose-300"
            >
              <AlertCircle className="h-4 w-4 shrink-0" aria-hidden="true" />
              <span>{submitError}</span>
            </div>
          ) : null}
          <FormField
            label={isId ? 'Kalender Fiskal' : 'Fiscal Calendar'}
            required
            error={yearForm.formState.errors.fiscalCalendarId?.message}
          >
            <Controller
              control={yearForm.control}
              name="fiscalCalendarId"
              render={({ field }) => (
                <Select
                  value={field.value}
                  onValueChange={field.onChange}
                  options={calendars.map((c) => ({ value: c.id, label: `${c.code} — ${c.name}` }))}
                />
              )}
            />
          </FormField>
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <FormField
              label={isId ? 'Tahun' : 'Year No'}
              required
              error={yearForm.formState.errors.yearNo?.message}
            >
              <Input type="number" {...yearForm.register('yearNo')} />
            </FormField>
            <FormField
              label={isId ? 'Nama' : 'Name'}
              required
              error={yearForm.formState.errors.name?.message}
            >
              <Input {...yearForm.register('name')} />
            </FormField>
            <FormField
              label={isId ? 'Tanggal Mulai' : 'Start Date'}
              required
              error={yearForm.formState.errors.startDate?.message}
            >
              <Input type="date" {...yearForm.register('startDate')} />
            </FormField>
            <FormField
              label={isId ? 'Tanggal Selesai' : 'End Date'}
              required
              error={yearForm.formState.errors.endDate?.message}
            >
              <Input type="date" {...yearForm.register('endDate')} />
            </FormField>
          </div>
        </form>
      </AppDialog>

      <AppDialog
        open={periodDialogOpen}
        onOpenChange={onPeriodDialogOpenChange}
        size="md"
        title={isId ? 'Buat Periode Fiskal Baru' : 'Create Fiscal Period'}
        footer={
          <>
            <Button variant="outline" onClick={() => onPeriodDialogOpenChange(false)}>
              {isId ? 'Batal' : 'Cancel'}
            </Button>
            <Button
              type="submit"
              form="period-create-form"
              isLoading={createPeriodMutation.isPending}
            >
              {isId ? 'Simpan Periode' : 'Save Period'}
            </Button>
          </>
        }
      >
        <form
          id="period-create-form"
          onSubmit={periodForm.handleSubmit((vals) => {
            setSubmitError(null);
            createPeriodMutation.mutate(vals);
          })}
          className="space-y-3"
          noValidate
        >
          {submitError ? (
            <div
              role="alert"
              className="flex items-center gap-2 rounded-lg border border-rose-200 bg-rose-50 p-2 text-xs text-rose-700 dark:border-rose-800/70 dark:bg-rose-950/50 dark:text-rose-300"
            >
              <AlertCircle className="h-4 w-4 shrink-0" aria-hidden="true" />
              <span>{submitError}</span>
            </div>
          ) : null}
          <FormField
            label={isId ? 'Tahun Fiskal' : 'Fiscal Year'}
            required
            error={periodForm.formState.errors.fiscalYearId?.message}
          >
            <Controller
              control={periodForm.control}
              name="fiscalYearId"
              render={({ field }) => (
                <Select
                  value={field.value}
                  onValueChange={field.onChange}
                  options={fiscalYears.map((y) => ({ value: y.id, label: `${y.yearNo} — ${y.name}` }))}
                />
              )}
            />
          </FormField>
          <FormField
            label={isId ? 'Nomor Periode' : 'Period No'}
            required
            error={periodForm.formState.errors.periodNo?.message}
          >
            <Input type="number" min={1} max={24} {...periodForm.register('periodNo')} />
          </FormField>
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <FormField
              label={isId ? 'Tanggal Mulai' : 'Start Date'}
              required
              error={periodForm.formState.errors.startDate?.message}
            >
              <Input type="date" {...periodForm.register('startDate')} />
            </FormField>
            <FormField
              label={isId ? 'Tanggal Selesai' : 'End Date'}
              required
              error={periodForm.formState.errors.endDate?.message}
            >
              <Input type="date" {...periodForm.register('endDate')} />
            </FormField>
          </div>
        </form>
      </AppDialog>
    </>
  );
}
