import { useMemo, useState } from 'react';
import { KeyRound, Lock, Plus, ShieldCheck, Trash2 } from 'lucide-react';
import { toast } from 'sonner';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { Button } from '../../components/ui/Button';
import { DomainErrorBoundary } from '../../components/ui/DomainErrorBoundary';
import { EmptyState } from '../../components/ui/EmptyState';
import { ErrorState } from '../../components/ui/ErrorState';
import { Input } from '../../components/ui/Input';
import { KpiCard } from '../../components/ui/KpiCard';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { Switch } from '../../components/ui/Switch';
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

type ModuleAccessMode = 'none' | 'view' | 'full' | 'custom';

function getModuleAccessMode(
  perms: SecurityPermission[],
  grantedSet: Set<string>,
): ModuleAccessMode {
  const granted = perms.filter((p) => grantedSet.has(p.id));
  if (granted.length === 0) return 'none';
  if (granted.length === perms.length) return 'full';
  const readPerms = perms.filter((p) => p.action.toLowerCase() === 'read');
  if (
    readPerms.length > 0 &&
    granted.length === readPerms.length &&
    granted.every((p) => p.action.toLowerCase() === 'read')
  ) {
    return 'view';
  }
  return 'custom';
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

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-[var(--text-primary)]">
            {isId ? 'Matriks RBAC, Peran & Hak Akses' : 'Security RBAC Matrix'}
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
              <div className="space-y-2 lg:col-span-4">
                {roles.map((role) => {
                  const selected = role.id === effectiveRoleId;
                  return (
                    <div
                      key={role.id}
                      onClick={() => setSelectedRoleId(role.id)}
                      role="button"
                      tabIndex={0}
                      onKeyDown={(e) => {
                        if (e.key === 'Enter' || e.key === ' ') setSelectedRoleId(role.id);
                      }}
                      className={`flex cursor-pointer items-center justify-between rounded-xl border p-3 text-sm transition ${
                        selected
                          ? 'border-brand-500 bg-brand-500/10'
                          : 'border-[var(--border-subtle)] bg-[var(--surface-card)] hover:bg-[var(--surface-subtle)]'
                      }`}
                    >
                      <div>
                        <div className="flex items-center gap-1.5 font-mono text-xs font-semibold text-[var(--text-primary)]">
                          {role.code}
                          {role.isSystem && (
                            <span
                              title="System Role Locked"
                              className="inline-flex items-center gap-0.5 rounded bg-slate-500/15 px-1.5 py-0.5 text-[10px] text-slate-600 dark:text-slate-300"
                            >
                              <Lock className="h-2.5 w-2.5" />
                              SYSTEM
                            </span>
                          )}
                        </div>
                        <div className="text-xs text-[var(--text-secondary)]">{role.name}</div>
                      </div>

                      {canWrite && (
                        <div className="flex items-center gap-1" onClick={(e) => e.stopPropagation()}>
                          <Button
                            size="sm"
                            variant="ghost"
                            onClick={() => {
                              setEditingRole(role);
                              setRoleDialogOpen(true);
                            }}
                          >
                            Edit
                          </Button>
                          {!role.isSystem && (
                            <Button
                              size="sm"
                              variant="ghost"
                              aria-label={`Delete role ${role.code}`}
                              onClick={() => handleDeleteRole(role)}
                              disabled={deleteRole.isPending}
                            >
                              <Trash2 className="h-3.5 w-3.5 text-rose-600" />
                            </Button>
                          )}
                        </div>
                      )}
                    </div>
                  );
                })}
              </div>

              <div className="space-y-4 lg:col-span-8">
                <div className="flex flex-wrap items-center justify-between gap-3">
                  <div>
                    <h2 className="text-base font-semibold text-[var(--text-primary)]">
                      {activeRole ? `${activeRole.code} — ${activeRole.name}` : 'Select a role'}
                    </h2>
                    <p className="text-xs text-[var(--text-muted)]">
                      {isId
                        ? 'Pilih preset per modul (Tidak Ada / Lihat Saja / Akses Penuh) atau atur izin detail di bawah.'
                        : 'Pick a per-module preset (No Access / View Only / Full Access) or toggle individual permissions below.'}
                    </p>
                  </div>
                  <div className="w-52">
                    <Input
                      value={moduleFilter}
                      onChange={(e) => setModuleFilter(e.target.value)}
                      placeholder="Filter module (e.g. hr)..."
                    />
                  </div>
                </div>

                {activeRole?.isSystem && canWrite && (
                  <div
                    role="status"
                    className="rounded-xl border border-amber-500/30 bg-amber-500/10 px-4 py-2.5 text-xs text-amber-800 dark:text-amber-300"
                  >
                    {isId
                      ? 'Peran sistem terkunci di server. Klik "New Role" untuk membuat peran kustom, lalu atur akses tiap modul (Lihat Saja / Akses Penuh) dan tugaskan ke user.'
                      : 'System roles are locked on the server. Click "New Role" to create a custom role, assign per-module View Only or Full Access, then bind it to users.'}
                  </div>
                )}

                {permissionsQuery.isError || rolePermsQuery.isError ? (
                  <ErrorState
                    error={permissionsQuery.error ?? rolePermsQuery.error}
                    onRetry={() => {
                      void permissionsQuery.refetch();
                      void rolePermsQuery.refetch();
                    }}
                  />
                ) : permissionsByModule.length === 0 ? (
                  <EmptyState title="No permissions found for matrix" />
                ) : (
                  <div className="space-y-4">
                    {permissionsByModule.map(([modName, perms]) => {
                      const mode = getModuleAccessMode(perms, grantedSet);
                      const isRestrictedCons = modName === 'consolidation' && callerTier >= 2;
                      const presetDisabled =
                        !canWrite ||
                        Boolean(activeRole?.isSystem) ||
                        isRestrictedCons ||
                        rolePermsQuery.isLoading ||
                        bulkModulePending !== null ||
                        grantPerm.isPending ||
                        revokePerm.isPending;
                      return (
                      <div
                        key={modName}
                        className="rounded-xl border border-[var(--border-subtle)] bg-[var(--surface-card)] p-4"
                      >
                        <div className="mb-3 flex flex-wrap items-center justify-between gap-2 border-b border-[var(--border-subtle)] pb-2.5">
                          <div className="flex items-center gap-2">
                            <span className="font-mono text-xs font-bold uppercase tracking-wider text-[var(--text-primary)]">
                              Module: {modName}
                            </span>
                            <span className="text-xs text-[var(--text-muted)]">
                              {perms.filter((p) => grantedSet.has(p.id)).length} / {perms.length}
                            </span>
                            {mode === 'custom' && (
                              <span className="rounded bg-sky-500/15 px-1.5 py-0.5 text-[10px] font-semibold text-sky-700 dark:text-sky-300">
                                Custom
                              </span>
                            )}
                          </div>
                          <div
                            role="group"
                            aria-label={`Access level for ${modName}`}
                            className="inline-flex items-center gap-1"
                          >
                            <Button
                              size="xs"
                              variant={mode === 'none' ? 'primary' : 'outline'}
                              disabled={presetDisabled}
                              onClick={() => void handleApplyModuleMode(modName, perms, 'none')}
                            >
                              {isId ? 'Tidak Ada' : 'No Access'}
                            </Button>
                            <Button
                              size="xs"
                              variant={mode === 'view' ? 'primary' : 'outline'}
                              disabled={presetDisabled}
                              onClick={() => void handleApplyModuleMode(modName, perms, 'view')}
                            >
                              {isId ? 'Lihat Saja' : 'View Only'}
                            </Button>
                            <Button
                              size="xs"
                              variant={mode === 'full' ? 'primary' : 'outline'}
                              disabled={presetDisabled}
                              onClick={() => void handleApplyModuleMode(modName, perms, 'full')}
                            >
                              {isId ? 'Akses Penuh' : 'Full Access'}
                            </Button>
                          </div>
                        </div>

                        <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
                          {perms.map((perm) => {
                            const isGranted = grantedSet.has(perm.id);
                            return (
                              <div
                                key={perm.id}
                                className="flex items-center justify-between rounded-lg border border-[var(--border-subtle)] bg-[var(--surface-subtle)] px-3 py-2 text-sm"
                              >
                                <div>
                                  <div className="font-mono text-xs font-semibold text-[var(--text-primary)]">
                                    {perm.code}
                                  </div>
                                  <div className="text-[11px] text-[var(--text-muted)]">
                                    action: {perm.action}
                                  </div>
                                </div>
                                <Switch
                                  checked={isGranted}
                                  disabled={
                                    !canWrite ||
                                    isRestrictedCons ||
                                    bulkModulePending !== null ||
                                    grantPerm.isPending ||
                                    revokePerm.isPending
                                  }
                                  label={`Toggle ${perm.code}`}
                                  onCheckedChange={() => handleTogglePermission(perm, isGranted)}
                                />
                              </div>
                            );
                          })}
                        </div>
                      </div>
                      );
                    })}
                  </div>
                )}
              </div>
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
