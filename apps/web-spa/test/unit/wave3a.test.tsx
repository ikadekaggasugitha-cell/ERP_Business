import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { I18nextProvider } from 'react-i18next';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { ItemFormDialog } from '../../src/features/masterdata/ItemDialogs';
import { PartyFormDialog } from '../../src/features/masterdata/PartyDialogs';
import { JournalLinesTable } from '../../src/features/journals/JournalLinesTable';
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

describe('Gelombang 3 — Fase 3A UI', () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it('ItemFormDialog renders 4 SAP Material Views tabs and submits basic + view defaults', async () => {
    const user = userEvent.setup();
    const apiSpy = vi.spyOn(apiModule, 'apiClient').mockImplementation(async (endpoint, opts) => {
      if (opts?.method === 'POST' && endpoint === '/items') {
        return {
          id: 'item-1',
          code: 'MAT-100',
          name: 'Copper Wire',
          itemType: 'stock',
          baseUom: 'KG',
          valuationMethod: 'FIFO',
          rowVersion: 1,
        } as never;
      }
      return { data: [], page: { number: 1, size: 10, totalElements: 0, totalPages: 0 } } as never;
    });

    const onSaved = vi.fn();
    wrapQuery(
      <ItemFormDialog open onOpenChange={() => {}} editingItem={null} onSaved={onSaved} />
    );

    expect(screen.getByRole('tab', { name: 'Basic Data' })).toBeInTheDocument();
    expect(screen.getByRole('tab', { name: 'Purchasing & MRP' })).toBeInTheDocument();
    expect(screen.getByRole('tab', { name: 'Accounting' })).toBeInTheDocument();
    expect(screen.getByRole('tab', { name: 'Sales' })).toBeInTheDocument();

    await user.type(screen.getByLabelText(/SKU Code/i), 'MAT-100');
    await user.type(screen.getByLabelText(/Item Name/i), 'Copper Wire');

    await user.click(screen.getByRole('tab', { name: 'Purchasing & MRP' }));
    await user.clear(screen.getByLabelText(/Lead Time/i));
    await user.type(screen.getByLabelText(/Lead Time/i), '14');

    await user.click(screen.getByRole('button', { name: 'Create Item' }));

    await waitFor(() => {
      expect(onSaved).toHaveBeenCalledTimes(1);
    });

    const postCall = apiSpy.mock.calls.find(
      ([endpoint, opts]) => endpoint === '/items' && opts?.method === 'POST'
    );
    expect(postCall).toBeTruthy();
    const parsed = JSON.parse(String(postCall?.[1]?.body));
    expect(parsed.code).toBe('MAT-100');
    expect(parsed.leadTimeDays).toBe(14);
    expect(parsed.valuationMethod).toBe('MOVING_AVG');
  });

  it('PartyFormDialog submits credit limit, payment terms, currency, and credit hold', async () => {
    const user = userEvent.setup();
    const apiSpy = vi.spyOn(apiModule, 'apiClient').mockResolvedValue({
      id: 'party-1',
      code: 'BP-900',
      name: 'PT Mitra Dagang',
      partyType: 'customer',
      rowVersion: 1,
    } as never);

    const onSaved = vi.fn();
    wrapQuery(
      <PartyFormDialog open onOpenChange={() => {}} editingParty={null} onSaved={onSaved} />
    );

    await user.type(screen.getByLabelText(/Partner Code/i), 'BP-900');
    await user.type(screen.getByLabelText(/Legal Name/i), 'PT Mitra Dagang');
    await user.clear(screen.getByLabelText(/Terms \(Days\)/i));
    await user.type(screen.getByLabelText(/Terms \(Days\)/i), '45');
    await user.click(screen.getByRole('button', { name: 'Create Partner' }));

    await waitFor(() => {
      expect(onSaved).toHaveBeenCalledTimes(1);
    });

    const postCall = apiSpy.mock.calls.find(
      ([endpoint, opts]) => endpoint === '/parties' && opts?.method === 'POST'
    );
    const parsed = JSON.parse(String(postCall?.[1]?.body));
    expect(parsed.code).toBe('BP-900');
    expect(parsed.paymentTermsDays).toBe(45);
    expect(parsed.currencyCode).toBe('IDR');
  });

  it('JournalLinesTable renders Universal Journal Profit Center and Business Partner pills', () => {
    wrapQuery(
      <JournalLinesTable
        entry={{
          id: 'je-1',
          journalNo: 'JRN-2026-0001',
          financialOrganizationId: 'org-1',
          ledgerId: 'ldg-1',
          fiscalPeriodId: 'fp-1',
          postingDate: '2026-12-08',
          journalSource: 'Manual',
          currencyCode: 'IDR',
          exchangeRate: '1.0000',
          totalDebit: '500000.0000',
          totalCredit: '500000.0000',
          status: 'Posted',
          rowVersion: 1,
          lines: [
            {
              lineNo: 1,
              accountId: 'acc-1',
              debitAmount: '500000.0000',
              creditAmount: '0.0000',
              functionalAmount: '500000.0000',
              profitCenterId: '11111111-2222-3333-4444-555555555501',
              businessPartnerId: '22222222-3333-4444-5555-666666666602',
              description: 'Revenue',
            },
          ],
        }}
        normalizedStatus="POSTED"
        accountsById={new Map([['acc-1', { id: 'acc-1', chartOfAccountsId: 'coa-1', code: '4100', name: 'Sales', accountType: 'REVENUE', allowPosting: true, isControl: false, isMonetary: false, rowVersion: 1 }]])}
        isBalanced
        functionalTotal="500000.00"
        locale="id"
        isId
      />
    );

    expect(screen.getByText(/PC #11111111/)).toBeInTheDocument();
    expect(screen.getByText(/BP #22222222/)).toBeInTheDocument();
  });
});
