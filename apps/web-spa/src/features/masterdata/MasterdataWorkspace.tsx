import { useMemo, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import {
  Building2,
  Database,
  Package,
  Plus,
  RefreshCw,
  ShieldAlert,
  Tag,
  Users,
} from 'lucide-react';
import { Button } from '../../components/ui/Button';
import { DomainErrorBoundary } from '../../components/ui/DomainErrorBoundary';
import { KpiCard } from '../../components/ui/KpiCard';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../../components/ui/Tabs';
import { hasUserPermission } from '../../lib/permissions';
import { useAuthStore } from '../../store/auth-store';
import { useUiStore } from '../../store/ui-store';
import { listItems, listParties } from './api';
import { ItemsTab } from './ItemsTab';
import { DeleteItemDialog, ItemFormDialog } from './ItemDialogs';
import { ItemDetailDrawer, PartyDetailDrawer } from './MasterdataDrawers';
import { PartiesTab } from './PartiesTab';
import { DeletePartyDialog, PartyFormDialog } from './PartyDialogs';
import type { ItemRecord, PartyRecord } from './types';

function MasterdataContent() {
  const { user, activeOrg } = useAuthStore();
  const { locale } = useUiStore();
  const activeOrgId = activeOrg?.id ?? 'default-org';
  const canWrite = hasUserPermission(user, 'masterdata:write');

  const [activeTab, setActiveTab] = useState<'parties' | 'items'>('parties');

  // Parties state
  const [partyPage, setPartyPage] = useState(1);
  const [partyTypeFilter, setPartyTypeFilter] = useState<string>('ALL');
  const [partySearch, setPartySearch] = useState('');
  const [partyDialogOpen, setPartyDialogOpen] = useState(false);
  const [editingParty, setEditingParty] = useState<PartyRecord | null>(null);
  const [selectedPartyId, setSelectedPartyId] = useState<string | null>(null);
  const [deletingParty, setDeletingParty] = useState<PartyRecord | null>(null);

  // Items state
  const [itemPage, setItemPage] = useState(1);
  const [itemTypeFilter, setItemTypeFilter] = useState<string>('ALL');
  const [itemSearch, setItemSearch] = useState('');
  const [itemDialogOpen, setItemDialogOpen] = useState(false);
  const [editingItem, setEditingItem] = useState<ItemRecord | null>(null);
  const [selectedItemId, setSelectedItemId] = useState<string | null>(null);
  const [deletingItem, setDeletingItem] = useState<ItemRecord | null>(null);

  const partiesQuery = useQuery({
    queryKey: ['business-partners', activeOrgId, partyPage, partyTypeFilter],
    queryFn: () =>
      listParties({
        page: partyPage,
        size: 50,
        partyType: partyTypeFilter,
      }),
  });

  const itemsQuery = useQuery({
    queryKey: ['inventory-items', activeOrgId, itemPage, itemTypeFilter],
    queryFn: () =>
      listItems({
        page: itemPage,
        size: 50,
        itemType: itemTypeFilter,
      }),
  });

  const openCreateParty = () => {
    setEditingParty(null);
    setPartyDialogOpen(true);
  };

  const openEditParty = (party: PartyRecord) => {
    setEditingParty(party);
    setPartyDialogOpen(true);
  };

  const openCreateItem = () => {
    setEditingItem(null);
    setItemDialogOpen(true);
  };

  const openEditItem = (item: ItemRecord) => {
    setEditingItem(item);
    setItemDialogOpen(true);
  };

  const rawParties = useMemo(() => partiesQuery.data?.items ?? [], [partiesQuery.data?.items]);
  const filteredParties = useMemo(() => {
    const q = partySearch.trim().toLowerCase();
    if (!q) return rawParties;
    return rawParties.filter(
      (p) =>
        p.code.toLowerCase().includes(q) ||
        p.name.toLowerCase().includes(q) ||
        (p.taxId ?? '').toLowerCase().includes(q)
    );
  }, [rawParties, partySearch]);

  const rawItems = useMemo(() => itemsQuery.data?.items ?? [], [itemsQuery.data?.items]);
  const filteredItems = useMemo(() => {
    const q = itemSearch.trim().toLowerCase();
    if (!q) return rawItems;
    return rawItems.filter(
      (i) =>
        i.code.toLowerCase().includes(q) ||
        i.name.toLowerCase().includes(q) ||
        i.baseUom.toLowerCase().includes(q)
    );
  }, [rawItems, itemSearch]);

  const vendorCount = rawParties.filter(
    (p) => p.partyType === 'vendor' || p.partyType === 'both'
  ).length;
  const stockCount = rawItems.filter((i) => i.itemType === 'stock').length;

  return (
    <div className="space-y-6">
      <header className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="flex items-start gap-3">
          <div className="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl bg-brand-600/10 text-brand-700 dark:bg-brand-500/20 dark:text-brand-300">
            <Database className="h-5 w-5" />
          </div>
          <div>
            <div className="flex flex-wrap items-center gap-2">
              <h1 className="text-xl font-bold tracking-tight text-slate-900 dark:text-slate-100">
                Business Partner &amp; Material Master
              </h1>
              {!canWrite ? (
                <span className="inline-flex items-center gap-1 rounded-full bg-slate-100 px-2.5 py-0.5 text-[11px] font-medium text-slate-600 dark:bg-slate-800 dark:text-slate-300">
                  <ShieldAlert className="h-3 w-3" /> Read-only
                </span>
              ) : null}
            </div>
            <p className="text-sm text-slate-500 dark:text-slate-400">
              Central registry of customers, suppliers, tax IDs, SKUs, and units of measure.
            </p>
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <Button
            variant="outline"
            size="sm"
            leftIcon={<RefreshCw className="h-3.5 w-3.5" />}
            onClick={() => {
              void partiesQuery.refetch();
              void itemsQuery.refetch();
            }}
          >
            Refresh
          </Button>
          {canWrite ? (
            <Button
              variant="primary"
              size="sm"
              leftIcon={<Plus className="h-4 w-4" />}
              onClick={activeTab === 'parties' ? openCreateParty : openCreateItem}
            >
              {activeTab === 'parties' ? 'New Partner' : 'New Item'}
            </Button>
          ) : null}
        </div>
      </header>

      <div className="grid grid-cols-1 gap-3.5 sm:grid-cols-2 lg:grid-cols-4">
        <KpiCard
          label="Business Partners"
          value={String(partiesQuery.data?.page.totalElements ?? rawParties.length)}
          subtitle="Total registered parties"
          icon={<Users className="h-4 w-4" />}
          accent="brand"
          isLoading={partiesQuery.isLoading}
          onClick={() => setActiveTab('parties')}
        />
        <KpiCard
          label="Active Suppliers"
          value={String(vendorCount)}
          subtitle="Vendor & dual-role partners"
          icon={<Building2 className="h-4 w-4" />}
          accent="amber"
          isLoading={partiesQuery.isLoading}
          onClick={() => setActiveTab('parties')}
        />
        <KpiCard
          label="Catalog Items"
          value={String(itemsQuery.data?.page.totalElements ?? rawItems.length)}
          subtitle="Registered SKUs & services"
          icon={<Package className="h-4 w-4" />}
          accent="emerald"
          isLoading={itemsQuery.isLoading}
          onClick={() => setActiveTab('items')}
        />
        <KpiCard
          label="Stockable SKUs"
          value={String(stockCount)}
          subtitle="Tracked in inventory ledger"
          icon={<Tag className="h-4 w-4" />}
          accent="sky"
          isLoading={itemsQuery.isLoading}
          onClick={() => setActiveTab('items')}
        />
      </div>

      <Tabs value={activeTab} onValueChange={(v) => setActiveTab(v as 'parties' | 'items')}>
        <TabsList>
          <TabsTrigger value="parties">
            Business Partners ({partiesQuery.data?.page.totalElements ?? rawParties.length})
          </TabsTrigger>
          <TabsTrigger value="items">
            Items &amp; Materials ({itemsQuery.data?.page.totalElements ?? rawItems.length})
          </TabsTrigger>
        </TabsList>

        <TabsContent value="parties">
          <PartiesTab
            parties={filteredParties}
            pageMeta={partiesQuery.data?.page}
            page={partyPage}
            onPageChange={setPartyPage}
            typeFilter={partyTypeFilter}
            onTypeFilterChange={setPartyTypeFilter}
            search={partySearch}
            onSearchChange={setPartySearch}
            isLoading={partiesQuery.isLoading}
            error={partiesQuery.error}
            onRetry={() => void partiesQuery.refetch()}
            canWrite={canWrite}
            onSelectParty={setSelectedPartyId}
            onEditParty={openEditParty}
            onDeleteParty={setDeletingParty}
          />
        </TabsContent>

        <TabsContent value="items">
          <ItemsTab
            items={filteredItems}
            pageMeta={itemsQuery.data?.page}
            page={itemPage}
            onPageChange={setItemPage}
            typeFilter={itemTypeFilter}
            onTypeFilterChange={setItemTypeFilter}
            search={itemSearch}
            onSearchChange={setItemSearch}
            isLoading={itemsQuery.isLoading}
            error={itemsQuery.error}
            onRetry={() => void itemsQuery.refetch()}
            canWrite={canWrite}
            onSelectItem={setSelectedItemId}
            onEditItem={openEditItem}
            onDeleteItem={setDeletingItem}
          />
        </TabsContent>
      </Tabs>

      <PartyFormDialog
        open={partyDialogOpen}
        onOpenChange={setPartyDialogOpen}
        editingParty={editingParty}
        onSaved={() => {
          setPartyDialogOpen(false);
          setEditingParty(null);
        }}
      />

      <ItemFormDialog
        open={itemDialogOpen}
        onOpenChange={setItemDialogOpen}
        editingItem={editingItem}
        onSaved={() => {
          setItemDialogOpen(false);
          setEditingItem(null);
        }}
      />

      <PartyDetailDrawer
        selectedPartyId={selectedPartyId}
        activeOrgId={activeOrgId}
        canWrite={canWrite}
        onClose={() => setSelectedPartyId(null)}
        onEdit={openEditParty}
        onDelete={setDeletingParty}
      />

      <ItemDetailDrawer
        selectedItemId={selectedItemId}
        activeOrgId={activeOrgId}
        locale={locale}
        canWrite={canWrite}
        onClose={() => setSelectedItemId(null)}
        onEdit={openEditItem}
        onDelete={setDeletingItem}
      />

      <DeletePartyDialog
        party={deletingParty}
        onClose={() => setDeletingParty(null)}
        onDeleted={() => {
          setDeletingParty(null);
          setSelectedPartyId(null);
        }}
      />

      <DeleteItemDialog
        item={deletingItem}
        onClose={() => setDeletingItem(null)}
        onDeleted={() => {
          setDeletingItem(null);
          setSelectedItemId(null);
        }}
      />
    </div>
  );
}

export function MasterdataWorkspace() {
  const activeOrgId = useAuthStore((s) => s.activeOrg?.id ?? 'default-org');
  return (
    <DomainErrorBoundary resetKey={activeOrgId}>
      <MasterdataContent />
    </DomainErrorBoundary>
  );
}
