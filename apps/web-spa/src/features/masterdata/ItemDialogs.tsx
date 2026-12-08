import { useEffect, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Controller, useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { toast } from 'sonner';
import { AppDialog } from '@/components/ui/AppDialog';
import { Button } from '@/components/ui/Button';
import { FormField } from '@/components/ui/FormField';
import { Input } from '@/components/ui/Input';
import { MoneyInput } from '@/components/ui/MoneyInput';
import { Select } from '@/components/ui/Select';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/Tabs';
import { apiClient, applyApiErrorsToForm, unwrapListResponse } from '@/lib/api';
import { cleanOptional, showApiError } from '@/lib/feature-utils';
import type { ListEnvelope } from '@/types';
import { createItem, deleteItem, listParties, updateItem } from './api';
import { itemFormSchema, type ItemFormValues } from './schemas';
import type { ItemRecord } from './types';

interface AccountLite {
  id: string;
  code: string;
  name: string;
}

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
  const [viewTab, setViewTab] = useState('basic');

  const vendorsQuery = useQuery({
    queryKey: ['business-partners', 'lookup', 'vendors'],
    enabled: open,
    retry: false,
    queryFn: async () => {
      try {
        const res = await listParties({ page: 1, size: 100, partyType: 'vendor' });
        return res.items;
      } catch {
        return [];
      }
    },
  });

  const accountsQuery = useQuery({
    queryKey: ['coa-accounts', 'lookup', 'item-views'],
    enabled: open,
    retry: false,
    queryFn: async () => {
      try {
        const res = await apiClient<ListEnvelope<AccountLite> | AccountLite[]>('/accounts', {
          query: { page: 1, size: 100 },
        });
        return unwrapListResponse(res).items;
      } catch {
        return [];
      }
    },
  });

  const itemForm = useForm<ItemFormValues>({
    resolver: zodResolver(itemFormSchema),
    defaultValues: {
      code: '',
      name: '',
      itemType: 'stock',
      baseUom: 'PCS',
      defaultVendorId: '',
      leadTimeDays: 0,
      reorderPoint: '0',
      safetyStock: '0',
      valuationMethod: 'MOVING_AVG',
      standardCost: '0',
      inventoryAccountId: '',
      cogsAccountId: '',
      defaultSalesPrice: '0',
      salesAccountId: '',
    },
  });

  useEffect(() => {
    if (!open) return;
    setViewTab('basic');
    if (editingItem) {
      itemForm.reset({
        code: editingItem.code,
        name: editingItem.name,
        itemType: editingItem.itemType,
        baseUom: editingItem.baseUom,
        defaultVendorId: editingItem.defaultVendorId ?? '',
        leadTimeDays: editingItem.leadTimeDays ?? 0,
        reorderPoint: editingItem.reorderPoint ?? '0',
        safetyStock: editingItem.safetyStock ?? '0',
        valuationMethod:
          (editingItem.valuationMethod as 'MOVING_AVG' | 'STANDARD' | 'FIFO') || 'MOVING_AVG',
        standardCost: editingItem.standardCost ?? '0',
        inventoryAccountId: editingItem.inventoryAccountId ?? '',
        cogsAccountId: editingItem.cogsAccountId ?? '',
        defaultSalesPrice: editingItem.defaultSalesPrice ?? '0',
        salesAccountId: editingItem.salesAccountId ?? '',
      });
    } else {
      itemForm.reset({
        code: '',
        name: '',
        itemType: 'stock',
        baseUom: 'PCS',
        defaultVendorId: '',
        leadTimeDays: 0,
        reorderPoint: '0',
        safetyStock: '0',
        valuationMethod: 'MOVING_AVG',
        standardCost: '0',
        inventoryAccountId: '',
        cogsAccountId: '',
        defaultSalesPrice: '0',
        salesAccountId: '',
      });
    }
  }, [open, editingItem, itemForm]);

  const saveItemMutation = useMutation({
    mutationFn: async (values: ItemFormValues) => {
      const sharedFields = {
        name: values.name,
        itemType: values.itemType,
        baseUom: values.baseUom,
        defaultVendorId: cleanOptional(values.defaultVendorId),
        leadTimeDays: values.leadTimeDays,
        reorderPoint: values.reorderPoint || '0',
        safetyStock: values.safetyStock || '0',
        valuationMethod: values.valuationMethod,
        standardCost: values.standardCost || '0',
        inventoryAccountId: cleanOptional(values.inventoryAccountId),
        cogsAccountId: cleanOptional(values.cogsAccountId),
        defaultSalesPrice: values.defaultSalesPrice || '0',
        salesAccountId: cleanOptional(values.salesAccountId),
      };
      if (editingItem) {
        return updateItem(editingItem.id, editingItem.rowVersion, {
          code: values.code,
          ...sharedFields,
        });
      }
      return createItem({
        code: values.code,
        ...sharedFields,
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

  const vendorOptions = [
    { value: '', label: '— Optional Default Vendor —' },
    ...(vendorsQuery.data ?? []).map((v) => ({
      value: v.id,
      label: `${v.code} — ${v.name}`,
    })),
  ];

  const accountOptions = [
    { value: '', label: '— Optional GL Account —' },
    ...(accountsQuery.data ?? []).map((a) => ({
      value: a.id,
      label: `${a.code} — ${a.name}`,
    })),
  ];

  return (
    <AppDialog
      open={open}
      onOpenChange={onOpenChange}
      title={editingItem ? `Edit Item: ${editingItem.code}` : 'New Item / Material'}
      description="Register Material Master across Basic, Purchasing & MRP, Accounting, and Sales views."
      size="lg"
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
        <Tabs value={viewTab} onValueChange={setViewTab}>
          <TabsList className="w-full justify-start overflow-x-auto">
            <TabsTrigger value="basic">Basic Data</TabsTrigger>
            <TabsTrigger value="purchasing">Purchasing & MRP</TabsTrigger>
            <TabsTrigger value="accounting">Accounting</TabsTrigger>
            <TabsTrigger value="sales">Sales</TabsTrigger>
          </TabsList>

          <TabsContent value="basic" className="mt-4 space-y-4">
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
          </TabsContent>

          <TabsContent value="purchasing" className="mt-4 space-y-4">
            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
              <FormField label="Default Vendor" htmlFor="item-vendor">
                <Controller
                  control={itemForm.control}
                  name="defaultVendorId"
                  render={({ field }) => (
                    <Select
                      id="item-vendor"
                      value={field.value ?? ''}
                      onValueChange={field.onChange}
                      options={vendorOptions}
                    />
                  )}
                />
              </FormField>

              <FormField label="Lead Time (Days)" htmlFor="item-lead-time">
                <Input
                  id="item-lead-time"
                  type="number"
                  min={0}
                  {...itemForm.register('leadTimeDays')}
                />
              </FormField>

              <FormField label="Reorder Point" htmlFor="item-reorder-point">
                <Input
                  id="item-reorder-point"
                  placeholder="0"
                  {...itemForm.register('reorderPoint')}
                />
              </FormField>

              <FormField label="Safety Stock" htmlFor="item-safety-stock">
                <Input
                  id="item-safety-stock"
                  placeholder="0"
                  {...itemForm.register('safetyStock')}
                />
              </FormField>
            </div>
          </TabsContent>

          <TabsContent value="accounting" className="mt-4 space-y-4">
            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
              <FormField label="Valuation Method" htmlFor="item-valuation">
                <Controller
                  control={itemForm.control}
                  name="valuationMethod"
                  render={({ field }) => (
                    <Select
                      id="item-valuation"
                      value={field.value}
                      onValueChange={field.onChange}
                      options={[
                        { value: 'MOVING_AVG', label: 'Moving Average (V)' },
                        { value: 'STANDARD', label: 'Standard Cost (S)' },
                        { value: 'FIFO', label: 'FIFO Layer' },
                      ]}
                    />
                  )}
                />
              </FormField>

              <FormField label="Standard Cost" htmlFor="item-std-cost">
                <Controller
                  control={itemForm.control}
                  name="standardCost"
                  render={({ field }) => (
                    <MoneyInput
                      id="item-std-cost"
                      currency="IDR"
                      precision={2}
                      value={field.value ?? '0'}
                      onValueChange={field.onChange}
                    />
                  )}
                />
              </FormField>

              <FormField label="Inventory GL Account" htmlFor="item-inv-acc">
                <Controller
                  control={itemForm.control}
                  name="inventoryAccountId"
                  render={({ field }) => (
                    <Select
                      id="item-inv-acc"
                      value={field.value ?? ''}
                      onValueChange={field.onChange}
                      options={accountOptions}
                    />
                  )}
                />
              </FormField>

              <FormField label="COGS GL Account" htmlFor="item-cogs-acc">
                <Controller
                  control={itemForm.control}
                  name="cogsAccountId"
                  render={({ field }) => (
                    <Select
                      id="item-cogs-acc"
                      value={field.value ?? ''}
                      onValueChange={field.onChange}
                      options={accountOptions}
                    />
                  )}
                />
              </FormField>
            </div>
          </TabsContent>

          <TabsContent value="sales" className="mt-4 space-y-4">
            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
              <FormField label="Default Sales Price" htmlFor="item-sales-price">
                <Controller
                  control={itemForm.control}
                  name="defaultSalesPrice"
                  render={({ field }) => (
                    <MoneyInput
                      id="item-sales-price"
                      currency="IDR"
                      precision={2}
                      value={field.value ?? '0'}
                      onValueChange={field.onChange}
                    />
                  )}
                />
              </FormField>

              <FormField label="Sales Revenue Account" htmlFor="item-sales-acc">
                <Controller
                  control={itemForm.control}
                  name="salesAccountId"
                  render={({ field }) => (
                    <Select
                      id="item-sales-acc"
                      value={field.value ?? ''}
                      onValueChange={field.onChange}
                      options={accountOptions}
                    />
                  )}
                />
              </FormField>
            </div>
          </TabsContent>
        </Tabs>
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
      <p className="text-sm text-ink-2">
        Concurrency check: <code className="font-mono text-xs">v{item?.rowVersion}</code>.
      </p>
    </AppDialog>
  );
}
