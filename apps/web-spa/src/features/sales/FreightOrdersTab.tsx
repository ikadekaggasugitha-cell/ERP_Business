import { useMemo, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { CheckCircle2, Navigation, Plus, Send, Truck } from 'lucide-react';
import { toast } from 'sonner';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { AppDialog } from '../../components/ui/AppDialog';
import { Button } from '../../components/ui/Button';
import { FormField } from '../../components/ui/FormField';
import { Input } from '../../components/ui/Input';
import { Select } from '../../components/ui/Select';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { formatCurrency } from '@/lib/decimal';
import {
  createFreightOrder,
  listFreightOrders,
  transitionFreightOrder,
  type FreightOrderRecord,
} from './api';
import type { DeliveryRecord } from './types';

export interface FreightOrdersTabProps {
  activeOrgId: string;
  isActive: boolean;
  canWrite: boolean;
  locale: 'id' | 'en';
  defaultCurrency: string;
  defaultWarehouseId: string;
  deliveries: DeliveryRecord[];
  warehouseOptions: Array<{ value: string; label: string }>;
  onMutated: () => void;
}

function freightTone(status: string): 'success' | 'warning' | 'info' | 'danger' | 'neutral' {
  if (status === 'Delivered') return 'success';
  if (status === 'InTransit') return 'info';
  if (status === 'Dispatched') return 'warning';
  if (status === 'Cancelled') return 'danger';
  return 'neutral';
}

export function FreightOrdersTab({
  activeOrgId,
  isActive,
  canWrite,
  locale,
  defaultCurrency,
  defaultWarehouseId,
  deliveries,
  warehouseOptions,
  onMutated,
}: FreightOrdersTabProps) {
  const qc = useQueryClient();
  const isId = locale === 'id';
  const [statusFilter, setStatusFilter] = useState('ALL');
  const [createOpen, setCreateOpen] = useState(false);

  const [freightNo, setFreightNo] = useState('');
  const [carrierName, setCarrierName] = useState('');
  const [vehicleNo, setVehicleNo] = useState('');
  const [driverName, setDriverName] = useState('');
  const [originWhId, setOriginWhId] = useState(defaultWarehouseId);
  const [destinationAddress, setDestinationAddress] = useState('');
  const [freightCost, setFreightCost] = useState('0');
  const [selectedDeliveryId, setSelectedDeliveryId] = useState('');

  const query = useQuery({
    queryKey: ['freight-orders', activeOrgId, statusFilter],
    queryFn: () => listFreightOrders(1, 50, statusFilter),
    enabled: Boolean(activeOrgId) && isActive,
    retry: false,
  });

  const rows = useMemo(() => query.data?.items ?? [], [query.data?.items]);

  const createMutation = useMutation({
    mutationFn: createFreightOrder,
    onSuccess: () => {
      toast.success(isId ? 'Freight Order dibuat' : 'Freight Order created');
      setCreateOpen(false);
      setFreightNo('');
      setCarrierName('');
      setDestinationAddress('');
      void qc.invalidateQueries({ queryKey: ['freight-orders'] });
      onMutated();
    },
    onError: (err) => toast.error(err instanceof Error ? err.message : 'Failed'),
  });

  const transitionMutation = useMutation({
    mutationFn: ({ id, action }: { id: string; action: 'dispatch' | 'in-transit' | 'deliver' }) =>
      transitionFreightOrder(id, action),
    onSuccess: () => {
      toast.success(isId ? 'Status Freight Order diperbarui' : 'Freight status updated');
      void qc.invalidateQueries({ queryKey: ['freight-orders'] });
      onMutated();
    },
    onError: (err) => toast.error(err instanceof Error ? err.message : 'Transition failed'),
  });

  const columns: ColumnDef<FreightOrderRecord>[] = [
    {
      header: isId ? 'No. Freight' : 'Freight No',
      accessorKey: 'freightNo',
      width: '15%',
      cell: (r) => <span className="font-mono font-semibold text-brand-700 dark:text-brand-400">{r.freightNo}</span>,
    },
    {
      header: isId ? 'Ekspedisi & Armada' : 'Carrier / Vehicle',
      accessorKey: 'carrierName',
      width: '22%',
      cell: (r) => (
        <div className="text-xs">
          <div className="font-semibold text-ink-primary">{r.carrierName}</div>
          <div className="text-ink-muted font-mono">{r.vehicleNo || '—'} {r.driverName ? `· ${r.driverName}` : ''}</div>
        </div>
      ),
    },
    {
      header: isId ? 'Tujuan' : 'Destination',
      accessorKey: 'destinationAddress',
      width: '23%',
      cell: (r) => <span className="text-xs text-ink-secondary line-clamp-2">{r.destinationAddress}</span>,
    },
    {
      header: isId ? 'Biaya Kirim' : 'Freight Cost',
      accessorKey: 'freightCost',
      width: '14%',
      align: 'right',
      cell: (r) => (
        <span className="font-mono font-medium tabular-nums">
          {formatCurrency(r.freightCost, r.currencyCode || defaultCurrency, locale)}
        </span>
      ),
    },
    {
      header: 'Status',
      accessorKey: 'status',
      width: '12%',
      cell: (r) => <StatusBadge status={r.status} tone={freightTone(r.status)} />,
    },
    {
      header: isId ? 'Aksi' : 'Action',
      accessorKey: 'id',
      width: '14%',
      align: 'right',
      cell: (r) => {
        if (!canWrite) return <span className="text-xs text-ink-muted">—</span>;
        if (r.status === 'Planned') {
          return (
            <Button
              variant="outline"
              size="sm"
              leftIcon={<Send className="h-3.5 w-3.5" />}
              isLoading={transitionMutation.isPending}
              onClick={() => transitionMutation.mutate({ id: r.id, action: 'dispatch' })}
            >
              Dispatch
            </Button>
          );
        }
        if (r.status === 'Dispatched') {
          return (
            <Button
              variant="outline"
              size="sm"
              leftIcon={<Navigation className="h-3.5 w-3.5" />}
              isLoading={transitionMutation.isPending}
              onClick={() => transitionMutation.mutate({ id: r.id, action: 'in-transit' })}
            >
              In Transit
            </Button>
          );
        }
        if (r.status === 'InTransit') {
          return (
            <Button
              variant="primary"
              size="sm"
              leftIcon={<CheckCircle2 className="h-3.5 w-3.5" />}
              isLoading={transitionMutation.isPending}
              onClick={() => transitionMutation.mutate({ id: r.id, action: 'deliver' })}
            >
              Deliver
            </Button>
          );
        }
        return <span className="text-xs text-ink-muted">{r.actualArrivalDate || 'Done'}</span>;
      },
    },
  ];

  return (
    <div className="space-y-4 pt-2">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex items-center gap-2 text-sm font-semibold text-ink-primary">
          <Truck className="h-4 w-4 text-brand-600" />
          <span>{isId ? 'Manajemen Transportasi & Surat Jalan (TM)' : 'Transportation Management (TM)'}</span>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <div className="w-44">
            <Select
              id="tmStatusFilter"
              value={statusFilter}
              onValueChange={setStatusFilter}
              options={[
                { value: 'ALL', label: isId ? 'Semua Status' : 'All Statuses' },
                { value: 'Planned', label: 'Planned' },
                { value: 'Dispatched', label: 'Dispatched' },
                { value: 'InTransit', label: 'InTransit' },
                { value: 'Delivered', label: 'Delivered' },
              ]}
            />
          </div>
          {canWrite ? (
            <Button
              variant="primary"
              size="sm"
              leftIcon={<Plus className="h-4 w-4" />}
              onClick={() => {
                setOriginWhId(defaultWarehouseId);
                setCreateOpen(true);
              }}
            >
              {isId ? 'Buat Freight Order' : 'New Freight Order'}
            </Button>
          ) : null}
        </div>
      </div>

      <VirtualizedTable
        data={rows}
        columns={columns}
        getRowId={(r) => r.id}
        isLoading={query.isLoading}
        error={query.error}
        onRetry={() => void query.refetch()}
        emptyTitle={isId ? 'Belum Ada Freight Order' : 'No Freight Orders'}
        emptyDescription={isId ? 'Jadwalkan pengiriman armada, kurir, dan manifest DO outbound.' : 'Schedule carrier dispatch, vehicle manifest, and freight charges.'}
      />

      <AppDialog
        open={createOpen}
        onOpenChange={setCreateOpen}
        title={isId ? 'Buat Freight Order (TM)' : 'Create Freight Order'}
        size="md"
      >
        <form
          onSubmit={(e) => {
            e.preventDefault();
            createMutation.mutate({
              freightNo: freightNo.trim(),
              carrierName: carrierName.trim(),
              vehicleNo: vehicleNo.trim() || undefined,
              driverName: driverName.trim() || undefined,
              originWarehouseId: originWhId || undefined,
              destinationAddress: destinationAddress.trim(),
              freightCost,
              currencyCode: defaultCurrency,
              deliveries: selectedDeliveryId ? [{ deliveryId: selectedDeliveryId, packageCount: 1 }] : undefined,
            });
          }}
          className="space-y-4"
        >
          <div className="grid grid-cols-2 gap-3">
            <FormField label={isId ? 'No. Freight' : 'Freight No'} htmlFor="tmNo" required>
              <Input id="tmNo" value={freightNo} onChange={(e) => setFreightNo(e.target.value)} placeholder="FO-2612-01" required />
            </FormField>
            <FormField label={isId ? 'Nama Ekspedisi / Kurir' : 'Carrier Name'} htmlFor="tmCarrier" required>
              <Input id="tmCarrier" value={carrierName} onChange={(e) => setCarrierName(e.target.value)} placeholder="JNE Cargo / Armada Sendiri" required />
            </FormField>
          </div>
          <div className="grid grid-cols-2 gap-3">
            <FormField label={isId ? 'No. Polisi / Kendaraan' : 'Vehicle No'} htmlFor="tmVehicle">
              <Input id="tmVehicle" value={vehicleNo} onChange={(e) => setVehicleNo(e.target.value)} placeholder="B 9123 TXZ" />
            </FormField>
            <FormField label={isId ? 'Nama Supir' : 'Driver Name'} htmlFor="tmDriver">
              <Input id="tmDriver" value={driverName} onChange={(e) => setDriverName(e.target.value)} placeholder="Budi Santoso" />
            </FormField>
          </div>
          <FormField label={isId ? 'Alamat Tujuan' : 'Destination Address'} htmlFor="tmDest" required>
            <Input id="tmDest" value={destinationAddress} onChange={(e) => setDestinationAddress(e.target.value)} placeholder="Kawasan Industri Jababeka Blok C-12" required />
          </FormField>
          <div className="grid grid-cols-2 gap-3">
            <FormField label={isId ? 'Gudang Asal' : 'Origin Warehouse'} htmlFor="tmWh">
              <Select id="tmWh" value={originWhId} onValueChange={setOriginWhId} options={[{ value: '', label: '—' }, ...warehouseOptions]} />
            </FormField>
            <FormField label={isId ? 'Biaya Kirim' : 'Freight Cost'} htmlFor="tmCost" required>
              <Input id="tmCost" type="number" step="0.01" value={freightCost} onChange={(e) => setFreightCost(e.target.value)} required />
            </FormField>
          </div>
          {deliveries.length > 0 ? (
            <FormField label={isId ? 'Tautkan Outbound Delivery' : 'Attach Delivery'} htmlFor="tmDelivery">
              <Select
                id="tmDelivery"
                value={selectedDeliveryId}
                onValueChange={setSelectedDeliveryId}
                options={[{ value: '', label: '—' }, ...deliveries.map((d) => ({ value: d.id, label: d.deliveryNo }))]}
              />
            </FormField>
          ) : null}
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" onClick={() => setCreateOpen(false)}>Cancel</Button>
            <Button type="submit" variant="primary" isLoading={createMutation.isPending}>Save</Button>
          </div>
        </form>
      </AppDialog>
    </div>
  );
}
