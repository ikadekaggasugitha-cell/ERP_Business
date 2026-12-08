import { useEffect, useMemo, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { CheckCircle2, Pencil, Trash2 } from 'lucide-react';
import { toast } from 'sonner';
import { Button } from '@/components/ui/Button';
import { DocumentFlowGraph } from '@/components/ui/DocumentFlowGraph';
import { SideDrawer } from '@/components/ui/SideDrawer';
import { StatusBadge } from '@/components/ui/StatusBadge';
import { formatCurrency, formatDate, type SupportedLocale } from '@/lib/decimal';
import { showApiError } from '@/lib/feature-utils';
import {
  apQueryKeys,
  deleteVendorInvoice,
  fetchVendorInvoiceDetail,
  recordVendorInvoice,
} from './api';
import { apStatusTone } from './helpers';
import type { CoaAccountLookupDto, PartyLookupDto, VendorInvoiceDto } from './types';

interface ApInvoiceDetailDrawerProps {
  selectedId: string | null;
  fallbackInvoice: VendorInvoiceDto | null;
  partyById: Map<string, PartyLookupDto>;
  accountById: Map<string, CoaAccountLookupDto>;
  canWrite: boolean;
  canApprove: boolean;
  numberLocale: SupportedLocale;
  onClose: () => void;
  onEdit: (invoice: VendorInvoiceDto) => void;
}

export function ApInvoiceDetailDrawer({
  selectedId,
  fallbackInvoice,
  partyById,
  accountById,
  canWrite,
  canApprove,
  numberLocale,
  onClose,
  onEdit,
}: ApInvoiceDetailDrawerProps) {
  const queryClient = useQueryClient();
  const [confirmDelete, setConfirmDelete] = useState(false);

  useEffect(() => {
    setConfirmDelete(false);
  }, [selectedId]);

  const detailQuery = useQuery({
    queryKey: apQueryKeys.detail(selectedId ?? ''),
    queryFn: () => fetchVendorInvoiceDetail(selectedId!),
    enabled: Boolean(selectedId),
  });

  const activeDetail = useMemo(() => {
    if (detailQuery.data && detailQuery.data.id) {
      return detailQuery.data;
    }
    return fallbackInvoice;
  }, [detailQuery.data, fallbackInvoice]);

  const recordMutation = useMutation({
    mutationFn: (inv: VendorInvoiceDto) => recordVendorInvoice(inv.id, inv.rowVersion),
    onSuccess: async (updated) => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: apQueryKeys.all }),
        queryClient.invalidateQueries({ queryKey: apQueryKeys.detail(updated.id) }),
      ]);
      toast.success(`Vendor invoice ${updated.invoiceNo} recorded to General Ledger`);
    },
    onError: (err) => showApiError(err, 'Failed to record vendor invoice'),
  });

  const deleteMutation = useMutation({
    mutationFn: (inv: VendorInvoiceDto) => deleteVendorInvoice(inv.id, inv.rowVersion),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: apQueryKeys.all });
      setConfirmDelete(false);
      onClose();
      toast.success('Draft vendor invoice deleted');
    },
    onError: (err) => showApiError(err, 'Failed to delete draft invoice'),
  });

  return (
    <SideDrawer
      open={Boolean(selectedId)}
      onOpenChange={(open) => {
        if (!open) {
          setConfirmDelete(false);
          onClose();
        }
      }}
      size="lg"
      title={activeDetail ? `Vendor Invoice ${activeDetail.invoiceNo}` : 'Vendor Invoice'}
      description={
        activeDetail
          ? `Version v${activeDetail.rowVersion} · ${activeDetail.currencyCode}`
          : undefined
      }
      footer={
        activeDetail && (canWrite || canApprove) ? (
          <div className="flex flex-wrap items-center justify-between gap-2">
            {(activeDetail.status ?? '').toUpperCase() === 'DRAFT' ? (
              <>
                {canWrite ? (
                  <div className="flex items-center gap-2">
                    {!confirmDelete ? (
                      <Button
                        variant="danger"
                        size="sm"
                        leftIcon={<Trash2 className="h-3.5 w-3.5" />}
                        onClick={() => setConfirmDelete(true)}
                      >
                        Delete
                      </Button>
                    ) : (
                      <>
                        <Button
                          variant="danger"
                          size="sm"
                          isLoading={deleteMutation.isPending}
                          onClick={() => deleteMutation.mutate(activeDetail)}
                        >
                          Confirm Delete
                        </Button>
                        <Button
                          variant="secondary"
                          size="sm"
                          onClick={() => setConfirmDelete(false)}
                        >
                          Cancel
                        </Button>
                      </>
                    )}
                    <Button
                      variant="outline"
                      size="sm"
                      leftIcon={<Pencil className="h-3.5 w-3.5" />}
                      onClick={() => onEdit(activeDetail)}
                    >
                      Edit Draft
                    </Button>
                  </div>
                ) : (
                  <span className="text-xs text-ink-muted">Approval review only</span>
                )}
                {canApprove && (
                  <Button
                    variant="success"
                    size="sm"
                    leftIcon={<CheckCircle2 className="h-4 w-4" />}
                    isLoading={recordMutation.isPending}
                    onClick={() => recordMutation.mutate(activeDetail)}
                  >
                    Record / Post
                  </Button>
                )}
              </>
            ) : (
              <p className="text-xs text-ink-muted">
                Recorded invoices are locked for audit integrity.
              </p>
            )}
          </div>
        ) : undefined
      }
    >
      {activeDetail ? (
        <div className="space-y-6">
          <div className="grid grid-cols-2 gap-4 rounded-xl border border-border bg-surface-alt p-4 text-sm">
            <div>
              <p className="text-xs font-medium text-ink-muted">Status</p>
              <div className="mt-1">
                <StatusBadge
                  status={activeDetail.status}
                  label={activeDetail.status}
                  tone={apStatusTone(activeDetail.status)}
                />
              </div>
            </div>
            <div>
              <p className="text-xs font-medium text-ink-muted">Vendor</p>
              <p className="mt-1 font-medium text-ink">
                {partyById.get(activeDetail.vendorId)?.name ?? activeDetail.vendorId}
              </p>
              <p className="font-mono text-xs text-ink-muted">{activeDetail.vendorId}</p>
            </div>
            <div>
              <p className="text-xs font-medium text-ink-muted">Invoice Date</p>
              <p className="mt-1 text-ink-2">
                {formatDate(activeDetail.invoiceDate, numberLocale)}
              </p>
            </div>
            <div>
              <p className="text-xs font-medium text-ink-muted">Due Date</p>
              <p className="mt-1 text-ink-2">
                {formatDate(activeDetail.dueDate, numberLocale)}
              </p>
            </div>
            <div>
              <p className="text-xs font-medium text-ink-muted">Total Amount</p>
              <p className="mt-1 font-mono font-semibold text-ink tabular-nums">
                {formatCurrency(
                  activeDetail.totalAmount,
                  activeDetail.currencyCode,
                  numberLocale,
                )}
              </p>
            </div>
            <div>
              <p className="text-xs font-medium text-ink-muted">Outstanding</p>
              <p className="mt-1 font-mono font-semibold text-warn tabular-nums">
                {formatCurrency(
                  activeDetail.outstandingAmount,
                  activeDetail.currencyCode,
                  numberLocale,
                )}
              </p>
            </div>
          </div>

          <DocumentFlowGraph
            flow="P2P"
            docType="AP"
            docId={activeDetail.id}
            docRef={activeDetail.invoiceNo}
            locale={numberLocale}
            onNavigate={() => onClose()}
          />

          <div>
            <h3 className="mb-2 text-sm font-semibold text-ink">Distribution Lines</h3>
            {detailQuery.isLoading ? (
              <div className="rounded-lg border border-border p-4 text-xs text-ink-muted">
                Loading invoice lines…
              </div>
            ) : activeDetail.lines && activeDetail.lines.length > 0 ? (
              <div className="overflow-hidden rounded-xl border border-border">
                <table className="w-full text-left text-xs">
                  <thead className="bg-surface-alt text-ink-muted">
                    <tr>
                      <th className="px-3 py-2 font-semibold">#</th>
                      <th className="px-3 py-2 font-semibold">GL Account</th>
                      <th className="px-3 py-2 font-semibold">Description</th>
                      <th className="px-3 py-2 text-right font-semibold">Amount</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-border-subtle">
                    {activeDetail.lines.map((line, index) => {
                      const acc = accountById.get(line.accountId);
                      return (
                        <tr key={line.id ?? index}>
                          <td className="px-3 py-2 font-mono text-ink-muted">{line.lineNo}</td>
                          <td className="px-3 py-2">
                            {acc ? (
                              <span>
                                <span className="font-mono font-semibold text-ink">
                                  {acc.code}
                                </span>{' '}
                                {acc.name}
                              </span>
                            ) : (
                              <span className="font-mono text-ink-muted">{line.accountId}</span>
                            )}
                          </td>
                          <td className="px-3 py-2 text-ink-2">{line.description}</td>
                          <td className="px-3 py-2 text-right font-mono font-medium text-ink tabular-nums">
                            {formatCurrency(
                              line.amount,
                              activeDetail.currencyCode,
                              numberLocale,
                            )}
                          </td>
                        </tr>
                      );
                    })}
                  </tbody>
                </table>
              </div>
            ) : (
              <div className="rounded-lg border border-border p-4 text-xs text-ink-muted">
                No distribution lines attached.
              </div>
            )}
          </div>
        </div>
      ) : null}
    </SideDrawer>
  );
}
