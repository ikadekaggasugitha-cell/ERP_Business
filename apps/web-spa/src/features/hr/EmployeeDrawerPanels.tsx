import { useMemo, useState } from 'react';
import { Controller, useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Plus } from 'lucide-react';
import { toast } from 'sonner';
import { Button } from '@/components/ui/Button';
import { Combobox } from '@/components/ui/Combobox';
import { EmptyState } from '@/components/ui/EmptyState';
import { ErrorState } from '@/components/ui/ErrorState';
import { FormField } from '@/components/ui/FormField';
import { Input } from '@/components/ui/Input';
import { MoneyInput } from '@/components/ui/MoneyInput';
import { Select } from '@/components/ui/Select';
import { applyApiErrorsToForm } from '@/lib/api';
import { addDecimals, formatCurrency, formatDate } from '@/lib/decimal';
import { indexById, todayIso } from '@/lib/feature-utils';
import {
  createCompensationSchema,
  createEmploymentSchema,
  useCreateCompensationMutation,
  useCreateEmploymentMutation,
  useEmployeeEmploymentsQuery,
  type CreateCompensationValues,
  type CreateEmploymentValues,
  type HrCompensation,
  type HrPosition,
} from './hr-api';
import type { HrText } from './hr-i18n';

const EMPLOYMENT_TYPE_OPTIONS = [
  { value: 'Permanent', label: 'Permanent (PKWTT)' },
  { value: 'Contract', label: 'Contract (PKWT)' },
  { value: 'Probation', label: 'Probation' },
  { value: 'Intern', label: 'Internship' },
];

interface EmployeeEmploymentPanelProps {
  orgId: string | undefined;
  employeeId: string | null;
  open: boolean;
  positions: HrPosition[];
  canWrite: boolean;
  txt: HrText;
}

export function EmployeeEmploymentPanel({
  orgId,
  employeeId,
  open,
  positions,
  canWrite,
  txt,
}: EmployeeEmploymentPanelProps) {
  const [showForm, setShowForm] = useState(false);
  const employmentsQuery = useEmployeeEmploymentsQuery(orgId, open ? employeeId : null);
  const createEmployment = useCreateEmploymentMutation(employeeId ?? '');

  const employmentForm = useForm<CreateEmploymentValues>({
    resolver: zodResolver(createEmploymentSchema),
    defaultValues: {
      positionId: '',
      employmentType: 'Permanent',
      effectiveFrom: todayIso(),
      effectiveTo: '',
    },
  });

  const positionLookup = useMemo(() => indexById(positions), [positions]);
  const positionOptions = useMemo(
    () => positions.map((pos) => ({ value: pos.id, label: `${pos.code} — ${pos.title}` })),
    [positions],
  );

  const handleSubmit = async (values: CreateEmploymentValues) => {
    if (!employeeId) return;
    try {
      await createEmployment.mutateAsync(values);
      toast.success(txt.employmentCreated);
      employmentForm.reset({
        positionId: '',
        employmentType: 'Permanent',
        effectiveFrom: todayIso(),
        effectiveTo: '',
      });
      setShowForm(false);
    } catch (err) {
      toast.error(applyApiErrorsToForm(err, employmentForm.setError));
    }
  };

  return (
    <div className="space-y-4">
      {canWrite && (
        <div className="flex justify-end">
          <Button
            size="sm"
            variant={showForm ? 'secondary' : 'primary'}
            onClick={() => setShowForm((v) => !v)}
          >
            <Plus className="mr-1.5 h-3.5 w-3.5" />
            {txt.addEmployment}
          </Button>
        </div>
      )}

      {showForm && canWrite && (
        <form
          onSubmit={employmentForm.handleSubmit(handleSubmit)}
          className="grid grid-cols-1 gap-3 rounded-xl border border-[var(--border-subtle)] bg-[var(--surface-subtle)] p-4 sm:grid-cols-2"
        >
          <FormField
            label="Position"
            error={employmentForm.formState.errors.positionId?.message}
            required
            className="sm:col-span-2"
          >
            <Controller
              control={employmentForm.control}
              name="positionId"
              render={({ field }) => (
                <Combobox
                  value={field.value}
                  onValueChange={field.onChange}
                  options={positionOptions}
                  placeholder="Choose position..."
                />
              )}
            />
          </FormField>

          <FormField
            label="Employment Type"
            error={employmentForm.formState.errors.employmentType?.message}
            required
          >
            <Controller
              control={employmentForm.control}
              name="employmentType"
              render={({ field }) => (
                <Select
                  value={field.value}
                  onValueChange={field.onChange}
                  options={EMPLOYMENT_TYPE_OPTIONS}
                />
              )}
            />
          </FormField>

          <FormField
            label="Effective From"
            error={employmentForm.formState.errors.effectiveFrom?.message}
            required
          >
            <Input type="date" {...employmentForm.register('effectiveFrom')} />
          </FormField>

          <FormField
            label="Effective To (Optional)"
            error={employmentForm.formState.errors.effectiveTo?.message}
          >
            <Input type="date" {...employmentForm.register('effectiveTo')} />
          </FormField>

          <div className="flex items-end justify-end gap-2">
            <Button type="button" variant="secondary" size="sm" onClick={() => setShowForm(false)}>
              {txt.cancel}
            </Button>
            <Button type="submit" size="sm" disabled={createEmployment.isPending}>
              {txt.save}
            </Button>
          </div>
        </form>
      )}

      {employmentsQuery.isError ? (
        <ErrorState
          error={employmentsQuery.error}
          onRetry={() => void employmentsQuery.refetch()}
        />
      ) : (employmentsQuery.data?.items.length ?? 0) === 0 ? (
        <EmptyState title={txt.emptyEmployments} />
      ) : (
        <div className="space-y-2">
          {employmentsQuery.data?.items.map((emp) => {
            const pos = positionLookup.get(emp.positionId);
            return (
              <div
                key={emp.id}
                className="flex items-center justify-between rounded-lg border border-[var(--border-subtle)] bg-[var(--surface-card)] px-4 py-3 text-sm"
              >
                <div>
                  <div className="font-medium text-[var(--text-primary)]">
                    {pos ? `${pos.code} — ${pos.title}` : emp.positionId}
                  </div>
                  <div className="mt-0.5 text-xs text-[var(--text-muted)]">
                    {emp.employmentType} · {formatDate(emp.effectiveFrom)}
                    {emp.effectiveTo ? ` -> ${formatDate(emp.effectiveTo)}` : ' -> Present'}
                  </div>
                </div>
                <span className="font-mono text-xs text-[var(--text-muted)]">
                  v{emp.rowVersion}
                </span>
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}

interface EmployeeCompensationPanelProps {
  employeeId: string | null;
  compensationsQuery: {
    data?: { items: HrCompensation[] };
    isError: boolean;
    error: unknown;
    refetch: () => Promise<unknown>;
  };
  currencyCode: string;
  canWrite: boolean;
  txt: HrText;
}

export function EmployeeCompensationPanel({
  employeeId,
  compensationsQuery,
  currencyCode,
  canWrite,
  txt,
}: EmployeeCompensationPanelProps) {
  const [showForm, setShowForm] = useState(false);
  const createCompensation = useCreateCompensationMutation(employeeId ?? '');

  const compensationForm = useForm<CreateCompensationValues>({
    resolver: zodResolver(createCompensationSchema),
    defaultValues: {
      componentCode: 'BASE_SALARY',
      amount: '0.00',
      effectiveFrom: todayIso(),
    },
  });

  const compensationList = useMemo(
    () => compensationsQuery.data?.items ?? [],
    [compensationsQuery.data],
  );
  const totalCompensation = useMemo(
    () => compensationList.reduce((acc, item) => addDecimals(acc, item.amount), '0'),
    [compensationList],
  );

  const handleSubmit = async (values: CreateCompensationValues) => {
    if (!employeeId) return;
    try {
      await createCompensation.mutateAsync(values);
      toast.success(txt.compensationCreated);
      compensationForm.reset({
        componentCode: 'BASE_SALARY',
        amount: '0.00',
        effectiveFrom: todayIso(),
      });
      setShowForm(false);
    } catch (err) {
      toast.error(applyApiErrorsToForm(err, compensationForm.setError));
    }
  };

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-emerald-500/20 bg-emerald-500/5 px-4 py-3">
        <div>
          <div className="text-xs font-medium text-[var(--text-muted)]">
            {txt.totalCompensationLabel}
          </div>
          <div
            className="font-mono text-lg font-semibold text-[var(--text-primary)]"
            data-testid="hr-total-compensation"
          >
            {formatCurrency(totalCompensation, currencyCode)}
          </div>
        </div>
        {canWrite && (
          <Button
            size="sm"
            variant={showForm ? 'secondary' : 'primary'}
            onClick={() => setShowForm((v) => !v)}
          >
            <Plus className="mr-1.5 h-3.5 w-3.5" />
            {txt.addCompensation}
          </Button>
        )}
      </div>

      {showForm && canWrite && (
        <form
          onSubmit={compensationForm.handleSubmit(handleSubmit)}
          className="grid grid-cols-1 gap-3 rounded-xl border border-[var(--border-subtle)] bg-[var(--surface-subtle)] p-4 sm:grid-cols-2"
        >
          <FormField
            label="Component Code"
            error={compensationForm.formState.errors.componentCode?.message}
            required
          >
            <Input
              placeholder="BASE_SALARY / TRANSPORT_ALLOWANCE"
              {...compensationForm.register('componentCode')}
            />
          </FormField>

          <FormField
            label="Effective From"
            error={compensationForm.formState.errors.effectiveFrom?.message}
            required
          >
            <Input type="date" {...compensationForm.register('effectiveFrom')} />
          </FormField>

          <FormField
            label="Amount"
            error={compensationForm.formState.errors.amount?.message}
            required
            className="sm:col-span-2"
          >
            <Controller
              control={compensationForm.control}
              name="amount"
              render={({ field }) => (
                <MoneyInput
                  value={field.value}
                  onValueChange={field.onChange}
                  currency={currencyCode}
                />
              )}
            />
          </FormField>

          <div className="flex justify-end gap-2 sm:col-span-2">
            <Button type="button" variant="secondary" size="sm" onClick={() => setShowForm(false)}>
              {txt.cancel}
            </Button>
            <Button type="submit" size="sm" disabled={createCompensation.isPending}>
              {txt.save}
            </Button>
          </div>
        </form>
      )}

      {compensationsQuery.isError ? (
        <ErrorState
          error={compensationsQuery.error}
          onRetry={() => void compensationsQuery.refetch()}
        />
      ) : compensationList.length === 0 ? (
        <EmptyState title={txt.emptyCompensations} />
      ) : (
        <div className="space-y-2">
          {compensationList.map((comp) => (
            <div
              key={comp.id}
              className="flex items-center justify-between rounded-lg border border-[var(--border-subtle)] bg-[var(--surface-card)] px-4 py-3 text-sm"
            >
              <div>
                <div className="font-mono font-medium text-[var(--text-primary)]">
                  {comp.componentCode}
                </div>
                <div className="text-xs text-[var(--text-muted)]">
                  Effective {formatDate(comp.effectiveFrom)}
                </div>
              </div>
              <div className="font-mono font-semibold text-[var(--text-primary)]">
                {formatCurrency(comp.amount, currencyCode)}
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
