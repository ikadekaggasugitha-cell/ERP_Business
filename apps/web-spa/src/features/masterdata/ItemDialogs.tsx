import { useEffect } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Controller, useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { toast } from 'sonner';
import { AppDialog } from '@/components/ui/AppDialog';
import { Button } from '@/components/ui/Button';
import { FormField } from '@/components/ui/FormField';
import { Input } from '@/components/ui/Input';
import { Select } from '@/components/ui/Select';
import { applyApiErrorsToForm } from '@/lib/api';
import { showApiError } from '@/lib/feature-utils';
import { createItem, deleteItem, updateItem } from './api';
import { itemFormSchema, type ItemFormValues } from './schemas';
import type { ItemRecord } from './types';

export interface ItemFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  editingItem: ItemRecord | null;
  onSaved: () => void;
}

export function ItemFormDialog({
  open,
  onOpenChange,
  editingItem,
  onSaved,
}: ItemFormDialogProps) {
  const queryClient = useQueryClient();

  const itemForm = useForm<ItemFormValues>({
    resolver: zodResolver(itemFormSchema),
    defaultValues: {
      code: '',
      name: '',
      itemType: 'stock',
      baseUom: 'PCS',
    },
  });

  useEffect(() => {
    if (!open) return;
    if (editingItem) {
      itemForm.reset({
        code: editingItem.code,
        name: editingItem.name,
        itemType: editingItem.itemType,
        baseUom: editingItem.baseUom,
      });
    } else {
      itemForm.reset({
        code: '',
        name: '',
        itemType: 'stock',
        baseUom: 'PCS',
      });
    }
  }, [open, editingItem, itemForm]);

  const saveItemMutation = useMutation({
    mutationFn: async (values: ItemFormValues) => {
      if (editingItem) {
        return updateItem(editingItem.id, editingItem.rowVersion, {
          code: values.code,
          name: values.name,
          itemType: values.itemType,
          baseUom: values.baseUom,
        });
      }
      return createItem({
        code: values.code,
        name: values.name,
        itemType: values.itemType,
        baseUom: values.baseUom,
      });
    },
    onSuccess: (saved) => {
      toast.success(editingItem ? `Item ${saved.code} updated` : `Item ${saved.code} created`);
      onSaved();
      void queryClient.invalidateQueries({ queryKey: ['inventory-items'] });
    },
    onError: (err) => {
      const mapped = applyApiErrorsToForm(err, itemForm.setError);
      if (mapped === 0) {
        showApiError(err, 'Failed to save item');
      }
    },
  });

  return (
    <AppDialog
      open={open}
      onOpenChange={onOpenChange}
      title={editingItem ? `Edit Item: ${editingItem.code}` : 'New Item / Material'}
      description="Register a stock SKU, service, or asset with its base unit of measure."
      size="md"
      footer={
        <>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            Cancel
          </Button>
          <Button
            variant="primary"
            isLoading={saveItemMutation.isPending}
            onClick={itemForm.handleSubmit((vals) => saveItemMutation.mutate(vals))}
          >
            {editingItem ? 'Save Changes' : 'Create Item'}
          </Button>
        </>
      }
    >
      <form
        className="space-y-4"
        onSubmit={itemForm.handleSubmit((vals) => saveItemMutation.mutate(vals))}
      >
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <FormField
            label="SKU Code"
            htmlFor="item-code"
            required
            error={itemForm.formState.errors.code?.message}
          >
            <Input
              id="item-code"
              placeholder="e.g. RM-STL-01"
              disabled={Boolean(editingItem)}
              error={Boolean(itemForm.formState.errors.code)}
              {...itemForm.register('code')}
            />
          </FormField>

          <FormField
            label="Item Type"
            htmlFor="item-type"
            required
            error={itemForm.formState.errors.itemType?.message}
          >
            <Controller
              control={itemForm.control}
              name="itemType"
              render={({ field }) => (
                <Select
                  id="item-type"
                  value={field.value}
                  onValueChange={field.onChange}
                  options={[
                    { value: 'stock', label: 'Stock (Physical Inventory)' },
                    { value: 'service', label: 'Service (Non-stock)' },
                    { value: 'asset', label: 'Asset (Capital Item)' },
                  ]}
                />
              )}
            />
          </FormField>
        </div>

        <FormField
          label="Item Name"
          htmlFor="item-name"
          required
          error={itemForm.formState.errors.name?.message}
        >
          <Input
            id="item-name"
            placeholder="e.g. Steel Coil 2mm Grade A"
            error={Boolean(itemForm.formState.errors.name)}
            {...itemForm.register('name')}
          />
        </FormField>

        <FormField
          label="Base UOM"
          htmlFor="item-uom"
          required
          hint="Unit code is normalized uppercase (e.g. PCS, KG, BOX, LTR)."
          error={itemForm.formState.errors.baseUom?.message}
        >
          <Input
            id="item-uom"
            placeholder="PCS"
            error={Boolean(itemForm.formState.errors.baseUom)}
            {...itemForm.register('baseUom')}
          />
        </FormField>
      </form>
    </AppDialog>
  );
}

export interface DeleteItemDialogProps {
  item: ItemRecord | null;
  onClose: () => void;
  onDeleted: () => void;
}

export function DeleteItemDialog({ item, onClose, onDeleted }: DeleteItemDialogProps) {
  const queryClient = useQueryClient();

  const deleteItemMutation = useMutation({
    mutationFn: (target: ItemRecord) => deleteItem(target.id, target.rowVersion),
    onSuccess: () => {
      toast.success('Item deleted');
      onDeleted();
      void queryClient.invalidateQueries({ queryKey: ['inventory-items'] });
    },
    onError: (err) => showApiError(err, 'Failed to delete item'),
  });

  return (
    <AppDialog
      open={Boolean(item)}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
      title="Delete Catalog Item"
      description={
        item ? `Permanently delete ${item.code} (${item.name})?` : undefined
      }
      size="sm"
      footer={
        <>
          <Button variant="outline" onClick={onClose}>
            Cancel
          </Button>
          <Button
            variant="danger"
            isLoading={deleteItemMutation.isPending}
            onClick={() => item && deleteItemMutation.mutate(item)}
          >
            Delete Item
          </Button>
        </>
      }
    >
      <p className="text-sm text-slate-600 dark:text-slate-300">
        Concurrency check: <code className="font-mono text-xs">v{item?.rowVersion}</code>.
      </p>
    </AppDialog>
  );
}
