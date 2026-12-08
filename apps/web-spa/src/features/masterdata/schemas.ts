import { z } from 'zod';
import { isNonNegativeDecimal } from '@/lib/decimal';

const optionalNonNegDecimal = z
  .string()
  .trim()
  .optional()
  .default('0')
  .refine((v) => v === '' || isNonNegativeDecimal(v), 'Must be a non-negative decimal');

export const partyFormSchema = z
  .object({
    code: z.string().trim().min(1, 'Party code is required').max(64, 'Max 64 characters'),
    name: z.string().trim().min(1, 'Party name is required').max(255, 'Max 255 characters'),
    partyType: z.enum(['customer', 'vendor', 'both']),
    taxId: z.string().trim().max(64, 'Max 64 characters').optional().default(''),
    isShared: z.boolean().default(false),
    creditLimit: optionalNonNegDecimal,
    paymentTermsDays: z.coerce.number().int().min(0, 'Min 0 days').max(3650).default(30),
    currencyCode: z
      .string()
      .trim()
      .min(3)
      .max(3)
      .default('IDR')
      .transform((v) => v.toUpperCase()),
    isCreditBlocked: z.boolean().default(false),
    includePrimaryAddress: z.boolean().default(false),
    addressType: z.enum(['billing', 'shipping', 'headquarters']).default('billing'),
    line1: z.string().trim().max(255).optional().default(''),
    city: z.string().trim().max(120).optional().default(''),
    postalCode: z.string().trim().max(32).optional().default(''),
    countryCode: z.string().trim().max(8).optional().default('ID'),
  })
  .superRefine((val, ctx) => {
    if (val.includePrimaryAddress && val.line1.trim().length === 0) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ['line1'],
        message: 'Address line 1 is required when adding a primary address',
      });
    }
  });

export type PartyFormValues = z.infer<typeof partyFormSchema>;

export const itemFormSchema = z.object({
  code: z.string().trim().min(1, 'Item SKU code is required').max(64, 'Max 64 characters'),
  name: z.string().trim().min(1, 'Item name is required').max(255, 'Max 255 characters'),
  itemType: z.enum(['stock', 'service', 'asset']),
  baseUom: z
    .string()
    .trim()
    .min(1, 'Base UOM is required')
    .max(16, 'Max 16 characters')
    .transform((v) => v.toUpperCase()),
  defaultVendorId: z.string().trim().optional().default(''),
  leadTimeDays: z.coerce.number().int().min(0).max(3650).default(0),
  reorderPoint: optionalNonNegDecimal,
  safetyStock: optionalNonNegDecimal,
  valuationMethod: z.enum(['MOVING_AVG', 'STANDARD', 'FIFO']).default('MOVING_AVG'),
  standardCost: optionalNonNegDecimal,
  inventoryAccountId: z.string().trim().optional().default(''),
  cogsAccountId: z.string().trim().optional().default(''),
  defaultSalesPrice: optionalNonNegDecimal,
  salesAccountId: z.string().trim().optional().default(''),
});

export type ItemFormValues = z.infer<typeof itemFormSchema>;
