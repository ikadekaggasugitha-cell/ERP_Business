import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Globe2, Languages } from 'lucide-react';
import { PageHeader } from '../../components/layout/PageHeader';
import { Button } from '../../components/ui/Button';
import { DomainErrorBoundary } from '../../components/ui/DomainErrorBoundary';
import { Input } from '../../components/ui/Input';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { apiClient, ApiClientError, unwrapListResponse } from '../../lib/api';
import { useAuthStore } from '../../store/auth-store';
import { useUiStore } from '../../store/ui-store';
import type { ListEnvelope } from '../../types';

interface LanguageItem {
  id: string;
  code: string;
  name: string;
  isActive: boolean;
  isFallback: boolean;
  isSystem: boolean;
  rowVersion: number;
}

interface LocaleFormatItem {
  id: string;
  localeCode: string;
  dateFormat: string;
  numberFormat: string;
  currencyFormat: string;
  isSystem: boolean;
  rowVersion: number;
}

interface TranslationBundle {
  languageCode: string;
  entries: Record<string, string>;
  count: number;
}

type LocTab = 'languages' | 'formats' | 'bundles';

export function LocalizationWorkspace() {
  const activeOrg = useAuthStore((s) => s.activeOrg);
  return (
    <DomainErrorBoundary resetKey={activeOrg?.id}>
      <LocalizationWorkspaceInner orgId={activeOrg?.id} />
    </DomainErrorBoundary>
  );
}

function LocalizationWorkspaceInner({ orgId }: { orgId?: string }) {
  const queryClient = useQueryClient();
  const isDemoSession = useAuthStore((s) => s.isDemoSession);
  const locale = useUiStore((s) => s.locale);
  const isId = locale === 'id';

  const [tab, setTab] = useState<LocTab>('languages');
  const [langCode, setLangCode] = useState('');
  const [langName, setLangName] = useState('');
  const [bundleLang, setBundleLang] = useState('id');
  const [feedback, setFeedback] = useState<string | null>(null);

  const languagesQuery = useQuery({
    queryKey: ['localization-languages', orgId],
    queryFn: () => apiClient<ListEnvelope<LanguageItem>>('/languages?page=1&size=50'),
  });

  const formatsQuery = useQuery({
    queryKey: ['localization-formats', orgId],
    enabled: tab === 'formats',
    queryFn: () => apiClient<ListEnvelope<LocaleFormatItem>>('/locale-formats?page=1&size=50'),
  });

  const bundleQuery = useQuery({
    queryKey: ['localization-translations', orgId, bundleLang],
    enabled: tab === 'bundles' && bundleLang.trim() !== '',
    queryFn: () => apiClient<TranslationBundle>(`/translation-bundles/${encodeURIComponent(bundleLang.trim())}`),
  });

  const createLanguageMutation = useMutation({
    mutationFn: () =>
      apiClient<LanguageItem>('/languages', {
        method: 'POST',
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify({ code: langCode.trim(), name: langName.trim(), isActive: true, isFallback: false }),
      }),
    onSuccess: (created) => {
      setLangCode('');
      setLangName('');
      setFeedback(`Bahasa ${created.code} (${created.name}) ditambahkan.`);
      void queryClient.invalidateQueries({ queryKey: ['localization-languages'] });
    },
    onError: (err) => {
      setFeedback(err instanceof ApiClientError ? err.message : 'Gagal menambahkan bahasa.');
    },
  });

  const languages = unwrapListResponse(languagesQuery.data).items;
  const formats = unwrapListResponse(formatsQuery.data).items;
  const bundleEntries = Object.entries(bundleQuery.data?.entries ?? {});

  return (
    <div className="space-y-6">
      <PageHeader
        breadcrumbs={[{ label: 'BC / Basis' }, { label: isId ? 'Lokalisasi & Bahasa' : 'Localization & i18n' }]}
        title={isId ? 'Lokalisasi & Master Bahasa' : 'Localization & Languages'}
        moduleCode="BC-LOC"
        subtitle={
          isId
            ? 'Kelola daftar bahasa aktif, format angka/tanggal regional, serta bundle terjemahan tenant.'
            : 'Manage active languages, regional number/date formats, and tenant translation bundles.'
        }
      />

      <div className="flex flex-wrap gap-2">
        {(['languages', 'formats', 'bundles'] as const).map((t) => (
          <Button key={t} size="sm" variant={tab === t ? 'primary' : 'outline'} onClick={() => setTab(t)}>
            {t === 'languages' ? (isId ? 'Bahasa' : 'Languages') : t === 'formats' ? (isId ? 'Format Lokal' : 'Locale Formats') : (isId ? 'Bundle Terjemahan' : 'Translation Bundle')}
          </Button>
        ))}
      </div>

      {tab === 'languages' && (
        <section className="rounded-xl border border-border bg-surface p-5 shadow-[var(--shadow-card)] space-y-4">
          <div className="flex items-center gap-2 text-sm font-semibold text-[var(--text-primary)]">
            <Globe2 className="h-4 w-4 text-brand-600" />
            {isId ? 'Bahasa Terdaftar' : 'Registered Languages'}
          </div>
          <form
            className="grid grid-cols-1 gap-3 md:grid-cols-3"
            onSubmit={(e) => {
              e.preventDefault();
              setFeedback(null);
              createLanguageMutation.mutate();
            }}
          >
            <Input
              aria-label="Kode Bahasa"
              value={langCode}
              onChange={(e) => setLangCode(e.target.value)}
              placeholder="jp / sg-en"
              disabled={isDemoSession}
            />
            <Input
              aria-label="Nama Bahasa"
              value={langName}
              onChange={(e) => setLangName(e.target.value)}
              placeholder="Japanese"
              disabled={isDemoSession}
            />
            <Button type="submit" disabled={isDemoSession || createLanguageMutation.isPending || !langCode.trim() || !langName.trim()}>
              {isId ? 'Tambah Bahasa' : 'Add Language'}
            </Button>
          </form>
          {feedback && <p className="text-xs text-[var(--text-secondary)]">{feedback}</p>}
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead>
                <tr className="border-b border-border text-xs text-[var(--text-muted)]">
                  <th className="py-2 pr-4">Kode</th>
                  <th className="py-2 pr-4">Nama</th>
                  <th className="py-2 pr-4">Status</th>
                  <th className="py-2">Fallback</th>
                </tr>
              </thead>
              <tbody>
                {languages.map((item) => (
                  <tr key={item.id} className="border-b border-border-subtle">
                    <td className="py-2 pr-4 font-mono text-xs font-semibold">{item.code}</td>
                    <td className="py-2 pr-4">{item.name}</td>
                    <td className="py-2 pr-4">
                      <StatusBadge status={item.isActive ? 'ACTIVE' : 'INACTIVE'} />
                    </td>
                    <td className="py-2 font-mono text-xs">{item.isFallback ? 'Fallback' : '—'}</td>
                  </tr>
                ))}
                {languages.length === 0 && (
                  <tr>
                    <td colSpan={4} className="py-4 text-center text-xs text-[var(--text-muted)]">
                      {languagesQuery.isLoading ? 'Memuat daftar bahasa...' : 'Belum ada data bahasa.'}
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>
        </section>
      )}

      {tab === 'formats' && (
        <section className="rounded-xl border border-border bg-surface p-5 shadow-[var(--shadow-card)]">
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead>
                <tr className="border-b border-border text-xs text-[var(--text-muted)]">
                  <th className="py-2 pr-4">Locale</th>
                  <th className="py-2 pr-4">Format Tanggal</th>
                  <th className="py-2 pr-4">Format Angka</th>
                  <th className="py-2">Format Mata Uang</th>
                </tr>
              </thead>
              <tbody>
                {formats.map((f) => (
                  <tr key={f.id} className="border-b border-border-subtle">
                    <td className="py-2 pr-4 font-mono text-xs font-semibold">{f.localeCode}</td>
                    <td className="py-2 pr-4 font-mono text-xs">{f.dateFormat}</td>
                    <td className="py-2 pr-4 font-mono text-xs">{f.numberFormat}</td>
                    <td className="py-2 font-mono text-xs">{f.currencyFormat}</td>
                  </tr>
                ))}
                {formats.length === 0 && (
                  <tr>
                    <td colSpan={4} className="py-4 text-center text-xs text-[var(--text-muted)]">
                      {formatsQuery.isLoading ? 'Memuat format lokal...' : 'Belum ada format lokal.'}
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>
        </section>
      )}

      {tab === 'bundles' && (
        <section className="rounded-xl border border-border bg-surface p-5 shadow-[var(--shadow-card)] space-y-4">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div className="flex items-center gap-2 text-sm font-semibold text-[var(--text-primary)]">
              <Languages className="h-4 w-4 text-brand-600" />
              {isId ? 'Pratinjau Bundle Terjemahan' : 'Translation Bundle Preview'}
            </div>
            <div className="w-40">
              <Input aria-label="Filter Kode Bundle" value={bundleLang} onChange={(e) => setBundleLang(e.target.value)} placeholder="id / en" />
            </div>
          </div>
          <div className="max-h-72 overflow-y-auto divide-y divide-border-subtle text-xs">
            {bundleEntries.map(([k, v]) => (
              <div key={k} className="flex justify-between gap-4 py-1.5">
                <span className="font-mono text-[var(--text-muted)]">{k}</span>
                <span className="text-[var(--text-primary)]">{v}</span>
              </div>
            ))}
            {bundleEntries.length === 0 && (
              <p className="py-4 text-center text-[var(--text-muted)]">
                {bundleQuery.isLoading ? 'Memuat bundle...' : 'Tidak ada entri terjemahan.'}
              </p>
            )}
          </div>
        </section>
      )}
    </div>
  );
}
