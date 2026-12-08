import { useQuery } from '@tanstack/react-query';
import { Button } from '../../components/ui/Button';
import { DocumentFlowGraph } from '../../components/ui/DocumentFlowGraph';
import { ErrorState } from '../../components/ui/ErrorState';
import { SideDrawer } from '../../components/ui/SideDrawer';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { formatCurrency, formatDate, formatNumber, multiplyDecimals } from '@/lib/decimal';
import { shortId } from '@/lib/feature-utils';
import { getGoodsReceipt, getPurchaseOrder, getPurchaseRequisition } from './api';
import { PO_STATUS_TONE, PR_STATUS_TONE } from './helpers';
import type { PurchaseOrderRecord, PurchaseRequisitionRecord } from './types';

export interface PurchaseOrderDetailDrawerProps {
  activeOrgId: string;
  selectedPoId: string | null;
  onClose: () => void;
  canWrite: boolean;
  canApprove: boolean;
  locale: 'id' | 'en';
  formatVendor: (id: string) => string;
  formatItem: (id: string) => string;
  isApprovingPo: boolean;
  onDeletePo: (po: PurchaseOrderRecord) => void;
  onEditPo: (po: PurchaseOrderRecord) => void;
  onApprovePo: (po: PurchaseOrderRecord) => void;
  onReceivePo: (po: PurchaseOrderRecord) => void;
}

export function PurchaseOrderDetailDrawer({
  activeOrgId,
  selectedPoId,
  onClose,
  canWrite,
  canApprove,
  locale,
  formatVendor,
  formatItem,
  isApprovingPo,
  onDeletePo,
  onEditPo,
  onApprovePo,
  onReceivePo,
}: PurchaseOrderDetailDrawerProps) {
  const poDetailQuery = useQuery({
    queryKey: ['purchase-orders', 'detail', activeOrgId, selectedPoId],
    queryFn: () => getPurchaseOrder(selectedPoId as string),
    enabled: Boolean(selectedPoId),
  });

  return (
    <SideDrawer
      open={Boolean(selectedPoId)}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title={poDetailQuery.data ? `PO ${poDetailQuery.data.poNo}` : 'Purchase Order Details'}
      description="Supplier commitment header and line items."
      size="lg"
      footer={
        poDetailQuery.data && (canWrite || canApprove) ? (
          <>
            {poDetailQuery.data.status === 'Draft' ? (
              <>
                {canWrite ? (
                  <>
                    <Button variant="danger" size="sm" onClick={() => onDeletePo(poDetailQuery.data)}>
                      Delete
                    </Button>
                    <Button variant="outline" size="sm" onClick={() => onEditPo(poDetailQuery.data)}>
                      Edit Draft
                    </Button>
                  </>
                ) : null}
                {canApprove ? (
                  <Button
                variant="primary"
                size="sm"
                    isLoading={isApprovingPo}
                    onClick={() => onApprovePo(poDetailQuery.data)}
                  >
                    Approve PO
                  </Button>
                ) : null}
              </>
            ) : null}
            {canWrite && poDetailQuery.data.status === 'Approved' ? (
              <Button variant="primary" size="sm" onClick={() => onReceivePo(poDetailQuery.data)}>
                Receive Goods
              </Button>
            ) : null}
          </>
        ) : undefined
      }
    >
      {poDetailQuery.isLoading ? (
        <p className="text-sm text-ink-muted">Loading purchase order details…</p>
      ) : poDetailQuery.error ? (
        <ErrorState error={poDetailQuery.error} onRetry={() => void poDetailQuery.refetch()} />
      ) : poDetailQuery.data ? (
        <div className="space-y-5">
          <div className="grid grid-cols-2 gap-3 rounded-xl border border-border bg-surface-alt p-4 text-sm">
            <div>
              <span className="text-xs text-ink-muted">Status</span>
              <div className="mt-1">
                <StatusBadge
                  status={poDetailQuery.data.status.toUpperCase()}
                  label={poDetailQuery.data.status}
                  tone={PO_STATUS_TONE[poDetailQuery.data.status] ?? 'neutral'}
                />
              </div>
            </div>
            <div>
              <span className="text-xs text-ink-muted">Total Amount</span>
              <p className="mt-1 font-money text-base font-bold">
                {formatCurrency(
                  poDetailQuery.data.totalAmount,
                  poDetailQuery.data.currencyCode,
                  locale,
                  2
                )}
              </p>
            </div>
            <div>
              <span className="text-xs text-ink-muted">Vendor</span>
              <p className="mt-1 text-xs font-medium">{formatVendor(poDetailQuery.data.vendorId)}</p>
            </div>
            <div>
              <span className="text-xs text-ink-muted">Order Date</span>
              <p className="mt-1 font-mono text-xs">
                {formatDate(poDetailQuery.data.orderDate, locale)}
              </p>
            </div>
          </div>

          <DocumentFlowGraph
            flow="P2P"
            docType="PO"
            docId={poDetailQuery.data.id}
            docRef={poDetailQuery.data.poNo}
            locale={locale}
            onNavigate={() => onClose()}
          />

          <div>
            <h3 className="mb-2 text-xs font-medium text-ink-muted">
              Purchase Order Lines
            </h3>
            <div className="divide-y divide-border rounded-lg border border-border">
              {poDetailQuery.data.lines.map((line) => (
                <div key={line.id} className="flex items-center justify-between px-3 py-2.5 text-xs">
                  <div>
                    <p className="font-medium text-ink">
                      #{line.lineNo} · {formatItem(line.itemId)}
                    </p>
                    <p className="text-ink-muted">
                      Ordered: <span className="font-money">{formatNumber(line.orderQty, 2, locale)}</span>{' '}
                      · Received:{' '}
                      <span className="font-money">{formatNumber(line.receivedQty, 2, locale)}</span>
                    </p>
                  </div>
                  <div className="text-right">
                    <p className="font-money font-semibold">
                      {formatCurrency(
                        multiplyDecimals(line.orderQty, line.unitPrice, 2),
                        poDetailQuery.data.currencyCode,
                        locale,
                        2
                      )}
                    </p>
                    <p className="font-money text-ink-muted">
                      @ {formatCurrency(line.unitPrice, poDetailQuery.data.currencyCode, locale, 2)}
                    </p>
                  </div>
                </div>
              ))}
            </div>
          </div>
        </div>
      ) : null}
    </SideDrawer>
  );
}

export interface RequisitionDetailDrawerProps {
  activeOrgId: string;
  selectedPrId: string | null;
  onClose: () => void;
  canWrite: boolean;
  canApprove: boolean;
  locale: 'id' | 'en';
  formatItem: (id: string) => string;
  isSubmittingPr: boolean;
  isApprovingPr: boolean;
  onSubmitPr: (pr: PurchaseRequisitionRecord) => void;
  onApprovePr: (pr: PurchaseRequisitionRecord) => void;
}

export function RequisitionDetailDrawer({
  activeOrgId,
  selectedPrId,
  onClose,
  canWrite,
  canApprove,
  locale,
  formatItem,
  isSubmittingPr,
  isApprovingPr,
  onSubmitPr,
  onApprovePr,
}: RequisitionDetailDrawerProps) {
  const prDetailQuery = useQuery({
    queryKey: ['purchase-requisitions', 'detail', activeOrgId, selectedPrId],
    queryFn: () => getPurchaseRequisition(selectedPrId as string),
    enabled: Boolean(selectedPrId),
  });

  return (
    <SideDrawer
      open={Boolean(selectedPrId)}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title={prDetailQuery.data ? `Requisition ${prDetailQuery.data.prNo}` : 'Requisition Details'}
      description="Requested items and approval status."
      footer={
        prDetailQuery.data && (canWrite || canApprove) ? (
          <>
            {canWrite && prDetailQuery.data.status === 'Draft' ? (
              <Button
                    variant="primary"
                    size="sm"
                isLoading={isSubmittingPr}
                onClick={() => onSubmitPr(prDetailQuery.data)}
              >
                Submit Requisition
              </Button>
            ) : null}
            {canApprove && prDetailQuery.data.status === 'Submitted' ? (
              <Button
                    variant="primary"
                    size="sm"
                isLoading={isApprovingPr}
                onClick={() => onApprovePr(prDetailQuery.data)}
              >
                Approve Requisition
              </Button>
            ) : null}
          </>
        ) : undefined
      }
    >
      {prDetailQuery.isLoading ? (
        <p className="text-sm text-ink-muted">Loading requisition…</p>
      ) : prDetailQuery.error ? (
        <ErrorState error={prDetailQuery.error} onRetry={() => void prDetailQuery.refetch()} />
      ) : prDetailQuery.data ? (
        <div className="space-y-4">
          <div className="grid grid-cols-2 gap-3 rounded-xl border border-border bg-surface-alt p-4 text-sm">
            <div>
              <span className="text-xs text-ink-muted">Status</span>
              <div className="mt-1">
                <StatusBadge
                  status={prDetailQuery.data.status.toUpperCase()}
                  label={prDetailQuery.data.status}
                  tone={PR_STATUS_TONE[prDetailQuery.data.status] ?? 'neutral'}
                />
              </div>
            </div>
            <div>
              <span className="text-xs text-ink-muted">Needed Date</span>
              <p className="mt-1 font-mono text-xs">
                {prDetailQuery.data.neededDate
                  ? formatDate(prDetailQuery.data.neededDate, locale)
                  : '—'}
              </p>
            </div>
          </div>
          <DocumentFlowGraph
            flow="P2P"
            docType="PR"
            docId={prDetailQuery.data.id}
            docRef={prDetailQuery.data.prNo}
            locale={locale}
            onNavigate={() => onClose()}
          />
          <div className="divide-y divide-border rounded-lg border border-border">
            {prDetailQuery.data.lines.map((l) => (
              <div key={l.id} className="flex justify-between px-3 py-2 text-xs">
                <span>
                  #{l.lineNo} · {formatItem(l.itemId)}
                </span>
                <span className="font-money font-semibold">
                  {formatNumber(l.requestQty, 2, locale)}
                </span>
              </div>
            ))}
          </div>
        </div>
      ) : null}
    </SideDrawer>
  );
}

export interface GoodsReceiptDetailDrawerProps {
  activeOrgId: string;
  selectedGrId: string | null;
  onClose: () => void;
  locale: 'id' | 'en';
  formatWarehouse: (id: string) => string;
}

export function GoodsReceiptDetailDrawer({
  activeOrgId,
  selectedGrId,
  onClose,
  locale,
  formatWarehouse,
}: GoodsReceiptDetailDrawerProps) {
  const grDetailQuery = useQuery({
    queryKey: ['goods-receipts', 'detail', activeOrgId, selectedGrId],
    queryFn: () => getGoodsReceipt(selectedGrId as string),
    enabled: Boolean(selectedGrId),
  });

  return (
    <SideDrawer
      open={Boolean(selectedGrId)}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title={grDetailQuery.data ? `Goods Receipt ${grDetailQuery.data.grNo}` : 'Goods Receipt'}
      description="Warehouse receiving confirmation lines."
    >
      {grDetailQuery.isLoading ? (
        <p className="text-sm text-ink-muted">Loading goods receipt…</p>
      ) : grDetailQuery.error ? (
        <ErrorState error={grDetailQuery.error} onRetry={() => void grDetailQuery.refetch()} />
      ) : grDetailQuery.data ? (
        <div className="space-y-4">
          <div className="grid grid-cols-2 gap-3 rounded-xl border border-border bg-surface-alt p-4 text-sm">
            <div>
              <span className="text-xs text-ink-muted">Status</span>
              <div className="mt-1">
                <StatusBadge status="RECEIVED" label={grDetailQuery.data.status} tone="success" />
              </div>
            </div>
            <div>
              <span className="text-xs text-ink-muted">Receipt Date</span>
              <p className="mt-1 font-mono text-xs">
                {formatDate(grDetailQuery.data.receiptDate, locale)}
              </p>
            </div>
            <div className="col-span-2">
              <span className="text-xs text-ink-muted">Warehouse</span>
              <p className="mt-1 text-xs font-medium">
                {formatWarehouse(grDetailQuery.data.warehouseId)}
              </p>
            </div>
          </div>
          <div className="divide-y divide-border rounded-lg border border-border">
            {grDetailQuery.data.lines.map((l) => (
              <div key={l.id} className="flex justify-between px-3 py-2 text-xs">
                <span>
                  Line #{l.lineNo} · PO Line {shortId(l.poLineId)}
                </span>
                <span className="font-money font-semibold">
                  {formatNumber(l.receivedQty, 4, locale)}
                </span>
              </div>
            ))}
          </div>
        </div>
      ) : null}
    </SideDrawer>
  );
}
