import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { BellRing, RefreshCw, Send, Webhook } from 'lucide-react';
import { PageHeader } from '../../components/layout/PageHeader';
import { Button } from '../../components/ui/Button';
import { DomainErrorBoundary } from '../../components/ui/DomainErrorBoundary';
import { Input } from '../../components/ui/Input';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { apiClient, ApiClientError, unwrapListResponse } from '../../lib/api';
import { useAuthStore } from '../../store/auth-store';
import { useUiStore } from '../../store/ui-store';
import type { ListEnvelope } from '../../types';

interface TemplateItem {
  id: string;
  code: string;
  channel: string;
  subject_template: string;
  body_template: string;
  is_active: boolean;
  row_version: number;
}

interface MessageItem {
  id: string;
  template_code?: string | null;
  channel: string;
  recipient: string;
  subject: string;
  status: string;
  attempt_count: number;
}

interface WebhookEndpointItem {
  id: string;
  name: string;
  target_url: string;
  event_types: string[];
  is_active: boolean;
  row_version: number;
}

interface WebhookDeliveryItem {
  id: string;
  endpoint_id: string;
  event_type: string;
  status: string;
  attempt_count: number;
  max_attempts: number;
  http_status?: number | null;
  last_error?: string | null;
  row_version: number;
}

type NtfTab = 'templates' | 'messages' | 'endpoints' | 'deliveries';

export function NotificationsWorkspace() {
  const activeOrg = useAuthStore((s) => s.activeOrg);
  return (
    <DomainErrorBoundary resetKey={activeOrg?.id}>
      <NotificationsWorkspaceInner orgId={activeOrg?.id} />
    </DomainErrorBoundary>
  );
}

function NotificationsWorkspaceInner({ orgId }: { orgId?: string }) {
  const queryClient = useQueryClient();
  const isDemoSession = useAuthStore((s) => s.isDemoSession);
  const locale = useUiStore((s) => s.locale);
  const isId = locale === 'id';

  const [tab, setTab] = useState<NtfTab>('messages');
  const [feedback, setFeedback] = useState<string | null>(null);

  const [tplCode, setTplCode] = useState('');
  const [tplSubject, setTplSubject] = useState('');
  const [tplBody, setTplBody] = useState('');

  const [recipient, setRecipient] = useState('');
  const [msgSubject, setMsgSubject] = useState('');
  const [msgBody, setMsgBody] = useState('');

  const [epName, setEpName] = useState('');
  const [epUrl, setEpUrl] = useState('');
  const [epSecret, setEpSecret] = useState('');

  const templatesQuery = useQuery({
    queryKey: ['notification-templates', orgId],
    enabled: tab === 'templates',
    queryFn: () => apiClient<ListEnvelope<TemplateItem>>('/notifications/templates?page=1&size=50'),
  });

  const messagesQuery = useQuery({
    queryKey: ['notification-messages', orgId],
    enabled: tab === 'messages',
    queryFn: () => apiClient<ListEnvelope<MessageItem>>('/notifications/messages?page=1&size=50'),
  });

  const endpointsQuery = useQuery({
    queryKey: ['webhook-endpoints', orgId],
    enabled: tab === 'endpoints',
    queryFn: () => apiClient<ListEnvelope<WebhookEndpointItem>>('/webhooks/endpoints?page=1&size=50'),
  });

  const deliveriesQuery = useQuery({
    queryKey: ['webhook-deliveries', orgId],
    enabled: tab === 'deliveries',
    queryFn: () => apiClient<ListEnvelope<WebhookDeliveryItem>>('/webhooks/deliveries?page=1&size=50'),
  });

  const createTplMutation = useMutation({
    mutationFn: () =>
      apiClient('/notifications/templates', {
        method: 'POST',
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify({ code: tplCode.trim(), channel: 'EMAIL', subjectTemplate: tplSubject.trim(), bodyTemplate: tplBody.trim() }),
      }),
    onSuccess: () => {
      setTplCode('');
      setTplSubject('');
      setTplBody('');
      setFeedback('Template notifikasi dibuat.');
      void queryClient.invalidateQueries({ queryKey: ['notification-templates'] });
    },
    onError: (err) => setFeedback(err instanceof ApiClientError ? err.message : 'Gagal membuat template.'),
  });

  const sendMsgMutation = useMutation({
    mutationFn: () =>
      apiClient('/notifications/send', {
        method: 'POST',
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify({ channel: 'EMAIL', recipient: recipient.trim(), subject: msgSubject.trim(), body: msgBody.trim() }),
      }),
    onSuccess: () => {
      setRecipient('');
      setMsgSubject('');
      setMsgBody('');
      setFeedback('Notifikasi dikirim / diantrekan.');
      void queryClient.invalidateQueries({ queryKey: ['notification-messages'] });
    },
    onError: (err) => setFeedback(err instanceof ApiClientError ? err.message : 'Gagal mengirim notifikasi.'),
  });

  const createEpMutation = useMutation({
    mutationFn: () =>
      apiClient('/webhooks/endpoints', {
        method: 'POST',
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify({ name: epName.trim(), targetUrl: epUrl.trim(), signingSecret: epSecret.trim(), eventTypes: ['gl.journal.posted'] }),
      }),
    onSuccess: () => {
      setEpName('');
      setEpUrl('');
      setEpSecret('');
      setFeedback('Webhook endpoint didaftarkan.');
      void queryClient.invalidateQueries({ queryKey: ['webhook-endpoints'] });
    },
    onError: (err) => setFeedback(err instanceof ApiClientError ? err.message : 'Gagal mendaftarkan webhook.'),
  });

  const deleteEpMutation = useMutation({
    mutationFn: (ep: WebhookEndpointItem) =>
      apiClient(`/webhooks/endpoints/${ep.id}`, { method: 'DELETE', ifMatch: String(ep.row_version) }),
    onSuccess: () => void queryClient.invalidateQueries({ queryKey: ['webhook-endpoints'] }),
  });

  const retryDeliveryMutation = useMutation({
    mutationFn: (d: WebhookDeliveryItem) =>
      apiClient(`/webhooks/deliveries/${d.id}/retry`, { method: 'POST', ifMatch: String(d.row_version) }),
    onSuccess: () => void queryClient.invalidateQueries({ queryKey: ['webhook-deliveries'] }),
  });

  const templates = unwrapListResponse(templatesQuery.data).items;
  const messages = unwrapListResponse(messagesQuery.data).items;
  const endpoints = unwrapListResponse(endpointsQuery.data).items;
  const deliveries = unwrapListResponse(deliveriesQuery.data).items;

  return (
    <div className="space-y-6">
      <PageHeader
        breadcrumbs={[{ label: 'BC / Basis' }, { label: isId ? 'Notifikasi & Webhook' : 'Notifications & Webhooks' }]}
        title={isId ? 'Layanan Notifikasi & Mesin Webhook' : 'Notifications & Webhook Engine'}
        moduleCode="BC-NTF"
        subtitle={
          isId
            ? 'Kelola template SMTP/WhatsApp/Push, riwayat pengiriman pesan, registrasi webhook HMAC, serta retry DLQ.'
            : 'Manage notification templates, outbound dispatches, HMAC webhook endpoints, and DLQ delivery retries.'
        }
      />

      <div className="flex flex-wrap gap-2">
        {(['messages', 'templates', 'endpoints', 'deliveries'] as const).map((t) => (
          <Button key={t} size="sm" variant={tab === t ? 'primary' : 'outline'} onClick={() => { setTab(t); setFeedback(null); }}>
            {t === 'messages' ? 'Pesan & Kirim' : t === 'templates' ? 'Template' : t === 'endpoints' ? 'Webhook Endpoints' : 'Deliveries & Retry'}
          </Button>
        ))}
      </div>

      {feedback && <p className="text-xs font-medium text-[var(--text-secondary)]">{feedback}</p>}

      {tab === 'messages' && (
        <section className="rounded-xl border border-border bg-surface p-5 shadow-[var(--shadow-card)] space-y-4">
          <div className="flex items-center gap-2 text-sm font-semibold">
            <Send className="h-4 w-4 text-brand-600" />
            Kirim Notifikasi Email
          </div>
          <form
            className="grid grid-cols-1 gap-3 md:grid-cols-4"
            onSubmit={(e) => {
              e.preventDefault();
              sendMsgMutation.mutate();
            }}
          >
            <Input aria-label="Penerima Email" value={recipient} onChange={(e) => setRecipient(e.target.value)} placeholder="finance@erp.local" disabled={isDemoSession} />
            <Input aria-label="Subjek Pesan" value={msgSubject} onChange={(e) => setMsgSubject(e.target.value)} placeholder="Subjek notifikasi" disabled={isDemoSession} />
            <Input aria-label="Isi Pesan" value={msgBody} onChange={(e) => setMsgBody(e.target.value)} placeholder="Isi pesan ringkas..." disabled={isDemoSession} />
            <Button type="submit" disabled={isDemoSession || sendMsgMutation.isPending || !recipient.trim()}>
              Kirim Pesan
            </Button>
          </form>
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead>
                <tr className="border-b border-border text-xs text-[var(--text-muted)]">
                  <th className="py-2 pr-4">Channel</th>
                  <th className="py-2 pr-4">Penerima</th>
                  <th className="py-2 pr-4">Subjek</th>
                  <th className="py-2">Status</th>
                </tr>
              </thead>
              <tbody>
                {messages.map((m) => (
                  <tr key={m.id} className="border-b border-border-subtle">
                    <td className="py-2 pr-4 font-mono text-xs">{m.channel}</td>
                    <td className="py-2 pr-4">{m.recipient}</td>
                    <td className="py-2 pr-4">{m.subject}</td>
                    <td className="py-2"><StatusBadge status={m.status} /></td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>
      )}

      {tab === 'templates' && (
        <section className="rounded-xl border border-border bg-surface p-5 shadow-[var(--shadow-card)] space-y-4">
          <div className="flex items-center gap-2 text-sm font-semibold">
            <BellRing className="h-4 w-4 text-brand-600" />
            Template Notifikasi
          </div>
          <form
            className="grid grid-cols-1 gap-3 md:grid-cols-4"
            onSubmit={(e) => {
              e.preventDefault();
              createTplMutation.mutate();
            }}
          >
            <Input aria-label="Kode Template" value={tplCode} onChange={(e) => setTplCode(e.target.value)} placeholder="INVOICE_DUE" disabled={isDemoSession} />
            <Input aria-label="Template Subjek" value={tplSubject} onChange={(e) => setTplSubject(e.target.value)} placeholder="Tagihan Jatuh Tempo" disabled={isDemoSession} />
            <Input aria-label="Template Isi" value={tplBody} onChange={(e) => setTplBody(e.target.value)} placeholder="Halo, mohon periksa faktur..." disabled={isDemoSession} />
            <Button type="submit" disabled={isDemoSession || createTplMutation.isPending || !tplCode.trim()}>
              Simpan Template
            </Button>
          </form>
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead>
                <tr className="border-b border-border text-xs text-[var(--text-muted)]">
                  <th className="py-2 pr-4">Kode</th>
                  <th className="py-2 pr-4">Channel</th>
                  <th className="py-2 pr-4">Subjek</th>
                  <th className="py-2">Status</th>
                </tr>
              </thead>
              <tbody>
                {templates.map((t) => (
                  <tr key={t.id} className="border-b border-border-subtle">
                    <td className="py-2 pr-4 font-mono text-xs font-semibold">{t.code}</td>
                    <td className="py-2 pr-4 font-mono text-xs">{t.channel}</td>
                    <td className="py-2 pr-4">{t.subject_template}</td>
                    <td className="py-2"><StatusBadge status={t.is_active ? 'ACTIVE' : 'INACTIVE'} /></td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>
      )}

      {tab === 'endpoints' && (
        <section className="rounded-xl border border-border bg-surface p-5 shadow-[var(--shadow-card)] space-y-4">
          <div className="flex items-center gap-2 text-sm font-semibold">
            <Webhook className="h-4 w-4 text-brand-600" />
            Endpoint Webhook Outbound
          </div>
          <form
            className="grid grid-cols-1 gap-3 md:grid-cols-4"
            onSubmit={(e) => {
              e.preventDefault();
              createEpMutation.mutate();
            }}
          >
            <Input aria-label="Nama Webhook" value={epName} onChange={(e) => setEpName(e.target.value)} placeholder="ERP Bank Connector" disabled={isDemoSession} />
            <Input aria-label="Target URL" value={epUrl} onChange={(e) => setEpUrl(e.target.value)} placeholder="https://partner.example/webhook" disabled={isDemoSession} />
            <Input aria-label="Signing Secret" value={epSecret} onChange={(e) => setEpSecret(e.target.value)} placeholder="whsec_..." disabled={isDemoSession} />
            <Button type="submit" disabled={isDemoSession || createEpMutation.isPending || !epName.trim() || !epUrl.trim() || !epSecret.trim()}>
              Daftar Webhook
            </Button>
          </form>
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead>
                <tr className="border-b border-border text-xs text-[var(--text-muted)]">
                  <th className="py-2 pr-4">Nama</th>
                  <th className="py-2 pr-4">Target URL</th>
                  <th className="py-2 pr-4">Status</th>
                  <th className="py-2">Aksi</th>
                </tr>
              </thead>
              <tbody>
                {endpoints.map((ep) => (
                  <tr key={ep.id} className="border-b border-border-subtle">
                    <td className="py-2 pr-4 font-medium">{ep.name}</td>
                    <td className="py-2 pr-4 font-mono text-xs">{ep.target_url}</td>
                    <td className="py-2 pr-4"><StatusBadge status={ep.is_active ? 'ACTIVE' : 'INACTIVE'} /></td>
                    <td className="py-2">
                      <Button size="sm" variant="outline" disabled={isDemoSession} onClick={() => deleteEpMutation.mutate(ep)}>
                        Hapus
                      </Button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>
      )}

      {tab === 'deliveries' && (
        <section className="rounded-xl border border-border bg-surface p-5 shadow-[var(--shadow-card)]">
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead>
                <tr className="border-b border-border text-xs text-[var(--text-muted)]">
                  <th className="py-2 pr-4">Event</th>
                  <th className="py-2 pr-4">Percobaan</th>
                  <th className="py-2 pr-4">Status</th>
                  <th className="py-2">Aksi</th>
                </tr>
              </thead>
              <tbody>
                {deliveries.map((d) => (
                  <tr key={d.id} className="border-b border-border-subtle">
                    <td className="py-2 pr-4 font-mono text-xs">{d.event_type}</td>
                    <td className="py-2 pr-4 font-mono text-xs tabular-nums">{d.attempt_count}/{d.max_attempts}</td>
                    <td className="py-2 pr-4"><StatusBadge status={d.status} /></td>
                    <td className="py-2">
                      <Button size="sm" variant="outline" disabled={isDemoSession} onClick={() => retryDeliveryMutation.mutate(d)}>
                        <RefreshCw className="mr-1 h-3.5 w-3.5" />
                        Retry
                      </Button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>
      )}
    </div>
  );
}
