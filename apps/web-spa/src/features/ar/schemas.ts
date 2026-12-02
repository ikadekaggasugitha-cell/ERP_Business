import { z } from 'zod';
import {
  Decimal,
  isNonNegativeDecimal,
  isPositiveDecimal,
  sumLineAmounts,
} from '@/lib/decimal';
import { UUID_REGEX } from '@/lib/feature-utils';

export const arInvoiceLineSchema = z.object({
  accountId: z.string().trim().regex(UUID_REGEX, 'Valid Revenue GL Account UUID is required'),
  amount: z
    .string()
    .trim()
    .refine(isPositiveDecimal, 'Line amount must be greater than zero'),
  description: z.string().trim().min(1, 'Line description is required'),
});

export const arInvoiceFormSchema = z
  .object({
    invoiceNo: z.string().trim().min(1, 'Invoice number is required').max(64),
    customerId: z.string().trim().regex(UUID_REGEX, 'Valid Customer UUID is required'),
    invoiceDate: z.string().trim().min(10, 'Invoice date is required'),
    dueDate: z.string().trim().min(10, 'Due date is required'),
    currencyCode: z
      .string()
      .trim()
      .length(3, 'Currency must be a 3-letter ISO code')
      .transform((val) => val.toUpperCase()),
    totalAmount: z
      .string()
      .trim()
      .refine(isPositiveDecimal, 'Total amount must be greater than zero'),
    taxAmount: z
      .string()
      .trim()
      .optional()
      .refine((v) => !v || isNonNegativeDecimal(v), 'Tax amount must be zero or positive'),
    salesOrderRef: z.string().trim().max(120).optional(),
    lines: z.array(arInvoiceLineSchema).min(1, 'At least one revenue line is required'),
  })
  .superRefine((data, ctx) => {
    if (data.dueDate < data.invoiceDate) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ['dueDate'],
        message: 'Due date cannot be earlier than invoice date',
      });
    }
    if (isPositiveDecimal(data.totalAmount) && data.lines.every((l) => isPositiveDecimal(l.amount))) {
      const total = new Decimal(data.totalAmount);
      const lineSum = new Decimal(sumLineAmounts(data.lines, 4), 4);
      if (!total.equals(lineSum)) {
        ctx.addIssue({
          code: z.ZodIssueCode.custom,
          path: ['totalAmount'],
          message: `Line sum (${lineSum.toString(2)}) must equal invoice total (${total.toString(2)})`,
        });
      }
    }
  });

export type ArInvoiceFormValues = z.infer<typeof arInvoiceFormSchema>;

export function computeArLinesTotal(lines: Array<{ amount: string }>): string {
  return sumLineAmounts(lines, 4);
}
