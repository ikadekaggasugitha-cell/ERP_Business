import { z } from 'zod';
import {
  isNonNegativeDecimal,
  isPositiveDecimal,
  sumQtyUnitPriceLines,
} from '../../lib/decimal';

export function computeSalesOrderTotalDecimal(
  lines: Array<{ orderQty?: string; unitPrice?: string }>
): string {
  return sumQtyUnitPriceLines(lines, 4);
}

export const salesOrderLineSchema = z.object({
  itemId: z.string().trim().min(1, 'Item is required'),
  orderQty: z.string().trim().refine(isPositiveDecimal, 'Order quantity must be > 0'),
  unitPrice: z.string().trim().refine(isNonNegativeDecimal, 'Unit price must be >= 0'),
});

export const salesOrderFormSchema = z.object({
  soNo: z.string().trim().min(1, 'Sales order number is required').max(64),
  customerId: z.string().trim().min(1, 'Customer is required'),
  orderDate: z.string().trim().regex(/^\d{4}-\d{2}-\d{2}$/, 'Order date must be YYYY-MM-DD'),
  currencyCode: z
    .string()
    .trim()
    .length(3, 'ISO 3-letter currency code required')
    .transform((v) => v.toUpperCase()),
  lines: z.array(salesOrderLineSchema).min(1, 'At least one SO line is required'),
});

export type SalesOrderFormValues = z.infer<typeof salesOrderFormSchema>;

export const confirmSalesOrderFormSchema = z.object({
  warehouseId: z.string().trim().optional().default(''),
  overrideCredit: z.boolean().optional().default(false),
});

export type ConfirmSalesOrderFormValues = z.infer<typeof confirmSalesOrderFormSchema>;

export const createDeliveryFormSchema = z.object({
  deliveryNo: z.string().trim().max(64).optional().default(''),
  warehouseId: z.string().trim().optional().default(''),
  deliveryDate: z
    .string()
    .trim()
    .regex(/^\d{4}-\d{2}-\d{2}$/, 'Delivery date must be YYYY-MM-DD'),
});

export type CreateDeliveryFormValues = z.infer<typeof createDeliveryFormSchema>;
