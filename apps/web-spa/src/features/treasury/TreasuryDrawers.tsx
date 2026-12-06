import { useEffect, useMemo, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { CheckCircle2, GitCompareArrows, Pencil, Trash2 } from 'lucide-react';
import { toast } from 'sonner';
import { Button } from '../../components/ui/Button';
import { SideDrawer } from '../../components/ui/SideDrawer';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { showApiError } from '@/lib/feature-utils';
import { formatCurrency, formatDate } from '../../lib/utils';
import {
  deletePayment,
  fetchPaymentDetail,
  reconcileBankAccount,
  settlePayment,
  treasuryQueryKeys,
} from './api';
import { paymentStatusTone } from './treasury-helpers';
import type {
  BankAccountDto,
  PaymentDto,
  ReconcileResultDto,
  TreasuryAccountLookupDto,
  TreasuryPartyLookupDto,
} from './types';

export interface BankAccountDetailDrawerProps {
  bankAccount: BankAccountDto | null;
  onClose: () => void;
  coaById: Map<string, TreasuryAccountLookupDto>;
  canWrite: boolean;
  numberLocale: 'id-ID' | 'en-US';
}

export function BankAccountDetailDrawer({
  bankAccount,
  onClose,
  coaById,
  canWrite,
  numberLocale,
}: BankAccountDetailDrawerProps) {
  const queryClient = useQueryClient();
  const [reconcileResult, setReconcileResult] = useState<ReconcileResultDto | null>(null);

  useEffect(() => {
    setReconcileResult(null);
  }, [bankAccount?.id]);

  const reconcileMutation = useMutation({
    mutationFn: (bankId: string) => reconcileBankAccount(bankId),
    onSuccess: async (result) => {
      setReconcileResult(result);
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: treasuryQueryKeys.bankAccountsAll }),
        queryClient.invalidateQueries({ queryKey: treasuryQueryKeys.paymentsAll }),
        queryClient.invalidateQueries({ queryKey: treasuryQueryKeys.statementLinesAll }),
      ]);
      toast.success(
        result.matchedCount > 0
          ? `Reconciliation matched ${result.matchedCount} payment(s)`
          : 'Reconciliation completed with 0 new matches',
      );
    },
    onError: (err) => {
      showApiError(err, 'Bank reconciliation failed');
    },
  });

  return (
    <SideDrawer
      open={Boolean(bankAccount)}
      onOpenChange={(open) => {
        if (!open) {
          setReconcileResult(null);
          onClose();
        }
      }}
      size="lg"
      title={bankAccount ? `Bank Account · ${bankAccount.code}` : 'Bank Account'}
      description={
        bankAccount ? `${bankAccount.bankName} · ${bankAccount.accountNo}` : undefined
      }
      footer={
        bankAccount && canWrite ? (
          <div className="flex justify-end">
            <Button
              variant="primary"
              leftIcon={<GitCompareArrows className="h-4 w-4" />}
              isLoading={reconcileMutation.isPending}
              onClick={() => reconcileMutation.mutate(bankAccount.id)}
            >
              Run Auto-Reconcile
            </Button>
          </div>
        ) : undefined
      }
    >
      {bankAccount ? (
        <div className="space-y-5">
          <div className="grid grid-cols-2 gap-4 rounded-xl border border-slate-200 bg-slate-50 p-4 text-sm">
            <div>
              <p className="text-xs font-medium text-slate-500">Account Code</p>
              <p className="mt-1 font-mono font-semibold text-slate-900">{bankAccount.code}</p>
            </div>
            <div>
              <p className="text-xs font-medium text-slate-500">Currency</p>
              <p className="mt-1 font-mono font-semibold text-slate-900">
                {bankAccount.currencyCode}
              </p>
            </div>
            <div>
              <p className="text-xs font-medium text-slate-500">Bank & Number</p>
              <p className="mt-1 text-slate-800">{bankAccount.bankName}</p>
              <p className="font-mono text-xs text-slate-500">{bankAccount.accountNo}</p>
            </div>
            <div>
              <p className="text-xs font-medium text-slate-500">GL Account</p>
              <p className="mt-1 text-slate-800">
                {coaById.get(bankAccount.glAccountId)?.name ?? bankAccount.glAccountId}
              </p>
            </div>
          </div>

          {reconcileResult && (
            <div className="rounded-xl border border-emerald-200 bg-emerald-50/70 p-4">
              <p className="text-sm font-semibold text-emerald-900">
                Reconciliation Summary: {reconcileResult.matchedCount} match(es) found
              </p>
              {reconcileResult.matches.length > 0 ? (
                <ul className="mt-2 space-y-1.5 text-xs text-emerald-900">
                  {reconcileResult.matches.map((match) => (
                    <li
                      key={`${match.statementLineId}-${match.paymentId}`}
                      className="flex items-center justify-between rounded-md bg-white px-3 py-1.5 ring-1 ring-emerald-200"
                    >
                      <span className="font-mono font-semibold">{match.paymentNo}</span>
                      <span className="font-mono tabular-nums">
                        {formatCurrency(match.amount, bankAccount.currencyCode, numberLocale)}
                      </span>
                    </li>
                  ))}
                </ul>
              ) : (
                <p className="mt-1 text-xs text-emerald-800">
                  No matching settled payments and unreconciled statement lines found.
                </p>
              )}
            </div>
          )}
        </div>
      ) : null}
    </SideDrawer>
  );
}

export interface PaymentDetailDrawerProps {
  paymentId: string | null;
  payments: PaymentDto[];
  bankById: Map<string, BankAccountDto>;
  partyById: Map<string, TreasuryPartyLookupDto>;
  canWrite: boolean;
  canApprove: boolean;
  numberLocale: 'id-ID' | 'en-US';
  onClose: () => void;
  onEditDraft: (payment: PaymentDto) => void;
}

export function PaymentDetailDrawer({
  paymentId,
  payments,
  bankById,
  partyById,
  canWrite,
  canApprove,
  numberLocale,
  onClose,
  onEditDraft,
}: PaymentDetailDrawerProps) {
  const queryClient = useQueryClient();
  const [confirmDeletePayment, setConfirmDeletePayment] = useState(false);

  useEffect(() => {
    setConfirmDeletePayment(false);
  }, [paymentId]);

  const paymentDetailQuery = useQuery({
    queryKey: treasuryQueryKeys.paymentDetail(paymentId ?? ''),
    queryFn: () => fetchPaymentDetail(paymentId!),
    enabled: Boolean(paymentId),
  });

  const settleMutation = useMutation({
    mutationFn: (payment: PaymentDto) => settlePayment(payment.id, payment.rowVersion),
    onSuccess: async (updated) => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: treasuryQueryKeys.paymentsAll }),
        queryClient.invalidateQueries({ queryKey: treasuryQueryKeys.paymentDetail(updated.id) }),
      ]);
      toast.success(`Payment ${updated.paymentNo} settled`);
    },
    onError: (err) => {
      showApiError(err, 'Failed to settle payment');
    },
  });

  const deletePaymentMutation = useMutation({
    mutationFn: (payment: PaymentDto) => deletePayment(payment.id, payment.rowVersion),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: treasuryQueryKeys.paymentsAll });
      setConfirmDeletePayment(false);
      onClose();
      toast.success('Draft payment deleted');
    },
    onError: (err) => {
      showApiError(err, 'Failed to delete draft payment');
    },
  });

  const activePaymentDetail = useMemo(() => {
    const fallback = payments.find((p) => p.id === paymentId) ?? null;
    if (paymentDetailQuery.data && paymentDetailQuery.data.id) {
      return paymentDetailQuery.data;
    }
    return fallback;
  }, [paymentDetailQuery.data, payments, paymentId]);

  return (
    <SideDrawer
      open={Boolean(paymentId)}
      onOpenChange={(open) => {
        if (!open) {
          setConfirmDeletePayment(false);
          onClose();
        }
      }}
      size="lg"
      title={
        activePaymentDetail ? `Payment · ${activePaymentDetail.paymentNo}` : 'Payment Detail'
      }
      description={
        activePaymentDetail
          ? `${activePaymentDetail.paymentType} · Version v${activePaymentDetail.rowVersion}`
          : undefined
      }
      footer={
        activePaymentDetail && (canWrite || canApprove) ? (
          <div className="flex flex-wrap items-center justify-between gap-2">
            {activePaymentDetail.status.toUpperCase() === 'DRAFT' ? (
              <>
                {canWrite ? (
                  <div className="flex items-center gap-2">
                    {!confirmDeletePayment ? (
                      <Button
                        variant="danger"
                        size="sm"
                        leftIcon={<Trash2 className="h-3.5 w-3.5" />}
                        onClick={() => setConfirmDeletePayment(true)}
                      >
                        Delete
                      </Button>
                    ) : (
                      <>
                        <Button
                          variant="danger"
                          size="sm"
                          isLoading={deletePaymentMutation.isPending}
                          onClick={() => deletePaymentMutation.mutate(activePaymentDetail)}
                        >
                          Confirm Delete
                        </Button>
                        <Button
                          variant="secondary"
                          size="sm"
                          onClick={() => setConfirmDeletePayment(false)}
                        >
                          Cancel
                        </Button>
                      </>
                    )}
                    <Button
                      variant="outline"
                      size="sm"
                      leftIcon={<Pencil className="h-3.5 w-3.5" />}
                      onClick={() => {
                        onClose();
                        onEditDraft(activePaymentDetail);
                      }}
                    >
                      Edit Draft
                    </Button>
                  </div>
                ) : (
                  <span className="text-xs text-slate-500">Approval review only</span>
                )}
                {canApprove && (
                  <Button
                    variant="success"
                    size="sm"
                    leftIcon={<CheckCircle2 className="h-4 w-4" />}
                    isLoading={settleMutation.isPending}
                    onClick={() => settleMutation.mutate(activePaymentDetail)}
                  >
                    Settle Payment
                  </Button>
                )}
              </>
            ) : (
              <p className="text-xs text-slate-500">
                Settled payments are locked for bank reconciliation integrity.
              </p>
            )}
          </div>
        ) : undefined
      }
    >
      {activePaymentDetail ? (
        <div className="space-y-5">
          <div className="grid grid-cols-2 gap-4 rounded-xl border border-slate-200 bg-slate-50 p-4 text-sm">
            <div>
              <p className="text-xs font-medium text-slate-500">Status</p>
              <div className="mt-1">
                <StatusBadge
                  status={activePaymentDetail.status}
                  label={activePaymentDetail.status}
                  tone={paymentStatusTone(activePaymentDetail.status)}
                />
              </div>
            </div>
            <div>
              <p className="text-xs font-medium text-slate-500">Amount</p>
              <p className="mt-1 font-mono font-semibold text-slate-900 tabular-nums">
                {formatCurrency(
                  activePaymentDetail.amount,
                  bankById.get(activePaymentDetail.bankAccountId)?.currencyCode || 'IDR',
                  numberLocale,
                )}
              </p>
            </div>
            <div>
              <p className="text-xs font-medium text-slate-500">Bank Account</p>
              <p className="mt-1 text-slate-800">
                {bankById.get(activePaymentDetail.bankAccountId)?.code ??
                  activePaymentDetail.bankAccountId}
              </p>
            </div>
            <div>
              <p className="text-xs font-medium text-slate-500">Payment Date</p>
              <p className="mt-1 text-slate-800">
                {formatDate(activePaymentDetail.paymentDate, numberLocale)}
              </p>
            </div>
            <div>
              <p className="text-xs font-medium text-slate-500">Counterparty</p>
              <p className="mt-1 text-slate-800">
                {activePaymentDetail.partyId
                  ? partyById.get(activePaymentDetail.partyId)?.name ??
                    activePaymentDetail.partyId
                  : '—'}
              </p>
            </div>
            <div>
              <p className="text-xs font-medium text-slate-500">External Ref</p>
              <p className="mt-1 font-mono text-xs text-slate-700">
                {activePaymentDetail.externalRef || '—'}
              </p>
            </div>
          </div>

          <div>
            <h3 className="mb-2 text-sm font-semibold text-slate-900">Document Allocations</h3>
            {paymentDetailQuery.isLoading ? (
              <div className="rounded-lg border border-slate-200 p-4 text-xs text-slate-500">
                Loading allocations…
              </div>
            ) : activePaymentDetail.allocations && activePaymentDetail.allocations.length > 0 ? (
              <div className="overflow-hidden rounded-xl border border-slate-200">
                <table className="w-full text-left text-xs">
                  <thead className="bg-slate-50 text-slate-600">
                    <tr>
                      <th className="px-3 py-2 font-semibold">Document Reference</th>
                      <th className="px-3 py-2 text-right font-semibold">Allocated Amount</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-slate-100">
                    {activePaymentDetail.allocations.map((alloc, idx) => (
                      <tr key={alloc.id ?? idx}>
                        <td className="px-3 py-2 font-mono font-semibold text-slate-800">
                          {alloc.targetDocumentRef}
                        </td>
                        <td className="px-3 py-2 text-right font-mono text-slate-900 tabular-nums">
                          {formatCurrency(
                            alloc.allocatedAmount,
                            bankById.get(activePaymentDetail.bankAccountId)?.currencyCode || 'IDR',
                            numberLocale,
                          )}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            ) : (
              <div className="rounded-lg border border-slate-200 p-4 text-xs text-slate-500">
                No invoice/bill allocations linked to this payment.
              </div>
            )}
          </div>
        </div>
      ) : null}
    </SideDrawer>
  );
}
