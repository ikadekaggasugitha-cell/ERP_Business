import { Plus, X } from 'lucide-react';
import { AppDialog } from '@/components/ui/AppDialog';
import { Button } from '@/components/ui/Button';
import { Combobox } from '@/components/ui/Combobox';
import { FormField } from '@/components/ui/FormField';
import { Input } from '@/components/ui/Input';
import { MoneyInput } from '@/components/ui/MoneyInput';
import { Select } from '@/components/ui/Select';
import { Switch } from '@/components/ui/Switch';
import {
  PTKP_OPTIONS,
  type CalculateEmployeeInput,
  type PayrollRunDetail,
} from './payroll-api';
import type { PayrollText } from './payroll-i18n';

interface CalculatePayrollDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  totalAmountInput: string;
  onTotalAmountChange: (val: string) => void;
  calcLines: CalculateEmployeeInput[];
  employeeOptions: Array<{ value: string; label: string }>;
  currencyCode: string;
  isPending: boolean;
  onAddLine: () => void;
  onUpdateLine: (idx: number, patch: Partial<CalculateEmployeeInput>) => void;
  onRemoveLine: (idx: number) => void;
  onSubmit: () => void;
  txt: PayrollText;
}

export function CalculatePayrollDialog({
  open,
  onOpenChange,
  totalAmountInput,
  onTotalAmountChange,
  calcLines,
  employeeOptions,
  currencyCode,
  isPending,
  onAddLine,
  onUpdateLine,
  onRemoveLine,
  onSubmit,
  txt,
}: CalculatePayrollDialogProps) {
  return (
    <AppDialog
      open={open}
      onOpenChange={onOpenChange}
      title={txt.calculate}
      description="Compute Indonesia statutory payroll (PPh 21 + BPJS) per employee or enter a batch total."
      size="xl"
      footer={
        <div className="flex justify-end gap-2">
          <Button variant="secondary" onClick={() => onOpenChange(false)} disabled={isPending}>
            {txt.cancel}
          </Button>
          <Button onClick={onSubmit} disabled={isPending}>
            {txt.calculate}
          </Button>
        </div>
      }
    >
      <div className="space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <p className="text-xs text-[var(--text-secondary)]">
            Add explicit employee salary lines below, or leave lines empty and specify a batch total amount.
          </p>
          <Button size="sm" variant="secondary" onClick={onAddLine}>
            <Plus className="mr-1.5 h-3.5 w-3.5" />
            Add Employee Line
          </Button>
        </div>

        {calcLines.length === 0 ? (
          <FormField
            label="Batch Total Amount (Optional Quick Mode)"
            hint="Leave 0.00 to let backend auto-resolve active employee compensation grades."
          >
            <MoneyInput
              value={totalAmountInput}
              onValueChange={onTotalAmountChange}
              currency={currencyCode}
            />
          </FormField>
        ) : (
          <div className="max-h-96 space-y-3 overflow-y-auto pr-1">
            {calcLines.map((line, idx) => (
              <div
                key={idx}
                className="rounded-xl border border-[var(--border-subtle)] bg-[var(--surface-subtle)] p-3"
              >
                <div className="mb-2 flex items-center justify-between">
                  <span className="text-xs font-semibold text-[var(--text-muted)]">
                    Employee #{idx + 1}
                  </span>
                  <Button
                    size="sm"
                    variant="ghost"
                    onClick={() => onRemoveLine(idx)}
                    aria-label="Remove employee line"
                  >
                    <X className="h-3.5 w-3.5" />
                  </Button>
                </div>
                <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
                  <FormField label="Employee" className="sm:col-span-2">
                    <Combobox
                      value={line.employeeId}
                      onValueChange={(v) => onUpdateLine(idx, { employeeId: v })}
                      options={employeeOptions}
                      placeholder="Select employee..."
                    />
                  </FormField>
                  <FormField label="PTKP Tax Status">
                    <Select
                      value={line.ptkp ?? 'TK/0'}
                      onValueChange={(v) => onUpdateLine(idx, { ptkp: v })}
                      options={[...PTKP_OPTIONS]}
                    />
                  </FormField>
                  <FormField label="Basic Salary">
                    <MoneyInput
                      value={line.basicSalary ?? '0.00'}
                      onValueChange={(v) => onUpdateLine(idx, { basicSalary: v })}
                      currency={currencyCode}
                    />
                  </FormField>
                  <FormField label="Allowance">
                    <MoneyInput
                      value={line.allowance ?? '0.00'}
                      onValueChange={(v) => onUpdateLine(idx, { allowance: v })}
                      currency={currencyCode}
                    />
                  </FormField>
                  <FormField label="Other Deductions">
                    <MoneyInput
                      value={line.otherDeductions ?? '0.00'}
                      onValueChange={(v) => onUpdateLine(idx, { otherDeductions: v })}
                      currency={currencyCode}
                    />
                  </FormField>
                  <div className="flex items-center gap-2 sm:col-span-3">
                    <Switch
                      checked={line.hasNpwp ?? true}
                      onCheckedChange={(checked) => onUpdateLine(idx, { hasNpwp: checked })}
                      label="Has NPWP"
                    />
                    <span className="text-xs text-[var(--text-secondary)]">
                      Employee holds active NPWP
                    </span>
                  </div>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>
    </AppDialog>
  );
}

interface PostPayrollDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  glJournalRefInput: string;
  onGlJournalRefChange: (val: string) => void;
  isPending: boolean;
  onSubmit: () => void;
  txt: PayrollText;
}

export function PostPayrollDialog({
  open,
  onOpenChange,
  glJournalRefInput,
  onGlJournalRefChange,
  isPending,
  onSubmit,
  txt,
}: PostPayrollDialogProps) {
  return (
    <AppDialog
      open={open}
      onOpenChange={onOpenChange}
      title={txt.postToGl}
      description="Finalize payroll run and assign an optional GL Journal Reference."
      size="sm"
      footer={
        <div className="flex justify-end gap-2">
          <Button variant="secondary" onClick={() => onOpenChange(false)} disabled={isPending}>
            {txt.cancel}
          </Button>
          <Button onClick={onSubmit} disabled={isPending}>
            {txt.postToGl}
          </Button>
        </div>
      }
    >
      <FormField label="GL Journal Reference" htmlFor="pr-gl-ref">
        <Input
          id="pr-gl-ref"
          value={glJournalRefInput}
          onChange={(e) => onGlJournalRefChange(e.target.value)}
          placeholder="JV-PR-202611-01"
        />
      </FormField>
    </AppDialog>
  );
}

interface DeletePayrollDraftDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  run: PayrollRunDetail | undefined;
  isPending: boolean;
  onConfirm: () => void;
  txt: PayrollText;
}

export function DeletePayrollDraftDialog({
  open,
  onOpenChange,
  run,
  isPending,
  onConfirm,
  txt,
}: DeletePayrollDraftDialogProps) {
  return (
    <AppDialog
      open={open}
      onOpenChange={onOpenChange}
      title={txt.confirmDeleteTitle}
      description={txt.confirmDeleteDesc}
      size="sm"
      footer={
        <div className="flex justify-end gap-2">
          <Button variant="secondary" onClick={() => onOpenChange(false)} disabled={isPending}>
            {txt.cancel}
          </Button>
          <Button variant="danger" onClick={onConfirm} disabled={isPending}>
            {txt.deleteDraft}
          </Button>
        </div>
      }
    >
      {run && (
        <div className="rounded-lg border border-rose-500/20 bg-rose-500/5 p-3 text-sm font-mono">
          {run.runNo} · v{run.rowVersion}
        </div>
      )}
    </AppDialog>
  );
}
