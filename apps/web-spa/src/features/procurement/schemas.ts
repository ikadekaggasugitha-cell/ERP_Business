import { z } from 'zod';
import {
  isNonNegativeDecimal,
  isPositiveDecimal,
  sumQtyUnitPriceLines,
} from '@/lib/decimal';

export function computeOrderTotalDecimal(
  lines: Array<{ orderQty?: string; unitPrice?: string }>
): string {
  return sumQtyUnitPriceLines(lines, 4);
}

export const purchaseOrderLineSchema = z.object({
  itemId: z.string().trim().min(1, 'Item is required'),
  orderQty: z.string().trim().refine(isPositiveDecimal, 'Quantity must be > 0'),
  unitPrice: z.string().trim().refine(isNonNegativeDecimal, 'Unit price must be >= 0'),
});

export const purchaseOrderFormSchema = z.object({
  poNo: z.string().trim().min(1, 'PO number is required').max(64),
  vendorId: z.string().trim().min(1, 'Vendor is required'),
  purchaseRequisitionId: z.string().trim().optional().default(''),
  orderDate: z.string().trim().regex(/^\d{4}-\d{2}-\d{2}$/, 'Order date must be YYYY-MM-DD'),
  currencyCode: z
    .string()
    .trim()
    .length(3, 'ISO 3-letter currency code required')
    .transform((v) => v.toUpperCase()),
  lines: z.array(purchaseOrderLineSchema).min(1, 'At least one PO line is required'),
});

export type PurchaseOrderFormValues = z.infer<typeof purchaseOrderFormSchema>;

export const receivePurchaseOrderSchema = z.object({
  grNo: z.string().trim().max(64).optional().default(''),
  warehouseId: z.string().trim().min(1, 'Receiving warehouse is required'),
  receiptDate: z
    .string()
    .trim()
    .regex(/^\d{4}-\d{2}-\d{2}$/, 'Receipt date must be YYYY-MM-DD'),
});

export type ReceivePurchaseOrderFormValues = z.infer<typeof receivePurchaseOrderSchema>;

export const purchaseRequisitionLineSchema = z.object({
  itemId: z.string().trim().min(1, 'Item is required'),
  requestQty: z.string().trim().refine(isPositiveDecimal, 'Request quantity must be > 0'),
  neededDate: z.string().trim().optional().default(''),
});

export const purchaseRequisitionFormSchema = z.object({
  prNo: z.string().trim().min(1, 'PR number is required').max(64),
  neededDate: z.string().trim().optional().default(''),
  workflowRef: z.string().trim().max(128).optional().default(''),
  lines: z.array(purchaseRequisitionLineSchema).min(1, 'At least one PR line is required'),
});

export type PurchaseRequisitionFormValues = z.infer<typeof purchaseRequisitionFormSchema>;
