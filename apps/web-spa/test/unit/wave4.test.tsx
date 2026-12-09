import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { I18nextProvider } from 'react-i18next';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { InternalOrdersTab } from '../../src/features/dimension/InternalOrdersTab';
import { EwmBinsBatchesTab } from '../../src/features/inventory/EwmBinsBatchesTab';
import { QualityInspectionTab } from '../../src/features/inventory/QualityInspectionTab';
import { BomsTab } from '../../src/features/manufacturing/BomsTab';
import { MarginAnalysisTab } from '../../src/features/reports/MarginAnalysisTab';
import { FreightOrdersTab } from '../../src/features/sales/FreightOrdersTab';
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

describe('Gelombang 4 — Ekspansi Enterprise S/4HANA (EWM, QM, TM, CO-IO, CO-PC, CO-PA)', () => {
  let apiSpy: { mockRestore: () => void } | undefined;

  afterEach(() => {
    apiSpy?.mockRestore();
    apiSpy = undefined;
  });

  it('EwmBinsBatchesTab renders storage bins, batches, and simulates FEFO pick plan', async () => {
    const user = userEvent.setup();
    const spy = vi.spyOn(apiModule, 'apiClient').mockImplementation(async (ep, opts) => {
      if (ep === '/storage-bins') {
        return {
          data: [
            { id: 'bin-1', warehouseId: 'wh-1', code: 'BIN-A01-01', zone: 'Pick', aisle: 'A1', rack: 'R1', maxCapacity: '500.0000', isActive: true, rowVersion: 1 },
          ],
          page: { number: 1, size: 50, totalElements: 1, totalPages: 1 },
        } as never;
      }
      if (ep === '/stock-batches') {
        return {
          data: [
            { id: 'b-1', warehouseId: 'wh-1', storageBinId: 'bin-1', itemId: 'item-1', batchNo: 'BATCH-DEC-01', expiryDate: '2026-12-31', onHandQty: '100.0000', quarantineQty: '0.0000', status: 'Unrestricted', rowVersion: 1 },
          ],
          page: { number: 1, size: 50, totalElements: 1, totalPages: 1 },
        } as never;
      }
      if (ep === '/stock-batches/pick-plan' && opts?.method === 'POST') {
        return {
          strategy: 'FEFO',
          requiredQty: '50.0000',
          allocatedQty: '50.0000',
          shortageQty: '0.0000',
          lines: [{ batchId: 'b-1', batchNo: 'BATCH-DEC-01', availableQty: '100.0000', pickQty: '50.0000', expiryDate: '2026-12-31' }],
        } as never;
      }
      return {} as never;
    });
    apiSpy = spy;

    wrapQuery(
      <EwmBinsBatchesTab
        activeOrgId="org-1"
        isActive
        canWrite
        locale="id"
        defaultWarehouseId="wh-1"
        warehouseSelectOptions={[{ value: 'ALL', label: 'All' }, { value: 'wh-1', label: 'WH-01 Main' }]}
        itemComboboxOptions={[{ value: 'item-1', label: 'SKU-01 Steel Plate' }]}
        formatWarehouseLabel={() => 'WH-01 Main'}
        formatItemLabel={() => 'SKU-01 Steel Plate'}
      />
    );

    await waitFor(() => expect(screen.getByText('BIN-A01-01')).toBeInTheDocument());
    expect(screen.getByText('BATCH-DEC-01')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: /Simulasi Pick FEFO/i }));
    await user.click(screen.getByRole('button', { name: /Hitung Rute Pick/i }));

    await waitFor(() => expect(spy).toHaveBeenCalledWith('/stock-batches/pick-plan', expect.objectContaining({ method: 'POST' })));
    await waitFor(() => expect(screen.getAllByText(/BATCH-DEC-01/).length).toBeGreaterThanOrEqual(2));
  });

  it('QualityInspectionTab renders QM plans/lots and submits Usage Decision', async () => {
    const user = userEvent.setup();
    const spy = vi.spyOn(apiModule, 'apiClient').mockImplementation(async (ep, opts) => {
      if (ep === '/inspection-plans') {
        return {
          data: [{ id: 'qp-1', code: 'QP-INB-01', itemId: 'item-1', inspectionStage: 'Inbound', checkCriteria: 'Visual OK', sampleSizePct: '10.00', isActive: true, rowVersion: 1 }],
          page: { number: 1, size: 50, totalElements: 1, totalPages: 1 },
        } as never;
      }
      if (ep === '/inspection-lots') {
        return {
          data: [{ id: 'lot-1', lotNo: 'ILOT-2612-01', warehouseId: 'wh-1', itemId: 'item-1', inspectedQty: '100.0000', passedQty: '0.0000', rejectedQty: '0.0000', status: 'Open', usageDecision: 'Pending', rowVersion: 1 }],
          page: { number: 1, size: 50, totalElements: 1, totalPages: 1 },
        } as never;
      }
      if (ep === '/inspection-lots/lot-1/usage-decision' && opts?.method === 'POST') {
        return { id: 'lot-1', lotNo: 'ILOT-2612-01', status: 'Passed', usageDecision: 'ReleaseUnrestricted', rowVersion: 2 } as never;
      }
      return {} as never;
    });
    apiSpy = spy;

    wrapQuery(
      <QualityInspectionTab
        activeOrgId="org-1"
        isActive
        canWrite
        locale="en"
        defaultWarehouseId="wh-1"
        warehouseSelectOptions={[{ value: 'wh-1', label: 'WH-01' }]}
        itemComboboxOptions={[{ value: 'item-1', label: 'SKU-01' }]}
        formatWarehouseLabel={() => 'WH-01'}
        formatItemLabel={() => 'SKU-01'}
      />
    );

    await waitFor(() => expect(screen.getByText('QP-INB-01')).toBeInTheDocument());
    expect(screen.getByText('ILOT-2612-01')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'UD' }));
    await user.click(screen.getByRole('button', { name: /Confirm UD/i }));

    await waitFor(() =>
      expect(spy).toHaveBeenCalledWith('/inspection-lots/lot-1/usage-decision', expect.objectContaining({ method: 'POST' }))
    );
  });

  it('FreightOrdersTab lists freight orders and dispatches a Planned order', async () => {
    const user = userEvent.setup();
    const onMutated = vi.fn();
    const spy = vi.spyOn(apiModule, 'apiClient').mockImplementation(async (ep, opts) => {
      if (ep === '/freight-orders') {
        return {
          data: [{ id: 'fo-1', organizationId: 'org-1', freightNo: 'FO-2612-01', carrierName: 'JNE Cargo', destinationAddress: 'Jakarta Utara', dispatchDate: '2026-12-09', freightCost: '350000.0000', currencyCode: 'IDR', status: 'Planned', rowVersion: 1 }],
          page: { number: 1, size: 50, totalElements: 1, totalPages: 1 },
        } as never;
      }
      if (ep === '/freight-orders/fo-1/dispatch' && opts?.method === 'POST') {
        return { id: 'fo-1', status: 'Dispatched', rowVersion: 2 } as never;
      }
      return {} as never;
    });
    apiSpy = spy;

    wrapQuery(
      <FreightOrdersTab
        activeOrgId="org-1"
        isActive
        canWrite
        locale="id"
        defaultCurrency="IDR"
        defaultWarehouseId="wh-1"
        deliveries={[]}
        warehouseOptions={[{ value: 'wh-1', label: 'WH-01' }]}
        onMutated={onMutated}
      />
    );

    await waitFor(() => expect(screen.getByText('FO-2612-01')).toBeInTheDocument());
    await user.click(screen.getByRole('button', { name: /Dispatch/i }));

    await waitFor(() => {
      expect(spy).toHaveBeenCalledWith('/freight-orders/fo-1/dispatch', expect.objectContaining({ method: 'POST' }));
      expect(onMutated).toHaveBeenCalled();
    });
  });

  it('InternalOrdersTab renders budget vs actual utilization and settles an order', async () => {
    const user = userEvent.setup();
    const spy = vi.spyOn(apiModule, 'apiClient').mockImplementation(async (ep, opts) => {
      if (ep === '/internal-orders') {
        return {
          data: [{ id: 'io-1', organizationId: 'org-1', orderNo: 'IO-EVT-01', name: 'Expo Manufacturing', orderType: 'Event', budgetAmount: '50000000.0000', actualAmount: '12500000.0000', utilizationPct: '25.00', status: 'Released', rowVersion: 1 }],
          page: { number: 1, size: 100, totalElements: 1, totalPages: 1 },
        } as never;
      }
      if (ep === '/internal-orders/io-1/settle' && opts?.method === 'POST') {
        return { id: 'io-1', status: 'Settled', rowVersion: 2 } as never;
      }
      return {} as never;
    });
    apiSpy = spy;

    wrapQuery(
      <InternalOrdersTab
        orgId="org-1"
        isActive
        canWrite
        currencyCode="IDR"
        locale="id"
        costCenters={[]}
      />
    );

    await waitFor(() => expect(screen.getByText('IO-EVT-01')).toBeInTheDocument());
    expect(screen.getByText('25.00%')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: /Settle/i }));
    await waitFor(() =>
      expect(spy).toHaveBeenCalledWith('/internal-orders/io-1/settle', expect.objectContaining({ method: 'POST' }))
    );
  });

  it('BomsTab triggers CO-PC Cost Roll-Up and renders standard unit cost breakdown', async () => {
    const user = userEvent.setup();
    const spy = vi.spyOn(apiModule, 'apiClient').mockImplementation(async (ep, opts) => {
      if (ep === '/bill-of-materials/bom-1/cost-rollup' && opts?.method === 'POST') {
        return {
          bomId: 'bom-1',
          bomCode: 'BOM-FG-01',
          lotSize: '10.0000',
          materialCostPerUnit: '15000.0000',
          conversionCostPerUnit: '5000.0000',
          totalStandardCostPerUnit: '20000.0000',
          lotTotalCost: '200000.0000',
          materialLines: [{ componentItemId: 'raw-1', qtyPerUnit: '3.0000', unitCost: '5000.0000', extendedCost: '15000.0000' }],
          routingLines: [{ stepNo: 10, operationName: 'Cutting', workCenterCode: 'WC-01', hourlyRate: '60000.0000', setupMinutes: '30.00', runMinutesPerUnit: '2.00', costPerUnit: '5000.0000' }],
        } as never;
      }
      return {} as never;
    });
    apiSpy = spy;

    wrapQuery(
      <BomsTab
        activeOrgId="org-1"
        boms={[{ id: 'bom-1', code: 'BOM-FG-01', productItemId: 'item-fg', version: 1, isActive: true, rowVersion: 1 }]}
        page={1}
        onPageChange={vi.fn()}
        isLoading={false}
        error={null}
        onRetry={vi.fn()}
        locale="en"
        formatItem={(id) => id}
      />
    );

    await user.click(screen.getByRole('button', { name: /Cost Roll-Up/i }));

    await waitFor(() =>
      expect(spy).toHaveBeenCalledWith('/bill-of-materials/bom-1/cost-rollup', expect.objectContaining({ method: 'POST' }))
    );
    await waitFor(() => expect(screen.getByText(/#10 Cutting/)).toBeInTheDocument());
  });

  it('MarginAnalysisTab renders CO-PA KPIs, source badge, and margin rows', () => {
    wrapQuery(
      <MarginAnalysisTab
        canReadReporting
        data={{
          data: [
            {
              id: 'm-1',
              periodYear: 2026,
              periodMonth: 12,
              profitCenterCode: 'PC-JKT',
              itemCode: 'SKU-01',
              revenueAmount: '1000000.0000',
              cogsAmount: '600000.0000',
              freightCost: '50000.0000',
              grossMargin: '350000.0000',
              marginPct: '35.00',
              refreshedAt: '2026-12-09T00:00:00Z',
            },
          ],
          summary: {
            totalRevenue: '1000000.0000',
            totalCogs: '600000.0000',
            totalFreight: '50000.0000',
            totalGrossMargin: '350000.0000',
            avgMarginPct: '35.00',
          },
          source: 'projection',
        }}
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
      />
    );

    expect(screen.getByText('PC-JKT')).toBeInTheDocument();
    expect(screen.getByText('Source: rpt.margin_analysis')).toBeInTheDocument();
    expect(screen.getAllByText('35.00%').length).toBeGreaterThanOrEqual(2);
  });
});
