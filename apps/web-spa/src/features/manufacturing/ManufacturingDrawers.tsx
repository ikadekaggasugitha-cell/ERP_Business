import { useQuery } from '@tanstack/react-query';
import { Button } from '../../components/ui/Button';
import { ErrorState } from '../../components/ui/ErrorState';
import { SideDrawer } from '../../components/ui/SideDrawer';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { formatNumber, multiplyDecimals } from '../../lib/decimal';
import { getBom } from './api';
import { WO_STATUS_TONE } from './helpers';
import type { WorkOrderRecord } from './types';

export interface WorkOrderDetailDrawerProps {
  activeOrgId: string;
  selectedWo: WorkOrderRecord | null;
  onClose: () => void;
  canWrite: boolean;
  locale: 'id' | 'en';
  formatItem: (id: string) => string;
  isReleasingWo: boolean;
  onDeleteWo: (wo: WorkOrderRecord) => void;
  onEditWo: (wo: WorkOrderRecord) => void;
  onReleaseWo: (wo: WorkOrderRecord) => void;
  onCompleteWo: (wo: WorkOrderRecord) => void;
}

export function WorkOrderDetailDrawer({
  activeOrgId,
  selectedWo,
  onClose,
  canWrite,
  locale,
  formatItem,
  isReleasingWo,
  onDeleteWo,
  onEditWo,
  onReleaseWo,
  onCompleteWo,
}: WorkOrderDetailDrawerProps) {
  const bomId = selectedWo?.bomId ?? null;
  const bomDetailQuery = useQuery({
    queryKey: ['boms', 'detail', activeOrgId, bomId],
    queryFn: () => getBom(bomId as string),
    enabled: Boolean(bomId),
  });

  return (
    <SideDrawer
      open={Boolean(selectedWo)}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title={selectedWo ? `Work Order ${selectedWo.woNo}` : 'Work Order'}
      description="Production schedule and BOM component requirements."
      size="lg"
      footer={
        selectedWo && canWrite ? (
          <>
            {selectedWo.status === 'Planned' ? (
              <>
                <Button variant="danger" size="sm" onClick={() => onDeleteWo(selectedWo)}>
                  Delete
                </Button>
                <Button variant="outline" size="sm" onClick={() => onEditWo(selectedWo)}>
                  Edit
                </Button>
                <Button
                  variant="primary"
                  size="sm"
                  isLoading={isReleasingWo}
                  onClick={() => onReleaseWo(selectedWo)}
                >
                  Release to Floor
                </Button>
              </>
            ) : null}
            {selectedWo.status === 'Released' ? (
              <Button variant="primary" size="sm" onClick={() => onCompleteWo(selectedWo)}>
                Complete Production
              </Button>
            ) : null}
          </>
        ) : undefined
      }
    >
      {selectedWo ? (
        <div className="space-y-5">
          <div className="grid grid-cols-2 gap-3 rounded-xl border border-slate-200 bg-slate-50 p-4 text-sm dark:border-slate-800 dark:bg-slate-900">
            <div>
              <span className="text-xs text-slate-500">Status</span>
              <div className="mt-1">
                <StatusBadge
                  status={selectedWo.status.toUpperCase()}
                  label={selectedWo.status}
                  tone={WO_STATUS_TONE[selectedWo.status] ?? 'neutral'}
                />
              </div>
            </div>
            <div>
              <span className="text-xs text-slate-500">Finished Product</span>
              <p className="mt-1 text-xs font-semibold">{formatItem(selectedWo.productItemId)}</p>
            </div>
            <div>
              <span className="text-xs text-slate-500">Planned Qty</span>
              <p className="mt-1 font-money font-semibold">
                {formatNumber(selectedWo.plannedQty, 2, locale)}
              </p>
            </div>
            <div>
              <span className="text-xs text-slate-500">Produced Qty</span>
              <p className="mt-1 font-money font-semibold text-emerald-700 dark:text-emerald-300">
                {formatNumber(selectedWo.producedQty, 2, locale)}
              </p>
            </div>
          </div>

          <div>
            <h3 className="mb-2 text-xs font-semibold uppercase tracking-wider text-slate-500">
              Required Material Breakdown (BOM)
            </h3>
            {bomDetailQuery.isLoading ? (
              <p className="text-xs text-slate-500">Loading BOM components...</p>
            ) : bomDetailQuery.data ? (
              <div className="divide-y divide-slate-200 rounded-lg border border-slate-200 dark:divide-slate-800 dark:border-slate-800">
                {bomDetailQuery.data.lines.map((line) => {
                  const totalReq = multiplyDecimals(selectedWo.plannedQty, line.quantity, 4);
                  return (
                    <div key={line.id} className="flex items-center justify-between px-3 py-2 text-xs">
                      <span>
                        #{line.lineNo} · {formatItem(line.componentItemId)}
                      </span>
                      <span className="font-money font-semibold">
                        {formatNumber(totalReq, 2, locale)} {line.uom}
                      </span>
                    </div>
                  );
                })}
              </div>
            ) : null}
          </div>
        </div>
      ) : null}
    </SideDrawer>
  );
}

export interface BomDetailDrawerProps {
  activeOrgId: string;
  selectedBomId: string | null;
  onClose: () => void;
  locale: 'id' | 'en';
  formatItem: (id: string) => string;
}

export function BomDetailDrawer({
  activeOrgId,
  selectedBomId,
  onClose,
  locale,
  formatItem,
}: BomDetailDrawerProps) {
  const bomDetailQuery = useQuery({
    queryKey: ['boms', 'detail', activeOrgId, selectedBomId],
    queryFn: () => getBom(selectedBomId as string),
    enabled: Boolean(selectedBomId),
  });

  return (
    <SideDrawer
      open={Boolean(selectedBomId)}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title={
        bomDetailQuery.data
          ? `BOM ${bomDetailQuery.data.code} (v${bomDetailQuery.data.version})`
          : 'Bill of Materials'
      }
      description="Component recipe per 1 finished unit."
      size="lg"
    >
      {bomDetailQuery.isLoading ? (
        <p className="text-sm text-slate-500">Loading BOM components...</p>
      ) : bomDetailQuery.error ? (
        <ErrorState error={bomDetailQuery.error} onRetry={() => void bomDetailQuery.refetch()} />
      ) : bomDetailQuery.data ? (
        <div className="space-y-5">
          <div className="grid grid-cols-2 gap-3 rounded-xl border border-slate-200 bg-slate-50 p-4 text-sm dark:border-slate-800 dark:bg-slate-900">
            <div>
              <span className="text-xs text-slate-500">Product</span>
              <p className="mt-1 text-xs font-semibold">
                {formatItem(bomDetailQuery.data.productItemId)}
              </p>
            </div>
            <div>
              <span className="text-xs text-slate-500">Status</span>
              <div className="mt-1">
                <StatusBadge
                  status={bomDetailQuery.data.isActive ? 'ACTIVE' : 'INACTIVE'}
                  label={bomDetailQuery.data.isActive ? 'Active' : 'Inactive'}
                  tone={bomDetailQuery.data.isActive ? 'success' : 'neutral'}
                />
              </div>
            </div>
          </div>

          <div>
            <h3 className="mb-2 text-xs font-semibold uppercase tracking-wider text-slate-500">
              Components ({bomDetailQuery.data.lines.length})
            </h3>
            <div className="divide-y divide-slate-200 rounded-lg border border-slate-200 dark:divide-slate-800 dark:border-slate-800">
              {bomDetailQuery.data.lines.map((line) => (
                <div key={line.id} className="flex items-center justify-between px-3 py-2.5 text-xs">
                  <div>
                    <p className="font-medium text-slate-900 dark:text-slate-100">
                      #{line.lineNo} · {formatItem(line.componentItemId)}
                    </p>
                  </div>
                  <span className="font-money font-semibold">
                    {formatNumber(line.quantity, 4, locale)} {line.uom}
                  </span>
                </div>
              ))}
            </div>
          </div>
        </div>
      ) : null}
    </SideDrawer>
  );
}
