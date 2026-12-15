import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { I18nextProvider } from 'react-i18next';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { SettingsWorkspace } from '../../src/features/admin/SettingsWorkspace';
import { DocumentsWorkspace } from '../../src/features/platform/DocumentsWorkspace';
import { LocalizationWorkspace } from '../../src/features/platform/LocalizationWorkspace';
import { NotificationsWorkspace } from '../../src/features/platform/NotificationsWorkspace';
import * as apiModule from '../../src/lib/api';
import i18n from '../../src/lib/i18n';
import { DEFAULT_HOLDING_ORG, useAuthStore } from '../../src/store/auth-store';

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

describe('BLUEPRINT Closure — Platform Workspaces & UU PDP Self-Deletion', () => {
  let apiSpy: { mockRestore: () => void } | undefined;

  beforeEach(() => {
    useAuthStore.setState({
      user: {
        id: 'u-1',
        username: 'alice',
        fullName: 'Alice',
        email: 'alice@erp.local',
        activeOrgId: DEFAULT_HOLDING_ORG.id,
        roles: ['SYSTEM_ADMIN'],
        permissions: ['*'],
      },
      token: 'test-token',
      activeOrg: DEFAULT_HOLDING_ORG,
      organizations: [DEFAULT_HOLDING_ORG],
      isAuthenticated: true,
      isDemoSession: false,
    });
  });

  afterEach(() => {
    apiSpy?.mockRestore();
    apiSpy = undefined;
  });

  it('LocalizationWorkspace renders languages and submits new language', async () => {
    const user = userEvent.setup();
    apiSpy = vi.spyOn(apiModule, 'apiClient').mockImplementation(async (ep, opts) => {
      if (ep.startsWith('/languages') && (!opts?.method || opts.method === 'GET')) {
        return { data: [{ id: 'l-1', code: 'id', name: 'Bahasa Indonesia', isActive: true, isFallback: true, isSystem: true, rowVersion: 1 }], page: { number: 1, size: 50, totalElements: 1, totalPages: 1 } } as never;
      }
      if (ep === '/languages' && opts?.method === 'POST') {
        return { id: 'l-2', code: 'jp', name: 'Japanese', isActive: true, isFallback: false, isSystem: false, rowVersion: 1 } as never;
      }
      return { data: [], page: { number: 1, size: 50, totalElements: 0, totalPages: 0 } } as never;
    });

    wrapQuery(<LocalizationWorkspace />);
    await waitFor(() => expect(screen.getByText('Bahasa Indonesia')).toBeInTheDocument());

    await user.type(screen.getByLabelText('Kode Bahasa'), 'jp');
    await user.type(screen.getByLabelText('Nama Bahasa'), 'Japanese');
    await user.click(screen.getByRole('button', { name: /Tambah Bahasa/i }));
    await waitFor(() => expect(screen.getByText(/Bahasa jp \(Japanese\) ditambahkan/)).toBeInTheDocument());
  });

  it('DocumentsWorkspace lists documents and fetches S3 presigned URL', async () => {
    const user = userEvent.setup();
    apiSpy = vi.spyOn(apiModule, 'apiClient').mockImplementation(async (ep) => {
      if (ep.startsWith('/documents?')) {
        return { data: [{ id: 'd-1', documentNo: 'DOC-001', title: 'Kontrak Sewa', category: 'Legal', mimeType: 'application/pdf', sizeBytes: 2048, storageBucket: 'erp-documents', storageKey: 'legal/doc-001.pdf', currentVersion: 2, status: 'Active', rowVersion: 1 }], page: { number: 1, size: 50, totalElements: 1, totalPages: 1 } } as never;
      }
      if (ep === '/documents/d-1/download-url') {
        return { documentId: 'd-1', storageKey: 'legal/doc-001.pdf', url: 'https://s3.local/erp-documents/legal/doc-001.pdf?X-Amz-Signature=abc', expiresAt: '2026-12-14T12:00:00Z' } as never;
      }
      return { data: [], page: { number: 1, size: 50, totalElements: 0, totalPages: 0 } } as never;
    });

    wrapQuery(<DocumentsWorkspace />);
    await waitFor(() => expect(screen.getByText('DOC-001')).toBeInTheDocument());

    await user.click(screen.getByRole('button', { name: /URL S3/i }));
    await waitFor(() => expect(screen.getByText(/X-Amz-Signature=abc/)).toBeInTheDocument());
  });

  it('NotificationsWorkspace renders messages and creates outbound notification', async () => {
    const user = userEvent.setup();
    const postMock = vi.fn().mockResolvedValue({ id: 'm-2', status: 'Sent' });
    apiSpy = vi.spyOn(apiModule, 'apiClient').mockImplementation(async (ep, opts) => {
      if (ep.startsWith('/notifications/messages')) {
        return { data: [{ id: 'm-1', channel: 'EMAIL', recipient: 'cfo@erp.local', subject: 'Laporan Harian', status: 'Sent', attempt_count: 1 }], page: { number: 1, size: 50, totalElements: 1, totalPages: 1 } } as never;
      }
      if (ep === '/notifications/send' && opts?.method === 'POST') {
        return postMock(ep, opts) as never;
      }
      return { data: [], page: { number: 1, size: 50, totalElements: 0, totalPages: 0 } } as never;
    });

    wrapQuery(<NotificationsWorkspace />);
    await waitFor(() => expect(screen.getByText('cfo@erp.local')).toBeInTheDocument());

    await user.type(screen.getByLabelText('Penerima Email'), 'audit@erp.local');
    await user.type(screen.getByLabelText('Subjek Pesan'), 'Alert');
    await user.type(screen.getByLabelText('Isi Pesan'), 'Periksa audit log');
    await user.click(screen.getByRole('button', { name: /Kirim Pesan/i }));
    await waitFor(() => expect(postMock).toHaveBeenCalledTimes(1));
  });

  it('SettingsWorkspace submits UU PDP Pasal 17 self-deletion request', async () => {
    const user = userEvent.setup();
    apiSpy = vi.spyOn(apiModule, 'apiClient').mockImplementation(async (ep, opts) => {
      if (ep === '/healthz') return { status: 'ok' } as never;
      if (ep === '/users/me/deletion-request' && opts?.method === 'POST') {
        return { userId: 'u-1', username: 'alice', status: 'Suspended', eventType: 'user.privacy.deletion_requested', rowVersion: 2 } as never;
      }
      return {} as never;
    });

    wrapQuery(<SettingsWorkspace />);
    await user.type(screen.getByLabelText('Konfirmasi Username'), 'alice');
    await user.type(screen.getByLabelText('Alasan Penghapusan'), 'Permintaan UU PDP Pasal 17');
    await user.click(screen.getByRole('button', { name: /Ajukan Penghapusan Data/i }));

    await waitFor(() =>
      expect(screen.getByText(/Permintaan diterima \(Suspended · user\.privacy\.deletion_requested\)/)).toBeInTheDocument()
    );
  });
});
