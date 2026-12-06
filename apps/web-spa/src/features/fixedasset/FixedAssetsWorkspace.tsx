import * as React from 'react';
import { Building2, Calculator, CheckCircle2, Plus } from 'lucide-react';
import { toast } from 'sonner';
import { VirtualizedTable, type ColumnDef } from '@/components/data-table/VirtualizedTable';
import { Breadcrumbs } from '@/components/ui/Breadcrumbs';
import { Button } from '@/components/ui/Button';
import { KpiCard } from '@/components/ui/KpiCard';
import { Select } from '@/components/ui/Select';
import { StatusBadge } from '@/components/ui/StatusBadge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/Tabs';
import { addDecimals, formatCurrency } from '@/lib/decimal';
import { showApiError, todayIso } from '@/lib/feature-utils';
import { hasUserPermission } from '@/lib/permissions';
import { useAuthStore } from '@/store/auth-store';
import { useUiStore } from '@/store/ui-store';
import { FixedAssetDetailDrawer } from './FixedAssetDetailDrawer';
import {
  CreateCategoryDialog,
  CreateFixedAssetDialog,
  DepreciateAssetDialog,
  DisposeAssetDialog,
} from './FixedAssetDialogs';
import {
  useAssetCategoriesQuery,
  useCapitalizeAssetMutation,
  useFixedAssetsQuery,
  type AssetCategoryDto,
  type FixedAssetDto,
} from './fixedasset-api';

export function FixedAssetsWorkspace() {
  const { user, activeOrg } = useAuthStore();
  const { locale } = useUiStore();
  const orgId = activeOrg?.id;
  const currency = activeOrg?.functionalCurrency ?? 'IDR';
  const canWrite = hasUserPermission(user, ['fixedasset:write', 'fixedasset.create']);

  const [tab, setTab] = React.useState('assets');
  const [statusFilter, setStatusFilter] = React.useState('ALL');
  const [page, setPage] = React.useState(1);
  const [selectedAsset, setSelectedAsset] = React.useState<FixedAssetDto | null>(null);
  const [createAssetOpen, setCreateAssetOpen] = React.useState(false);
  const [createCatOpen, setCreateCatOpen] = React.useState(false);
  const [depreciateOpen, setDepreciateOpen] = React.useState(false);
  const [disposeOpen, setDisposeOpen] = React.useState(false);

  const assetsQ = useFixedAssetsQuery(orgId, statusFilter, page);
  const categoriesQ = useAssetCategoriesQuery(orgId);
  const capitalize = useCapitalizeAssetMutation();

  const assets = React.useMemo(() => assetsQ.data?.items ?? [], [assetsQ.data]);
  const categories = categoriesQ.data?.items ?? [];

  const totals = React.useMemo(() => {
    let totalCost = '0';
    let totalNbv = '0';
    let activeCount = 0;
    for (const a of assets) {
      totalCost = addDecimals(totalCost, a.acquisitionCost, 4);
      totalNbv = addDecimals(totalNbv, a.netBookValue, 4);
      if (a.status === 'Active') activeCount++;
    }
    return { totalCost, totalNbv, activeCount };
  }, [assets]);

  const assetColumns: ColumnDef<FixedAssetDto>[] = [
    { header: 'Asset No', accessorKey: 'assetNo', width: '130px', className: 'font-mono font-semibold' },
    { header: 'Name', accessorKey: 'name' },
    { header: 'Method', accessorKey: 'depreciationMethod', width: '140px' },
    {
      header: 'Acquisition Cost',
      align: 'right',
      width: '160px',
      cell: (r) => <span className="font-mono tabular-nums">{formatCurrency(r.acquisitionCost, currency, locale)}</span>,
    },
    {
      header: 'Net Book Value',
      align: 'right',
      width: '160px',
      cell: (r) => <span className="font-mono tabular-nums font-semibold">{formatCurrency(r.netBookValue, currency, locale)}</span>,
    },
    {
      header: 'Status',
      width: '120px',
      cell: (r) => <StatusBadge status={r.status.toUpperCase()} label={r.status} />,
    },
  ];

  const categoryColumns: ColumnDef<AssetCategoryDto>[] = [
    { header: 'Code', accessorKey: 'code', width: '130px', className: 'font-mono font-semibold' },
    { header: 'Category Name', accessorKey: 'name' },
    { header: 'Default Method', accessorKey: 'defaultDepreciationMethod', width: '160px' },
    {
      header: 'Useful Life (Mo)',
      align: 'right',
      width: '130px',
      cell: (r) => <span className="font-mono tabular-nums">{r.defaultUsefulLifeMonths ?? '—'}</span>,
    },
    {
      header: 'Scope',
      width: '110px',
      cell: (r) => <StatusBadge status={r.isSystem ? 'ISSUED' : 'ACTIVE'} label={r.isSystem ? 'System' : 'Tenant'} />,
    },
  ];

  const handleCapitalize = async (asset: FixedAssetDto) => {
    try {
      await capitalize.mutateAsync({
        id: asset.id,
        rowVersion: asset.rowVersion,
        transactionDate: todayIso(),
      });
      toast.success(`Asset ${asset.assetNo} capitalized`);
      setSelectedAsset(null);
    } catch (err) {
      showApiError(err, 'Capitalize failed');
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div className="space-y-1">
          <Breadcrumbs items={[{ label: 'FI' }, { label: 'Asset Accounting (FI-AA)' }]} />
          <h1 className="text-xl font-bold tracking-tight text-slate-900 dark:text-slate-100">
            Asset Accounting & Depreciation Register
          </h1>
        </div>
        {canWrite ? (
          <div className="flex items-center gap-2">
            <Button variant="outline" size="sm" leftIcon={<Plus className="h-4 w-4" />} onClick={() => setCreateCatOpen(true)}>
              New Category
            </Button>
            <Button variant="primary" size="sm" leftIcon={<Plus className="h-4 w-4" />} onClick={() => setCreateAssetOpen(true)}>
              New Fixed Asset
            </Button>
          </div>
        ) : null}
      </div>

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
        <KpiCard
          label="Total Acquisition Cost"
          value={<span className="font-mono tabular-nums">{formatCurrency(totals.totalCost, currency, locale)}</span>}
          icon={<Building2 className="h-4 w-4" />}
          accent="brand"
          isLoading={assetsQ.isLoading}
        />
        <KpiCard
          label="Total Net Book Value"
          value={<span className="font-mono tabular-nums">{formatCurrency(totals.totalNbv, currency, locale)}</span>}
          icon={<Calculator className="h-4 w-4" />}
          accent="emerald"
          isLoading={assetsQ.isLoading}
        />
        <KpiCard
          label="Active Assets / Categories"
          value={`${totals.activeCount} / ${categories.length}`}
          icon={<CheckCircle2 className="h-4 w-4" />}
          accent="sky"
          isLoading={assetsQ.isLoading}
        />
      </div>

      <Tabs value={tab} onValueChange={setTab}>
        <TabsList>
          <TabsTrigger value="assets">Fixed Assets ({assets.length})</TabsTrigger>
          <TabsTrigger value="categories">Categories ({categories.length})</TabsTrigger>
        </TabsList>

        <TabsContent value="assets" className="pt-4">
          <VirtualizedTable
            data={assets}
            columns={assetColumns}
            isLoading={assetsQ.isLoading}
            error={assetsQ.error}
            onRetry={() => void assetsQ.refetch()}
            onRowClick={(r) => setSelectedAsset(r)}
            emptyTitle="No fixed assets found"
            emptyDescription="Register a fixed asset draft and capitalize it to begin depreciation tracking."
            toolbar={{
              filters: (
                <Select
                  value={statusFilter}
                  onValueChange={(v) => {
                    setStatusFilter(v);
                    setPage(1);
                  }}
                  options={[
                    { value: 'ALL', label: 'All Statuses' },
                    { value: 'Draft', label: 'Draft' },
                    { value: 'Active', label: 'Active' },
                    { value: 'Disposed', label: 'Disposed' },
                  ]}
                />
              ),
            }}
            pagination={
              assetsQ.data?.page
                ? {
                    page,
                    size: assetsQ.data.page.size,
                    totalElements: assetsQ.data.page.totalElements,
                    totalPages: assetsQ.data.page.totalPages,
                    onPageChange: setPage,
                  }
                : undefined
            }
          />
        </TabsContent>

        <TabsContent value="categories" className="pt-4">
          <VirtualizedTable
            data={categories}
            columns={categoryColumns}
            isLoading={categoriesQ.isLoading}
            error={categoriesQ.error}
            onRetry={() => void categoriesQ.refetch()}
            emptyTitle="No asset categories"
          />
        </TabsContent>
      </Tabs>

      <FixedAssetDetailDrawer
        orgId={orgId}
        asset={selectedAsset}
        currency={currency}
        locale={locale}
        canWrite={canWrite}
        isCapitalizing={capitalize.isPending}
        onClose={() => setSelectedAsset(null)}
        onCapitalize={(asset) => void handleCapitalize(asset)}
        onOpenDepreciate={() => setDepreciateOpen(true)}
        onOpenDispose={() => setDisposeOpen(true)}
      />

      <CreateCategoryDialog open={createCatOpen} onOpenChange={setCreateCatOpen} />
      <CreateFixedAssetDialog
        open={createAssetOpen}
        onOpenChange={setCreateAssetOpen}
        orgId={orgId}
        categories={categories}
      />
      <DepreciateAssetDialog
        open={depreciateOpen}
        onOpenChange={setDepreciateOpen}
        asset={selectedAsset}
        currency={currency}
        locale={locale}
        onCompleted={() => setSelectedAsset(null)}
      />
      <DisposeAssetDialog
        open={disposeOpen}
        onOpenChange={setDisposeOpen}
        asset={selectedAsset}
        onCompleted={() => setSelectedAsset(null)}
      />
    </div>
  );
}
