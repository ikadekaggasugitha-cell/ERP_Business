import { useCallback, useMemo, useState } from 'react';
import { CheckSquare, FileCheck2, GitBranch, Layers, Plus, ShieldAlert } from 'lucide-react';
import { toast } from 'sonner';
import { Button } from '@/components/ui/Button';
import { DomainErrorBoundary } from '@/components/ui/DomainErrorBoundary';
import { KpiCard } from '@/components/ui/KpiCard';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/Tabs';
import { ApiClientError, extractApiFieldErrors } from '@/lib/api';
import { hasUserPermission } from '@/lib/permissions';
import { useAuthStore } from '@/store/auth-store';
import { CreateWorkflowDefinitionDialog } from './CreateWorkflowDefinitionDialog';
import { CreateWorkflowInstanceDialog } from './CreateWorkflowInstanceDialog';
import { WorkflowDefinitionsTab } from './WorkflowDefinitionsTab';
import { WorkflowDecisionDialog, type WorkflowDecisionModalState } from './WorkflowDialogs';
import { WorkflowInstanceDrawer } from './WorkflowInstanceDrawer';
import { WorkflowInstancesTab } from './WorkflowInstancesTab';
import { WorkflowTasksTab } from './WorkflowTasksTab';
import {
  useApproveWorkflowTaskMutation,
  useRejectWorkflowTaskMutation,
  useWorkflowDefinitionsQuery,
  useWorkflowInstancesQuery,
  useWorkflowTasksQuery,
  type WorkflowTask,
} from './workflow-api';
import { useWorkflowText } from './workflow-i18n';

export function WorkflowWorkspace() {
  const user = useAuthStore((s) => s.user);
  const activeOrg = useAuthStore((s) => s.activeOrg);
  const orgId = activeOrg?.id;
  const canApprove = hasUserPermission(user, 'workflow:approve');
  const canWrite = hasUserPermission(user, 'workflow:write');

  return (
    <DomainErrorBoundary resetKey={orgId}>
      <WorkflowWorkspaceInner
        orgId={orgId}
        currentUserId={user?.id}
        canApprove={canApprove}
        canWrite={canWrite}
      />
    </DomainErrorBoundary>
  );
}

interface WorkflowWorkspaceInnerProps {
  orgId: string | undefined;
  currentUserId: string | undefined;
  canApprove: boolean;
  canWrite: boolean;
}

function WorkflowWorkspaceInner({
  orgId,
  currentUserId,
  canApprove,
  canWrite,
}: WorkflowWorkspaceInnerProps) {
  const txt = useWorkflowText();
  const [activeTab, setActiveTab] = useState('tasks');
  const [taskStatusFilter, setTaskStatusFilter] = useState('pending');
  const [taskPage, setTaskPage] = useState(1);

  const [instStatusFilter, setInstStatusFilter] = useState('ALL');
  const [instPage, setInstPage] = useState(1);

  const [docTypeFilter, setDocTypeFilter] = useState('');
  const [defPage, setDefPage] = useState(1);

  const [drawerInstanceId, setDrawerInstanceId] = useState<string | null>(null);
  const [createDefOpen, setCreateDefOpen] = useState(false);
  const [createInstOpen, setCreateInstOpen] = useState(false);

  const [decisionModal, setDecisionModal] = useState<WorkflowDecisionModalState | null>(null);
  const [decisionComment, setDecisionComment] = useState('');
  const [sodAlertMessage, setSodAlertMessage] = useState<string | null>(null);

  const tasksQuery = useWorkflowTasksQuery(orgId, taskStatusFilter, taskPage, 25);
  const instancesQuery = useWorkflowInstancesQuery(orgId, instStatusFilter, instPage, 25);
  const definitionsQuery = useWorkflowDefinitionsQuery(orgId, docTypeFilter, defPage, 50);

  const approveMutation = useApproveWorkflowTaskMutation();
  const rejectMutation = useRejectWorkflowTaskMutation();

  const tasks = useMemo(() => tasksQuery.data?.items ?? [], [tasksQuery.data]);
  const taskMeta = tasksQuery.data?.page;
  const instances = useMemo(() => instancesQuery.data?.items ?? [], [instancesQuery.data]);
  const instanceMeta = instancesQuery.data?.page;
  const definitions = useMemo(() => definitionsQuery.data?.items ?? [], [definitionsQuery.data]);
  const definitionMeta = definitionsQuery.data?.page;

  const pendingOnPage = useMemo(() => tasks.filter((t) => !t.decision).length, [tasks]);
  const sodCountOnPage = useMemo(
    () => tasks.filter((t) => Boolean(currentUserId && t.createdBy === currentUserId)).length,
    [tasks, currentUserId],
  );

  const openDecisionDialog = useCallback((mode: 'Approve' | 'Reject', task: WorkflowTask) => {
    setDecisionComment('');
    setSodAlertMessage(null);
    setDecisionModal({ mode, task });
  }, []);

  const handleConfirmDecision = async () => {
    if (!decisionModal) return;
    const { mode, task } = decisionModal;
    try {
      if (mode === 'Approve') {
        await approveMutation.mutateAsync({
          id: task.id,
          rowVersion: task.rowVersion,
          comment: decisionComment,
        });
        toast.success(txt.approvedToast);
      } else {
        await rejectMutation.mutateAsync({
          id: task.id,
          rowVersion: task.rowVersion,
          comment: decisionComment,
        });
        toast.success(txt.rejectedToast);
      }
      setDecisionModal(null);
    } catch (err) {
      if (err instanceof ApiClientError && err.code === 'SOD_VIOLATION') {
        const msg = `${err.message} (${err.code})`;
        setSodAlertMessage(msg);
        toast.error(msg);
        return;
      }
      toast.error(extractApiFieldErrors(err).message);
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-[var(--text-primary)]">
            {txt.title}
          </h1>
          <p className="mt-1 text-sm text-[var(--text-secondary)]">{txt.subtitle}</p>
        </div>

        {canWrite && (
          <div className="flex flex-wrap items-center gap-2">
            <Button variant="secondary" onClick={() => setCreateInstOpen(true)}>
              <Plus className="mr-1.5 h-4 w-4" />
              {txt.createInstance}
            </Button>
            <Button onClick={() => setCreateDefOpen(true)}>
              <Plus className="mr-1.5 h-4 w-4" />
              {txt.createDefinition}
            </Button>
          </div>
        )}
      </div>

      {(!canApprove || !canWrite) && (
        <div
          role="status"
          className="rounded-xl border border-amber-500/30 bg-amber-500/10 px-4 py-2.5 text-xs font-medium text-amber-800 dark:text-amber-300"
        >
          {txt.readOnlyHint}
        </div>
      )}

      {sodAlertMessage && (
        <div
          role="alert"
          className="flex items-center justify-between gap-3 rounded-xl border border-rose-500/40 bg-rose-500/10 px-4 py-3 text-sm text-rose-800 dark:text-rose-200"
        >
          <div className="flex items-center gap-2">
            <ShieldAlert className="h-4 w-4 shrink-0" />
            <span>{sodAlertMessage}</span>
          </div>
          <Button size="sm" variant="ghost" onClick={() => setSodAlertMessage(null)}>
            Dismiss
          </Button>
        </div>
      )}

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <KpiCard
          label={txt.kpiPendingTasks}
          value={String(taskStatusFilter === 'pending' ? (taskMeta?.totalElements ?? pendingOnPage) : pendingOnPage)}
          accent="amber"
          icon={<CheckSquare className="h-4 w-4" />}
        />
        <KpiCard
          label={txt.kpiInstances}
          value={String(instanceMeta?.totalElements ?? instances.length)}
          accent="sky"
          icon={<GitBranch className="h-4 w-4" />}
        />
        <KpiCard
          label={txt.kpiDefinitions}
          value={String(definitionMeta?.totalElements ?? definitions.length)}
          accent="emerald"
          icon={<Layers className="h-4 w-4" />}
        />
        <KpiCard
          label={txt.kpiSodGuarded}
          value={String(sodCountOnPage)}
          accent="rose"
          icon={<ShieldAlert className="h-4 w-4" />}
        />
      </div>

      <Tabs value={activeTab} onValueChange={setActiveTab}>
        <TabsList>
          <TabsTrigger value="tasks">
            <FileCheck2 className="mr-1.5 h-4 w-4" />
            {txt.tabTasks}
          </TabsTrigger>
          <TabsTrigger value="instances">
            <GitBranch className="mr-1.5 h-4 w-4" />
            {txt.tabInstances}
          </TabsTrigger>
          <TabsTrigger value="definitions">
            <Layers className="mr-1.5 h-4 w-4" />
            {txt.tabDefinitions}
          </TabsTrigger>
        </TabsList>

        <TabsContent value="tasks" className="mt-4">
          <WorkflowTasksTab
            tasks={tasks}
            pageMeta={taskMeta}
            page={taskPage}
            statusFilter={taskStatusFilter}
            isLoading={tasksQuery.isLoading}
            error={tasksQuery.error}
            canApprove={canApprove}
            currentUserId={currentUserId}
            onPageChange={setTaskPage}
            onStatusFilterChange={setTaskStatusFilter}
            onRetry={() => void tasksQuery.refetch()}
            onOpenDecision={openDecisionDialog}
            onInspectInstance={setDrawerInstanceId}
            txt={txt}
          />
        </TabsContent>

        <TabsContent value="instances" className="mt-4">
          <WorkflowInstancesTab
            instances={instances}
            pageMeta={instanceMeta}
            page={instPage}
            statusFilter={instStatusFilter}
            isLoading={instancesQuery.isLoading}
            error={instancesQuery.error}
            onPageChange={setInstPage}
            onStatusFilterChange={setInstStatusFilter}
            onRetry={() => void instancesQuery.refetch()}
            onInspectInstance={setDrawerInstanceId}
            txt={txt}
          />
        </TabsContent>

        <TabsContent value="definitions" className="mt-4">
          <WorkflowDefinitionsTab
            definitions={definitions}
            pageMeta={definitionMeta}
            page={defPage}
            docTypeFilter={docTypeFilter}
            isLoading={definitionsQuery.isLoading}
            error={definitionsQuery.error}
            onPageChange={setDefPage}
            onDocTypeFilterChange={setDocTypeFilter}
            onRetry={() => void definitionsQuery.refetch()}
            txt={txt}
          />
        </TabsContent>
      </Tabs>

      <WorkflowInstanceDrawer
        open={Boolean(drawerInstanceId)}
        onOpenChange={(nextOpen) => {
          if (!nextOpen) setDrawerInstanceId(null);
        }}
        instanceId={drawerInstanceId}
        orgId={orgId}
        currentUserId={currentUserId}
      />

      <CreateWorkflowDefinitionDialog open={createDefOpen} onOpenChange={setCreateDefOpen} />

      <CreateWorkflowInstanceDialog
        open={createInstOpen}
        onOpenChange={setCreateInstOpen}
        definitions={definitions}
      />

      <WorkflowDecisionDialog
        decisionModal={decisionModal}
        decisionComment={decisionComment}
        onDecisionCommentChange={setDecisionComment}
        sodAlertMessage={sodAlertMessage}
        currentUserId={currentUserId}
        isPending={approveMutation.isPending || rejectMutation.isPending}
        onClose={() => setDecisionModal(null)}
        onConfirm={() => void handleConfirmDecision()}
        txt={txt}
      />
    </div>
  );
}
