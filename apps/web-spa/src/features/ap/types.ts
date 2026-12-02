export interface VendorInvoiceLineDto {
  id?: string;
  lineNo: number;
  accountId: string;
  itemId?: string | null;
  quantity?: string | null;
  unitPrice?: string | null;
  amount: string;
  description: string;
}

export interface VendorInvoiceDto {
  id: string;
  invoiceNo: string;
  vendorId: string;
  invoiceDate: string;
  dueDate: string;
  currencyCode: string;
  totalAmount: string;
  outstandingAmount: string;
  status: string;
  rowVersion: number;
  goodsReceiptRef?: string | null;
  lines?: VendorInvoiceLineDto[];
}

export interface CreateVendorInvoiceInput {
  invoiceNo: string;
  vendorId: string;
  invoiceDate: string;
  dueDate: string;
  currencyCode: string;
  totalAmount: string;
  goodsReceiptRef?: string;
  lines: Array<{
    lineNo: number;
    accountId: string;
    amount: string;
    description: string;
  }>;
}

export interface UpdateVendorInvoiceInput {
  vendorId: string;
  dueDate: string;
  currencyCode: string;
  totalAmount: string;
  goodsReceiptRef?: string;
  lines: Array<{
    lineNo: number;
    accountId: string;
    amount: string;
    description: string;
  }>;
}

export type {
  AccountLookupDto as CoaAccountLookupDto,
  CurrencyLookupDto,
  PartyLookupDto,
} from '@/lib/lookups';
