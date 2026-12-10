import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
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
  | 'cash-flow'
  | 'profitability'
  | 'parallel-ledgers';

export interface MarginRowDto {
  id: string;
  periodYear: number;
  periodMonth: number;
  profitCenterCode: string;
  customerId?: string;
  itemCode: string;
  revenueAmount: string;
  cogsAmount: string;
  freightCost: string;
  grossMargin: string;
  marginPct: string;
  refreshedAt: string;
}

export interface MarginSummaryDto {
  totalRevenue: string;
  totalCogs: string;
  totalFreight: string;
  totalGrossMargin: string;
  avgMarginPct: string;
}

export interface ProfitabilityResponse {
  data: MarginRowDto[];
  summary: MarginSummaryDto;
  source: 'projection' | 'derived' | string;
}

export function useProfitabilityQuery(
  orgId: string | undefined,
  filters: { year?: string; month?: string; profitCenterCode?: string },
  enabled: boolean
) {
  return useQuery<ProfitabilityResponse>({
    queryKey: ['profitability-analysis', orgId, filters.year ?? '', filters.month ?? '', filters.profitCenterCode ?? ''],
    queryFn: () => {
      const q = new URLSearchParams({ page: '1', size: '100' });
      if (filters.year && filters.year !== 'ALL') q.set('year', filters.year);
      if (filters.month && filters.month !== 'ALL') q.set('month', filters.month);
      if (filters.profitCenterCode && filters.profitCenterCode.trim() !== '') {
        q.set('profitCenterCode', filters.profitCenterCode.trim());
      }
      return apiClient<ProfitabilityResponse>('/profitability-analysis', { query: q });
    },
    enabled: Boolean(orgId) && enabled,
    retry: false,
  });
}

// ============================================================
// Gelombang 5 — FI Parallel Ledgers & CO-PA Materialize
// ============================================================

export interface ParallelLedgerRowDto {
  accountId: string;
  baseClosing: string;
  compareClosing: string;
  variance: string;
  hasAdjustment: boolean;
}

export interface ParallelLedgerCompareResponse {
  baseLedgerId: string;
  compareLedgerId: string;
  fiscalPeriodId: string;
  rows: ParallelLedgerRowDto[];
  summary: {
    totalBase: string;
    totalCompare: string;
    totalVariance: string;
  };
}

export function useParallelLedgersCompareQuery(
  orgId: string | undefined,
  baseLedgerId: string,
  compareLedgerId: string,
  fiscalPeriodId: string,
  enabled: boolean
) {
  return useQuery<ParallelLedgerCompareResponse>({
    queryKey: ['parallel-ledgers-compare', orgId, baseLedgerId, compareLedgerId, fiscalPeriodId],
    queryFn: () =>
      apiClient<ParallelLedgerCompareResponse>('/parallel-ledgers/compare', {
        query: new URLSearchParams({ baseLedgerId, compareLedgerId, fiscalPeriodId }),
      }),
    enabled: Boolean(orgId && baseLedgerId && compareLedgerId && fiscalPeriodId) && enabled,
    retry: false,
  });
}

export function useRefreshProfitabilityMutation() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () =>
      apiClient<{ materializedRows: number; summary: MarginSummaryDto }>(
        '/profitability-analysis/refresh',
        { method: 'POST' }
      ),
    onSuccess: () => void qc.invalidateQueries({ queryKey: ['profitability-analysis'] }),
  });
}

export interface ActiveReportExportPayload {
  activeTab: ReportTab;
  glRows: GlBalanceSnapshotDto[];
  salesRows: SalesSummaryDto[];
  inventoryRows: InventoryPositionDto[];
  enrichedTbRows: EnrichedTrialBalanceItem[];
  marginRows?: MarginRowDto[];
}

export function exportActiveReportCsv({
  activeTab,
  glRows,
  salesRows,
  inventoryRows,
  enrichedTbRows,
  marginRows = [],
}: ActiveReportExportPayload) {
  if (activeTab === 'profitability') {
    exportToCsv(
      marginRows,
      [
        { header: 'Year', accessor: (r) => r.periodYear },
        { header: 'Month', accessor: (r) => r.periodMonth },
        { header: 'Profit Center', accessor: (r) => r.profitCenterCode },
        { header: 'Item Code', accessor: (r) => r.itemCode },
        { header: 'Revenue', accessor: (r) => r.revenueAmount },
        { header: 'COGS', accessor: (r) => r.cogsAmount },
        { header: 'Freight Cost', accessor: (r) => r.freightCost },
        { header: 'Gross Margin', accessor: (r) => r.grossMargin },
        { header: 'Margin %', accessor: (r) => r.marginPct },
      ],
      'profitability-analysis.csv'
    );
    return;
  }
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
  marginRows = [],
}: ActiveReportExportPayload) {
  if (activeTab === 'profitability') {
    exportToJson(marginRows, 'profitability-analysis.json');
    return;
  }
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
