import { useEffect, useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { CheckCircle2, ClipboardList, Plus, Save } from 'lucide-react';
import { toast } from 'sonner';
import { VirtualizedTable, type ColumnDef } from '@/components/data-table/VirtualizedTable';
import { AppDialog } from '@/components/ui/AppDialog';
import { Button } from '@/components/ui/Button';
import { FormField } from '@/components/ui/FormField';
import { Input } from '@/components/ui/Input';
import { Select } from '@/components/ui/Select';
import { StatusBadge } from '@/components/ui/StatusBadge';
import { Decimal, formatDate, formatNumber } from '@/lib/decimal';
import { showApiError, todayIso } from '@/lib/feature-utils';
import {
  createPhysicalCount,
  getPhysicalCount,
  listPhysicalCounts,
  postPhysicalCount,
  updatePhysicalCountLines,
  type PhysicalCountRecord,
} from './api';

interface OptionItem {
  value: string;
  label: string;
}

interface PhysicalInventoryTabProps {
  activeOrgId: string;
  canWrite: boolean;
  locale: 'id' | 'en';
  defaultWarehouseId: string;
  warehouseSelectOptions: OptionItem[];
  formatWarehouseLabel: (id: string) => string;
  formatItemLabel: (id: string) => string;
  onPosted: () => void;
}

export function PhysicalInventoryTab({
  activeOrgId,
  canWrite,
  locale,
  defaultWarehouseId,
  warehouseSelectOptions,
  formatWarehouseLabel,
  formatItemLabel,
  onPosted,
}: PhysicalInventoryTabProps) {
  const qc = useQueryClient();
  const [page, setPage] = useState(1);
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [createOpen, setCreateOpen] = useState(false);

  const [countNo, setCountNo] = useState('');
  const [warehouseId, setWarehouseId] = useState('');
  const [countDate, setCountDate] = useState(todayIso);
  const [notes, setNotes] = useState('');
  const [saving, setSaving] = useState(false);
  const [editedQty, setEditedQty] = useState<Record<string, string>>({});

  const listQ = useQuery({
    queryKey: ['physical-counts', activeOrgId, page],
    queryFn: () => listPhysicalCounts(page, 50),
    retry: false,
  });

  const detailQ = useQuery({
    queryKey: ['physical-count-detail', activeOrgId, selectedId],
    queryFn: () => getPhysicalCount(selectedId!),
    enabled: Boolean(selectedId),
    retry: false,
  });

  const detail = detailQ.data;
  useEffect(() => {
    if (!detail?.lines) return;
    const init: Record<string, string> = {};
    for (const l of detail.lines) {
      init[l.itemId] = l.countedQty;
    }
    setEditedQty(init);
  }, [detail]);

  const counts = listQ.data?.items ?? [];
  const cols: ColumnDef<PhysicalCountRecord>[] = [
    {
      header: 'Count No',
      accessorKey: 'countNo',
      width: '20%',
      cell: (r) => <span className="font-mono font-semibold text-brand-700 dark:text-brand-400">{r.countNo}</span>,
    },
    {
      header: 'Warehouse',
      width: '30%',
      cell: (r) => formatWarehouseLabel(r.warehouseId),
    },
    {
      header: 'Count Date',
      width: '18%',
      cell: (r) => <span className="font-mono text-xs">{formatDate(r.countDate, locale)}</span>,
    },
    {
      header: 'Status',
      width: '14%',
      cell: (r) => <StatusBadge status={r.status.toUpperCase()} label={r.status} />,
    },
    {
      header: 'Notes',
      width: '18%',
      cell: (r) => <span className="text-xs text-ink-muted">{r.notes || '—'}</span>,
    },
  ];

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaving(true);
    try {
      const created = await createPhysicalCount({
        countNo: countNo.trim(),
        warehouseId: warehouseId || defaultWarehouseId,
        countDate,
        notes: notes.trim() || undefined,
      });
      toast.success(`Stock opname ${countNo} created`);
      setCreateOpen(false);
      setCountNo('');
      setNotes('');
      setSelectedId(created.id);
      void qc.invalidateQueries({ queryKey: ['physical-counts'] });
    } catch (err) {
      showApiError(err, 'Failed to create stock opname');
    } finally {
      setSaving(false);
    }
  };

  const handleSaveLines = async () => {
    if (!detail?.lines) return;
    setSaving(true);
    try {
      await updatePhysicalCountLines(
        detail.id,
        detail.lines.map((l) => ({
          itemId: l.itemId,
          countedQty: (editedQty[l.itemId] ?? l.countedQty).trim(),
        }))
      );
      toast.success('Counted quantities updated');
      void qc.invalidateQueries({ queryKey: ['physical-counts'] });
      void qc.invalidateQueries({ queryKey: ['physical-count-detail', activeOrgId, detail.id] });
    } catch (err) {
      showApiError(err, 'Failed to save count');
    } finally {
      setSaving(false);
    }
  };

  const handlePost = async () => {
    if (!detail) return;
    setSaving(true);
    try {
      await postPhysicalCount(detail.id);
      toast.success(`Stock opname ${detail.countNo} posted to inventory ledger`);
      void qc.invalidateQueries({ queryKey: ['physical-counts'] });
      void qc.invalidateQueries({ queryKey: ['physical-count-detail', activeOrgId, detail.id] });
      onPosted();
    } catch (err) {
      showApiError(err, 'Failed to post adjustment');
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="space-y-5">
      <VirtualizedTable
        data={counts}
        columns={cols}
        getRowId={(r) => r.id}
        isLoading={listQ.isLoading}
        error={listQ.error}
        onRetry={() => void listQ.refetch()}
        onRowClick={(r) => setSelectedId(r.id)}
        emptyTitle="No Physical Inventory Counts"
        emptyDescription="Create a Stock Opname snapshot to verify on-hand warehouse stock and post variance adjustments."
        toolbar={{
          actions: canWrite ? (
            <Button size="sm" variant="primary" leftIcon={<Plus className="h-3.5 w-3.5" />} onClick={() => setCreateOpen(true)}>
              New Stock Opname
            </Button>
          ) : undefined,
        }}
        pagination={
          listQ.data
            ? {
                page,
                size: listQ.data.page.size || 50,
                totalElements: listQ.data.page.totalElements,
                totalPages: Math.max(listQ.data.page.totalPages, 1),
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
              <ClipboardList className="h-4 w-4 text-brand-600" />
              <h3 className="text-sm font-semibold text-ink-1">
                Opname Lines — <span className="font-mono">{detail.countNo}</span>
              </h3>
              <StatusBadge status={detail.status.toUpperCase()} label={detail.status} />
            </div>
            {canWrite && detail.status !== 'Posted' ? (
              <div className="flex items-center gap-2">
                <Button size="sm" variant="outline" leftIcon={<Save className="h-3.5 w-3.5" />} isLoading={saving} onClick={() => void handleSaveLines()}>
                  Save Count
                </Button>
                <Button size="sm" variant="primary" leftIcon={<CheckCircle2 className="h-3.5 w-3.5" />} isLoading={saving} onClick={() => void handlePost()}>
                  Post Adjustment
                </Button>
              </div>
            ) : null}
          </div>

          {!detail.lines || detail.lines.length === 0 ? (
            <p className="text-xs text-ink-muted">No stock balance items found in this warehouse snapshot.</p>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-xs">
                <thead>
                  <tr className="border-b border-border text-left text-ink-muted">
                    <th className="py-2 pr-3">Item</th>
                    <th className="py-2 pr-3 text-right">System Qty</th>
                    <th className="py-2 pr-3 text-right">Counted Qty</th>
                    <th className="py-2 text-right">Variance</th>
                  </tr>
                </thead>
                <tbody>
                  {detail.lines.map((l) => {
                    const draftCnt = editedQty[l.itemId] ?? l.countedQty;
                    const diffDec = new Decimal(draftCnt || '0', 4).sub(l.systemQty || '0', 4);
                    const liveVariance = diffDec.toString(4);
                    return (
                      <tr key={l.id} className="border-b border-border/60">
                        <td className="py-2 pr-3 font-medium">{formatItemLabel(l.itemId)}</td>
                        <td className="py-2 pr-3 text-right font-mono tabular-nums">{formatNumber(l.systemQty, 4, locale)}</td>
                        <td className="py-2 pr-3 text-right">
                          {canWrite && detail.status !== 'Posted' ? (
                            <Input
                              aria-label={`Counted qty ${l.itemId}`}
                              className="ml-auto h-7 w-28 text-right font-mono tabular-nums"
                              value={draftCnt}
                              onChange={(e) => setEditedQty((prev) => ({ ...prev, [l.itemId]: e.target.value }))}
                            />
                          ) : (
                            <span className="font-mono tabular-nums">{formatNumber(l.countedQty, 4, locale)}</span>
                          )}
                        </td>
                        <td
                          className={`py-2 text-right font-mono tabular-nums ${
                            diffDec.isNegative() ? 'text-rose-600' : diffDec.isPositive() ? 'text-emerald-600' : 'text-ink-muted'
                          }`}
                        >
                          {diffDec.isPositive() ? `+${liveVariance}` : liveVariance}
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

      <AppDialog open={createOpen} onOpenChange={setCreateOpen} title="New Physical Inventory Snapshot" size="md">
        <form onSubmit={handleCreate} className="space-y-4">
          <div className="grid grid-cols-2 gap-3">
            <FormField label="Opname No" htmlFor="piCountNo" required>
              <Input id="piCountNo" value={countNo} onChange={(e) => setCountNo(e.target.value)} placeholder="PI-2026-001" required />
            </FormField>
            <FormField label="Count Date" htmlFor="piDate" required>
              <Input id="piDate" type="date" value={countDate} onChange={(e) => setCountDate(e.target.value)} required />
            </FormField>
          </div>
          <FormField label="Warehouse" htmlFor="piWh" required>
            <Select id="piWh" value={warehouseId || defaultWarehouseId} onValueChange={setWarehouseId} options={warehouseSelectOptions} />
          </FormField>
          <FormField label="Notes" htmlFor="piNotes">
            <Input id="piNotes" value={notes} onChange={(e) => setNotes(e.target.value)} placeholder="Monthly cycle count" />
          </FormField>
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" onClick={() => setCreateOpen(false)}>Cancel</Button>
            <Button type="submit" variant="primary" isLoading={saving}>Create Snapshot</Button>
          </div>
        </form>
      </AppDialog>
    </div>
  );
}
