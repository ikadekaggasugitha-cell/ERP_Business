export interface CustomerInvoiceLineDto {
  id?: string;
  lineNo: number;
  accountId: string;
  itemId?: string | null;
  quantity?: string | null;
  unitPrice?: string | null;
  amount: string;
  description: string;
}

export interface CustomerInvoiceDto {
  id: string;
  invoiceNo: string;
  customerId: string;
  invoiceDate: string;
  dueDate: string;
  currencyCode: string;
  totalAmount: string;
  outstandingAmount: string;
  status: string;
  rowVersion: number;
  lines?: CustomerInvoiceLineDto[];
}

export interface CreateCustomerInvoiceInput {
  invoiceNo: string;
  customerId: string;
  invoiceDate: string;
  dueDate: string;
  currencyCode: string;
  totalAmount: string;
  taxAmount?: string;
  salesOrderRef?: string;
  lines: Array<{
    lineNo: number;
    accountId: string;
    amount: string;
    description: string;
  }>;
}

export type {
  AccountLookupDto as ArAccountLookupDto,
  CurrencyLookupDto as ArCurrencyLookupDto,
  PartyLookupDto as ArPartyLookupDto,
} from '@/lib/lookups';
