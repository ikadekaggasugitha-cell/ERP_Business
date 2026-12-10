import { useCallback, useMemo, useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import {
  CheckCircle2,
  ClipboardList,
  Layers,
  Play,
  Plus,
  RefreshCw,
  ShieldAlert,
} from 'lucide-react';
import { PageHeader } from '../../components/layout/PageHeader';
import { Button } from '../../components/ui/Button';
import { DomainErrorBoundary } from '../../components/ui/DomainErrorBoundary';
import { KpiCard } from '../../components/ui/KpiCard';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../../components/ui/Tabs';
import { Decimal, formatNumber } from '../../lib/decimal';
import { hasUserPermission } from '../../lib/permissions';
import { useAuthStore } from '../../store/auth-store';
import { useUiStore } from '../../store/ui-store';
import { listBoms, listManufacturingItemLookups, listWorkOrders } from './api';
import { BomFormDialog } from './BomFormDialog';
import { BomsTab } from './BomsTab';
import { formatCodeName, indexById } from '../../lib/feature-utils';
import type { WorkOrderRecord } from './types';
import { MrpCapacityTab } from './MrpCapacityTab';
import { WorkOrderFormDialog } from './WorkOrderDialogs';
import { WorkCentersRoutingTab } from './WorkCentersRoutingTab';
import { WorkOrdersTab } from './WorkOrdersTab';

function ManufacturingContent() {
  const { user, activeOrg } = useAuthStore();
  const { locale } = useUiStore();
  const queryClient = useQueryClient();
  const activeOrgId = activeOrg?.id ?? 'default-org';
  const canWrite = hasUserPermission(user, 'manufacturing:write');

  const [activeTab, setActiveTab] = useState<'work-orders' | 'boms' | 'work-centers' | 'mrp-capacity'>('work-orders');
  const [woPage, setWoPage] = useState(1);
  const [woStatusFilter, setWoStatusFilter] = useState('ALL');
  const [bomPage, setBomPage] = useState(1);

  const [woDialogOpen, setWoDialogOpen] = useState(false);
  const [editingWo, setEditingWo] = useState<WorkOrderRecord | null>(null);
  const [bomDialogOpen, setBomDialogOpen] = useState(false);

  // Queries
  const workOrdersQuery = useQuery({
    queryKey: ['work-orders', activeOrgId, woPage, woStatusFilter],
    queryFn: () => listWorkOrders({ page: woPage, size: 50, status: woStatusFilter }),
  });

  const bomsQuery = useQuery({
    queryKey: ['boms', activeOrgId, bomPage],
    queryFn: () => listBoms(bomPage, 50),
  });

  const itemsLookupQuery = useQuery({
    queryKey: ['inventory-items', 'lookup', activeOrgId],
    queryFn: listManufacturingItemLookups,
    staleTime: 60_000,
  });

  const rawWorkOrders = useMemo(
    () => workOrdersQuery.data?.items ?? [],
    [workOrdersQuery.data?.items]
  );
  const rawBoms = useMemo(() => bomsQuery.data?.items ?? [], [bomsQuery.data?.items]);

  const itemMap = useMemo(() => indexById(itemsLookupQuery.data ?? []), [itemsLookupQuery.data]);
  const bomMap = useMemo(() => indexById(rawBoms), [rawBoms]);
  const formatItem = useCallback((id: string) => formatCodeName(itemMap, id), [itemMap]);

  const invalidateManufacturing = useCallback(() => {
    void queryClient.invalidateQueries({ queryKey: ['work-orders'] });
    void queryClient.invalidateQueries({ queryKey: ['boms'] });
    void queryClient.invalidateQueries({ queryKey: ['stock-balances'] });
    void queryClient.invalidateQueries({ queryKey: ['stock-movements'] });
  }, [queryClient]);

  const openCreateWo = () => {
    setEditingWo(null);
    setWoDialogOpen(true);
  };

  const openEditWo = (wo: WorkOrderRecord) => {
    setEditingWo(wo);
    setWoDialogOpen(true);
  };

  // Exact fixed-point Decimal KPIs
  const plannedCount = rawWorkOrders.filter((w) => w.status === 'Planned').length;
  const releasedCount = rawWorkOrders.filter((w) => w.status === 'Released').length;
  const totalProducedQty = useMemo(
    () =>
      Decimal.sum(
        rawWorkOrders.map((w) => w.producedQty || '0'),
        2
      ).toRawString(),
    [rawWorkOrders]
  );

  const itemOptions = useMemo(
    () =>
      (itemsLookupQuery.data ?? []).map((i) => ({
        value: i.id,
        label: `${i.code} — ${i.name}`,
        subtitle: i.baseUom,
        keywords: [i.code, i.name, i.baseUom],
      })),
    [itemsLookupQuery.data]
  );

  return (
    <div className="space-y-6">
      <PageHeader
        breadcrumbs={[{ label: 'MM / PP' }, { label: 'Production Planning' }]}
        title="Production Planning & Manufacturing"
        moduleCode="PP"
        badges={
          !canWrite ? (
            <span className="inline-flex items-center gap-1 rounded-md border border-border bg-surface-muted px-2 py-0.5 text-xs font-medium text-ink-2">
                  <ShieldAlert className="h-3 w-3" /> Read-only
            </span>
          ) : undefined
        }
        subtitle="Multi-level bills of materials, production work order release, and output completion."
        actions={
          <>
            <Button
            variant="outline"
            size="sm"
            leftIcon={<RefreshCw className="h-3.5 w-3.5" />}
              onClick={invalidateManufacturing}
            >
              Refresh
            </Button>
            {canWrite ? (
              <>
                <Button
            variant="outline"
            size="sm"
                leftIcon={<Layers className="h-3.5 w-3.5" />}
                  onClick={() => setBomDialogOpen(true)}
                >
                  New BOM
                </Button>
                <Button
                variant="primary"
            size="sm"
                leftIcon={<Plus className="h-4 w-4" />}
                  onClick={openCreateWo}
                >
                  New Work Order
                </Button>
              </>
            ) : null}
          </>
        }
      />

      <div className="grid grid-cols-1 gap-3.5 sm:grid-cols-2 lg:grid-cols-4">
        <KpiCard
          label="Work Orders"
          value={String(workOrdersQuery.data?.page.totalElements ?? rawWorkOrders.length)}
          subtitle={`Planned: ${plannedCount} · Released: ${releasedCount}`}
          icon={<ClipboardList className="h-4 w-4" />}
          accent="brand"
          isLoading={workOrdersQuery.isLoading}
          onClick={() => setActiveTab('work-orders')}
        />
        <KpiCard
          label="In Production"
          value={String(releasedCount)}
          subtitle="Released to shop floor"
          icon={<Play className="h-4 w-4" />}
          accent="sky"
          isLoading={workOrdersQuery.isLoading}
          onClick={() => setActiveTab('work-orders')}
        />
        <KpiCard
          label="Total Output (Page)"
          value={formatNumber(totalProducedQty, 2, locale)}
          subtitle="Finished units completed"
          icon={<CheckCircle2 className="h-4 w-4" />}
          accent="emerald"
          isLoading={workOrdersQuery.isLoading}
          onClick={() => setActiveTab('work-orders')}
        />
        <KpiCard
          label="Bills of Materials"
          value={String(bomsQuery.data?.page.totalElements ?? rawBoms.length)}
          subtitle="Production recipes"
          icon={<Layers className="h-4 w-4" />}
          accent="amber"
          isLoading={bomsQuery.isLoading}
          onClick={() => setActiveTab('boms')}
        />
      </div>

      <Tabs value={activeTab} onValueChange={(v) => setActiveTab(v as 'work-orders' | 'boms' | 'work-centers' | 'mrp-capacity')}>
        <TabsList>
          <TabsTrigger value="work-orders">
            Work Orders ({workOrdersQuery.data?.page.totalElements ?? rawWorkOrders.length})
          </TabsTrigger>
          <TabsTrigger value="boms">
            Bill of Materials ({bomsQuery.data?.page.totalElements ?? rawBoms.length})
          </TabsTrigger>
          <TabsTrigger value="work-centers">
            Work Centers & Routing
          </TabsTrigger>
          <TabsTrigger value="mrp-capacity">
            MRP Live & Capacity
          </TabsTrigger>
        </TabsList>

        <TabsContent value="work-orders">
          <WorkOrdersTab
            activeOrgId={activeOrgId}
            workOrders={rawWorkOrders}
            pageMeta={workOrdersQuery.data?.page}
            page={woPage}
            onPageChange={setWoPage}
            statusFilter={woStatusFilter}
            onStatusFilterChange={setWoStatusFilter}
            isLoading={workOrdersQuery.isLoading}
            error={workOrdersQuery.error}
            onRetry={() => void workOrdersQuery.refetch()}
            canWrite={canWrite}
            locale={locale}
            bomMap={bomMap}
            formatItem={formatItem}
            onEditWo={openEditWo}
            onMutated={invalidateManufacturing}
          />
        </TabsContent>

        <TabsContent value="boms">
          <BomsTab
            activeOrgId={activeOrgId}
            boms={rawBoms}
            pageMeta={bomsQuery.data?.page}
            page={bomPage}
            onPageChange={setBomPage}
            isLoading={bomsQuery.isLoading}
            error={bomsQuery.error}
            onRetry={() => void bomsQuery.refetch()}
            locale={locale}
            formatItem={formatItem}
          />
        </TabsContent>

        <TabsContent value="work-centers">
          <WorkCentersRoutingTab
            activeOrgId={activeOrgId}
            canWrite={canWrite}
            currencyCode={activeOrg?.functionalCurrency ?? 'IDR'}
            locale={locale}
            boms={rawBoms}
          />
        </TabsContent>

        <TabsContent value="mrp-capacity">
          <MrpCapacityTab
            activeOrgId={activeOrgId}
            isActive={activeTab === 'mrp-capacity'}
            locale={locale}
            boms={rawBoms}
            formatItem={formatItem}
          />
        </TabsContent>
      </Tabs>

      <WorkOrderFormDialog
        open={woDialogOpen}
        onOpenChange={setWoDialogOpen}
        editingWo={editingWo}
        boms={rawBoms}
        itemOptions={itemOptions}
        formatItem={formatItem}
        onSaved={() => {
          setWoDialogOpen(false);
          setEditingWo(null);
          invalidateManufacturing();
        }}
      />

      <BomFormDialog
        open={bomDialogOpen}
        onOpenChange={setBomDialogOpen}
        itemOptions={itemOptions}
        itemMap={itemMap}
        onCreated={() => {
          setBomDialogOpen(false);
          invalidateManufacturing();
        }}
      />
    </div>
  );
}

export function ManufacturingWorkspace() {
  const activeOrgId = useAuthStore((s) => s.activeOrg?.id ?? 'default-org');
  return (
    <DomainErrorBoundary resetKey={activeOrgId}>
      <ManufacturingContent />
    </DomainErrorBoundary>
  );
}
