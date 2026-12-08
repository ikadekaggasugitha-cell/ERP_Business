import * as React from 'react';
import { ArrowRightCircle, BellRing, Plus } from 'lucide-react';
import { toast } from 'sonner';
import { VirtualizedTable, type ColumnDef } from '@/components/data-table/VirtualizedTable';
import { AppDialog } from '@/components/ui/AppDialog';
import { Button } from '@/components/ui/Button';
import { FormField } from '@/components/ui/FormField';
import { Input } from '@/components/ui/Input';
import { Select } from '@/components/ui/Select';
import { StatusBadge } from '@/components/ui/StatusBadge';
import { showApiError } from '@/lib/feature-utils';
import {
  useConvertNotificationMutation,
  useCreateNotificationMutation,
  useMaintenanceNotificationsQuery,
  type MaintenanceNotificationDto,
} from './maintenance-api';

const ZERO_UUID = '00000000-0000-0000-0000-000000000001';

interface MaintenanceNotificationsTabProps {
  orgId?: string;
  canWrite: boolean;
}

export function MaintenanceNotificationsTab({ orgId, canWrite }: MaintenanceNotificationsTabProps) {
  const [open, setOpen] = React.useState(false);
  const [notifNo, setNotifNo] = React.useState('');
  const [assetRef, setAssetRef] = React.useState(ZERO_UUID);
  const [priority, setPriority] = React.useState('Medium');
  const [symptom, setSymptom] = React.useState('');

  const listQ = useMaintenanceNotificationsQuery(orgId);
  const createNotif = useCreateNotificationMutation();
  const convertWo = useConvertNotificationMutation();

  const items = listQ.data?.items ?? [];

  const cols: ColumnDef<MaintenanceNotificationDto>[] = [
    {
      header: 'Notif No',
      accessorKey: 'notifNo',
      width: '16%',
      cell: (r) => <span className="font-mono font-semibold text-brand-700 dark:text-brand-400">{r.notifNo}</span>,
    },
    {
      header: 'Priority',
      width: '12%',
      cell: (r) => (
        <StatusBadge
          status={r.priority.toUpperCase()}
          label={r.priority}
          tone={r.priority === 'Critical' || r.priority === 'High' ? 'danger' : r.priority === 'Medium' ? 'warning' : 'neutral'}
        />
      ),
    },
    { header: 'Symptom / Fault Report', accessorKey: 'symptom', width: '36%' },
    {
      header: 'Status',
      width: '14%',
      cell: (r) => <StatusBadge status={r.status.toUpperCase()} label={r.status} />,
    },
    {
      header: 'Action',
      width: '22%',
      align: 'right',
      cell: (r) =>
        canWrite && r.status === 'Reported' ? (
          <Button
            size="sm"
            variant="primary"
            leftIcon={<ArrowRightCircle className="h-3.5 w-3.5" />}
            isLoading={convertWo.isPending}
            onClick={() =>
              void convertWo.mutateAsync({ id: r.id }).then(
                (res) => toast.success(`Converted to Corrective WO ${res.woNo}`),
                (err) => showApiError(err, 'Conversion failed')
              )
            }
          >
            Convert to WO
          </Button>
        ) : r.workOrderId ? (
          <span className="font-mono text-xs text-ink-muted">WO Linked</span>
        ) : null,
    },
  ];

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      await createNotif.mutateAsync({
        notifNo: notifNo.trim(),
        assetRef: assetRef.trim(),
        priority,
        symptom: symptom.trim(),
      });
      toast.success(`Notification ${notifNo} reported`);
      setOpen(false);
      setNotifNo('');
      setSymptom('');
    } catch (err) {
      showApiError(err, 'Failed to report notification');
    }
  };

  return (
    <div className="space-y-4">
      <div className="flex items-center gap-2">
        <BellRing className="h-4 w-4 text-brand-600" />
        <h3 className="text-sm font-semibold text-ink-1">Equipment Fault Notifications (SAP IW21)</h3>
      </div>
      <VirtualizedTable
        data={items}
        columns={cols}
        getRowId={(r) => r.id}
        isLoading={listQ.isLoading}
        error={listQ.error}
        onRetry={() => void listQ.refetch()}
        emptyTitle="No Maintenance Notifications"
        emptyDescription="Report equipment faults or breakdowns and convert them into Corrective Work Orders."
        toolbar={{
          actions: canWrite ? (
            <Button size="sm" variant="primary" leftIcon={<Plus className="h-3.5 w-3.5" />} onClick={() => setOpen(true)}>
              Report Fault
            </Button>
          ) : undefined,
        }}
      />

      <AppDialog open={open} onOpenChange={setOpen} title="Report Maintenance Notification" size="md">
        <form onSubmit={handleCreate} className="space-y-4">
          <div className="grid grid-cols-2 gap-3">
            <FormField label="Notification No" htmlFor="ntfNo" required>
              <Input id="ntfNo" value={notifNo} onChange={(e) => setNotifNo(e.target.value)} placeholder="NTF-2026-001" required />
            </FormField>
            <FormField label="Priority" htmlFor="ntfPrio" required>
              <Select
                id="ntfPrio"
                value={priority}
                onValueChange={setPriority}
                options={[
                  { value: 'Low', label: 'Low' },
                  { value: 'Medium', label: 'Medium' },
                  { value: 'High', label: 'High' },
                  { value: 'Critical', label: 'Critical' },
                ]}
              />
            </FormField>
          </div>
          <FormField label="Asset UUID" htmlFor="ntfAsset" required>
            <Input id="ntfAsset" value={assetRef} onChange={(e) => setAssetRef(e.target.value)} required />
          </FormField>
          <FormField label="Symptom / Fault Description" htmlFor="ntfSym" required>
            <Input id="ntfSym" value={symptom} onChange={(e) => setSymptom(e.target.value)} placeholder="Abnormal vibration on Chiller motor" required />
          </FormField>
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" onClick={() => setOpen(false)}>Cancel</Button>
            <Button type="submit" variant="primary" isLoading={createNotif.isPending}>Submit Fault</Button>
          </div>
        </form>
      </AppDialog>
    </div>
  );
}
