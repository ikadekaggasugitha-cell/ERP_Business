import { useQuery } from '@tanstack/react-query';
import { apiClient, resolveApiBaseUrl } from '../../lib/api';
import { exportToCsv, exportToJson } from '../../lib/export';
import type {
  EnrichedTrialBalanceItem,
  GlBalanceSnapshotDto,
  InventoryPositionDto,
  SalesSummaryDto,
} from './reports-types';

export type FinancialStatementKind = 'income-statement' | 'balance-sheet' | 'cash-flow';

export interface FinancialStatementItem {
  accountCode: string;
  accountName: string;
  amount: string;
}

export interface FinancialStatementSection {
  code: string;
  name: string;
  items: FinancialStatementItem[];
  subtotal: string;
}

export interface FinancialStatementResponse {
  statementType: string;
  currency: string;
  asOfDate?: string;
  period?: string;
  sections: FinancialStatementSection[];
  totals: Record<string, string>;
  isBalanced?: boolean;
}

export const financialStatementKeys = {
  byKind: (orgId: string | undefined, kind: FinancialStatementKind) =>
    ['financial-statements', orgId, kind] as const,
};

export function useFinancialStatementQuery(
  orgId: string | undefined,
  kind: FinancialStatementKind,
  enabled: boolean
) {
  return useQuery<FinancialStatementResponse>({
    queryKey: financialStatementKeys.byKind(orgId, kind),
    queryFn: () => apiClient<FinancialStatementResponse>(`/financial-statements/${kind}`),
    enabled: Boolean(orgId) && enabled,
  });
}

export function buildFinancialStatementCsvUrl(kind: FinancialStatementKind): string {
  return `${resolveApiBaseUrl()}/financial-statements/${kind}?format=csv`;
}

export type ReportTab =
  | 'gl-snapshots'
  | 'sales-summaries'
  | 'inventory-positions'
  | 'trial-balance'
  | 'income-statement'
  | 'balance-sheet'
  | 'cash-flow';

export interface ActiveReportExportPayload {
  activeTab: ReportTab;
  glRows: GlBalanceSnapshotDto[];
  salesRows: SalesSummaryDto[];
  inventoryRows: InventoryPositionDto[];
  enrichedTbRows: EnrichedTrialBalanceItem[];
}

export function exportActiveReportCsv({
  activeTab,
  glRows,
  salesRows,
  inventoryRows,
  enrichedTbRows,
}: ActiveReportExportPayload) {
  if (activeTab === 'gl-snapshots') {
    exportToCsv(
      glRows,
      [
        { header: 'Account Code', accessor: (r) => r.accountCode },
        { header: 'Fiscal Period ID', accessor: (r) => r.fiscalPeriodId },
        { header: 'Closing Balance', accessor: (r) => r.closingBalance },
        { header: 'Refreshed At', accessor: (r) => r.refreshedAt },
      ],
      'gl-balance-snapshots.csv'
    );
    return;
  }
  if (activeTab === 'sales-summaries') {
    exportToCsv(
      salesRows,
      [
        { header: 'Year', accessor: (r) => r.periodYear },
        { header: 'Month', accessor: (r) => r.periodMonth },
        { header: 'Customer ID', accessor: (r) => r.customerId },
        { header: 'Order Count', accessor: (r) => r.orderCount },
        { header: 'Total Sales Amount', accessor: (r) => r.totalSalesAmount },
        { header: 'Refreshed At', accessor: (r) => r.refreshedAt },
      ],
      'sales-summaries.csv'
    );
    return;
  }
  if (activeTab === 'inventory-positions') {
    exportToCsv(
      inventoryRows,
      [
        { header: 'Warehouse Code', accessor: (r) => r.warehouseCode },
        { header: 'Item Code', accessor: (r) => r.itemCode },
        { header: 'On Hand Qty', accessor: (r) => r.onHandQty },
        { header: 'Available Qty', accessor: (r) => r.availableQty },
        { header: 'Refreshed At', accessor: (r) => r.refreshedAt },
      ],
      'inventory-positions.csv'
    );
    return;
  }
  exportToCsv(
    enrichedTbRows,
    [
      { header: 'Account Code', accessor: (r) => r.accountCode },
      { header: 'Account Name', accessor: (r) => r.accountName },
      { header: 'Opening Balance', accessor: (r) => r.openingBalance },
      { header: 'Period Debit', accessor: (r) => r.periodDebit },
      { header: 'Period Credit', accessor: (r) => r.periodCredit },
      { header: 'Closing Balance', accessor: (r) => r.closingBalance },
    ],
    'trial-balance-report.csv'
  );
}

export function exportActiveReportJson({
  activeTab,
  glRows,
  salesRows,
  inventoryRows,
  enrichedTbRows,
}: ActiveReportExportPayload) {
  if (activeTab === 'gl-snapshots') {
    exportToJson(glRows, 'gl-balance-snapshots.json');
    return;
  }
  if (activeTab === 'sales-summaries') {
    exportToJson(salesRows, 'sales-summaries.json');
    return;
  }
  if (activeTab === 'inventory-positions') {
    exportToJson(inventoryRows, 'inventory-positions.json');
    return;
  }
  exportToJson(enrichedTbRows, 'trial-balance-report.json');
}
