import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { I18nextProvider } from 'react-i18next';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { FunctionalLocationsTab } from '../../src/features/asset/FunctionalLocationsTab';
import { HrExpensesTab } from '../../src/features/hr/HrExpensesTab';
import { PhysicalInventoryTab } from '../../src/features/inventory/PhysicalInventoryTab';
import { MaintenanceNotificationsTab } from '../../src/features/maintenance/MaintenanceNotificationsTab';
import { WorkCentersRoutingTab } from '../../src/features/manufacturing/WorkCentersRoutingTab';
import { ProcurementRfqTab } from '../../src/features/procurement/ProcurementRfqTab';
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

describe('Gelombang 3 — Fase 3C UI (MM RFQ, IM Opname, PP Routing, EAM, HCM Expenses)', () => {
  let apiSpy: { mockRestore: () => void } | undefined;

  afterEach(() => {
    apiSpy?.mockRestore();
    apiSpy = undefined;
  });

  it('ProcurementRfqTab displays RFQ quotes and awards lowest vendor to create PO', async () => {
    const user = userEvent.setup();
    const onPoCreated = vi.fn();
    const rfqDetail = {
      id: 'rfq-1',
      rfqNo: 'RFQ-2026-001',
      title: 'Server Rack Quote',
      status: 'Open',
      rowVersion: 1,
      quotes: [
        {
          id: 'qt-1',
          vendorId: 'ven-1',
          itemId: 'item-1',
          quotedQty: '5.0000',
          quotedUnitPrice: '1000000.0000',
          leadTimeDays: 5,
          isWinner: false,
          rowVersion: 1,
        },
      ],
    };

    const spy = vi.spyOn(apiModule, 'apiClient').mockImplementation(async (ep, opts) => {
      if (ep.startsWith('/rfqs?') || ep === '/rfqs') {
        return { data: [rfqDetail], page: { number: 1, size: 50, totalElements: 1, totalPages: 1 } } as never;
      }
      if (ep === '/rfqs/rfq-1') return rfqDetail as never;
      if (ep === '/rfqs/rfq-1/award' && opts?.method === 'POST') {
        return { ...rfqDetail, status: 'Awarded', awardedPoNo: 'PO-RFQ-001' } as never;
      }
      return {} as never;
    });
    apiSpy = spy;

    wrapQuery(
      <ProcurementRfqTab
        activeOrgId="org-1"
        canWrite
        defaultCurrency="IDR"
        locale="id"
        vendorOptions={[{ value: 'ven-1', label: 'VEN-01 — PT Supplier' }]}
        itemOptions={[{ value: 'item-1', label: 'ITM-01 — Server Rack' }]}
        approvedPrOptions={[]}
        formatVendor={(id) => (id === 'ven-1' ? 'VEN-01 — PT Supplier' : id)}
        formatItem={(id) => (id === 'item-1' ? 'ITM-01 — Server Rack' : id)}
        onPoCreated={onPoCreated}
      />
    );

    await waitFor(() => expect(screen.getByText('RFQ-2026-001')).toBeInTheDocument());
    await user.click(screen.getByText('RFQ-2026-001'));
    await waitFor(() => expect(screen.getByText('Lowest')).toBeInTheDocument());

    await user.click(screen.getByRole('button', { name: /Award/i }));
    await waitFor(() => {
      expect(spy).toHaveBeenCalledWith(
        '/rfqs/rfq-1/award',
        expect.objectContaining({ method: 'POST' })
      );
      expect(onPoCreated).toHaveBeenCalled();
    });
  });

  it('PhysicalInventoryTab previews fixed-point variance and posts opname adjustment', async () => {
    const user = userEvent.setup();
    const onPosted = vi.fn();
    const piDoc = {
      id: 'pi-1',
      countNo: 'PI-2026-001',
      warehouseId: 'wh-1',
      countDate: '2026-12-08',
      status: 'Counted',
      rowVersion: 2,
      lines: [
        { id: 'pil-1', itemId: 'item-1', systemQty: '10.0000', countedQty: '8.5000', varianceQty: '-1.5000', rowVersion: 1 },
      ],
    };

    const spy = vi.spyOn(apiModule, 'apiClient').mockImplementation(async (ep, opts) => {
      if (ep.startsWith('/physical-counts?') || ep === '/physical-counts') {
        return { data: [piDoc], page: { number: 1, size: 50, totalElements: 1, totalPages: 1 } } as never;
      }
      if (ep === '/physical-counts/pi-1') return piDoc as never;
      if (ep === '/physical-counts/pi-1/post' && opts?.method === 'POST') return { ...piDoc, status: 'Posted' } as never;
      return {} as never;
    });
    apiSpy = spy;

    wrapQuery(
      <PhysicalInventoryTab
        activeOrgId="org-1"
        canWrite
        locale="id"
        defaultWarehouseId="wh-1"
        warehouseSelectOptions={[{ value: 'wh-1', label: 'WH-01 — Main' }]}
        formatWarehouseLabel={() => 'WH-01 — Main'}
        formatItemLabel={() => 'ITM-01 — Cable'}
        onPosted={onPosted}
      />
    );

    await waitFor(() => expect(screen.getByText('PI-2026-001')).toBeInTheDocument());
    await user.click(screen.getByText('PI-2026-001'));
    await waitFor(() => expect(screen.getByText('-1.5000')).toBeInTheDocument());

    await user.click(screen.getByRole('button', { name: /Post Adjustment/i }));
    await waitFor(() => {
      expect(spy).toHaveBeenCalledWith('/physical-counts/pi-1/post', expect.objectContaining({ method: 'POST' }));
      expect(onPosted).toHaveBeenCalled();
    });
  });

  it('WorkCentersRoutingTab renders work centers and BOM routing steps', async () => {
    apiSpy = vi.spyOn(apiModule, 'apiClient').mockImplementation(async (ep) => {
      if (ep.startsWith('/work-centers')) {
        return {
          data: [{ id: 'wc-1', code: 'WC-CNC', name: 'CNC Line', capacityHoursPerDay: '16.00', hourlyRate: '200000.0000', isActive: true, rowVersion: 1 }],
          page: { number: 1, size: 100, totalElements: 1, totalPages: 1 },
        } as never;
      }
      if (ep.startsWith('/routings')) {
        return {
          data: [{ id: 'rt-1', bomId: 'bom-1', stepNo: 10, workCenterId: 'wc-1', operationName: 'Precision Cut', setupMinutes: '10.00', runMinutesPerUnit: '2.50', rowVersion: 1 }],
          page: { number: 1, size: 100, totalElements: 1, totalPages: 1 },
        } as never;
      }
      return {} as never;
    });

    wrapQuery(
      <WorkCentersRoutingTab
        activeOrgId="org-1"
        canWrite
        currencyCode="IDR"
        locale="id"
        boms={[{ id: 'bom-1', code: 'BOM-FG-01', productItemId: 'item-fg', version: 1, isActive: true, rowVersion: 1 }]}
      />
    );

    await waitFor(() => {
      expect(screen.getByText('WC-CNC')).toBeInTheDocument();
      expect(screen.getByText('Precision Cut')).toBeInTheDocument();
    });
  });

  it('FunctionalLocationsTab, MaintenanceNotificationsTab, and HrExpensesTab execute core workflows', async () => {
    const user = userEvent.setup();
    const spy = vi.spyOn(apiModule, 'apiClient').mockImplementation(async (ep, opts) => {
      if (ep === '/functional-locations') {
        return { data: [{ id: 'fl-1', organizationId: 'org-1', code: 'FL-PLT-01', name: 'Plant Utility', status: 'Active', rowVersion: 1 }], page: { number: 1, size: 50, totalElements: 1, totalPages: 1 } } as never;
      }
      if (ep === '/maintenance-notifications') {
        return { data: [{ id: 'ntf-1', notifNo: 'NTF-001', assetRef: 'ast-1', priority: 'Critical', symptom: 'Motor overheat', status: 'Reported', rowVersion: 1 }], page: { number: 1, size: 50, totalElements: 1, totalPages: 1 } } as never;
      }
      if (ep === '/maintenance-notifications/ntf-1/convert-wo' && opts?.method === 'POST') {
        return { id: 'ntf-1', status: 'Converted', workOrderId: 'wo-99', woNo: 'MWO-NTF-001' } as never;
      }
      if (ep === '/expense-claims') {
        return {
          data: [{ id: 'exp-1', organizationId: 'org-1', claimNo: 'EXP-001', employeeId: 'emp-1', claimDate: '2026-12-01', category: 'Travel', description: 'Flight', amount: '1250000.0000', currencyCode: 'IDR', status: 'Approved', rowVersion: 2 }],
          page: { number: 1, size: 50, totalElements: 1, totalPages: 1 },
        } as never;
      }
      if (ep === '/expense-claims/exp-1/reimburse' && opts?.method === 'POST') {
        return { id: 'exp-1', status: 'Reimbursed', rowVersion: 3 } as never;
      }
      return {} as never;
    });
    apiSpy = spy;

    wrapQuery(
      <>
        <FunctionalLocationsTab orgId="org-1" canWrite />
        <MaintenanceNotificationsTab orgId="org-1" canWrite />
        <HrExpensesTab
          orgId="org-1"
          currencyCode="IDR"
          canWrite
          employees={[{ id: 'emp-1', organizationId: 'org-1', employeeNo: 'EMP-01', fullName: 'Budi', hireDate: '2026-01-01', status: 'Active', rowVersion: 1 }]}
        />
      </>
    );

    await waitFor(() => {
      expect(screen.getByText('FL-PLT-01')).toBeInTheDocument();
      expect(screen.getByText('NTF-001')).toBeInTheDocument();
      expect(screen.getByText('EXP-001')).toBeInTheDocument();
    });

    await user.click(screen.getByRole('button', { name: /Convert to WO/i }));
    await user.click(screen.getByRole('button', { name: /Reimburse/i }));

    await waitFor(() => {
      expect(spy).toHaveBeenCalledWith('/maintenance-notifications/ntf-1/convert-wo', expect.objectContaining({ method: 'POST' }));
      expect(spy).toHaveBeenCalledWith('/expense-claims/exp-1/reimburse', expect.objectContaining({ method: 'POST' }));
    });
  });
});
