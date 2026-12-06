import { useMemo, useState } from 'react';
import { Pencil, Shield, Trash2, UserCheck, UserPlus, Users, UserX } from 'lucide-react';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { PageHeader } from '../../components/layout/PageHeader';
import { Button } from '../../components/ui/Button';
import { DomainErrorBoundary } from '../../components/ui/DomainErrorBoundary';
import { KpiCard } from '../../components/ui/KpiCard';
import { Select } from '../../components/ui/Select';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { hasUserPermission } from '../../lib/permissions';
import { useAuthStore } from '../../store/auth-store';
import { useUiStore } from '../../store/ui-store';
import {
  useOrganizationsQuery,
  useRolesQuery,
  useUsersQuery,
  type AdminUser,
} from './admin-api';
import { UserDialogsDrawer } from './UserDialogsDrawer';

export function UsersWorkspace() {
  const user = useAuthStore((s) => s.user);
  const activeOrg = useAuthStore((s) => s.activeOrg);
  const orgId = activeOrg?.id;
  const canWrite = hasUserPermission(user, 'user:write');

  return (
    <DomainErrorBoundary resetKey={orgId}>
      <UsersWorkspaceInner orgId={orgId} canWrite={canWrite} />
    </DomainErrorBoundary>
  );
}

interface UsersWorkspaceInnerProps {
  orgId: string | undefined;
  canWrite: boolean;
}

function UsersWorkspaceInner({ orgId, canWrite }: UsersWorkspaceInnerProps) {
  const isId = useUiStore((s) => s.locale) === 'id';
  const demoMode = useUiStore((s) => s.demoMode);
  const currentUser = useAuthStore((s) => s.user);
  const isDemoSession = useAuthStore((s) => s.isDemoSession);
  const callerTier = currentUser?.adminTier ?? 99;
  const [page, setPage] = useState(1);
  const [statusFilter, setStatusFilter] = useState('ALL');
  const [searchTerm, setSearchTerm] = useState('');

  const [userDialogOpen, setUserDialogOpen] = useState(false);
  const [editingUser, setEditingUser] = useState<AdminUser | null>(null);
  const [disableTarget, setDisableTarget] = useState<AdminUser | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<AdminUser | null>(null);
  const [rolesDrawerUser, setRolesDrawerUser] = useState<AdminUser | null>(null);

  const usersQuery = useUsersQuery(orgId, statusFilter, page, 25);
  const rolesQuery = useRolesQuery(orgId, 1, 100);
  const orgsQuery = useOrganizationsQuery(orgId, 'organizations', 'ALL', 1, 100);

  const users = useMemo(() => usersQuery.data?.items ?? [], [usersQuery.data]);
  const meta = usersQuery.data?.page;
  const roles = useMemo(() => rolesQuery.data?.items ?? [], [rolesQuery.data]);
  const delegatableRoles = useMemo(
    () =>
      roles.filter((r) => {
        const tier = r.adminTier ?? 99;
        return callerTier === 0 || tier > callerTier;
      }),
    [roles, callerTier],
  );
  const organizations = useMemo(() => orgsQuery.data?.items ?? [], [orgsQuery.data]);

  const roleMap = useMemo(() => {
    const m = new Map<string, string>();
    for (const r of roles) m.set(r.id, `${r.code} — ${r.name}`);
    return m;
  }, [roles]);

  const orgMap = useMemo(() => {
    const m = new Map<string, string>();
    for (const o of organizations) m.set(o.id, `${o.code} — ${o.name}`);
    return m;
  }, [organizations]);

  const filteredUsers = useMemo(() => {
    const q = searchTerm.trim().toLowerCase();
    if (!q) return users;
    return users.filter(
      (u) =>
        u.username.toLowerCase().includes(q) ||
        u.fullName.toLowerCase().includes(q) ||
        u.email.toLowerCase().includes(q),
    );
  }, [users, searchTerm]);

  const activeCount = useMemo(
    () => users.filter((u) => u.status.toUpperCase() === 'ACTIVE').length,
    [users],
  );
  const inactiveCount = useMemo(
    () => users.filter((u) => u.status.toUpperCase() === 'INACTIVE').length,
    [users],
  );

  const columns = useMemo<ColumnDef<AdminUser>[]>(
    () => [
      {
        accessorKey: 'username',
        header: 'Username',
        width: '150px',
        cell: (row) => (
          <span className="font-mono text-xs font-semibold text-[var(--text-primary)]">
            {row.username}
          </span>
        ),
      },
      {
        accessorKey: 'fullName',
        header: isId ? 'Nama & Email' : 'Name & Email',
        cell: (row) => (
          <div>
            <div className="font-medium text-[var(--text-primary)]">{row.fullName}</div>
            <div className="text-xs text-[var(--text-muted)]">{row.email}</div>
          </div>
        ),
      },
      {
        accessorKey: 'defaultOrganizationId',
        header: 'Default Org',
        cell: (row) => (
          <span className="text-xs text-[var(--text-secondary)]">
            {row.defaultOrganizationId
              ? orgMap.get(row.defaultOrganizationId) ?? row.defaultOrganizationId
              : '—'}
          </span>
        ),
      },
      {
        accessorKey: 'status',
        header: 'Status',
        width: '92px',
        cell: (row) => <StatusBadge status={row.status} />,
      },
      {
        header: 'Actions',
        width: '245px',
        cell: (u) => {
          const isInactive = u.status.toUpperCase() === 'INACTIVE';
          const isSelf = currentUser?.id === u.id;
          return (
            <div className="flex items-center gap-1.5" onClick={(e) => e.stopPropagation()}>
              <Button size="sm" variant="outline" onClick={() => setRolesDrawerUser(u)}>
                <Shield className="mr-1 h-3.5 w-3.5" />
                Roles
              </Button>
              {canWrite && (
                <>
                  <Button
                      size="sm"
                    variant="secondary"
                    aria-label={`Edit ${u.username}`}
                    onClick={() => {
                      setEditingUser(u);
                      setUserDialogOpen(true);
                    }}
                  >
                    <Pencil className="h-3.5 w-3.5" />
                  </Button>
                  {!isInactive && !isSelf && (
                    <Button size="sm" variant="outline" onClick={() => setDisableTarget(u)}>
                      Disable
                    </Button>
                  )}
                  {!isSelf && (
                    <Button
                    size="sm"
                      variant="danger"
                      aria-label={`Delete ${u.username}`}
                      title={isId ? 'Hapus akun pengguna' : 'Delete user account'}
                      onClick={() => setDeleteTarget(u)}
                    >
                      <Trash2 className="h-3.5 w-3.5" />
                    </Button>
                  )}
                </>
              )}
            </div>
          );
        },
      },
    ],
    [canWrite, currentUser?.id, isId, orgMap],
  );

  return (
    <div className="space-y-6">
      <PageHeader
        breadcrumbs={[
          { label: 'BC / GRC' },
          { label: isId ? 'Manajemen Pengguna' : 'Identity & Users' },
        ]}
        title={isId ? 'Manajemen Pengguna & Peran' : 'Identity & User Directory'}
        moduleCode="BC-USR"
        subtitle={
          isId
            ? 'Kelola akun pengguna, penonaktifan, penghapusan akun, dan penugasan peran RBAC per organisasi.'
            : 'Manage user accounts, deactivation, account deletion, and scoped RBAC role assignments per organization.'
        }
        actions={
          canWrite ? (
            <Button
              onClick={() => {
                setEditingUser(null);
                setUserDialogOpen(true);
              }}
            >
            <UserPlus className="mr-1.5 h-4 w-4" />
              New User
            </Button>
          ) : undefined
        }
      />

      {!canWrite && !isDemoSession && !demoMode && (
        <div
          role="status"
          className="rounded-xl border border-amber-500/30 bg-amber-500/10 px-4 py-2.5 text-xs font-medium text-amber-800 dark:text-amber-300"
        >
          Read-only mode: user:write permission is required to manage users or assign roles.
        </div>
      )}

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
        <KpiCard
          label="Directory Users"
          value={String(meta?.totalElements ?? users.length)}
          icon={<Users className="h-4 w-4" />}
          isLoading={usersQuery.isLoading}
        />
        <KpiCard
          label="Active Accounts"
          value={String(activeCount)}
          accent="emerald"
          icon={<UserCheck className="h-4 w-4" />}
          isLoading={usersQuery.isLoading}
        />
        <KpiCard
          label="Inactive / Disabled"
          value={String(inactiveCount)}
          accent="rose"
          icon={<UserX className="h-4 w-4" />}
          isLoading={usersQuery.isLoading}
        />
      </div>

      <VirtualizedTable
        data={filteredUsers}
        columns={columns}
        getRowId={(r) => r.id}
        isLoading={usersQuery.isLoading}
        error={usersQuery.error}
        onRetry={() => void usersQuery.refetch()}
        onRowClick={(row) => setRolesDrawerUser(row)}
        emptyTitle="No users found"
        emptyDescription="Create a user account or clear status filters."
        onResetFilters={() => {
          setStatusFilter('ALL');
          setSearchTerm('');
          setPage(1);
        }}
        pagination={{
          page,
          size: 25,
          totalElements: meta?.totalElements ?? filteredUsers.length,
          totalPages: Math.max(1, meta?.totalPages ?? 1),
          pageBase: 1,
          onPageChange: setPage,
        }}
        toolbar={{
          searchValue: searchTerm,
          onSearchChange: setSearchTerm,
          searchPlaceholder: 'Search username, name, or email...',
          filters: (
            <div className="w-40">
              <Select
                value={statusFilter}
                onValueChange={(next) => {
                  setStatusFilter(next);
                  setPage(1);
                }}
                options={[
                  { value: 'ALL', label: 'All Statuses' },
                  { value: 'Active', label: 'Active' },
                  { value: 'Inactive', label: 'Inactive' },
                ]}
              />
            </div>
          ),
        }}
      />

      <UserDialogsDrawer
        orgId={orgId}
        isId={isId}
        canWrite={canWrite}
        roles={roles}
        delegatableRoles={delegatableRoles}
        organizations={organizations}
        roleMap={roleMap}
        orgMap={orgMap}
        userDialogOpen={userDialogOpen}
        onUserDialogOpenChange={setUserDialogOpen}
        editingUser={editingUser}
        disableTarget={disableTarget}
        onDisableTargetChange={setDisableTarget}
        deleteTarget={deleteTarget}
        onDeleteTargetChange={setDeleteTarget}
        rolesDrawerUser={rolesDrawerUser}
        onRolesDrawerUserChange={setRolesDrawerUser}
      />
    </div>
  );
}
