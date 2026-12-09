import { apiClient, unwrapListResponse } from '@/lib/api';
import { buildSearchParams } from '@/lib/feature-utils';
import type { ListEnvelope, PageMeta } from '@/types';
import type {
  CreateReservationPayload,
  CreateStockMovementPayload,
  CreateWarehousePayload,
  IssueReservationPayload,
  ItemLookupRecord,
  ReservationRecord,
  StockBalanceRecord,
  StockMovementRecord,
  WarehouseRecord,
} from './types';

export interface ListStockParams {
  page?: number;
  size?: number;
  warehouseId?: string;
  itemId?: string;
}

export async function listStockBalances(params: ListStockParams = {}): Promise<{
  items: StockBalanceRecord[];
  page: PageMeta;
}> {
  const query = buildSearchParams({
    page: params.page ?? 1,
    size: params.size ?? 50,
    warehouseId:
      params.warehouseId && params.warehouseId !== 'ALL' ? params.warehouseId : undefined,
    itemId: params.itemId && params.itemId !== 'ALL' ? params.itemId : undefined,
  });
  const raw = await apiClient<ListEnvelope<StockBalanceRecord> | StockBalanceRecord[]>(
    '/stock-balances',
    { query }
  );
  return unwrapListResponse(raw);
}

export async function listWarehouses(page = 1, size = 100): Promise<{
  items: WarehouseRecord[];
  page: PageMeta;
}> {
  const query = buildSearchParams({ page, size });
  const raw = await apiClient<ListEnvelope<WarehouseRecord> | WarehouseRecord[]>('/warehouses', {
    query,
  });
  return unwrapListResponse(raw);
}

export async function createWarehouse(payload: CreateWarehousePayload): Promise<WarehouseRecord> {
  return apiClient<WarehouseRecord>('/warehouses', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export async function listStockMovements(params: ListStockParams = {}): Promise<{
  items: StockMovementRecord[];
  page: PageMeta;
}> {
  const query = buildSearchParams({
    page: params.page ?? 1,
    size: params.size ?? 50,
    warehouseId:
      params.warehouseId && params.warehouseId !== 'ALL' ? params.warehouseId : undefined,
    itemId: params.itemId && params.itemId !== 'ALL' ? params.itemId : undefined,
  });
  const raw = await apiClient<ListEnvelope<StockMovementRecord> | StockMovementRecord[]>(
    '/stock-movements',
    { query }
  );
  return unwrapListResponse(raw);
}

export async function createStockMovement(
  payload: CreateStockMovementPayload
): Promise<StockMovementRecord> {
  return apiClient<StockMovementRecord>('/stock-movements', {
    method: 'POST',
    body: JSON.stringify(payload),
    idempotencyKey: crypto.randomUUID(),
  });
}

export async function listReservations(page = 1, size = 50): Promise<{
  items: ReservationRecord[];
  page: PageMeta;
}> {
  const query = buildSearchParams({ page, size });
  const raw = await apiClient<ListEnvelope<ReservationRecord> | ReservationRecord[]>(
    '/reservations',
    { query }
  );
  return unwrapListResponse(raw);
}

export async function createReservation(
  payload: CreateReservationPayload
): Promise<ReservationRecord> {
  return apiClient<ReservationRecord>('/reservations', {
    method: 'POST',
    body: JSON.stringify(payload),
    idempotencyKey: crypto.randomUUID(),
  });
}

export async function issueReservation(
  id: string,
  rowVersion: number,
  payload?: IssueReservationPayload
): Promise<ReservationRecord> {
  const hasAmount = payload?.amount && payload.amount.trim().length > 0;
  return apiClient<ReservationRecord>(`/reservations/${encodeURIComponent(id)}/issue`, {
    method: 'POST',
    ifMatch: String(rowVersion),
    body: hasAmount ? JSON.stringify({ amount: payload.amount?.trim() }) : undefined,
  });
}

export async function releaseReservation(
  id: string,
  rowVersion: number
): Promise<ReservationRecord> {
  return apiClient<ReservationRecord>(`/reservations/${encodeURIComponent(id)}/release`, {
    method: 'POST',
    ifMatch: String(rowVersion),
  });
}

/**
 * Optional item lookup to enrich SKU codes and names on inventory balances.
 * Returns [] if the caller lacks masterdata:read permission or masterdata is unreachable.
 */
export async function listInventoryItemLookups(): Promise<ItemLookupRecord[]> {
  try {
    const query = buildSearchParams({ page: 1, size: 200 });
    const raw = await apiClient<ListEnvelope<ItemLookupRecord> | ItemLookupRecord[]>('/items', {
      query,
    });
    return unwrapListResponse(raw).items;
  } catch {
    return [];
  }
}

export interface PhysicalCountLineRecord {
  id: string;
  itemId: string;
  systemQty: string;
  countedQty: string;
  varianceQty: string;
  rowVersion: number;
}

export interface PhysicalCountRecord {
  id: string;
  countNo: string;
  warehouseId: string;
  countDate: string;
  status: string;
  notes?: string;
  rowVersion: number;
  lines?: PhysicalCountLineRecord[];
}

export async function listPhysicalCounts(page = 1, size = 50): Promise<{
  items: PhysicalCountRecord[];
  page: PageMeta;
}> {
  const query = buildSearchParams({ page, size });
  const raw = await apiClient<ListEnvelope<PhysicalCountRecord> | PhysicalCountRecord[]>(
    '/physical-counts',
    { query }
  );
  return unwrapListResponse(raw);
}

export async function getPhysicalCount(id: string): Promise<PhysicalCountRecord> {
  return apiClient<PhysicalCountRecord>(`/physical-counts/${encodeURIComponent(id)}`);
}

export async function createPhysicalCount(payload: {
  countNo: string;
  warehouseId: string;
  countDate: string;
  notes?: string;
  itemIds?: string[];
}): Promise<PhysicalCountRecord> {
  return apiClient<PhysicalCountRecord>('/physical-counts', {
    method: 'POST',
    idempotencyKey: crypto.randomUUID(),
    body: JSON.stringify(payload),
  });
}

export async function updatePhysicalCountLines(
  id: string,
  lines: Array<{ itemId: string; countedQty: string }>
): Promise<PhysicalCountRecord> {
  return apiClient<PhysicalCountRecord>(`/physical-counts/${encodeURIComponent(id)}/lines`, {
    method: 'PUT',
    body: JSON.stringify({ lines }),
  });
}

export async function postPhysicalCount(id: string): Promise<PhysicalCountRecord> {
  return apiClient<PhysicalCountRecord>(`/physical-counts/${encodeURIComponent(id)}/post`, {
    method: 'POST',
  });
}

// ============================================================
// Gelombang 4 — EWM Storage Bins, Batches & QM Inspection
// ============================================================

export interface StorageBinRecord {
  id: string;
  warehouseId: string;
  code: string;
  zone: string;
  aisle?: string;
  rack?: string;
  binLevel?: string;
  maxCapacity: string;
  isActive: boolean;
  rowVersion: number;
}

export interface StockBatchRecord {
  id: string;
  warehouseId: string;
  storageBinId?: string;
  itemId: string;
  batchNo: string;
  serialNo?: string;
  manufactureDate?: string;
  expiryDate?: string;
  onHandQty: string;
  quarantineQty: string;
  status: string;
  rowVersion: number;
}

export interface PickPlanLine {
  batchId: string;
  batchNo: string;
  storageBinId?: string;
  expiryDate?: string;
  availableQty: string;
  pickQty: string;
}

export interface PickPlanResult {
  strategy: string;
  requiredQty: string;
  allocatedQty: string;
  shortageQty: string;
  lines: PickPlanLine[];
}

export interface InspectionPlanRecord {
  id: string;
  code: string;
  itemId: string;
  inspectionStage: string;
  checkCriteria: string;
  sampleSizePct: string;
  isActive: boolean;
  rowVersion: number;
}

export interface InspectionLotRecord {
  id: string;
  lotNo: string;
  inspectionPlanId?: string;
  warehouseId: string;
  itemId: string;
  batchId?: string;
  sourceDocumentRef?: string;
  inspectedQty: string;
  passedQty: string;
  rejectedQty: string;
  status: string;
  usageDecision: string;
  capaNotes?: string;
  rowVersion: number;
}

export async function listStorageBins(
  warehouseId?: string,
  page = 1,
  size = 50
): Promise<{ items: StorageBinRecord[]; page: PageMeta }> {
  const query = buildSearchParams({
    page,
    size,
    warehouseId: warehouseId && warehouseId !== 'ALL' ? warehouseId : undefined,
  });
  const raw = await apiClient<ListEnvelope<StorageBinRecord> | StorageBinRecord[]>('/storage-bins', {
    query,
  });
  return unwrapListResponse(raw);
}

export async function createStorageBin(payload: {
  warehouseId: string;
  code: string;
  zone: string;
  aisle?: string;
  rack?: string;
  binLevel?: string;
  maxCapacity: string;
}): Promise<StorageBinRecord> {
  return apiClient<StorageBinRecord>('/storage-bins', {
    method: 'POST',
    idempotencyKey: crypto.randomUUID(),
    body: JSON.stringify(payload),
  });
}

export async function listStockBatches(
  warehouseId?: string,
  page = 1,
  size = 50
): Promise<{ items: StockBatchRecord[]; page: PageMeta }> {
  const query = buildSearchParams({
    page,
    size,
    warehouseId: warehouseId && warehouseId !== 'ALL' ? warehouseId : undefined,
  });
  const raw = await apiClient<ListEnvelope<StockBatchRecord> | StockBatchRecord[]>('/stock-batches', {
    query,
  });
  return unwrapListResponse(raw);
}

export async function createStockBatch(payload: {
  warehouseId: string;
  storageBinId?: string;
  itemId: string;
  batchNo: string;
  serialNo?: string;
  manufactureDate?: string;
  expiryDate?: string;
  onHandQty: string;
  status?: string;
}): Promise<StockBatchRecord> {
  return apiClient<StockBatchRecord>('/stock-batches', {
    method: 'POST',
    idempotencyKey: crypto.randomUUID(),
    body: JSON.stringify(payload),
  });
}

export async function buildPickPlan(payload: {
  warehouseId: string;
  itemId: string;
  requiredQty: string;
  strategy: 'FEFO' | 'FIFO';
}): Promise<PickPlanResult> {
  return apiClient<PickPlanResult>('/stock-batches/pick-plan', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export async function listInspectionPlans(page = 1, size = 50): Promise<{
  items: InspectionPlanRecord[];
  page: PageMeta;
}> {
  const query = buildSearchParams({ page, size });
  const raw = await apiClient<ListEnvelope<InspectionPlanRecord> | InspectionPlanRecord[]>(
    '/inspection-plans',
    { query }
  );
  return unwrapListResponse(raw);
}

export async function createInspectionPlan(payload: {
  code: string;
  itemId: string;
  inspectionStage: string;
  checkCriteria: string;
  sampleSizePct: string;
}): Promise<InspectionPlanRecord> {
  return apiClient<InspectionPlanRecord>('/inspection-plans', {
    method: 'POST',
    idempotencyKey: crypto.randomUUID(),
    body: JSON.stringify(payload),
  });
}

export async function listInspectionLots(page = 1, size = 50): Promise<{
  items: InspectionLotRecord[];
  page: PageMeta;
}> {
  const query = buildSearchParams({ page, size });
  const raw = await apiClient<ListEnvelope<InspectionLotRecord> | InspectionLotRecord[]>(
    '/inspection-lots',
    { query }
  );
  return unwrapListResponse(raw);
}

export async function createInspectionLot(payload: {
  lotNo: string;
  inspectionPlanId?: string;
  warehouseId: string;
  itemId: string;
  batchId?: string;
  sourceDocumentRef?: string;
  inspectedQty: string;
}): Promise<InspectionLotRecord> {
  return apiClient<InspectionLotRecord>('/inspection-lots', {
    method: 'POST',
    idempotencyKey: crypto.randomUUID(),
    body: JSON.stringify(payload),
  });
}

export async function decideInspectionLot(
  id: string,
  payload: {
    usageDecision: 'ReleaseUnrestricted' | 'ReturnToVendor' | 'Scrap';
    passedQty: string;
    rejectedQty: string;
    capaNotes?: string;
  }
): Promise<InspectionLotRecord> {
  return apiClient<InspectionLotRecord>(`/inspection-lots/${encodeURIComponent(id)}/usage-decision`, {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}
