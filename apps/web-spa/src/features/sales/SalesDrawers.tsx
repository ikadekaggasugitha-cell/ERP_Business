import { useQuery } from '@tanstack/react-query';
import { Button } from '../../components/ui/Button';
import { DocumentFlowGraph } from '../../components/ui/DocumentFlowGraph';
import { ErrorState } from '../../components/ui/ErrorState';
import { SideDrawer } from '../../components/ui/SideDrawer';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { formatCurrency, formatDate, formatNumber, multiplyDecimals } from '../../lib/decimal';
import { getDelivery, getSalesOrder } from './api';
import { SO_STATUS_TONE } from './helpers';
import type { SalesOrderRecord } from './types';

export interface SalesOrderDetailDrawerProps {
  activeOrgId: string;
  selectedSoId: string | null;
  onClose: () => void;
  canWrite: boolean;
  locale: 'id' | 'en';
  formatCustomer: (id: string) => string;
  formatItem: (id: string) => string;
  onDeleteSo: (so: SalesOrderRecord) => void;
  onEditSo: (so: SalesOrderRecord) => void;
  onConfirmSo: (so: SalesOrderRecord) => void;
  onDeliverSo: (so: SalesOrderRecord) => void;
}

export function SalesOrderDetailDrawer({
  activeOrgId,
  selectedSoId,
  onClose,
  canWrite,
  locale,
  formatCustomer,
  formatItem,
  onDeleteSo,
  onEditSo,
  onConfirmSo,
  onDeliverSo,
}: SalesOrderDetailDrawerProps) {
  const soDetailQuery = useQuery({
    queryKey: ['sales-orders', 'detail', activeOrgId, selectedSoId],
    queryFn: () => getSalesOrder(selectedSoId as string),
    enabled: Boolean(selectedSoId),
  });

  return (
    <SideDrawer
      open={Boolean(selectedSoId)}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title={soDetailQuery.data ? `Sales Order ${soDetailQuery.data.soNo}` : 'Sales Order Details'}
      description="Customer order summary and fulfillment lines."
      size="lg"
      footer={
        soDetailQuery.data && canWrite ? (
          <>
            {soDetailQuery.data.status === 'Draft' ? (
              <>
                <Button variant="danger" size="sm" onClick={() => onDeleteSo(soDetailQuery.data)}>
                  Delete
                </Button>
                <Button variant="outline" size="sm" onClick={() => onEditSo(soDetailQuery.data)}>
                  Edit Draft
                </Button>
                <Button variant="primary" size="sm" onClick={() => onConfirmSo(soDetailQuery.data)}>
                  Confirm Order
                </Button>
              </>
            ) : null}
            {soDetailQuery.data.status === 'Confirmed' ? (
              <Button variant="primary" size="sm" onClick={() => onDeliverSo(soDetailQuery.data)}>
                Create Delivery
              </Button>
            ) : null}
          </>
        ) : undefined
      }
    >
      {soDetailQuery.isLoading ? (
        <p className="text-sm text-ink-muted">Loading sales order details…</p>
      ) : soDetailQuery.error ? (
        <ErrorState error={soDetailQuery.error} onRetry={() => void soDetailQuery.refetch()} />
      ) : soDetailQuery.data ? (
        <div className="space-y-5">
          <div className="grid grid-cols-2 gap-3 rounded-xl border border-border bg-surface-alt p-4 text-sm">
            <div>
              <span className="text-xs text-ink-muted">Status</span>
              <div className="mt-1">
                <StatusBadge
                  status={soDetailQuery.data.status.toUpperCase()}
                  label={soDetailQuery.data.status}
                  tone={SO_STATUS_TONE[soDetailQuery.data.status] ?? 'neutral'}
                />
              </div>
            </div>
            <div>
              <span className="text-xs text-ink-muted">Total Amount</span>
              <p className="mt-1 font-money text-base font-bold">
                {formatCurrency(
                  soDetailQuery.data.totalAmount,
                  soDetailQuery.data.currencyCode,
                  locale,
                  2
                )}
              </p>
            </div>
            <div>
              <span className="text-xs text-ink-muted">Customer</span>
              <p className="mt-1 text-xs font-medium">
                {formatCustomer(soDetailQuery.data.customerId)}
              </p>
            </div>
            <div>
              <span className="text-xs text-ink-muted">Order Date</span>
              <p className="mt-1 font-mono text-xs">
                {formatDate(soDetailQuery.data.orderDate, locale)}
              </p>
            </div>
          </div>

          <DocumentFlowGraph
            flow="O2C"
            docType="SO"
            docId={soDetailQuery.data.id}
            docRef={soDetailQuery.data.soNo}
            locale={locale}
            onNavigate={() => onClose()}
          />

          <div>
            <h3 className="mb-2 text-xs font-medium text-ink-muted">
              Sales Order Lines
            </h3>
            <div className="divide-y divide-border rounded-lg border border-border">
              {soDetailQuery.data.lines.map((line) => (
                <div key={line.id} className="flex items-center justify-between px-3 py-2.5 text-xs">
                  <div>
                    <p className="font-medium text-ink">
                      #{line.lineNo} · {formatItem(line.itemId)}
                    </p>
                    <p className="text-ink-muted">
                      Ordered: <span className="font-money">{formatNumber(line.orderQty, 2, locale)}</span>{' '}
                      · Delivered:{' '}
                      <span className="font-money">{formatNumber(line.deliveredQty, 2, locale)}</span>
                    </p>
                  </div>
                  <div className="text-right">
                    <p className="font-money font-semibold">
                      {formatCurrency(
                        multiplyDecimals(line.orderQty, line.unitPrice, 2),
                        soDetailQuery.data.currencyCode,
                        locale,
                        2
                      )}
                    </p>
                    <p className="font-money text-ink-muted">
                      @ {formatCurrency(line.unitPrice, soDetailQuery.data.currencyCode, locale, 2)}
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

export interface DeliveryDetailDrawerProps {
  activeOrgId: string;
  selectedDeliveryId: string | null;
  onClose: () => void;
  locale: 'id' | 'en';
  formatWarehouse: (id: string) => string;
  formatItem: (id: string) => string;
}

export function DeliveryDetailDrawer({
  activeOrgId,
  selectedDeliveryId,
  onClose,
  locale,
  formatWarehouse,
  formatItem,
}: DeliveryDetailDrawerProps) {
  const deliveryDetailQuery = useQuery({
    queryKey: ['sales-deliveries', 'detail', activeOrgId, selectedDeliveryId],
    queryFn: () => getDelivery(selectedDeliveryId as string),
    enabled: Boolean(selectedDeliveryId),
  });

  return (
    <SideDrawer
      open={Boolean(selectedDeliveryId)}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title={
        deliveryDetailQuery.data
          ? `Delivery ${deliveryDetailQuery.data.deliveryNo}`
          : 'Delivery Details'
      }
      description="Outbound shipment lines."
    >
      {deliveryDetailQuery.isLoading ? (
        <p className="text-sm text-ink-muted">Loading delivery lines…</p>
      ) : deliveryDetailQuery.error ? (
        <ErrorState
          error={deliveryDetailQuery.error}
          onRetry={() => void deliveryDetailQuery.refetch()}
        />
      ) : deliveryDetailQuery.data ? (
        <div className="space-y-4">
          <div className="grid grid-cols-2 gap-3 rounded-xl border border-border bg-surface-alt p-4 text-sm">
            <div>
              <span className="text-xs text-ink-muted">Status</span>
              <div className="mt-1">
                <StatusBadge
                  status="DELIVERED"
                  label={deliveryDetailQuery.data.status}
                  tone="success"
                />
              </div>
            </div>
            <div>
              <span className="text-xs text-ink-muted">Delivery Date</span>
              <p className="mt-1 font-mono text-xs">
                {formatDate(deliveryDetailQuery.data.deliveryDate, locale)}
              </p>
            </div>
            <div className="col-span-2">
              <span className="text-xs text-ink-muted">Warehouse</span>
              <p className="mt-1 text-xs font-medium">
                {formatWarehouse(deliveryDetailQuery.data.warehouseId)}
              </p>
            </div>
          </div>

          <DocumentFlowGraph
            flow="O2C"
            docType="DLV"
            docId={deliveryDetailQuery.data.id}
            docRef={deliveryDetailQuery.data.deliveryNo}
            locale={locale}
            onNavigate={() => onClose()}
          />

          <div className="divide-y divide-border rounded-lg border border-border">
            {deliveryDetailQuery.data.lines.map((line) => (
              <div key={line.id} className="flex items-center justify-between px-3 py-2 text-xs">
                <span>
                  #{line.lineNo} · {formatItem(line.itemId)}
                </span>
                <span className="font-money font-semibold">
                  {formatNumber(line.deliveredQty, 4, locale)}
                </span>
              </div>
            ))}
          </div>
        </div>
      ) : null}
    </SideDrawer>
  );
}
