import { useMemo, useState } from 'react';
import { Banknote, CheckCircle2, Plus, Receipt, XCircle } from 'lucide-react';
import { toast } from 'sonner';
import { VirtualizedTable, type ColumnDef } from '@/components/data-table/VirtualizedTable';
import { AppDialog } from '@/components/ui/AppDialog';
import { Button } from '@/components/ui/Button';
import { FormField } from '@/components/ui/FormField';
import { Input } from '@/components/ui/Input';
import { Select } from '@/components/ui/Select';
import { StatusBadge } from '@/components/ui/StatusBadge';
import { formatCurrency, formatDate } from '@/lib/decimal';
import { cleanOptional, indexById, showApiError, todayIso } from '@/lib/feature-utils';
import { useUiStore } from '@/store/ui-store';
import {
  useCreateExpenseClaimMutation,
  useExpenseClaimsQuery,
  useTransitionExpenseClaimMutation,
  type HrEmployee,
  type HrExpenseClaim,
} from './hr-api';

interface HrExpensesTabProps {
  orgId: string | undefined;
  currencyCode: string;
  canWrite: boolean;
  employees: HrEmployee[];
}

export function HrExpensesTab({ orgId, currencyCode, canWrite, employees }: HrExpensesTabProps) {
  const locale = useUiStore((s) => s.locale);
  const [open, setOpen] = useState(false);
  const [claimNo, setClaimNo] = useState('');
  const [employeeId, setEmployeeId] = useState('');
  const [claimDate, setClaimDate] = useState(todayIso);
  const [category, setCategory] = useState('Travel');
  const [description, setDescription] = useState('');
  const [amount, setAmount] = useState('0');
  const [receiptRef, setReceiptRef] = useState('');

  const listQ = useExpenseClaimsQuery(orgId);
  const createClaim = useCreateExpenseClaimMutation();
  const transitionClaim = useTransitionExpenseClaimMutation();

  const claims = listQ.data?.items ?? [];
  const empMap = useMemo(() => indexById(employees), [employees]);
  const empOptions = useMemo(
    () => employees.map((e) => ({ value: e.id, label: `${e.employeeNo} — ${e.fullName}` })),
    [employees]
  );

  const cols: ColumnDef<HrExpenseClaim>[] = [
    {
      header: 'Claim No',
      accessorKey: 'claimNo',
      width: '14%',
      cell: (r) => <span className="font-mono font-semibold text-brand-700 dark:text-brand-400">{r.claimNo}</span>,
    },
    {
      header: 'Employee',
      width: '20%',
      cell: (r) => {
        const emp = empMap.get(r.employeeId);
        return <span>{emp ? `${emp.employeeNo} — ${emp.fullName}` : r.employeeId}</span>;
      },
    },
    {
      header: 'Date',
      width: '12%',
      cell: (r) => <span className="font-mono text-xs">{formatDate(r.claimDate, locale)}</span>,
    },
    { header: 'Category', accessorKey: 'category', width: '10%' },
    { header: 'Description', accessorKey: 'description', width: '16%' },
    {
      header: 'Amount',
      width: '12%',
      align: 'right',
      cell: (r) => <span className="font-mono tabular-nums">{formatCurrency(r.amount, r.currencyCode || currencyCode, locale, 2)}</span>,
    },
    {
      header: 'Status',
      width: '10%',
      cell: (r) => <StatusBadge status={r.status.toUpperCase()} label={r.status} />,
    },
    {
      header: 'Action',
      width: '16%',
      align: 'right',
      cell: (r) => {
        if (!canWrite) return null;
        if (r.status === 'Submitted') {
          return (
            <div className="flex justify-end gap-1">
              <Button
                size="sm"
                variant="outline"
                leftIcon={<CheckCircle2 className="h-3 w-3" />}
                onClick={() =>
                  void transitionClaim.mutateAsync({ id: r.id, action: 'approve' }).then(
                    () => toast.success(`Claim ${r.claimNo} approved`),
                    (err) => showApiError(err, 'Approve failed')
                  )
                }
              >
                Approve
              </Button>
              <Button
                size="sm"
                variant="danger"
                leftIcon={<XCircle className="h-3 w-3" />}
                onClick={() =>
                  void transitionClaim.mutateAsync({ id: r.id, action: 'reject' }).then(
                    () => toast.success(`Claim ${r.claimNo} rejected`),
                    (err) => showApiError(err, 'Reject failed')
                  )
                }
              >
                Reject
              </Button>
            </div>
          );
        }
        if (r.status === 'Approved') {
          return (
            <Button
              size="sm"
              variant="primary"
              leftIcon={<Banknote className="h-3 w-3" />}
              onClick={() =>
                void transitionClaim.mutateAsync({ id: r.id, action: 'reimburse' }).then(
                  () => toast.success(`Claim ${r.claimNo} reimbursed`),
                  (err) => showApiError(err, 'Reimburse failed')
                )
              }
            >
              Reimburse
            </Button>
          );
        }
        return null;
      },
    },
  ];

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      await createClaim.mutateAsync({
        claimNo: claimNo.trim(),
        employeeId: employeeId || empOptions[0]?.value || '',
        claimDate,
        category,
        description: description.trim(),
        amount: amount.trim(),
        currencyCode,
        receiptRef: cleanOptional(receiptRef),
      });
      toast.success(`Expense claim ${claimNo} submitted`);
      setOpen(false);
      setClaimNo('');
      setDescription('');
      setAmount('0');
      setReceiptRef('');
    } catch (err) {
      showApiError(err, 'Failed to submit claim');
    }
  };

  return (
    <div className="space-y-4">
      <div className="flex items-center gap-2">
        <Receipt className="h-4 w-4 text-brand-600" />
        <h3 className="text-sm font-semibold text-ink-1">Travel & Expense Reimbursement (SAP Concur / FI-TV)</h3>
      </div>

      <VirtualizedTable
        data={claims}
        columns={cols}
        getRowId={(r) => r.id}
        isLoading={listQ.isLoading}
        error={listQ.error}
        onRetry={() => void listQ.refetch()}
        emptyTitle="No Expense Claims"
        emptyDescription="Submit employee travel, meals, or transport expense claims for approval and reimbursement."
        toolbar={{
          actions:
            canWrite && empOptions.length > 0 ? (
              <Button size="sm" variant="primary" leftIcon={<Plus className="h-3.5 w-3.5" />} onClick={() => setOpen(true)}>
                New Expense Claim
              </Button>
            ) : undefined,
        }}
      />

      <AppDialog open={open} onOpenChange={setOpen} title="Submit Travel & Expense Claim" size="md">
        <form onSubmit={handleCreate} className="space-y-4">
          <div className="grid grid-cols-2 gap-3">
            <FormField label="Claim No" htmlFor="expNo" required>
              <Input id="expNo" value={claimNo} onChange={(e) => setClaimNo(e.target.value)} placeholder="EXP-2026-001" required />
            </FormField>
            <FormField label="Claim Date" htmlFor="expDate" required>
              <Input id="expDate" type="date" value={claimDate} onChange={(e) => setClaimDate(e.target.value)} required />
            </FormField>
          </div>
          <FormField label="Employee" htmlFor="expEmp" required>
            <Select id="expEmp" value={employeeId || empOptions[0]?.value || ''} onValueChange={setEmployeeId} options={empOptions} />
          </FormField>
          <div className="grid grid-cols-2 gap-3">
            <FormField label="Category" htmlFor="expCat" required>
              <Select
                id="expCat"
                value={category}
                onValueChange={setCategory}
                options={[
                  { value: 'Travel', label: 'Travel' },
                  { value: 'Meals', label: 'Meals' },
                  { value: 'Lodging', label: 'Lodging' },
                  { value: 'Transport', label: 'Transport' },
                  { value: 'Other', label: 'Other' },
                ]}
              />
            </FormField>
            <FormField label={`Amount (${currencyCode})`} htmlFor="expAmt" required>
              <Input id="expAmt" value={amount} onChange={(e) => setAmount(e.target.value)} required />
            </FormField>
          </div>
          <FormField label="Description" htmlFor="expDesc" required>
            <Input id="expDesc" value={description} onChange={(e) => setDescription(e.target.value)} placeholder="Client site visit airfare & hotel" required />
          </FormField>
          <FormField label="Receipt Reference (Optional)" htmlFor="expRef">
            <Input id="expRef" value={receiptRef} onChange={(e) => setReceiptRef(e.target.value)} placeholder="INV-TICKET-2026-88" />
          </FormField>
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" onClick={() => setOpen(false)}>Cancel</Button>
            <Button type="submit" variant="primary" isLoading={createClaim.isPending}>Submit Claim</Button>
          </div>
        </form>
      </AppDialog>
    </div>
  );
}
