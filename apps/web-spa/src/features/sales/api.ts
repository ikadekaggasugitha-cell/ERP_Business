import { apiClient, unwrapListResponse } from '../../lib/api';
import type { ListEnvelope, PageMeta } from '../../types';
import type {
  ConfirmSalesOrderPayload,
  CreateDeliveryPayload,
  CustomerLookupRecord,
  DeliveryDetailRecord,
  DeliveryRecord,
  SalesItemLookupRecord,
  SalesOrderDetailRecord,
  SalesOrderRecord,
  SalesWarehouseLookupRecord,
  UpsertSalesOrderPayload,
} from './types';

export interface ListSalesOrdersParams {
  page?: number;
  size?: number;
  status?: string;
}

export async function listSalesOrders(params: ListSalesOrdersParams = {}): Promise<{
  items: SalesOrderRecord[];
  page: PageMeta;
}> {
  const query = new URLSearchParams();
  query.set('page', String(params.page ?? 1));
  query.set('size', String(params.size ?? 50));
  if (params.status && params.status !== 'ALL') {
    query.set('status', params.status);
  }
  const raw = await apiClient<ListEnvelope<SalesOrderRecord> | SalesOrderRecord[]>(
    '/sales-orders',
    { query }
  );
  return unwrapListResponse(raw);
}

export async function getSalesOrder(id: string): Promise<SalesOrderDetailRecord> {
  return apiClient<SalesOrderDetailRecord>(`/sales-orders/${encodeURIComponent(id)}`);
}

export async function createSalesOrder(
  payload: UpsertSalesOrderPayload
): Promise<SalesOrderDetailRecord> {
  return apiClient<SalesOrderDetailRecord>('/sales-orders', {
    method: 'POST',
    body: JSON.stringify(payload),
    idempotencyKey: crypto.randomUUID(),
  });
}

export async function updateSalesOrder(
  id: string,
  rowVersion: number,
  payload: UpsertSalesOrderPayload
): Promise<SalesOrderDetailRecord> {
  return apiClient<SalesOrderDetailRecord>(`/sales-orders/${encodeURIComponent(id)}`, {
    method: 'PUT',
    body: JSON.stringify(payload),
    ifMatch: String(rowVersion),
  });
}

export async function deleteSalesOrder(id: string, rowVersion: number): Promise<void> {
  await apiClient<unknown>(`/sales-orders/${encodeURIComponent(id)}`, {
    method: 'DELETE',
    ifMatch: String(rowVersion),
  });
}

export async function confirmSalesOrder(
  id: string,
  rowVersion: number,
  payload: ConfirmSalesOrderPayload
): Promise<SalesOrderDetailRecord> {
  const bodyObj: Record<string, unknown> = {};
  if (payload.warehouseId) {
    bodyObj.warehouseId = payload.warehouseId;
  }
  if (payload.overrideCredit) {
    bodyObj.overrideCredit = true;
  }
  const body = Object.keys(bodyObj).length > 0 ? JSON.stringify(bodyObj) : undefined;
  return apiClient<SalesOrderDetailRecord>(`/sales-orders/${encodeURIComponent(id)}/confirm`, {
    method: 'POST',
    ifMatch: String(rowVersion),
    body,
  });
}

export async function createDelivery(
  soId: string,
  rowVersion: number,
  payload: CreateDeliveryPayload
): Promise<DeliveryDetailRecord> {
  return apiClient<DeliveryDetailRecord>(
    `/sales-orders/${encodeURIComponent(soId)}/deliveries`,
    {
      method: 'POST',
      ifMatch: String(rowVersion),
      body: JSON.stringify(payload),
    }
  );
}

export async function listDeliveries(page = 1, size = 50): Promise<{
  items: DeliveryRecord[];
  page: PageMeta;
}> {
  const query = new URLSearchParams({
    page: String(page),
    size: String(size),
  });
  const raw = await apiClient<ListEnvelope<DeliveryRecord> | DeliveryRecord[]>('/deliveries', {
    query,
  });
  return unwrapListResponse(raw);
}

export async function getDelivery(id: string): Promise<DeliveryDetailRecord> {
  return apiClient<DeliveryDetailRecord>(`/deliveries/${encodeURIComponent(id)}`);
}

// Non-blocking lookup helpers for cross-service labels & dropdowns
export async function listCustomerLookups(): Promise<CustomerLookupRecord[]> {
  try {
    const query = new URLSearchParams({ page: '1', size: '200' });
    const raw = await apiClient<ListEnvelope<CustomerLookupRecord> | CustomerLookupRecord[]>(
      '/parties',
      { query }
    );
    return unwrapListResponse(raw).items.filter(
      (p) => p.partyType === 'customer' || p.partyType === 'both'
    );
  } catch {
    return [];
  }
}

export async function listSalesItemLookups(): Promise<SalesItemLookupRecord[]> {
  try {
    const query = new URLSearchParams({ page: '1', size: '200' });
    const raw = await apiClient<ListEnvelope<SalesItemLookupRecord> | SalesItemLookupRecord[]>(
      '/items',
      { query }
    );
    return unwrapListResponse(raw).items;
  } catch {
    return [];
  }
}

export async function listSalesWarehouseLookups(): Promise<SalesWarehouseLookupRecord[]> {
  try {
    const query = new URLSearchParams({ page: '1', size: '200' });
    const raw = await apiClient<
      ListEnvelope<SalesWarehouseLookupRecord> | SalesWarehouseLookupRecord[]
    >('/warehouses', { query });
    return unwrapListResponse(raw).items;
  } catch {
    return [];
  }
}

// ============================================================
// Gelombang 4 — TM Freight Orders
// ============================================================

export interface FreightOrderDeliveryRecord {
  id: string;
  deliveryId: string;
  weightKg: string;
  packageCount: number;
}

export interface FreightOrderRecord {
  id: string;
  organizationId: string;
  freightNo: string;
  carrierName: string;
  vehicleNo?: string;
  driverName?: string;
  originWarehouseId?: string;
  destinationAddress: string;
  dispatchDate: string;
  expectedArrivalDate?: string;
  actualArrivalDate?: string;
  freightCost: string;
  currencyCode: string;
  status: 'Planned' | 'Dispatched' | 'InTransit' | 'Delivered' | 'Cancelled' | string;
  deliveries?: FreightOrderDeliveryRecord[];
  rowVersion: number;
}

export async function listFreightOrders(
  page = 1,
  size = 50,
  status?: string
): Promise<{ items: FreightOrderRecord[]; page: PageMeta }> {
  const params: Record<string, string> = { page: String(page), size: String(size) };
  if (status && status !== 'ALL') {
    params.status = status;
  }
  const query = new URLSearchParams(params);
  const raw = await apiClient<ListEnvelope<FreightOrderRecord> | FreightOrderRecord[]>(
    '/freight-orders',
    { query }
  );
  return unwrapListResponse(raw);
}

export async function createFreightOrder(payload: {
  freightNo: string;
  carrierName: string;
  vehicleNo?: string;
  driverName?: string;
  originWarehouseId?: string;
  destinationAddress: string;
  dispatchDate?: string;
  freightCost: string;
  currencyCode?: string;
  deliveries?: Array<{ deliveryId: string; weightKg?: string; packageCount?: number }>;
}): Promise<FreightOrderRecord> {
  return apiClient<FreightOrderRecord>('/freight-orders', {
    method: 'POST',
    idempotencyKey: crypto.randomUUID(),
    body: JSON.stringify(payload),
  });
}

export async function transitionFreightOrder(
  id: string,
  action: 'dispatch' | 'in-transit' | 'deliver'
): Promise<FreightOrderRecord> {
  return apiClient<FreightOrderRecord>(`/freight-orders/${encodeURIComponent(id)}/${action}`, {
    method: 'POST',
  });
}

// ============================================================
// Gelombang 5 — SD Returns (RMA / Credit-Debit Memo) & aATP
// ============================================================

export interface SalesReturnRecord {
  id: string;
  organizationId: string;
  rmaNo: string;
  salesOrderId?: string;
  customerId: string;
  returnType: 'RMA' | 'CreditMemo' | 'DebitMemo' | string;
  reason: string;
  taxInvoiceNo?: string;
  totalAmount: string;
  currencyCode: string;
  status: string;
  createdBy: string;
  rowVersion: number;
}

export interface AatpOrderResult {
  salesOrderId: string;
  soNo: string;
  orderDate: string;
  orderStatus: string;
  atpStatus: 'FullATP' | 'PartialATP' | 'Backorder' | string;
  requestedQty: string;
  allocatedQty: string;
  backorderQty: string;
}

export interface AatpCheckResponse {
  evaluatedOrders: number;
  backorderOrders: number;
  data: AatpOrderResult[];
}

export async function listSalesReturns(page = 1, size = 50): Promise<{
  items: SalesReturnRecord[];
  page: PageMeta;
}> {
  const query = new URLSearchParams({ page: String(page), size: String(size) });
  const raw = await apiClient<ListEnvelope<SalesReturnRecord> | SalesReturnRecord[]>(
    '/sales-returns',
    { query }
  );
  return unwrapListResponse(raw);
}

export async function createSalesReturn(payload: {
  rmaNo: string;
  salesOrderId?: string;
  customerId: string;
  returnType: 'RMA' | 'CreditMemo' | 'DebitMemo';
  reason: string;
  taxInvoiceNo?: string;
  totalAmount: string;
  currencyCode?: string;
}): Promise<SalesReturnRecord> {
  return apiClient<SalesReturnRecord>('/sales-returns', {
    method: 'POST',
    idempotencyKey: crypto.randomUUID(),
    body: JSON.stringify(payload),
  });
}

export async function transitionSalesReturn(
  id: string,
  action: 'approve' | 'complete'
): Promise<SalesReturnRecord> {
  return apiClient<SalesReturnRecord>(`/sales-returns/${encodeURIComponent(id)}/${action}`, {
    method: 'POST',
  });
}

export async function runAatpCheck(payload: {
  availableStock?: Record<string, string>;
  defaultAvailableQty?: string;
}): Promise<AatpCheckResponse> {
  return apiClient<AatpCheckResponse>('/sales-orders/aatp-check', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}
