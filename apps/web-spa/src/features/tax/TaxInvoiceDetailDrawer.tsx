import { useMemo } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Send } from 'lucide-react';
import { Button } from '@/components/ui/Button';
import { SideDrawer } from '@/components/ui/SideDrawer';
import { StatusBadge } from '@/components/ui/StatusBadge';
import { formatCurrency, type SupportedLocale } from '@/lib/decimal';
import { fetchTaxInvoiceDetail, taxQueryKeys } from './api';
import { efakturTone } from './helpers';
import type { TaxCodeDto, TaxInvoiceDto } from './types';

interface TaxInvoiceDetailDrawerProps {
  selectedInvoiceId: string | null;
  fallbackInvoice: TaxInvoiceDto | null;
  taxCodeById: Map<string, TaxCodeDto>;
  canApprove: boolean;
  numberLocale: SupportedLocale;
  onClose: () => void;
  onReport: (invoice: TaxInvoiceDto) => void;
}

export function TaxInvoiceDetailDrawer({
  selectedInvoiceId,
  fallbackInvoice,
  taxCodeById,
  canApprove,
  numberLocale,
  onClose,
  onReport,
}: TaxInvoiceDetailDrawerProps) {
  const detailQuery = useQuery({
    queryKey: taxQueryKeys.invoiceDetail(selectedInvoiceId ?? ''),
    queryFn: () => fetchTaxInvoiceDetail(selectedInvoiceId!),
    enabled: Boolean(selectedInvoiceId),
  });

  const activeDetail = useMemo(() => {
    if (detailQuery.data && detailQuery.data.id) {
      return detailQuery.data;
    }
    return fallbackInvoice;
  }, [detailQuery.data, fallbackInvoice]);

  const taxCode = activeDetail ? taxCodeById.get(activeDetail.taxCodeId) : undefined;

  return (
    <SideDrawer
      open={Boolean(selectedInvoiceId)}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      size="md"
      title={
        activeDetail
          ? `Tax Invoice · ${activeDetail.sourceDocumentRef}`
          : 'Tax Invoice Detail'
      }
      description={
        activeDetail
          ? `Version v${activeDetail.rowVersion} · Status ${activeDetail.efakturStatus}`
          : undefined
      }
      footer={
        activeDetail &&
        canApprove &&
        activeDetail.efakturStatus.toUpperCase() !== 'REPORTED' ? (
          <div className="flex justify-end">
            <Button
              variant="primary"
              leftIcon={<Send className="h-4 w-4" />}
              onClick={() => onReport(activeDetail)}
            >
              Report to DJP
            </Button>
          </div>
        ) : undefined
      }
    >
      {activeDetail ? (
        <div className="space-y-4">
          <div className="grid grid-cols-2 gap-4 rounded-xl border border-slate-200 bg-slate-50 p-4 text-sm">
            <div>
              <p className="text-xs font-medium text-slate-500">e-Faktur Status</p>
              <div className="mt-1">
                <StatusBadge
                  status={activeDetail.efakturStatus}
                  label={activeDetail.efakturStatus}
                  tone={efakturTone(activeDetail.efakturStatus)}
                />
              </div>
            </div>
            <div>
              <p className="text-xs font-medium text-slate-500">e-Faktur NSFP</p>
              <p className="mt-1 font-mono text-xs font-semibold text-slate-900">
                {activeDetail.efakturNo || 'Not assigned yet'}
              </p>
            </div>
            <div>
              <p className="text-xs font-medium text-slate-500">Tax Code</p>
              <p className="mt-1 font-medium text-slate-900">
                {taxCode?.code ?? activeDetail.taxCodeId}
              </p>
              <p className="text-xs text-slate-500">
                {taxCode ? `${taxCode.taxType} · ${taxCode.rate}%` : ''}
              </p>
            </div>
            <div>
              <p className="text-xs font-medium text-slate-500">Source Reference</p>
              <p className="mt-1 font-mono text-xs font-semibold text-slate-900">
                {activeDetail.sourceDocumentRef}
              </p>
            </div>
            <div>
              <p className="text-xs font-medium text-slate-500">Base Amount (DPP)</p>
              <p className="mt-1 font-mono font-semibold text-slate-900 tabular-nums">
                {formatCurrency(activeDetail.baseAmount, 'IDR', numberLocale)}
              </p>
            </div>
            <div>
              <p className="text-xs font-medium text-slate-500">Tax Amount</p>
              <p className="mt-1 font-mono font-semibold text-brand-700 tabular-nums">
                {formatCurrency(activeDetail.taxAmount, 'IDR', numberLocale)}
              </p>
            </div>
          </div>
        </div>
      ) : null}
    </SideDrawer>
  );
}
