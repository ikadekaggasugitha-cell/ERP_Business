import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { I18nextProvider } from 'react-i18next';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  VirtualizedTable,
  type ColumnDef,
  type TableSortState,
} from '../../src/components/data-table/VirtualizedTable';
import i18n from '../../src/lib/i18n';
import { useAuthStore } from '../../src/store/auth-store';

interface VariantRecord {
  id: string;
  tableKey: string;
  name: string;
  filters: Record<string, unknown>;
  columns: string[];
  sort: { key: string; direction: 'asc' | 'desc' }[];
  isDefault: boolean;
  rowVersion: number;
}

function jsonResponse(body: unknown, status = 200) {
  return {
    ok: status >= 200 && status < 300,
    status,
    headers: new Headers(),
    json: async () => body,
  } as Response;
}

const COLUMNS: ColumnDef<{ id: string; name: string; status: string }>[] = [
  { header: 'Name', accessorKey: 'name' },
  { header: 'Status', accessorKey: 'status' },
];

describe('Saved table views (Save View)', () => {
  beforeEach(async () => {
    await i18n.changeLanguage('en');
    useAuthStore.setState({
      user: null,
      token: null,
      activeOrg: null,
      isAuthenticated: false,
    });
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  it('loads default view, saves, updates, and deletes views through the API', async () => {
    const user = userEvent.setup();
    const calls: { method: string; url: string; body?: Record<string, unknown>; ifMatch: string | null }[] = [];
    let createdId = 0;
    const views: VariantRecord[] = [
      {
        id: 'v1',
        tableKey: 'test.orders',
        name: 'Credit',
        filters: { status: 'OPEN' },
        columns: ['name'],
        sort: [{ key: 'name', direction: 'desc' }],
        isDefault: true,
        rowVersion: 1,
      },
    ];

    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      const headers = init?.headers as Headers;
      const body = typeof init?.body === 'string' ? (JSON.parse(init.body) as Record<string, unknown>) : undefined;
      calls.push({ method, url, body, ifMatch: headers?.get('If-Match') ?? null });

      if (method === 'GET') {
        return jsonResponse({
          data: views,
          page: { number: 1, size: views.length, totalElements: views.length, totalPages: 1 },
        });
      }
      if (method === 'POST') {
        createdId += 1;
        if (body?.isDefault) {
          for (let i = 0; i < views.length; i += 1) {
            if (views[i].isDefault) {
              views[i] = { ...views[i], isDefault: false, rowVersion: views[i].rowVersion + 1 };
            }
          }
        }
        const created: VariantRecord = {
          id: `v-new-${createdId}`,
          tableKey: String(body?.tableKey),
          name: String(body?.name),
          filters: (body?.filters as Record<string, unknown>) ?? {},
          columns: (body?.columns as string[]) ?? [],
          sort: (body?.sort as VariantRecord['sort']) ?? [],
          isDefault: Boolean(body?.isDefault),
          rowVersion: 1,
        };
        views.push(created);
        return jsonResponse(created, 201);
      }
      if (method === 'PUT') {
        const targetId = url.split('/').pop() ?? '';
        const idx = views.findIndex((v) => v.id === targetId);
        if (idx < 0) return jsonResponse({ error: { code: 'NOT_FOUND' } }, 404);
        if (body?.isDefault) {
          for (let i = 0; i < views.length; i += 1) {
            if (i !== idx && views[i].isDefault) {
              views[i] = { ...views[i], isDefault: false, rowVersion: views[i].rowVersion + 1 };
            }
          }
        }
        const updated: VariantRecord = {
          ...views[idx],
          name: String(body?.name),
          filters: (body?.filters as Record<string, unknown>) ?? {},
          columns: (body?.columns as string[]) ?? [],
          sort: (body?.sort as VariantRecord['sort']) ?? [],
          isDefault: Boolean(body?.isDefault),
          rowVersion: views[idx].rowVersion + 1,
        };
        views[idx] = updated;
        return jsonResponse(updated, 200);
      }
      if (method === 'DELETE') {
        const targetId = url.split('/').pop() ?? '';
        const idx = views.findIndex((v) => v.id === targetId);
        if (idx >= 0) views.splice(idx, 1);
        return jsonResponse({}, 204);
      }
      return jsonResponse({ error: { code: 'UNEXPECTED', message: method } }, 500);
    });
    vi.stubGlobal('fetch', fetchMock);

    const onApplyFilters = vi.fn();
    const onSortChange = vi.fn();
    const sortState: TableSortState = { key: 'name', direction: 'desc' };

    render(
      <I18nextProvider i18n={i18n}>
        <VirtualizedTable
          data={[{ id: '1', name: 'Acme', status: 'OPEN' }]}
          columns={COLUMNS}
          getRowId={(row) => row.id}
          tableKey="test.orders"
          filterValues={{}}
          onApplyFilters={onApplyFilters}
          sort={sortState}
          onSortChange={onSortChange}
          toolbar={{ searchPlaceholder: 'Search orders...' }}
        />
      </I18nextProvider>
    );

    await waitFor(() =>
      expect(onApplyFilters).toHaveBeenCalledWith({ status: 'OPEN' })
    );
    expect(onSortChange).toHaveBeenCalledWith({ key: 'name', direction: 'desc' });
    expect(screen.getByRole('columnheader', { name: 'Name' })).toBeInTheDocument();
    expect(screen.queryByRole('columnheader', { name: 'Status' })).not.toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: /views/i }));
    expect(screen.getByRole('dialog', { name: 'Saved views' })).toBeInTheDocument();
    expect(screen.getByText('Credit')).toBeInTheDocument();

    await user.click(screen.getByRole('checkbox', { name: 'Status' }));
    const nameInput = screen.getByLabelText('View name');
    await user.clear(nameInput);
    await user.type(nameInput, 'My view');
    await user.click(screen.getByRole('checkbox', { name: 'Use as default' }));
    await user.click(screen.getByRole('button', { name: 'Save view' }));

    await waitFor(() =>
      expect(calls.some((c) => c.method === 'POST')).toBe(true)
    );
    const post = calls.find((c) => c.method === 'POST')!;
    expect(post.url).toContain('/table-variants');
    expect(post.body).toMatchObject({
      tableKey: 'test.orders',
      name: 'My view',
      filters: {},
      columns: ['name', 'status'],
      sort: [{ key: 'name', direction: 'desc' }],
      isDefault: false,
    });
    expect(screen.getByText('My view')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'My view' }));
    await user.click(screen.getByRole('checkbox', { name: 'Use as default' }));
    await user.click(screen.getByRole('button', { name: 'Save changes' }));

    await waitFor(() =>
      expect(calls.some((c) => c.method === 'PUT')).toBe(true)
    );
    const put = calls.find((c) => c.method === 'PUT')!;
    expect(put.url).toMatch(/\/table-variants\/v-new-1$/);
    expect(put.ifMatch).toBe('"1"');
    expect(put.body).toMatchObject({
      tableKey: 'test.orders',
      name: 'My view',
      isDefault: true,
    });

    await user.click(screen.getByRole('button', { name: 'Delete view Credit' }));
    await waitFor(() =>
      expect(calls.filter((c) => c.method === 'DELETE')).toHaveLength(1)
    );
    const deleteCredit = calls.find((c) => c.method === 'DELETE')!;
    expect(deleteCredit.url).toMatch(/\/table-variants\/v1$/);
    expect(deleteCredit.ifMatch).toBe('"2"');
    await waitFor(() =>
      expect(screen.queryByText('Credit')).not.toBeInTheDocument()
    );

    await user.click(screen.getByRole('button', { name: 'Delete view My view' }));
    await waitFor(() =>
      expect(calls.filter((c) => c.method === 'DELETE')).toHaveLength(2)
    );
    const deleteMine = calls.filter((c) => c.method === 'DELETE')[1];
    expect(deleteMine.url).toMatch(/\/table-variants\/v-new-1$/);
    expect(deleteMine.ifMatch).toBe('"2"');
    await waitFor(() =>
      expect(screen.queryByText('My view')).not.toBeInTheDocument()
    );
  });
});
