import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { I18nextProvider } from 'react-i18next';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { ApPaymentRunsTab } from '../../src/features/ap/ApPaymentRunsTab';
import { ArDunningTab } from '../../src/features/ar/ArDunningTab';
import { PricingConditionsTab } from '../../src/features/sales/PricingConditionsTab';
import * as apiModule from '../../src/lib/api';
import * as exportModule from '../../src/lib/export';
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

describe('Gelombang 3 — Fase 3B UI (AR Dunning, AP F110, SD Pricing)', () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it('ArDunningTab generates a dunning run and sends overdue notices', async () => {
    const user = userEvent.setup();
    const runStub = {
      id: 'dun-1',
      runNo: 'DUN-20261208-0001',
      runDate: '2026-12-08',
      status: 'Draft',
      totalNotices: 1,
      totalOverdueAmount: '500000.0000',
      rowVersion: 1,
      notices: [
        {
          id: 'not-1',
          dunningRunId: 'dun-1',
          customerId: 'cust-1',
          arInvoiceId: 'inv-1',
          invoiceNo: 'INV-OD-01',
          dueDate: '2026-10-01',
          daysOverdue: 68,
          dunningLevel: 3,
          overdueAmount: '500000.0000',
          currencyCode: 'IDR',
          status: 'Open',
          rowVersion: 1,
        },
      ],
    };
    const runsList = [runStub];

    const apiSpy = vi.spyOn(apiModule, 'apiClient').mockImplementation(async (ep, opts) => {
      if (ep.startsWith('/dunning-runs') && (!opts?.method || opts.method === 'GET')) {
        if (ep.includes('/dun-1')) return runStub as never;
        return { data: runsList, page: { number: 1, size: 25, totalElements: 1, totalPages: 1 } } as never;
      }
      if (ep === '/dunning-runs' && opts?.method === 'POST') return runStub as never;
      if (ep.includes('/send') && opts?.method === 'POST') return { ...runStub, status: 'Sent' } as never;
      return {} as never;
    });

    wrapQuery(<ArDunningTab canWrite numberLocale="id" />);

    await waitFor(() => {
      expect(screen.getByText('DUN-20261208-0001')).toBeInTheDocument();
    });

    await user.click(screen.getByText('DUN-20261208-0001'));
    await waitFor(() => {
      expect(screen.getByText('INV-OD-01')).toBeInTheDocument();
      expect(screen.getByText('Level 3')).toBeInTheDocument();
    });

    await user.click(screen.getByRole('button', { name: /Send Notices/i }));
    await waitFor(() => {
      expect(apiSpy).toHaveBeenCalledWith(
        '/dunning-runs/dun-1/send',
        expect.objectContaining({ method: 'POST' })
      );
    });
  });

  it('ApPaymentRunsTab supports F110 proposal, approval, execution, and bank CSV export', async () => {
    const user = userEvent.setup();
    const exportSpy = vi.spyOn(exportModule, 'exportToCsv').mockImplementation(() => {});
    const runStub = {
      id: 'prun-1',
      runNo: 'F110-20261208-0001',
      runDate: '2026-12-08',
      dueDateCutoff: '2026-12-15',
      currencyCode: 'IDR',
      status: 'Proposal',
      totalAmount: '250000.0000',
      invoiceCount: 1,
      rowVersion: 1,
      items: [
        {
          id: 'prit-1',
          paymentRunId: 'prun-1',
          apInvoiceId: 'ap-1',
          invoiceDate: '2026-11-15',
          invoiceNo: 'BILL-100',
          vendorId: 'vnd-1',
          dueDate: '2026-12-01',
          payAmount: '250000.0000',
          selected: true,
          rowVersion: 1,
        },
      ],
    };

    const apiSpy = vi.spyOn(apiModule, 'apiClient').mockImplementation(async (ep, opts) => {
      if (ep.startsWith('/payment-runs') && (!opts?.method || opts.method === 'GET')) {
        if (ep.includes('/prun-1')) return runStub as never;
        return { data: [runStub], page: { number: 1, size: 25, totalElements: 1, totalPages: 1 } } as never;
      }
      if (ep.includes('/approve') && opts?.method === 'POST') return { ...runStub, status: 'Approved', rowVersion: 2 } as never;
      return {} as never;
    });

    wrapQuery(<ApPaymentRunsTab canWrite canApprove numberLocale="id" />);

    await waitFor(() => {
      expect(screen.getByText('F110-20261208-0001')).toBeInTheDocument();
    });

    await user.click(screen.getByText('F110-20261208-0001'));
    await waitFor(() => {
      expect(screen.getByText('BILL-100')).toBeInTheDocument();
    });

    await user.click(screen.getByRole('button', { name: /Export Bank CSV/i }));
    expect(exportSpy).toHaveBeenCalledTimes(1);

    await user.click(screen.getByRole('button', { name: /Approve Run/i }));
    await waitFor(() => {
      expect(apiSpy).toHaveBeenCalledWith(
        '/payment-runs/prun-1/approve',
        expect.objectContaining({ method: 'POST', ifMatch: '1' })
      );
    });
  });

  it('PricingConditionsTab creates, lists, and deletes pricing conditions', async () => {
    const user = userEvent.setup();
    const conds = [
      {
        id: 'pc-1',
        code: 'DISC10',
        name: 'Volume Discount 10%',
        conditionType: 'DISCOUNT_PCT',
        minQty: '5.0000',
        value: '10.0000',
        priority: 10,
        isActive: true,
        rowVersion: 1,
      },
    ];

    const apiSpy = vi.spyOn(apiModule, 'apiClient').mockImplementation(async (ep, opts) => {
      if (ep.startsWith('/pricing-conditions') && (!opts?.method || opts.method === 'GET')) {
        return { data: conds, page: { number: 1, size: 50, totalElements: 1, totalPages: 1 } } as never;
      }
      if (ep === '/pricing-conditions' && opts?.method === 'POST') {
        return { ...conds[0], id: 'pc-2', code: 'PPN11', name: 'PPN 11%' } as never;
      }
      return {} as never;
    });

    wrapQuery(<PricingConditionsTab canWrite locale="id" />);

    await waitFor(() => {
      expect(screen.getByText('DISC10')).toBeInTheDocument();
    });

    await user.type(screen.getByLabelText('Code'), 'PPN11');
    await user.type(screen.getByLabelText('Name'), 'PPN 11%');
    await user.click(screen.getByRole('button', { name: /Add Condition/i }));

    await waitFor(() => {
      expect(apiSpy).toHaveBeenCalledWith(
        '/pricing-conditions',
        expect.objectContaining({ method: 'POST' })
      );
    });

    await user.click(screen.getByRole('button', { name: 'Delete DISC10' }));
    await waitFor(() => {
      expect(apiSpy).toHaveBeenCalledWith('/pricing-conditions/pc-1', { method: 'DELETE' });
    });
  });
});
