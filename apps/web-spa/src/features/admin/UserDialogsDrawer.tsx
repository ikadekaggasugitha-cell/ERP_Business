import { useEffect, useState } from 'react';
import { Controller, useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Trash2 } from 'lucide-react';
import { toast } from 'sonner';
import { AppDialog } from '../../components/ui/AppDialog';
import { Button } from '../../components/ui/Button';
import { Combobox } from '../../components/ui/Combobox';
import { EmptyState } from '../../components/ui/EmptyState';
import { ErrorState } from '../../components/ui/ErrorState';
import { FormField } from '../../components/ui/FormField';
import { Input } from '../../components/ui/Input';
import { Select } from '../../components/ui/Select';
import { SideDrawer } from '../../components/ui/SideDrawer';
import { applyApiErrorsToForm, extractApiFieldErrors } from '../../lib/api';
import {
  useAssignUserRoleMutation,
  useCreateUserMutation,
  useDeleteUserMutation,
  useDisableUserMutation,
  useProvisionUserMutation,
  useRevokeUserRoleMutation,
  useUpdateUserMutation,
  useUserRolesQuery,
  userFormSchema,
  type AdminUser,
  type OrgRecord,
  type ProvisionAssignmentInput,
  type SecurityRole,
  type UserFormValues,
} from './admin-api';

interface UserDialogsDrawerProps {
  orgId: string | undefined;
  isId: boolean;
  canWrite: boolean;
  roles: SecurityRole[];
  delegatableRoles: SecurityRole[];
  organizations: OrgRecord[];
  roleMap: Map<string, string>;
  orgMap: Map<string, string>;
  userDialogOpen: boolean;
  onUserDialogOpenChange: (open: boolean) => void;
  editingUser: AdminUser | null;
  disableTarget: AdminUser | null;
  onDisableTargetChange: (u: AdminUser | null) => void;
  deleteTarget: AdminUser | null;
  onDeleteTargetChange: (u: AdminUser | null) => void;
  rolesDrawerUser: AdminUser | null;
  onRolesDrawerUserChange: (u: AdminUser | null) => void;
}

export function UserDialogsDrawer({
  orgId,
  isId,
  canWrite,
  roles,
  delegatableRoles,
  organizations,
  roleMap,
  orgMap,
  userDialogOpen,
  onUserDialogOpenChange,
  editingUser,
  disableTarget,
  onDisableTargetChange,
  deleteTarget,
  onDeleteTargetChange,
  rolesDrawerUser,
  onRolesDrawerUserChange,
}: UserDialogsDrawerProps) {
  const [assignRoleId, setAssignRoleId] = useState('');
  const [assignOrgId, setAssignOrgId] = useState('');
  const [provisionRows, setProvisionRows] = useState<ProvisionAssignmentInput[]>([]);
  const [deleteConfirmInput, setDeleteConfirmInput] = useState('');

  const userRolesQuery = useUserRolesQuery(orgId, rolesDrawerUser?.id ?? null);
  const createUser = useCreateUserMutation();
  const provisionUser = useProvisionUserMutation();
  const updateUser = useUpdateUserMutation();
  const disableUser = useDisableUserMutation();
  const deleteUser = useDeleteUserMutation();
  const assignRole = useAssignUserRoleMutation(rolesDrawerUser?.id ?? '');
  const revokeRole = useRevokeUserRoleMutation(rolesDrawerUser?.id ?? '');

  const assignedRoles = userRolesQuery.data ?? [];

  const userForm = useForm<UserFormValues>({
    resolver: zodResolver(userFormSchema),
    defaultValues: {
      username: '',
      email: '',
      fullName: '',
      defaultOrganizationId: orgId ?? '',
    },
  });

  useEffect(() => {
    if (!userDialogOpen) return;
    if (editingUser) {
      userForm.reset({
        username: editingUser.username,
        email: editingUser.email,
        fullName: editingUser.fullName,
        defaultOrganizationId: editingUser.defaultOrganizationId ?? '',
      });
    } else {
      userForm.reset({
        username: '',
        email: '',
        fullName: '',
        defaultOrganizationId: orgId ?? '',
      });
      const defaultRole = delegatableRoles[0];
      setProvisionRows(
        defaultRole && orgId
          ? [{ organizationRefId: orgId, roleId: defaultRole.id, roleCode: defaultRole.code }]
          : [],
      );
    }
  }, [delegatableRoles, editingUser, orgId, userDialogOpen, userForm]);

  useEffect(() => {
    setDeleteConfirmInput('');
  }, [deleteTarget?.id]);

  useEffect(() => {
    if (rolesDrawerUser) {
      setAssignRoleId(delegatableRoles[0]?.id ?? roles[0]?.id ?? '');
      setAssignOrgId(rolesDrawerUser.defaultOrganizationId ?? orgId ?? '');
    }
  }, [delegatableRoles, orgId, roles, rolesDrawerUser]);

  const handleSaveUser = async (values: UserFormValues) => {
    try {
      if (editingUser) {
        await updateUser.mutateAsync({
          id: editingUser.id,
          rowVersion: editingUser.rowVersion,
          values,
        });
        toast.success(isId ? 'Pengguna diperbarui.' : 'User updated.');
      } else if (provisionRows.length > 0) {
        const validAssigns = provisionRows
          .filter((row) => row.roleId && row.organizationRefId)
          .map((row) => ({
            ...row,
            roleCode: roles.find((r) => r.id === row.roleId)?.code ?? row.roleCode,
          }));
        await provisionUser.mutateAsync({ ...values, assignments: validAssigns });
        toast.success(
          isId
            ? 'Pengguna beserta penugasan divisi/site & peran berhasil dibuat.'
            : 'User provisioned with division/site & role assignments.',
        );
      } else {
        await createUser.mutateAsync(values);
        toast.success(isId ? 'Pengguna dibuat.' : 'User created.');
      }
      onUserDialogOpenChange(false);
    } catch (err) {
      toast.error(applyApiErrorsToForm(err, userForm.setError));
    }
  };

  const handleConfirmDisable = async () => {
    if (!disableTarget) return;
    try {
      await disableUser.mutateAsync({
        id: disableTarget.id,
        rowVersion: disableTarget.rowVersion,
      });
      toast.success(isId ? 'Pengguna dinonaktifkan.' : 'User disabled.');
      onDisableTargetChange(null);
    } catch (err) {
      toast.error(extractApiFieldErrors(err).message);
    }
  };

  const handleConfirmDelete = async () => {
    if (!deleteTarget || deleteConfirmInput.trim() !== deleteTarget.username) return;
    try {
      await deleteUser.mutateAsync({
        id: deleteTarget.id,
        rowVersion: deleteTarget.rowVersion,
      });
      toast.success(
        isId
          ? `Akun ${deleteTarget.username} dihapus.`
          : `User account ${deleteTarget.username} deleted.`,
      );
      if (rolesDrawerUser?.id === deleteTarget.id) {
        onRolesDrawerUserChange(null);
      }
      onDeleteTargetChange(null);
    } catch (err) {
      toast.error(extractApiFieldErrors(err).message);
    }
  };

  const handleAssignRole = async () => {
    if (!rolesDrawerUser || !assignRoleId) return;
    const matchedRole = roles.find((r) => r.id === assignRoleId);
    try {
      await assignRole.mutateAsync({
        roleId: assignRoleId,
        roleCode: matchedRole?.code,
        organizationRefId: assignOrgId,
      });
      toast.success(isId ? 'Peran ditambahkan ke pengguna.' : 'Role assigned to user.');
    } catch (err) {
      toast.error(extractApiFieldErrors(err).message);
    }
  };

  const handleRevokeRole = async (roleId: string) => {
    try {
      await revokeRole.mutateAsync({ roleId });
      toast.success(isId ? 'Peran dicabut.' : 'Role assignment revoked.');
    } catch (err) {
      toast.error(extractApiFieldErrors(err).message);
    }
  };

  return (
    <>
      <AppDialog
        open={userDialogOpen}
        onOpenChange={onUserDialogOpenChange}
        title={editingUser ? `Edit ${editingUser.username}` : 'Create User'}
        size="md"
        footer={
          <div className="flex justify-end gap-2">
            <Button variant="secondary" onClick={() => onUserDialogOpenChange(false)}>
              Cancel
            </Button>
            <Button
              type="submit"
              form="admin-user-form"
              disabled={createUser.isPending || updateUser.isPending}
            >
              {editingUser ? 'Save Changes' : 'Create User'}
            </Button>
          </div>
        }
      >
        <form
          id="admin-user-form"
          onSubmit={userForm.handleSubmit(handleSaveUser)}
          className="space-y-4"
        >
          <FormField
            label="Username"
            htmlFor="usr-username"
            error={userForm.formState.errors.username?.message}
            required
          >
            <Input
              id="usr-username"
              disabled={Boolean(editingUser)}
              {...userForm.register('username')}
            />
          </FormField>

          <FormField
            label="Full Name"
            htmlFor="usr-fullname"
            error={userForm.formState.errors.fullName?.message}
            required
          >
            <Input id="usr-fullname" {...userForm.register('fullName')} />
          </FormField>

          <FormField
            label="Email"
            htmlFor="usr-email"
            error={userForm.formState.errors.email?.message}
            required
          >
            <Input id="usr-email" type="email" {...userForm.register('email')} />
          </FormField>

          <FormField
            label={isId ? 'Default Divisi / Site' : 'Default Organization / Division'}
            error={userForm.formState.errors.defaultOrganizationId?.message}
          >
            <Controller
              control={userForm.control}
              name="defaultOrganizationId"
              render={({ field }) => (
                <Combobox
                  value={field.value ?? ''}
                  onValueChange={field.onChange}
                  allowClear
                  options={organizations.map((o) => ({
                    value: o.id,
                    label: `${o.code} — ${o.name}`,
                  }))}
                  placeholder={
                    isId ? 'Pilih divisi atau site utama...' : 'Select default organization...'
                  }
                />
              )}
            />
          </FormField>

          {!editingUser && (
            <div className="space-y-2 border-t border-[var(--border-subtle)] pt-3">
              <div className="flex items-center justify-between">
                <span className="text-xs font-medium text-ink-muted">
                  {isId ? 'Penugasan Divisi / Site & Peran' : 'Division / Site & Role Assignments'}
                </span>
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  onClick={() => {
                    const fallbackRole = delegatableRoles[0];
                    setProvisionRows((prev) => [
                      ...prev,
                      {
                        organizationRefId: orgId ?? organizations[0]?.id ?? '',
                        roleId: fallbackRole?.id ?? '',
                        roleCode: fallbackRole?.code,
                      },
                    ]);
                  }}
                >
                  + {isId ? 'Tambah Divisi/Site' : 'Add Assignment'}
                </Button>
              </div>
              {provisionRows.map((row, idx) => (
                <div key={idx} className="grid grid-cols-1 gap-2 sm:grid-cols-12 items-center">
                  <div className="sm:col-span-6">
                    <Combobox
                      value={row.organizationRefId}
                      onValueChange={(val) =>
                        setProvisionRows((prev) =>
                          prev.map((item, i) =>
                            i === idx ? { ...item, organizationRefId: val } : item,
                          ),
                        )
                      }
                      options={organizations.map((o) => ({
                        value: o.id,
                        label: `${o.code} — ${o.name}`,
                      }))}
                      placeholder={isId ? 'Pilih Divisi / Site...' : 'Select Division / Site...'}
                    />
                  </div>
                  <div className="sm:col-span-5">
                    <Select
                      value={row.roleId}
                      onValueChange={(val) => {
                        const r = delegatableRoles.find((x) => x.id === val);
                        setProvisionRows((prev) =>
                          prev.map((item, i) =>
                            i === idx ? { ...item, roleId: val, roleCode: r?.code } : item,
                          ),
                        );
                      }}
                      options={delegatableRoles.map((r) => ({
                        value: r.id,
                        label: `${r.code} — ${r.name}`,
                      }))}
                      placeholder={isId ? 'Pilih Peran...' : 'Select Role...'}
                    />
                  </div>
                  <div className="sm:col-span-1 flex justify-end">
                    <Button
                      type="button"
                      size="sm"
                      variant="ghost"
                      onClick={() => setProvisionRows((prev) => prev.filter((_, i) => i !== idx))}
                    >
                      ×
                    </Button>
                  </div>
                </div>
              ))}
            </div>
          )}
        </form>
      </AppDialog>

      <AppDialog
        open={Boolean(disableTarget)}
        onOpenChange={(nextOpen) => {
          if (!nextOpen) onDisableTargetChange(null);
        }}
        title="Disable User Account"
        description="Disabled accounts are set to Inactive and blocked from future authentication."
        size="sm"
        footer={
          <div className="flex justify-end gap-2">
            <Button variant="secondary" onClick={() => onDisableTargetChange(null)}>
              Cancel
            </Button>
            <Button
              variant="danger"
              onClick={handleConfirmDisable}
              disabled={disableUser.isPending}
            >
              Confirm Disable
            </Button>
          </div>
        }
      >
        {disableTarget && (
          <div className="rounded-lg border border-bad-border bg-bad-soft p-3 text-sm font-mono text-ink">
            {disableTarget.username} ({disableTarget.email})
          </div>
        )}
      </AppDialog>

      <AppDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(nextOpen) => {
          if (!nextOpen) onDeleteTargetChange(null);
        }}
        title={isId ? 'Hapus Akun Pengguna' : 'Delete User Account'}
        description={
          isId
            ? 'Menghapus akun akan mencabut akses login secara permanen dan menandai pengguna terhapus (jejak audit tetap tersimpan).'
            : 'Deleting this account permanently revokes login access and soft-deletes the user while preserving statutory audit trails.'
        }
        size="sm"
        footer={
          <div className="flex justify-end gap-2">
            <Button variant="secondary" onClick={() => onDeleteTargetChange(null)}>
              {isId ? 'Batal' : 'Cancel'}
            </Button>
            <Button
              variant="danger"
              onClick={handleConfirmDelete}
              isLoading={deleteUser.isPending}
              disabled={
                !deleteTarget ||
                deleteConfirmInput.trim() !== deleteTarget.username ||
                deleteUser.isPending
              }
            >
              {isId ? 'Hapus Akun' : 'Delete Account'}
            </Button>
          </div>
        }
      >
        {deleteTarget && (
          <div className="space-y-4">
            <div className="rounded-lg border border-bad-border bg-bad-soft p-3 text-xs space-y-1">
              <div className="font-semibold text-ink">{deleteTarget.fullName}</div>
              <div className="font-mono text-bad">{deleteTarget.username}</div>
              <div className="font-mono text-ink-muted">{deleteTarget.email}</div>
            </div>
            <FormField
              label={
                isId
                  ? `Ketik "${deleteTarget.username}" untuk mengonfirmasi`
                  : `Type "${deleteTarget.username}" to confirm`
              }
              htmlFor="admin-delete-user-confirm"
              required
            >
              <Input
                id="admin-delete-user-confirm"
                value={deleteConfirmInput}
                onChange={(e) => setDeleteConfirmInput(e.target.value)}
                placeholder={deleteTarget.username}
                autoComplete="off"
                className="font-mono text-xs"
              />
            </FormField>
          </div>
        )}
      </AppDialog>

      <SideDrawer
        open={Boolean(rolesDrawerUser)}
        onOpenChange={(nextOpen) => {
          if (!nextOpen) onRolesDrawerUserChange(null);
        }}
        title={rolesDrawerUser ? `Roles: ${rolesDrawerUser.fullName}` : 'User Role Assignments'}
        description={
          rolesDrawerUser ? `${rolesDrawerUser.username} · ${rolesDrawerUser.email}` : undefined
        }
        size="lg"
      >
        {rolesDrawerUser && (
          <div className="space-y-5">
            {canWrite && (
              <div className="space-y-3 rounded-xl border border-[var(--border-subtle)] bg-[var(--surface-subtle)] p-4">
                <div className="text-sm font-semibold text-[var(--text-primary)]">
                  Assign Role per Organization
                </div>
                <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                  <FormField label="Role">
                    <Combobox
                      value={assignRoleId}
                      onValueChange={setAssignRoleId}
                      options={delegatableRoles.map((r) => ({
                        value: r.id,
                        label: `${r.code} — ${r.name}`,
                      }))}
                      placeholder="Select role..."
                    />
                  </FormField>
                  <FormField label="Organization Scope">
                    <Combobox
                      value={assignOrgId}
                      onValueChange={setAssignOrgId}
                      allowClear
                      options={organizations.map((o) => ({
                        value: o.id,
                        label: `${o.code} — ${o.name}`,
                      }))}
                      placeholder="Active / Default organization..."
                    />
                  </FormField>
                </div>
                <div className="flex justify-end">
                  <Button
                    size="sm"
                    onClick={handleAssignRole}
                    disabled={!assignRoleId || assignRole.isPending}
                  >
                    Assign Role
                  </Button>
                </div>
              </div>
            )}

            {userRolesQuery.isLoading ? (
              <div className="h-24 animate-pulse rounded-xl bg-[var(--surface-muted)]" />
            ) : userRolesQuery.isError ? (
              <ErrorState
                error={userRolesQuery.error}
                onRetry={() => void userRolesQuery.refetch()}
              />
            ) : assignedRoles.length === 0 ? (
              <EmptyState title="No roles assigned to this user" />
            ) : (
              <div className="space-y-2">
                {assignedRoles.map((assignment) => (
                  <div
                    key={assignment.id}
                    className="flex items-center justify-between rounded-xl border border-[var(--border-subtle)] bg-[var(--surface-card)] px-4 py-3 text-sm"
                  >
                    <div>
                      <div className="font-medium text-[var(--text-primary)]">
                        {roleMap.get(assignment.roleId) ?? assignment.roleId}
                      </div>
                      <div className="font-mono text-xs text-[var(--text-muted)]">
                        Org: {orgMap.get(assignment.organizationRefId) ?? assignment.organizationRefId}
                      </div>
                    </div>
                    {canWrite && (
                      <Button
                        size="sm"
                        variant="danger"
                        aria-label={`Revoke role ${assignment.roleId}`}
                        onClick={() => handleRevokeRole(assignment.roleId)}
                        disabled={revokeRole.isPending}
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                      </Button>
                    )}
                  </div>
                ))}
              </div>
            )}
          </div>
        )}
      </SideDrawer>
    </>
  );
}
