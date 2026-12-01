import { useEffect } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import { AppDialog } from '@/components/ui/AppDialog';
import { Button } from '@/components/ui/Button';
import { FormField } from '@/components/ui/FormField';
import { Input } from '@/components/ui/Input';
import { applyApiErrorsToForm } from '@/lib/api';
import { showApiError } from '@/lib/feature-utils';
import { reportTaxInvoiceEfaktur, taxQueryKeys } from './api';
import { reportEfakturSchema, type ReportEfakturFormValues } from './schemas';
import type { TaxInvoiceDto } from './types';

interface ReportEfakturDialogProps {
  invoice: TaxInvoiceDto | null;
  onOpenChange: (open: boolean) => void;
}

export function ReportEfakturDialog({ invoice, onOpenChange }: ReportEfakturDialogProps) {
  const queryClient = useQueryClient();

  const form = useForm<ReportEfakturFormValues>({
    resolver: zodResolver(reportEfakturSchema),
    defaultValues: {
      efakturNo: '',
      ntte: '',
    },
  });

  useEffect(() => {
    if (!invoice) return;
    form.reset({
      efakturNo: invoice.efakturNo ?? '',
      ntte: '',
    });
  }, [invoice, form]);

  const mutation = useMutation({
    mutationFn: async (values: ReportEfakturFormValues) => {
      if (!invoice) {
        throw new Error('No tax invoice selected');
      }
      return reportTaxInvoiceEfaktur(invoice.id, invoice.rowVersion, values);
    },
    onSuccess: async (reported) => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: taxQueryKeys.invoicesAll }),
        queryClient.invalidateQueries({ queryKey: taxQueryKeys.invoiceDetail(reported.id) }),
      ]);
      toast.success(`e-Faktur ${reported.efakturNo || reported.sourceDocumentRef} reported to DJP`);
      onOpenChange(false);
    },
    onError: (err) => {
      applyApiErrorsToForm(err, form.setError);
      showApiError(err, 'Failed to report e-Faktur to DJP');
    },
  });

  return (
    <AppDialog
      open={Boolean(invoice)}
      onOpenChange={onOpenChange}
      size="md"
      title={`Report to DJP · ${invoice?.sourceDocumentRef ?? ''}`}
      description="Submit e-Faktur NSFP and optional DJP NTTE receipt to finalize tax reporting."
      footer={
        <>
          <Button
            variant="secondary"
            onClick={() => onOpenChange(false)}
            disabled={mutation.isPending}
          >
            Cancel
          </Button>
          <Button type="submit" form="report-efaktur-form" isLoading={mutation.isPending}>
            Confirm Report to DJP
          </Button>
        </>
      }
    >
      <form
        id="report-efaktur-form"
        className="space-y-4"
        onSubmit={form.handleSubmit((values) => mutation.mutate(values))}
        noValidate
      >
        <FormField
          label="e-Faktur Number (NSFP)"
          htmlFor="report-efaktur-no"
          error={form.formState.errors.efakturNo?.message}
          description="Leave empty to retain existing assigned e-Faktur number."
        >
          <Input
            id="report-efaktur-no"
            placeholder="010.002-26.00000001"
            className="font-mono text-xs"
            {...form.register('efakturNo')}
          />
        </FormField>

        <FormField
          label="NTTE Receipt Reference (Optional)"
          htmlFor="report-efaktur-ntte"
          error={form.formState.errors.ntte?.message}
        >
          <Input
            id="report-efaktur-ntte"
            placeholder="NTTE-2026-XXXX"
            className="font-mono text-xs"
            {...form.register('ntte')}
          />
        </FormField>
      </form>
    </AppDialog>
  );
}
