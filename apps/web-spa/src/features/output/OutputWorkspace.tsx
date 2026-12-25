import * as React from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  FileOutput,
  FileText,
  Plus,
  Printer,
  RefreshCw,
  Send,
  SlidersHorizontal,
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
import { buildSearchParams, showApiError, UUID_REGEX } from '../../lib/feature-utils';
import { hasUserPermission } from '../../lib/permissions';
import { useAuthStore } from '../../store/auth-store';
import { useUiStore } from '../../store/ui-store';
import type { ListEnvelope } from '../../types';

interface OutputTemplate {
  id: string;
  code: string;
  name: string;
  documentType: string;
  outputFormat: string;
  channel: string;
  titleTemplate: string;
  bodyTemplate?: string | null;
  isActive: boolean;
  rowVersion: number;
}

interface OutputRule {
  id: string;
  documentType: string;
  conditionField: string;
  conditionValue: string;
  templateId: string;
  channel: string;
  priority: number;
  isActive: boolean;
  rowVersion: number;
}

interface OutputJob {
  id: string;
  jobNo: string;
  documentType: string;
  entityId: string;
  templateId?: string | null;
  channel: string;
  recipient?: string | null;
  status: string;
  payload: Record<string, unknown>;
  fileName?: string | null;
  storageKey?: string | null;
  sizeBytes?: number | null;
  reprintCount: number;
  errorMessage?: string | null;
  rowVersion: number;
}

interface OutputDispatchLog {
  id: string;
  jobId: string;
  action: string;
  channel: string;
  recipient?: string | null;
  status: string;
  errorMessage?: string | null;
  attemptedAt: string;
}

const DOCUMENT_TYPE_OPTIONS = [
  { value: 'PO', label: 'PO (Purchase Order)' },
  { value: 'Delivery', label: 'Delivery (Surat Jalan)' },
  { value: 'Invoice', label: 'Invoice (Faktur)' },
  { value: 'Payslip', label: 'Payslip (Slip Gaji)' },
  { value: 'CoA', label: 'CoA (Chart of Accounts)' },
];

const FORMAT_OPTIONS = [
  { value: 'PDF', label: 'PDF' },
  { value: 'HTML', label: 'HTML' },
  { value: 'XLSX', label: 'XLSX' },
  { value: 'CSV', label: 'CSV' },
];

const CHANNEL_OPTIONS = [
  { value: 'PRINT', label: 'PRINT' },
  { value: 'EMAIL', label: 'EMAIL' },
];

const JOB_STATUS_OPTIONS = [
  { value: 'ALL', label: 'Semua status' },
  { value: 'Pending', label: 'Pending' },
  { value: 'Rendered', label: 'Rendered' },
  { value: 'Dispatched', label: 'Dispatched' },
  { value: 'Failed', label: 'Failed' },
];

function toneForJobStatus(status: string): 'neutral' | 'success' | 'warning' | 'danger' | 'info' {
  switch (status) {
    case 'Rendered':
      return 'info';
    case 'Dispatched':
      return 'success';
    case 'Failed':
      return 'danger';
    default:
      return 'warning';
  }
}

export function OutputWorkspace() {
  const activeOrg = useAuthStore((s) => s.activeOrg);
  return (
    <DomainErrorBoundary resetKey={activeOrg?.id}>
      <OutputWorkspaceInner />
    </DomainErrorBoundary>
  );
}

function OutputWorkspaceInner() {
  const { user, activeOrg, isDemoSession } = useAuthStore();
  const locale = useUiStore((s) => s.locale);
  const orgId = activeOrg?.id;
  const isId = locale === 'id';
  const canWrite = hasUserPermission(user, ['output:write']) && !isDemoSession;

  const [tab, setTab] = React.useState('templates');
  const templatesQ = useQuery({
    queryKey: ['output-templates', orgId],
    queryFn: async () =>
      unwrapListResponse(
        await apiClient<ListEnvelope<OutputTemplate> | OutputTemplate[]>('/output-templates', {
          query: buildSearchParams({ page: 1, size: 100 }),
        })
      ).items,
    enabled: Boolean(orgId),
  });
  const rulesQ = useQuery({
    queryKey: ['output-rules', orgId],
    queryFn: async () =>
      unwrapListResponse(
        await apiClient<ListEnvelope<OutputRule> | OutputRule[]>('/output-rules', {
          query: buildSearchParams({ page: 1, size: 100 }),
        })
      ).items,
    enabled: Boolean(orgId),
  });
  const jobsQ = useQuery({
    queryKey: ['output-jobs', orgId, 'ALL'],
    queryFn: async () =>
      unwrapListResponse(
        await apiClient<ListEnvelope<OutputJob> | OutputJob[]>('/output-jobs', {
          query: buildSearchParams({ page: 1, size: 100 }),
        })
      ).items,
    enabled: Boolean(orgId),
  });

  const templateCount = templatesQ.data?.length ?? 0;
  const ruleCount = rulesQ.data?.length ?? 0;
  const jobCount = jobsQ.data?.length ?? 0;

  return (
    <div className="space-y-5">
      <PageHeader
        breadcrumbs={[{ label: 'Platform' }, { label: isId ? 'Manajemen Output' : 'Output Management' }]}
        title={isId ? 'Manajemen Output & Form Output' : 'Output Management & Form Engine'}
        moduleCode="SVC-032"
        subtitle={
          isId
            ? 'Template cetak dan kirim dokumen resmi, aturan penentuan kanal otomatis, serta antrean job output dengan jejak cetak ulang.'
            : 'Templates for official document output, channel determination rules, and an output job queue with reprint history.'
        }
      />

      <Tabs value={tab} onValueChange={setTab}>
        <TabsList>
          <TabsTrigger value="templates">
            <FileText className="mr-1.5 h-3.5 w-3.5" aria-hidden="true" />
            Template Output ({templateCount})
          </TabsTrigger>
          <TabsTrigger value="rules">
            <SlidersHorizontal className="mr-1.5 h-3.5 w-3.5" aria-hidden="true" />
            Aturan Penentuan ({ruleCount})
          </TabsTrigger>
          <TabsTrigger value="jobs">
            <Printer className="mr-1.5 h-3.5 w-3.5" aria-hidden="true" />
            Job Output ({jobCount})
          </TabsTrigger>
        </TabsList>

        <TabsContent value="templates">
          <TemplatesTab orgId={orgId} canWrite={canWrite} />
        </TabsContent>
        <TabsContent value="rules">
          <RulesTab orgId={orgId} canWrite={canWrite} />
        </TabsContent>
        <TabsContent value="jobs">
          <JobsTab orgId={orgId} canWrite={canWrite} locale={locale} />
        </TabsContent>
      </Tabs>
    </div>
  );
}

function TemplatesTab({
  orgId,
  canWrite,
}: {
  orgId?: string;
  canWrite: boolean;
}) {
  const queryClient = useQueryClient();
  const [manageId, setManageId] = React.useState<string | null>(null);
  const [formOpen, setFormOpen] = React.useState(false);
  const [editing, setEditing] = React.useState<OutputTemplate | null>(null);
  const [confirmingDelete, setConfirmingDelete] = React.useState(false);

  const listQ = useQuery({
    queryKey: ['output-templates', orgId],
    queryFn: async () =>
      unwrapListResponse(
        await apiClient<ListEnvelope<OutputTemplate> | OutputTemplate[]>('/output-templates', {
          query: buildSearchParams({ page: 1, size: 100 }),
        })
      ).items,
    enabled: Boolean(orgId),
  });
  const items = listQ.data ?? [];
  const selected = manageId ? items.find((t) => t.id === manageId) ?? null : null;

  const saveMutation = useMutation({
    mutationFn: async (payload: TemplatePayload & { rowVersion?: number }) => {
      const { rowVersion, ...body } = payload;
      return apiClient<OutputTemplate>(rowVersion ? `/output-templates/${editing?.id}` : '/output-templates', {
        method: rowVersion ? 'PUT' : 'POST',
        ifMatch: rowVersion ? String(rowVersion) : undefined,
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify(body),
      });
    },
    onSuccess: (saved) => {
      toast.success(`Template ${saved.code} tersimpan.`);
      setFormOpen(false);
      setEditing(null);
      void queryClient.invalidateQueries({ queryKey: ['output-templates'] });
    },
    onError: (err) => showApiError(err, 'Gagal menyimpan template.'),
  });

  const deleteMutation = useMutation({
    mutationFn: (tpl: OutputTemplate) =>
      apiClient(`/output-templates/${tpl.id}`, {
        method: 'DELETE',
        ifMatch: String(tpl.rowVersion),
      }),
    onSuccess: () => {
      toast.success('Template dihapus.');
      setConfirmingDelete(false);
      setManageId(null);
      void queryClient.invalidateQueries({ queryKey: ['output-templates'] });
    },
    onError: (err) => showApiError(err, 'Gagal menghapus template.'),
  });

  const columns: ColumnDef<OutputTemplate>[] = [
    { header: 'Kode', accessorKey: 'code', width: '130px', className: 'font-mono font-semibold' },
    { header: 'Nama Template', accessorKey: 'name', width: '200px' },
    { header: 'Jenis Dokumen', accessorKey: 'documentType', width: '120px' },
    { header: 'Format', accessorKey: 'outputFormat', width: '80px', className: 'font-mono' },
    { header: 'Kanal', accessorKey: 'channel', width: '90px', className: 'font-mono' },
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
          aria-label={`Kelola template ${row.code}`}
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
        tableKey="output-templates"
        emptyTitle="Belum ada template output"
        emptyDescription="Tambahkan template cetak atau kirim pertama agar dokumen bisnis dapat dirender dan dikirim."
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
              Tambah Template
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
        title={selected ? `Kelola Template ${selected.code}` : 'Kelola Template'}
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
                Hapus Template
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
                ['Jenis Dokumen', selected.documentType],
                ['Format', selected.outputFormat],
                ['Kanal', selected.channel],
                ['Status', selected.isActive ? 'Aktif' : 'Nonaktif'],
                ['Judul Template', selected.titleTemplate],
                ['Isi Template', selected.bodyTemplate || '-'],
              ]}
            />
            {canWrite ? (
              confirmingDelete ? (
                <p role="alert" className="rounded border border-bad-border bg-bad-soft px-3 py-2 text-xs text-ink">
                  Hapus template {selected.code}? Job output yang sudah ada tidak ikut terhapus, tetapi template ini tidak dapat dipakai lagi.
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
                    Ubah Template
                  </Button>
                  <Button
                    variant="danger-soft"
                    size="md"
                    className="min-h-11 w-full sm:min-h-0"
                    onClick={() => setConfirmingDelete(true)}
                  >
                    Hapus Template
                  </Button>
                </div>
              )
            ) : (
              <p className="text-xs text-ink-muted">Akun Anda hanya memiliki izin baca untuk template output.</p>
            )}
          </div>
        ) : null}
      </AppDialog>

      {formOpen ? (
        <TemplateFormDialog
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

interface TemplatePayload {
  code: string;
  name: string;
  documentType: string;
  outputFormat: string;
  channel: string;
  titleTemplate: string;
  bodyTemplate: string;
  isActive: boolean;
}

function TemplateFormDialog({
  editing,
  isPending,
  onClose,
  onSubmit,
}: {
  editing: OutputTemplate | null;
  isPending: boolean;
  onClose: () => void;
  onSubmit: (payload: TemplatePayload) => void;
}) {
  const [form, setForm] = React.useState<TemplatePayload>(() => ({
    code: editing?.code ?? '',
    name: editing?.name ?? '',
    documentType: editing?.documentType ?? 'PO',
    outputFormat: editing?.outputFormat ?? 'PDF',
    channel: editing?.channel ?? 'PRINT',
    titleTemplate: editing?.titleTemplate ?? '',
    bodyTemplate: editing?.bodyTemplate ?? '',
    isActive: editing?.isActive ?? true,
  }));
  const [error, setError] = React.useState<string | null>(null);

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!form.code.trim()) {
      setError('Kode template wajib diisi.');
      return;
    }
    if (!form.name.trim()) {
      setError('Nama template wajib diisi.');
      return;
    }
    if (!form.titleTemplate.trim()) {
      setError('Judul template wajib diisi.');
      return;
    }
    setError(null);
    onSubmit({
      ...form,
      code: form.code.trim(),
      name: form.name.trim(),
      titleTemplate: form.titleTemplate.trim(),
      bodyTemplate: form.bodyTemplate,
    });
  };

  return (
    <AppDialog
      open
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title={editing ? `Ubah Template ${editing.code}` : 'Tambah Template Output'}
      description="Template menentukan format dan kanal bawaan saat dokumen dirender."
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
            form="output-template-form"
            className="min-h-11 sm:min-h-0"
            isLoading={isPending}
          >
            Simpan Template
          </Button>
        </>
      }
    >
      <form id="output-template-form" className="grid grid-cols-1 gap-3 sm:grid-cols-2" onSubmit={handleSubmit}>
        <FormField label="Kode Template" htmlFor="tpl-code" required>
          <Input
            id="tpl-code"
            value={form.code}
            onChange={(e) => setForm({ ...form, code: e.target.value })}
            placeholder="INV-PDF-ID"
            maxLength={60}
          />
        </FormField>
        <FormField label="Nama Template" htmlFor="tpl-name" required>
          <Input
            id="tpl-name"
            value={form.name}
            onChange={(e) => setForm({ ...form, name: e.target.value })}
            placeholder="Faktur Penjualan PDF"
            maxLength={200}
          />
        </FormField>
        <FormField label="Jenis Dokumen" htmlFor="tpl-doctype" required>
          <Select
            id="tpl-doctype"
            value={form.documentType}
            onValueChange={(v) => setForm({ ...form, documentType: v })}
            options={DOCUMENT_TYPE_OPTIONS}
          />
        </FormField>
        <FormField label="Format Output" htmlFor="tpl-format">
          <Select
            id="tpl-format"
            value={form.outputFormat}
            onValueChange={(v) => setForm({ ...form, outputFormat: v })}
            options={FORMAT_OPTIONS}
          />
        </FormField>
        <FormField label="Kanal" htmlFor="tpl-channel">
          <Select
            id="tpl-channel"
            value={form.channel}
            onValueChange={(v) => setForm({ ...form, channel: v })}
            options={CHANNEL_OPTIONS}
          />
        </FormField>
        <FormField label="Status Aktif" htmlFor="tpl-active" description={form.isActive ? 'Template dapat dipakai aturan.' : 'Template disimpan tetapi tidak dipakai.'}>
          <div className="flex h-[var(--erp-control-h)] items-center gap-2">
            <Switch
              checked={form.isActive}
              onCheckedChange={(v) => setForm({ ...form, isActive: v })}
              label="Status aktif template"
            />
            <span className="text-xs text-ink-2">{form.isActive ? 'Aktif' : 'Nonaktif'}</span>
          </div>
        </FormField>
        <FormField label="Judul Template" htmlFor="tpl-title" required className="sm:col-span-2" hint="Dapat memuat placeholder sesuai data dokumen.">
          <Input
            id="tpl-title"
            value={form.titleTemplate}
            onChange={(e) => setForm({ ...form, titleTemplate: e.target.value })}
            placeholder="Faktur {{documentNo}}"
          />
        </FormField>
        <FormField label="Isi Template" htmlFor="tpl-body" className="sm:col-span-2">
          <Textarea
            id="tpl-body"
            value={form.bodyTemplate}
            onChange={(e) => setForm({ ...form, bodyTemplate: e.target.value })}
            placeholder="Isi dokumen atau markup template."
            rows={4}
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

function RulesTab({ orgId, canWrite }: { orgId?: string; canWrite: boolean }) {
  const queryClient = useQueryClient();
  const [manageId, setManageId] = React.useState<string | null>(null);
  const [formOpen, setFormOpen] = React.useState(false);
  const [editing, setEditing] = React.useState<OutputRule | null>(null);
  const [confirmingDelete, setConfirmingDelete] = React.useState(false);

  const listQ = useQuery({
    queryKey: ['output-rules', orgId],
    queryFn: async () =>
      unwrapListResponse(
        await apiClient<ListEnvelope<OutputRule> | OutputRule[]>('/output-rules', {
          query: buildSearchParams({ page: 1, size: 100 }),
        })
      ).items,
    enabled: Boolean(orgId),
  });
  const templatesQ = useQuery({
    queryKey: ['output-templates', orgId],
    queryFn: async () =>
      unwrapListResponse(
        await apiClient<ListEnvelope<OutputTemplate> | OutputTemplate[]>('/output-templates', {
          query: buildSearchParams({ page: 1, size: 100 }),
        })
      ).items,
    enabled: Boolean(orgId),
  });
  const rules = listQ.data ?? [];
  const templates = templatesQ.data ?? [];
  const templateName = (id: string) => templates.find((t) => t.id === id)?.name ?? id;
  const selected = manageId ? rules.find((r) => r.id === manageId) ?? null : null;

  const saveMutation = useMutation({
    mutationFn: async (payload: RulePayload & { rowVersion?: number }) => {
      const { rowVersion, ...body } = payload;
      return apiClient<OutputRule>(rowVersion ? `/output-rules/${editing?.id}` : '/output-rules', {
        method: rowVersion ? 'PUT' : 'POST',
        ifMatch: rowVersion ? String(rowVersion) : undefined,
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify(body),
      });
    },
    onSuccess: () => {
      toast.success('Aturan penentuan tersimpan.');
      setFormOpen(false);
      setEditing(null);
      void queryClient.invalidateQueries({ queryKey: ['output-rules'] });
    },
    onError: (err) => showApiError(err, 'Gagal menyimpan aturan penentuan.'),
  });

  const deleteMutation = useMutation({
    mutationFn: (rule: OutputRule) =>
      apiClient(`/output-rules/${rule.id}`, {
        method: 'DELETE',
        ifMatch: String(rule.rowVersion),
      }),
    onSuccess: () => {
      toast.success('Aturan penentuan dihapus.');
      setConfirmingDelete(false);
      setManageId(null);
      void queryClient.invalidateQueries({ queryKey: ['output-rules'] });
    },
    onError: (err) => showApiError(err, 'Gagal menghapus aturan penentuan.'),
  });

  const columns: ColumnDef<OutputRule>[] = [
    { header: 'Jenis Dokumen', accessorKey: 'documentType', width: '120px', className: 'font-semibold' },
    {
      header: 'Kondisi',
      width: '170px',
      cell: (row) => (
        <span className="font-mono text-xs">
          {row.conditionField} = {row.conditionValue}
        </span>
      ),
    },
    { header: 'Template', width: '190px', cell: (row) => templateName(row.templateId) },
    { header: 'Kanal', accessorKey: 'channel', width: '80px', className: 'font-mono' },
    { header: 'Prioritas', accessorKey: 'priority', width: '80px', className: 'font-mono' },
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
          aria-label={`Kelola aturan ${row.documentType} ${row.conditionField} ${row.conditionValue}`}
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
        data={rules}
        columns={columns}
        isLoading={listQ.isLoading}
        isFetching={listQ.isFetching}
        error={listQ.error}
        onRetry={() => void listQ.refetch()}
        tableHeight={360}
        tableKey="output-rules"
        emptyTitle="Belum ada aturan penentuan"
        emptyDescription="Tambahkan aturan agar job output dapat memilih template dan kanal secara otomatis berdasarkan jenis dokumen dan isi payload."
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
              Tambah Aturan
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
        title={selected ? `Kelola Aturan ${selected.documentType}` : 'Kelola Aturan'}
        description={selected ? `${selected.conditionField} = ${selected.conditionValue}` : undefined}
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
                Hapus Aturan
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
                ['Jenis Dokumen', selected.documentType],
                ['Field Kondisi', selected.conditionField],
                ['Nilai Kondisi', selected.conditionValue],
                ['Template', templateName(selected.templateId)],
                ['Kanal', selected.channel],
                ['Prioritas', String(selected.priority)],
                ['Status', selected.isActive ? 'Aktif' : 'Nonaktif'],
              ]}
            />
            {canWrite ? (
              confirmingDelete ? (
                <p role="alert" className="rounded border border-bad-border bg-bad-soft px-3 py-2 text-xs text-ink">
                  Hapus aturan {selected.documentType} ({selected.conditionField} = {selected.conditionValue})? Job output baru tidak akan memakai aturan ini lagi.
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
                    Ubah Aturan
                  </Button>
                  <Button
                    variant="danger-soft"
                    size="md"
                    className="min-h-11 w-full sm:min-h-0"
                    onClick={() => setConfirmingDelete(true)}
                  >
                    Hapus Aturan
                  </Button>
                </div>
              )
            ) : (
              <p className="text-xs text-ink-muted">Akun Anda hanya memiliki izin baca untuk aturan penentuan.</p>
            )}
          </div>
        ) : null}
      </AppDialog>

      {formOpen ? (
        <RuleFormDialog
          editing={editing}
          templates={templates}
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

interface RulePayload {
  documentType: string;
  conditionField: string;
  conditionValue: string;
  templateId: string;
  channel: string;
  priority: number;
  isActive: boolean;
}

function RuleFormDialog({
  editing,
  templates,
  isPending,
  onClose,
  onSubmit,
}: {
  editing: OutputRule | null;
  templates: OutputTemplate[];
  isPending: boolean;
  onClose: () => void;
  onSubmit: (payload: RulePayload) => void;
}) {
  const [form, setForm] = React.useState(() => ({
    documentType: editing?.documentType ?? 'PO',
    conditionField: editing?.conditionField ?? '*',
    conditionValue: editing?.conditionValue ?? '*',
    templateId: editing?.templateId ?? templates[0]?.id ?? '',
    channel: editing?.channel ?? 'PRINT',
    priority: String(editing?.priority ?? 100),
    isActive: editing?.isActive ?? true,
  }));
  const [error, setError] = React.useState<string | null>(null);

  const templateOptions = templates.map((t) => ({
    value: t.id,
    label: `${t.code} (${t.name})`,
  }));

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!form.templateId) {
      setError('Template wajib dipilih. Tambahkan template output terlebih dahulu.');
      return;
    }
    const priority = Number(form.priority);
    if (!Number.isInteger(priority) || priority < 0) {
      setError('Prioritas harus bilangan bulat 0 atau lebih.');
      return;
    }
    setError(null);
    onSubmit({
      documentType: form.documentType,
      conditionField: form.conditionField.trim() || '*',
      conditionValue: form.conditionValue.trim() || '*',
      templateId: form.templateId,
      channel: form.channel,
      priority,
      isActive: form.isActive,
    });
  };

  return (
    <AppDialog
      open
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title={editing ? 'Ubah Aturan Penentuan' : 'Tambah Aturan Penentuan'}
      description="Aturan dengan prioritas terkecil yang cocok akan dipakai lebih dulu."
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
            form="output-rule-form"
            className="min-h-11 sm:min-h-0"
            isLoading={isPending}
            disabled={templates.length === 0}
          >
            Simpan Aturan
          </Button>
        </>
      }
    >
      {templates.length === 0 ? (
        <p role="alert" className="mb-3 rounded border border-warn-border bg-warn-soft px-3 py-2 text-xs text-ink">
          Belum ada template output. Tutup dialog ini dan tambahkan template terlebih dahulu.
        </p>
      ) : null}
      <form id="output-rule-form" className="grid grid-cols-1 gap-3 sm:grid-cols-2" onSubmit={handleSubmit}>
        <FormField label="Jenis Dokumen" htmlFor="rule-doctype" required>
          <Select
            id="rule-doctype"
            value={form.documentType}
            onValueChange={(v) => setForm({ ...form, documentType: v })}
            options={DOCUMENT_TYPE_OPTIONS}
          />
        </FormField>
        <FormField label="Template Tujuan" htmlFor="rule-template" required>
          <Select
            id="rule-template"
            value={form.templateId || undefined}
            onValueChange={(v) => setForm({ ...form, templateId: v })}
            options={templateOptions}
            placeholder="Pilih template"
            disabled={templates.length === 0}
          />
        </FormField>
        <FormField label="Field Kondisi" htmlFor="rule-field" hint="Gunakan * untuk berlaku untuk semua payload.">
          <Input
            id="rule-field"
            value={form.conditionField}
            onChange={(e) => setForm({ ...form, conditionField: e.target.value })}
            placeholder="*"
            maxLength={80}
          />
        </FormField>
        <FormField label="Nilai Kondisi" htmlFor="rule-value" hint="Gunakan * untuk cocok dengan nilai apa pun.">
          <Input
            id="rule-value"
            value={form.conditionValue}
            onChange={(e) => setForm({ ...form, conditionValue: e.target.value })}
            placeholder="*"
            maxLength={200}
          />
        </FormField>
        <FormField label="Kanal" htmlFor="rule-channel">
          <Select
            id="rule-channel"
            value={form.channel}
            onValueChange={(v) => setForm({ ...form, channel: v })}
            options={CHANNEL_OPTIONS}
          />
        </FormField>
        <FormField label="Prioritas" htmlFor="rule-priority" required>
          <Input
            id="rule-priority"
            type="number"
            min={0}
            value={form.priority}
            onChange={(e) => setForm({ ...form, priority: e.target.value })}
            numeric
          />
        </FormField>
        <FormField label="Status Aktif" htmlFor="rule-active" className="sm:col-span-2">
          <div className="flex h-[var(--erp-control-h)] items-center gap-2">
            <Switch
              checked={form.isActive}
              onCheckedChange={(v) => setForm({ ...form, isActive: v })}
              label="Status aktif aturan"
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

function JobsTab({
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

  const listQ = useQuery({
    queryKey: ['output-jobs', orgId, status],
    queryFn: async () =>
      unwrapListResponse(
        await apiClient<ListEnvelope<OutputJob> | OutputJob[]>('/output-jobs', {
          query: buildSearchParams({
            page: 1,
            size: 100,
            status: status === 'ALL' ? undefined : status,
          }),
        })
      ).items,
    enabled: Boolean(orgId),
  });
  const templatesQ = useQuery({
    queryKey: ['output-templates', orgId],
    queryFn: async () =>
      unwrapListResponse(
        await apiClient<ListEnvelope<OutputTemplate> | OutputTemplate[]>('/output-templates', {
          query: buildSearchParams({ page: 1, size: 100 }),
        })
      ).items,
    enabled: Boolean(orgId),
  });
  const jobs = listQ.data ?? [];
  const templates = templatesQ.data ?? [];
  const selected = manageId ? jobs.find((j) => j.id === manageId) ?? null : null;

  const createMutation = useMutation({
    mutationFn: (payload: JobPayload) =>
      apiClient<OutputJob>('/output-jobs', {
        method: 'POST',
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify(payload),
      }),
    onSuccess: (created) => {
      toast.success(`Job output ${created.jobNo} dibuat.`);
      setCreateOpen(false);
      setManageId(created.id);
      void queryClient.invalidateQueries({ queryKey: ['output-jobs'] });
    },
    onError: (err) => showApiError(err, 'Gagal membuat job output.'),
  });

  const columns: ColumnDef<OutputJob>[] = [
    { header: 'No. Job', accessorKey: 'jobNo', width: '150px', className: 'font-mono font-semibold' },
    { header: 'Jenis Dokumen', accessorKey: 'documentType', width: '120px' },
    { header: 'Kanal', accessorKey: 'channel', width: '80px', className: 'font-mono' },
    { header: 'Penerima', width: '160px', cell: (row) => row.recipient || '-' },
    {
      header: 'Status',
      width: '120px',
      cell: (row) => <StatusBadge status={row.status.toUpperCase()} label={row.status} tone={toneForJobStatus(row.status)} />,
    },
    {
      header: 'Cetak Ulang',
      width: '90px',
      align: 'right',
      className: 'font-mono tabular-nums',
      cell: (row) => row.reprintCount,
    },
    {
      header: 'Aksi',
      width: '100px',
      cell: (row) => (
        <Button
          size="sm"
          variant="outline"
          className="min-h-11 sm:min-h-0"
          aria-label={`Kelola job ${row.jobNo}`}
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
        data={jobs}
        columns={columns}
        isLoading={listQ.isLoading}
        isFetching={listQ.isFetching}
        error={listQ.error}
        onRetry={() => void listQ.refetch()}
        tableHeight={360}
        tableKey="output-jobs"
        emptyTitle={status === 'ALL' ? 'Belum ada job output' : 'Tidak ada job pada status ini'}
        emptyDescription={
          status === 'ALL'
            ? 'Buat job output untuk mulai merender dokumen atau ubah filter status bila job sudah pernah dibuat.'
            : 'Pilih status lain atau buat job output baru agar antrean muncul.'
        }
        toolbar={{
          filters: (
            <Select
              value={status}
              onValueChange={setStatus}
              options={JOB_STATUS_OPTIONS}
              aria-label="Filter status job output"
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
              Buat Job
            </Button>
          ) : undefined,
        }}
      />

      {createOpen ? (
        <JobFormDialog
          templates={templates}
          isPending={createMutation.isPending}
          onClose={() => setCreateOpen(false)}
          onSubmit={(payload) => createMutation.mutate(payload)}
        />
      ) : null}

      {selected ? (
        <JobManageDialog
          job={selected}
          canWrite={canWrite}
          orgId={orgId}
          locale={locale}
          onClose={() => setManageId(null)}
        />
      ) : null}
    </>
  );
}

interface JobPayload {
  documentType: string;
  entityId: string;
  templateId?: string;
  channel: string;
  recipient?: string;
  payload: Record<string, unknown>;
}

function JobFormDialog({
  templates,
  isPending,
  onClose,
  onSubmit,
}: {
  templates: OutputTemplate[];
  isPending: boolean;
  onClose: () => void;
  onSubmit: (payload: JobPayload) => void;
}) {
  const [form, setForm] = React.useState({
    documentType: 'PO',
    entityId: '',
    templateId: '__auto__',
    channel: 'PRINT',
    recipient: '',
    payloadText: '{}',
  });
  const [error, setError] = React.useState<string | null>(null);

  const templateOptions = [
    { value: '__auto__', label: 'Otomatis melalui aturan penentuan' },
    ...templates.map((t) => ({ value: t.id, label: `${t.code} (${t.name})` })),
  ];

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!UUID_REGEX.test(form.entityId.trim())) {
      setError('Entity ID harus berupa UUID yang valid.');
      return;
    }
    let parsed: unknown;
    try {
      parsed = JSON.parse(form.payloadText || '{}');
    } catch {
      setError('Payload harus berupa objek JSON yang valid.');
      return;
    }
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
      setError('Payload harus berupa objek JSON.');
      return;
    }
    setError(null);
    onSubmit({
      documentType: form.documentType,
      entityId: form.entityId.trim(),
      templateId: form.templateId === '__auto__' ? undefined : form.templateId,
      channel: form.channel,
      recipient: form.recipient.trim() || undefined,
      payload: parsed as Record<string, unknown>,
    });
  };

  return (
    <AppDialog
      open
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title="Buat Job Output"
      description="Job dibuat berstatus Pending. Render dan kirim dari dialog kelola job."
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
            form="output-job-form"
            className="min-h-11 sm:min-h-0"
            isLoading={isPending}
          >
            Buat Job
          </Button>
        </>
      }
    >
      <form id="output-job-form" className="grid grid-cols-1 gap-3 sm:grid-cols-2" onSubmit={handleSubmit}>
        <FormField label="Jenis Dokumen" htmlFor="job-doctype" required>
          <Select
            id="job-doctype"
            value={form.documentType}
            onValueChange={(v) => setForm({ ...form, documentType: v })}
            options={DOCUMENT_TYPE_OPTIONS}
          />
        </FormField>
        <FormField label="Entity ID" htmlFor="job-entity" required hint="UUID objek sumber, misalnya ID purchase order atau faktur.">
          <Input
            id="job-entity"
            value={form.entityId}
            onChange={(e) => setForm({ ...form, entityId: e.target.value })}
            placeholder="00000000-0000-0000-0000-000000000000"
            className="font-mono"
          />
        </FormField>
        <FormField label="Template" htmlFor="job-template" className="sm:col-span-2">
          <Select
            id="job-template"
            value={form.templateId}
            onValueChange={(v) => setForm({ ...form, templateId: v })}
            options={templateOptions}
          />
        </FormField>
        <FormField label="Kanal" htmlFor="job-channel">
          <Select
            id="job-channel"
            value={form.channel}
            onValueChange={(v) => setForm({ ...form, channel: v })}
            options={CHANNEL_OPTIONS}
          />
        </FormField>
        <FormField label="Penerima" htmlFor="job-recipient" hint="Opsional, misalnya alamat email atau kode printer.">
          <Input
            id="job-recipient"
            value={form.recipient}
            onChange={(e) => setForm({ ...form, recipient: e.target.value })}
            placeholder="finance@perusahaan.co.id"
            maxLength={200}
          />
        </FormField>
        <FormField label="Payload" htmlFor="job-payload" className="sm:col-span-2" hint="Objek JSON untuk pencocokan aturan dan isi template.">
          <Textarea
            id="job-payload"
            value={form.payloadText}
            onChange={(e) => setForm({ ...form, payloadText: e.target.value })}
            className="font-mono text-xs"
            rows={5}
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

function JobManageDialog({
  job,
  canWrite,
  orgId,
  locale,
  onClose,
}: {
  job: OutputJob;
  canWrite: boolean;
  orgId?: string;
  locale: 'id' | 'en';
  onClose: () => void;
}) {
  const queryClient = useQueryClient();
  const logsQ = useQuery({
    queryKey: ['output-dispatches', orgId, job.id],
    queryFn: async () =>
      unwrapListResponse(
        await apiClient<ListEnvelope<OutputDispatchLog> | OutputDispatchLog[]>(`/output-jobs/${job.id}/dispatches`, {
          query: buildSearchParams({ page: 1, size: 50 }),
        })
      ).items,
    enabled: Boolean(orgId),
  });

  const actionMutation = useMutation({
    mutationFn: async (action: 'render' | 'dispatch' | 'reprint') => {
      const res = await apiClient<OutputJob | { job: OutputJob }>(`/output-jobs/${job.id}/${action}`, {
        method: 'POST',
        ifMatch: String(job.rowVersion),
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify({}),
      });
      return 'job' in res ? res.job : res;
    },
    onSuccess: (updated, action) => {
      const label = action === 'render' ? 'dirender' : action === 'dispatch' ? 'dikirim' : 'dicetak ulang';
      toast.success(`Job ${updated.jobNo} ${label}.`);
      void queryClient.invalidateQueries({ queryKey: ['output-jobs'] });
      void queryClient.invalidateQueries({ queryKey: ['output-dispatches', orgId, job.id] });
    },
    onError: (err) => showApiError(err, 'Aksi job output gagal.'),
  });

  const canRender = job.status === 'Pending' || job.status === 'Failed';
  const canDispatch = job.status === 'Rendered' || job.status === 'Dispatched';
  const logs = logsQ.data ?? [];

  return (
    <AppDialog
      open
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title={`Kelola Job ${job.jobNo}`}
      description={`${job.documentType} - ${job.channel}`}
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
            ['Status', job.status],
            ['Jenis Dokumen', job.documentType],
            ['Entity ID', job.entityId],
            ['Kanal', job.channel],
            ['Penerima', job.recipient || '-'],
            ['Jumlah Cetak Ulang', String(job.reprintCount)],
            ['Nama File', job.fileName || '-'],
            ['Ukuran', job.sizeBytes ? `${job.sizeBytes} byte` : '-'],
            ['Kesalahan', job.errorMessage || '-'],
          ]}
        />

        {canWrite ? (
          <div className="flex flex-col gap-2 sm:flex-row sm:flex-wrap">
            {canRender ? (
              <Button
                variant="primary"
                size="md"
                className="min-h-11 sm:min-h-0"
                leftIcon={<FileOutput className="h-4 w-4" />}
                isLoading={actionMutation.isPending && actionMutation.variables === 'render'}
                disabled={actionMutation.isPending}
                onClick={() => actionMutation.mutate('render')}
              >
                Render Dokumen
              </Button>
            ) : null}
            {canDispatch ? (
              <Button
                variant="primary"
                size="md"
                className="min-h-11 sm:min-h-0"
                leftIcon={<Send className="h-4 w-4" />}
                isLoading={actionMutation.isPending && actionMutation.variables === 'dispatch'}
                disabled={actionMutation.isPending}
                onClick={() => actionMutation.mutate('dispatch')}
              >
                Kirim Output
              </Button>
            ) : null}
            {canDispatch ? (
              <Button
                variant="outline"
                size="md"
                className="min-h-11 sm:min-h-0"
                leftIcon={<Printer className="h-4 w-4" />}
                isLoading={actionMutation.isPending && actionMutation.variables === 'reprint'}
                disabled={actionMutation.isPending}
                onClick={() => actionMutation.mutate('reprint')}
              >
                Cetak Ulang
              </Button>
            ) : null}
            {!canRender && !canDispatch ? (
              <p className="text-xs text-ink-muted">Tidak ada aksi lanjutan untuk status job ini.</p>
            ) : null}
          </div>
        ) : (
          <p className="text-xs text-ink-muted">Akun Anda hanya memiliki izin baca untuk job output.</p>
        )}

        <div className="space-y-2">
          <div className="flex items-center justify-between gap-2">
            <h3 className="text-xs font-semibold text-ink">Riwayat Pengiriman</h3>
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
            <p className="text-xs text-ink-muted">Memuat riwayat pengiriman...</p>
          ) : logsQ.error ? (
            <p role="alert" className="text-xs text-bad">
              Riwayat pengiriman gagal dimuat. Tutup lalu buka kembali dialog ini untuk mencoba lagi.
            </p>
          ) : logs.length === 0 ? (
            <p className="text-xs text-ink-muted">
              Belum ada riwayat pengiriman. Jalankan Kirim Output atau Cetak Ulang untuk mencatat riwayat.
            </p>
          ) : (
            <ul className="divide-y divide-border-subtle rounded border border-border">
              {logs.map((log) => (
                <li key={log.id} className="flex flex-col gap-1 px-3 py-2 text-xs sm:flex-row sm:items-center sm:justify-between">
                  <span className="font-mono font-semibold">
                    {log.action} ({log.channel})
                  </span>
                  <span className="text-ink-muted">
                    {log.recipient || 'Tanpa penerima'} - {formatDateTime(log.attemptedAt, locale)}
                  </span>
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
