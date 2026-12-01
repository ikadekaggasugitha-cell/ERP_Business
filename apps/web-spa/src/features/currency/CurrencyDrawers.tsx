import { Pencil, Trash2 } from 'lucide-react';
import { Button } from '../../components/ui/Button';
import { SideDrawer } from '../../components/ui/SideDrawer';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { formatDate, formatRate } from '../../lib/utils';
import type { CurrencyDto, ExchangeRateDto } from './types';

interface CurrencyDetailDrawerProps {
  currency: CurrencyDto | null;
  canWrite: boolean;
  confirmDelete: boolean;
  isDeleting: boolean;
  onConfirmDeleteChange: (v: boolean) => void;
  onClose: () => void;
  onDelete: (currency: CurrencyDto) => void;
  onEdit: (currency: CurrencyDto) => void;
}

export function CurrencyDetailDrawer({
  currency,
  canWrite,
  confirmDelete,
  isDeleting,
  onConfirmDeleteChange,
  onClose,
  onDelete,
  onEdit,
}: CurrencyDetailDrawerProps) {
  return (
    <SideDrawer
      open={Boolean(currency)}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      size="md"
      title={currency ? `Currency · ${currency.code}` : 'Currency'}
      description={currency?.name}
      footer={
        currency && canWrite ? (
          <div className="flex items-center justify-between gap-2">
            <div className="flex items-center gap-2">
              {!confirmDelete ? (
                <Button
                  variant="danger"
                  size="sm"
                  leftIcon={<Trash2 className="h-3.5 w-3.5" />}
                  onClick={() => onConfirmDeleteChange(true)}
                >
                  Delete
                </Button>
              ) : (
                <>
                  <Button
                    variant="danger"
                    size="sm"
                    isLoading={isDeleting}
                    onClick={() => onDelete(currency)}
                  >
                    Confirm Delete
                  </Button>
                  <Button
                    variant="secondary"
                    size="sm"
                    onClick={() => onConfirmDeleteChange(false)}
                  >
                    Cancel
                  </Button>
                </>
              )}
            </div>
            <Button
              variant="outline"
              size="sm"
              leftIcon={<Pencil className="h-3.5 w-3.5" />}
              onClick={() => onEdit(currency)}
            >
              Edit Currency
            </Button>
          </div>
        ) : undefined
      }
    >
      {currency && (
        <div className="grid grid-cols-2 gap-4 rounded-xl border border-slate-200 bg-slate-50 p-4 text-sm">
          <div>
            <p className="text-xs font-medium text-slate-500">ISO Code</p>
            <p className="mt-1 font-mono font-bold text-slate-900">{currency.code}</p>
          </div>
          <div>
            <p className="text-xs font-medium text-slate-500">Numeric Code</p>
            <p className="mt-1 font-mono text-slate-800">{currency.numericCode || '—'}</p>
          </div>
          <div>
            <p className="text-xs font-medium text-slate-500">Precision</p>
            <p className="mt-1 font-mono text-slate-800">{currency.precision} decimals</p>
          </div>
          <div>
            <p className="text-xs font-medium text-slate-500">Status</p>
            <div className="mt-1">
              <StatusBadge
                status={currency.isActive ? 'ACTIVE' : 'INACTIVE'}
                label={currency.isActive ? 'Active' : 'Inactive'}
                tone={currency.isActive ? 'success' : 'neutral'}
              />
            </div>
          </div>
        </div>
      )}
    </SideDrawer>
  );
}

interface ExchangeRateDetailDrawerProps {
  rate: ExchangeRateDto | null;
  numberLocale: 'id-ID' | 'en-US';
  canWrite: boolean;
  confirmDelete: boolean;
  isDeleting: boolean;
  onConfirmDeleteChange: (v: boolean) => void;
  onClose: () => void;
  onDelete: (rate: ExchangeRateDto) => void;
  onEdit: (rate: ExchangeRateDto) => void;
}

export function ExchangeRateDetailDrawer({
  rate,
  numberLocale,
  canWrite,
  confirmDelete,
  isDeleting,
  onConfirmDeleteChange,
  onClose,
  onDelete,
  onEdit,
}: ExchangeRateDetailDrawerProps) {
  return (
    <SideDrawer
      open={Boolean(rate)}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      size="md"
      title={rate ? `FX Quote · ${rate.fromCurrency}/${rate.toCurrency}` : 'Exchange Rate'}
      description={rate ? `${rate.rateTypeCode} · Version v${rate.rowVersion}` : undefined}
      footer={
        rate && canWrite ? (
          <div className="flex items-center justify-between gap-2">
            <div className="flex items-center gap-2">
              {!confirmDelete ? (
                <Button
                  variant="danger"
                  size="sm"
                  leftIcon={<Trash2 className="h-3.5 w-3.5" />}
                  onClick={() => onConfirmDeleteChange(true)}
                >
                  Delete
                </Button>
              ) : (
                <>
                  <Button
                    variant="danger"
                    size="sm"
                    isLoading={isDeleting}
                    onClick={() => onDelete(rate)}
                  >
                    Confirm Delete
                  </Button>
                  <Button
                    variant="secondary"
                    size="sm"
                    onClick={() => onConfirmDeleteChange(false)}
                  >
                    Cancel
                  </Button>
                </>
              )}
            </div>
            <Button
              variant="outline"
              size="sm"
              leftIcon={<Pencil className="h-3.5 w-3.5" />}
              onClick={() => onEdit(rate)}
            >
              Edit Quote
            </Button>
          </div>
        ) : undefined
      }
    >
      {rate && (
        <div className="grid grid-cols-2 gap-4 rounded-xl border border-slate-200 bg-slate-50 p-4 text-sm">
          <div>
            <p className="text-xs font-medium text-slate-500">Pair</p>
            <p className="mt-1 font-mono font-bold text-slate-900">
              {rate.fromCurrency} → {rate.toCurrency}
            </p>
          </div>
          <div>
            <p className="text-xs font-medium text-slate-500">Rate Type</p>
            <p className="mt-1 font-mono font-semibold text-brand-700">{rate.rateTypeCode}</p>
          </div>
          <div>
            <p className="text-xs font-medium text-slate-500">Spot / Applied Rate</p>
            <p className="mt-1 font-mono font-bold text-slate-900 tabular-nums">
              {formatRate(rate.rate, numberLocale)}
            </p>
          </div>
          <div>
            <p className="text-xs font-medium text-slate-500">Effective Window</p>
            <p className="mt-1 text-xs text-slate-800">
              {formatDate(rate.validFrom, numberLocale)} →{' '}
              {rate.validTo ? formatDate(rate.validTo, numberLocale) : 'Open'}
            </p>
          </div>
        </div>
      )}
    </SideDrawer>
  );
}
