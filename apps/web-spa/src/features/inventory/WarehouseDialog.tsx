import { useEffect } from 'react';
import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation } from '@tanstack/react-query';
import { useForm } from 'react-hook-form';
import { toast } from 'sonner';
import { AppDialog } from '@/components/ui/AppDialog';
import { Button } from '@/components/ui/Button';
import { FormField } from '@/components/ui/FormField';
import { Input } from '@/components/ui/Input';
import { applyApiErrorsToForm } from '@/lib/api';
import { showApiError } from '@/lib/feature-utils';
import { createWarehouse } from './api';
import { warehouseFormSchema, type WarehouseFormValues } from './schemas';

export interface CreateWarehouseDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  organizationRefId?: string;
  onCreated: () => void;
}

export function CreateWarehouseDialog({
  open,
  onOpenChange,
  organizationRefId,
  onCreated,
}: CreateWarehouseDialogProps) {
  const warehouseForm = useForm<WarehouseFormValues>({
    resolver: zodResolver(warehouseFormSchema),
    defaultValues: { code: '', name: '' },
  });

  useEffect(() => {
    if (!open) return;
    warehouseForm.reset({ code: '', name: '' });
  }, [open, warehouseForm]);

  const createWarehouseMutation = useMutation({
    mutationFn: (vals: WarehouseFormValues) =>
      createWarehouse({
        code: vals.code,
        name: vals.name,
        organizationRefId,
      }),
    onSuccess: (created) => {
      toast.success(`Warehouse ${created.code} created`);
      warehouseForm.reset();
      onCreated();
    },
    onError: (err) => {
      if (applyApiErrorsToForm(err, warehouseForm.setError) === 0) {
        showApiError(err, 'Failed to create warehouse');
      }
    },
  });

  return (
    <AppDialog
      open={open}
      onOpenChange={onOpenChange}
      title="New Warehouse"
      description="Register a storage location in Inventory Service."
      size="sm"
      footer={
        <>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            Cancel
          </Button>
          <Button
            variant="primary"
            isLoading={createWarehouseMutation.isPending}
            onClick={warehouseForm.handleSubmit((vals) => createWarehouseMutation.mutate(vals))}
          >
            Create Warehouse
          </Button>
        </>
      }
    >
      <form
        className="space-y-4"
        onSubmit={warehouseForm.handleSubmit((vals) => createWarehouseMutation.mutate(vals))}
      >
        <FormField
          label="Warehouse Code"
          htmlFor="wh-code"
          required
          error={warehouseForm.formState.errors.code?.message}
        >
          <Input
            id="wh-code"
            placeholder="e.g. WH-JKT-01"
            error={Boolean(warehouseForm.formState.errors.code)}
            {...warehouseForm.register('code')}
          />
        </FormField>
        <FormField
          label="Warehouse Name"
          htmlFor="wh-name"
          required
          error={warehouseForm.formState.errors.name?.message}
        >
          <Input
            id="wh-name"
            placeholder="e.g. Jakarta Main Distribution Center"
            error={Boolean(warehouseForm.formState.errors.name)}
            {...warehouseForm.register('name')}
          />
        </FormField>
      </form>
    </AppDialog>
  );
}
