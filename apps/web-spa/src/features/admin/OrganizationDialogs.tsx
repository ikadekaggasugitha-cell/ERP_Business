import { useEffect } from 'react';
import { Controller, useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { toast } from 'sonner';
import { AppDialog } from '../../components/ui/AppDialog';
import { Button } from '../../components/ui/Button';
import { Combobox } from '../../components/ui/Combobox';
import { FormField } from '../../components/ui/FormField';
import { Input } from '../../components/ui/Input';
import { Select } from '../../components/ui/Select';
import { applyApiErrorsToForm, extractApiFieldErrors } from '../../lib/api';
import { todayIso } from '../../lib/feature-utils';
import {
  createOrgTypeSchema,
  orgFormSchema,
  useCreateOrgMutation,
  useCreateOrgTypeMutation,
  useDeleteOrgMutation,
  useUpdateOrgMutation,
  type CreateOrgTypeValues,
  type OrgFormValues,
  type OrgRecord,
  type OrgType,
} from './admin-api';

interface OrganizationDialogsProps {
  isId: boolean;
  resourceMode: 'organizations' | 'org-units';
  orgTypes: OrgType[];
  orgList: OrgRecord[];
  orgDialogOpen: boolean;
  onOrgDialogOpenChange: (open: boolean) => void;
  editingOrg: OrgRecord | null;
  typeDialogOpen: boolean;
  onTypeDialogOpenChange: (open: boolean) => void;
  deleteTarget: OrgRecord | null;
  onDeleteTargetChange: (org: OrgRecord | null) => void;
  onDeletedOrg: (id: string) => void;
}

export function OrganizationDialogs({
  isId,
  resourceMode,
  orgTypes,
  orgList,
  orgDialogOpen,
  onOrgDialogOpenChange,
  editingOrg,
  typeDialogOpen,
  onTypeDialogOpenChange,
  deleteTarget,
  onDeleteTargetChange,
  onDeletedOrg,
}: OrganizationDialogsProps) {
  const createTypeMutation = useCreateOrgTypeMutation();
  const createOrgMutation = useCreateOrgMutation(resourceMode);
  const updateOrgMutation = useUpdateOrgMutation(resourceMode);
  const deleteOrgMutation = useDeleteOrgMutation(resourceMode);

  const orgForm = useForm<OrgFormValues>({
    resolver: zodResolver(orgFormSchema),
    defaultValues: {
      code: '',
      name: '',
      organizationTypeId: '',
      parentId: '',
      effectiveFrom: todayIso(),
      effectiveTo: '',
    },
  });

  const typeForm = useForm<CreateOrgTypeValues>({
    resolver: zodResolver(createOrgTypeSchema),
    defaultValues: { code: '', name: '', levelHint: 1 },
  });

  useEffect(() => {
    if (!orgDialogOpen) return;
    if (editingOrg) {
      orgForm.reset({
        code: editingOrg.code,
        name: editingOrg.name,
        organizationTypeId: editingOrg.organizationTypeId,
        parentId: editingOrg.parentId ?? '',
        effectiveFrom: editingOrg.effectiveFrom,
        effectiveTo: editingOrg.effectiveTo ?? '',
      });
    } else {
      orgForm.reset({
        code: '',
        name: '',
        organizationTypeId: orgTypes[0]?.id ?? '',
        parentId: '',
        effectiveFrom: todayIso(),
        effectiveTo: '',
      });
    }
  }, [editingOrg, orgDialogOpen, orgForm, orgTypes]);

  useEffect(() => {
    if (!typeDialogOpen) return;
    typeForm.reset({ code: '', name: '', levelHint: 1 });
  }, [typeDialogOpen, typeForm]);

  const handleSaveOrg = async (values: OrgFormValues) => {
    try {
      if (editingOrg) {
        await updateOrgMutation.mutateAsync({
          id: editingOrg.id,
          rowVersion: editingOrg.rowVersion,
          values,
        });
        toast.success(isId ? 'Organisasi diperbarui.' : 'Organization updated.');
      } else {
        await createOrgMutation.mutateAsync(values);
        toast.success(isId ? 'Organisasi dibuat.' : 'Organization created.');
      }
      onOrgDialogOpenChange(false);
    } catch (err) {
      toast.error(applyApiErrorsToForm(err, orgForm.setError));
    }
  };

  const handleSaveType = async (values: CreateOrgTypeValues) => {
    try {
      await createTypeMutation.mutateAsync(values);
      toast.success(isId ? 'Tipe organisasi dibuat.' : 'Organization type created.');
      onTypeDialogOpenChange(false);
    } catch (err) {
      toast.error(applyApiErrorsToForm(err, typeForm.setError));
    }
  };

  const handleConfirmDelete = async () => {
    if (!deleteTarget) return;
    try {
      await deleteOrgMutation.mutateAsync({
        id: deleteTarget.id,
        rowVersion: deleteTarget.rowVersion,
      });
      toast.success(isId ? 'Organisasi dihapus.' : 'Organization deleted.');
      const deletedId = deleteTarget.id;
      onDeleteTargetChange(null);
      onDeletedOrg(deletedId);
    } catch (err) {
      toast.error(extractApiFieldErrors(err).message);
    }
  };

  return (
    <>
      <AppDialog
        open={orgDialogOpen}
        onOpenChange={onOrgDialogOpenChange}
        title={editingOrg ? `Edit ${editingOrg.code}` : 'New Organization / Unit'}
        size="lg"
        footer={
          <div className="flex justify-end gap-2">
            <Button variant="secondary" onClick={() => onOrgDialogOpenChange(false)}>
              Cancel
            </Button>
            <Button
              type="submit"
              form="org-unit-form"
              disabled={createOrgMutation.isPending || updateOrgMutation.isPending}
            >
              {editingOrg ? 'Save Changes' : 'Create'}
            </Button>
          </div>
        }
      >
        <form
          id="org-unit-form"
          onSubmit={orgForm.handleSubmit(handleSaveOrg)}
          className="grid grid-cols-1 gap-4 sm:grid-cols-2"
        >
          <FormField
            label="Code"
            htmlFor="org-code"
            error={orgForm.formState.errors.code?.message}
            required
          >
            <Input id="org-code" disabled={Boolean(editingOrg)} {...orgForm.register('code')} />
          </FormField>

          <FormField
            label="Name"
            htmlFor="org-name"
            error={orgForm.formState.errors.name?.message}
            required
          >
            <Input id="org-name" {...orgForm.register('name')} />
          </FormField>

          <FormField
            label="Organization Type"
            error={orgForm.formState.errors.organizationTypeId?.message}
            required
          >
            <Controller
              control={orgForm.control}
              name="organizationTypeId"
              render={({ field }) => (
                <Select
                  value={field.value}
                  onValueChange={field.onChange}
                  options={orgTypes.map((t) => ({
                    value: t.id,
                    label: `${t.code} — ${t.name}`,
                  }))}
                  placeholder="Choose type..."
                />
              )}
            />
          </FormField>

          <FormField
            label="Parent Unit (Optional)"
            error={orgForm.formState.errors.parentId?.message}
          >
            <Controller
              control={orgForm.control}
              name="parentId"
              render={({ field }) => (
                <Combobox
                  value={field.value ?? ''}
                  onValueChange={field.onChange}
                  allowClear
                  disabled={Boolean(editingOrg)}
                  options={orgList
                    .filter((o) => o.id !== editingOrg?.id)
                    .map((o) => ({ value: o.id, label: `${o.code} — ${o.name}` }))}
                  placeholder="Top-level root (none)"
                />
              )}
            />
          </FormField>

          <FormField
            label="Effective From"
            htmlFor="org-eff-from"
            error={orgForm.formState.errors.effectiveFrom?.message}
          >
            <Input id="org-eff-from" type="date" {...orgForm.register('effectiveFrom')} />
          </FormField>

          <FormField
            label="Effective To (Optional)"
            htmlFor="org-eff-to"
            error={orgForm.formState.errors.effectiveTo?.message}
          >
            <Input id="org-eff-to" type="date" {...orgForm.register('effectiveTo')} />
          </FormField>

          {!editingOrg && (
            <>
              <div className="sm:col-span-2 border-t border-[var(--border-subtle)] pt-3">
                <p className="text-xs font-semibold uppercase tracking-wider text-[var(--text-secondary)]">
                  {isId
                    ? 'Metadata Lokasi Fisik (Site / Place — Opsional)'
                    : 'Physical Site / Place Metadata (Optional)'}
                </p>
              </div>
              <FormField label={isId ? 'Alamat' : 'Address'} htmlFor="org-address">
                <Input
                  id="org-address"
                  placeholder="Jl. Sudirman No. 1"
                  {...orgForm.register('address')}
                />
              </FormField>
              <FormField label={isId ? 'Kota' : 'City'} htmlFor="org-city">
                <Input
                  id="org-city"
                  placeholder="Jakarta Selatan"
                  {...orgForm.register('city')}
                />
              </FormField>
              <FormField label={isId ? 'Provinsi' : 'Province'} htmlFor="org-province">
                <Input
                  id="org-province"
                  placeholder="DKI Jakarta"
                  {...orgForm.register('province')}
                />
              </FormField>
              <FormField label="PIC / Penanggung Jawab" htmlFor="org-pic-name">
                <Input
                  id="org-pic-name"
                  placeholder="Nama PIC lokasi"
                  {...orgForm.register('picName')}
                />
              </FormField>
              <FormField label={isId ? 'Telepon PIC' : 'PIC Phone'} htmlFor="org-pic-phone">
                <Input
                  id="org-pic-phone"
                  placeholder="+62 812..."
                  {...orgForm.register('picPhone')}
                />
              </FormField>

              <div className="sm:col-span-2 flex flex-col gap-2 rounded-lg border border-[var(--border-subtle)] bg-[var(--surface-muted)]/40 p-3 text-xs">
                <label className="flex items-center gap-2 cursor-pointer">
                  <input
                    type="checkbox"
                    className="h-4 w-4 rounded"
                    {...orgForm.register('autoProvisionWarehouse')}
                  />
                  <span>
                    {isId
                      ? 'Otomatis buat Gudang (Warehouse) di Inventory untuk Site/Place/Cabang ini'
                      : 'Auto-provision Inventory Warehouse for this Site/Place/Branch'}
                  </span>
                </label>
                <label className="flex items-center gap-2 cursor-pointer">
                  <input
                    type="checkbox"
                    className="h-4 w-4 rounded"
                    {...orgForm.register('autoProvisionCostCenter')}
                  />
                  <span>
                    {isId
                      ? 'Otomatis buat Cost Center di Dimension untuk Divisi/Proyek ini'
                      : 'Auto-provision Dimension Cost Center for this Division/Project'}
                  </span>
                </label>
              </div>
            </>
          )}
        </form>
      </AppDialog>

      <AppDialog
        open={typeDialogOpen}
        onOpenChange={onTypeDialogOpenChange}
        title="New Organization Type"
        size="md"
        footer={
          <div className="flex justify-end gap-2">
            <Button variant="secondary" onClick={() => onTypeDialogOpenChange(false)}>
              Cancel
            </Button>
            <Button type="submit" form="org-type-form" disabled={createTypeMutation.isPending}>
              Create Type
            </Button>
          </div>
        }
      >
        <form
          id="org-type-form"
          onSubmit={typeForm.handleSubmit(handleSaveType)}
          className="space-y-4"
        >
          <FormField
            label="Type Code"
            htmlFor="org-type-code"
            error={typeForm.formState.errors.code?.message}
            required
          >
            <Input id="org-type-code" placeholder="BRANCH" {...typeForm.register('code')} />
          </FormField>
          <FormField
            label="Type Name"
            htmlFor="org-type-name"
            error={typeForm.formState.errors.name?.message}
            required
          >
            <Input
              id="org-type-name"
              placeholder="Regional Branch"
              {...typeForm.register('name')}
            />
          </FormField>
          <FormField label="Hierarchy Level Hint" htmlFor="org-type-level">
            <Input
              id="org-type-level"
              type="number"
              min={0}
              max={99}
              {...typeForm.register('levelHint', { valueAsNumber: true })}
            />
          </FormField>
        </form>
      </AppDialog>

      <AppDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(nextOpen) => {
          if (!nextOpen) onDeleteTargetChange(null);
        }}
        title="Delete Organization Unit"
        description="Units with child descendants cannot be deleted (HTTP 409 HAS_CHILDREN)."
        size="sm"
        footer={
          <div className="flex justify-end gap-2">
            <Button variant="secondary" onClick={() => onDeleteTargetChange(null)}>
              Cancel
            </Button>
            <Button
              variant="danger"
              onClick={handleConfirmDelete}
              disabled={deleteOrgMutation.isPending}
            >
              Delete
            </Button>
          </div>
        }
      >
        {deleteTarget && (
          <div className="rounded-lg border border-rose-500/20 bg-rose-500/5 p-3 text-sm font-mono">
            {deleteTarget.code} — {deleteTarget.name}
          </div>
        )}
      </AppDialog>
    </>
  );
}
