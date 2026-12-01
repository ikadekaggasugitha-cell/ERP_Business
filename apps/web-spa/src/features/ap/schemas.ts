import { z } from 'zod';
import {
  Decimal,
  isNonNegativeDecimal,
  isPositiveDecimal,
  sumLineAmounts,
} from '@/lib/decimal';

const UUID_REGEX =
  /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export const apInvoiceLineSchema = z.object({
  accountId: z.string().trim().regex(UUID_REGEX, 'Valid GL Account UUID is required'),
  amount: z
    .string()
    .trim()
    .refine(isPositiveDecimal, 'Line amount must be greater than zero'),
  description: z.string().trim().min(1, 'Line description is required'),
});

export const apInvoiceFormSchema = z
  .object({
    invoiceNo: z.string().trim().min(1, 'Invoice number is required').max(64),
    vendorId: z.string().trim().regex(UUID_REGEX, 'Valid Vendor UUID is required'),
    invoiceDate: z.string().trim().min(10, 'Invoice date is required'),
    dueDate: z.string().trim().min(10, 'Due date is required'),
    currencyCode: z
      .string()
      .trim()
      .length(3, 'Currency must be a 3-letter ISO code')
      .transform((val) => val.toUpperCase()),
    totalAmount: z.string().trim(),
    goodsReceiptRef: z.string().trim().max(120).optional(),
    lines: z.array(apInvoiceLineSchema).min(1, 'At least one expense/asset line is required'),
  })
  .superRefine((data, ctx) => {
    if (data.dueDate < data.invoiceDate) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ['dueDate'],
        message: 'Due date cannot be earlier than invoice date',
      });
    }
    const totalRaw = (data.totalAmount || '0').trim();
    const total = isNonNegativeDecimal(totalRaw) ? new Decimal(totalRaw) : null;
    const lineSum = new Decimal(sumLineAmounts(data.lines, 4), 4);
    if (!total || !total.equals(lineSum)) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ['totalAmount'],
        message: `Line sum (${lineSum.toString(2)}) must match invoice total (${total ? total.toString(2) : totalRaw || '0'})`,
      });
      return;
    }
    if (!total.isPositive()) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ['totalAmount'],
        message: 'Total amount must be greater than zero',
      });
    }
  });

export type ApInvoiceFormValues = z.infer<typeof apInvoiceFormSchema>;

export function computeLinesTotal(lines: Array<{ amount: string }>): string {
  return sumLineAmounts(lines, 4);
}
