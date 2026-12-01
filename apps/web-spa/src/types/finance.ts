// --- GL & Accounting (SVC-001 GL, SVC-002 CoA) ---

export interface JournalLine {
  id?: string;
  journalEntryId?: string;
  lineNo: number;
  accountId: string;
  accountCode?: string;
  accountName?: string;
  debitAmount: string;
  creditAmount: string;
  functionalAmount: string;
  presentationAmount?: string;
  description?: string;
}

export interface JournalEntry {
  id: string;
  journalNo: string;
  financialOrgId: string;
  financialOrganizationId?: string;
  ledgerId?: string;
  fiscalPeriodId?: string;
  postingDate: string;
  journalSource: 'MANUAL' | 'SUB_LEDGER' | 'RECURRING' | 'REVALUATION' | string;
  currencyCode: string;
  exchangeRate: string;
  sourceDocumentRef?: string;
  status: 'DRAFT' | 'POSTED' | 'REVERSED' | 'Draft' | 'Posted' | 'Reversed';
  totalDebit: string;
  totalCredit: string;
  linesCount: number;
  rowVersion?: number;
  lines?: JournalLine[];
  createdAt?: string;
  updatedAt?: string;
}

export interface GlBalanceSnapshotRow {
  id: string;
  fiscalPeriodId: string;
  accountCode: string;
  closingBalance: string;
  refreshedAt: string;
}

export interface CoaAccount {
  id: string;
  organizationId: string;
  code: string;
  name: string;
  accountType: 'ASSET' | 'LIABILITY' | 'EQUITY' | 'REVENUE' | 'EXPENSE' | string;
  normalBalance: 'DEBIT' | 'CREDIT';
  parentAccountId?: string | null;
  isPostable: boolean;
  isActive: boolean;
  currencyCode?: string;
  rowVersion?: number;
}

export interface FiscalPeriod {
  id: string;
  organizationId: string;
  code: string;
  name: string;
  startDate: string;
  endDate: string;
  status: 'OPEN' | 'SOFT_CLOSED' | 'HARD_CLOSED' | string;
  rowVersion?: number;
}

export interface LedgerDefinition {
  id: string;
  organizationId: string;
  code: string;
  name: string;
  functionalCurrency: string;
  isPrimary: boolean;
  isActive: boolean;
  rowVersion?: number;
}

// --- AP & AR (SVC-003, SVC-004) ---

export interface ApInvoiceLine {
  id?: string;
  lineNo: number;
  description: string;
  accountId: string;
  quantity: string;
  unitPrice: string;
  taxCode?: string;
  taxAmount?: string;
  lineTotal: string;
}

export interface ApInvoice {
  id: string;
  invoiceNo: string;
  vendorId: string;
  vendorName?: string;
  invoiceDate: string;
  dueDate: string;
  currencyCode: string;
  totalAmount: string;
  outstandingAmount: string;
  status: string;
  rowVersion?: number;
  lines?: ApInvoiceLine[];
}

export interface ArInvoiceLine {
  id?: string;
  lineNo: number;
  description: string;
  accountId: string;
  quantity: string;
  unitPrice: string;
  taxCode?: string;
  taxAmount?: string;
  lineTotal: string;
}

export interface ArInvoice {
  id: string;
  invoiceNo: string;
  customerId: string;
  customerName?: string;
  invoiceDate: string;
  dueDate: string;
  currencyCode: string;
  totalAmount: string;
  outstandingAmount: string;
  status: string;
  rowVersion?: number;
  lines?: ArInvoiceLine[];
}

// --- Tax (SVC-005) ---

export interface TaxCodeItem {
  id: string;
  code: string;
  name: string;
  rate: string;
  taxType: 'PPN' | 'PPH21' | 'PPH23' | 'PPH4_2' | 'WITHHOLDING' | string;
  isInclusive?: boolean;
  isActive: boolean;
  rowVersion?: number;
}

export interface TaxInvoice {
  id: string;
  organizationId: string;
  taxInvoiceNo: string;
  nsfp?: string;
  counterpartyTaxId?: string;
  counterpartyName?: string;
  sourceDocType: string;
  sourceDocId: string;
  taxDate: string;
  taxBaseAmount: string;
  taxAmount: string;
  status: 'DRAFT' | 'ISSUED' | 'REPORTED' | 'VOIDED' | string;
  rowVersion?: number;
}

// --- Treasury & Cashbank (SVC-006) ---

export interface BankAccount {
  id: string;
  organizationId?: string;
  code: string;
  bankName: string;
  accountNo: string;
  currencyCode: string;
  glAccountId: string;
  balance?: string;
  isActive?: boolean;
  rowVersion?: number;
}

export interface CashbankTransaction {
  id: string;
  organizationId: string;
  transactionNo: string;
  bankAccountId: string;
  direction: 'INFLOW' | 'OUTFLOW' | 'TRANSFER';
  transactionDate: string;
  currencyCode: string;
  amount: string;
  counterpartyName?: string;
  referenceNo?: string;
  status: 'DRAFT' | 'SETTLED' | 'RECONCILED' | 'VOIDED' | string;
  rowVersion?: number;
}

export interface BankReconciliation {
  id: string;
  bankAccountId: string;
  statementDate: string;
  statementClosingBalance: string;
  ledgerClosingBalance: string;
  unreconciledDiff: string;
  status: 'OPEN' | 'MATCHED' | 'CLOSED' | string;
  rowVersion?: number;
}

// --- Currency & FX (SVC-007) ---

export interface CurrencyItem {
  id: string;
  code: string;
  numericCode?: string;
  name: string;
  precision: number;
  isActive: boolean;
  rowVersion?: number;
}

export interface ExchangeRateItem {
  id: string;
  fromCurrency: string;
  toCurrency: string;
  rateTypeCode?: string;
  rate: string;
  validFrom: string;
  validTo?: string;
  rowVersion?: number;
}
