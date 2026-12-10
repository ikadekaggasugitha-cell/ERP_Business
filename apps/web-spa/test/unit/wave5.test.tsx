import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { I18nextProvider } from 'react-i18next';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { RfScannerTab } from '../../src/features/inventory/RfScannerTab';
import { MrpCapacityTab } from '../../src/features/manufacturing/MrpCapacityTab';
import { ContractsVendorScoreTab } from '../../src/features/procurement/ContractsVendorScoreTab';
import { ProjectAvcTab } from '../../src/features/project/ProjectAvcTab';
import { MarginAnalysisTab } from '../../src/features/reports/MarginAnalysisTab';
import { ParallelLedgersTab } from '../../src/features/reports/ParallelLedgersTab';
import { SalesReturnsAatpTab } from '../../src/features/sales/SalesReturnsAatpTab';
import * as apiModule from '../../src/lib/api';
import i18n from '../../src/lib/i18n';

function wrapQuery(ui: React.ReactNode) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false, gcTime: 0 } },
  });
  return render(
    <QueryClientProvider client={client}>
      <I18nextProvider i18n={i18n}>{ui}</I18nextProvider>
    </QueryClientProvider>
  );
}

describe('Gelombang 5 — Paket Terfokus S/4HANA UI (MRP, Capacity, Contracts, RMA/aATP, RF Scanner, AVC, Parallel Ledgers)', () => {
  let apiSpy: { mockRestore: () => void } | undefined;

  afterEach(() => {
    apiSpy?.mockRestore();
    apiSpy = undefined;
  });

  it('MrpCapacityTab renders work center load and executes MRP Live calculation', async () => {
    const user = userEvent.setup();
    const spy = vi.spyOn(apiModule, 'apiClient').mockImplementation(async (ep, opts) => {
      if (ep === '/work-centers/capacity-load') {
        return {
          horizonDays: 5,
          overloadedCount: 1,
          data: [
            {
              workCenterId: 'wc-1',
              code: 'WC-CNC-01',
              name: 'CNC Mill',
              horizonDays: 5,
              capacityHoursPerDay: '8.00',
              availableHours: '40.00',
              requiredHours: '48.00',
              utilizationPct: '120.00',
              activeWorkOrders: 3,
              overloaded: true,
              recommendation: 'Shift excess load to next window',
            },
          ],
        } as never;
      }
      if (ep === '/work-orders/mrp-plan' && opts?.method === 'POST') {
        return {
          bomId: 'bom-1',
          bomCode: 'BOM-FG-1',
          targetQty: '25',
          shortageItemsCount: 1,
          requirements: [{ lineNo: 1, componentItemId: 'raw-1', perUnitQty: '2', requiredQty: '50', availableQty: '10', shortageQty: '40', needsPurchase: true }],
        } as never;
      }
      return {} as never;
    });
    apiSpy = spy;

    wrapQuery(
      <MrpCapacityTab
        activeOrgId="org-1"
        isActive
        locale="id"
        boms={[{ id: 'bom-1', code: 'BOM-FG-1', productItemId: 'fg-1', version: 1, isActive: true, rowVersion: 1 }]}
        formatItem={(id) => id}
      />
    );

    await waitFor(() => expect(screen.getByText('WC-CNC-01')).toBeInTheDocument());
    expect(screen.getByText('Overloaded')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: /Jalankan MRP Live/i }));
    await waitFor(() => expect(screen.getByText(/Shortages: 1/)).toBeInTheDocument());
  });

  it('ContractsVendorScoreTab renders outline agreements & supplier grade badges', async () => {
    const spy = vi.spyOn(apiModule, 'apiClient').mockImplementation(async (ep) => {
      if (ep === '/outline-agreements') {
        return {
          data: [{ id: 'oa-1', agreementNo: 'OA-2026-01', vendorId: 'ven-1', agreementType: 'Contract', validFrom: '2026-01-01', validTo: '2026-12-31', targetValue: '10000000.0000', consumedValue: '2500000.0000', remainingValue: '7500000.0000', currencyCode: 'IDR', status: 'Active', rowVersion: 1 }],
          page: { number: 1, size: 50, totalElements: 1, totalPages: 1 },
        } as never;
      }
      if (ep === '/supplier-evaluations') {
        return {
          data: [{ id: 'ev-1', vendorId: 'ven-1', evalPeriod: '2026-Q4', otdScore: '92.00', qualityScore: '88.00', priceScore: '85.00', overallScore: '88.85', grade: 'A', rowVersion: 1 }],
          page: { number: 1, size: 50, totalElements: 1, totalPages: 1 },
        } as never;
      }
      return {} as never;
    });
    apiSpy = spy;

    wrapQuery(
      <ContractsVendorScoreTab
        activeOrgId="org-1"
        isActive
        canWrite
        defaultCurrency="IDR"
        locale="id"
        vendorOptions={[{ value: 'ven-1', label: 'PT Supplier Jaya' }]}
        formatVendor={() => 'PT Supplier Jaya'}
      />
    );

    await waitFor(() => expect(screen.getByText('OA-2026-01')).toBeInTheDocument());
    expect(screen.getByText('Grade A')).toBeInTheDocument();
  });

  it('SalesReturnsAatpTab runs aATP check and lists RMA / Credit Memos', async () => {
    const user = userEvent.setup();
    const spy = vi.spyOn(apiModule, 'apiClient').mockImplementation(async (ep, opts) => {
      if (ep === '/sales-returns') {
        return {
          data: [{ id: 'sr-1', organizationId: 'org-1', rmaNo: 'RMA-2612-01', customerId: 'cust-1', returnType: 'CreditMemo', reason: 'Damaged', taxInvoiceNo: '010.000-26.00001', totalAmount: '500000.0000', currencyCode: 'IDR', status: 'Draft', createdBy: 'u-1', rowVersion: 1 }],
          page: { number: 1, size: 50, totalElements: 1, totalPages: 1 },
        } as never;
      }
      if (ep === '/sales-orders/aatp-check' && opts?.method === 'POST') {
        return {
          evaluatedOrders: 1,
          backorderOrders: 1,
          data: [{ salesOrderId: 'so-1', soNo: 'SO-2612-01', orderDate: '2026-12-10', orderStatus: 'Confirmed', atpStatus: 'PartialATP', requestedQty: '10.0000', allocatedQty: '6.0000', backorderQty: '4.0000' }],
        } as never;
      }
      return {} as never;
    });
    apiSpy = spy;

    wrapQuery(
      <SalesReturnsAatpTab
        activeOrgId="org-1"
        isActive
        canWrite
        locale="id"
        defaultCurrency="IDR"
        orders={[]}
        customerOptions={[{ value: 'cust-1', label: 'PT Pembeli' }]}
        formatCustomer={() => 'PT Pembeli'}
        onMutated={vi.fn()}
      />
    );

    await waitFor(() => expect(screen.getByText('RMA-2612-01')).toBeInTheDocument());
    await user.click(screen.getByRole('button', { name: /Simulasi aATP/i }));
    await waitFor(() => expect(screen.getByText('PartialATP')).toBeInTheDocument());
  });

  it('RfScannerTab scans SKU barcode and posts stock movement in Picking mode', async () => {
    const user = userEvent.setup();
    const onPosted = vi.fn();
    const spy = vi.spyOn(apiModule, 'apiClient').mockResolvedValue({ id: 'mv-1' } as never);
    apiSpy = spy;

    wrapQuery(
      <RfScannerTab
        canWrite
        locale="id"
        defaultWarehouseId="wh-1"
        warehouseSelectOptions={[{ value: 'wh-1', label: 'WH-01 Main' }]}
        itemComboboxOptions={[{ value: 'item-1', label: 'SKU-STEEL — Steel Plate' }]}
        onPosted={onPosted}
      />
    );

    await user.click(screen.getByRole('button', { name: 'Picking' }));
    await user.type(screen.getByLabelText(/Scan Barcode/i), 'SKU-STEEL');
    await user.click(screen.getByRole('button', { name: /Konfirmasi Scan \(Picking\)/i }));

    await waitFor(() => {
      expect(spy).toHaveBeenCalledWith(
        '/stock-movements',
        expect.objectContaining({ method: 'POST' })
      );
      expect(onPosted).toHaveBeenCalled();
    });
  });

  it('ProjectAvcTab runs Budget Availability Control and shows BLOCKED verdict', async () => {
    const user = userEvent.setup();
    const spy = vi.spyOn(apiModule, 'apiClient').mockImplementation(async (ep, opts) => {
      if (ep === '/projects/prj-1/budget-check' && opts?.method === 'POST') {
        return {
          projectId: 'prj-1',
          budgetTotal: '10000000.0000',
          actualSpent: '8000000.0000',
          availableBudget: '2000000.0000',
          requestedAmount: '5000000.0000',
          projectedSpent: '13000000.0000',
          utilizationPct: '130.00',
          controlStatus: 'BLOCKED',
        } as never;
      }
      return [] as never;
    });
    apiSpy = spy;

    wrapQuery(
      <ProjectAvcTab
        orgId="org-1"
        isActive
        currency="IDR"
        locale="id"
        projects={[{ id: 'prj-1', code: 'PRJ-01', name: 'Factory Expansion', projectType: 'CapEx', currencyCode: 'IDR', status: 'Active', rowVersion: 1 }]}
      />
    );

    await user.click(screen.getByRole('button', { name: /Cek Ketersediaan \(AVC\)/i }));
    await waitFor(() => expect(screen.getByText('BLOCKED')).toBeInTheDocument());
  });

  it('ParallelLedgersTab and MarginAnalysisTab Materialize button render accurately', async () => {
    const user = userEvent.setup();
    const onRefresh = vi.fn();

    wrapQuery(
      <div>
        <ParallelLedgersTab
          canReadGl
          ledgers={[
            { id: 'l-1', code: 'PSAK', ledgerType: 'Primary', currencyCode: 'IDR' },
            { id: 'l-2', code: 'IFRS', ledgerType: 'Secondary', currencyCode: 'IDR' },
          ]}
          periods={[{ id: 'p-1', periodNo: 12, startDate: '2026-12-01', endDate: '2026-12-31', status: 'OPEN' }]}
          accountsById={new Map([['acc-1', { id: 'acc-1', code: '1110', name: 'Kas Besar', accountType: 'Asset' }]])}
          baseLedgerId="l-1"
          onSelectBaseLedgerId={vi.fn()}
          compareLedgerId="l-2"
          onSelectCompareLedgerId={vi.fn()}
          periodId="p-1"
          onSelectPeriodId={vi.fn()}
          data={{
            baseLedgerId: 'l-1',
            compareLedgerId: 'l-2',
            fiscalPeriodId: 'p-1',
            rows: [{ accountId: 'acc-1', baseClosing: '1000.0000', compareClosing: '1250.0000', variance: '250.0000', hasAdjustment: true }],
            summary: { totalBase: '1000.0000', totalCompare: '1250.0000', totalVariance: '250.0000' },
          }}
          isLoading={false}
          error={null}
          onRetry={vi.fn()}
          baseCurrency="IDR"
          locale="id"
          isId
        />
        <MarginAnalysisTab
          canReadReporting
          isLoading={false}
          error={null}
          onRetry={vi.fn()}
          yearFilter="ALL"
          onYearFilterChange={vi.fn()}
          monthFilter="ALL"
          onMonthFilterChange={vi.fn()}
          profitCenterFilter=""
          onProfitCenterFilterChange={vi.fn()}
          baseCurrency="IDR"
          locale="id"
          isId
          onRefreshProjection={onRefresh}
        />
      </div>
    );

    expect(screen.getByText('1110 · Kas Besar')).toBeInTheDocument();
    expect(screen.getByText('Adjustment')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: /Materialisasi CO-PA/i }));
    expect(onRefresh).toHaveBeenCalled();
  });
});
