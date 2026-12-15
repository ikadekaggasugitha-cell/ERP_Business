import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Archive, Download, FileText, History } from 'lucide-react';
import { PageHeader } from '../../components/layout/PageHeader';
import { Button } from '../../components/ui/Button';
import { DomainErrorBoundary } from '../../components/ui/DomainErrorBoundary';
import { Input } from '../../components/ui/Input';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { apiClient, ApiClientError, unwrapListResponse } from '../../lib/api';
import { useAuthStore } from '../../store/auth-store';
import { useUiStore } from '../../store/ui-store';
import type { ListEnvelope } from '../../types';

interface DocumentItem {
  id: string;
  documentNo: string;
  title: string;
  category: string;
  mimeType: string;
  sizeBytes: number;
  storageBucket: string;
  storageKey: string;
  currentVersion: number;
  status: string;
  rowVersion: number;
}

interface DocumentVersionItem {
  id: string;
  documentId: string;
  versionNo: number;
  storageKey: string;
  changeNote?: string | null;
}

export function DocumentsWorkspace() {
  const activeOrg = useAuthStore((s) => s.activeOrg);
  return (
    <DomainErrorBoundary resetKey={activeOrg?.id}>
      <DocumentsWorkspaceInner orgId={activeOrg?.id} />
    </DomainErrorBoundary>
  );
}

function DocumentsWorkspaceInner({ orgId }: { orgId?: string }) {
  const queryClient = useQueryClient();
  const isDemoSession = useAuthStore((s) => s.isDemoSession);
  const locale = useUiStore((s) => s.locale);
  const isId = locale === 'id';

  const [docNo, setDocNo] = useState('');
  const [title, setTitle] = useState('');
  const [category, setCategory] = useState('Finance');
  const [storageKey, setStorageKey] = useState('');
  const [selectedDoc, setSelectedDoc] = useState<DocumentItem | null>(null);
  const [newVerKey, setNewVerKey] = useState('');
  const [changeNote, setChangeNote] = useState('');
  const [presignedLink, setPresignedLink] = useState<string | null>(null);
  const [feedback, setFeedback] = useState<string | null>(null);

  const docsQuery = useQuery({
    queryKey: ['documents', orgId],
    queryFn: () => apiClient<ListEnvelope<DocumentItem>>('/documents?page=1&size=50'),
  });

  const versionsQuery = useQuery({
    queryKey: ['documents', 'versions', selectedDoc?.id],
    enabled: Boolean(selectedDoc?.id),
    queryFn: () => apiClient<ListEnvelope<DocumentVersionItem>>(`/documents/${selectedDoc!.id}/versions`),
  });

  const createDocMutation = useMutation({
    mutationFn: () =>
      apiClient<DocumentItem>('/documents', {
        method: 'POST',
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify({
          documentNo: docNo.trim(),
          title: title.trim(),
          category: category.trim() || 'General',
          mimeType: 'application/pdf',
          sizeBytes: 1024,
          storageKey: storageKey.trim(),
        }),
      }),
    onSuccess: (created) => {
      setDocNo('');
      setTitle('');
      setStorageKey('');
      setFeedback(`Dokumen ${created.documentNo} terdaftar (v${created.currentVersion}).`);
      void queryClient.invalidateQueries({ queryKey: ['documents'] });
    },
    onError: (err) => {
      setFeedback(err instanceof ApiClientError ? err.message : 'Gagal mendaftarkan dokumen.');
    },
  });

  const addVersionMutation = useMutation({
    mutationFn: (doc: DocumentItem) =>
      apiClient<{ versionNo: number }>(`/documents/${doc.id}/versions`, {
        method: 'POST',
        idempotencyKey: crypto.randomUUID(),
        ifMatch: String(doc.rowVersion),
        body: JSON.stringify({
          storageKey: newVerKey.trim(),
          mimeType: doc.mimeType,
          sizeBytes: doc.sizeBytes,
          changeNote: changeNote.trim(),
        }),
      }),
    onSuccess: (res) => {
      setNewVerKey('');
      setChangeNote('');
      setFeedback(`Versi baru v${res.versionNo} berhasil ditambahkan.`);
      void queryClient.invalidateQueries({ queryKey: ['documents'] });
    },
  });

  const archiveMutation = useMutation({
    mutationFn: (doc: DocumentItem) =>
      apiClient(`/documents/${doc.id}`, {
        method: 'DELETE',
        ifMatch: String(doc.rowVersion),
      }),
    onSuccess: () => {
      setSelectedDoc(null);
      void queryClient.invalidateQueries({ queryKey: ['documents'] });
    },
  });

  const handleDownloadUrl = async (docId: string) => {
    try {
      const res = await apiClient<{ url: string; expiresAt: string }>(`/documents/${docId}/download-url`);
      setPresignedLink(res.url);
    } catch (err) {
      setFeedback(err instanceof ApiClientError ? err.message : 'Gagal membuat presigned URL.');
    }
  };

  const documents = unwrapListResponse(docsQuery.data).items;
  const versions = unwrapListResponse(versionsQuery.data).items;

  return (
    <div className="space-y-6">
      <PageHeader
        breadcrumbs={[{ label: 'MDG / DMS' }, { label: isId ? 'Manajemen Dokumen' : 'Document Management' }]}
        title={isId ? 'Manajemen Dokumen & Arsip S3' : 'Document Management System (DMS)'}
        moduleCode="BC-DMS"
        subtitle={
          isId
            ? 'Registrasi dokumen bisnis, kontrol versi, arsip terisolasi tenant, dan presigned URL AWS SigV4.'
            : 'Register business documents, track revisions, archive records, and issue SigV4 presigned S3 URLs.'
        }
      />

      <section className="rounded-xl border border-border bg-surface p-5 shadow-[var(--shadow-card)] space-y-4">
        <div className="flex items-center gap-2 text-sm font-semibold text-[var(--text-primary)]">
          <FileText className="h-4 w-4 text-brand-600" />
          {isId ? 'Daftarkan Dokumen Baru' : 'Register New Document'}
        </div>
        <form
          className="grid grid-cols-1 gap-3 md:grid-cols-5"
          onSubmit={(e) => {
            e.preventDefault();
            setFeedback(null);
            createDocMutation.mutate();
          }}
        >
          <Input aria-label="No Dokumen" value={docNo} onChange={(e) => setDocNo(e.target.value)} placeholder="DOC-2026-001" disabled={isDemoSession} />
          <Input aria-label="Judul Dokumen" value={title} onChange={(e) => setTitle(e.target.value)} placeholder="Kontrak Vendor Q4" disabled={isDemoSession} />
          <Input aria-label="Kategori" value={category} onChange={(e) => setCategory(e.target.value)} placeholder="Finance" disabled={isDemoSession} />
          <Input aria-label="Storage Key" value={storageKey} onChange={(e) => setStorageKey(e.target.value)} placeholder="contracts/q4.pdf" disabled={isDemoSession} />
          <Button type="submit" disabled={isDemoSession || createDocMutation.isPending || !title.trim()}>
            {isId ? 'Daftarkan' : 'Register'}
          </Button>
        </form>
        {feedback && <p className="text-xs text-[var(--text-secondary)]">{feedback}</p>}
        {presignedLink && (
          <div className="rounded-lg border border-border-subtle bg-surface-alt p-2.5 font-mono text-xs break-all">
            Presigned URL: {presignedLink}
          </div>
        )}
      </section>

      <section className="rounded-xl border border-border bg-surface p-5 shadow-[var(--shadow-card)]">
        <div className="overflow-x-auto">
          <table className="w-full text-left text-sm">
            <thead>
              <tr className="border-b border-border text-xs text-[var(--text-muted)]">
                <th className="py-2 pr-4">No. Dokumen</th>
                <th className="py-2 pr-4">Judul</th>
                <th className="py-2 pr-4">Kategori</th>
                <th className="py-2 pr-4">Versi</th>
                <th className="py-2 pr-4">Status</th>
                <th className="py-2">Aksi</th>
              </tr>
            </thead>
            <tbody>
              {documents.map((doc) => (
                <tr key={doc.id} className="border-b border-border-subtle">
                  <td className="py-2 pr-4 font-mono text-xs font-semibold">{doc.documentNo}</td>
                  <td className="py-2 pr-4">{doc.title}</td>
                  <td className="py-2 pr-4 text-xs">{doc.category}</td>
                  <td className="py-2 pr-4 font-mono text-xs tabular-nums">v{doc.currentVersion}</td>
                  <td className="py-2 pr-4">
                    <StatusBadge status={doc.status} />
                  </td>
                  <td className="py-2 flex flex-wrap gap-1.5">
                    <Button size="sm" variant="outline" onClick={() => setSelectedDoc(doc)}>
                      <History className="mr-1 h-3.5 w-3.5" />
                      Versi
                    </Button>
                    <Button size="sm" variant="outline" onClick={() => void handleDownloadUrl(doc.id)}>
                      <Download className="mr-1 h-3.5 w-3.5" />
                      URL S3
                    </Button>
                    <Button size="sm" variant="outline" disabled={isDemoSession} onClick={() => archiveMutation.mutate(doc)}>
                      <Archive className="mr-1 h-3.5 w-3.5" />
                      Arsip
                    </Button>
                  </td>
                </tr>
              ))}
              {documents.length === 0 && (
                <tr>
                  <td colSpan={6} className="py-4 text-center text-xs text-[var(--text-muted)]">
                    {docsQuery.isLoading ? 'Memuat dokumen...' : 'Belum ada dokumen terdaftar.'}
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </section>

      {selectedDoc && (
        <section className="rounded-xl border border-border bg-surface p-5 shadow-[var(--shadow-card)] space-y-3">
          <div className="flex items-center justify-between">
            <h2 className="text-sm font-semibold">
              Riwayat Versi — {selectedDoc.documentNo} ({selectedDoc.title})
            </h2>
            <Button size="sm" variant="outline" onClick={() => setSelectedDoc(null)}>
              Tutup
            </Button>
          </div>
          <form
            className="grid grid-cols-1 gap-3 md:grid-cols-3"
            onSubmit={(e) => {
              e.preventDefault();
              addVersionMutation.mutate(selectedDoc);
            }}
          >
            <Input aria-label="Storage Key Versi Baru" value={newVerKey} onChange={(e) => setNewVerKey(e.target.value)} placeholder="contracts/q4-v2.pdf" disabled={isDemoSession} />
            <Input aria-label="Catatan Perubahan" value={changeNote} onChange={(e) => setChangeNote(e.target.value)} placeholder="Revisi pasal SLA" disabled={isDemoSession} />
            <Button type="submit" disabled={isDemoSession || addVersionMutation.isPending || !newVerKey.trim()}>
              Tambah Versi
            </Button>
          </form>
          <ul className="divide-y divide-border-subtle text-xs">
            {versions.map((v) => (
              <li key={v.id} className="py-1.5 flex justify-between gap-4">
                <span className="font-mono font-semibold">v{v.versionNo} · {v.storageKey}</span>
                <span className="text-[var(--text-muted)]">{v.changeNote ?? '—'}</span>
              </li>
            ))}
          </ul>
        </section>
      )}
    </div>
  );
}
