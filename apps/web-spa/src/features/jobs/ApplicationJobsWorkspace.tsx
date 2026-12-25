import * as React from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  CalendarClock,
  Play,
  Plus,
  RefreshCw,
  ScrollText,
  Square,
  XCircle,
} from 'lucide-react';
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
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../../components/ui/Tabs';
import { Textarea } from '../../components/ui/Textarea';
import { apiClient, unwrapListResponse } from '../../lib/api';
import { formatDateTime } from '../../lib/decimal';
import { buildSearchParams, showApiError } from '../../lib/feature-utils';
import { hasUserPermission } from '../../lib/permissions';
import { useAuthStore } from '../../store/auth-store';
import { useUiStore } from '../../store/ui-store';
import type { ListEnvelope } from '../../types';

interface JobSchedule {
  id: string;
  jobDefinitionId: string;
  cronExpression: string;
  timeZone: string;
  nextRunAt?: string | null;
  lastRunAt?: string | null;
  isActive: boolean;
  rowVersion: number;
}

interface JobDefinition {
  id: string;
  code: string;
  name: string;
  jobType: string;
  description?: string | null;
  parametersSchema: Record<string, unknown>;
  isActive: boolean;
  rowVersion: number;
  schedule?: JobSchedule | null;
}

interface JobRun {
  id: string;
  jobDefinitionId: string;
  runNo: string;
  status: string;
  triggerMode: string;
  parameters: Record<string, unknown>;
  resultSummary?: unknown;
  errorMessage?: string | null;
  startedAt?: string | null;
  finishedAt?: string | null;
  rowVersion: number;
}

interface JobRunLog {
  id: string;
  jobRunId: string;
  level: string;
  message: string;
  loggedAt: string;
}

const TRIGGER_MODE_OPTIONS = [
  { value: 'Manual', label: 'Manual' },
  { value: 'Scheduled', label: 'Scheduled' },
];

const RUN_STATUS_OPTIONS = [
  { value: 'ALL', label: 'Semua status' },
  { value: 'Scheduled', label: 'Scheduled' },
  { value: 'Running', label: 'Running' },
  { value: 'Completed', label: 'Completed' },
  { value: 'Failed', label: 'Failed' },
  { value: 'Cancelled', label: 'Cancelled' },
];

function toneForRunStatus(status: string): 'neutral' | 'success' | 'warning' | 'danger' | 'info' {
  switch (status) {
    case 'Running':
      return 'info';
    case 'Completed':
      return 'success';
    case 'Failed':
      return 'danger';
    case 'Cancelled':
      return 'neutral';
    default:
      return 'warning';
  }
}

function formatSummary(value: unknown): string {
  if (value === null || value === undefined) return '-';
  if (typeof value === 'string') return value;
  try {
    return JSON.stringify(value);
  } catch {
    return String(value);
  }
}

export function ApplicationJobsWorkspace() {
  const activeOrg = useAuthStore((s) => s.activeOrg);
  return (
    <DomainErrorBoundary resetKey={activeOrg?.id}>
      <ApplicationJobsWorkspaceInner />
    </DomainErrorBoundary>
  );
}

function ApplicationJobsWorkspaceInner() {
  const { user, activeOrg, isDemoSession } = useAuthStore();
  const locale = useUiStore((s) => s.locale);
  const orgId = activeOrg?.id;
  const isId = locale === 'id';
  const canWrite = hasUserPermission(user, ['job:write']) && !isDemoSession;

  const [tab, setTab] = React.useState('definitions');
  const definitionsQ = useQuery({
    queryKey: ['job-definitions', orgId],
    queryFn: async () =>
      unwrapListResponse(
        await apiClient<ListEnvelope<JobDefinition> | JobDefinition[]>('/job-definitions', {
          query: buildSearchParams({ page: 1, size: 100 }),
        })
      ).items,
    enabled: Boolean(orgId),
  });
  const runsQ = useQuery({
    queryKey: ['job-runs', orgId, 'ALL'],
    queryFn: async () =>
      unwrapListResponse(
        await apiClient<ListEnvelope<JobRun> | JobRun[]>('/job-runs', {
          query: buildSearchParams({ page: 1, size: 100 }),
        })
      ).items,
    enabled: Boolean(orgId),
  });

  return (
    <div className="space-y-5">
      <PageHeader
        breadcrumbs={[{ label: 'Platform' }, { label: isId ? 'Job Aplikasi' : 'Application Jobs' }]}
        title={isId ? 'Penjadwalan & Monitoring Job Aplikasi' : 'Application Jobs & Run Monitoring'}
        moduleCode="SVC-033"
        subtitle={
          isId
            ? 'Definisi batch job, jadwal cron, serta riwayat eksekusi dengan kendali picu, selesai, gagal, dan batal.'
            : 'Batch job definitions, cron schedules, and execution history with trigger, complete, fail, and cancel controls.'
        }
      />

      <Tabs value={tab} onValueChange={setTab}>
        <TabsList>
          <TabsTrigger value="definitions">
            <CalendarClock className="mr-1.5 h-3.5 w-3.5" aria-hidden="true" />
            Definisi Job ({definitionsQ.data?.length ?? 0})
          </TabsTrigger>
          <TabsTrigger value="runs">
            <ScrollText className="mr-1.5 h-3.5 w-3.5" aria-hidden="true" />
            Riwayat Run ({runsQ.data?.length ?? 0})
          </TabsTrigger>
        </TabsList>

        <TabsContent value="definitions">
          <DefinitionsTab orgId={orgId} canWrite={canWrite} locale={locale} />
        </TabsContent>
        <TabsContent value="runs">
          <RunsTab orgId={orgId} canWrite={canWrite} locale={locale} />
        </TabsContent>
      </Tabs>
    </div>
  );
}

function DefinitionsTab({
  orgId,
  canWrite,
  locale,
}: {
  orgId?: string;
  canWrite: boolean;
  locale: 'id' | 'en';
}) {
  const queryClient = useQueryClient();
  const [manageId, setManageId] = React.useState<string | null>(null);
  const [formOpen, setFormOpen] = React.useState(false);
  const [editing, setEditing] = React.useState<JobDefinition | null>(null);
  const [confirmingDelete, setConfirmingDelete] = React.useState(false);

  const listQ = useQuery({
    queryKey: ['job-definitions', orgId],
    queryFn: async () =>
      unwrapListResponse(
        await apiClient<ListEnvelope<JobDefinition> | JobDefinition[]>('/job-definitions', {
          query: buildSearchParams({ page: 1, size: 100 }),
        })
      ).items,
    enabled: Boolean(orgId),
  });
  const items = listQ.data ?? [];
  const selected = manageId ? items.find((d) => d.id === manageId) ?? null : null;

  const saveMutation = useMutation({
    mutationFn: async (payload: DefinitionPayload & { rowVersion?: number }) => {
      const { rowVersion, ...body } = payload;
      return apiClient<JobDefinition>(rowVersion ? `/job-definitions/${editing?.id}` : '/job-definitions', {
        method: rowVersion ? 'PUT' : 'POST',
        ifMatch: rowVersion ? String(rowVersion) : undefined,
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify(body),
      });
    },
    onSuccess: (saved) => {
      toast.success(`Definisi job ${saved.code} tersimpan.`);
      setFormOpen(false);
      setEditing(null);
      void queryClient.invalidateQueries({ queryKey: ['job-definitions'] });
    },
    onError: (err) => showApiError(err, 'Gagal menyimpan definisi job.'),
  });

  const deleteMutation = useMutation({
    mutationFn: (def: JobDefinition) =>
      apiClient(`/job-definitions/${def.id}`, {
        method: 'DELETE',
        ifMatch: String(def.rowVersion),
      }),
    onSuccess: () => {
      toast.success('Definisi job dihapus.');
      setConfirmingDelete(false);
      setManageId(null);
      void queryClient.invalidateQueries({ queryKey: ['job-definitions'] });
    },
    onError: (err) => showApiError(err, 'Gagal menghapus definisi job.'),
  });

  const columns: ColumnDef<JobDefinition>[] = [
    { header: 'Kode', accessorKey: 'code', width: '140px', className: 'font-mono font-semibold' },
    { header: 'Nama Job', accessorKey: 'name', width: '200px' },
    { header: 'Tipe', accessorKey: 'jobType', width: '130px', className: 'font-mono text-xs' },
    {
      header: 'Jadwal',
      width: '190px',
      cell: (row) =>
        row.schedule ? (
          <span className="font-mono text-xs">
            {row.schedule.cronExpression} ({row.schedule.timeZone})
          </span>
        ) : (
          <span className="text-ink-muted">Tanpa jadwal</span>
        ),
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
          aria-label={`Kelola definisi ${row.code}`}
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
    <>
      <VirtualizedTable
        data={items}
        columns={columns}
        isLoading={listQ.isLoading}
        isFetching={listQ.isFetching}
        error={listQ.error}
        onRetry={() => void listQ.refetch()}
        tableHeight={360}
        tableKey="job-definitions"
        emptyTitle="Belum ada definisi job"
        emptyDescription="Tambahkan definisi batch job agar run dapat dijadwalkan dan dipantau dari satu tempat."
        toolbar={{
          actions: canWrite ? (
            <Button
              size="md"
              variant="primary"
              className="min-h-11 sm:min-h-0"
              leftIcon={<Plus className="h-4 w-4" />}
              onClick={() => {
                setEditing(null);
                setFormOpen(true);
              }}
            >
              Tambah Definisi
            </Button>
          ) : undefined,
        }}
      />

      <AppDialog
        open={Boolean(selected)}
        onOpenChange={(open) => {
          if (!open) {
            setManageId(null);
            setConfirmingDelete(false);
          }
        }}
        title={selected ? `Kelola Definisi ${selected.code}` : 'Kelola Definisi'}
        description={selected?.name}
        size="lg"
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
                Hapus Definisi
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
          <div className="space-y-4">
            <DetailGrid
              entries={[
                ['Kode', selected.code],
                ['Nama', selected.name],
                ['Tipe Job', selected.jobType],
                ['Deskripsi', selected.description || '-'],
                ['Status', selected.isActive ? 'Aktif' : 'Nonaktif'],
                ['Cron', selected.schedule?.cronExpression || 'Tanpa jadwal'],
                ['Zona Waktu', selected.schedule?.timeZone || '-'],
                ['Jadwal Berikutnya', selected.schedule?.nextRunAt ? formatDateTime(selected.schedule.nextRunAt, locale) : '-'],
                ['Skema Parameter', formatSummary(selected.parametersSchema)],
              ]}
            />
            {canWrite ? (
              confirmingDelete ? (
                <p role="alert" className="rounded border border-bad-border bg-bad-soft px-3 py-2 text-xs text-ink">
                  Hapus definisi job {selected.code}? Riwayat run yang sudah tercatat tetap tersimpan, tetapi jadwal baru tidak dapat dibuat lagi.
                </p>
              ) : (
                <div className="flex flex-col gap-2 sm:flex-row">
                  <Button
                    variant="outline"
                    size="md"
                    className="min-h-11 w-full sm:min-h-0"
                    onClick={() => {
                      setManageId(null);
                      setEditing(selected);
                      setFormOpen(true);
                    }}
                  >
                    Ubah Definisi
                  </Button>
                  <Button
                    variant="danger-soft"
                    size="md"
                    className="min-h-11 w-full sm:min-h-0"
                    onClick={() => setConfirmingDelete(true)}
                  >
                    Hapus Definisi
                  </Button>
                </div>
              )
            ) : (
              <p className="text-xs text-ink-muted">Akun Anda hanya memiliki izin baca untuk definisi job.</p>
            )}
          </div>
        ) : null}
      </AppDialog>

      {formOpen ? (
        <DefinitionFormDialog
          editing={editing}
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
    </>
  );
}

interface DefinitionPayload {
  code: string;
  name: string;
  jobType: string;
  description: string;
  parametersSchema: Record<string, unknown>;
  isActive: boolean;
  schedule?: {
    cronExpression: string;
    timeZone: string;
    nextRunAt?: string;
    isActive: boolean;
  };
}

function DefinitionFormDialog({
  editing,
  isPending,
  onClose,
  onSubmit,
}: {
  editing: JobDefinition | null;
  isPending: boolean;
  onClose: () => void;
  onSubmit: (payload: DefinitionPayload) => void;
}) {
  const [form, setForm] = React.useState(() => ({
    code: editing?.code ?? '',
    name: editing?.name ?? '',
    jobType: editing?.jobType ?? '',
    description: editing?.description ?? '',
    schemaText: JSON.stringify(editing?.parametersSchema ?? {}, null, 2),
    isActive: editing?.isActive ?? true,
    scheduleEnabled: Boolean(editing?.schedule),
    cronExpression: editing?.schedule?.cronExpression ?? '',
    timeZone: editing?.schedule?.timeZone ?? 'UTC',
    nextRunAtLocal: '',
  }));
  const [error, setError] = React.useState<string | null>(null);

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!form.code.trim()) {
      setError('Kode definisi wajib diisi.');
      return;
    }
    if (!form.name.trim()) {
      setError('Nama job wajib diisi.');
      return;
    }
    if (!form.jobType.trim()) {
      setError('Tipe job wajib diisi.');
      return;
    }
    let schema: unknown;
    try {
      schema = JSON.parse(form.schemaText || '{}');
    } catch {
      setError('Skema parameter harus berupa objek JSON yang valid.');
      return;
    }
    if (!schema || typeof schema !== 'object' || Array.isArray(schema)) {
      setError('Skema parameter harus berupa objek JSON.');
      return;
    }
    if (form.scheduleEnabled && !form.cronExpression.trim()) {
      setError('Ekspresi cron wajib diisi saat jadwal diaktifkan.');
      return;
    }
    let nextRunAt: string | undefined;
    if (form.scheduleEnabled && form.nextRunAtLocal) {
      const parsed = new Date(form.nextRunAtLocal);
      if (Number.isNaN(parsed.getTime())) {
        setError('Jadwal berikutnya tidak valid.');
        return;
      }
      nextRunAt = parsed.toISOString();
    }
    setError(null);
    onSubmit({
      code: form.code.trim(),
      name: form.name.trim(),
      jobType: form.jobType.trim(),
      description: form.description.trim(),
      parametersSchema: schema as Record<string, unknown>,
      isActive: form.isActive,
      schedule: form.scheduleEnabled
        ? {
            cronExpression: form.cronExpression.trim(),
            timeZone: form.timeZone.trim() || 'UTC',
            nextRunAt,
            isActive: true,
          }
        : undefined,
    });
  };

  return (
    <AppDialog
      open
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title={editing ? `Ubah Definisi ${editing.code}` : 'Tambah Definisi Job'}
      description="Jadwal cron bersifat opsional. Tanpa jadwal, run dibuat manual dari tab Riwayat Run."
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
            form="job-definition-form"
            className="min-h-11 sm:min-h-0"
            isLoading={isPending}
          >
            Simpan Definisi
          </Button>
        </>
      }
    >
      <form id="job-definition-form" className="grid grid-cols-1 gap-3 sm:grid-cols-2" onSubmit={handleSubmit}>
        <FormField label="Kode Definisi" htmlFor="def-code" required>
          <Input
            id="def-code"
            value={form.code}
            onChange={(e) => setForm({ ...form, code: e.target.value })}
            placeholder="DEPRECIATION-MONTHLY"
            maxLength={60}
          />
        </FormField>
        <FormField label="Nama Job" htmlFor="def-name" required>
          <Input
            id="def-name"
            value={form.name}
            onChange={(e) => setForm({ ...form, name: e.target.value })}
            placeholder="Penyusutan Aset Bulanan"
            maxLength={200}
          />
        </FormField>
        <FormField label="Tipe Job" htmlFor="def-type" required hint="Contoh: MRP, DEPRECIATION, FX_REVALUATION, DUNNING, PAYMENT_RUN.">
          <Input
            id="def-type"
            list="job-type-suggestions"
            value={form.jobType}
            onChange={(e) => setForm({ ...form, jobType: e.target.value })}
            placeholder="DEPRECIATION"
            maxLength={60}
          />
        </FormField>
        <FormField label="Status Aktif" htmlFor="def-active">
          <div className="flex h-[var(--erp-control-h)] items-center gap-2">
            <Switch
              checked={form.isActive}
              onCheckedChange={(v) => setForm({ ...form, isActive: v })}
              label="Status aktif definisi"
            />
            <span className="text-xs text-ink-2">{form.isActive ? 'Aktif' : 'Nonaktif'}</span>
          </div>
        </FormField>
        <datalist id="job-type-suggestions">
          <option value="MRP" />
          <option value="DEPRECIATION" />
          <option value="FX_REVALUATION" />
          <option value="DUNNING" />
          <option value="PAYMENT_RUN" />
        </datalist>
        <FormField label="Deskripsi" htmlFor="def-desc" className="sm:col-span-2">
          <Textarea
            id="def-desc"
            value={form.description}
            onChange={(e) => setForm({ ...form, description: e.target.value })}
            placeholder="Tujuan dan cakupan eksekusi job."
            rows={2}
          />
        </FormField>
        <FormField label="Skema Parameter" htmlFor="def-schema" className="sm:col-span-2" hint="Objek JSON yang menjelaskan parameter run.">
          <Textarea
            id="def-schema"
            value={form.schemaText}
            onChange={(e) => setForm({ ...form, schemaText: e.target.value })}
            className="font-mono text-xs"
            rows={4}
            spellCheck={false}
          />
        </FormField>
        <FormField label="Aktifkan Jadwal" htmlFor="def-schedule" className="sm:col-span-2">
          <div className="flex h-[var(--erp-control-h)] items-center gap-2">
            <Switch
              checked={form.scheduleEnabled}
              onCheckedChange={(v) => setForm({ ...form, scheduleEnabled: v })}
              label="Aktifkan jadwal cron"
            />
            <span className="text-xs text-ink-2">{form.scheduleEnabled ? 'Jadwal cron aktif' : 'Tanpa jadwal'}</span>
          </div>
        </FormField>
        {form.scheduleEnabled ? (
          <>
            <FormField label="Ekspresi Cron" htmlFor="def-cron" required>
              <Input
                id="def-cron"
                value={form.cronExpression}
                onChange={(e) => setForm({ ...form, cronExpression: e.target.value })}
                placeholder="0 2 1 * *"
                className="font-mono"
                maxLength={100}
              />
            </FormField>
            <FormField label="Zona Waktu" htmlFor="def-tz">
              <Input
                id="def-tz"
                value={form.timeZone}
                onChange={(e) => setForm({ ...form, timeZone: e.target.value })}
                placeholder="Asia/Jakarta"
                maxLength={60}
              />
            </FormField>
            <FormField label="Jadwal Berikutnya" htmlFor="def-next" className="sm:col-span-2" hint="Opsional. Kosongkan bila jadwal berikutnya dihitung sistem.">
              <Input
                id="def-next"
                type="datetime-local"
                value={form.nextRunAtLocal}
                onChange={(e) => setForm({ ...form, nextRunAtLocal: e.target.value })}
              />
            </FormField>
          </>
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

function RunsTab({
  orgId,
  canWrite,
  locale,
}: {
  orgId?: string;
  canWrite: boolean;
  locale: 'id' | 'en';
}) {
  const queryClient = useQueryClient();
  const [status, setStatus] = React.useState('ALL');
  const [manageId, setManageId] = React.useState<string | null>(null);
  const [createOpen, setCreateOpen] = React.useState(false);

  const definitionsQ = useQuery({
    queryKey: ['job-definitions', orgId],
    queryFn: async () =>
      unwrapListResponse(
        await apiClient<ListEnvelope<JobDefinition> | JobDefinition[]>('/job-definitions', {
          query: buildSearchParams({ page: 1, size: 100 }),
        })
      ).items,
    enabled: Boolean(orgId),
  });
  const listQ = useQuery({
    queryKey: ['job-runs', orgId, status],
    queryFn: async () =>
      unwrapListResponse(
        await apiClient<ListEnvelope<JobRun> | JobRun[]>('/job-runs', {
          query: buildSearchParams({
            page: 1,
            size: 100,
            status: status === 'ALL' ? undefined : status,
          }),
        })
      ).items,
    enabled: Boolean(orgId),
  });
  const definitions = definitionsQ.data ?? [];
  const runs = listQ.data ?? [];
  const definitionLabel = (id: string) => {
    const def = definitions.find((d) => d.id === id);
    return def ? `${def.code} (${def.name})` : id;
  };
  const selected = manageId ? runs.find((r) => r.id === manageId) ?? null : null;

  const createMutation = useMutation({
    mutationFn: (payload: RunPayload) =>
      apiClient<JobRun>('/job-runs', {
        method: 'POST',
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify(payload),
      }),
    onSuccess: (created) => {
      toast.success(`Run ${created.runNo} dibuat dengan status ${created.status}.`);
      setCreateOpen(false);
      setManageId(created.id);
      void queryClient.invalidateQueries({ queryKey: ['job-runs'] });
    },
    onError: (err) => showApiError(err, 'Gagal membuat run.'),
  });

  const columns: ColumnDef<JobRun>[] = [
    { header: 'No. Run', accessorKey: 'runNo', width: '160px', className: 'font-mono font-semibold' },
    { header: 'Definisi Job', width: '200px', cell: (row) => definitionLabel(row.jobDefinitionId) },
    { header: 'Pemicu', accessorKey: 'triggerMode', width: '90px' },
    {
      header: 'Status',
      width: '110px',
      cell: (row) => <StatusBadge status={row.status.toUpperCase()} label={row.status} tone={toneForRunStatus(row.status)} />,
    },
    {
      header: 'Mulai',
      width: '150px',
      cell: (row) => (row.startedAt ? formatDateTime(row.startedAt, locale) : '-'),
    },
    {
      header: 'Selesai',
      width: '150px',
      cell: (row) => (row.finishedAt ? formatDateTime(row.finishedAt, locale) : '-'),
    },
    {
      header: 'Aksi',
      width: '100px',
      cell: (row) => (
        <Button
          size="sm"
          variant="outline"
          className="min-h-11 sm:min-h-0"
          aria-label={`Kelola run ${row.runNo}`}
          onClick={() => setManageId(row.id)}
        >
          Kelola
        </Button>
      ),
    },
  ];

  return (
    <>
      <VirtualizedTable
        data={runs}
        columns={columns}
        isLoading={listQ.isLoading}
        isFetching={listQ.isFetching}
        error={listQ.error}
        onRetry={() => void listQ.refetch()}
        tableHeight={360}
        tableKey="job-runs"
        emptyTitle={status === 'ALL' ? 'Belum ada run job' : 'Tidak ada run pada status ini'}
        emptyDescription={
          status === 'ALL'
            ? 'Buat run dari definisi job yang aktif untuk mulai memantau eksekusinya.'
            : 'Pilih status lain atau buat run baru dari definisi job yang aktif.'
        }
        toolbar={{
          filters: (
            <Select
              value={status}
              onValueChange={setStatus}
              options={RUN_STATUS_OPTIONS}
              aria-label="Filter status run"
            />
          ),
          actions: canWrite ? (
            <Button
              size="md"
              variant="primary"
              className="min-h-11 sm:min-h-0"
              leftIcon={<Plus className="h-4 w-4" />}
              onClick={() => setCreateOpen(true)}
            >
              Buat Run
            </Button>
          ) : undefined,
        }}
      />

      {createOpen ? (
        <RunFormDialog
          definitions={definitions}
          isPending={createMutation.isPending}
          onClose={() => setCreateOpen(false)}
          onSubmit={(payload) => createMutation.mutate(payload)}
        />
      ) : null}

      {selected ? (
        <RunManageDialog
          run={selected}
          definitionLabel={definitionLabel(selected.jobDefinitionId)}
          canWrite={canWrite}
          orgId={orgId}
          locale={locale}
          onClose={() => setManageId(null)}
        />
      ) : null}
    </>
  );
}

interface RunPayload {
  jobDefinitionId: string;
  runNo?: string;
  triggerMode: string;
  parameters: Record<string, unknown>;
}

function RunFormDialog({
  definitions,
  isPending,
  onClose,
  onSubmit,
}: {
  definitions: JobDefinition[];
  isPending: boolean;
  onClose: () => void;
  onSubmit: (payload: RunPayload) => void;
}) {
  const firstActive = definitions.find((d) => d.isActive);
  const [form, setForm] = React.useState({
    jobDefinitionId: firstActive?.id ?? '',
    runNo: '',
    triggerMode: 'Manual',
    parametersText: '{}',
  });
  const [error, setError] = React.useState<string | null>(null);

  const definitionOptions = definitions.map((d) => ({
    value: d.id,
    label: `${d.code} (${d.name})${d.isActive ? '' : ' - nonaktif'}`,
    disabled: !d.isActive,
  }));

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!form.jobDefinitionId) {
      setError('Definisi job wajib dipilih. Tambahkan definisi job aktif terlebih dahulu.');
      return;
    }
    let params: unknown;
    try {
      params = JSON.parse(form.parametersText || '{}');
    } catch {
      setError('Parameter harus berupa objek JSON yang valid.');
      return;
    }
    if (!params || typeof params !== 'object' || Array.isArray(params)) {
      setError('Parameter harus berupa objek JSON.');
      return;
    }
    setError(null);
    onSubmit({
      jobDefinitionId: form.jobDefinitionId,
      runNo: form.runNo.trim() || undefined,
      triggerMode: form.triggerMode,
      parameters: params as Record<string, unknown>,
    });
  };

  return (
    <AppDialog
      open
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title="Buat Run Job"
      description="Run baru dibuat berstatus Scheduled lalu dipicu dari dialog kelola run."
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
            form="job-run-form"
            className="min-h-11 sm:min-h-0"
            isLoading={isPending}
            disabled={!firstActive}
          >
            Buat Run
          </Button>
        </>
      }
    >
      {!firstActive ? (
        <p role="alert" className="mb-3 rounded border border-warn-border bg-warn-soft px-3 py-2 text-xs text-ink">
          Belum ada definisi job aktif. Tutup dialog ini dan tambahkan atau aktifkan definisi job terlebih dahulu.
        </p>
      ) : null}
      <form id="job-run-form" className="grid grid-cols-1 gap-3 sm:grid-cols-2" onSubmit={handleSubmit}>
        <FormField label="Definisi Job" htmlFor="run-def" required className="sm:col-span-2">
          <Select
            id="run-def"
            value={form.jobDefinitionId || undefined}
            onValueChange={(v) => setForm({ ...form, jobDefinitionId: v })}
            options={definitionOptions}
            placeholder="Pilih definisi job"
            disabled={definitions.length === 0}
          />
        </FormField>
        <FormField label="Mode Pemicu" htmlFor="run-trigger">
          <Select
            id="run-trigger"
            value={form.triggerMode}
            onValueChange={(v) => setForm({ ...form, triggerMode: v })}
            options={TRIGGER_MODE_OPTIONS}
          />
        </FormField>
        <FormField label="Nomor Run" htmlFor="run-no" hint="Opsional. Kosongkan untuk nomor otomatis.">
          <Input
            id="run-no"
            value={form.runNo}
            onChange={(e) => setForm({ ...form, runNo: e.target.value })}
            placeholder="RUN-2026-001"
            maxLength={60}
          />
        </FormField>
        <FormField label="Parameter" htmlFor="run-params" className="sm:col-span-2" hint="Objek JSON sesuai skema parameter definisi job.">
          <Textarea
            id="run-params"
            value={form.parametersText}
            onChange={(e) => setForm({ ...form, parametersText: e.target.value })}
            className="font-mono text-xs"
            rows={4}
            spellCheck={false}
          />
        </FormField>
      </form>
      {error ? (
        <p role="alert" className="mt-3 text-xs font-medium text-bad">
          {error}
        </p>
      ) : null}
    </AppDialog>
  );
}

function RunManageDialog({
  run,
  definitionLabel,
  canWrite,
  orgId,
  locale,
  onClose,
}: {
  run: JobRun;
  definitionLabel: string;
  canWrite: boolean;
  orgId?: string;
  locale: 'id' | 'en';
  onClose: () => void;
}) {
  const queryClient = useQueryClient();
  const [reason, setReason] = React.useState('');
  const [errorMessage, setErrorMessage] = React.useState('');
  const [summaryText, setSummaryText] = React.useState('{}');
  const [inputError, setInputError] = React.useState<string | null>(null);

  const logsQ = useQuery({
    queryKey: ['job-run-logs', orgId, run.id],
    queryFn: async () =>
      unwrapListResponse(
        await apiClient<ListEnvelope<JobRunLog> | JobRunLog[]>(`/job-runs/${run.id}/logs`, {
          query: buildSearchParams({ page: 1, size: 100 }),
        })
      ).items,
    enabled: Boolean(orgId),
  });

  const actionMutation = useMutation({
    mutationFn: async (action: 'trigger' | 'complete' | 'fail' | 'cancel') => {
      let body: Record<string, unknown> = {};
      if (action === 'complete') {
        const parsed = JSON.parse(summaryText || '{}') as unknown;
        if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
          throw new Error('Ringkasan hasil harus berupa objek JSON.');
        }
        body = { resultSummary: parsed };
      }
      if (action === 'fail') {
        body = { errorMessage: errorMessage.trim() };
      }
      if (action === 'cancel') {
        body = { reason: reason.trim() || undefined };
      }
      return apiClient<JobRun>(`/job-runs/${run.id}/${action}`, {
        method: 'POST',
        ifMatch: String(run.rowVersion),
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify(body),
      });
    },
    onSuccess: (updated, action) => {
      const label =
        action === 'trigger'
          ? 'dipicu dan berjalan'
          : action === 'complete'
            ? 'diselesaikan'
            : action === 'fail'
              ? 'ditandai gagal'
              : 'dibatalkan';
      toast.success(`Run ${updated.runNo} ${label}.`);
      void queryClient.invalidateQueries({ queryKey: ['job-runs'] });
      void queryClient.invalidateQueries({ queryKey: ['job-run-logs', orgId, run.id] });
    },
    onError: (err) => showApiError(err, 'Aksi run gagal.'),
  });

  const submitAction = (action: 'trigger' | 'complete' | 'fail' | 'cancel') => {
    setInputError(null);
    if (action === 'complete') {
      try {
        const parsed = JSON.parse(summaryText || '{}');
        if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
          setInputError('Ringkasan hasil harus berupa objek JSON.');
          return;
        }
      } catch {
        setInputError('Ringkasan hasil harus berupa objek JSON yang valid.');
        return;
      }
    }
    if (action === 'fail' && !errorMessage.trim()) {
      setInputError('Pesan galat wajib diisi untuk menandai run gagal.');
      return;
    }
    actionMutation.mutate(action);
  };

  const canTrigger = run.status === 'Scheduled';
  const canFinish = run.status === 'Running';
  const canCancel = run.status === 'Scheduled' || run.status === 'Running';
  const logs = logsQ.data ?? [];

  return (
    <AppDialog
      open
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title={`Kelola Run ${run.runNo}`}
      description={definitionLabel}
      size="xl"
      footer={
        <Button variant="outline" size="md" className="min-h-11 sm:min-h-0" onClick={onClose}>
          Tutup
        </Button>
      }
    >
      <div className="space-y-4">
        <DetailGrid
          entries={[
            ['Status', run.status],
            ['Definisi Job', definitionLabel],
            ['Mode Pemicu', run.triggerMode],
            ['Mulai', run.startedAt ? formatDateTime(run.startedAt, locale) : '-'],
            ['Selesai', run.finishedAt ? formatDateTime(run.finishedAt, locale) : '-'],
            ['Ringkasan Hasil', formatSummary(run.resultSummary)],
            ['Pesan Galat', run.errorMessage || '-'],
            ['Parameter', formatSummary(run.parameters)],
          ]}
        />

        {canWrite ? (
          canTrigger || canFinish || canCancel ? (
            <div className="space-y-3 rounded border border-border bg-surface-alt p-3">
              {canTrigger ? (
                <Button
                  variant="primary"
                  size="md"
                  className="min-h-11 w-full sm:min-h-0 sm:w-auto"
                  leftIcon={<Play className="h-4 w-4" />}
                  isLoading={actionMutation.isPending && actionMutation.variables === 'trigger'}
                  disabled={actionMutation.isPending}
                  onClick={() => submitAction('trigger')}
                >
                  Picu Jalankan
                </Button>
              ) : null}

              {canFinish ? (
                <div className="grid grid-cols-1 gap-3 md:grid-cols-2">
                  <div className="space-y-2">
                    <FormField label="Ringkasan Hasil" htmlFor="run-summary" hint="Objek JSON hasil eksekusi.">
                      <Textarea
                        id="run-summary"
                        value={summaryText}
                        onChange={(e) => setSummaryText(e.target.value)}
                        className="font-mono text-xs"
                        rows={3}
                        spellCheck={false}
                      />
                    </FormField>
                    <Button
                      variant="success"
                      size="md"
                      className="min-h-11 w-full sm:min-h-0"
                      leftIcon={<Square className="h-4 w-4" />}
                      isLoading={actionMutation.isPending && actionMutation.variables === 'complete'}
                      disabled={actionMutation.isPending}
                      onClick={() => submitAction('complete')}
                    >
                      Selesaikan Run
                    </Button>
                  </div>
                  <div className="space-y-2">
                    <FormField label="Pesan Galat" htmlFor="run-error" required>
                      <Textarea
                        id="run-error"
                        value={errorMessage}
                        onChange={(e) => setErrorMessage(e.target.value)}
                        rows={3}
                        placeholder="Tuliskan penyebab kegagalan."
                      />
                    </FormField>
                    <Button
                      variant="danger-soft"
                      size="md"
                      className="min-h-11 w-full sm:min-h-0"
                      leftIcon={<XCircle className="h-4 w-4" />}
                      isLoading={actionMutation.isPending && actionMutation.variables === 'fail'}
                      disabled={actionMutation.isPending}
                      onClick={() => submitAction('fail')}
                    >
                      Tandai Gagal
                    </Button>
                  </div>
                </div>
              ) : null}

              {canCancel ? (
                <div className="space-y-2 border-t border-border pt-3">
                  <FormField label="Alasan Pembatalan" htmlFor="run-cancel-reason" hint="Opsional.">
                    <Input
                      id="run-cancel-reason"
                      value={reason}
                      onChange={(e) => setReason(e.target.value)}
                      placeholder="Dibatalkan operator"
                    />
                  </FormField>
                  <Button
                    variant="outline"
                    size="md"
                    className="min-h-11 w-full sm:min-h-0 sm:w-auto"
                    leftIcon={<XCircle className="h-4 w-4" />}
                    isLoading={actionMutation.isPending && actionMutation.variables === 'cancel'}
                    disabled={actionMutation.isPending}
                    onClick={() => submitAction('cancel')}
                  >
                    Batalkan Run
                  </Button>
                </div>
              ) : null}

              {inputError ? (
                <p role="alert" className="text-xs font-medium text-bad">
                  {inputError}
                </p>
              ) : null}
            </div>
          ) : (
            <p className="text-xs text-ink-muted">Run ini sudah berstatus akhir dan tidak memiliki aksi lanjutan.</p>
          )
        ) : (
          <p className="text-xs text-ink-muted">Akun Anda hanya memiliki izin baca untuk run job.</p>
        )}

        <div className="space-y-2">
          <div className="flex items-center justify-between gap-2">
            <h3 className="text-xs font-semibold text-ink">Log Eksekusi</h3>
            <Button
              variant="ghost"
              size="sm"
              className="min-h-11 sm:min-h-0"
              leftIcon={<RefreshCw className="h-3.5 w-3.5" />}
              onClick={() => void logsQ.refetch()}
            >
              Muat Ulang
            </Button>
          </div>
          {logsQ.isLoading ? (
            <p className="text-xs text-ink-muted">Memuat log eksekusi...</p>
          ) : logsQ.error ? (
            <p role="alert" className="text-xs text-bad">
              Log eksekusi gagal dimuat. Tutup lalu buka kembali dialog ini untuk mencoba lagi.
            </p>
          ) : logs.length === 0 ? (
            <p className="text-xs text-ink-muted">
              Belum ada log untuk run ini. Log akan muncul setelah job mulai dijalankan.
            </p>
          ) : (
            <ul className="divide-y divide-border-subtle rounded border border-border">
              {logs.map((log) => (
                <li key={log.id} className="space-y-0.5 px-3 py-2 text-xs">
                  <div className="flex items-center justify-between gap-2">
                    <span className="font-mono font-semibold uppercase">{log.level}</span>
                    <span className="text-ink-muted">{formatDateTime(log.loggedAt, locale)}</span>
                  </div>
                  <p className="text-ink-2 break-words">{log.message}</p>
                </li>
              ))}
            </ul>
          )}
        </div>
      </div>
    </AppDialog>
  );
}

function DetailGrid({ entries }: { entries: Array<[string, string]> }) {
  return (
    <dl className="grid grid-cols-1 gap-2 rounded border border-border bg-surface-alt p-3 text-xs sm:grid-cols-2">
      {entries.map(([label, value]) => (
        <div key={label} className="min-w-0">
          <dt className="text-ink-muted">{label}</dt>
          <dd className="mt-0.5 break-words font-medium text-ink">{value}</dd>
        </div>
      ))}
    </dl>
  );
}
