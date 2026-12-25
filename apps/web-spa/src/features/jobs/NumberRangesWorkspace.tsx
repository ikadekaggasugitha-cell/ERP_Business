import * as React from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Plus } from 'lucide-react';
import { toast } from 'sonner';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { PageHeader } from '../../components/layout/PageHeader';
import { AppDialog } from '../../components/ui/AppDialog';
import { Button } from '../../components/ui/Button';
import { DomainErrorBoundary } from '../../components/ui/DomainErrorBoundary';
import { FormField } from '../../components/ui/FormField';
import { Input } from '../../components/ui/Input';
import { Select } from '../../components/ui/Select';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { Switch } from '../../components/ui/Switch';
import { Textarea } from '../../components/ui/Textarea';
import { apiClient, unwrapListResponse } from '../../lib/api';
import { buildSearchParams, showApiError } from '../../lib/feature-utils';
import { hasUserPermission } from '../../lib/permissions';
import { useAuthStore } from '../../store/auth-store';
import { useUiStore } from '../../store/ui-store';
import type { ListEnvelope } from '../../types';

interface NumberRangeInterval {
  id: string;
  objectId: string;
  companyCode: string;
  fiscalYear: number;
  numberFrom: number;
  numberTo: number;
  currentNumber: number;
  isActive: boolean;
  rowVersion: number;
}

interface NumberRange {
  id: string;
  objectCode: string;
  name: string;
  description?: string | null;
  prefix?: string | null;
  suffix?: string | null;
  padding: number;
  isActive: boolean;
  rowVersion: number;
  intervals: NumberRangeInterval[];
}

interface NextNumberResult {
  objectId: string;
  objectCode: string;
  companyCode: string;
  fiscalYear: number;
  number: number;
  formattedNumber: string;
  numberFrom: number;
  numberTo: number;
  intervalId: string;
  intervalRowVersion: number;
}

function formatPattern(range: NumberRange): string {
  return `${range.prefix || ''}{${range.padding} digit}${range.suffix || ''}`;
}

function formatIntervalRange(iv: NumberRangeInterval): string {
  return `${iv.numberFrom} s/d ${iv.numberTo}`;
}

export function NumberRangesWorkspace() {
  const activeOrg = useAuthStore((s) => s.activeOrg);
  return (
    <DomainErrorBoundary resetKey={activeOrg?.id}>
      <NumberRangesWorkspaceInner />
    </DomainErrorBoundary>
  );
}

function NumberRangesWorkspaceInner() {
  const { user, activeOrg, isDemoSession } = useAuthStore();
  const queryClient = useQueryClient();
  const locale = useUiStore((s) => s.locale);
  const orgId = activeOrg?.id;
  const isId = locale === 'id';
  const canWrite = hasUserPermission(user, ['numberrange:write']) && !isDemoSession;

  const [manageId, setManageId] = React.useState<string | null>(null);
  const [formOpen, setFormOpen] = React.useState(false);
  const [editing, setEditing] = React.useState<NumberRange | null>(null);
  const [confirmingDelete, setConfirmingDelete] = React.useState(false);

  const listQ = useQuery({
    queryKey: ['number-ranges', orgId],
    queryFn: async () =>
      unwrapListResponse(
        await apiClient<ListEnvelope<NumberRange> | NumberRange[]>('/number-ranges', {
          query: buildSearchParams({ page: 1, size: 100 }),
        })
      ).items,
    enabled: Boolean(orgId),
  });
  const items = listQ.data ?? [];
  const selected = manageId ? items.find((r) => r.id === manageId) ?? null : null;

  const saveMutation = useMutation({
    mutationFn: async (payload: NumberRangePayload & { rowVersion?: number }) => {
      const { rowVersion, ...body } = payload;
      return apiClient<NumberRange>(rowVersion ? `/number-ranges/${editing?.id}` : '/number-ranges', {
        method: rowVersion ? 'PUT' : 'POST',
        ifMatch: rowVersion ? String(rowVersion) : undefined,
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify(body),
      });
    },
    onSuccess: (saved) => {
      toast.success(`Number range ${saved.objectCode} tersimpan.`);
      setFormOpen(false);
      setEditing(null);
      void queryClient.invalidateQueries({ queryKey: ['number-ranges'] });
    },
    onError: (err) => showApiError(err, 'Gagal menyimpan number range.'),
  });

  const deleteMutation = useMutation({
    mutationFn: (range: NumberRange) =>
      apiClient(`/number-ranges/${range.id}`, {
        method: 'DELETE',
        ifMatch: String(range.rowVersion),
      }),
    onSuccess: () => {
      toast.success('Number range dihapus.');
      setConfirmingDelete(false);
      setManageId(null);
      void queryClient.invalidateQueries({ queryKey: ['number-ranges'] });
    },
    onError: (err) => showApiError(err, 'Gagal menghapus number range.'),
  });

  const columns: ColumnDef<NumberRange>[] = [
    { header: 'Kode Objek', accessorKey: 'objectCode', width: '140px', className: 'font-mono font-semibold' },
    { header: 'Nama', accessorKey: 'name', width: '190px' },
    { header: 'Pola Nomor', width: '170px', cell: (row) => <span className="font-mono text-xs">{formatPattern(row)}</span> },
    {
      header: 'Interval',
      width: '90px',
      align: 'right',
      className: 'font-mono tabular-nums',
      cell: (row) => row.intervals.length,
    },
    {
      header: 'Status',
      width: '100px',
      cell: (row) => (
        <StatusBadge status={row.isActive ? 'ACTIVE' : 'INACTIVE'} label={row.isActive ? 'Aktif' : 'Nonaktif'} />
      ),
    },
    {
      header: 'Aksi',
      width: '100px',
      cell: (row) => (
        <Button
          size="sm"
          variant="outline"
          className="min-h-11 sm:min-h-0"
          aria-label={`Kelola number range ${row.objectCode}`}
          onClick={() => {
            setConfirmingDelete(false);
            setManageId(row.id);
          }}
        >
          Kelola
        </Button>
      ),
    },
  ];

  return (
    <div className="space-y-5">
      <PageHeader
        breadcrumbs={[{ label: 'Platform' }, { label: isId ? 'Rentang Nomor' : 'Number Ranges' }]}
        title={isId ? 'Manajemen Rentang Nomor Dokumen' : 'Document Number Range Management'}
        moduleCode="SVC-033"
        subtitle={
          isId
            ? 'Konfigurasi format nomor dokumen per Company Code dan tahun fiskal, termasuk pengambilan nomor berikutnya secara atomik.'
            : 'Configure document number formats per Company Code and fiscal year, including atomic next-number allocation.'
        }
        actions={
          canWrite ? (
            <Button
              variant="primary"
              size="md"
              className="min-h-11 sm:min-h-0"
              leftIcon={<Plus className="h-4 w-4" />}
              onClick={() => {
                setEditing(null);
                setFormOpen(true);
              }}
            >
              Tambah Number Range
            </Button>
          ) : undefined
        }
      />

      <VirtualizedTable
        data={items}
        columns={columns}
        isLoading={listQ.isLoading}
        isFetching={listQ.isFetching}
        error={listQ.error}
        onRetry={() => void listQ.refetch()}
        tableHeight={420}
        tableKey="number-ranges"
        emptyTitle="Belum ada number range"
        emptyDescription="Tambahkan number range dengan minimal satu interval agar nomor dokumen dapat diterbitkan per Company Code dan tahun fiskal."
      />

      <AppDialog
        open={Boolean(selected)}
        onOpenChange={(open) => {
          if (!open) {
            setManageId(null);
            setConfirmingDelete(false);
          }
        }}
        title={selected ? `Kelola Number Range ${selected.objectCode}` : 'Kelola Number Range'}
        description={selected?.name}
        size="xl"
        footer={
          confirmingDelete && selected && canWrite ? (
            <>
              <Button variant="outline" size="md" className="min-h-11 sm:min-h-0" onClick={() => setConfirmingDelete(false)}>
                Batal
              </Button>
              <Button
                variant="danger"
                size="md"
                className="min-h-11 sm:min-h-0"
                isLoading={deleteMutation.isPending}
                onClick={() => deleteMutation.mutate(selected)}
              >
                Hapus Number Range
              </Button>
            </>
          ) : (
            <Button variant="outline" size="md" className="min-h-11 sm:min-h-0" onClick={() => setManageId(null)}>
              Tutup
            </Button>
          )
        }
      >
        {selected ? (
          <NumberRangeManageBody
            key={selected.id}
            range={selected}
            canWrite={canWrite}
            confirmingDelete={confirmingDelete}
            onRequestDelete={() => setConfirmingDelete(true)}
            onEdit={() => {
              setManageId(null);
              setEditing(selected);
              setFormOpen(true);
            }}
            onChanged={() => void queryClient.invalidateQueries({ queryKey: ['number-ranges'] })}
          />
        ) : null}
      </AppDialog>

      {formOpen ? (
        <NumberRangeFormDialog
          editing={editing}
          defaultCompanyCode={activeOrg?.code ?? ''}
          isPending={saveMutation.isPending}
          onClose={() => {
            setFormOpen(false);
            setEditing(null);
          }}
          onSubmit={(payload) =>
            saveMutation.mutate({
              ...payload,
              rowVersion: editing ? editing.rowVersion : undefined,
            })
          }
        />
      ) : null}
    </div>
  );
}

function NumberRangeManageBody({
  range,
  canWrite,
  confirmingDelete,
  onRequestDelete,
  onEdit,
  onChanged,
}: {
  range: NumberRange;
  canWrite: boolean;
  confirmingDelete: boolean;
  onRequestDelete: () => void;
  onEdit: () => void;
  onChanged: () => void;
}) {
  const [intervalId, setIntervalId] = React.useState(() => range.intervals[0]?.id ?? '');
  const [result, setResult] = React.useState<NextNumberResult | null>(null);
  const selectedInterval = range.intervals.find((iv) => iv.id === intervalId) ?? range.intervals[0];

  const nextMutation = useMutation({
    mutationFn: async (iv: NumberRangeInterval) =>
      apiClient<NextNumberResult>(`/number-ranges/${range.id}/next`, {
        method: 'POST',
        ifMatch: String(range.rowVersion),
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify({ companyCode: iv.companyCode, fiscalYear: iv.fiscalYear }),
      }),
    onSuccess: (res) => {
      setResult(res);
      toast.success(`Nomor berikutnya terbit: ${res.formattedNumber}`);
      onChanged();
    },
    onError: (err) => showApiError(err, 'Gagal mengambil nomor berikutnya.'),
  });

  const intervalOptions = range.intervals.map((iv) => ({
    value: iv.id,
    label: `${iv.companyCode || 'Tanpa kode'} / ${iv.fiscalYear} (${formatIntervalRange(iv)})`,
  }));

  return (
    <div className="space-y-4">
      <dl className="grid grid-cols-1 gap-2 rounded border border-border bg-surface-alt p-3 text-xs sm:grid-cols-2">
        {[
          ['Kode Objek', range.objectCode],
          ['Nama', range.name],
          ['Deskripsi', range.description || '-'],
          ['Prefix', range.prefix || '-'],
          ['Suffix', range.suffix || '-'],
          ['Padding', `${range.padding} digit`],
          ['Pola Nomor', formatPattern(range)],
          ['Status', range.isActive ? 'Aktif' : 'Nonaktif'],
        ].map(([label, value]) => (
          <div key={label} className="min-w-0">
            <dt className="text-ink-muted">{label}</dt>
            <dd className="mt-0.5 break-words font-medium text-ink">{value}</dd>
          </div>
        ))}
      </dl>

      <div className="space-y-2">
        <h3 className="text-xs font-semibold text-ink">Interval Aktif</h3>
        {range.intervals.length === 0 ? (
          <p className="text-xs text-ink-muted">
            Number range ini belum memiliki interval. Ubah data untuk menambahkan interval melalui pembuatan number range baru.
          </p>
        ) : (
          <ul className="divide-y divide-border-subtle rounded border border-border">
            {range.intervals.map((iv) => (
              <li key={iv.id} className="flex flex-col gap-1 px-3 py-2 text-xs sm:flex-row sm:items-center sm:justify-between">
                <span className="font-mono font-semibold">
                  {iv.companyCode || 'Tanpa kode'} / {iv.fiscalYear}
                </span>
                <span className="text-ink-muted">
                  Rentang {formatIntervalRange(iv)} - terakhir dipakai {iv.currentNumber} - {iv.isActive ? 'Aktif' : 'Nonaktif'}
                </span>
              </li>
            ))}
          </ul>
        )}
      </div>

      {canWrite ? (
        confirmingDelete ? (
          <p role="alert" className="rounded border border-bad-border bg-bad-soft px-3 py-2 text-xs text-ink">
            Hapus number range {range.objectCode}? Semua interval dan nomor terakhir yang tercatat pada range ini ikut terhapus.
          </p>
        ) : (
          <div className="space-y-3 rounded border border-border bg-surface-alt p-3">
            <div className="space-y-2">
              <h3 className="text-xs font-semibold text-ink">Ambil Nomor Berikutnya</h3>
              {range.intervals.length === 0 ? (
                <p className="text-xs text-ink-muted">Interval belum tersedia sehingga nomor belum dapat diterbitkan.</p>
              ) : (
                <div className="flex flex-col gap-2 sm:flex-row sm:items-end">
                  <FormField label="Interval" htmlFor="nr-next-interval" className="flex-1">
                    <Select
                      id="nr-next-interval"
                      value={selectedInterval?.id || undefined}
                      onValueChange={setIntervalId}
                      options={intervalOptions}
                      placeholder="Pilih interval"
                    />
                  </FormField>
                  <Button
                    variant="primary"
                    size="md"
                    className="min-h-11 w-full sm:min-h-0 sm:w-auto"
                    isLoading={nextMutation.isPending}
                    disabled={!selectedInterval || !range.isActive || !selectedInterval.isActive}
                    onClick={() => selectedInterval && nextMutation.mutate(selectedInterval)}
                  >
                    Ambil Nomor
                  </Button>
                </div>
              )}
              {selectedInterval && (!range.isActive || !selectedInterval.isActive) ? (
                <p className="text-xs text-ink-muted">Number range atau interval yang dipilih berstatus nonaktif.</p>
              ) : null}
              {result ? (
                <div role="status" className="rounded border border-ok-border bg-ok-soft px-3 py-2 text-xs text-ink">
                  <p className="font-semibold">Nomor terbit: {result.formattedNumber}</p>
                  <p className="mt-0.5 text-ink-2">
                    {result.objectCode} - {result.companyCode || 'Tanpa kode'} / {result.fiscalYear} - nilai {result.number}
                  </p>
                </div>
              ) : null}
            </div>

            <div className="flex flex-col gap-2 border-t border-border pt-3 sm:flex-row">
              <Button
                variant="outline"
                size="md"
                className="min-h-11 w-full sm:min-h-0"
                onClick={onEdit}
              >
                Ubah Number Range
              </Button>
              <Button
                variant="danger-soft"
                size="md"
                className="min-h-11 w-full sm:min-h-0"
                onClick={onRequestDelete}
              >
                Hapus Number Range
              </Button>
            </div>
          </div>
        )
      ) : (
        <p className="text-xs text-ink-muted">Akun Anda hanya memiliki izin baca untuk number range.</p>
      )}
    </div>
  );
}

interface IntervalPayload {
  companyCode: string;
  fiscalYear: number;
  numberFrom: number;
  numberTo: number;
  isActive: boolean;
}

interface NumberRangePayload {
  objectCode: string;
  name: string;
  description: string;
  prefix: string;
  suffix: string;
  padding: number;
  isActive: boolean;
  intervals?: IntervalPayload[];
}

function NumberRangeFormDialog({
  editing,
  defaultCompanyCode,
  isPending,
  onClose,
  onSubmit,
}: {
  editing: NumberRange | null;
  defaultCompanyCode: string;
  isPending: boolean;
  onClose: () => void;
  onSubmit: (payload: NumberRangePayload) => void;
}) {
  const currentYear = new Date().getFullYear();
  const [form, setForm] = React.useState(() => ({
    objectCode: editing?.objectCode ?? '',
    name: editing?.name ?? '',
    description: editing?.description ?? '',
    prefix: editing?.prefix ?? '',
    suffix: editing?.suffix ?? '',
    padding: String(editing?.padding ?? 6),
    isActive: editing?.isActive ?? true,
    companyCode: defaultCompanyCode,
    fiscalYear: String(currentYear),
    numberFrom: '1',
    numberTo: '999999',
  }));
  const [error, setError] = React.useState<string | null>(null);

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!form.objectCode.trim()) {
      setError('Kode objek wajib diisi.');
      return;
    }
    if (!form.name.trim()) {
      setError('Nama number range wajib diisi.');
      return;
    }
    const padding = Number(form.padding);
    if (!Number.isInteger(padding) || padding < 0 || padding > 20) {
      setError('Padding harus bilangan bulat antara 0 dan 20.');
      return;
    }
    let intervals: IntervalPayload[] | undefined;
    if (!editing) {
      const fiscalYear = Number(form.fiscalYear);
      const numberFrom = Number(form.numberFrom);
      const numberTo = Number(form.numberTo);
      if (!Number.isInteger(fiscalYear) || fiscalYear < 0) {
        setError('Tahun fiskal harus bilangan bulat 0 atau lebih.');
        return;
      }
      if (!Number.isInteger(numberFrom) || numberFrom <= 0) {
        setError('Nomor awal harus bilangan bulat lebih dari 0.');
        return;
      }
      if (!Number.isInteger(numberTo) || numberTo < numberFrom) {
        setError('Nomor akhir harus bilangan bulat lebih besar atau sama dengan nomor awal.');
        return;
      }
      if (form.companyCode.trim().length > 20) {
        setError('Company Code maksimal 20 karakter.');
        return;
      }
      intervals = [
        {
          companyCode: form.companyCode.trim(),
          fiscalYear,
          numberFrom,
          numberTo,
          isActive: true,
        },
      ];
    }
    setError(null);
    onSubmit({
      objectCode: form.objectCode.trim(),
      name: form.name.trim(),
      description: form.description.trim(),
      prefix: form.prefix.trim(),
      suffix: form.suffix.trim(),
      padding,
      isActive: form.isActive,
      intervals,
    });
  };

  return (
    <AppDialog
      open
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title={editing ? `Ubah Number Range ${editing.objectCode}` : 'Tambah Number Range'}
      description={
        editing
          ? 'Perubahan berlaku untuk pemakaian nomor berikutnya. Interval yang sudah ada tidak diubah dari dialog ini.'
          : 'Number range baru memerlukan minimal satu interval Company Code dan tahun fiskal.'
      }
      size="xl"
      footer={
        <>
          <Button variant="outline" size="md" className="min-h-11 sm:min-h-0" onClick={onClose}>
            Batal
          </Button>
          <Button
            variant="primary"
            size="md"
            type="submit"
            form="number-range-form"
            className="min-h-11 sm:min-h-0"
            isLoading={isPending}
          >
            Simpan Number Range
          </Button>
        </>
      }
    >
      <form id="number-range-form" className="grid grid-cols-1 gap-3 sm:grid-cols-2" onSubmit={handleSubmit}>
        <FormField label="Kode Objek" htmlFor="nr-code" required>
          <Input
            id="nr-code"
            value={form.objectCode}
            onChange={(e) => setForm({ ...form, objectCode: e.target.value })}
            placeholder="FI_INVOICE"
            className="font-mono"
            maxLength={60}
          />
        </FormField>
        <FormField label="Nama" htmlFor="nr-name" required>
          <Input
            id="nr-name"
            value={form.name}
            onChange={(e) => setForm({ ...form, name: e.target.value })}
            placeholder="Nomor Faktur Penjualan"
            maxLength={200}
          />
        </FormField>
        <FormField label="Deskripsi" htmlFor="nr-desc" className="sm:col-span-2">
          <Textarea
            id="nr-desc"
            value={form.description}
            onChange={(e) => setForm({ ...form, description: e.target.value })}
            rows={2}
            placeholder="Keterangan pemakaian number range."
          />
        </FormField>
        <FormField label="Prefix" htmlFor="nr-prefix">
          <Input
            id="nr-prefix"
            value={form.prefix}
            onChange={(e) => setForm({ ...form, prefix: e.target.value })}
            placeholder="INV-"
            className="font-mono"
            maxLength={30}
          />
        </FormField>
        <FormField label="Suffix" htmlFor="nr-suffix">
          <Input
            id="nr-suffix"
            value={form.suffix}
            onChange={(e) => setForm({ ...form, suffix: e.target.value })}
            placeholder="/2026"
            className="font-mono"
            maxLength={30}
          />
        </FormField>
        <FormField label="Padding" htmlFor="nr-padding" required hint="Jumlah digit angka, 0 sampai 20.">
          <Input
            id="nr-padding"
            type="number"
            min={0}
            max={20}
            value={form.padding}
            onChange={(e) => setForm({ ...form, padding: e.target.value })}
            numeric
          />
        </FormField>
        <FormField label="Status Aktif" htmlFor="nr-active">
          <div className="flex h-[var(--erp-control-h)] items-center gap-2">
            <Switch
              checked={form.isActive}
              onCheckedChange={(v) => setForm({ ...form, isActive: v })}
              label="Status aktif number range"
            />
            <span className="text-xs text-ink-2">{form.isActive ? 'Aktif' : 'Nonaktif'}</span>
          </div>
        </FormField>

        {!editing ? (
          <div className="grid grid-cols-1 gap-3 border-t border-border pt-3 sm:col-span-2 sm:grid-cols-2">
            <div className="sm:col-span-2">
              <h3 className="text-xs font-semibold text-ink">Interval Pertama</h3>
              <p className="mt-0.5 text-xs text-ink-muted">Nomor berikutnya dimulai dari nomor awal.</p>
            </div>
            <FormField label="Company Code" htmlFor="nr-company" hint="Opsional. Maksimal 20 karakter.">
              <Input
                id="nr-company"
                value={form.companyCode}
                onChange={(e) => setForm({ ...form, companyCode: e.target.value })}
                placeholder="HLD-01"
                maxLength={20}
              />
            </FormField>
            <FormField label="Tahun Fiskal" htmlFor="nr-year" required>
              <Input
                id="nr-year"
                type="number"
                min={0}
                value={form.fiscalYear}
                onChange={(e) => setForm({ ...form, fiscalYear: e.target.value })}
                numeric
              />
            </FormField>
            <FormField label="Nomor Awal" htmlFor="nr-from" required>
              <Input
                id="nr-from"
                type="number"
                min={1}
                value={form.numberFrom}
                onChange={(e) => setForm({ ...form, numberFrom: e.target.value })}
                numeric
              />
            </FormField>
            <FormField label="Nomor Akhir" htmlFor="nr-to" required>
              <Input
                id="nr-to"
                type="number"
                min={1}
                value={form.numberTo}
                onChange={(e) => setForm({ ...form, numberTo: e.target.value })}
                numeric
              />
            </FormField>
          </div>
        ) : null}
      </form>
      {error ? (
        <p role="alert" className="mt-3 text-xs font-medium text-bad">
          {error}
        </p>
      ) : null}
    </AppDialog>
  );
}
