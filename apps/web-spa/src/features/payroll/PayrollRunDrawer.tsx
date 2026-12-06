import { useMemo, useState } from 'react';
import { Calculator, CheckCircle2, Send, Trash2 } from 'lucide-react';
import { toast } from 'sonner';
import { Button } from '@/components/ui/Button';
import { ErrorState } from '@/components/ui/ErrorState';
import { SideDrawer } from '@/components/ui/SideDrawer';
import { StatusBadge } from '@/components/ui/StatusBadge';
import { extractApiFieldErrors } from '@/lib/api';
import { useEmployeesQuery } from '../hr/hr-api';
import {
  CalculatePayrollDialog,
  DeletePayrollDraftDialog,
  PostPayrollDialog,
} from './PayrollActionDialogs';
import { PayrollLinesSection } from './PayrollLinesSection';
import {
  useApprovePayrollMutation,
  useCalculatePayrollMutation,
  useDeletePayrollRunMutation,
  usePayrollRunDetailQuery,
  usePostPayrollMutation,
  type CalculateEmployeeInput,
} from './payroll-api';
import { formatPayrollPeriod, usePayrollText } from './payroll-i18n';

interface PayrollRunDrawerProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  runId: string | null;
  orgId: string | undefined;
  currencyCode: string;
  canWrite: boolean;
  canApprove: boolean;
}

const LIFECYCLE_STEPS = ['DRAFT', 'CALCULATED', 'APPROVED', 'POSTED'] as const;

export function PayrollRunDrawer({
  open,
  onOpenChange,
  runId,
  orgId,
  currencyCode,
  canWrite,
  canApprove,
}: PayrollRunDrawerProps) {
  const txt = usePayrollText();
  const detailQuery = usePayrollRunDetailQuery(orgId, open ? runId : null);
  const employeesQuery = useEmployeesQuery(orgId, { page: 1, size: 100, status: 'Active' });

  const calculateMutation = useCalculatePayrollMutation();
  const approveMutation = useApprovePayrollMutation();
  const postMutation = usePostPayrollMutation();
  const deleteMutation = useDeletePayrollRunMutation();

  const [calcDialogOpen, setCalcDialogOpen] = useState(false);
  const [totalAmountInput, setTotalAmountInput] = useState('');
  const [calcLines, setCalcLines] = useState<CalculateEmployeeInput[]>([]);

  const [postDialogOpen, setPostDialogOpen] = useState(false);
  const [glJournalRefInput, setGlJournalRefInput] = useState('');
  const [deleteConfirmOpen, setDeleteConfirmOpen] = useState(false);

  const run = detailQuery.data;
  const statusUpper = (run?.status ?? '').toUpperCase();
  const stepIndex = LIFECYCLE_STEPS.indexOf(
    statusUpper as (typeof LIFECYCLE_STEPS)[number],
  );

  const employees = useMemo(() => employeesQuery.data?.items ?? [], [employeesQuery.data]);
  const employeeLookup = useMemo(() => {
    const m = new Map<string, string>();
    for (const emp of employees) {
      m.set(emp.id, `${emp.employeeNo} — ${emp.fullName}`);
    }
    return m;
  }, [employees]);

  const employeeOptions = useMemo(
    () =>
      employees.map((emp) => ({
        value: emp.id,
        label: `${emp.employeeNo} — ${emp.fullName}`,
      })),
    [employees],
  );

  const results = useMemo(() => run?.results ?? [], [run]);

  const anyMutating =
    calculateMutation.isPending ||
    approveMutation.isPending ||
    postMutation.isPending ||
    deleteMutation.isPending;

  const openCalculateDialog = () => {
    setTotalAmountInput('');
    setCalcLines([]);
    setCalcDialogOpen(true);
  };

  const addCalcLine = () => {
    setCalcLines((prev) => [
      ...prev,
      {
        employeeId: employees[0]?.id ?? '',
        basicSalary: '10000000.00',
        allowance: '0.00',
        bonus: '0.00',
        otherDeductions: '0.00',
        ptkp: 'TK/0',
        hasNpwp: true,
      },
    ]);
  };

  const updateCalcLine = (idx: number, patch: Partial<CalculateEmployeeInput>) => {
    setCalcLines((prev) => prev.map((line, i) => (i === idx ? { ...line, ...patch } : line)));
  };

  const removeCalcLine = (idx: number) => {
    setCalcLines((prev) => prev.filter((_, i) => i !== idx));
  };

  const handleRunCalculate = async () => {
    if (!run) return;
    try {
      await calculateMutation.mutateAsync({
        id: run.id,
        rowVersion: run.rowVersion,
        payload: {
          totalAmount:
            calcLines.length === 0 && totalAmountInput && totalAmountInput !== '0.00'
              ? totalAmountInput
              : undefined,
          employees: calcLines.filter((l) => l.employeeId.trim() !== ''),
        },
      });
      toast.success(txt.runCalculated);
      setCalcDialogOpen(false);
    } catch (err) {
      toast.error(extractApiFieldErrors(err).message);
    }
  };

  const handleApprove = async () => {
    if (!run) return;
    try {
      await approveMutation.mutateAsync({ id: run.id, rowVersion: run.rowVersion });
      toast.success(txt.runApproved);
    } catch (err) {
      toast.error(extractApiFieldErrors(err).message);
    }
  };

  const handlePostToGl = async () => {
    if (!run) return;
    try {
      await postMutation.mutateAsync({
        id: run.id,
        rowVersion: run.rowVersion,
        glJournalRef: glJournalRefInput,
      });
      toast.success(txt.runPosted);
      setPostDialogOpen(false);
    } catch (err) {
      toast.error(extractApiFieldErrors(err).message);
    }
  };

  const handleDeleteDraft = async () => {
    if (!run) return;
    try {
      await deleteMutation.mutateAsync({ id: run.id, rowVersion: run.rowVersion });
      toast.success(txt.runDeleted);
      setDeleteConfirmOpen(false);
      onOpenChange(false);
    } catch (err) {
      toast.error(extractApiFieldErrors(err).message);
    }
  };

  return (
    <>
      <SideDrawer
        open={open}
        onOpenChange={onOpenChange}
        title={run ? `${run.runNo} (${formatPayrollPeriod(run.periodMonth, run.periodYear)})` : 'Payroll Run'}
        description={
          run
            ? `Version v${run.rowVersion}${run.glJournalRef ? ` · GL Ref: ${run.glJournalRef}` : ''}`
            : undefined
        }
        size="xl"
      >
        {detailQuery.isLoading ? (
          <div className="space-y-3 py-6">
            <div className="h-16 animate-pulse rounded-lg bg-[var(--surface-muted)]" />
            <div className="h-40 animate-pulse rounded-lg bg-[var(--surface-muted)]" />
          </div>
        ) : detailQuery.isError ? (
          <ErrorState error={detailQuery.error} onRetry={() => void detailQuery.refetch()} />
        ) : run ? (
          <div className="space-y-5">
            {/* Status Stepper */}
            <div className="rounded-xl border border-[var(--border-subtle)] bg-[var(--surface-subtle)] p-4">
              <div className="flex flex-wrap items-center justify-between gap-3">
                <div className="flex items-center gap-2">
                  <StatusBadge status={run.status} />
                  {run.correlationId && (
                    <span className="font-mono text-xs text-[var(--text-muted)]">
                      corr: {run.correlationId.slice(0, 8)}
                    </span>
                  )}
                </div>

                {(canWrite || canApprove) && (
                  <div className="flex flex-wrap items-center gap-2">
                    {canWrite && statusUpper === 'DRAFT' && (
                      <>
                        <Button size="sm" onClick={openCalculateDialog} disabled={anyMutating}>
                          <Calculator className="mr-1.5 h-3.5 w-3.5" />
                          {txt.calculate}
                        </Button>
                        <Button
                          size="sm"
                          variant="danger"
                          onClick={() => setDeleteConfirmOpen(true)}
                          disabled={anyMutating}
                        >
                          <Trash2 className="mr-1.5 h-3.5 w-3.5" />
                          {txt.deleteDraft}
                        </Button>
                      </>
                    )}
                    {canApprove && statusUpper === 'CALCULATED' && (
                      <Button size="sm" onClick={() => void handleApprove()} disabled={anyMutating}>
                        <CheckCircle2 className="mr-1.5 h-3.5 w-3.5" />
                        {txt.approve}
                      </Button>
                    )}
                    {canWrite && statusUpper === 'APPROVED' && (
                      <Button
                        size="sm"
                        onClick={() => {
                          setGlJournalRefInput(
                            run.runNo.startsWith('PR-') ? `JV-${run.runNo}` : `JV-PR-${run.runNo}`,
                          );
                          setPostDialogOpen(true);
                        }}
                        disabled={anyMutating}
                      >
                        <Send className="mr-1.5 h-3.5 w-3.5" />
                        {txt.postToGl}
                      </Button>
                    )}
                  </div>
                )}
              </div>

              <div className="mt-4 grid grid-cols-4 gap-2">
                {LIFECYCLE_STEPS.map((step, idx) => {
                  const completed = stepIndex >= idx;
                  return (
                    <div
                      key={step}
                      className={`rounded-lg border px-2.5 py-1.5 text-center text-xs font-semibold ${
                        completed
                          ? 'border-emerald-500/40 bg-emerald-500/10 text-emerald-700 dark:text-emerald-300'
                          : 'border-[var(--border-subtle)] bg-[var(--surface-card)] text-[var(--text-muted)]'
                      }`}
                    >
                      {idx + 1}. {step}
                    </div>
                  );
                })}
              </div>
            </div>

            <PayrollLinesSection
              results={results}
              employeeLookup={employeeLookup}
              currencyCode={currencyCode}
              txt={txt}
            />
          </div>
        ) : null}
      </SideDrawer>

      <CalculatePayrollDialog
        open={calcDialogOpen}
        onOpenChange={setCalcDialogOpen}
        totalAmountInput={totalAmountInput}
        onTotalAmountChange={setTotalAmountInput}
        calcLines={calcLines}
        employeeOptions={employeeOptions}
        currencyCode={currencyCode}
        isPending={calculateMutation.isPending}
        onAddLine={addCalcLine}
        onUpdateLine={updateCalcLine}
        onRemoveLine={removeCalcLine}
        onSubmit={() => void handleRunCalculate()}
        txt={txt}
      />

      <PostPayrollDialog
        open={postDialogOpen}
        onOpenChange={setPostDialogOpen}
        glJournalRefInput={glJournalRefInput}
        onGlJournalRefChange={setGlJournalRefInput}
        isPending={postMutation.isPending}
        onSubmit={() => void handlePostToGl()}
        txt={txt}
      />

      <DeletePayrollDraftDialog
        open={deleteConfirmOpen}
        onOpenChange={setDeleteConfirmOpen}
        run={run}
        isPending={deleteMutation.isPending}
        onConfirm={() => void handleDeleteDraft()}
        txt={txt}
      />
    </>
  );
}
