import { Trash2 } from 'lucide-react';
import { Button } from '@/components/ui/Button';
import { SideDrawer } from '@/components/ui/SideDrawer';
import { StatusBadge } from '@/components/ui/StatusBadge';
import { formatCurrency, formatDate } from '@/lib/decimal';
import type { AppLocale } from '@/types';
import {
  useAssetDepreciationsQuery,
  useAssetTransactionsQuery,
  type FixedAssetDto,
} from './fixedasset-api';

interface FixedAssetDetailDrawerProps {
  orgId: string | undefined;
  asset: FixedAssetDto | null;
  currency: string;
  locale: AppLocale;
  canWrite: boolean;
  isCapitalizing: boolean;
  onClose: () => void;
  onCapitalize: (asset: FixedAssetDto) => void;
  onOpenDepreciate: () => void;
  onOpenDispose: () => void;
}

export function FixedAssetDetailDrawer({
  orgId,
  asset,
  currency,
  locale,
  canWrite,
  isCapitalizing,
  onClose,
  onCapitalize,
  onOpenDepreciate,
  onOpenDispose,
}: FixedAssetDetailDrawerProps) {
  const depQ = useAssetDepreciationsQuery(orgId, asset?.id);
  const txnQ = useAssetTransactionsQuery(orgId, asset?.id);

  return (
    <SideDrawer
      open={Boolean(asset)}
      onOpenChange={(open) => !open && onClose()}
      title={asset ? `${asset.assetNo} · ${asset.name}` : 'Asset Detail'}
      titleBadge={asset ? <StatusBadge status={asset.status.toUpperCase()} label={asset.status} /> : null}
      size="xl"
      footer={
        asset && canWrite ? (
          <div className="flex flex-wrap gap-2 justify-end">
            {asset.status === 'Draft' ? (
              <Button variant="primary" size="sm" isLoading={isCapitalizing} onClick={() => onCapitalize(asset)}>
                Capitalize Asset
              </Button>
            ) : null}
            {asset.status === 'Active' ? (
              <>
                <Button variant="outline" size="sm" onClick={onOpenDepreciate}>
                  Post Depreciation
                </Button>
                <Button variant="danger" size="sm" leftIcon={<Trash2 className="h-3.5 w-3.5" />} onClick={onOpenDispose}>
                  Dispose Asset
                </Button>
              </>
            ) : null}
          </div>
        ) : null
      }
    >
      {asset ? (
        <div className="space-y-5 text-xs">
          <div className="grid grid-cols-2 gap-3 rounded-xl border border-slate-200 dark:border-slate-800 p-4">
            <div>
              <p className="text-slate-500">Acquisition Date</p>
              <p className="font-mono font-semibold">{formatDate(asset.acquisitionDate, locale)}</p>
            </div>
            <div>
              <p className="text-slate-500">Depreciation Method</p>
              <p className="font-semibold">{asset.depreciationMethod} ({asset.usefulLifeMonths} mo)</p>
            </div>
            <div>
              <p className="text-slate-500">Acquisition Cost</p>
              <p className="font-mono tabular-nums font-semibold">{formatCurrency(asset.acquisitionCost, currency, locale)}</p>
            </div>
            <div>
              <p className="text-slate-500">Net Book Value</p>
              <p className="font-mono tabular-nums font-bold text-emerald-700 dark:text-emerald-400">
                {formatCurrency(asset.netBookValue, currency, locale)}
              </p>
            </div>
          </div>

          <div>
            <h3 className="mb-2 text-xs font-bold uppercase tracking-wider text-slate-500">Depreciation Schedule</h3>
            {(depQ.data ?? []).length === 0 ? (
              <p className="text-slate-500">No depreciation entries posted yet.</p>
            ) : (
              <div className="space-y-1.5">
                {(depQ.data ?? []).map((d) => (
                  <div key={d.id} className="flex items-center justify-between rounded-lg border border-slate-200 dark:border-slate-800 px-3 py-2">
                    <span className="font-mono">{formatDate(d.runDate, locale)}</span>
                    <span className="font-mono tabular-nums">{formatCurrency(d.depreciationAmount, currency, locale)}</span>
                    <span className="font-mono tabular-nums text-slate-500">NBV: {formatCurrency(d.nbvAfter, currency, locale)}</span>
                  </div>
                ))}
              </div>
            )}
          </div>

          <div>
            <h3 className="mb-2 text-xs font-bold uppercase tracking-wider text-slate-500">Transactions</h3>
            {(txnQ.data ?? []).length === 0 ? (
              <p className="text-slate-500">No asset transactions recorded.</p>
            ) : (
              <div className="space-y-1.5">
                {(txnQ.data ?? []).map((t) => (
                  <div key={t.id} className="flex items-center justify-between rounded-lg border border-slate-200 dark:border-slate-800 px-3 py-2">
                    <span className="font-semibold">{t.transactionType}</span>
                    <span className="font-mono">{formatDate(t.transactionDate, locale)}</span>
                    <span className="font-mono tabular-nums">{formatCurrency(t.amount, currency, locale)}</span>
                  </div>
                ))}
              </div>
            )}
          </div>
        </div>
      ) : null}
    </SideDrawer>
  );
}
