import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { I18nextProvider } from 'react-i18next';
import { afterEach, describe, expect, it, vi } from 'vitest';
import {
  DocumentFlowGraph,
  type DocumentFlowResponse,
} from '../../src/components/ui/DocumentFlowGraph';
import * as apiModule from '../../src/lib/api';
import i18n from '../../src/lib/i18n';

function renderWithQuery(ui: React.ReactNode) {
  const client = new QueryClient({
    defaultOptions: {
      queries: { retry: false, gcTime: 0 },
    },
  });
  return render(
    <QueryClientProvider client={client}>
      <I18nextProvider i18n={i18n}>{ui}</I18nextProvider>
    </QueryClientProvider>
  );
}

const SAMPLE_P2P_FLOW: DocumentFlowResponse = {
  flow: 'P2P',
  rootType: 'AP',
  rootRef: 'ap-11111111-2222-3333-4444-555555555555',
  nodes: [
    {
      id: '11111111-2222-3333-4444-555555555501',
      stage: 1,
      moduleCode: 'PR',
      docType: 'PR',
      docNo: 'PR-2026-0001',
      status: 'APPROVED',
      date: '2026-12-01',
      route: '/procurement/requisitions',
      isCurrent: false,
    },
    {
      id: '11111111-2222-3333-4444-555555555502',
      stage: 2,
      moduleCode: 'PO',
      docType: 'PO',
      docNo: 'PO-2026-0042',
      status: 'APPROVED',
      date: '2026-12-02',
      amount: '1500000.00',
      currency: 'IDR',
      route: '/procurement/orders',
      isCurrent: false,
    },
    {
      id: '11111111-2222-3333-4444-555555555503',
      stage: 3,
      moduleCode: 'GR',
      docType: 'GR',
      docNo: 'GR-2026-0018',
      status: 'POSTED',
      date: '2026-12-03',
      route: '/inventory/movements',
      isCurrent: false,
    },
    {
      id: '11111111-2222-3333-4444-555555555504',
      stage: 4,
      moduleCode: 'AP',
      docType: 'AP',
      docNo: 'BILL-2026-0099',
      status: 'POSTED',
      date: '2026-12-04',
      amount: '1500000.00',
      currency: 'IDR',
      route: '/accounting/ap',
      isCurrent: true,
    },
    {
      id: '11111111-2222-3333-4444-555555555505',
      stage: 5,
      moduleCode: 'PAY',
      docType: 'PAYMENT',
      docNo: 'PAY-2026-0007',
      status: 'SETTLED',
      date: '2026-12-05',
      amount: '1500000.00',
      currency: 'IDR',
      route: '/finance/treasury',
      isCurrent: false,
    },
    {
      id: '11111111-2222-3333-4444-555555555506',
      stage: 6,
      moduleCode: 'GL',
      docType: 'GL',
      docNo: 'JE-2026-0512',
      status: 'POSTED',
      date: '2026-12-05',
      route: '/accounting/journals',
      isCurrent: false,
    },
  ],
  edges: [
    { from: 'PR-2026-0001', to: 'PO-2026-0042', relation: 'fulfills' },
    { from: 'PO-2026-0042', to: 'GR-2026-0018', relation: 'receives' },
    { from: 'GR-2026-0018', to: 'BILL-2026-0099', relation: 'bills' },
    { from: 'BILL-2026-0099', to: 'PAY-2026-0007', relation: 'settles' },
    { from: 'PAY-2026-0007', to: 'JE-2026-0512', relation: 'posts' },
  ],
};

describe('DocumentFlowGraph', () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it('shows loading skeleton while fetching and renders full 6-stage P2P chain', async () => {
    const user = userEvent.setup();
    let resolveFetch: (val: DocumentFlowResponse) => void = () => {};
    vi.spyOn(apiModule, 'apiClient').mockImplementation(
      () =>
        new Promise<DocumentFlowResponse>((resolve) => {
          resolveFetch = resolve;
        }) as Promise<never>
    );

    const onNavigate = vi.fn();
    renderWithQuery(
      <DocumentFlowGraph
        flow="P2P"
        docType="AP"
        docId="11111111-2222-3333-4444-555555555504"
        docRef="BILL-2026-0099"
        locale="id"
        onNavigate={onNavigate}
      />
    );

    expect(screen.getByRole('status')).toBeInTheDocument();

    resolveFetch(SAMPLE_P2P_FLOW);

    await waitFor(() => {
      expect(screen.getByText('PR-2026-0001')).toBeInTheDocument();
    });

    expect(screen.getByText('PO-2026-0042')).toBeInTheDocument();
    expect(screen.getByText('GR-2026-0018')).toBeInTheDocument();
    expect(screen.getByText('BILL-2026-0099')).toBeInTheDocument();
    expect(screen.getByText('PAY-2026-0007')).toBeInTheDocument();
    expect(screen.getByText('JE-2026-0512')).toBeInTheDocument();

    // StatusBadge semantic icons render for every node
    const badgeIcons = document.querySelectorAll('span svg[aria-hidden="true"]');
    expect(badgeIcons.length).toBeGreaterThanOrEqual(6);

    // Current node is highlighted (not clickable button) while linked nodes trigger onNavigate
    const poButton = screen.getByRole('button', { name: /PO-2026-0042/i });
    await user.click(poButton);
    expect(onNavigate).toHaveBeenCalledTimes(1);
    expect(onNavigate.mock.calls[0]?.[0]?.route).toBe('/procurement/orders');
  });

  it('renders empty state cleanly when no linked documents exist', async () => {
    vi.spyOn(apiModule, 'apiClient').mockResolvedValue({
      flow: 'O2C',
      rootType: 'SO',
      rootRef: 'SO-EMPTY',
      nodes: [],
      edges: [],
    } as never);

    renderWithQuery(
      <DocumentFlowGraph
        flow="O2C"
        docType="SO"
        docId="so-1"
        docRef="SO-EMPTY"
        locale="en"
      />
    );

    await waitFor(() => {
      expect(screen.getByText(i18n.t('documentFlow.empty'))).toBeInTheDocument();
    });
  });

  it('renders non-crashing inline error fallback outside RouterProvider when API fails', async () => {
    vi.spyOn(apiModule, 'apiClient').mockRejectedValue(new Error('Network unavailable'));

    renderWithQuery(
      <DocumentFlowGraph
        flow="P2P"
        docType="PO"
        docId="po-err"
        docRef="PO-ERR"
        locale="en"
      />
    );

    await waitFor(() => {
      expect(screen.getByText(i18n.t('documentFlow.error'))).toBeInTheDocument();
    });
  });
});
