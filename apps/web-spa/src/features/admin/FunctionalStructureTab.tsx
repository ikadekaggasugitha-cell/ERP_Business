import { useMemo, useState } from 'react';
import { Pencil, Plus, Trash2 } from 'lucide-react';
import { toast } from 'sonner';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { AppDialog } from '../../components/ui/AppDialog';
import { Button } from '../../components/ui/Button';
import { Combobox } from '../../components/ui/Combobox';
import { FormField } from '../../components/ui/FormField';
import { Input } from '../../components/ui/Input';
import { KpiCard } from '../../components/ui/KpiCard';
import { Select } from '../../components/ui/Select';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { showApiError } from '../../lib/feature-utils';
import {
  FUNCTIONAL_ASSIGNMENT_PAIRS,
  FUNCTIONAL_ASSIGNMENT_TYPES,
  FUNCTIONAL_UNIT_TYPES,
  useCreateFunctionalAssignmentMutation,
  useCreateFunctionalUnitMutation,
  useDeleteFunctionalAssignmentMutation,
  useDeleteFunctionalUnitMutation,
  useFunctionalAssignmentsQuery,
  useFunctionalUnitsQuery,
  useUpdateFunctionalUnitMutation,
  type FunctionalAssignment,
  type FunctionalAssignmentType,
  type FunctionalUnit,
  type FunctionalUnitType,
  type OrgRecord,
} from './admin-api';

interface FunctionalStructureTabProps {
  orgId: string | undefined;
  isId: boolean;
  canWrite: boolean;
  orgList: OrgRecord[];
}

function humanizeType(value: string): string {
  return value.replaceAll('_', ' ');
}

export function FunctionalStructureTab({
  orgId,
  isId,
  canWrite,
  orgList,
}: FunctionalStructureTabProps) {
  const unitsQuery = useFunctionalUnitsQuery(orgId);
  const assignmentsQuery = useFunctionalAssignmentsQuery(orgId);

  const createUnitMutation = useCreateFunctionalUnitMutation();
  const updateUnitMutation = useUpdateFunctionalUnitMutation();
  const deleteUnitMutation = useDeleteFunctionalUnitMutation();
  const createAssignmentMutation = useCreateFunctionalAssignmentMutation();
  const deleteAssignmentMutation = useDeleteFunctionalAssignmentMutation();

  const units = useMemo(() => unitsQuery.data?.items ?? [], [unitsQuery.data]);
  const assignments = useMemo(
    () => assignmentsQuery.data?.items ?? [],
    [assignmentsQuery.data],
  );
  const orgById = useMemo(() => {
    const map = new Map<string, OrgRecord>();
    for (const org of orgList) map.set(org.id, org);
    return map;
  }, [orgList]);

  const [unitTypeFilter, setUnitTypeFilter] = useState('ALL');
  const [assignmentTypeFilter, setAssignmentTypeFilter] = useState('ALL');

  const filteredUnits = useMemo(
    () =>
      unitTypeFilter === 'ALL'
        ? units
        : units.filter((u) => u.unitType === unitTypeFilter),
    [unitTypeFilter, units],
  );
  const filteredAssignments = useMemo(
    () =>
      assignmentTypeFilter === 'ALL'
        ? assignments
        : assignments.filter((a) => a.assignmentType === assignmentTypeFilter),
    [assignmentTypeFilter, assignments],
  );

  const activeUnitCount = useMemo(
    () => units.filter((u) => u.isActive).length,
    [units],
  );

  const [unitDialogOpen, setUnitDialogOpen] = useState(false);
  const [editingUnit, setEditingUnit] = useState<FunctionalUnit | null>(null);
  const [unitType, setUnitType] = useState<FunctionalUnitType>('COMPANY_CODE');
  const [unitCode, setUnitCode] = useState('');
  const [unitName, setUnitName] = useState('');
  const [unitOrgRefId, setUnitOrgRefId] = useState('');
  const [unitActive, setUnitActive] = useState(true);
  const [unitFormError, setUnitFormError] = useState<string | null>(null);

  const [assignmentDialogOpen, setAssignmentDialogOpen] = useState(false);
  const [assignmentType, setAssignmentType] =
    useState<FunctionalAssignmentType>('COMPANY_CODE_PLANT');
  const [sourceUnitId, setSourceUnitId] = useState('');
  const [targetUnitId, setTargetUnitId] = useState('');
  const [assignmentFormError, setAssignmentFormError] = useState<string | null>(null);

  const [deleteUnitTarget, setDeleteUnitTarget] = useState<FunctionalUnit | null>(null);
  const [deleteAssignmentTarget, setDeleteAssignmentTarget] =
    useState<FunctionalAssignment | null>(null);

  const assignmentPair = FUNCTIONAL_ASSIGNMENT_PAIRS[assignmentType];
  const sourceOptions = units
    .filter((u) => u.unitType === assignmentPair.source)
    .map((u) => ({ value: u.id, label: `${u.code} — ${u.name}` }));
  const targetOptions = units
    .filter((u) => u.unitType === assignmentPair.target)
    .map((u) => ({ value: u.id, label: `${u.code} — ${u.name}` }));

  const openCreateUnit = () => {
    setEditingUnit(null);
    setUnitType('COMPANY_CODE');
    setUnitCode('');
    setUnitName('');
    setUnitOrgRefId('');
    setUnitActive(true);
    setUnitFormError(null);
    setUnitDialogOpen(true);
  };

  const openEditUnit = (unit: FunctionalUnit) => {
    setEditingUnit(unit);
    setUnitType(unit.unitType);
    setUnitCode(unit.code);
    setUnitName(unit.name);
    setUnitOrgRefId(unit.organizationRefId ?? '');
    setUnitActive(unit.isActive);
    setUnitFormError(null);
    setUnitDialogOpen(true);
  };

  const handleSaveUnit = async () => {
    if (!unitCode.trim()) {
      setUnitFormError(isId ? 'Kode wajib diisi.' : 'Code is required.');
      return;
    }
    if (!unitName.trim()) {
      setUnitFormError(isId ? 'Nama wajib diisi.' : 'Name is required.');
      return;
    }
    setUnitFormError(null);
    try {
      if (editingUnit) {
        await updateUnitMutation.mutateAsync({
          id: editingUnit.id,
          rowVersion: editingUnit.rowVersion,
          name: unitName,
          organizationRefId: unitOrgRefId,
          isActive: unitActive,
        });
        toast.success(isId ? 'Unit fungsional diperbarui.' : 'Functional unit updated.');
      } else {
        await createUnitMutation.mutateAsync({
          unitType,
          code: unitCode,
          name: unitName,
          organizationRefId: unitOrgRefId,
          isActive: unitActive,
        });
        toast.success(isId ? 'Unit fungsional dibuat.' : 'Functional unit created.');
      }
      setUnitDialogOpen(false);
    } catch (err) {
      const fallback = isId ? 'Gagal menyimpan unit fungsional.' : 'Failed to save functional unit.';
      setUnitFormError(err instanceof Error && err.message ? err.message : fallback);
      showApiError(err, fallback);
    }
  };

  const openCreateAssignment = () => {
    setAssignmentType('COMPANY_CODE_PLANT');
    setSourceUnitId('');
    setTargetUnitId('');
    setAssignmentFormError(null);
    setAssignmentDialogOpen(true);
  };

  const handleSaveAssignment = async () => {
    if (!sourceUnitId || !targetUnitId) {
      setAssignmentFormError(
        isId
          ? 'Unit sumber dan unit target wajib dipilih.'
          : 'Source and target units are required.',
      );
      return;
    }
    if (sourceUnitId === targetUnitId) {
      setAssignmentFormError(
        isId
          ? 'Unit sumber dan target tidak boleh sama.'
          : 'Source and target cannot be the same unit.',
      );
      return;
    }
    setAssignmentFormError(null);
    try {
      await createAssignmentMutation.mutateAsync({
        assignmentType,
        sourceUnitId,
        targetUnitId,
      });
      toast.success(isId ? 'Relasi fungsional ditambahkan.' : 'Functional assignment created.');
      setAssignmentDialogOpen(false);
    } catch (err) {
      const fallback = isId
        ? 'Gagal menyimpan relasi fungsional.'
        : 'Failed to save functional assignment.';
      setAssignmentFormError(err instanceof Error && err.message ? err.message : fallback);
      showApiError(err, fallback);
    }
  };

  const handleDeleteUnit = async () => {
    if (!deleteUnitTarget) return;
    try {
      await deleteUnitMutation.mutateAsync({
        id: deleteUnitTarget.id,
        rowVersion: deleteUnitTarget.rowVersion,
      });
      toast.success(isId ? 'Unit fungsional dihapus.' : 'Functional unit deleted.');
      setDeleteUnitTarget(null);
    } catch (err) {
      showApiError(
        err,
        isId ? 'Gagal menghapus unit fungsional.' : 'Failed to delete functional unit.',
      );
    }
  };

  const handleDeleteAssignment = async () => {
    if (!deleteAssignmentTarget) return;
    try {
      await deleteAssignmentMutation.mutateAsync({
        id: deleteAssignmentTarget.id,
        rowVersion: deleteAssignmentTarget.rowVersion,
      });
      toast.success(isId ? 'Relasi fungsional dihapus.' : 'Functional assignment deleted.');
      setDeleteAssignmentTarget(null);
    } catch (err) {
      showApiError(
        err,
        isId ? 'Gagal menghapus relasi fungsional.' : 'Failed to delete functional assignment.',
      );
    }
  };

  const unitColumns: ColumnDef<FunctionalUnit>[] = [
    {
      header: isId ? 'Tipe Unit' : 'Unit Type',
      cell: (row) => (
        <span className="rounded-[3px] border border-[var(--border-subtle)] bg-[var(--surface-subtle)] px-1.5 py-0.5 text-xs font-medium text-[var(--text-secondary)]">
          {humanizeType(row.unitType)}
        </span>
      ),
    },
    {
      header: 'Code',
      cell: (row) => <span className="font-mono text-xs font-semibold">{row.code}</span>,
    },
    { header: 'Name', cell: (row) => row.name },
    {
      header: isId ? 'Entitas Organisasi' : 'Organization Reference',
      cell: (row) => {
        const org = row.organizationRefId ? orgById.get(row.organizationRefId) : undefined;
        return org ? (
          <span>
            {org.code} — {org.name}
          </span>
        ) : (
          <span className="text-[var(--text-muted)]">—</span>
        );
      },
    },
    {
      header: 'Status',
      cell: (row) => <StatusBadge status={row.isActive ? 'ACTIVE' : 'INACTIVE'} />,
    },
    ...(canWrite
      ? [
          {
            header: isId ? 'Aksi' : 'Actions',
            align: 'right' as const,
            cell: (row: FunctionalUnit) => (
              <div className="flex justify-end gap-1.5">
                <Button
                  size="sm"
                  variant="secondary"
                  aria-label={
                    isId ? `Ubah unit ${row.code}` : `Edit unit ${row.code}`
                  }
                  onClick={() => openEditUnit(row)}
                >
                  <Pencil className="h-3.5 w-3.5" />
                </Button>
                <Button
                  size="sm"
                  variant="ghost"
                  aria-label={
                    isId ? `Hapus unit ${row.code}` : `Delete unit ${row.code}`
                  }
                  className="text-ink-muted hover:text-bad hover:bg-bad-soft"
                  onClick={() => setDeleteUnitTarget(row)}
                >
                  <Trash2 className="h-3.5 w-3.5" />
                </Button>
              </div>
            ),
          },
        ]
      : []),
  ];

  const assignmentColumns: ColumnDef<FunctionalAssignment>[] = [
    {
      header: isId ? 'Tipe Relasi' : 'Assignment Type',
      cell: (row) => (
        <span className="font-medium">{humanizeType(row.assignmentType)}</span>
      ),
    },
    {
      header: isId ? 'Sumber' : 'Source',
      cell: (row) => (
        <span>
          <span className="font-mono text-xs font-semibold">{row.sourceCode}</span>{' '}
          <span>{row.sourceName}</span>{' '}
          <span className="text-xs text-[var(--text-muted)]">
            ({humanizeType(row.sourceUnitType)})
          </span>
        </span>
      ),
    },
    {
      header: isId ? 'Target' : 'Target',
      cell: (row) => (
        <span>
          <span className="font-mono text-xs font-semibold">{row.targetCode}</span>{' '}
          <span>{row.targetName}</span>{' '}
          <span className="text-xs text-[var(--text-muted)]">
            ({humanizeType(row.targetUnitType)})
          </span>
        </span>
      ),
    },
    ...(canWrite
      ? [
          {
            header: isId ? 'Aksi' : 'Actions',
            align: 'right' as const,
            cell: (row: FunctionalAssignment) => (
              <div className="flex justify-end">
                <Button
                  size="sm"
                  variant="ghost"
                  aria-label={
                    isId
                      ? `Hapus relasi ${humanizeType(row.assignmentType)}`
                      : `Delete ${humanizeType(row.assignmentType)} assignment`
                  }
                  className="text-ink-muted hover:text-bad hover:bg-bad-soft"
                  onClick={() => setDeleteAssignmentTarget(row)}
                >
                  <Trash2 className="h-3.5 w-3.5" />
                </Button>
              </div>
            ),
          },
        ]
      : []),
  ];

  return (
    <div className="space-y-4">
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
        <KpiCard
          label={isId ? 'Total Unit Fungsional' : 'Functional Units'}
          value={String(units.length)}
          isLoading={unitsQuery.isLoading}
        />
        <KpiCard
          label={isId ? 'Unit Aktif' : 'Active Units'}
          value={String(activeUnitCount)}
          accent="emerald"
          isLoading={unitsQuery.isLoading}
        />
        <KpiCard
          label={isId ? 'Relasi Fungsional' : 'Functional Assignments'}
          value={String(assignments.length)}
          accent="sky"
          isLoading={assignmentsQuery.isLoading}
        />
      </div>

      <section
        aria-labelledby="functional-units-heading"
        className="space-y-3 rounded-md border border-[var(--border-subtle)] bg-[var(--surface-card)] p-3"
      >
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h2
              id="functional-units-heading"
              className="text-sm font-semibold text-[var(--text-primary)]"
            >
              {isId ? 'Unit Fungsional' : 'Functional Units'}
            </h2>
            <p className="text-xs text-[var(--text-muted)]">
              {isId
                ? 'Tetapkan Company Code, Controlling Area, Plant, Storage Location, Purchasing Org, Sales Org, dan lainnya.'
                : 'Define Company Code, Controlling Area, Plant, Storage Location, Purchasing Org, Sales Org, and more.'}
            </p>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <div className="w-48">
              <Select
                aria-label={isId ? 'Filter tipe unit' : 'Filter unit type'}
                value={unitTypeFilter}
                onValueChange={setUnitTypeFilter}
                options={[
                  { value: 'ALL', label: isId ? 'Semua Tipe' : 'All Types' },
                  ...FUNCTIONAL_UNIT_TYPES.map((t) => ({
                    value: t,
                    label: humanizeType(t),
                  })),
                ]}
              />
            </div>
            {canWrite && (
              <Button size="sm" onClick={openCreateUnit}>
                <Plus className="mr-1.5 h-4 w-4" />
                {isId ? 'Unit Baru' : 'New Unit'}
              </Button>
            )}
          </div>
        </div>
        <VirtualizedTable
          data={filteredUnits}
          columns={unitColumns}
          getRowId={(r) => r.id}
          tableHeight={280}
          isLoading={unitsQuery.isLoading}
          error={unitsQuery.error}
          onRetry={() => void unitsQuery.refetch()}
          emptyTitle={
            isId ? 'Belum ada unit fungsional' : 'No functional units defined'
          }
          emptyDescription={
            isId
              ? 'Buat Company Code terlebih dahulu, lalu Plant, Storage Location, dan unit turunan lainnya.'
              : 'Create a Company Code first, then plants, storage locations, and dependent units.'
          }
        />
      </section>

      <section
        aria-labelledby="functional-assignments-heading"
        className="space-y-3 rounded-md border border-[var(--border-subtle)] bg-[var(--surface-card)] p-3"
      >
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h2
              id="functional-assignments-heading"
              className="text-sm font-semibold text-[var(--text-primary)]"
            >
              {isId ? 'Relasi Struktur Fungsional' : 'Functional Assignments'}
            </h2>
            <p className="text-xs text-[var(--text-muted)]">
              {isId
                ? 'Hubungkan unit sumber ke unit target sesuai pasangan tipe yang valid.'
                : 'Link source units to target units using valid type pairs.'}
            </p>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <div className="w-60">
              <Select
                aria-label={isId ? 'Filter tipe relasi' : 'Filter assignment type'}
                value={assignmentTypeFilter}
                onValueChange={setAssignmentTypeFilter}
                options={[
                  { value: 'ALL', label: isId ? 'Semua Relasi' : 'All Assignments' },
                  ...FUNCTIONAL_ASSIGNMENT_TYPES.map((t) => ({
                    value: t,
                    label: humanizeType(t),
                  })),
                ]}
              />
            </div>
            {canWrite && (
              <Button size="sm" onClick={openCreateAssignment}>
                <Plus className="mr-1.5 h-4 w-4" />
                {isId ? 'Relasi Baru' : 'New Assignment'}
              </Button>
            )}
          </div>
        </div>
        <VirtualizedTable
          data={filteredAssignments}
          columns={assignmentColumns}
          getRowId={(r) => r.id}
          tableHeight={260}
          isLoading={assignmentsQuery.isLoading}
          error={assignmentsQuery.error}
          onRetry={() => void assignmentsQuery.refetch()}
          emptyTitle={
            isId ? 'Belum ada relasi fungsional' : 'No functional assignments yet'
          }
          emptyDescription={
            isId
              ? 'Tambahkan relasi seperti Company Code ke Plant atau Plant ke Storage Location.'
              : 'Add relationships such as Company Code to Plant or Plant to Storage Location.'
          }
        />
      </section>

      <AppDialog
        open={unitDialogOpen}
        onOpenChange={setUnitDialogOpen}
        title={
          editingUnit
            ? `${isId ? 'Ubah' : 'Edit'} ${editingUnit.code}`
            : isId
              ? 'Unit Fungsional Baru'
              : 'New Functional Unit'
        }
        size="md"
        footer={
          <div className="flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setUnitDialogOpen(false)}>
              {isId ? 'Batal' : 'Cancel'}
            </Button>
            <Button
              type="submit"
              form="functional-unit-form"
              disabled={createUnitMutation.isPending || updateUnitMutation.isPending}
            >
              {editingUnit ? (isId ? 'Simpan' : 'Save Changes') : isId ? 'Buat' : 'Create'}
            </Button>
          </div>
        }
      >
        <form
          id="functional-unit-form"
          className="space-y-4"
          onSubmit={(e) => {
            e.preventDefault();
            void handleSaveUnit();
          }}
        >
          {unitFormError && (
            <p
              role="alert"
              className="rounded-md border border-bad-border bg-bad-soft px-3 py-2 text-xs font-medium text-bad"
            >
              {unitFormError}
            </p>
          )}
          <FormField label={isId ? 'Tipe Unit' : 'Unit Type'} htmlFor="functional-unit-type" required>
            <Select
              id="functional-unit-type"
              value={unitType}
              disabled={Boolean(editingUnit)}
              onValueChange={(next) => setUnitType(next as FunctionalUnitType)}
              options={FUNCTIONAL_UNIT_TYPES.map((t) => ({
                value: t,
                label: humanizeType(t),
              }))}
            />
          </FormField>
          <FormField label="Code" htmlFor="functional-unit-code" required>
            <Input
              id="functional-unit-code"
              value={unitCode}
              disabled={Boolean(editingUnit)}
              onChange={(e) => setUnitCode(e.target.value)}
              placeholder="CC01 / P01"
            />
          </FormField>
          <FormField label="Name" htmlFor="functional-unit-name" required>
            <Input
              id="functional-unit-name"
              value={unitName}
              onChange={(e) => setUnitName(e.target.value)}
              placeholder={isId ? 'Contoh: Plant Jakarta' : 'e.g. Jakarta Plant'}
            />
          </FormField>
          <FormField
            label={isId ? 'Entitas Organisasi (Opsional)' : 'Organization Reference (Optional)'}
          >
            <Combobox
              value={unitOrgRefId}
              onValueChange={setUnitOrgRefId}
              allowClear
              options={orgList.map((org) => ({
                value: org.id,
                label: `${org.code} — ${org.name}`,
              }))}
              placeholder={isId ? 'Tidak ditautkan' : 'Not linked'}
            />
          </FormField>
          <label className="flex cursor-pointer items-center gap-2 text-sm text-[var(--text-primary)]">
            <input
              type="checkbox"
              className="h-4 w-4 rounded"
              checked={unitActive}
              onChange={(e) => setUnitActive(e.target.checked)}
            />
            <span>{isId ? 'Unit aktif' : 'Unit is active'}</span>
          </label>
        </form>
      </AppDialog>

      <AppDialog
        open={assignmentDialogOpen}
        onOpenChange={setAssignmentDialogOpen}
        title={isId ? 'Relasi Fungsional Baru' : 'New Functional Assignment'}
        size="md"
        footer={
          <div className="flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setAssignmentDialogOpen(false)}>
              {isId ? 'Batal' : 'Cancel'}
            </Button>
            <Button
              type="submit"
              form="functional-assignment-form"
              disabled={createAssignmentMutation.isPending}
            >
              {isId ? 'Buat' : 'Create'}
            </Button>
          </div>
        }
      >
        <form
          id="functional-assignment-form"
          className="space-y-4"
          onSubmit={(e) => {
            e.preventDefault();
            void handleSaveAssignment();
          }}
        >
          {assignmentFormError && (
            <p
              role="alert"
              className="rounded-md border border-bad-border bg-bad-soft px-3 py-2 text-xs font-medium text-bad"
            >
              {assignmentFormError}
            </p>
          )}
          <FormField
            label={isId ? 'Tipe Relasi' : 'Assignment Type'}
            htmlFor="functional-assignment-type"
            required
          >
            <Select
              id="functional-assignment-type"
              value={assignmentType}
              onValueChange={(next) => {
                setAssignmentType(next as FunctionalAssignmentType);
                setSourceUnitId('');
                setTargetUnitId('');
              }}
              options={FUNCTIONAL_ASSIGNMENT_TYPES.map((t) => ({
                value: t,
                label: humanizeType(t),
              }))}
            />
          </FormField>
          <FormField
            label={isId ? 'Unit Sumber' : 'Source Unit'}
            htmlFor="functional-assignment-source"
            required
          >
            <Select
              id="functional-assignment-source"
              value={sourceUnitId}
              onValueChange={setSourceUnitId}
              options={sourceOptions}
              placeholder={
                sourceOptions.length === 0
                  ? isId
                    ? 'Belum ada unit dengan tipe sumber'
                    : 'No units of source type exist'
                  : isId
                    ? 'Pilih unit sumber...'
                    : 'Choose source unit...'
              }
            />
          </FormField>
          <FormField
            label={isId ? 'Unit Target' : 'Target Unit'}
            htmlFor="functional-assignment-target"
            required
          >
            <Select
              id="functional-assignment-target"
              value={targetUnitId}
              onValueChange={setTargetUnitId}
              options={targetOptions}
              placeholder={
                targetOptions.length === 0
                  ? isId
                    ? 'Belum ada unit dengan tipe target'
                    : 'No units of target type exist'
                  : isId
                    ? 'Pilih unit target...'
                    : 'Choose target unit...'
              }
            />
          </FormField>
        </form>
      </AppDialog>

      <AppDialog
        open={Boolean(deleteUnitTarget)}
        onOpenChange={(open) => {
          if (!open) setDeleteUnitTarget(null);
        }}
        title={isId ? 'Hapus Unit Fungsional' : 'Delete Functional Unit'}
        description={
          isId
            ? 'Unit yang masih dipakai relasi aktif tidak dapat dihapus (HTTP 409 HAS_ASSIGNMENTS).'
            : 'Units still referenced by active assignments cannot be deleted (HTTP 409 HAS_ASSIGNMENTS).'
        }
        size="sm"
        footer={
          <div className="flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setDeleteUnitTarget(null)}>
              {isId ? 'Batal' : 'Cancel'}
            </Button>
            <Button
              variant="danger"
              onClick={() => void handleDeleteUnit()}
              disabled={deleteUnitMutation.isPending}
            >
              {isId ? 'Hapus' : 'Delete'}
            </Button>
          </div>
        }
      >
        {deleteUnitTarget && (
          <div className="rounded-md border border-bad-border bg-bad-soft p-3 font-mono text-sm">
            {deleteUnitTarget.unitType} · {deleteUnitTarget.code}: {deleteUnitTarget.name}
          </div>
        )}
      </AppDialog>

      <AppDialog
        open={Boolean(deleteAssignmentTarget)}
        onOpenChange={(open) => {
          if (!open) setDeleteAssignmentTarget(null);
        }}
        title={isId ? 'Hapus Relasi Fungsional' : 'Delete Functional Assignment'}
        description={
          isId
            ? 'Relasi yang dihapus akan mengirim event org.functional_assignment.upserted dengan deleted=true.'
            : 'Deleting an assignment emits org.functional_assignment.upserted with deleted=true.'
        }
        size="sm"
        footer={
          <div className="flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setDeleteAssignmentTarget(null)}>
              {isId ? 'Batal' : 'Cancel'}
            </Button>
            <Button
              variant="danger"
              onClick={() => void handleDeleteAssignment()}
              disabled={deleteAssignmentMutation.isPending}
            >
              {isId ? 'Hapus' : 'Delete'}
            </Button>
          </div>
        }
      >
        {deleteAssignmentTarget && (
          <div className="rounded-md border border-bad-border bg-bad-soft p-3 text-sm">
            {humanizeType(deleteAssignmentTarget.assignmentType)}: {deleteAssignmentTarget.sourceCode}{' '}
            → {deleteAssignmentTarget.targetCode}
          </div>
        )}
      </AppDialog>
    </div>
  );
}
