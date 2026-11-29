import { useQuery } from '@tanstack/react-query';
import { Edit3, MapPin, Trash2 } from 'lucide-react';
import { Button } from '../../components/ui/Button';
import { ErrorState } from '../../components/ui/ErrorState';
import { SideDrawer } from '../../components/ui/SideDrawer';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { formatNumber } from '../../lib/decimal';
import { getItem, getParty } from './api';
import { ITEM_TYPE_BADGE, PARTY_TYPE_BADGE } from './masterdata-helpers';
import type { ItemRecord, PartyRecord } from './types';

export interface PartyDetailDrawerProps {
  selectedPartyId: string | null;
  activeOrgId: string;
  canWrite: boolean;
  onClose: () => void;
  onEdit: (party: PartyRecord) => void;
  onDelete: (party: PartyRecord) => void;
}

export function PartyDetailDrawer({
  selectedPartyId,
  activeOrgId,
  canWrite,
  onClose,
  onEdit,
  onDelete,
}: PartyDetailDrawerProps) {
  const partyDetailQuery = useQuery({
    queryKey: ['business-partners', 'detail', activeOrgId, selectedPartyId],
    queryFn: () => getParty(selectedPartyId as string),
    enabled: Boolean(selectedPartyId),
  });

  return (
    <SideDrawer
      open={Boolean(selectedPartyId)}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title={
        partyDetailQuery.data
          ? `${partyDetailQuery.data.code} — ${partyDetailQuery.data.name}`
          : 'Partner Details'
      }
      description="Registered partner profile and physical addresses."
      footer={
        partyDetailQuery.data && canWrite ? (
          <>
            <Button
              variant="danger"
              size="sm"
              leftIcon={<Trash2 className="h-3.5 w-3.5" />}
              onClick={() => onDelete(partyDetailQuery.data)}
            >
              Delete
            </Button>
            <Button
              variant="primary"
              size="sm"
              leftIcon={<Edit3 className="h-3.5 w-3.5" />}
              onClick={() => onEdit(partyDetailQuery.data)}
            >
              Edit Partner
            </Button>
          </>
        ) : undefined
      }
    >
      {partyDetailQuery.isLoading ? (
        <p className="text-sm text-slate-500">Loading partner details...</p>
      ) : partyDetailQuery.error ? (
        <ErrorState
          error={partyDetailQuery.error}
          onRetry={() => void partyDetailQuery.refetch()}
        />
      ) : partyDetailQuery.data ? (
        <div className="space-y-5">
          <div className="grid grid-cols-2 gap-3 rounded-xl border border-slate-200 bg-slate-50 p-4 text-sm dark:border-slate-800 dark:bg-slate-900">
            <div>
              <span className="text-xs text-slate-500">Type</span>
              <div className="mt-1">
                <StatusBadge
                  status={partyDetailQuery.data.partyType.toUpperCase()}
                  label={PARTY_TYPE_BADGE[partyDetailQuery.data.partyType]?.label}
                  tone={PARTY_TYPE_BADGE[partyDetailQuery.data.partyType]?.tone}
                />
              </div>
            </div>
            <div>
              <span className="text-xs text-slate-500">Tax ID</span>
              <p className="mt-1 font-mono text-xs font-medium text-slate-800 dark:text-slate-200">
                {partyDetailQuery.data.taxId || 'Not registered'}
              </p>
            </div>
            <div>
              <span className="text-xs text-slate-500">Visibility</span>
              <p className="mt-1 text-xs font-medium">
                {partyDetailQuery.data.isShared ? 'Shared across orgs' : 'Organization local'}
              </p>
            </div>
            <div>
              <span className="text-xs text-slate-500">Row Version</span>
              <p className="mt-1 font-mono text-xs">v{partyDetailQuery.data.rowVersion}</p>
            </div>
          </div>

          <div>
            <h3 className="mb-2 flex items-center gap-1.5 text-xs font-semibold uppercase tracking-wider text-slate-500">
              <MapPin className="h-3.5 w-3.5" /> Registered Addresses
            </h3>
            {partyDetailQuery.data.addresses.length === 0 ? (
              <p className="rounded-lg border border-dashed border-slate-200 p-4 text-xs text-slate-500 dark:border-slate-800">
                No addresses recorded for this business partner.
              </p>
            ) : (
              <div className="space-y-2">
                {partyDetailQuery.data.addresses.map((addr) => (
                  <div
                    key={addr.id}
                    className="rounded-lg border border-slate-200 bg-white p-3 text-xs dark:border-slate-800 dark:bg-slate-900"
                  >
                    <div className="mb-1 flex items-center justify-between">
                      <span className="font-semibold uppercase text-brand-700 dark:text-brand-300">
                        {addr.addressType}
                      </span>
                      {addr.isPrimary ? (
                        <StatusBadge status="ACTIVE" label="Primary" tone="success" />
                      ) : null}
                    </div>
                    <p className="text-slate-800 dark:text-slate-200">{addr.line1}</p>
                    {addr.line2 ? (
                      <p className="text-slate-600 dark:text-slate-400">{addr.line2}</p>
                    ) : null}
                    <p className="text-slate-500">
                      {[addr.city, addr.stateProvince, addr.postalCode, addr.countryCode]
                        .filter(Boolean)
                        .join(', ')}
                    </p>
                  </div>
                ))}
              </div>
            )}
          </div>
        </div>
      ) : null}
    </SideDrawer>
  );
}

export interface ItemDetailDrawerProps {
  selectedItemId: string | null;
  activeOrgId: string;
  locale: 'id' | 'en';
  canWrite: boolean;
  onClose: () => void;
  onEdit: (item: ItemRecord) => void;
  onDelete: (item: ItemRecord) => void;
}

export function ItemDetailDrawer({
  selectedItemId,
  activeOrgId,
  locale,
  canWrite,
  onClose,
  onEdit,
  onDelete,
}: ItemDetailDrawerProps) {
  const itemDetailQuery = useQuery({
    queryKey: ['inventory-items', 'detail', activeOrgId, selectedItemId],
    queryFn: () => getItem(selectedItemId as string),
    enabled: Boolean(selectedItemId),
  });

  return (
    <SideDrawer
      open={Boolean(selectedItemId)}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title={
        itemDetailQuery.data
          ? `${itemDetailQuery.data.code} — ${itemDetailQuery.data.name}`
          : 'Item Details'
      }
      description="Item attributes and unit-of-measure conversions."
      footer={
        itemDetailQuery.data && canWrite ? (
          <>
            <Button
              variant="danger"
              size="sm"
              leftIcon={<Trash2 className="h-3.5 w-3.5" />}
              onClick={() => onDelete(itemDetailQuery.data)}
            >
              Delete
            </Button>
            <Button
              variant="primary"
              size="sm"
              leftIcon={<Edit3 className="h-3.5 w-3.5" />}
              onClick={() => onEdit(itemDetailQuery.data)}
            >
              Edit Item
            </Button>
          </>
        ) : undefined
      }
    >
      {itemDetailQuery.isLoading ? (
        <p className="text-sm text-slate-500">Loading item details...</p>
      ) : itemDetailQuery.error ? (
        <ErrorState error={itemDetailQuery.error} onRetry={() => void itemDetailQuery.refetch()} />
      ) : itemDetailQuery.data ? (
        <div className="space-y-5">
          <div className="grid grid-cols-2 gap-3 rounded-xl border border-slate-200 bg-slate-50 p-4 text-sm dark:border-slate-800 dark:bg-slate-900">
            <div>
              <span className="text-xs text-slate-500">Item Type</span>
              <div className="mt-1">
                <StatusBadge
                  status={itemDetailQuery.data.itemType.toUpperCase()}
                  label={ITEM_TYPE_BADGE[itemDetailQuery.data.itemType]?.label}
                  tone={ITEM_TYPE_BADGE[itemDetailQuery.data.itemType]?.tone}
                />
              </div>
            </div>
            <div>
              <span className="text-xs text-slate-500">Base UOM</span>
              <p className="mt-1 font-mono text-sm font-semibold">{itemDetailQuery.data.baseUom}</p>
            </div>
            <div>
              <span className="text-xs text-slate-500">Concurrency Version</span>
              <p className="mt-1 font-mono text-xs">v{itemDetailQuery.data.rowVersion}</p>
            </div>
          </div>

          <div>
            <h3 className="mb-2 text-xs font-semibold uppercase tracking-wider text-slate-500">
              UOM Conversions
            </h3>
            {itemDetailQuery.data.uoms.length === 0 ? (
              <p className="rounded-lg border border-dashed border-slate-200 p-4 text-xs text-slate-500 dark:border-slate-800">
                Uses base unit ({itemDetailQuery.data.baseUom}) only.
              </p>
            ) : (
              <div className="divide-y divide-slate-200 rounded-lg border border-slate-200 dark:divide-slate-800 dark:border-slate-800">
                {itemDetailQuery.data.uoms.map((uom) => (
                  <div
                    key={uom.id}
                    className="flex items-center justify-between px-3 py-2 text-xs"
                  >
                    <div className="flex items-center gap-2">
                      <span className="font-mono font-semibold">{uom.uomCode}</span>
                      {uom.isBase ? (
                        <StatusBadge status="ACTIVE" label="Base" tone="brand" />
                      ) : null}
                    </div>
                    <span className="font-money text-slate-600 dark:text-slate-300">
                      1 {uom.uomCode} = {formatNumber(uom.conversionToBase, 4, locale)}{' '}
                      {itemDetailQuery.data.baseUom}
                    </span>
                  </div>
                ))}
              </div>
            )}
          </div>
        </div>
      ) : null}
    </SideDrawer>
  );
}
