import { Controller, type Control, type FieldErrors, type UseFormRegister } from 'react-hook-form';
import { Combobox, type ComboboxOption } from '../../components/ui/Combobox';
import { FormField } from '../../components/ui/FormField';
import { Input } from '../../components/ui/Input';
import { Select, type SelectOption } from '../../components/ui/Select';
import type { JournalFormValues } from './journals-types';

export interface JournalHeaderFieldsProps {
  control: Control<JournalFormValues>;
  register: UseFormRegister<JournalFormValues>;
  errors: FieldErrors<JournalFormValues>;
  isEditing: boolean;
  isId: boolean;
  ledgerOptions: ComboboxOption[];
  periodOptions: ComboboxOption[];
  currencyOptions: SelectOption[];
  onLedgerSelect: (nextLedgerId: string) => void;
}

export function JournalHeaderFields({
  control,
  register,
  errors,
  isEditing,
  isId,
  ledgerOptions,
  periodOptions,
  currencyOptions,
  onLedgerSelect,
}: JournalHeaderFieldsProps) {
  return (
    <>
      <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
        <FormField
          label={isId ? 'Nomor Jurnal' : 'Journal No'}
          htmlFor="journal-no"
          required
          error={errors.journalNo?.message}
        >
          <Input
            id="journal-no"
            disabled={isEditing}
            error={Boolean(errors.journalNo)}
            {...register('journalNo')}
          />
        </FormField>

        <FormField
          label={isId ? 'Buku Besar (Ledger)' : 'Ledger'}
          htmlFor="journal-ledger"
          required
          error={errors.ledgerId?.message || errors.financialOrganizationId?.message}
        >
          <Controller
            control={control}
            name="ledgerId"
            render={({ field }) => (
              <Combobox
                id="journal-ledger"
                value={field.value}
                onValueChange={onLedgerSelect}
                options={ledgerOptions}
                disabled={isEditing}
                error={Boolean(errors.ledgerId)}
                placeholder={isId ? 'Pilih Ledger...' : 'Select Ledger...'}
              />
            )}
          />
        </FormField>

        <FormField
          label={isId ? 'Periode Fiskal' : 'Fiscal Period'}
          htmlFor="journal-period"
          required
          error={errors.fiscalPeriodId?.message}
        >
          <Controller
            control={control}
            name="fiscalPeriodId"
            render={({ field }) => (
              <Combobox
                id="journal-period"
                value={field.value}
                onValueChange={field.onChange}
                options={periodOptions}
                disabled={isEditing}
                error={Boolean(errors.fiscalPeriodId)}
                placeholder={isId ? 'Pilih Periode...' : 'Select Period...'}
              />
            )}
          />
        </FormField>

        <FormField
          label={isId ? 'Tanggal Posting' : 'Posting Date'}
          htmlFor="journal-posting-date"
          required
          error={errors.postingDate?.message}
        >
          <Input
            id="journal-posting-date"
            type="date"
            disabled={isEditing}
            error={Boolean(errors.postingDate)}
            {...register('postingDate')}
          />
        </FormField>

        <FormField
          label={isId ? 'Mata Uang' : 'Currency'}
          htmlFor="journal-currency"
          required
          error={errors.currencyCode?.message}
        >
          <Controller
            control={control}
            name="currencyCode"
            render={({ field }) => (
              <Select
                id="journal-currency"
                value={field.value}
                onValueChange={field.onChange}
                options={currencyOptions}
                error={Boolean(errors.currencyCode)}
              />
            )}
          />
        </FormField>

        <FormField
          label={isId ? 'Kurs Valas' : 'Exchange Rate'}
          htmlFor="journal-exchange-rate"
          required
          error={errors.exchangeRate?.message}
        >
          <Input
            id="journal-exchange-rate"
            numeric
            error={Boolean(errors.exchangeRate)}
            {...register('exchangeRate')}
          />
        </FormField>
      </div>

      <FormField
        label={isId ? 'Referensi Dokumen Sumber / Keterangan' : 'Source Document Ref / Memo'}
        htmlFor="journal-source-ref"
        error={errors.sourceDocumentRef?.message}
      >
        <Input
          id="journal-source-ref"
          placeholder={
            isId ? 'contoh: INV-2026-001 atau Penyesuaian Akrual' : 'e.g. INV-2026-001 or Monthly Accrual'
          }
          {...register('sourceDocumentRef')}
        />
      </FormField>
    </>
  );
}
