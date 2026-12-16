import { useMemo, useState } from 'react';
import {
  Building2,
  CheckCircle2,
  ChevronDown,
  ChevronRight,
  FolderTree,
  Layers,
  Network,
  Pencil,
  Plus,
  Trash2,
} from 'lucide-react';
import { toast } from 'sonner';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { PageHeader } from '../../components/layout/PageHeader';
import { Button } from '../../components/ui/Button';
import { DomainErrorBoundary } from '../../components/ui/DomainErrorBoundary';
import { EmptyState } from '../../components/ui/EmptyState';
import { ErrorState } from '../../components/ui/ErrorState';
import { KpiCard } from '../../components/ui/KpiCard';
import { Select } from '../../components/ui/Select';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../../components/ui/Tabs';
import { extractApiFieldErrors } from '../../lib/api';
import { formatDate } from '../../lib/decimal';
import { indexById } from '../../lib/feature-utils';
import { hasUserPermission } from '../../lib/permissions';
import { useAuthStore } from '../../store/auth-store';
import { useUiStore } from '../../store/ui-store';
import {
  buildOrgHierarchyTree,
  useActivateOrgMutation,
  useOrganizationTypesQuery,
  useOrganizationsQuery,
  useOrgHierarchyQuery,
  type OrgRecord,
  type OrgTreeNode,
  type OrgType,
} from './admin-api';
import { FunctionalStructureTab } from './FunctionalStructureTab';
import { OrganizationDialogs } from './OrganizationDialogs';

export function OrganizationsWorkspace() {
  const user = useAuthStore((s) => s.user);
  const activeOrg = useAuthStore((s) => s.activeOrg);
  const orgId = activeOrg?.id;
  const canWrite = hasUserPermission(user, 'org:write');

  return (
    <DomainErrorBoundary resetKey={orgId}>
      <OrganizationsWorkspaceInner orgId={orgId} canWrite={canWrite} />
    </DomainErrorBoundary>
  );
}

interface OrganizationsWorkspaceInnerProps {
  orgId: string | undefined;
  canWrite: boolean;
}

function OrganizationsWorkspaceInner({ orgId, canWrite }: OrganizationsWorkspaceInnerProps) {
  const isId = useUiStore((s) => s.locale) === 'id';
  const [activeTab, setActiveTab] = useState('tree');
  const [resourceMode, setResourceMode] = useState<'organizations' | 'org-units'>('organizations');
  const [statusFilter, setStatusFilter] = useState('ALL');
  const [collapsedIds, setCollapsedIds] = useState<Record<string, boolean>>({});
  const [selectedRootId, setSelectedRootId] = useState<string | null>(null);

  const [orgDialogOpen, setOrgDialogOpen] = useState(false);
  const [editingOrg, setEditingOrg] = useState<OrgRecord | null>(null);
  const [typeDialogOpen, setTypeDialogOpen] = useState(false);
  const [deleteTarget, setDeleteTarget] = useState<OrgRecord | null>(null);

  const typesQuery = useOrganizationTypesQuery(orgId);
  const orgsQuery = useOrganizationsQuery(orgId, resourceMode, statusFilter, 1, 100);
  const hierarchyQuery = useOrgHierarchyQuery(orgId, resourceMode, selectedRootId);
  const activateOrgMutation = useActivateOrgMutation(resourceMode);

  const orgTypes = useMemo(() => typesQuery.data?.items ?? [], [typesQuery.data]);
  const orgList = useMemo(() => orgsQuery.data?.items ?? [], [orgsQuery.data]);
  const hierarchyNodes = useMemo(() => hierarchyQuery.data?.items ?? [], [hierarchyQuery.data]);

  const displayedNodes = useMemo(
    () => (selectedRootId && hierarchyNodes.length > 0 ? hierarchyNodes : orgList),
    [selectedRootId, hierarchyNodes, orgList],
  );
  const treeRoots = useMemo(() => buildOrgHierarchyTree(displayedNodes), [displayedNodes]);
  const orgTypeMap = useMemo(() => indexById(orgTypes), [orgTypes]);

  const activeCount = useMemo(
    () => orgList.filter((o) => o.status.toUpperCase() === 'ACTIVE').length,
    [orgList],
  );
  const draftCount = useMemo(
    () => orgList.filter((o) => o.status.toUpperCase() === 'DRAFT').length,
    [orgList],
  );

  const toggleCollapse = (id: string) =>
    setCollapsedIds((prev) => ({ ...prev, [id]: !prev[id] }));
  const expandAll = () => setCollapsedIds({});
  const collapseAll = () => {
    const next: Record<string, boolean> = {};
    for (const node of displayedNodes) next[node.id] = true;
    setCollapsedIds(next);
  };

  const handleActivate = async (node: OrgRecord) => {
    try {
      await activateOrgMutation.mutateAsync({ id: node.id, rowVersion: node.rowVersion });
      toast.success(isId ? 'Organisasi diaktifkan.' : 'Organization activated.');
    } catch (err) {
      toast.error(extractApiFieldErrors(err).message);
    }
  };

  const typeColumns = useMemo<ColumnDef<OrgType>[]>(
    () => [
      {
        accessorKey: 'code',
        header: 'Code',
        cell: (row) => <span className="font-mono text-xs font-semibold">{row.code}</span>,
      },
      { accessorKey: 'name', header: 'Type Name' },
      {
        accessorKey: 'levelHint',
        header: 'Level Hint',
        cell: (row) => <span className="font-mono text-xs">{row.levelHint ?? '—'}</span>,
      },
      {
        accessorKey: 'isActive',
        header: 'Status',
        cell: (row) => <StatusBadge status={row.isActive ? 'ACTIVE' : 'INACTIVE'} />,
      },
    ],
    [],
  );

  const renderTreeNode = (entry: OrgTreeNode, depth = 0) => {
    const { node, children } = entry;
    const hasChildren = children.length > 0;
    const isCollapsed = Boolean(collapsedIds[node.id]);
    const isDraft = node.status.toUpperCase() === 'DRAFT';
    const typeInfo = orgTypeMap.get(node.organizationTypeId);

    return (
      <div key={node.id} className="space-y-1.5" data-testid={`org-tree-node-${node.code}`}>
        <div
          style={{ marginLeft: `${depth * 20}px` }}
          className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-[var(--border-subtle)] bg-[var(--surface-card)] px-3 py-2.5 text-sm shadow-[var(--shadow-card)]"
        >
            <div className="flex items-center gap-2">
            {hasChildren ? (
              <button
                type="button"
                onClick={() => toggleCollapse(node.id)}
                aria-label={isCollapsed ? `Expand ${node.code}` : `Collapse ${node.code}`}
                className="inline-flex h-6 w-6 items-center justify-center rounded-md border border-[var(--border-subtle)] bg-[var(--surface-subtle)] text-[var(--text-secondary)] hover:text-[var(--text-primary)]"
              >
                {isCollapsed ? (
                  <ChevronRight className="h-3.5 w-3.5" />
                ) : (
                  <ChevronDown className="h-3.5 w-3.5" />
                )}
              </button>
            ) : (
              <span className="inline-block w-6 text-center text-xs text-[var(--text-muted)]">
                •
              </span>
            )}

            <div>
          <div className="flex flex-wrap items-center gap-2">
                <span className="font-mono text-xs font-semibold text-brand-700 dark:text-brand-400">
                  {node.code}
                </span>
                <span className="font-medium text-[var(--text-primary)]">{node.name}</span>
                <StatusBadge status={node.status} />
                {typeInfo && (
                  <span className="rounded bg-[var(--surface-subtle)] px-1.5 py-0.5 text-xs text-[var(--text-muted)]">
                    {typeInfo.name}
                  </span>
                )}
              </div>
              <div className="mt-0.5 font-mono text-xs text-[var(--text-muted)]">
                path: {node.path} · effective {formatDate(node.effectiveFrom)}
              </div>
            </div>
          </div>

          <div className="flex flex-wrap items-center gap-1.5">
            <Button
                    size="sm"
              variant={selectedRootId === node.id ? 'primary' : 'outline'}
              onClick={() => setSelectedRootId(selectedRootId === node.id ? null : node.id)}
            >
              {selectedRootId === node.id ? 'Show All' : 'Subtree'}
            </Button>

            {canWrite && (
              <>
                {isDraft && (
                  <Button
              size="sm"
                    onClick={() => handleActivate(node)}
                    disabled={activateOrgMutation.isPending}
                  >
                    <CheckCircle2 className="mr-1 h-3.5 w-3.5" />
                    Activate
                  </Button>
                )}
                <Button
              size="sm"
                  variant="secondary"
                  onClick={() => {
                    setEditingOrg(node);
                    setOrgDialogOpen(true);
                  }}
                >
                  <Pencil className="h-3.5 w-3.5" />
                </Button>
                <Button
              size="sm"
                  variant="ghost"
                  disabled={depth === 0 && hasChildren}
                  aria-label={isId ? 'Hapus organisasi' : 'Delete organization'}
                  className="text-ink-muted hover:text-bad hover:bg-bad-soft"
                  onClick={() => setDeleteTarget(node)}
                >
                  <Trash2 className="h-3.5 w-3.5" />
                </Button>
              </>
            )}
          </div>
        </div>

        {hasChildren && !isCollapsed && (
          <div className="space-y-1.5">
            {children.map((child) => renderTreeNode(child, depth + 1))}
          </div>
        )}
      </div>
    );
  };

  return (
    <div className="space-y-6">
      <PageHeader
        breadcrumbs={[
          { label: 'BC / GRC' },
          { label: isId ? 'Struktur Perusahaan' : 'Enterprise Structure' },
        ]}
        title={isId ? 'Struktur Perusahaan & Unit Organisasi' : 'Enterprise Structure & Org Units'}
        moduleCode="BC-ORG"
        subtitle={
          isId
            ? 'Kelola struktur holding, entitas hukum, unit kerja, tipe organisasi, dan aktivasi lifecycle.'
            : 'Manage holding hierarchy, legal entities, org units, structural types, and Draft-to-Active activation.'
        }
        actions={
          canWrite ? (
            <>
            <Button variant="secondary" onClick={() => setTypeDialogOpen(true)}>
              <Plus className="mr-1.5 h-4 w-4" />
                New Org Type
              </Button>
              <Button
                onClick={() => {
                  setEditingOrg(null);
                  setOrgDialogOpen(true);
                }}
              >
              <Plus className="mr-1.5 h-4 w-4" />
                New Organization
              </Button>
            </>
          ) : undefined
        }
      />

      {!canWrite && (
        <div
          role="status"
          className="rounded-xl border border-amber-500/30 bg-amber-500/10 px-4 py-2.5 text-xs font-medium text-amber-800 dark:text-amber-300"
        >
          Read-only mode: org:write permission is required to mutate organizations, types, or
          functional structure.
        </div>
      )}

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <KpiCard
          label="Total Units"
          value={String(orgList.length)}
          icon={<Building2 className="h-4 w-4" />}
          isLoading={orgsQuery.isLoading}
        />
        <KpiCard
          label="Active Units"
          value={String(activeCount)}
          accent="emerald"
          icon={<CheckCircle2 className="h-4 w-4" />}
          isLoading={orgsQuery.isLoading}
        />
        <KpiCard
          label="Draft Units"
          value={String(draftCount)}
          accent="amber"
          isLoading={orgsQuery.isLoading}
        />
        <KpiCard
          label="Organization Types"
          value={String(orgTypes.length)}
          accent="sky"
          icon={<Layers className="h-4 w-4" />}
          isLoading={typesQuery.isLoading}
        />
      </div>

      <Tabs value={activeTab} onValueChange={setActiveTab}>
        <TabsList>
          <TabsTrigger value="tree">
            <FolderTree className="mr-1.5 h-4 w-4" />
            Hierarchy Tree
          </TabsTrigger>
          <TabsTrigger value="types">
            <Layers className="mr-1.5 h-4 w-4" />
            Organization Types
          </TabsTrigger>
          <TabsTrigger value="functional">
            <Network className="mr-1.5 h-4 w-4" />
            Functional Structure
          </TabsTrigger>
        </TabsList>

        <TabsContent value="tree" className="mt-4 space-y-4">
          <div className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-[var(--border-subtle)] bg-[var(--surface-card)] p-3">
              <div className="flex flex-wrap items-center gap-2">
              <div className="w-48">
                <Select
                  value={resourceMode}
                  onValueChange={(next) => {
                    setSelectedRootId(null);
                    setResourceMode(next as 'organizations' | 'org-units');
                  }}
                  options={[
                    { value: 'organizations', label: isId ? 'Entitas & Holding' : 'Legal Entities' },
                    { value: 'org-units', label: isId ? 'Unit Organisasi' : 'Org Units' },
                  ]}
                />
              </div>
              <div className="w-36">
                <Select
                  value={statusFilter}
                  onValueChange={setStatusFilter}
                  options={[
                    { value: 'ALL', label: 'All Statuses' },
                    { value: 'Draft', label: 'Draft' },
                    { value: 'Active', label: 'Active' },
                  ]}
                />
              </div>
              {selectedRootId && (
                <Button size="sm" variant="secondary" onClick={() => setSelectedRootId(null)}>
                  Clear Subtree Filter
                </Button>
              )}
            </div>

          <div className="flex items-center gap-2">
              <Button size="sm" variant="outline" onClick={expandAll}>
                Expand All
              </Button>
              <Button size="sm" variant="outline" onClick={collapseAll}>
                Collapse All
              </Button>
            </div>
          </div>

          <div className="min-h-[520px]">
            {(orgsQuery.isLoading && orgList.length === 0) ||
            (selectedRootId && hierarchyQuery.isLoading && !hierarchyQuery.data) ? (
              <div className="space-y-2">
                <div className="h-14 animate-pulse rounded-xl bg-[var(--surface-muted)]" />
                <div className="h-14 animate-pulse rounded-xl bg-[var(--surface-muted)]" />
              </div>
            ) : orgsQuery.isError ? (
              <ErrorState error={orgsQuery.error} onRetry={() => void orgsQuery.refetch()} />
            ) : hierarchyQuery.isError ? (
              <ErrorState
                error={hierarchyQuery.error}
                onRetry={() => void hierarchyQuery.refetch()}
              />
            ) : treeRoots.length === 0 ? (
              <EmptyState
                title="No organizations or units found"
                description="Create an organization type first, then add your root company or holding node."
              />
            ) : (
              <div
                className={`space-y-2 transition-opacity ${
                  orgsQuery.isPlaceholderData || hierarchyQuery.isPlaceholderData
                    ? 'opacity-65'
                    : ''
                }`}
              >
                {treeRoots.map((root) => renderTreeNode(root, 0))}
              </div>
            )}
          </div>
        </TabsContent>

        <TabsContent value="types" className="mt-4">
          <VirtualizedTable
            data={orgTypes}
            columns={typeColumns}
            getRowId={(r) => r.id}
            isLoading={typesQuery.isLoading}
            error={typesQuery.error}
            onRetry={() => void typesQuery.refetch()}
            emptyTitle="No organization types defined"
            emptyDescription="Define structural types such as HOLDING, COMPANY, BRANCH, or DEPARTMENT."
          />
        </TabsContent>

        <TabsContent value="functional" className="mt-4">
          <FunctionalStructureTab
            orgId={orgId}
            isId={isId}
            canWrite={canWrite}
            orgList={orgList}
          />
        </TabsContent>
      </Tabs>

      <OrganizationDialogs
        isId={isId}
        resourceMode={resourceMode}
        orgTypes={orgTypes}
        orgList={orgList}
        orgDialogOpen={orgDialogOpen}
        onOrgDialogOpenChange={setOrgDialogOpen}
        editingOrg={editingOrg}
        typeDialogOpen={typeDialogOpen}
        onTypeDialogOpenChange={setTypeDialogOpen}
        deleteTarget={deleteTarget}
        onDeleteTargetChange={setDeleteTarget}
        onDeletedOrg={(id) => {
          if (selectedRootId === id) setSelectedRootId(null);
        }}
      />
    </div>
  );
}
