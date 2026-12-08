import * as React from 'react';
import { MapPin, Plus } from 'lucide-react';
import { toast } from 'sonner';
import { VirtualizedTable, type ColumnDef } from '@/components/data-table/VirtualizedTable';
import { AppDialog } from '@/components/ui/AppDialog';
import { Button } from '@/components/ui/Button';
import { FormField } from '@/components/ui/FormField';
import { Input } from '@/components/ui/Input';
import { Select } from '@/components/ui/Select';
import { StatusBadge } from '@/components/ui/StatusBadge';
import { cleanOptional, indexById, showApiError } from '@/lib/feature-utils';
import {
  useCreateFunctionalLocationMutation,
  useFunctionalLocationsQuery,
  type FunctionalLocationDto,
} from './asset-api';

interface FunctionalLocationsTabProps {
  orgId?: string;
  canWrite: boolean;
}

export function FunctionalLocationsTab({ orgId, canWrite }: FunctionalLocationsTabProps) {
  const [open, setOpen] = React.useState(false);
  const [code, setCode] = React.useState('');
  const [name, setName] = React.useState('');
  const [parentLocationId, setParentLocationId] = React.useState('');

  const locsQ = useFunctionalLocationsQuery(orgId, true);
  const createLoc = useCreateFunctionalLocationMutation();
  const locs = React.useMemo(() => locsQ.data?.items ?? [], [locsQ.data?.items]);
  const locMap = React.useMemo(() => indexById(locs), [locs]);

  const cols: ColumnDef<FunctionalLocationDto>[] = [
    {
      header: 'Code',
      accessorKey: 'code',
      width: '22%',
      cell: (r) => <span className="font-mono font-semibold text-brand-700 dark:text-brand-400">{r.code}</span>,
    },
    { header: 'Location Name', accessorKey: 'name', width: '36%' },
    {
      header: 'Parent Location',
      width: '26%',
      cell: (r) => {
        if (!r.parentLocationId) return <span className="text-ink-muted">—</span>;
        const p = locMap.get(r.parentLocationId);
        return <span className="font-mono text-xs">{p ? `${p.code} — ${p.name}` : r.parentLocationId}</span>;
      },
    },
    {
      header: 'Status',
      width: '16%',
      cell: (r) => <StatusBadge status={r.status.toUpperCase()} label={r.status} />,
    },
  ];

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      await createLoc.mutateAsync({
        code: code.trim(),
        name: name.trim(),
        parentLocationId: cleanOptional(parentLocationId),
      });
      toast.success(`Functional location ${code} created`);
      setOpen(false);
      setCode('');
      setName('');
      setParentLocationId('');
    } catch (err) {
      showApiError(err, 'Failed to create functional location');
    }
  };

  return (
    <div className="space-y-4">
      <div className="flex items-center gap-2">
        <MapPin className="h-4 w-4 text-brand-600" />
        <h3 className="text-sm font-semibold text-ink-1">Plant Functional Locations (FLOC Hierarchy)</h3>
      </div>
      <VirtualizedTable
        data={locs}
        columns={cols}
        getRowId={(r) => r.id}
        isLoading={locsQ.isLoading}
        error={locsQ.error}
        onRetry={() => void locsQ.refetch()}
        emptyTitle="No Functional Locations"
        emptyDescription="Define hierarchical facility/plant locations (SAP FLOC) and assign operational assets."
        toolbar={{
          actions: canWrite ? (
            <Button size="sm" variant="primary" leftIcon={<Plus className="h-3.5 w-3.5" />} onClick={() => setOpen(true)}>
              New Location
            </Button>
          ) : undefined,
        }}
      />

      <AppDialog open={open} onOpenChange={setOpen} title="New Functional Location" size="md">
        <form onSubmit={handleCreate} className="space-y-4">
          <div className="grid grid-cols-2 gap-3">
            <FormField label="Location Code" htmlFor="flCode" required>
              <Input id="flCode" value={code} onChange={(e) => setCode(e.target.value)} placeholder="FL-PLT1-HVAC" required />
            </FormField>
            <FormField label="Parent Location" htmlFor="flParent">
              <Select
                id="flParent"
                value={parentLocationId}
                onValueChange={setParentLocationId}
                options={[{ value: '', label: 'Top-Level' }, ...locs.map((l) => ({ value: l.id, label: `${l.code} — ${l.name}` }))]}
              />
            </FormField>
          </div>
          <FormField label="Location Name" htmlFor="flName" required>
            <Input id="flName" value={name} onChange={(e) => setName(e.target.value)} placeholder="Plant 1 Chiller Utility Room" required />
          </FormField>
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" onClick={() => setOpen(false)}>Cancel</Button>
            <Button type="submit" variant="primary" isLoading={createLoc.isPending}>Save Location</Button>
          </div>
        </form>
      </AppDialog>
    </div>
  );
}
