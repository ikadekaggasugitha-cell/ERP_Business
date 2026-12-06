import { useMemo, useState } from 'react';
import { KeyRound, Plus, ShieldCheck } from 'lucide-react';
import { toast } from 'sonner';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { Button } from '../../components/ui/Button';
import { DomainErrorBoundary } from '../../components/ui/DomainErrorBoundary';
import { EmptyState } from '../../components/ui/EmptyState';
import { ErrorState } from '../../components/ui/ErrorState';
import { Input } from '../../components/ui/Input';
import { KpiCard } from '../../components/ui/KpiCard';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../../components/ui/Tabs';
import { extractApiFieldErrors } from '../../lib/api';
import { hasUserPermission } from '../../lib/permissions';
import { useAuthStore } from '../../store/auth-store';
import { useUiStore } from '../../store/ui-store';
import {
  useDeleteRoleMutation,
  useGrantRolePermissionMutation,
  usePermissionsQuery,
  useRevokeRolePermissionMutation,
  useRolePermissionsQuery,
  useRolesQuery,
  type SecurityPermission,
  type SecurityRole,
} from './admin-api';
import { PermissionMatrixTab } from './PermissionMatrixTab';
import { RolesListTab } from './RolesListTab';
import { SecurityDialogs } from './SecurityDialogs';

export function SecurityWorkspace() {
  const user = useAuthStore((s) => s.user);
  const activeOrg = useAuthStore((s) => s.activeOrg);
  const orgId = activeOrg?.id;
  const canWrite = hasUserPermission(user, 'security:write');

  return (
    <DomainErrorBoundary resetKey={orgId}>
      <SecurityWorkspaceInner orgId={orgId} canWrite={canWrite} />
    </DomainErrorBoundary>
  );
}

interface SecurityWorkspaceInnerProps {
  orgId: string | undefined;
  canWrite: boolean;
}

function SecurityWorkspaceInner({ orgId, canWrite }: SecurityWorkspaceInnerProps) {
  const isId = useUiStore((s) => s.locale) === 'id';
  const callerTier = useAuthStore((s) => s.user?.adminTier ?? 99);
  const [activeTab, setActiveTab] = useState('matrix');
  const [selectedRoleId, setSelectedRoleId] = useState<string | null>(null);
  const [moduleFilter, setModuleFilter] = useState('');
  const [bulkModulePending, setBulkModulePending] = useState<string | null>(null);

  const [roleDialogOpen, setRoleDialogOpen] = useState(false);
  const [editingRole, setEditingRole] = useState<SecurityRole | null>(null);
  const [permDialogOpen, setPermDialogOpen] = useState(false);

  const rolesQuery = useRolesQuery(orgId, 1, 100);
  const permissionsQuery = usePermissionsQuery(orgId, moduleFilter);
  const roles = useMemo(() => rolesQuery.data?.items ?? [], [rolesQuery.data]);
  const permissions = useMemo(() => permissionsQuery.data?.items ?? [], [permissionsQuery.data]);

  const effectiveRoleId = useMemo(() => {
    if (selectedRoleId && roles.some((r) => r.id === selectedRoleId)) {
      return selectedRoleId;
    }
    return roles[0]?.id ?? null;
  }, [roles, selectedRoleId]);

  const activeRole = useMemo(
    () => roles.find((r) => r.id === effectiveRoleId) ?? null,
    [roles, effectiveRoleId],
  );

  const rolePermsQuery = useRolePermissionsQuery(orgId, effectiveRoleId);
  const grantedPerms = useMemo(() => rolePermsQuery.data ?? [], [rolePermsQuery.data]);
  const grantedSet = useMemo(() => new Set(grantedPerms.map((p) => p.id)), [grantedPerms]);

  const deleteRole = useDeleteRoleMutation();
  const grantPerm = useGrantRolePermissionMutation(effectiveRoleId ?? '');
  const revokePerm = useRevokeRolePermissionMutation(effectiveRoleId ?? '');

  const permissionsByModule = useMemo(() => {
    const groups = new Map<string, SecurityPermission[]>();
    for (const perm of permissions) {
      const mod = perm.module || 'general';
      const arr = groups.get(mod) ?? [];
      arr.push(perm);
      groups.set(mod, arr);
    }
    return Array.from(groups.entries()).sort(([a], [b]) => a.localeCompare(b));
  }, [permissions]);

  const handleTogglePermission = async (perm: SecurityPermission, currentlyGranted: boolean) => {
    if (!effectiveRoleId || !canWrite) return;
    try {
      if (currentlyGranted) {
        await revokePerm.mutateAsync({ permissionId: perm.id });
        toast.success(`Revoked ${perm.code}`);
      } else {
        await grantPerm.mutateAsync({ permissionId: perm.id });
        toast.success(`Granted ${perm.code}`);
      }
    } catch (err) {
      toast.error(extractApiFieldErrors(err).message);
    }
  };

  const handleApplyModuleMode = async (
    modName: string,
    perms: SecurityPermission[],
    mode: 'none' | 'view' | 'full',
  ) => {
    if (!effectiveRoleId || !canWrite || activeRole?.isSystem) return;
    const toGrant =
      mode === 'full'
        ? perms.filter((p) => !grantedSet.has(p.id))
        : mode === 'view'
          ? perms.filter((p) => p.action.toLowerCase() === 'read' && !grantedSet.has(p.id))
          : [];
    const toRevoke =
      mode === 'none'
        ? perms.filter((p) => grantedSet.has(p.id))
        : mode === 'view'
          ? perms.filter((p) => p.action.toLowerCase() !== 'read' && grantedSet.has(p.id))
          : [];
    if (toGrant.length === 0 && toRevoke.length === 0) return;

    setBulkModulePending(modName);
    try {
      for (const perm of toGrant) {
        await grantPerm.mutateAsync({ permissionId: perm.id, permissionCode: perm.code });
      }
      for (const perm of toRevoke) {
        await revokePerm.mutateAsync({ permissionId: perm.id });
      }
      const modeLabel =
        mode === 'full'
          ? isId
            ? 'Akses Penuh'
            : 'Full Access'
          : mode === 'view'
            ? isId
              ? 'Lihat Saja'
              : 'View Only'
            : isId
              ? 'Tidak Ada'
              : 'No Access';
      toast.success(
        isId ? `Modul ${modName} diset ke ${modeLabel}` : `Module ${modName} set to ${modeLabel}`,
      );
    } catch (err) {
      toast.error(extractApiFieldErrors(err).message);
    } finally {
      setBulkModulePending(null);
    }
  };

  const handleDeleteRole = async (role: SecurityRole) => {
    try {
      await deleteRole.mutateAsync({ id: role.id, rowVersion: role.rowVersion });
      toast.success('Role deleted.');
    } catch (err) {
      toast.error(extractApiFieldErrors(err).message);
    }
  };

  const permColumns = useMemo<ColumnDef<SecurityPermission>[]>(
    () => [
      {
        accessorKey: 'code',
        header: 'Code',
        cell: (row) => <span className="font-mono text-xs font-semibold">{row.code}</span>,
      },
      {
        accessorKey: 'module',
        header: 'Module',
        cell: (row) => <span className="font-mono text-xs">{row.module}</span>,
      },
      {
        accessorKey: 'action',
        header: 'Action',
        cell: (row) => <StatusBadge status={row.action} />,
      },
    ],
    [],
  );

  const matrixBusy = bulkModulePending !== null || grantPerm.isPending || revokePerm.isPending;

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-[var(--text-primary)]">
            {isId ? 'Peran & Otorisasi RBAC' : 'Roles & Authorizations (RBAC)'}
          </h1>
          <p className="mt-1 text-sm text-[var(--text-secondary)]">
            {isId
              ? 'Kelola peran keamanan, katalog izin modul, dan matriks pemberian hak akses interaktif.'
              : 'Configure roles, permission catalog, and interactive module-level RBAC permission assignments.'}
          </p>
        </div>

        {canWrite && (
          <div className="flex flex-wrap items-center gap-2">
            <Button variant="secondary" onClick={() => setPermDialogOpen(true)}>
              <Plus className="mr-1.5 h-4 w-4" />
              New Permission
            </Button>
            <Button
              onClick={() => {
                setEditingRole(null);
                setRoleDialogOpen(true);
              }}
            >
              <Plus className="mr-1.5 h-4 w-4" />
              New Role
            </Button>
          </div>
        )}
      </div>

      {!canWrite && (
        <div
          role="status"
          className="rounded-xl border border-amber-500/30 bg-amber-500/10 px-4 py-2.5 text-xs font-medium text-amber-800 dark:text-amber-300"
        >
          Read-only mode: security:write permission is required to modify roles or RBAC grants.
        </div>
      )}

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
        <KpiCard
          label="Configured Roles"
          value={String(roles.length)}
          icon={<ShieldCheck className="h-4 w-4" />}
        />
        <KpiCard
          label="Permission Catalog"
          value={String(permissions.length)}
          accent="sky"
          icon={<KeyRound className="h-4 w-4" />}
        />
        <KpiCard
          label={activeRole ? `Granted on ${activeRole.code}` : 'Active Grants'}
          value={String(grantedPerms.length)}
          accent="emerald"
        />
      </div>

      <Tabs value={activeTab} onValueChange={setActiveTab}>
        <TabsList>
          <TabsTrigger value="matrix">RBAC Matrix</TabsTrigger>
          <TabsTrigger value="catalog">Permission Catalog</TabsTrigger>
        </TabsList>

        <TabsContent value="matrix" className="mt-4">
          {rolesQuery.isError ? (
            <ErrorState error={rolesQuery.error} onRetry={() => void rolesQuery.refetch()} />
          ) : roles.length === 0 ? (
            <EmptyState
              title="No security roles created"
              description="Create your first role to start binding permissions."
            />
          ) : (
            <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
              <RolesListTab
                roles={roles}
                effectiveRoleId={effectiveRoleId}
                canWrite={canWrite}
                deletePending={deleteRole.isPending}
                onSelectRole={setSelectedRoleId}
                onEditRole={(role) => {
                  setEditingRole(role);
                  setRoleDialogOpen(true);
                }}
                onDeleteRole={(role) => void handleDeleteRole(role)}
              />

              <PermissionMatrixTab
                isId={isId}
                canWrite={canWrite}
                callerTier={callerTier}
                activeRole={activeRole}
                moduleFilter={moduleFilter}
                onModuleFilterChange={setModuleFilter}
                permissionsByModule={permissionsByModule}
                grantedSet={grantedSet}
                hasError={permissionsQuery.isError || rolePermsQuery.isError}
                error={permissionsQuery.error ?? rolePermsQuery.error}
                onRetry={() => {
                  void permissionsQuery.refetch();
                  void rolePermsQuery.refetch();
                }}
                isBusy={matrixBusy}
                rolePermsLoading={rolePermsQuery.isLoading}
                onApplyModuleMode={(mod, perms, mode) => void handleApplyModuleMode(mod, perms, mode)}
                onTogglePermission={(perm, granted) => void handleTogglePermission(perm, granted)}
              />
            </div>
          )}
        </TabsContent>

        <TabsContent value="catalog" className="mt-4">
          <VirtualizedTable
            data={permissions}
            columns={permColumns}
            getRowId={(r) => r.id}
            isLoading={permissionsQuery.isLoading}
            error={permissionsQuery.error}
            onRetry={() => void permissionsQuery.refetch()}
            emptyTitle="No permissions defined"
            toolbar={{
              filters: (
                <div className="w-56">
                  <Input
                    value={moduleFilter}
                    onChange={(e) => setModuleFilter(e.target.value)}
                    placeholder="Filter exact module..."
                  />
                </div>
              ),
            }}
          />
        </TabsContent>
      </Tabs>

      <SecurityDialogs
        roleDialogOpen={roleDialogOpen}
        onRoleDialogOpenChange={setRoleDialogOpen}
        editingRole={editingRole}
        onRoleCreated={setSelectedRoleId}
        permDialogOpen={permDialogOpen}
        onPermDialogOpenChange={setPermDialogOpen}
      />
    </div>
  );
}
