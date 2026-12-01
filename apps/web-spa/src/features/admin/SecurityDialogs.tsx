import { useEffect } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { toast } from 'sonner';
import { AppDialog } from '../../components/ui/AppDialog';
import { Button } from '../../components/ui/Button';
import { FormField } from '../../components/ui/FormField';
import { Input } from '../../components/ui/Input';
import { applyApiErrorsToForm } from '../../lib/api';
import {
  permissionFormSchema,
  roleFormSchema,
  useCreatePermissionMutation,
  useCreateRoleMutation,
  useUpdateRoleMutation,
  type PermissionFormValues,
  type RoleFormValues,
  type SecurityRole,
} from './admin-api';

interface SecurityDialogsProps {
  roleDialogOpen: boolean;
  onRoleDialogOpenChange: (open: boolean) => void;
  editingRole: SecurityRole | null;
  onRoleCreated: (roleId: string) => void;
  permDialogOpen: boolean;
  onPermDialogOpenChange: (open: boolean) => void;
}

export function SecurityDialogs({
  roleDialogOpen,
  onRoleDialogOpenChange,
  editingRole,
  onRoleCreated,
  permDialogOpen,
  onPermDialogOpenChange,
}: SecurityDialogsProps) {
  const createRole = useCreateRoleMutation();
  const updateRole = useUpdateRoleMutation();
  const createPerm = useCreatePermissionMutation();

  const roleForm = useForm<RoleFormValues>({
    resolver: zodResolver(roleFormSchema),
    defaultValues: { code: '', name: '' },
  });

  const permForm = useForm<PermissionFormValues>({
    resolver: zodResolver(permissionFormSchema),
    defaultValues: { code: '', module: '', action: '' },
  });

  useEffect(() => {
    if (!roleDialogOpen) return;
    if (editingRole) {
      roleForm.reset({ code: editingRole.code, name: editingRole.name });
    } else {
      roleForm.reset({ code: '', name: '' });
    }
  }, [editingRole, roleDialogOpen, roleForm]);

  useEffect(() => {
    if (!permDialogOpen) return;
    permForm.reset({ code: '', module: '', action: '' });
  }, [permDialogOpen, permForm]);

  const handleSaveRole = async (values: RoleFormValues) => {
    try {
      if (editingRole) {
        await updateRole.mutateAsync({
          id: editingRole.id,
          rowVersion: editingRole.rowVersion,
          values,
        });
        toast.success('Role updated.');
      } else {
        const created = await createRole.mutateAsync(values);
        onRoleCreated(created.id);
        toast.success('Role created.');
      }
      onRoleDialogOpenChange(false);
    } catch (err) {
      toast.error(applyApiErrorsToForm(err, roleForm.setError));
    }
  };

  const handleSavePerm = async (values: PermissionFormValues) => {
    try {
      await createPerm.mutateAsync(values);
      toast.success('Permission created.');
      onPermDialogOpenChange(false);
    } catch (err) {
      toast.error(applyApiErrorsToForm(err, permForm.setError));
    }
  };

  return (
    <>
      <AppDialog
        open={roleDialogOpen}
        onOpenChange={onRoleDialogOpenChange}
        title={editingRole ? `Edit Role: ${editingRole.code}` : 'New Security Role'}
        size="md"
        footer={
          <div className="flex justify-end gap-2">
            <Button variant="secondary" onClick={() => onRoleDialogOpenChange(false)}>
              Cancel
            </Button>
            <Button
              type="submit"
              form="security-role-form"
              disabled={createRole.isPending || updateRole.isPending}
            >
              {editingRole ? 'Save Role' : 'Create Role'}
            </Button>
          </div>
        }
      >
        <form
          id="security-role-form"
          onSubmit={roleForm.handleSubmit(handleSaveRole)}
          className="space-y-4"
        >
          <FormField
            label="Role Code"
            htmlFor="sec-role-code"
            error={roleForm.formState.errors.code?.message}
            required
          >
            <Input
              id="sec-role-code"
              disabled={Boolean(editingRole)}
              placeholder="PAYROLL_MANAGER"
              {...roleForm.register('code')}
            />
          </FormField>
          <FormField
            label="Role Name"
            htmlFor="sec-role-name"
            error={roleForm.formState.errors.name?.message}
            required
          >
            <Input
              id="sec-role-name"
              placeholder="Payroll Manager"
              {...roleForm.register('name')}
            />
          </FormField>
        </form>
      </AppDialog>

      <AppDialog
        open={permDialogOpen}
        onOpenChange={onPermDialogOpenChange}
        title="New Permission Definition"
        size="md"
        footer={
          <div className="flex justify-end gap-2">
            <Button variant="secondary" onClick={() => onPermDialogOpenChange(false)}>
              Cancel
            </Button>
            <Button type="submit" form="security-perm-form" disabled={createPerm.isPending}>
              Create Permission
            </Button>
          </div>
        }
      >
        <form
          id="security-perm-form"
          onSubmit={permForm.handleSubmit(handleSavePerm)}
          className="space-y-4"
        >
          <FormField
            label="Permission Code"
            htmlFor="sec-perm-code"
            error={permForm.formState.errors.code?.message}
            required
          >
            <Input id="sec-perm-code" placeholder="payroll:write" {...permForm.register('code')} />
          </FormField>
          <div className="grid grid-cols-2 gap-4">
            <FormField
              label="Module"
              htmlFor="sec-perm-module"
              error={permForm.formState.errors.module?.message}
              required
            >
              <Input id="sec-perm-module" placeholder="payroll" {...permForm.register('module')} />
            </FormField>
            <FormField
              label="Action"
              htmlFor="sec-perm-action"
              error={permForm.formState.errors.action?.message}
              required
            >
              <Input id="sec-perm-action" placeholder="write" {...permForm.register('action')} />
            </FormField>
          </div>
        </form>
      </AppDialog>
    </>
  );
}
