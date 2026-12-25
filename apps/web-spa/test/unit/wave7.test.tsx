import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { I18nextProvider } from 'react-i18next';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ApplicationJobsWorkspace } from '../../src/features/jobs/ApplicationJobsWorkspace';
import { NumberRangesWorkspace } from '../../src/features/jobs/NumberRangesWorkspace';
import { MigrationCockpitWorkspace } from '../../src/features/migration/MigrationCockpitWorkspace';
import { OutputWorkspace } from '../../src/features/output/OutputWorkspace';
import * as apiModule from '../../src/lib/api';
import type { RequestOptions } from '../../src/lib/api';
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

function listOf<T>(items: T[]) {
  return {
    data: items,
    page: { number: 1, size: 100, totalElements: items.length, totalPages: 1 },
  };
}

describe('Gelombang 7: Output Management, Application Jobs, Number Ranges, Migration Cockpit', () => {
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

  it('OutputWorkspace creates a template and renders a pending job', async () => {
    const user = userEvent.setup();
    let templates: Array<Record<string, unknown>> = [];
    const jobs: Array<Record<string, unknown>> = [
      {
        id: 'job-1',
        jobNo: 'OUT-001',
        documentType: 'Invoice',
        entityId: '11111111-1111-1111-1111-111111111111',
        templateId: null,
        channel: 'PRINT',
        recipient: 'finance@contoh.co.id',
        status: 'Pending',
        payload: {},
        reprintCount: 0,
        rowVersion: 2,
      },
    ];
    const calls: Array<{ ep: string; opts?: RequestOptions }> = [];

    apiSpy = vi.spyOn(apiModule, 'apiClient').mockImplementation(async (ep, opts) => {
      calls.push({ ep, opts });
      if (ep === '/output-templates' && (!opts?.method || opts.method === 'GET')) {
        return listOf(templates) as never;
      }
      if (ep === '/output-templates' && opts?.method === 'POST') {
        const body = JSON.parse(String(opts.body)) as Record<string, unknown>;
        const created = { id: 'tpl-1', rowVersion: 1, ...body };
        templates = [created];
        return created as never;
      }
      if (ep === '/output-rules' && (!opts?.method || opts.method === 'GET')) {
        return listOf([]) as never;
      }
      if (ep === '/output-jobs' && (!opts?.method || opts.method === 'GET')) {
        return listOf(jobs) as never;
      }
      if (ep === '/output-jobs/job-1/render' && opts?.method === 'POST') {
        jobs[0] = { ...jobs[0], status: 'Rendered', rowVersion: 3 };
        return jobs[0] as never;
      }
      if (ep === '/output-jobs/job-1/dispatches') {
        return listOf([]) as never;
      }
      return listOf([]) as never;
    });

    wrapQuery(<OutputWorkspace />);
    await waitFor(() => expect(screen.getByText('Belum ada template output')).toBeInTheDocument());

    await user.click(screen.getByRole('button', { name: /Tambah Template/i }));
    await user.type(screen.getByLabelText(/Kode Template/i), 'INV-PDF');
    await user.type(screen.getByLabelText(/Nama Template/i), 'Faktur Penjualan PDF');
    const titleInput = screen.getByLabelText(/Judul Template/i);
    await user.click(titleInput);
    await user.paste('Faktur {{documentNo}}');
    await user.click(screen.getByRole('button', { name: /Simpan Template/i }));

    await waitFor(() => {
      const post = calls.find((c) => c.ep === '/output-templates' && c.opts?.method === 'POST');
      expect(post).toBeTruthy();
      const body = JSON.parse(String(post?.opts?.body)) as Record<string, unknown>;
      expect(body.code).toBe('INV-PDF');
      expect(body.documentType).toBe('PO');
      expect(body.outputFormat).toBe('PDF');
      expect(body.channel).toBe('PRINT');
      expect(body.titleTemplate).toBe('Faktur {{documentNo}}');
      expect(post?.opts?.idempotencyKey).toBeTruthy();
    });

    await waitFor(() => expect(screen.getByText('INV-PDF')).toBeInTheDocument());

    await user.click(screen.getByRole('tab', { name: /Job Output/i }));
    await waitFor(() => expect(screen.getByText('OUT-001')).toBeInTheDocument());
    await user.click(screen.getByRole('button', { name: /Kelola job OUT-001/i }));
    await user.click(await screen.findByRole('button', { name: /Render Dokumen/i }));

    await waitFor(() => {
      const renderCall = calls.find((c) => c.ep === '/output-jobs/job-1/render');
      expect(renderCall?.opts?.method).toBe('POST');
      expect(renderCall?.opts?.ifMatch).toBe('2');
    });
  });

  it('ApplicationJobsWorkspace lists definitions and triggers then completes a scheduled run', async () => {
    const user = userEvent.setup();
    const definitions = [
      {
        id: 'def-1',
        code: 'DEPRECIATION-MONTHLY',
        name: 'Penyusutan Aset Bulanan',
        jobType: 'DEPRECIATION',
        description: '',
        parametersSchema: {},
        isActive: true,
        rowVersion: 1,
        schedule: {
          id: 'sch-1',
          jobDefinitionId: 'def-1',
          cronExpression: '0 2 1 * *',
          timeZone: 'Asia/Jakarta',
          isActive: true,
          rowVersion: 1,
        },
      },
    ];
    const runs: Array<Record<string, unknown>> = [
      {
        id: 'run-1',
        jobDefinitionId: 'def-1',
        runNo: 'RUN-2026-001',
        status: 'Scheduled',
        triggerMode: 'Manual',
        parameters: {},
        reprintCount: 0,
        rowVersion: 5,
      },
    ];
    const calls: Array<{ ep: string; opts?: RequestOptions }> = [];

    apiSpy = vi.spyOn(apiModule, 'apiClient').mockImplementation(async (ep, opts) => {
      calls.push({ ep, opts });
      if (ep === '/job-definitions' && (!opts?.method || opts.method === 'GET')) {
        return listOf(definitions) as never;
      }
      if (ep === '/job-runs' && (!opts?.method || opts.method === 'GET')) {
        return listOf(runs) as never;
      }
      if (ep === '/job-runs/run-1/trigger' && opts?.method === 'POST') {
        runs[0] = { ...runs[0], status: 'Running', rowVersion: 6, startedAt: '2026-12-25T03:00:00Z' };
        return runs[0] as never;
      }
      if (ep === '/job-runs/run-1/complete' && opts?.method === 'POST') {
        runs[0] = {
          ...runs[0],
          status: 'Completed',
          rowVersion: 7,
          finishedAt: '2026-12-25T03:05:00Z',
          resultSummary: { processed: 12 },
        };
        return runs[0] as never;
      }
      if (ep === '/job-runs/run-1/logs') {
        return listOf([]) as never;
      }
      return listOf([]) as never;
    });

    wrapQuery(<ApplicationJobsWorkspace />);
    await waitFor(() => expect(screen.getByText('DEPRECIATION-MONTHLY')).toBeInTheDocument());

    await user.click(screen.getByRole('tab', { name: /Riwayat Run/i }));
    await waitFor(() => expect(screen.getByText('RUN-2026-001')).toBeInTheDocument());
    await user.click(screen.getByRole('button', { name: /Kelola run RUN-2026-001/i }));

    await user.click(await screen.findByRole('button', { name: /Picu Jalankan/i }));
    await waitFor(() => {
      const trigger = calls.find((c) => c.ep === '/job-runs/run-1/trigger');
      expect(trigger?.opts?.method).toBe('POST');
      expect(trigger?.opts?.ifMatch).toBe('5');
    });

    const completeButton = await screen.findByRole('button', { name: /Selesaikan Run/i });
    await waitFor(() => expect(completeButton).toBeEnabled());
    await user.click(completeButton);
    await waitFor(() => {
      const complete = calls.find((c) => c.ep === '/job-runs/run-1/complete');
      expect(complete?.opts?.method).toBe('POST');
      expect(complete?.opts?.ifMatch).toBe('6');
    });
  });

  it('NumberRangesWorkspace allocates the next number with If-Match', async () => {
    const user = userEvent.setup();
    const range = {
      id: 'nr-1',
      objectCode: 'FI_INVOICE',
      name: 'Nomor Faktur Penjualan',
      description: 'Faktur keluar',
      prefix: 'INV-',
      suffix: '',
      padding: 6,
      isActive: true,
      rowVersion: 3,
      intervals: [
        {
          id: 'iv-1',
          objectId: 'nr-1',
          companyCode: 'HLD',
          fiscalYear: 2026,
          numberFrom: 1,
          numberTo: 999999,
          currentNumber: 41,
          isActive: true,
          rowVersion: 2,
        },
      ],
    };
    const calls: Array<{ ep: string; opts?: RequestOptions }> = [];

    apiSpy = vi.spyOn(apiModule, 'apiClient').mockImplementation(async (ep, opts) => {
      calls.push({ ep, opts });
      if (ep === '/number-ranges' && (!opts?.method || opts.method === 'GET')) {
        return listOf([range]) as never;
      }
      if (ep === '/number-ranges/nr-1/next' && opts?.method === 'POST') {
        return {
          objectId: 'nr-1',
          objectCode: 'FI_INVOICE',
          companyCode: 'HLD',
          fiscalYear: 2026,
          number: 42,
          formattedNumber: 'INV-000042',
          numberFrom: 1,
          numberTo: 999999,
          intervalId: 'iv-1',
          intervalRowVersion: 3,
        } as never;
      }
      return listOf([]) as never;
    });

    wrapQuery(<NumberRangesWorkspace />);
    await waitFor(() => expect(screen.getByText('FI_INVOICE')).toBeInTheDocument());
    await user.click(screen.getByRole('button', { name: /Kelola number range FI_INVOICE/i }));
    await user.click(await screen.findByRole('button', { name: /Ambil Nomor$/i }));

    await waitFor(() => expect(screen.getByText(/Nomor terbit: INV-000042/)).toBeInTheDocument());
    const next = calls.find((c) => c.ep === '/number-ranges/nr-1/next');
    expect(next?.opts?.method).toBe('POST');
    expect(next?.opts?.ifMatch).toBe('3');
    expect(JSON.parse(String(next?.opts?.body))).toEqual({ companyCode: 'HLD', fiscalYear: 2026 });
  });

  it('MigrationCockpitWorkspace uploads, validates, simulates, and executes a staging batch', async () => {
    const user = userEvent.setup();
    const project = {
      id: 'p-1',
      code: 'MIG-PELANGGAN',
      name: 'Migrasi Pelanggan',
      description: '',
      sourceType: 'CSV',
      status: 'Draft',
      metadata: {},
      createdAt: '2026-12-20T10:00:00Z',
      updatedAt: '2026-12-20T10:00:00Z',
      rowVersion: 1,
    };
    const mapping = {
      id: 'o-1',
      projectId: 'p-1',
      objectType: 'CUSTOMER',
      sourceObject: 'legacy_customers',
      targetObject: 'business_partners',
      mappingConfig: { requiredFields: ['customer_id', 'name'], uniqueFields: ['customer_id'] },
      isActive: true,
      rowVersion: 1,
    };
    let batch: Record<string, unknown> = {
      id: 'b-1',
      projectId: 'p-1',
      mappingId: 'o-1',
      batchNo: 'MB-001',
      status: 'Uploaded',
      sourceFormat: 'JSON',
      rowCount: 0,
      validCount: 0,
      errorCount: 0,
      warningCount: 0,
      summary: {},
      uploadedAt: '2026-12-25T02:00:00Z',
      rowVersion: 1,
    };
    const calls: Array<{ ep: string; opts?: RequestOptions }> = [];

    apiSpy = vi.spyOn(apiModule, 'apiClient').mockImplementation(async (ep, opts) => {
      calls.push({ ep, opts });
      if (ep === '/migration-projects' && (!opts?.method || opts.method === 'GET')) {
        return listOf([project]) as never;
      }
      if (ep === '/migration-objects' && (!opts?.method || opts.method === 'GET')) {
        return listOf([mapping]) as never;
      }
      if (ep === '/staging-batches' && (!opts?.method || opts.method === 'GET')) {
        return listOf([batch]) as never;
      }
      if (ep === '/staging-batches/b-1/upload' && opts?.method === 'POST') {
        const body = JSON.parse(String(opts.body)) as { rows: unknown[] };
        batch = { ...batch, status: 'Uploaded', rowCount: body.rows.length, rowVersion: 2 };
        return batch as never;
      }
      if (ep === '/staging-batches/b-1/validate' && opts?.method === 'POST') {
        batch = { ...batch, status: 'Validated', validCount: 1, validatedAt: '2026-12-25T02:05:00Z', rowVersion: 3 };
        return batch as never;
      }
      if (ep === '/staging-batches/b-1/simulate' && opts?.method === 'POST') {
        batch = { ...batch, status: 'Simulated', simulatedAt: '2026-12-25T02:06:00Z', rowVersion: 4 };
        return batch as never;
      }
      if (ep === '/staging-batches/b-1/execute' && opts?.method === 'POST') {
        batch = { ...batch, status: 'Executed', executedAt: '2026-12-25T02:07:00Z', rowVersion: 5 };
        return batch as never;
      }
      if (ep === '/staging-batches/b-1/errors') {
        return listOf([
          {
            id: 'err-1',
            batchId: 'b-1',
            rowNo: 1,
            field: 'customer_id',
            code: 'REQUIRED_FIELD',
            message: 'field customer_id wajib diisi',
            severity: 'Error',
            createdAt: '2026-12-25T02:05:00Z',
          },
        ]) as never;
      }
      return listOf([]) as never;
    });

    wrapQuery(<MigrationCockpitWorkspace />);
    await waitFor(() => expect(screen.getByText('MIG-PELANGGAN')).toBeInTheDocument());

    await user.click(screen.getByRole('tab', { name: /Pemetaan Objek/i }));
    await waitFor(() => expect(screen.getByText('CUSTOMER')).toBeInTheDocument());

    await user.click(screen.getByRole('tab', { name: /Staging Batch/i }));
    await waitFor(() => expect(screen.getByText('MB-001')).toBeInTheDocument());
    await user.click(screen.getByRole('button', { name: /Kelola batch MB-001/i }));

    await waitFor(() => expect(screen.getByText('REQUIRED_FIELD')).toBeInTheDocument());
    await user.click(screen.getByLabelText(/Isi Data/i));
    await user.paste('[{"customer_id":"C001","name":"PT Contoh Abadi"}]');
    await user.click(screen.getByRole('button', { name: /Unggah Baris/i }));

    await waitFor(() => {
      const upload = calls.find((c) => c.ep === '/staging-batches/b-1/upload');
      expect(upload?.opts?.ifMatch).toBe('1');
      expect(JSON.parse(String(upload?.opts?.body))).toEqual({
        rows: [{ data: { customer_id: 'C001', name: 'PT Contoh Abadi' } }],
      });
    });

    const validateButton = screen.getByRole('button', { name: /Validasi Baris/i });
    await waitFor(() => expect(validateButton).toBeEnabled());
    await user.click(validateButton);
    await waitFor(() => {
      const validate = calls.find((c) => c.ep === '/staging-batches/b-1/validate');
      expect(validate?.opts?.ifMatch).toBe('2');
    });

    const simulateButton = screen.getByRole('button', { name: /Simulasikan/i });
    await waitFor(() => expect(simulateButton).toBeEnabled());
    await user.click(simulateButton);
    await waitFor(() => {
      const simulate = calls.find((c) => c.ep === '/staging-batches/b-1/simulate');
      expect(simulate?.opts?.ifMatch).toBe('3');
    });

    const executeButton = screen.getByRole('button', { name: /Eksekusi/i });
    await waitFor(() => expect(executeButton).toBeEnabled());
    await user.click(executeButton);
    await waitFor(() => {
      const execute = calls.find((c) => c.ep === '/staging-batches/b-1/execute');
      expect(execute?.opts?.ifMatch).toBe('4');
    });
  });
});
