import { apiClient, unwrapListResponse } from '../../lib/api';
import type { ListEnvelope, PageMeta } from '../../types';
import type {
  BomDetailRecord,
  BomRecord,
  CompleteWorkOrderPayload,
  CreateBomPayload,
  ManufacturingItemLookupRecord,
  UpsertWorkOrderPayload,
  WorkOrderRecord,
} from './types';

export interface ListWorkOrdersParams {
  page?: number;
  size?: number;
  status?: string;
}

export async function listBoms(page = 1, size = 50): Promise<{
  items: BomRecord[];
  page: PageMeta;
}> {
  const query = new URLSearchParams({
    page: String(page),
    size: String(size),
  });
  const raw = await apiClient<ListEnvelope<BomRecord> | BomRecord[]>('/bill-of-materials', {
    query,
  });
  return unwrapListResponse(raw);
}

export async function getBom(id: string): Promise<BomDetailRecord> {
  return apiClient<BomDetailRecord>(`/bill-of-materials/${encodeURIComponent(id)}`);
}

export async function createBom(payload: CreateBomPayload): Promise<BomDetailRecord> {
  return apiClient<BomDetailRecord>('/bill-of-materials', {
    method: 'POST',
    body: JSON.stringify(payload),
    idempotencyKey: crypto.randomUUID(),
  });
}

export async function listWorkOrders(params: ListWorkOrdersParams = {}): Promise<{
  items: WorkOrderRecord[];
  page: PageMeta;
}> {
  const query = new URLSearchParams();
  query.set('page', String(params.page ?? 1));
  query.set('size', String(params.size ?? 50));
  if (params.status && params.status !== 'ALL') {
    query.set('status', params.status);
  }
  const raw = await apiClient<ListEnvelope<WorkOrderRecord> | WorkOrderRecord[]>('/work-orders', {
    query,
  });
  return unwrapListResponse(raw);
}

export async function createWorkOrder(payload: UpsertWorkOrderPayload): Promise<WorkOrderRecord> {
  return apiClient<WorkOrderRecord>('/work-orders', {
    method: 'POST',
    body: JSON.stringify(payload),
    idempotencyKey: crypto.randomUUID(),
  });
}

export async function updateWorkOrder(
  id: string,
  rowVersion: number,
  payload: UpsertWorkOrderPayload
): Promise<WorkOrderRecord> {
  return apiClient<WorkOrderRecord>(`/work-orders/${encodeURIComponent(id)}`, {
    method: 'PUT',
    body: JSON.stringify(payload),
    ifMatch: String(rowVersion),
  });
}

export async function deleteWorkOrder(id: string, rowVersion: number): Promise<void> {
  await apiClient<unknown>(`/work-orders/${encodeURIComponent(id)}`, {
    method: 'DELETE',
    ifMatch: String(rowVersion),
  });
}

export async function releaseWorkOrder(id: string, rowVersion: number): Promise<WorkOrderRecord> {
  return apiClient<WorkOrderRecord>(`/work-orders/${encodeURIComponent(id)}/release`, {
    method: 'POST',
    ifMatch: String(rowVersion),
  });
}

export async function completeWorkOrder(
  id: string,
  rowVersion: number,
  payload: CompleteWorkOrderPayload
): Promise<WorkOrderRecord> {
  return apiClient<WorkOrderRecord>(`/work-orders/${encodeURIComponent(id)}/complete`, {
    method: 'POST',
    ifMatch: String(rowVersion),
    body: JSON.stringify(payload),
  });
}

export async function listManufacturingItemLookups(): Promise<ManufacturingItemLookupRecord[]> {
  try {
    const query = new URLSearchParams({ page: '1', size: '200' });
    const raw = await apiClient<
      ListEnvelope<ManufacturingItemLookupRecord> | ManufacturingItemLookupRecord[]
    >('/items', { query });
    return unwrapListResponse(raw).items;
  } catch {
    return [];
  }
}

export interface WorkCenterRecord {
  id: string;
  code: string;
  name: string;
  capacityHoursPerDay: string;
  hourlyRate: string;
  isActive: boolean;
  rowVersion: number;
}

export interface RoutingStepRecord {
  id: string;
  bomId: string;
  stepNo: number;
  workCenterId: string;
  operationName: string;
  setupMinutes: string;
  runMinutesPerUnit: string;
  rowVersion: number;
}

export async function listWorkCenters(page = 1, size = 100): Promise<{
  items: WorkCenterRecord[];
  page: PageMeta;
}> {
  const query = new URLSearchParams({ page: String(page), size: String(size) });
  const raw = await apiClient<ListEnvelope<WorkCenterRecord> | WorkCenterRecord[]>(
    '/work-centers',
    { query }
  );
  return unwrapListResponse(raw);
}

export async function createWorkCenter(payload: {
  code: string;
  name: string;
  capacityHoursPerDay: string;
  hourlyRate: string;
}): Promise<WorkCenterRecord> {
  return apiClient<WorkCenterRecord>('/work-centers', {
    method: 'POST',
    idempotencyKey: crypto.randomUUID(),
    body: JSON.stringify(payload),
  });
}

export async function deleteWorkCenter(id: string): Promise<void> {
  await apiClient<unknown>(`/work-centers/${encodeURIComponent(id)}`, { method: 'DELETE' });
}

export async function listRoutings(bomId?: string): Promise<{
  items: RoutingStepRecord[];
  page: PageMeta;
}> {
  const query = new URLSearchParams({ page: '1', size: '100' });
  if (bomId && bomId !== 'ALL') {
    query.set('bomId', bomId);
  }
  const raw = await apiClient<ListEnvelope<RoutingStepRecord> | RoutingStepRecord[]>('/routings', {
    query,
  });
  return unwrapListResponse(raw);
}

export async function createRoutingStep(payload: {
  bomId: string;
  stepNo: number;
  workCenterId: string;
  operationName: string;
  setupMinutes: string;
  runMinutesPerUnit: string;
}): Promise<RoutingStepRecord> {
  return apiClient<RoutingStepRecord>('/routings', {
    method: 'POST',
    idempotencyKey: crypto.randomUUID(),
    body: JSON.stringify(payload),
  });
}

export async function deleteRoutingStep(id: string): Promise<void> {
  await apiClient<unknown>(`/routings/${encodeURIComponent(id)}`, { method: 'DELETE' });
}

// ============================================================
// Gelombang 4 — CO-PC Standard Product Cost Roll-Up
// ============================================================

export interface BomCostRollupMaterialLine {
  componentItemId: string;
  qtyPerUnit: string;
  unitCost: string;
  extendedCost: string;
}

export interface BomCostRollupRoutingLine {
  stepNo: number;
  operationName: string;
  workCenterCode: string;
  hourlyRate: string;
  setupMinutes: string;
  runMinutesPerUnit: string;
  costPerUnit: string;
}

export interface BomCostRollupResult {
  bomId: string;
  bomCode: string;
  lotSize: string;
  materialCostPerUnit: string;
  conversionCostPerUnit: string;
  totalStandardCostPerUnit: string;
  lotTotalCost: string;
  materialLines: BomCostRollupMaterialLine[];
  routingLines: BomCostRollupRoutingLine[];
}

export async function calculateBomCostRollup(
  bomId: string,
  payload: { lotSize: string; componentCosts?: Record<string, string> }
): Promise<BomCostRollupResult> {
  return apiClient<BomCostRollupResult>(
    `/bill-of-materials/${encodeURIComponent(bomId)}/cost-rollup`,
    {
      method: 'POST',
      body: JSON.stringify(payload),
    }
  );
}

// ============================================================
// Gelombang 5 — PP MRP Live & Capacity Leveling
// ============================================================

export interface MrpRequirementLine {
  lineNo: number;
  componentItemId: string;
  perUnitQty: string;
  requiredQty: string;
  availableQty: string;
  shortageQty: string;
  needsPurchase: boolean;
}

export interface MrpPlanResult {
  bomId: string;
  bomCode: string;
  targetQty: string;
  shortageItemsCount: number;
  requirements: MrpRequirementLine[];
}

export interface WorkCenterCapacityItem {
  workCenterId: string;
  code: string;
  name: string;
  horizonDays: number;
  capacityHoursPerDay: string;
  availableHours: string;
  requiredHours: string;
  utilizationPct: string;
  activeWorkOrders: number;
  overloaded: boolean;
  recommendation: string;
}

export interface CapacityLoadResponse {
  horizonDays: number;
  overloadedCount: number;
  data: WorkCenterCapacityItem[];
}

export async function runMrpPlan(payload: {
  bomId: string;
  targetQty: string;
  availableStock?: Record<string, string>;
}): Promise<MrpPlanResult> {
  return apiClient<MrpPlanResult>('/work-orders/mrp-plan', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export async function getWorkCenterCapacityLoad(horizonDays = 5): Promise<CapacityLoadResponse> {
  const query = new URLSearchParams({ horizonDays: String(horizonDays) });
  return apiClient<CapacityLoadResponse>('/work-centers/capacity-load', { query });
}
