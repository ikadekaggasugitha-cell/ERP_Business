// --- Masterdata (SVC-014) ---

export interface BusinessPartner {
  id: string;
  organizationId: string;
  code: string;
  name: string;
  partnerType: 'VENDOR' | 'CUSTOMER' | 'BOTH' | string;
  taxId?: string;
  email?: string;
  phone?: string;
  paymentTermsDays?: number;
  isActive: boolean;
  rowVersion?: number;
}

export interface UnitOfMeasure {
  id: string;
  code: string;
  name: string;
  category?: string;
  isActive: boolean;
}

// --- Supply Chain: Inventory, Procurement, Sales, Manufacturing (SVC-008..011) ---

export interface InventoryItem {
  id: string;
  organizationId?: string;
  code: string;
  name: string;
  itemType: string;
  baseUom: string;
  onHandQty?: string;
  availableQty?: string;
  reservedQty?: string;
  avgCost?: string;
  reorderPoint?: string;
  rowVersion?: number;
}

export interface Warehouse {
  id: string;
  organizationId: string;
  code: string;
  name: string;
  location?: string;
  isActive: boolean;
}

export interface StockMovement {
  id: string;
  itemId: string;
  warehouseId: string;
  movementType: 'RECEIPT' | 'ISSUE' | 'RESERVE' | 'TRANSFER' | 'ADJUSTMENT' | string;
  quantity: string;
  unitCost?: string;
  referenceDoc?: string;
  occurredAt: string;
}

export interface PurchaseRequisition {
  id: string;
  prNo: string;
  requesterId?: string;
  requiredDate: string;
  status: 'DRAFT' | 'SUBMITTED' | 'APPROVED' | 'REJECTED' | 'CONVERTED' | string;
  estimatedTotal: string;
  currencyCode: string;
  rowVersion?: number;
}

export interface PurchaseOrder {
  id: string;
  poNo: string;
  vendorId: string;
  vendorName?: string;
  purchaseRequisitionId?: string;
  orderDate: string;
  currencyCode: string;
  totalAmount: string;
  status: string;
  rowVersion?: number;
}

export interface GoodsReceipt {
  id: string;
  grnNo: string;
  purchaseOrderId: string;
  warehouseId: string;
  receivedDate: string;
  status: string;
  rowVersion?: number;
}

export interface SalesOrder {
  id: string;
  soNo: string;
  customerId: string;
  customerName?: string;
  orderDate: string;
  deliveryDate?: string;
  currencyCode: string;
  totalAmount: string;
  status: 'DRAFT' | 'CONFIRMED' | 'FULFILLED' | 'INVOICED' | 'CANCELLED' | string;
  rowVersion?: number;
}

export interface BillOfMaterials {
  id: string;
  code: string;
  finishedItemId: string;
  finishedItemName?: string;
  outputQuantity: string;
  uom: string;
  isActive: boolean;
  rowVersion?: number;
}

export interface WorkOrder {
  id: string;
  woNo: string;
  bomId: string;
  itemId: string;
  itemName?: string;
  plannedQty: string;
  completedQty: string;
  scheduledStart: string;
  scheduledEnd?: string;
  status: 'PLANNED' | 'RELEASED' | 'IN_PROGRESS' | 'COMPLETED' | 'CLOSED' | string;
  rowVersion?: number;
}
