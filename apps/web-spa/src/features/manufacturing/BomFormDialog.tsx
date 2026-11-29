import { useEffect } from 'react';
import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation } from '@tanstack/react-query';
import { Plus, Trash2 } from 'lucide-react';
import { Controller, useFieldArray, useForm } from 'react-hook-form';
import { toast } from 'sonner';
import { AppDialog } from '../../components/ui/AppDialog';
import { Button } from '../../components/ui/Button';
import { Combobox, type ComboboxOption } from '../../components/ui/Combobox';
import { FormField } from '../../components/ui/FormField';
import { Input } from '../../components/ui/Input';
import { MoneyInput } from '../../components/ui/MoneyInput';
import { applyApiErrorsToForm } from '../../lib/api';
import { createBom } from './api';
import { showManufacturingError } from './helpers';
import { bomFormSchema, type BomFormValues } from './schemas';
import type { ManufacturingItemLookupRecord } from './types';

export interface BomFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  itemOptions: ComboboxOption[];
  itemMap: Map<string, ManufacturingItemLookupRecord>;
  onCreated: () => void;
}

export function BomFormDialog({
  open,
  onOpenChange,
  itemOptions,
  itemMap,
  onCreated,
}: BomFormDialogProps) {
  const bomForm = useForm<BomFormValues>({
    resolver: zodResolver(bomFormSchema),
    defaultValues: {
      code: '',
      productItemId: '',
      version: 1,
      lines: [{ componentItemId: '', quantity: '1.00', uom: 'PCS' }],
    },
  });

  const bomLinesArray = useFieldArray({
    control: bomForm.control,
    name: 'lines',
  });

  useEffect(() => {
    if (!open) return;
    bomForm.reset({
      code: `BOM-${String(Math.floor(100 + Math.random() * 900))}`,
      productItemId: '',
      version: 1,
      lines: [{ componentItemId: '', quantity: '1.00', uom: 'PCS' }],
    });
  }, [open, bomForm]);

  const createBomMutation = useMutation({
    mutationFn: (vals: BomFormValues) =>
      createBom({
        code: vals.code,
        productItemId: vals.productItemId,
        version: vals.version,
        lines: vals.lines.map((l, idx) => ({
          lineNo: idx + 1,
          componentItemId: l.componentItemId,
          quantity: l.quantity,
          uom: l.uom,
        })),
      }),
    onSuccess: (created) => {
      toast.success(`BOM ${created.code} v${created.version} created`);
      bomForm.reset();
      onCreated();
    },
    onError: (err) => {
      if (applyApiErrorsToForm(err, bomForm.setError) === 0) {
        showManufacturingError(err, 'Failed to create bill of materials');
      }
    },
  });

  return (
    <AppDialog
      open={open}
      onOpenChange={onOpenChange}
      title="New Bill of Materials (BOM)"
      description="Define finished good composition and component requirements per 1 unit."
      size="xl"
      footer={
        <>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            Cancel
          </Button>
          <Button
            variant="primary"
            isLoading={createBomMutation.isPending}
            onClick={bomForm.handleSubmit((vals) => createBomMutation.mutate(vals))}
          >
            Create BOM
          </Button>
        </>
      }
    >
      <form
        className="space-y-4"
        onSubmit={bomForm.handleSubmit((vals) => createBomMutation.mutate(vals))}
      >
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
          <FormField label="BOM Code" required error={bomForm.formState.errors.code?.message}>
            <Input
              error={Boolean(bomForm.formState.errors.code)}
              {...bomForm.register('code')}
            />
          </FormField>
          <FormField
            label="Finished Product"
            required
            className="sm:col-span-2"
            error={bomForm.formState.errors.productItemId?.message}
          >
            {itemOptions.length > 0 ? (
              <Controller
                control={bomForm.control}
                name="productItemId"
                render={({ field }) => (
                  <Combobox
                    value={field.value}
                    onValueChange={field.onChange}
                    options={itemOptions}
                    placeholder="Select finished product..."
                    error={Boolean(bomForm.formState.errors.productItemId)}
                  />
                )}
              />
            ) : (
              <Input
                placeholder="Finished Product UUID..."
                error={Boolean(bomForm.formState.errors.productItemId)}
                {...bomForm.register('productItemId')}
              />
            )}
          </FormField>
        </div>

        <FormField label="BOM Version" required error={bomForm.formState.errors.version?.message}>
          <Input
            type="number"
            min={1}
            className="w-32"
            error={Boolean(bomForm.formState.errors.version)}
            {...bomForm.register('version', { valueAsNumber: true })}
          />
        </FormField>

        <div className="space-y-2.5 rounded-xl border border-slate-200 bg-slate-50/70 p-4 dark:border-slate-800 dark:bg-slate-900/60">
          <div className="flex items-center justify-between">
            <h3 className="text-xs font-semibold uppercase tracking-wider text-slate-600 dark:text-slate-300">
              BOM Component Lines
            </h3>
            <Button
              type="button"
              variant="outline"
              size="xs"
              leftIcon={<Plus className="h-3.5 w-3.5" />}
              onClick={() =>
                bomLinesArray.append({ componentItemId: '', quantity: '1.00', uom: 'PCS' })
              }
            >
              Add Component
            </Button>
          </div>

          {bomLinesArray.fields.map((fieldItem, idx) => {
            const lineErr = bomForm.formState.errors.lines?.[idx];
            return (
              <div
                key={fieldItem.id}
                className="grid grid-cols-1 items-end gap-2 rounded-lg border border-slate-200 bg-white p-3 dark:border-slate-800 dark:bg-slate-900 sm:grid-cols-12"
              >
                <FormField
                  label={`Component #${idx + 1}`}
                  required
                  className="sm:col-span-6"
                  error={lineErr?.componentItemId?.message}
                >
                  {itemOptions.length > 0 ? (
                    <Controller
                      control={bomForm.control}
                      name={`lines.${idx}.componentItemId`}
                      render={({ field }) => (
                        <Combobox
                          value={field.value}
                          onValueChange={(nextId) => {
                            field.onChange(nextId);
                            const matchedItem = itemMap.get(nextId);
                            if (matchedItem?.baseUom) {
                              bomForm.setValue(`lines.${idx}.uom`, matchedItem.baseUom);
                            }
                          }}
                          options={itemOptions}
                          placeholder="Select component item..."
                          error={Boolean(lineErr?.componentItemId)}
                        />
                      )}
                    />
                  ) : (
                    <Input
                      placeholder="Component Item UUID..."
                      error={Boolean(lineErr?.componentItemId)}
                      {...bomForm.register(`lines.${idx}.componentItemId`)}
                    />
                  )}
                </FormField>

                <FormField
                  label="Qty / Unit"
                  required
                  className="sm:col-span-3"
                  error={lineErr?.quantity?.message}
                >
                  <Controller
                    control={bomForm.control}
                    name={`lines.${idx}.quantity`}
                    render={({ field }) => (
                      <MoneyInput
                        currency=""
                        precision={4}
                        value={field.value}
                        onValueChange={field.onChange}
                        error={Boolean(lineErr?.quantity)}
                      />
                    )}
                  />
                </FormField>

                <FormField
                  label="UOM"
                  required
                  className="sm:col-span-2"
                  error={lineErr?.uom?.message}
                >
                  <Input
                    placeholder="PCS"
                    error={Boolean(lineErr?.uom)}
                    {...bomForm.register(`lines.${idx}.uom`)}
                  />
                </FormField>

                <div className="flex justify-end sm:col-span-1">
                  {bomLinesArray.fields.length > 1 ? (
                    <Button
                      type="button"
                      variant="ghost"
                      size="xs"
                      className="text-rose-600"
                      onClick={() => bomLinesArray.remove(idx)}
                    >
                      <Trash2 className="h-3.5 w-3.5" />
                    </Button>
                  ) : null}
                </div>
              </div>
            );
          })}
        </div>
      </form>
    </AppDialog>
  );
}
