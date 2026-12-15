import { useMemo, useState } from 'react';
import { useMutation, useQuery } from '@tanstack/react-query';
import { Activity, Building2, RefreshCw, ShieldAlert, ShieldCheck, Wifi, WifiOff } from 'lucide-react';
import { PageHeader } from '../../components/layout/PageHeader';
import { Button } from '../../components/ui/Button';
import { DomainErrorBoundary } from '../../components/ui/DomainErrorBoundary';
import { Input } from '../../components/ui/Input';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { apiClient, ApiClientError } from '../../lib/api';
import { getAdminTierLabel } from '../../lib/permissions';
import { useAuthStore } from '../../store/auth-store';
import { useUiStore } from '../../store/ui-store';
import { probeGatewayHealth } from './admin-api';

export function SettingsWorkspace() {
  const activeOrg = useAuthStore((s) => s.activeOrg);
  return (
    <DomainErrorBoundary resetKey={activeOrg?.id}>
      <SettingsWorkspaceInner />
    </DomainErrorBoundary>
  );
}

function SettingsWorkspaceInner() {
  const user = useAuthStore((s) => s.user);
  const activeOrg = useAuthStore((s) => s.activeOrg);
  const organizations = useAuthStore((s) => s.organizations);
  const isDemoSession = useAuthStore((s) => s.isDemoSession);

  const locale = useUiStore((s) => s.locale);
  const isRealtimeConnected = useUiStore((s) => s.isRealtimeConnected);

  const [permSearch, setPermSearch] = useState('');
  const [confirmUsername, setConfirmUsername] = useState('');
  const [deletionReason, setDeletionReason] = useState('');
  const [deletionFeedback, setDeletionFeedback] = useState<{ type: 'ok' | 'err'; text: string } | null>(null);

  const deletionMutation = useMutation({
    mutationFn: () =>
      apiClient<{ status: string; eventType: string }>('/users/me/deletion-request', {
        method: 'POST',
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify({
          confirmUsername: confirmUsername.trim(),
          reason: deletionReason.trim(),
        }),
      }),
    onSuccess: (res) => {
      setDeletionFeedback({
        type: 'ok',
        text: isId
          ? `Permintaan diterima (${res.status} · ${res.eventType}).`
          : `Deletion request accepted (${res.status} · ${res.eventType}).`,
      });
      setConfirmUsername('');
      setDeletionReason('');
    },
    onError: (err) => {
      setDeletionFeedback({
        type: 'err',
        text: err instanceof ApiClientError ? err.message : 'Gagal mengirim permintaan penghapusan data.',
      });
    },
  });

  const gatewayHealthQuery = useQuery({
    queryKey: ['settings', 'gateway-health'],
    queryFn: probeGatewayHealth,
    retry: false,
    staleTime: 30_000,
  });

  const isId = locale === 'id';

  const userPermissions = useMemo(() => user?.permissions ?? [], [user]);
  const filteredPermissions = useMemo(() => {
    const q = permSearch.trim().toLowerCase();
    if (!q) return userPermissions;
    return userPermissions.filter((p) => p.toLowerCase().includes(q));
  }, [permSearch, userPermissions]);

  const userRoles = useMemo(() => user?.roles ?? [], [user]);
  const adminTierLabel = getAdminTierLabel(user);

  return (
    <div className="space-y-6">
      <PageHeader
        breadcrumbs={[
          { label: 'BC / GRC' },
          { label: isId ? 'Diagnostik & Sesi Aktif' : 'Diagnostics & Session' },
        ]}
        title={isId ? 'Diagnostik & Sesi Aktif' : 'Session & Diagnostics'}
        moduleCode="BC-GW"
        subtitle={
          isId
            ? 'Periksa kesehatan API Gateway, koneksi SSE real-time, entitas aktif, serta daftar peran dan izin sesi Anda.'
            : 'Inspect live API Gateway health, realtime SSE connection, active entity scope, and session RBAC claims.'
        }
      />

      {/* Entity Summary & Gateway/SSE Health */}
      <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
        <section className="rounded-xl border border-border bg-surface p-5 shadow-[var(--shadow-card)]">
          <div className="flex items-center justify-between gap-2">
            <div className="flex items-center gap-2 text-sm font-semibold text-[var(--text-primary)]">
              <Building2 className="h-4 w-4 text-brand-600" />
              {isId ? 'Ringkasan Entitas Aktif' : 'Active Entity Summary'}
            </div>
            {isDemoSession && <StatusBadge status="DEMO" />}
          </div>
          <dl className="mt-4 grid grid-cols-2 gap-3 text-sm">
            <div>
              <dt className="text-xs text-[var(--text-muted)]">Entity Name</dt>
              <dd className="mt-0.5 font-medium text-[var(--text-primary)]">
                {activeOrg?.name ?? '—'}
              </dd>
            </div>
            <div>
              <dt className="text-xs text-[var(--text-muted)]">Entity Code</dt>
              <dd className="mt-0.5 font-mono text-xs text-[var(--text-primary)]">
                {activeOrg?.code ?? '—'}
              </dd>
            </div>
            <div>
              <dt className="text-xs text-[var(--text-muted)]">Entity Type</dt>
              <dd className="mt-0.5 font-mono text-xs text-[var(--text-secondary)]">
                {activeOrg?.type ?? '—'}
              </dd>
            </div>
            <div>
              <dt className="text-xs text-[var(--text-muted)]">Functional Currency</dt>
              <dd className="mt-0.5 font-mono text-xs font-semibold text-[var(--text-primary)]">
                {activeOrg?.functionalCurrency ?? '—'}
              </dd>
            </div>
            <div>
              <dt className="text-xs text-[var(--text-muted)]">Accessible Entities</dt>
              <dd className="mt-0.5 font-mono text-xs text-[var(--text-secondary)]">
                {organizations.length}
              </dd>
            </div>
            <div>
              <dt className="text-xs text-[var(--text-muted)]">Authenticated User</dt>
              <dd className="mt-0.5 font-mono text-xs text-[var(--text-secondary)]">
                {user?.username ?? 'Anonymous'} ({user?.email ?? '—'})
              </dd>
            </div>
          </dl>
        </section>

        {/* Gateway & SSE Health */}
      <section className="rounded-xl border border-border bg-surface p-5 shadow-[var(--shadow-card)]">
          <div className="flex items-center justify-between gap-2">
            <div className="flex items-center gap-2 text-sm font-semibold text-ink">
              <Activity className="h-4 w-4 text-emerald-600" />
              {isId ? 'Kesehatan Gateway & SSE' : 'Gateway & Realtime SSE Health'}
            </div>
            <Button
              size="sm"
              variant="outline"
              onClick={() => void gatewayHealthQuery.refetch()}
              disabled={gatewayHealthQuery.isFetching}
            >
              <RefreshCw
                className={`mr-1.5 h-3.5 w-3.5 ${gatewayHealthQuery.isFetching ? 'animate-spin' : ''}`}
              />
              Probe
            </Button>
          </div>

          <div className="mt-4 space-y-3 text-sm">
            <div className="flex items-center justify-between rounded-lg border border-border-subtle bg-surface-alt px-3 py-2.5">
              <div>
                <div className="font-medium text-ink">API Gateway (/healthz)</div>
                <div className="font-mono text-xs text-ink-muted">
                  {gatewayHealthQuery.data?.endpoint ?? '/healthz'}
                  {gatewayHealthQuery.data?.detail ? ` · ${gatewayHealthQuery.data.detail}` : ''}
                </div>
              </div>
              <StatusBadge
                status={
                  gatewayHealthQuery.data?.status === 'online'
                    ? 'ACTIVE'
                    : gatewayHealthQuery.data?.status === 'degraded'
                      ? 'PENDING'
                      : 'INACTIVE'
                }
              />
            </div>

            <div className="flex items-center justify-between rounded-lg border border-border-subtle bg-surface-alt px-3 py-2.5">
          <div className="flex items-center gap-2">
                {isRealtimeConnected ? (
                  <Wifi className="h-4 w-4 text-emerald-600" />
                ) : (
                  <WifiOff className="h-4 w-4 text-amber-600" />
                )}
                <div>
                  <div className="font-medium text-ink">
                    SSE Stream (/api/v1/stream/events)
                  </div>
                  <div className="text-xs text-ink-muted">
                    {isRealtimeConnected
                      ? 'Subscribed to domain invalidation stream'
                      : 'Disconnected / Standby'}
                  </div>
                </div>
              </div>
              <StatusBadge status={isRealtimeConnected ? 'ACTIVE' : 'PENDING'} />
            </div>
          </div>
        </section>
      </div>

      {/* Session Permissions Inspector */}
        <section className="rounded-xl border border-border bg-surface p-5 shadow-[var(--shadow-card)]">
        <div className="flex flex-wrap items-center justify-between gap-3">
              <div className="flex items-center gap-2">
            <ShieldCheck className="h-4 w-4 text-emerald-600" />
            <h2 className="text-sm font-semibold text-ink">
              {isId ? 'Inspektor Izin & Peran Sesi' : 'Session Permissions Inspector'}
            </h2>
            {adminTierLabel && (
              <span className="rounded-md border border-ok-border bg-ok-soft px-2 py-0.5 font-mono text-xs font-semibold text-ok">
                {adminTierLabel}
              </span>
            )}
          </div>
          <div className="w-60">
            <Input
              value={permSearch}
              onChange={(e) => setPermSearch(e.target.value)}
              placeholder="Filter permissions..."
            />
          </div>
        </div>

        <div className="mt-3 flex flex-wrap gap-1.5">
          <span className="text-xs font-medium text-[var(--text-muted)]">Roles:</span>
          {userRoles.length === 0 ? (
            <span className="text-xs text-[var(--text-muted)]">None</span>
          ) : (
            userRoles.map((role) => (
              <span
                key={role}
                className="rounded-md border border-[var(--border-subtle)] bg-[var(--surface-subtle)] px-2 py-0.5 font-mono text-xs text-[var(--text-primary)]"
              >
                {role}
              </span>
            ))
          )}
        </div>

        <div className="mt-4 flex flex-wrap gap-1.5">
          {filteredPermissions.length === 0 ? (
            <span className="text-xs text-[var(--text-muted)]">
              No matching permission claims in active session.
            </span>
          ) : (
            filteredPermissions.map((perm) => (
              <span
                key={perm}
                className="rounded-md bg-brand-500/10 px-2 py-0.5 font-mono text-xs text-brand-700 dark:text-brand-300"
              >
                {perm}
              </span>
            ))
          )}
        </div>
      </section>

      {/* UU PDP Pasal 17 Self-Service Privacy Deletion */}
      <section className="rounded-xl border border-border bg-surface p-5 shadow-[var(--shadow-card)]">
        <div className="flex items-center gap-2 text-sm font-semibold text-[var(--text-primary)]">
          <ShieldAlert className="h-4 w-4 text-rose-600" />
          {isId
            ? 'UU PDP Pasal 17 — Permintaan Penghapusan Data Pribadi'
            : 'UU PDP Art. 17 — Personal Data Erasure Request'}
        </div>
        <p className="mt-1 text-xs text-[var(--text-muted)]">
          {isId
            ? 'Ajukan penangguhan & penghapusan data pribadi akun Anda sendiri sesuai UU No. 27/2022.'
            : 'Submit a self-service account suspension and erasure request under UU No. 27/2022.'}
        </p>

        <form
          className="mt-4 grid grid-cols-1 gap-3 md:grid-cols-3"
          onSubmit={(e) => {
            e.preventDefault();
            setDeletionFeedback(null);
            deletionMutation.mutate();
          }}
        >
          <Input
            aria-label="Konfirmasi Username"
            value={confirmUsername}
            onChange={(e) => setConfirmUsername(e.target.value)}
            placeholder={user?.username ?? 'username'}
            disabled={isDemoSession || deletionMutation.isPending}
          />
          <Input
            aria-label="Alasan Penghapusan"
            value={deletionReason}
            onChange={(e) => setDeletionReason(e.target.value)}
            placeholder={isId ? 'Alasan permintaan penghapusan...' : 'Reason for erasure request...'}
            disabled={isDemoSession || deletionMutation.isPending}
          />
          <Button
            type="submit"
            variant="danger"
            disabled={
              isDemoSession ||
              deletionMutation.isPending ||
              confirmUsername.trim() === '' ||
              deletionReason.trim() === ''
            }
          >
            {deletionMutation.isPending
              ? isId
                ? 'Mengirim...'
                : 'Submitting...'
              : isId
                ? 'Ajukan Penghapusan Data'
                : 'Request Data Erasure'}
          </Button>
        </form>

        {deletionFeedback && (
          <p
            className={`mt-3 text-xs font-medium ${
              deletionFeedback.type === 'ok' ? 'text-emerald-700 dark:text-emerald-300' : 'text-rose-700 dark:text-rose-300'
            }`}
          >
            {deletionFeedback.text}
          </p>
        )}
      </section>
    </div>
  );
}
