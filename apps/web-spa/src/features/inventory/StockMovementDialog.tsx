import { useEffect } from 'react';
import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation } from '@tanstack/react-query';
import { Controller, useForm } from 'react-hook-form';
import { toast } from 'sonner';
import { AppDialog } from '../../components/ui/AppDialog';
import { Button } from '../../components/ui/Button';
import { Combobox, type ComboboxOption } from '../../components/ui/Combobox';
import { FormField } from '../../components/ui/FormField';
import { Input } from '../../components/ui/Input';
import { MoneyInput } from '../../components/ui/MoneyInput';
import { Select, type SelectOption } from '../../components/ui/Select';
import { applyApiErrorsToForm } from '../../lib/api';
import { createStockMovement } from './api';
import { showInventoryError } from './helpers';
import { stockMovementFormSchema, type StockMovementFormValues } from './schemas';

export interface StockMovementDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  currencyCode: string;
  defaultWarehouseId: string;
  warehouseSelectOptions: SelectOption[];
  itemComboboxOptions: ComboboxOption[];
  onRecorded: () => void;
}

export function StockMovementDialog({
  open,
  onOpenChange,
  currencyCode,
  defaultWarehouseId,
  warehouseSelectOptions,
  itemComboboxOptions,
  onRecorded,
}: StockMovementDialogProps) {
  const movementForm = useForm<StockMovementFormValues>({
    resolver: zodResolver(stockMovementFormSchema),
    defaultValues: {
      mode: 'Receipt',
      movementDate: new Date().toISOString().slice(0, 10),
      warehouseId: '',
      destinationWarehouseId: '',
      itemId: '',
      quantity: '1.0000',
      unitCost: '',
      sourceDocumentRef: '',
    },
  });

  useEffect(() => {
    if (!open) return;
    movementForm.reset({
      mode: 'Receipt',
      movementDate: new Date().toISOString().slice(0, 10),
      warehouseId: defaultWarehouseId,
      destinationWarehouseId: '',
      itemId: '',
      quantity: '1.0000',
      unitCost: '',
      sourceDocumentRef: '',
    });
  }, [open, defaultWarehouseId, movementForm]);

  const movementMode = movementForm.watch('mode');

  const createMovementMutation = useMutation({
    mutationFn: async (vals: StockMovementFormValues) => {
      const movementDate = vals.movementDate?.trim() || undefined;
      const sourceDocumentRef = vals.sourceDocumentRef?.trim() || undefined;
      const unitCost = vals.unitCost?.trim() || undefined;

      if (vals.mode === 'Transfer') {
        const transferRef = sourceDocumentRef || `TRF-${Date.now()}`;
        await createStockMovement({
          movementDate,
          warehouseId: vals.warehouseId,
          itemId: vals.itemId,
          movementType: 'Issue',
          quantity: vals.quantity,
          unitCost,
          sourceDocumentRef: `${transferRef} (OUT)`,
        });
        try {
          return await createStockMovement({
            movementDate,
            warehouseId: vals.destinationWarehouseId,
            itemId: vals.itemId,
            movementType: 'Receipt',
            quantity: vals.quantity,
            unitCost,
            sourceDocumentRef: `${transferRef} (IN)`,
          });
        } catch (receiptErr) {
          throw new Error(
            `Source Issue succeeded for ${transferRef}, but destination Receipt failed: ${
              receiptErr instanceof Error ? receiptErr.message : 'Unknown error'
            }`
          );
        }
      }

      return createStockMovement({
        movementDate,
        warehouseId: vals.warehouseId,
        itemId: vals.itemId,
        movementType: vals.mode,
        quantity: vals.quantity,
        unitCost,
        sourceDocumentRef,
      });
    },
    onSuccess: () => {
      toast.success('Stock movement recorded');
      onRecorded();
    },
    onError: (err) => {
      if (applyApiErrorsToForm(err, movementForm.setError) === 0) {
        showInventoryError(err, 'Failed to record stock movement');
      }
    },
  });

  return (
    <AppDialog
      open={open}
      onOpenChange={onOpenChange}
      title="Record Stock Movement"
      description="Post inventory Receipt, Issue, Adjustment, or paired Warehouse Transfer."
      size="md"
      footer={
        <>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            Cancel
          </Button>
          <Button
            variant="primary"
            isLoading={createMovementMutation.isPending}
            onClick={movementForm.handleSubmit((vals) => createMovementMutation.mutate(vals))}
          >
            Post Movement
          </Button>
        </>
      }
    >
      <form
        className="space-y-4"
        onSubmit={movementForm.handleSubmit((vals) => createMovementMutation.mutate(vals))}
      >
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <FormField
            label="Movement Type"
            required
            error={movementForm.formState.errors.mode?.message}
          >
            <Controller
              control={movementForm.control}
              name="mode"
              render={({ field }) => (
                <Select
                  value={field.value}
                  onValueChange={field.onChange}
                  options={[
                    { value: 'Receipt', label: 'Receipt (+ In)' },
                    { value: 'Issue', label: 'Issue (- Out)' },
                    { value: 'Adjustment', label: 'Adjustment (+/-)' },
                    { value: 'Transfer', label: 'Transfer (Issue + Receipt)' },
                  ]}
                />
              )}
            />
          </FormField>

          <FormField
            label="Movement Date"
            error={movementForm.formState.errors.movementDate?.message}
          >
            <Input type="date" {...movementForm.register('movementDate')} />
          </FormField>
        </div>

        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <FormField
            label={movementMode === 'Transfer' ? 'Source Warehouse' : 'Warehouse'}
            required
            error={movementForm.formState.errors.warehouseId?.message}
          >
            <Controller
              control={movementForm.control}
              name="warehouseId"
              render={({ field }) => (
                <Select
                  value={field.value}
                  onValueChange={field.onChange}
                  placeholder="Select warehouse..."
                  options={warehouseSelectOptions}
                  error={Boolean(movementForm.formState.errors.warehouseId)}
                />
              )}
            />
          </FormField>

          {movementMode === 'Transfer' ? (
            <FormField
              label="Destination Warehouse"
              required
              error={movementForm.formState.errors.destinationWarehouseId?.message}
            >
              <Controller
                control={movementForm.control}
                name="destinationWarehouseId"
                render={({ field }) => (
                  <Select
                    value={field.value}
                    onValueChange={field.onChange}
                    placeholder="Select destination..."
                    options={warehouseSelectOptions}
                    error={Boolean(movementForm.formState.errors.destinationWarehouseId)}
                  />
                )}
              />
            </FormField>
          ) : (
            <FormField
              label="Source Document Ref"
              error={movementForm.formState.errors.sourceDocumentRef?.message}
            >
              <Input
                placeholder="e.g. GR-2026-001"
                {...movementForm.register('sourceDocumentRef')}
              />
            </FormField>
          )}
        </div>

        <FormField label="Item / SKU" required error={movementForm.formState.errors.itemId?.message}>
          {itemComboboxOptions.length > 0 ? (
            <Controller
              control={movementForm.control}
              name="itemId"
              render={({ field }) => (
                <Combobox
                  value={field.value}
                  onValueChange={field.onChange}
                  options={itemComboboxOptions}
                  placeholder="Search item SKU..."
                  error={Boolean(movementForm.formState.errors.itemId)}
                />
              )}
            />
          ) : (
            <Input
              placeholder="Paste Item UUID..."
              error={Boolean(movementForm.formState.errors.itemId)}
              {...movementForm.register('itemId')}
            />
          )}
        </FormField>

        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <FormField
            label="Quantity"
            required
            hint={
              movementMode === 'Adjustment'
                ? 'Negative values deduct inventory.'
                : 'Must be positive.'
            }
            error={movementForm.formState.errors.quantity?.message}
          >
            <Controller
              control={movementForm.control}
              name="quantity"
              render={({ field }) => (
                <MoneyInput
                  currency=""
                  precision={4}
                  allowNegative={movementMode === 'Adjustment'}
                  value={field.value}
                  onValueChange={field.onChange}
                  error={Boolean(movementForm.formState.errors.quantity)}
                />
              )}
            />
          </FormField>

          <FormField
            label="Unit Cost (Optional)"
            error={movementForm.formState.errors.unitCost?.message}
          >
            <Controller
              control={movementForm.control}
              name="unitCost"
              render={({ field }) => (
                <MoneyInput
                  currency={currencyCode}
                  precision={2}
                  value={field.value ?? ''}
                  onValueChange={field.onChange}
                  error={Boolean(movementForm.formState.errors.unitCost)}
                />
              )}
            />
          </FormField>
        </div>
      </form>
    </AppDialog>
  );
}
