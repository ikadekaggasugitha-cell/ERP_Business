import { apiClient, unwrapListResponse } from '@/lib/api';
import { buildSearchParams } from '@/lib/feature-utils';
import type { ListEnvelope, PageMeta } from '@/types';
import type {
  CreatePurchaseRequisitionPayload,
  GoodsReceiptDetailRecord,
  GoodsReceiptRecord,
  ProcurementItemLookupRecord,
  PurchaseOrderDetailRecord,
  PurchaseOrderRecord,
  PurchaseRequisitionDetailRecord,
  PurchaseRequisitionRecord,
  ReceivePurchaseOrderPayload,
  RfqQuoteRecord,
  RfqRecord,
  UpsertPurchaseOrderPayload,
  VendorLookupRecord,
  WarehouseLookupRecord,
} from './types';

export interface ListPurchaseOrdersParams {
  page?: number;
  size?: number;
  status?: string;
}

export async function listPurchaseOrders(params: ListPurchaseOrdersParams = {}): Promise<{
  items: PurchaseOrderRecord[];
  page: PageMeta;
}> {
  const query = buildSearchParams({
    page: params.page ?? 1,
    size: params.size ?? 50,
    status: params.status && params.status !== 'ALL' ? params.status : undefined,
  });
  const raw = await apiClient<ListEnvelope<PurchaseOrderRecord> | PurchaseOrderRecord[]>(
    '/purchase-orders',
    { query }
  );
  return unwrapListResponse(raw);
}

export async function getPurchaseOrder(id: string): Promise<PurchaseOrderDetailRecord> {
  return apiClient<PurchaseOrderDetailRecord>(`/purchase-orders/${encodeURIComponent(id)}`);
}

export async function createPurchaseOrder(
  payload: UpsertPurchaseOrderPayload
): Promise<PurchaseOrderRecord> {
  return apiClient<PurchaseOrderRecord>('/purchase-orders', {
    method: 'POST',
    body: JSON.stringify(payload),
    idempotencyKey: crypto.randomUUID(),
  });
}

export async function updatePurchaseOrder(
  id: string,
  rowVersion: number,
  payload: UpsertPurchaseOrderPayload
): Promise<PurchaseOrderRecord> {
  return apiClient<PurchaseOrderRecord>(`/purchase-orders/${encodeURIComponent(id)}`, {
    method: 'PUT',
    body: JSON.stringify(payload),
    ifMatch: String(rowVersion),
  });
}

export async function deletePurchaseOrder(id: string, rowVersion: number): Promise<void> {
  await apiClient<unknown>(`/purchase-orders/${encodeURIComponent(id)}`, {
    method: 'DELETE',
    ifMatch: String(rowVersion),
  });
}

export async function approvePurchaseOrder(
  id: string,
  rowVersion: number
): Promise<PurchaseOrderRecord> {
  return apiClient<PurchaseOrderRecord>(`/purchase-orders/${encodeURIComponent(id)}/approve`, {
    method: 'POST',
    ifMatch: String(rowVersion),
  });
}

export async function receivePurchaseOrder(
  id: string,
  rowVersion: number,
  payload: ReceivePurchaseOrderPayload
): Promise<GoodsReceiptRecord> {
  return apiClient<GoodsReceiptRecord>(`/purchase-orders/${encodeURIComponent(id)}/receive`, {
    method: 'POST',
    ifMatch: String(rowVersion),
    body: JSON.stringify(payload),
  });
}

export async function listPurchaseRequisitions(params: ListPurchaseOrdersParams = {}): Promise<{
  items: PurchaseRequisitionRecord[];
  page: PageMeta;
}> {
  const query = buildSearchParams({
    page: params.page ?? 1,
    size: params.size ?? 50,
    status: params.status && params.status !== 'ALL' ? params.status : undefined,
  });
  const raw = await apiClient<
    ListEnvelope<PurchaseRequisitionRecord> | PurchaseRequisitionRecord[]
  >('/purchase-requisitions', { query });
  return unwrapListResponse(raw);
}

export async function getPurchaseRequisition(
  id: string
): Promise<PurchaseRequisitionDetailRecord> {
  return apiClient<PurchaseRequisitionDetailRecord>(
    `/purchase-requisitions/${encodeURIComponent(id)}`
  );
}

export async function createPurchaseRequisition(
  payload: CreatePurchaseRequisitionPayload
): Promise<PurchaseRequisitionRecord> {
  return apiClient<PurchaseRequisitionRecord>('/purchase-requisitions', {
    method: 'POST',
    body: JSON.stringify(payload),
    idempotencyKey: crypto.randomUUID(),
  });
}

export async function submitPurchaseRequisition(
  id: string,
  rowVersion: number
): Promise<PurchaseRequisitionRecord> {
  return apiClient<PurchaseRequisitionRecord>(
    `/purchase-requisitions/${encodeURIComponent(id)}/submit`,
    {
      method: 'POST',
      ifMatch: String(rowVersion),
    }
  );
}

export async function approvePurchaseRequisition(
  id: string,
  rowVersion: number
): Promise<PurchaseRequisitionRecord> {
  return apiClient<PurchaseRequisitionRecord>(
    `/purchase-requisitions/${encodeURIComponent(id)}/approve`,
    {
      method: 'POST',
      ifMatch: String(rowVersion),
    }
  );
}

export async function listGoodsReceipts(page = 1, size = 50): Promise<{
  items: GoodsReceiptRecord[];
  page: PageMeta;
}> {
  const query = buildSearchParams({ page, size });
  const raw = await apiClient<ListEnvelope<GoodsReceiptRecord> | GoodsReceiptRecord[]>(
    '/goods-receipts',
    { query }
  );
  return unwrapListResponse(raw);
}

export async function getGoodsReceipt(id: string): Promise<GoodsReceiptDetailRecord> {
  return apiClient<GoodsReceiptDetailRecord>(`/goods-receipts/${encodeURIComponent(id)}`);
}

// Non-blocking lookup helpers for cross-service labels & dropdowns
export async function listVendorLookups(): Promise<VendorLookupRecord[]> {
  try {
    const query = buildSearchParams({ page: 1, size: 200 });
    const raw = await apiClient<ListEnvelope<VendorLookupRecord> | VendorLookupRecord[]>(
      '/parties',
      { query }
    );
    return unwrapListResponse(raw).items.filter(
      (p) => p.partyType === 'vendor' || p.partyType === 'both'
    );
  } catch {
    return [];
  }
}

export async function listProcurementItemLookups(): Promise<ProcurementItemLookupRecord[]> {
  try {
    const query = buildSearchParams({ page: 1, size: 200 });
    const raw = await apiClient<
      ListEnvelope<ProcurementItemLookupRecord> | ProcurementItemLookupRecord[]
    >('/items', { query });
    return unwrapListResponse(raw).items;
  } catch {
    return [];
  }
}

export async function listWarehouseLookups(): Promise<WarehouseLookupRecord[]> {
  try {
    const query = buildSearchParams({ page: 1, size: 200 });
    const raw = await apiClient<ListEnvelope<WarehouseLookupRecord> | WarehouseLookupRecord[]>(
      '/warehouses',
      { query }
    );
    return unwrapListResponse(raw).items;
  } catch {
    return [];
  }
}

export async function listRfqs(page = 1, size = 50): Promise<{ items: RfqRecord[]; page: PageMeta }> {
  const query = buildSearchParams({ page, size });
  const raw = await apiClient<ListEnvelope<RfqRecord> | RfqRecord[]>('/rfqs', { query });
  return unwrapListResponse(raw);
}

export async function getRfq(id: string): Promise<RfqRecord> {
  return apiClient<RfqRecord>(`/rfqs/${encodeURIComponent(id)}`);
}

export async function createRfq(payload: {
  rfqNo: string;
  title: string;
  purchaseRequisitionId?: string;
  deadlineDate?: string;
}): Promise<RfqRecord> {
  return apiClient<RfqRecord>('/rfqs', {
    method: 'POST',
    idempotencyKey: crypto.randomUUID(),
    body: JSON.stringify(payload),
  });
}

export async function addRfqQuote(
  rfqId: string,
  payload: {
    vendorId: string;
    itemId: string;
    quotedQty: string;
    quotedUnitPrice: string;
    leadTimeDays: number;
    notes?: string;
  }
): Promise<RfqQuoteRecord> {
  return apiClient<RfqQuoteRecord>(`/rfqs/${encodeURIComponent(rfqId)}/quotes`, {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export async function awardRfq(
  rfqId: string,
  payload: { vendorId: string; poNo?: string; currencyCode?: string }
): Promise<RfqRecord> {
  return apiClient<RfqRecord>(`/rfqs/${encodeURIComponent(rfqId)}/award`, {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

// ============================================================
// Gelombang 5 — MM Outline Agreements & Supplier Evaluation
// ============================================================

export interface OutlineAgreementRecord {
  id: string;
  agreementNo: string;
  vendorId: string;
  agreementType: string;
  validFrom: string;
  validTo: string;
  targetValue: string;
  consumedValue: string;
  remainingValue: string;
  currencyCode: string;
  status: string;
  rowVersion: number;
}

export interface SupplierEvaluationRecord {
  id: string;
  vendorId: string;
  evalPeriod: string;
  otdScore: string;
  qualityScore: string;
  priceScore: string;
  overallScore: string;
  grade: 'A' | 'B' | 'C' | string;
  notes?: string;
  rowVersion: number;
}

export async function listOutlineAgreements(page = 1, size = 50): Promise<{
  items: OutlineAgreementRecord[];
  page: PageMeta;
}> {
  const query = buildSearchParams({ page, size });
  const raw = await apiClient<ListEnvelope<OutlineAgreementRecord> | OutlineAgreementRecord[]>(
    '/outline-agreements',
    { query }
  );
  return unwrapListResponse(raw);
}

export async function createOutlineAgreement(payload: {
  agreementNo: string;
  vendorId: string;
  agreementType: string;
  validFrom: string;
  validTo: string;
  targetValue: string;
  currencyCode: string;
}): Promise<OutlineAgreementRecord> {
  return apiClient<OutlineAgreementRecord>('/outline-agreements', {
    method: 'POST',
    idempotencyKey: crypto.randomUUID(),
    body: JSON.stringify(payload),
  });
}

export async function consumeOutlineAgreement(id: string, amount: string): Promise<OutlineAgreementRecord> {
  return apiClient<OutlineAgreementRecord>(`/outline-agreements/${encodeURIComponent(id)}/consume`, {
    method: 'POST',
    body: JSON.stringify({ amount }),
  });
}

export async function listSupplierEvaluations(page = 1, size = 50): Promise<{
  items: SupplierEvaluationRecord[];
  page: PageMeta;
}> {
  const query = buildSearchParams({ page, size });
  const raw = await apiClient<ListEnvelope<SupplierEvaluationRecord> | SupplierEvaluationRecord[]>(
    '/supplier-evaluations',
    { query }
  );
  return unwrapListResponse(raw);
}

export async function createSupplierEvaluation(payload: {
  vendorId: string;
  evalPeriod: string;
  otdScore: string;
  qualityScore: string;
  priceScore: string;
  notes?: string;
}): Promise<SupplierEvaluationRecord> {
  return apiClient<SupplierEvaluationRecord>('/supplier-evaluations', {
    method: 'POST',
    idempotencyKey: crypto.randomUUID(),
    body: JSON.stringify(payload),
  });
}
