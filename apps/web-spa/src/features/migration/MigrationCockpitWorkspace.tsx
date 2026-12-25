import * as React from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  CheckCircle2,
  FolderKanban,
  Network,
  Play,
  Plus,
  RefreshCw,
  Upload,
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

interface MigrationProject {
  id: string;
  code: string;
  name: string;
  description?: string | null;
  sourceType: string;
  status: string;
  metadata: Record<string, unknown>;
  createdAt?: string;
  updatedAt?: string;
  rowVersion: number;
}

interface MigrationObject {
  id: string;
  projectId: string;
  objectType: string;
  sourceObject?: string | null;
  targetObject: string;
  mappingConfig: {
    requiredFields?: string[] | null;
    uniqueFields?: string[] | null;
  };
  isActive: boolean;
  rowVersion: number;
}

interface StagingBatch {
  id: string;
  projectId: string;
  mappingId: string;
  batchNo: string;
  status: string;
  sourceFormat: string;
  rowCount: number;
  validCount: number;
  errorCount: number;
  warningCount: number;
  summary: Record<string, unknown>;
  uploadedAt: string;
  validatedAt?: string | null;
  simulatedAt?: string | null;
  executedAt?: string | null;
  rowVersion: number;
}

interface StagingError {
  id: string;
  batchId: string;
  rowId?: string | null;
  rowNo: number;
  field?: string | null;
  code: string;
  message: string;
  severity: string;
  createdAt: string;
}

const SOURCE_TYPE_OPTIONS = [
  { value: 'CSV', label: 'CSV' },
  { value: 'JSON', label: 'JSON' },
  { value: 'API', label: 'API' },
];

const PROJECT_STATUS_OPTIONS = [
  { value: 'Draft', label: 'Draft' },
  { value: 'Active', label: 'Active' },
  { value: 'Locked', label: 'Locked' },
  { value: 'Archived', label: 'Archived' },
];

const BATCH_STATUS_FILTER_OPTIONS = [
  { value: 'ALL', label: 'Semua status' },
  { value: 'Uploaded', label: 'Uploaded' },
  { value: 'Validated', label: 'Validated' },
  { value: 'Simulated', label: 'Simulated' },
  { value: 'Executed', label: 'Executed' },
];

const SOURCE_FORMAT_OPTIONS = [
  { value: 'JSON', label: 'JSON' },
  { value: 'CSV', label: 'CSV' },
];

const SEVERITY_OPTIONS = [
  { value: 'ALL', label: 'Semua tingkat' },
  { value: 'Error', label: 'Error' },
  { value: 'Warning', label: 'Warning' },
];

function toneForBatchStatus(status: string): 'neutral' | 'success' | 'warning' | 'danger' | 'info' {
  switch (status) {
    case 'Uploaded':
      return 'info';
    case 'Validated':
      return 'info';
    case 'Simulated':
      return 'warning';
    case 'Executed':
      return 'success';
    default:
      return 'neutral';
  }
}

function toneForProjectStatus(status: string): 'neutral' | 'success' | 'warning' | 'danger' | 'info' {
  switch (status) {
    case 'Active':
      return 'success';
    case 'Locked':
      return 'warning';
    case 'Archived':
      return 'neutral';
    default:
      return 'info';
  }
}

export function MigrationCockpitWorkspace() {
  const activeOrg = useAuthStore((s) => s.activeOrg);
  return (
    <DomainErrorBoundary resetKey={activeOrg?.id}>
      <MigrationCockpitWorkspaceInner />
    </DomainErrorBoundary>
  );
}

function MigrationCockpitWorkspaceInner() {
  const { user, activeOrg, isDemoSession } = useAuthStore();
  const locale = useUiStore((s) => s.locale);
  const orgId = activeOrg?.id;
  const isId = locale === 'id';
  const canWrite = hasUserPermission(user, ['migration:write']) && !isDemoSession;

  const [tab, setTab] = React.useState('projects');
  const projectsQ = useQuery({
    queryKey: ['migration-projects', orgId],
    queryFn: async () =>
      unwrapListResponse(
        await apiClient<ListEnvelope<MigrationProject> | MigrationProject[]>('/migration-projects', {
          query: buildSearchParams({ page: 1, size: 100 }),
        })
      ).items,
    enabled: Boolean(orgId),
  });
  const objectsQ = useQuery({
    queryKey: ['migration-objects', orgId, 'ALL'],
    queryFn: async () =>
      unwrapListResponse(
        await apiClient<ListEnvelope<MigrationObject> | MigrationObject[]>('/migration-objects', {
          query: buildSearchParams({ page: 1, size: 100 }),
        })
      ).items,
    enabled: Boolean(orgId),
  });
  const batchesQ = useQuery({
    queryKey: ['staging-batches', orgId, 'ALL'],
    queryFn: async () =>
      unwrapListResponse(
        await apiClient<ListEnvelope<StagingBatch> | StagingBatch[]>('/staging-batches', {
          query: buildSearchParams({ page: 1, size: 100 }),
        })
      ).items,
    enabled: Boolean(orgId),
  });

  return (
    <div className="space-y-5">
      <PageHeader
        breadcrumbs={[{ label: 'Platform' }, { label: isId ? 'Kokpit Migrasi Data' : 'Data Migration Cockpit' }]}
        title={isId ? 'Kokpit Migrasi Data' : 'Data Migration Cockpit'}
        moduleCode="SVC-034"
        subtitle={
          isId
            ? 'Proyek migrasi, pemetaan objek sumber ke objek target, serta staging batch dengan unggah, validasi, simulasi, dan eksekusi terkendali.'
            : 'Migration projects, source-to-target object mappings, and staging batches with controlled upload, validation, simulation, and execution.'
        }
      />

      <Tabs value={tab} onValueChange={setTab}>
        <TabsList>
          <TabsTrigger value="projects">
            <FolderKanban className="mr-1.5 h-3.5 w-3.5" aria-hidden="true" />
            Proyek ({projectsQ.data?.length ?? 0})
          </TabsTrigger>
          <TabsTrigger value="objects">
            <Network className="mr-1.5 h-3.5 w-3.5" aria-hidden="true" />
            Pemetaan Objek ({objectsQ.data?.length ?? 0})
          </TabsTrigger>
          <TabsTrigger value="batches">
            <Upload className="mr-1.5 h-3.5 w-3.5" aria-hidden="true" />
            Staging Batch ({batchesQ.data?.length ?? 0})
          </TabsTrigger>
        </TabsList>

        <TabsContent value="projects">
          <ProjectsTab orgId={orgId} canWrite={canWrite} locale={locale} />
        </TabsContent>
        <TabsContent value="objects">
          <ObjectsTab orgId={orgId} canWrite={canWrite} />
        </TabsContent>
        <TabsContent value="batches">
          <BatchesTab orgId={orgId} canWrite={canWrite} locale={locale} />
        </TabsContent>
      </Tabs>
    </div>
  );
}

function ProjectsTab({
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
  const [editing, setEditing] = React.useState<MigrationProject | null>(null);
  const [confirmingDelete, setConfirmingDelete] = React.useState(false);

  const listQ = useQuery({
    queryKey: ['migration-projects', orgId],
    queryFn: async () =>
      unwrapListResponse(
        await apiClient<ListEnvelope<MigrationProject> | MigrationProject[]>('/migration-projects', {
          query: buildSearchParams({ page: 1, size: 100 }),
        })
      ).items,
    enabled: Boolean(orgId),
  });
  const items = listQ.data ?? [];
  const selected = manageId ? items.find((p) => p.id === manageId) ?? null : null;

  const saveMutation = useMutation({
    mutationFn: async (payload: ProjectPayload & { rowVersion?: number }) => {
      const { rowVersion, ...body } = payload;
      return apiClient<MigrationProject>(rowVersion ? `/migration-projects/${editing?.id}` : '/migration-projects', {
        method: rowVersion ? 'PUT' : 'POST',
        ifMatch: rowVersion ? String(rowVersion) : undefined,
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify(body),
      });
    },
    onSuccess: (saved) => {
      toast.success(`Proyek migrasi ${saved.code} tersimpan.`);
      setFormOpen(false);
      setEditing(null);
      void queryClient.invalidateQueries({ queryKey: ['migration-projects'] });
    },
    onError: (err) => showApiError(err, 'Gagal menyimpan proyek migrasi.'),
  });

  const deleteMutation = useMutation({
    mutationFn: (project: MigrationProject) =>
      apiClient(`/migration-projects/${project.id}`, {
        method: 'DELETE',
        ifMatch: String(project.rowVersion),
      }),
    onSuccess: () => {
      toast.success('Proyek migrasi dihapus.');
      setConfirmingDelete(false);
      setManageId(null);
      void queryClient.invalidateQueries({ queryKey: ['migration-projects'] });
    },
    onError: (err) => showApiError(err, 'Gagal menghapus proyek migrasi.'),
  });

  const columns: ColumnDef<MigrationProject>[] = [
    { header: 'Kode', accessorKey: 'code', width: '140px', className: 'font-mono font-semibold' },
    { header: 'Nama Proyek', accessorKey: 'name', width: '220px' },
    { header: 'Sumber', accessorKey: 'sourceType', width: '90px', className: 'font-mono' },
    {
      header: 'Status',
      width: '110px',
      cell: (row) => <StatusBadge status={row.status.toUpperCase()} label={row.status} tone={toneForProjectStatus(row.status)} />,
    },
    {
      header: 'Diperbarui',
      width: '150px',
      cell: (row) => (row.updatedAt ? formatDateTime(String(row.updatedAt), locale) : '-'),
    },
    {
      header: 'Aksi',
      width: '100px',
      cell: (row) => (
        <Button
          size="sm"
          variant="outline"
          className="min-h-11 sm:min-h-0"
          aria-label={`Kelola proyek ${row.code}`}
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
        tableKey="migration-projects"
        emptyTitle="Belum ada proyek migrasi"
        emptyDescription="Tambahkan proyek migrasi untuk mulai memetakan objek sumber ke objek target dan menyiapkan staging batch."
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
              Tambah Proyek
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
        title={selected ? `Kelola Proyek ${selected.code}` : 'Kelola Proyek'}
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
                Hapus Proyek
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
                ['Deskripsi', selected.description || '-'],
                ['Tipe Sumber', selected.sourceType],
                ['Status', selected.status],
                ['Metadata', formatSummary(selected.metadata)],
              ]}
            />
            {canWrite ? (
              confirmingDelete ? (
                <p role="alert" className="rounded border border-bad-border bg-bad-soft px-3 py-2 text-xs text-ink">
                  Hapus proyek {selected.code}? Pemetaan objek dan staging batch yang terkait proyek ini dapat ikut terpengaruh. Pastikan tidak ada batch yang masih diproses.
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
                    Ubah Proyek
                  </Button>
                  <Button
                    variant="danger-soft"
                    size="md"
                    className="min-h-11 w-full sm:min-h-0"
                    onClick={() => setConfirmingDelete(true)}
                  >
                    Hapus Proyek
                  </Button>
                </div>
              )
            ) : (
              <p className="text-xs text-ink-muted">Akun Anda hanya memiliki izin baca untuk proyek migrasi.</p>
            )}
          </div>
        ) : null}
      </AppDialog>

      {formOpen ? (
        <ProjectFormDialog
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

interface ProjectPayload {
  code: string;
  name: string;
  description: string;
  sourceType: string;
  status: string;
  metadata: Record<string, unknown>;
}

function ProjectFormDialog({
  editing,
  isPending,
  onClose,
  onSubmit,
}: {
  editing: MigrationProject | null;
  isPending: boolean;
  onClose: () => void;
  onSubmit: (payload: ProjectPayload) => void;
}) {
  const [form, setForm] = React.useState(() => ({
    code: editing?.code ?? '',
    name: editing?.name ?? '',
    description: editing?.description ?? '',
    sourceType: editing?.sourceType ?? 'CSV',
    status: editing?.status ?? 'Draft',
    metadataText: JSON.stringify(editing?.metadata ?? {}, null, 2),
  }));
  const [error, setError] = React.useState<string | null>(null);

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!form.code.trim()) {
      setError('Kode proyek wajib diisi.');
      return;
    }
    if (!form.name.trim()) {
      setError('Nama proyek wajib diisi.');
      return;
    }
    let metadata: unknown;
    try {
      metadata = JSON.parse(form.metadataText || '{}');
    } catch {
      setError('Metadata harus berupa objek JSON yang valid.');
      return;
    }
    if (!metadata || typeof metadata !== 'object' || Array.isArray(metadata)) {
      setError('Metadata harus berupa objek JSON.');
      return;
    }
    setError(null);
    onSubmit({
      code: form.code.trim(),
      name: form.name.trim(),
      description: form.description.trim(),
      sourceType: form.sourceType,
      status: form.status,
      metadata: metadata as Record<string, unknown>,
    });
  };

  return (
    <AppDialog
      open
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title={editing ? `Ubah Proyek ${editing.code}` : 'Tambah Proyek Migrasi'}
      description="Proyek menjadi wadah pemetaan objek dan staging batch migrasi."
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
            form="migration-project-form"
            className="min-h-11 sm:min-h-0"
            isLoading={isPending}
          >
            Simpan Proyek
          </Button>
        </>
      }
    >
      <form id="migration-project-form" className="grid grid-cols-1 gap-3 sm:grid-cols-2" onSubmit={handleSubmit}>
        <FormField label="Kode Proyek" htmlFor="proj-code" required>
          <Input
            id="proj-code"
            value={form.code}
            onChange={(e) => setForm({ ...form, code: e.target.value })}
            placeholder="MIG-2026-01"
            className="font-mono"
            maxLength={60}
          />
        </FormField>
        <FormField label="Nama Proyek" htmlFor="proj-name" required>
          <Input
            id="proj-name"
            value={form.name}
            onChange={(e) => setForm({ ...form, name: e.target.value })}
            placeholder="Migrasi Master Data Pelanggan"
            maxLength={200}
          />
        </FormField>
        <FormField label="Deskripsi" htmlFor="proj-desc" className="sm:col-span-2">
          <Textarea
            id="proj-desc"
            value={form.description}
            onChange={(e) => setForm({ ...form, description: e.target.value })}
            rows={2}
            placeholder="Ruang lingkup dan sumber data migrasi."
          />
        </FormField>
        <FormField label="Tipe Sumber" htmlFor="proj-source">
          <Select
            id="proj-source"
            value={form.sourceType}
            onValueChange={(v) => setForm({ ...form, sourceType: v })}
            options={SOURCE_TYPE_OPTIONS}
          />
        </FormField>
        <FormField label="Status" htmlFor="proj-status">
          <Select
            id="proj-status"
            value={form.status}
            onValueChange={(v) => setForm({ ...form, status: v })}
            options={PROJECT_STATUS_OPTIONS}
          />
        </FormField>
        <FormField
          label="Metadata"
          htmlFor="proj-meta"
          className="sm:col-span-2"
          hint="Objek JSON bebas untuk mencatat informasi tambahan proyek."
        >
          <Textarea
            id="proj-meta"
            value={form.metadataText}
            onChange={(e) => setForm({ ...form, metadataText: e.target.value })}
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

function ObjectsTab({ orgId, canWrite }: { orgId?: string; canWrite: boolean }) {
  const queryClient = useQueryClient();
  const [projectFilter, setProjectFilter] = React.useState('ALL');
  const [manageId, setManageId] = React.useState<string | null>(null);
  const [formOpen, setFormOpen] = React.useState(false);
  const [editing, setEditing] = React.useState<MigrationObject | null>(null);
  const [confirmingDelete, setConfirmingDelete] = React.useState(false);

  const projectsQ = useQuery({
    queryKey: ['migration-projects', orgId],
    queryFn: async () =>
      unwrapListResponse(
        await apiClient<ListEnvelope<MigrationProject> | MigrationProject[]>('/migration-projects', {
          query: buildSearchParams({ page: 1, size: 100 }),
        })
      ).items,
    enabled: Boolean(orgId),
  });
  const listQ = useQuery({
    queryKey: ['migration-objects', orgId, projectFilter],
    queryFn: async () =>
      unwrapListResponse(
        await apiClient<ListEnvelope<MigrationObject> | MigrationObject[]>('/migration-objects', {
          query: buildSearchParams({
            page: 1,
            size: 100,
            projectId: projectFilter === 'ALL' ? undefined : projectFilter,
          }),
        })
      ).items,
    enabled: Boolean(orgId),
  });
  const projects = projectsQ.data ?? [];
  const items = listQ.data ?? [];
  const selected = manageId ? items.find((o) => o.id === manageId) ?? null : null;
  const projectName = (id: string) => {
    const p = projects.find((x) => x.id === id);
    return p ? `${p.code} (${p.name})` : id;
  };

  const projectFilterOptions = [
    { value: 'ALL', label: 'Semua proyek' },
    ...projects.map((p) => ({ value: p.id, label: `${p.code} (${p.name})` })),
  ];

  const saveMutation = useMutation({
    mutationFn: async (payload: ObjectPayload & { rowVersion?: number }) => {
      const { rowVersion, ...body } = payload;
      return apiClient<MigrationObject>(rowVersion ? `/migration-objects/${editing?.id}` : '/migration-objects', {
        method: rowVersion ? 'PUT' : 'POST',
        ifMatch: rowVersion ? String(rowVersion) : undefined,
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify(body),
      });
    },
    onSuccess: (saved) => {
      toast.success(`Pemetaan ${saved.objectType} tersimpan.`);
      setFormOpen(false);
      setEditing(null);
      void queryClient.invalidateQueries({ queryKey: ['migration-objects'] });
    },
    onError: (err) => showApiError(err, 'Gagal menyimpan pemetaan objek.'),
  });

  const deleteMutation = useMutation({
    mutationFn: (obj: MigrationObject) =>
      apiClient(`/migration-objects/${obj.id}`, {
        method: 'DELETE',
        ifMatch: String(obj.rowVersion),
      }),
    onSuccess: () => {
      toast.success('Pemetaan objek dihapus.');
      setConfirmingDelete(false);
      setManageId(null);
      void queryClient.invalidateQueries({ queryKey: ['migration-objects'] });
    },
    onError: (err) => showApiError(err, 'Gagal menghapus pemetaan objek.'),
  });

  const columns: ColumnDef<MigrationObject>[] = [
    { header: 'Proyek', width: '200px', cell: (row) => projectName(row.projectId) },
    { header: 'Tipe Objek', accessorKey: 'objectType', width: '130px', className: 'font-mono font-semibold' },
    { header: 'Objek Sumber', accessorKey: 'sourceObject', width: '150px', cell: (row) => row.sourceObject || '-' },
    { header: 'Objek Target', accessorKey: 'targetObject', width: '150px', className: 'font-mono' },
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
          aria-label={`Kelola pemetaan ${row.objectType}`}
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
        tableKey="migration-objects"
        emptyTitle={projectFilter === 'ALL' ? 'Belum ada pemetaan objek' : 'Tidak ada pemetaan pada proyek ini'}
        emptyDescription={
          projectFilter === 'ALL'
            ? 'Tambahkan pemetaan objek agar baris staging dapat divalidasi terhadap field wajib dan nilai unik.'
            : 'Pilih proyek lain atau tambahkan pemetaan objek untuk proyek yang dipilih.'
        }
        toolbar={{
          filters: (
            <Select
              value={projectFilter}
              onValueChange={setProjectFilter}
              options={projectFilterOptions}
              aria-label="Filter proyek pemetaan objek"
            />
          ),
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
              Tambah Pemetaan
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
        title={selected ? `Kelola Pemetaan ${selected.objectType}` : 'Kelola Pemetaan'}
        description={selected ? `${projectName(selected.projectId)} - ${selected.targetObject}` : undefined}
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
                Hapus Pemetaan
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
                ['Proyek', projectName(selected.projectId)],
                ['Tipe Objek', selected.objectType],
                ['Objek Sumber', selected.sourceObject || '-'],
                ['Objek Target', selected.targetObject],
                ['Field Wajib', (selected.mappingConfig.requiredFields ?? []).join(', ') || '-'],
                ['Field Unik', (selected.mappingConfig.uniqueFields ?? []).join(', ') || '-'],
                ['Status', selected.isActive ? 'Aktif' : 'Nonaktif'],
              ]}
            />
            {canWrite ? (
              confirmingDelete ? (
                <p role="alert" className="rounded border border-bad-border bg-bad-soft px-3 py-2 text-xs text-ink">
                  Hapus pemetaan {selected.objectType}? Staging batch baru tidak dapat memakai pemetaan ini, dan batch yang masih merujuk pemetaan ini tidak dapat divalidasi atau dieksekusi.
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
                    Ubah Pemetaan
                  </Button>
                  <Button
                    variant="danger-soft"
                    size="md"
                    className="min-h-11 w-full sm:min-h-0"
                    onClick={() => setConfirmingDelete(true)}
                  >
                    Hapus Pemetaan
                  </Button>
                </div>
              )
            ) : (
              <p className="text-xs text-ink-muted">Akun Anda hanya memiliki izin baca untuk pemetaan objek.</p>
            )}
          </div>
        ) : null}
      </AppDialog>

      {formOpen ? (
        <ObjectFormDialog
          editing={editing}
          projects={projects}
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

interface ObjectPayload {
  projectId: string;
  objectType: string;
  sourceObject: string;
  targetObject: string;
  mappingConfig: { requiredFields: string[]; uniqueFields: string[] };
  isActive: boolean;
}

function parseFieldList(raw: string): string[] {
  return raw
    .split(',')
    .map((s) => s.trim())
    .filter((s) => s.length > 0);
}

function ObjectFormDialog({
  editing,
  projects,
  isPending,
  onClose,
  onSubmit,
}: {
  editing: MigrationObject | null;
  projects: MigrationProject[];
  isPending: boolean;
  onClose: () => void;
  onSubmit: (payload: ObjectPayload) => void;
}) {
  const [form, setForm] = React.useState(() => ({
    projectId: editing?.projectId ?? projects[0]?.id ?? '',
    objectType: editing?.objectType ?? '',
    sourceObject: editing?.sourceObject ?? '',
    targetObject: editing?.targetObject ?? '',
    requiredFields: (editing?.mappingConfig.requiredFields ?? []).join(', '),
    uniqueFields: (editing?.mappingConfig.uniqueFields ?? []).join(', '),
    isActive: editing?.isActive ?? true,
  }));
  const [error, setError] = React.useState<string | null>(null);

  const projectOptions = projects.map((p) => ({
    value: p.id,
    label: `${p.code} (${p.name})`,
  }));

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!form.projectId) {
      setError('Proyek wajib dipilih. Tambahkan proyek migrasi terlebih dahulu.');
      return;
    }
    if (!form.objectType.trim()) {
      setError('Tipe objek wajib diisi.');
      return;
    }
    if (!form.targetObject.trim()) {
      setError('Objek target wajib diisi.');
      return;
    }
    setError(null);
    onSubmit({
      projectId: form.projectId,
      objectType: form.objectType.trim(),
      sourceObject: form.sourceObject.trim(),
      targetObject: form.targetObject.trim(),
      mappingConfig: {
        requiredFields: parseFieldList(form.requiredFields),
        uniqueFields: parseFieldList(form.uniqueFields),
      },
      isActive: form.isActive,
    });
  };

  return (
    <AppDialog
      open
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title={editing ? `Ubah Pemetaan ${editing.objectType}` : 'Tambah Pemetaan Objek'}
      description="Field wajib dan field unik dipakai saat validasi baris staging."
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
            form="migration-object-form"
            className="min-h-11 sm:min-h-0"
            isLoading={isPending}
            disabled={projects.length === 0}
          >
            Simpan Pemetaan
          </Button>
        </>
      }
    >
      {projects.length === 0 ? (
        <p role="alert" className="mb-3 rounded border border-warn-border bg-warn-soft px-3 py-2 text-xs text-ink">
          Belum ada proyek migrasi. Tutup dialog ini dan tambahkan proyek terlebih dahulu.
        </p>
      ) : null}
      <form id="migration-object-form" className="grid grid-cols-1 gap-3 sm:grid-cols-2" onSubmit={handleSubmit}>
        <FormField label="Proyek" htmlFor="obj-project" required className="sm:col-span-2">
          <Select
            id="obj-project"
            value={form.projectId || undefined}
            onValueChange={(v) => setForm({ ...form, projectId: v })}
            options={projectOptions}
            placeholder="Pilih proyek"
            disabled={projects.length === 0}
          />
        </FormField>
        <FormField label="Tipe Objek" htmlFor="obj-type" required hint="Contoh: CUSTOMER, VENDOR, MATERIAL, GL_ACCOUNT.">
          <Input
            id="obj-type"
            value={form.objectType}
            onChange={(e) => setForm({ ...form, objectType: e.target.value })}
            placeholder="CUSTOMER"
            className="font-mono"
            maxLength={60}
          />
        </FormField>
        <FormField label="Objek Sumber" htmlFor="obj-source" hint="Opsional. Nama tabel atau berkas sumber.">
          <Input
            id="obj-source"
            value={form.sourceObject}
            onChange={(e) => setForm({ ...form, sourceObject: e.target.value })}
            placeholder="legacy_customers"
            maxLength={120}
          />
        </FormField>
        <FormField label="Objek Target" htmlFor="obj-target" required className="sm:col-span-2">
          <Input
            id="obj-target"
            value={form.targetObject}
            onChange={(e) => setForm({ ...form, targetObject: e.target.value })}
            placeholder="business_partners"
            className="font-mono"
            maxLength={120}
          />
        </FormField>
        <FormField label="Field Wajib" htmlFor="obj-required" hint="Pisahkan beberapa nama field dengan koma.">
          <Input
            id="obj-required"
            value={form.requiredFields}
            onChange={(e) => setForm({ ...form, requiredFields: e.target.value })}
            placeholder="customer_id, name"
            className="font-mono"
          />
        </FormField>
        <FormField label="Field Unik" htmlFor="obj-unique" hint="Pisahkan beberapa nama field dengan koma.">
          <Input
            id="obj-unique"
            value={form.uniqueFields}
            onChange={(e) => setForm({ ...form, uniqueFields: e.target.value })}
            placeholder="customer_id"
            className="font-mono"
          />
        </FormField>
        <FormField label="Status Aktif" htmlFor="obj-active" className="sm:col-span-2">
          <div className="flex h-[var(--erp-control-h)] items-center gap-2">
            <Switch
              checked={form.isActive}
              onCheckedChange={(v) => setForm({ ...form, isActive: v })}
              label="Status aktif pemetaan objek"
            />
            <span className="text-xs text-ink-2">{form.isActive ? 'Aktif' : 'Nonaktif'}</span>
          </div>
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

function BatchesTab({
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

  const projectsQ = useQuery({
    queryKey: ['migration-projects', orgId],
    queryFn: async () =>
      unwrapListResponse(
        await apiClient<ListEnvelope<MigrationProject> | MigrationProject[]>('/migration-projects', {
          query: buildSearchParams({ page: 1, size: 100 }),
        })
      ).items,
    enabled: Boolean(orgId),
  });
  const objectsQ = useQuery({
    queryKey: ['migration-objects', orgId, 'ALL'],
    queryFn: async () =>
      unwrapListResponse(
        await apiClient<ListEnvelope<MigrationObject> | MigrationObject[]>('/migration-objects', {
          query: buildSearchParams({ page: 1, size: 100 }),
        })
      ).items,
    enabled: Boolean(orgId),
  });
  const listQ = useQuery({
    queryKey: ['staging-batches', orgId, status],
    queryFn: async () =>
      unwrapListResponse(
        await apiClient<ListEnvelope<StagingBatch> | StagingBatch[]>('/staging-batches', {
          query: buildSearchParams({
            page: 1,
            size: 100,
            status: status === 'ALL' ? undefined : status,
          }),
        })
      ).items,
    enabled: Boolean(orgId),
  });
  const projects = projectsQ.data ?? [];
  const objects = objectsQ.data ?? [];
  const batches = listQ.data ?? [];
  const selected = manageId ? batches.find((b) => b.id === manageId) ?? null : null;
  const projectLabel = (id: string) => {
    const p = projects.find((x) => x.id === id);
    return p ? p.code : id;
  };
  const objectLabel = (id: string) => {
    const o = objects.find((x) => x.id === id);
    return o ? `${o.objectType} (${o.targetObject})` : id;
  };

  const createMutation = useMutation({
    mutationFn: (payload: BatchPayload) =>
      apiClient<StagingBatch>('/staging-batches', {
        method: 'POST',
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify(payload),
      }),
    onSuccess: (created) => {
      toast.success(`Staging batch ${created.batchNo} dibuat.`);
      setCreateOpen(false);
      setManageId(created.id);
      void queryClient.invalidateQueries({ queryKey: ['staging-batches'] });
    },
    onError: (err) => showApiError(err, 'Gagal membuat staging batch.'),
  });

  const columns: ColumnDef<StagingBatch>[] = [
    { header: 'No. Batch', accessorKey: 'batchNo', width: '170px', className: 'font-mono font-semibold' },
    { header: 'Proyek', width: '130px', cell: (row) => projectLabel(row.projectId) },
    { header: 'Format', accessorKey: 'sourceFormat', width: '80px', className: 'font-mono' },
    {
      header: 'Status',
      width: '110px',
      cell: (row) => <StatusBadge status={row.status.toUpperCase()} label={row.status} tone={toneForBatchStatus(row.status)} />,
    },
    {
      header: 'Baris',
      width: '80px',
      align: 'right',
      className: 'font-mono tabular-nums',
      cell: (row) => row.rowCount,
    },
    {
      header: 'Valid',
      width: '80px',
      align: 'right',
      className: 'font-mono tabular-nums',
      cell: (row) => row.validCount,
    },
    {
      header: 'Error',
      width: '80px',
      align: 'right',
      className: 'font-mono tabular-nums',
      cell: (row) => row.errorCount,
    },
    {
      header: 'Peringatan',
      width: '100px',
      align: 'right',
      className: 'font-mono tabular-nums',
      cell: (row) => row.warningCount,
    },
    {
      header: 'Aksi',
      width: '100px',
      cell: (row) => (
        <Button
          size="sm"
          variant="outline"
          className="min-h-11 sm:min-h-0"
          aria-label={`Kelola batch ${row.batchNo}`}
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
        data={batches}
        columns={columns}
        isLoading={listQ.isLoading}
        isFetching={listQ.isFetching}
        error={listQ.error}
        onRetry={() => void listQ.refetch()}
        tableHeight={360}
        tableKey="staging-batches"
        emptyTitle={status === 'ALL' ? 'Belum ada staging batch' : 'Tidak ada batch pada status ini'}
        emptyDescription={
          status === 'ALL'
            ? 'Buat staging batch untuk mengunggah baris data, lalu validasi, simulasikan, dan eksekusi.'
            : 'Pilih status lain atau buat staging batch baru agar daftar batch muncul.'
        }
        toolbar={{
          filters: (
            <Select
              value={status}
              onValueChange={setStatus}
              options={BATCH_STATUS_FILTER_OPTIONS}
              aria-label="Filter status staging batch"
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
              Buat Batch
            </Button>
          ) : undefined,
        }}
      />

      {createOpen ? (
        <BatchFormDialog
          projects={projects}
          objects={objects}
          isPending={createMutation.isPending}
          onClose={() => setCreateOpen(false)}
          onSubmit={(payload) => createMutation.mutate(payload)}
        />
      ) : null}

      {selected ? (
        <BatchManageDialog
          key={selected.id}
          batch={selected}
          objectLabel={objectLabel(selected.mappingId)}
          canWrite={canWrite}
          orgId={orgId}
          locale={locale}
          onClose={() => setManageId(null)}
        />
      ) : null}
    </>
  );
}

interface BatchPayload {
  projectId: string;
  mappingId: string;
  batchNo?: string;
  sourceFormat: string;
}

function BatchFormDialog({
  projects,
  objects,
  isPending,
  onClose,
  onSubmit,
}: {
  projects: MigrationProject[];
  objects: MigrationObject[];
  isPending: boolean;
  onClose: () => void;
  onSubmit: (payload: BatchPayload) => void;
}) {
  const firstProject = projects[0];
  const [form, setForm] = React.useState(() => ({
    projectId: firstProject?.id ?? '',
    mappingId: '',
    batchNo: '',
    sourceFormat: 'JSON',
  }));
  const [error, setError] = React.useState<string | null>(null);

  const projectOptions = projects.map((p) => ({
    value: p.id,
    label: `${p.code} (${p.name})`,
  }));
  const projectObjects = objects.filter((o) => o.projectId === form.projectId);
  const objectOptions = projectObjects.map((o) => ({
    value: o.id,
    label: `${o.objectType} - ${o.targetObject}${o.isActive ? '' : ' (nonaktif)'}`,
    disabled: !o.isActive,
  }));

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!form.projectId) {
      setError('Proyek wajib dipilih. Tambahkan proyek migrasi terlebih dahulu.');
      return;
    }
    if (!form.mappingId) {
      setError('Pemetaan objek wajib dipilih untuk proyek ini.');
      return;
    }
    const chosen = objects.find((o) => o.id === form.mappingId);
    if (!chosen || !chosen.isActive) {
      setError('Pemetaan objek yang dipilih tidak aktif.');
      return;
    }
    setError(null);
    onSubmit({
      projectId: form.projectId,
      mappingId: form.mappingId,
      batchNo: form.batchNo.trim() || undefined,
      sourceFormat: form.sourceFormat,
    });
  };

  return (
    <AppDialog
      open
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title="Buat Staging Batch"
      description="Batch dibuat berstatus Uploaded. Unggah baris data dari dialog kelola batch."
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
            form="staging-batch-form"
            className="min-h-11 sm:min-h-0"
            isLoading={isPending}
            disabled={projects.length === 0}
          >
            Buat Batch
          </Button>
        </>
      }
    >
      {projects.length === 0 ? (
        <p role="alert" className="mb-3 rounded border border-warn-border bg-warn-soft px-3 py-2 text-xs text-ink">
          Belum ada proyek migrasi. Tutup dialog ini dan tambahkan proyek serta pemetaan objek terlebih dahulu.
        </p>
      ) : null}
      <form id="staging-batch-form" className="grid grid-cols-1 gap-3 sm:grid-cols-2" onSubmit={handleSubmit}>
        <FormField label="Proyek" htmlFor="batch-project" required className="sm:col-span-2">
          <Select
            id="batch-project"
            value={form.projectId || undefined}
            onValueChange={(v) => setForm({ ...form, projectId: v, mappingId: '' })}
            options={projectOptions}
            placeholder="Pilih proyek"
            disabled={projects.length === 0}
          />
        </FormField>
        <FormField label="Pemetaan Objek" htmlFor="batch-mapping" required className="sm:col-span-2">
          <Select
            id="batch-mapping"
            value={form.mappingId || undefined}
            onValueChange={(v) => setForm({ ...form, mappingId: v })}
            options={objectOptions}
            placeholder={projectObjects.length === 0 ? 'Belum ada pemetaan untuk proyek ini' : 'Pilih pemetaan objek'}
            disabled={projectObjects.length === 0}
          />
        </FormField>
        <FormField label="Nomor Batch" htmlFor="batch-no" hint="Opsional. Kosongkan untuk nomor otomatis.">
          <Input
            id="batch-no"
            value={form.batchNo}
            onChange={(e) => setForm({ ...form, batchNo: e.target.value })}
            placeholder="MB-2026-001"
            className="font-mono"
            maxLength={60}
          />
        </FormField>
        <FormField label="Format Sumber" htmlFor="batch-format">
          <Select
            id="batch-format"
            value={form.sourceFormat}
            onValueChange={(v) => setForm({ ...form, sourceFormat: v })}
            options={SOURCE_FORMAT_OPTIONS}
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

function BatchManageDialog({
  batch,
  objectLabel,
  canWrite,
  orgId,
  locale,
  onClose,
}: {
  batch: StagingBatch;
  objectLabel: string;
  canWrite: boolean;
  orgId?: string;
  locale: 'id' | 'en';
  onClose: () => void;
}) {
  const queryClient = useQueryClient();
  const [uploadFormat, setUploadFormat] = React.useState(batch.sourceFormat === 'CSV' ? 'CSV' : 'JSON');
  const [uploadText, setUploadText] = React.useState('');
  const [severity, setSeverity] = React.useState('ALL');
  const [uploadError, setUploadError] = React.useState<string | null>(null);

  const errorsQ = useQuery({
    queryKey: ['staging-batch-errors', orgId, batch.id, severity],
    queryFn: async () =>
      unwrapListResponse(
        await apiClient<ListEnvelope<StagingError> | StagingError[]>(`/staging-batches/${batch.id}/errors`, {
          query: buildSearchParams({
            page: 1,
            size: 100,
            severity: severity === 'ALL' ? undefined : severity,
          }),
        })
      ).items,
    enabled: Boolean(orgId),
  });

  const invalidate = () => {
    void queryClient.invalidateQueries({ queryKey: ['staging-batches'] });
    void queryClient.invalidateQueries({ queryKey: ['staging-batch-errors', orgId, batch.id] });
  };

  const uploadMutation = useMutation({
    mutationFn: async () => {
      if (!uploadText.trim()) {
        throw new Error('Isi data unggahan wajib diisi.');
      }
      if (uploadFormat === 'CSV') {
        return apiClient<StagingBatch>(`/staging-batches/${batch.id}/upload`, {
          method: 'POST',
          ifMatch: String(batch.rowVersion),
          idempotencyKey: crypto.randomUUID(),
          headers: { 'Content-Type': 'text/csv' },
          body: uploadText,
        });
      }
      let parsed: unknown;
      try {
        parsed = JSON.parse(uploadText);
      } catch {
        throw new Error('Data JSON tidak valid.');
      }
      let rows: Array<{ rowNo?: number; data: Record<string, unknown> }>;
      if (Array.isArray(parsed)) {
        rows = parsed.map((item) => {
          if (!item || typeof item !== 'object' || Array.isArray(item)) {
            throw new Error('Setiap baris JSON harus berupa objek.');
          }
          return { data: item as Record<string, unknown> };
        });
      } else if (parsed && typeof parsed === 'object') {
        const rawRows = (parsed as { rows?: unknown }).rows;
        if (!Array.isArray(rawRows)) {
          throw new Error('Objek JSON harus memiliki properti rows berupa array.');
        }
        rows = rawRows.map((item) => {
          if (!item || typeof item !== 'object' || Array.isArray(item)) {
            throw new Error('Setiap elemen rows harus berupa objek.');
          }
          const candidate = item as { rowNo?: unknown; data?: unknown };
          if (candidate.data && typeof candidate.data === 'object' && !Array.isArray(candidate.data)) {
            return {
              rowNo: typeof candidate.rowNo === 'number' ? candidate.rowNo : undefined,
              data: candidate.data as Record<string, unknown>,
            };
          }
          return { data: item as Record<string, unknown> };
        });
      } else {
        throw new Error('Data JSON harus berupa array baris atau objek rows.');
      }
      if (rows.length === 0) {
        throw new Error('Minimal satu baris diperlukan.');
      }
      if (rows.length > 5000) {
        throw new Error('Maksimal 5000 baris per unggahan.');
      }
      return apiClient<StagingBatch>(`/staging-batches/${batch.id}/upload`, {
        method: 'POST',
        ifMatch: String(batch.rowVersion),
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify({ rows }),
      });
    },
    onSuccess: (updated) => {
      toast.success(`Batch ${updated.batchNo} berisi ${updated.rowCount} baris diunggah.`);
      setUploadText('');
      setUploadError(null);
      invalidate();
    },
    onError: (err) => {
      if (err instanceof Error && !('status' in err)) {
        setUploadError(err.message);
        return;
      }
      setUploadError(null);
      showApiError(err, 'Gagal mengunggah baris staging.');
    },
  });

  const flowMutation = useMutation({
    mutationFn: async (action: 'validate' | 'simulate' | 'execute') =>
      apiClient<StagingBatch>(`/staging-batches/${batch.id}/${action}`, {
        method: 'POST',
        ifMatch: String(batch.rowVersion),
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify({}),
      }),
    onSuccess: (updated, action) => {
      const label =
        action === 'validate' ? 'divalidasi' : action === 'simulate' ? 'disimulasikan' : 'dieksekusi';
      toast.success(`Batch ${updated.batchNo} ${label}.`);
      invalidate();
    },
    onError: (err) => showApiError(err, 'Langkah pemrosesan batch gagal.'),
  });

  const isExecuted = batch.status === 'Executed';
  const canValidate = batch.status === 'Uploaded';
  const canSimulate = batch.status === 'Validated';
  const canExecute = batch.status === 'Simulated';
  const errors = errorsQ.data ?? [];

  const handleFile = async (file: File | undefined) => {
    if (!file) return;
    try {
      const text = await file.text();
      setUploadText(text);
      setUploadError(null);
      if (file.name.toLowerCase().endsWith('.csv')) {
        setUploadFormat('CSV');
      } else if (file.name.toLowerCase().endsWith('.json')) {
        setUploadFormat('JSON');
      }
    } catch {
      setUploadError('Berkas gagal dibaca. Salin isi berkas ke kotak teks secara manual.');
    }
  };

  return (
    <AppDialog
      open
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title={`Kelola Batch ${batch.batchNo}`}
      description={objectLabel}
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
            ['Status', batch.status],
            ['Pemetaan Objek', objectLabel],
            ['Format Sumber', batch.sourceFormat],
            ['Jumlah Baris', String(batch.rowCount)],
            ['Baris Valid', String(batch.validCount)],
            ['Error', String(batch.errorCount)],
            ['Peringatan', String(batch.warningCount)],
            ['Diunggah', batch.uploadedAt ? formatDateTime(batch.uploadedAt, locale) : '-'],
            ['Divalidasi', batch.validatedAt ? formatDateTime(batch.validatedAt, locale) : '-'],
            ['Disimulasikan', batch.simulatedAt ? formatDateTime(batch.simulatedAt, locale) : '-'],
            ['Dieksekusi', batch.executedAt ? formatDateTime(batch.executedAt, locale) : '-'],
            ['Ringkasan', formatSummary(batch.summary)],
          ]}
        />

        {canWrite ? (
          isExecuted ? (
            <p className="rounded border border-border bg-surface-alt px-3 py-2 text-xs text-ink-muted">
              Batch sudah dieksekusi dan terkunci. Data tidak dapat diunggah ulang atau diproses lagi.
            </p>
          ) : (
            <div className="space-y-4">
              <div className="space-y-2 rounded border border-border bg-surface-alt p-3">
                <h3 className="text-xs font-semibold text-ink">Alur Pemrosesan Batch</h3>
                <p className="text-xs text-ink-muted">
                  Urutan: unggah baris, validasi, simulasi, lalu eksekusi. Setiap langkah memakai versi batch terbaru.
                </p>
                <div className="flex flex-col gap-2 sm:flex-row">
                  <Button
                    variant="primary"
                    size="md"
                    className="min-h-11 w-full sm:min-h-0 sm:w-auto"
                    leftIcon={<CheckCircle2 className="h-4 w-4" />}
                    isLoading={flowMutation.isPending && flowMutation.variables === 'validate'}
                    disabled={!canValidate || flowMutation.isPending}
                    onClick={() => flowMutation.mutate('validate')}
                  >
                    Validasi Baris
                  </Button>
                  <Button
                    variant="primary"
                    size="md"
                    className="min-h-11 w-full sm:min-h-0 sm:w-auto"
                    leftIcon={<Play className="h-4 w-4" />}
                    isLoading={flowMutation.isPending && flowMutation.variables === 'simulate'}
                    disabled={!canSimulate || flowMutation.isPending}
                    onClick={() => flowMutation.mutate('simulate')}
                  >
                    Simulasikan
                  </Button>
                  <Button
                    variant="success"
                    size="md"
                    className="min-h-11 w-full sm:min-h-0 sm:w-auto"
                    leftIcon={<CheckCircle2 className="h-4 w-4" />}
                    isLoading={flowMutation.isPending && flowMutation.variables === 'execute'}
                    disabled={!canExecute || flowMutation.isPending}
                    onClick={() => flowMutation.mutate('execute')}
                  >
                    Eksekusi
                  </Button>
                </div>
                {!canValidate && !canSimulate && !canExecute ? (
                  <p className="text-xs text-ink-muted">
                    Tidak ada langkah lanjutan untuk status {batch.status}.
                  </p>
                ) : null}
              </div>

              <div className="space-y-2 rounded border border-border p-3">
                <h3 className="text-xs font-semibold text-ink">
                  {batch.rowCount > 0 ? 'Unggah Ulang Baris' : 'Unggah Baris'}
                </h3>
                <p className="text-xs text-ink-muted">
                  Unggah ulang akan mengganti seluruh baris dan hasil validasi sebelumnya, lalu status kembali ke Uploaded.
                  Batas 5000 baris per unggahan.
                </p>
                <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                  <FormField label="Format Unggahan" htmlFor="batch-upload-format">
                    <Select
                      id="batch-upload-format"
                      value={uploadFormat}
                      onValueChange={(v) => setUploadFormat(v)}
                      options={SOURCE_FORMAT_OPTIONS}
                    />
                  </FormField>
                  <FormField label="Ambil dari Berkas" htmlFor="batch-upload-file" hint="Pilih berkas .json atau .csv.">
                    <Input
                      id="batch-upload-file"
                      type="file"
                      accept=".json,.csv,application/json,text/csv"
                      onChange={(e) => void handleFile(e.target.files?.[0])}
                    />
                  </FormField>
                </div>
                <FormField
                  label="Isi Data"
                  htmlFor="batch-upload-data"
                  hint={
                    uploadFormat === 'CSV'
                      ? 'Baris pertama adalah header kolom, dipisahkan koma.'
                      : 'Array objek baris, atau objek {"rows":[{"rowNo":1,"data":{...}}]}.'
                  }
                >
                  <Textarea
                    id="batch-upload-data"
                    value={uploadText}
                    onChange={(e) => setUploadText(e.target.value)}
                    className="font-mono text-xs"
                    rows={6}
                    spellCheck={false}
                    placeholder={
                      uploadFormat === 'CSV'
                        ? 'customer_id,name\nC001,PT Contoh Abadi'
                        : '[\n  { "customer_id": "C001", "name": "PT Contoh Abadi" }\n]'
                    }
                  />
                </FormField>
                {uploadError ? (
                  <p role="alert" className="text-xs font-medium text-bad">
                    {uploadError}
                  </p>
                ) : null}
                <Button
                  variant="outline"
                  size="md"
                  className="min-h-11 w-full sm:min-h-0 sm:w-auto"
                  leftIcon={<Upload className="h-4 w-4" />}
                  isLoading={uploadMutation.isPending}
                  disabled={uploadMutation.isPending || !uploadText.trim()}
                  onClick={() => {
                    setUploadError(null);
                    uploadMutation.mutate();
                  }}
                >
                  Unggah Baris
                </Button>
              </div>
            </div>
          )
        ) : (
          <p className="text-xs text-ink-muted">Akun Anda hanya memiliki izin baca untuk staging batch.</p>
        )}

        <div className="space-y-2">
          <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
            <h3 className="text-xs font-semibold text-ink">Daftar Error Validasi</h3>
            <div className="flex items-center gap-2">
              <Select
                value={severity}
                onValueChange={setSeverity}
                options={SEVERITY_OPTIONS}
                aria-label="Filter tingkat error"
              />
              <Button
                variant="ghost"
                size="sm"
                className="min-h-11 sm:min-h-0"
                leftIcon={<RefreshCw className="h-3.5 w-3.5" />}
                onClick={() => void errorsQ.refetch()}
              >
                Muat Ulang
              </Button>
            </div>
          </div>
          {errorsQ.isLoading ? (
            <p className="text-xs text-ink-muted">Memuat daftar error...</p>
          ) : errorsQ.error ? (
            <p role="alert" className="text-xs text-bad">
              Daftar error gagal dimuat. Tutup lalu buka kembali dialog ini untuk mencoba lagi.
            </p>
          ) : errors.length === 0 ? (
            <p className="text-xs text-ink-muted">
              {severity === 'ALL'
                ? 'Belum ada error atau peringatan. Jalankan Validasi Baris untuk memeriksa data.'
                : 'Tidak ada error dengan tingkat yang dipilih.'}
            </p>
          ) : (
            <ul className="divide-y divide-border-subtle rounded border border-border">
              {errors.map((err) => (
                <li key={err.id} className="space-y-0.5 px-3 py-2 text-xs">
                  <div className="flex flex-wrap items-center gap-2">
                    <StatusBadge
                      status={err.severity.toUpperCase()}
                      label={err.severity}
                      tone={err.severity === 'Error' ? 'danger' : 'warning'}
                    />
                    <span className="font-mono font-semibold">Baris {err.rowNo}</span>
                    <span className="font-mono text-ink-muted">{err.code}</span>
                    {err.field ? <span className="font-mono text-ink-muted">field {err.field}</span> : null}
                  </div>
                  <p className="text-ink-2 break-words">{err.message}</p>
                </li>
              ))}
            </ul>
          )}
        </div>
      </div>
    </AppDialog>
  );
}

function formatSummary(value: unknown): string {
  if (value === null || value === undefined) return '-';
  if (typeof value === 'string') return value;
  try {
    const text = JSON.stringify(value);
    return text === '{}' ? '-' : text;
  } catch {
    return String(value);
  }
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
