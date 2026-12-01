// --- Platform, Governance, Workflow, Audit & Reporting (SVC-015..019) ---

export interface WorkflowApprovalTask {
  id: string;
  organizationId: string;
  documentType: string;
  documentId: string;
  documentNo: string;
  requesterName?: string;
  requestedAt: string;
  amount?: string;
  currencyCode?: string;
  currentStep: number;
  totalSteps: number;
  status: 'PENDING' | 'APPROVED' | 'REJECTED' | 'CANCELLED' | string;
  decisionComment?: string;
  rowVersion?: number;
}

export interface AuditEvent {
  id: string;
  occurredAt: string;
  organizationId: string;
  actorId?: string;
  actorName?: string;
  action: string;
  entityType: string;
  entityId?: string;
  correlationId: string;
  reason?: string;
  beforeValue?: Record<string, unknown> | null;
  afterValue?: Record<string, unknown> | null;
}

export interface FinancialReportSummary {
  reportType: 'TRIAL_BALANCE' | 'INCOME_STATEMENT' | 'BALANCE_SHEET' | 'CASH_FLOW' | string;
  organizationId: string;
  fiscalPeriodId: string;
  currencyCode: string;
  generatedAt: string;
  rows: Array<{
    accountCode: string;
    accountName: string;
    accountType?: string;
    openingBalance?: string;
    debitTotal?: string;
    creditTotal?: string;
    closingBalance: string;
  }>;
}
