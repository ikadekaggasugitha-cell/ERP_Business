import { useMemo, useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Award, Plus, Scale } from 'lucide-react';
import { toast } from 'sonner';
import { VirtualizedTable, type ColumnDef } from '@/components/data-table/VirtualizedTable';
import { AppDialog } from '@/components/ui/AppDialog';
import { Button } from '@/components/ui/Button';
import { FormField } from '@/components/ui/FormField';
import { Input } from '@/components/ui/Input';
import { Select } from '@/components/ui/Select';
import { StatusBadge } from '@/components/ui/StatusBadge';
import { Decimal, formatCurrency, formatDate, formatNumber } from '@/lib/decimal';
import { cleanOptional, showApiError } from '@/lib/feature-utils';
import { addRfqQuote, awardRfq, createRfq, getRfq, listRfqs } from './api';
import type { RfqQuoteRecord, RfqRecord } from './types';

interface OptionItem {
  value: string;
  label: string;
}

interface ProcurementRfqTabProps {
  activeOrgId: string;
  canWrite: boolean;
  defaultCurrency: string;
  locale: 'id' | 'en';
  vendorOptions: OptionItem[];
  itemOptions: OptionItem[];
  approvedPrOptions: OptionItem[];
  formatVendor: (id: string) => string;
  formatItem: (id: string) => string;
  onPoCreated: () => void;
}

export function ProcurementRfqTab({
  activeOrgId,
  canWrite,
  defaultCurrency,
  locale,
  vendorOptions,
  itemOptions,
  approvedPrOptions,
  formatVendor,
  formatItem,
  onPoCreated,
}: ProcurementRfqTabProps) {
  const qc = useQueryClient();
  const [page, setPage] = useState(1);
  const [selectedRfqId, setSelectedRfqId] = useState<string | null>(null);
  const [createOpen, setCreateOpen] = useState(false);
  const [quoteOpen, setQuoteOpen] = useState(false);
  const [awardingVendor, setAwardingVendor] = useState<string | null>(null);

  const [rfqNo, setRfqNo] = useState('');
  const [title, setTitle] = useState('');
  const [prId, setPrId] = useState('');
  const [deadlineDate, setDeadlineDate] = useState('');
  const [submitting, setSubmitting] = useState(false);

  const [qVendorId, setQVendorId] = useState('');
  const [qItemId, setQItemId] = useState('');
  const [qQty, setQQty] = useState('1');
  const [qPrice, setQPrice] = useState('0');
  const [qLeadDays, setQLeadDays] = useState('7');

  const rfqsQ = useQuery({
    queryKey: ['rfqs', activeOrgId, page],
    queryFn: () => listRfqs(page, 50),
    retry: false,
  });

  const detailQ = useQuery({
    queryKey: ['rfq-detail', activeOrgId, selectedRfqId],
    queryFn: () => getRfq(selectedRfqId!),
    enabled: Boolean(selectedRfqId),
    retry: false,
  });

  const rfqs = rfqsQ.data?.items ?? [];
  const detail = detailQ.data;
  const quotes = useMemo(() => detail?.quotes ?? [], [detail?.quotes]);

  // Identify lowest unit price per item to highlight competitive quotes
  const lowestPriceByItem = useMemo(() => {
    const minMap = new Map<string, string>();
    for (const q of quotes) {
      const currentMin = minMap.get(q.itemId);
      if (!currentMin || new Decimal(q.quotedUnitPrice, 4).lt(currentMin)) {
        minMap.set(q.itemId, q.quotedUnitPrice);
      }
    }
    return minMap;
  }, [quotes]);

  const rfqCols: ColumnDef<RfqRecord>[] = [
    {
      header: 'RFQ No',
      accessorKey: 'rfqNo',
      width: '18%',
      cell: (r) => <span className="font-mono font-semibold text-brand-700 dark:text-brand-400">{r.rfqNo}</span>,
    },
    { header: 'Title', accessorKey: 'title', width: '34%' },
    {
      header: 'Deadline',
      width: '16%',
      cell: (r) => <span className="font-mono text-xs">{r.deadlineDate ? formatDate(r.deadlineDate, locale) : '—'}</span>,
    },
    {
      header: 'Status',
      width: '14%',
      cell: (r) => <StatusBadge status={r.status.toUpperCase()} label={r.status} />,
    },
    {
      header: 'Awarded Vendor',
      width: '18%',
      cell: (r) => (r.awardedVendorId ? formatVendor(r.awardedVendorId) : '—'),
    },
  ];

  const handleCreateRfq = async (e: React.FormEvent) => {
    e.preventDefault();
    setSubmitting(true);
    try {
      const created = await createRfq({
        rfqNo: rfqNo.trim(),
        title: title.trim(),
        purchaseRequisitionId: cleanOptional(prId),
        deadlineDate: cleanOptional(deadlineDate),
      });
      toast.success(`RFQ ${rfqNo} created`);
      setCreateOpen(false);
      setRfqNo('');
      setTitle('');
      setPrId('');
      setDeadlineDate('');
      setSelectedRfqId(created.id);
      void qc.invalidateQueries({ queryKey: ['rfqs'] });
    } catch (err) {
      showApiError(err, 'Failed to create RFQ');
    } finally {
      setSubmitting(false);
    }
  };

  const handleAddQuote = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedRfqId) return;
    setSubmitting(true);
    try {
      await addRfqQuote(selectedRfqId, {
        vendorId: qVendorId || vendorOptions[0]?.value || '',
        itemId: qItemId || itemOptions[0]?.value || '',
        quotedQty: qQty.trim(),
        quotedUnitPrice: qPrice.trim(),
        leadTimeDays: Number(qLeadDays) || 0,
      });
      toast.success('Vendor quotation recorded');
      setQuoteOpen(false);
      void qc.invalidateQueries({ queryKey: ['rfq-detail', activeOrgId, selectedRfqId] });
    } catch (err) {
      showApiError(err, 'Failed to add quotation');
    } finally {
      setSubmitting(false);
    }
  };

  const handleAward = async (vendorId: string) => {
    if (!selectedRfqId) return;
    setAwardingVendor(vendorId);
    try {
      const res = await awardRfq(selectedRfqId, { vendorId, currencyCode: defaultCurrency });
      toast.success(`RFQ awarded — Draft PO ${res.awardedPoNo ?? ''} created`);
      void qc.invalidateQueries({ queryKey: ['rfqs'] });
      void qc.invalidateQueries({ queryKey: ['rfq-detail', activeOrgId, selectedRfqId] });
      onPoCreated();
    } catch (err) {
      showApiError(err, 'Award RFQ failed');
    } finally {
      setAwardingVendor(null);
    }
  };

  return (
    <div className="space-y-5">
      <VirtualizedTable
        data={rfqs}
        columns={rfqCols}
        getRowId={(r) => r.id}
        isLoading={rfqsQ.isLoading}
        error={rfqsQ.error}
        onRetry={() => void rfqsQ.refetch()}
        onRowClick={(r) => setSelectedRfqId(r.id)}
        emptyTitle="No Request for Quotations"
        emptyDescription="Create an RFQ to compare multi-vendor quotes and award a winning Purchase Order."
        toolbar={{
          actions: canWrite ? (
            <Button size="sm" variant="primary" leftIcon={<Plus className="h-3.5 w-3.5" />} onClick={() => setCreateOpen(true)}>
              New RFQ
            </Button>
          ) : undefined,
        }}
        pagination={
          rfqsQ.data
            ? {
                page,
                size: rfqsQ.data.page.size || 50,
                totalElements: rfqsQ.data.page.totalElements,
                totalPages: Math.max(rfqsQ.data.page.totalPages, 1),
                pageBase: 1,
                onPageChange: setPage,
              }
            : undefined
        }
      />

      {detail ? (
        <div className="rounded-lg border border-border bg-surface p-4 space-y-3">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex items-center gap-2">
              <Scale className="h-4 w-4 text-brand-600" />
              <h3 className="text-sm font-semibold text-ink-1">
                Quote Comparison — <span className="font-mono">{detail.rfqNo}</span> ({detail.title})
              </h3>
              <StatusBadge status={detail.status.toUpperCase()} label={detail.status} />
            </div>
            {canWrite && detail.status === 'Open' ? (
              <Button size="sm" variant="outline" leftIcon={<Plus className="h-3.5 w-3.5" />} onClick={() => setQuoteOpen(true)}>
                Add Vendor Quote
              </Button>
            ) : null}
          </div>

          {quotes.length === 0 ? (
            <p className="text-xs text-ink-muted">No vendor quotations recorded yet.</p>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-xs">
                <thead>
                  <tr className="border-b border-border text-left text-ink-muted">
                    <th className="py-2 pr-3">Vendor</th>
                    <th className="py-2 pr-3">Item</th>
                    <th className="py-2 pr-3 text-right">Qty</th>
                    <th className="py-2 pr-3 text-right">Unit Price</th>
                    <th className="py-2 pr-3 text-right">Lead Time</th>
                    <th className="py-2 pr-3">Status</th>
                    <th className="py-2 text-right">Action</th>
                  </tr>
                </thead>
                <tbody>
                  {quotes.map((q: RfqQuoteRecord) => {
                    const isBest = lowestPriceByItem.get(q.itemId) === q.quotedUnitPrice;
                    return (
                      <tr key={q.id} className="border-b border-border/60">
                        <td className="py-2 pr-3 font-medium">{formatVendor(q.vendorId)}</td>
                        <td className="py-2 pr-3">{formatItem(q.itemId)}</td>
                        <td className="py-2 pr-3 text-right font-mono tabular-nums">{formatNumber(q.quotedQty, 2, locale)}</td>
                        <td className="py-2 pr-3 text-right font-mono tabular-nums">
                          {formatCurrency(q.quotedUnitPrice, defaultCurrency, locale, 2)}
                          {isBest ? (
                            <span className="ml-1.5 rounded bg-emerald-500/15 px-1.5 py-0.5 text-[10px] font-semibold text-emerald-700 dark:text-emerald-300">
                              Lowest
                            </span>
                          ) : null}
                        </td>
                        <td className="py-2 pr-3 text-right font-mono">{q.leadTimeDays}d</td>
                        <td className="py-2 pr-3">
                          {q.isWinner ? <StatusBadge status="APPROVED" label="Winner" tone="success" /> : <span className="text-ink-muted">Quoted</span>}
                        </td>
                        <td className="py-2 text-right">
                          {canWrite && detail.status === 'Open' ? (
                            <Button
                              size="sm"
                              variant={isBest ? 'primary' : 'outline'}
                              leftIcon={<Award className="h-3.5 w-3.5" />}
                              isLoading={awardingVendor === q.vendorId}
                              onClick={() => void handleAward(q.vendorId)}
                            >
                              Award → Create PO
                            </Button>
                          ) : null}
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>
          )}
        </div>
      ) : null}

      <AppDialog open={createOpen} onOpenChange={setCreateOpen} title="Create Request for Quotation" size="md">
        <form onSubmit={handleCreateRfq} className="space-y-4">
          <div className="grid grid-cols-2 gap-3">
            <FormField label="RFQ Number" htmlFor="rfqNo" required>
              <Input id="rfqNo" value={rfqNo} onChange={(e) => setRfqNo(e.target.value)} placeholder="RFQ-2026-001" required />
            </FormField>
            <FormField label="Deadline Date" htmlFor="rfqDeadline">
              <Input id="rfqDeadline" type="date" value={deadlineDate} onChange={(e) => setDeadlineDate(e.target.value)} />
            </FormField>
          </div>
          <FormField label="Title" htmlFor="rfqTitle" required>
            <Input id="rfqTitle" value={title} onChange={(e) => setTitle(e.target.value)} placeholder="Q4 IT Equipment Sourcing" required />
          </FormField>
          {approvedPrOptions.length > 0 ? (
            <FormField label="Linked Approved PR (Optional)" htmlFor="rfqPr">
              <Select id="rfqPr" value={prId} onValueChange={setPrId} options={[{ value: '', label: 'None' }, ...approvedPrOptions]} />
            </FormField>
          ) : null}
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" onClick={() => setCreateOpen(false)}>Cancel</Button>
            <Button type="submit" variant="primary" isLoading={submitting}>Create RFQ</Button>
          </div>
        </form>
      </AppDialog>

      <AppDialog open={quoteOpen} onOpenChange={setQuoteOpen} title="Record Vendor Quotation" size="md">
        <form onSubmit={handleAddQuote} className="space-y-4">
          <FormField label="Vendor" htmlFor="qVendor" required>
            <Select id="qVendor" value={qVendorId || vendorOptions[0]?.value || ''} onValueChange={setQVendorId} options={vendorOptions} />
          </FormField>
          <FormField label="Item" htmlFor="qItem" required>
            <Select id="qItem" value={qItemId || itemOptions[0]?.value || ''} onValueChange={setQItemId} options={itemOptions} />
          </FormField>
          <div className="grid grid-cols-3 gap-3">
            <FormField label="Quoted Qty" htmlFor="qQty" required>
              <Input id="qQty" value={qQty} onChange={(e) => setQQty(e.target.value)} required />
            </FormField>
            <FormField label="Unit Price" htmlFor="qPrice" required>
              <Input id="qPrice" value={qPrice} onChange={(e) => setQPrice(e.target.value)} required />
            </FormField>
            <FormField label="Lead Time (Days)" htmlFor="qLead">
              <Input id="qLead" type="number" min={0} value={qLeadDays} onChange={(e) => setQLeadDays(e.target.value)} />
            </FormField>
          </div>
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" onClick={() => setQuoteOpen(false)}>Cancel</Button>
            <Button type="submit" variant="primary" isLoading={submitting}>Save Quote</Button>
          </div>
        </form>
      </AppDialog>
    </div>
  );
}
