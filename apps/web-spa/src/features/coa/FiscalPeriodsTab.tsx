import { useEffect, useMemo, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { CalendarDays, Lock, LockOpen, Plus, ShieldAlert } from 'lucide-react';
import { toast } from 'sonner';
import { VirtualizedTable, type ColumnDef } from '../../components/data-table/VirtualizedTable';
import { Button } from '../../components/ui/Button';
import { Select, type SelectOption } from '../../components/ui/Select';
import { StatusBadge } from '../../components/ui/StatusBadge';
import { apiClient, unwrapListResponse } from '../../lib/api';
import { formatDate } from '@/lib/decimal';
import { buildSearchParams, indexById, showApiError } from '@/lib/feature-utils';
import { useUiStore } from '../../store/ui-store';
import type { ListEnvelope } from '../../types';
import { FiscalPeriodDialogs } from './FiscalPeriodDialogs';
import type { FiscalCalendarDto, FiscalPeriodDto, FiscalYearDto } from './coa-types';

export interface FiscalPeriodsTabProps {
  calendars: FiscalCalendarDto[];
  fiscalYears: FiscalYearDto[];
  isLoading: boolean;
  error: unknown;
  onRetry: () => void;
  canWrite: boolean;
}

export function FiscalPeriodsTab({
  calendars,
  fiscalYears,
  isLoading,
  error,
  onRetry,
  canWrite,
}: FiscalPeriodsTabProps) {
  const locale = useUiStore((s) => s.locale);
  const isId = locale === 'id';
  const queryClient = useQueryClient();

  const [selectedYearId, setSelectedYearId] = useState<string>('ALL');
  const [calendarDialogOpen, setCalendarDialogOpen] = useState(false);
  const [yearDialogOpen, setYearDialogOpen] = useState(false);
  const [periodDialogOpen, setPeriodDialogOpen] = useState(false);
  const [confirmLockPeriod, setConfirmLockPeriod] = useState<FiscalPeriodDto | null>(null);

  useEffect(() => {
    if (selectedYearId !== 'ALL' && fiscalYears.some((y) => y.id === selectedYearId)) return;
    if (fiscalYears.length > 0 && selectedYearId === 'ALL') {
      setSelectedYearId(fiscalYears[0].id);
    }
  }, [fiscalYears, selectedYearId]);

  const periodsQuery = useQuery({
    queryKey: ['fiscal-periods', 'list', selectedYearId],
    queryFn: async () => {
      const res = await apiClient<ListEnvelope<FiscalPeriodDto> | FiscalPeriodDto[]>(
        '/fiscal-periods',
        {
          query:
            selectedYearId && selectedYearId !== 'ALL'
              ? buildSearchParams({ fiscalYearId: selectedYearId, page: 1, size: 100 })
              : { page: 1, size: 100 },
        }
      );
      return unwrapListResponse(res).items;
    },
  });

  const periods = useMemo(() => periodsQuery.data ?? [], [periodsQuery.data]);
  const calendarById = useMemo(() => indexById(calendars), [calendars]);
  const yearById = useMemo(() => indexById(fiscalYears), [fiscalYears]);

  const yearFilterOptions: SelectOption[] = useMemo(
    () => [
      { value: 'ALL', label: isId ? 'Semua Tahun Fiskal' : 'All Fiscal Years' },
      ...fiscalYears.map((y) => ({
        value: y.id,
        label: `${y.yearNo} — ${y.name}`,
      })),
    ],
    [fiscalYears, isId]
  );

  const transitionMutation = useMutation({
    mutationFn: async ({
      period,
      action,
    }: {
      period: FiscalPeriodDto;
      action: 'close' | 'reopen' | 'lock';
    }) =>
      apiClient<FiscalPeriodDto>(`/fiscal-periods/${period.id}/${action}`, {
        method: 'POST',
        ifMatch: String(period.rowVersion),
      }),
    onSuccess: (updated, vars) => {
      void queryClient.invalidateQueries({ queryKey: ['fiscal-periods'] });
      void queryClient.invalidateQueries({ queryKey: ['coa-accounts'] });
      setConfirmLockPeriod(null);
      const label =
        vars.action === 'close'
          ? isId
            ? 'ditutup'
            : 'closed'
          : vars.action === 'reopen'
            ? isId
              ? 'dibuka kembali'
              : 'reopened'
            : isId
              ? 'dikunci permanen'
              : 'locked permanently';
      toast.success(
        isId
          ? `Periode #${updated.periodNo} berhasil ${label}.`
          : `Period #${updated.periodNo} ${label}.`
      );
    },
    onError: (err) => {
      showApiError(err, 'Failed to update fiscal period status');
    },
  });

  const periodColumns: ColumnDef<FiscalPeriodDto>[] = useMemo(
    () => [
      {
        header: isId ? 'Periode' : 'Period',
        width: '120px',
        cell: (row) => (
          <span className="font-mono font-semibold text-slate-900 dark:text-slate-100">
            #{row.periodNo}
          </span>
        ),
      },
      {
        header: isId ? 'Tahun Fiskal' : 'Fiscal Year',
        width: '180px',
        cell: (row) => {
          const yr = yearById.get(row.fiscalYearId);
          return (
            <span className="font-medium text-slate-800 dark:text-slate-200">
              {yr ? `${yr.yearNo} — ${yr.name}` : row.fiscalYearId.slice(0, 8)}
            </span>
          );
        },
      },
      {
        header: isId ? 'Tanggal Mulai' : 'Start Date',
        width: '140px',
        cell: (row) => <span className="font-mono text-xs">{formatDate(row.startDate, locale)}</span>,
      },
      {
        header: isId ? 'Tanggal Selesai' : 'End Date',
        width: '140px',
        cell: (row) => <span className="font-mono text-xs">{formatDate(row.endDate, locale)}</span>,
      },
      {
        header: 'Status',
        width: '130px',
        cell: (row) => {
          const norm = row.status.trim().toUpperCase();
          if (norm === 'CLOSED') {
            return <StatusBadge status="CLOSED" label={isId ? 'Ditutup' : 'Closed'} tone="warning" />;
          }
          if (norm === 'LOCKED') {
            return <StatusBadge status="LOCKED" label={isId ? 'Terkunci' : 'Locked'} tone="danger" />;
          }
          return <StatusBadge status="OPEN" label={isId ? 'Terbuka' : 'Open'} tone="info" />;
        },
      },
      {
        header: isId ? 'Kontrol Periode' : 'Period Actions',
        align: 'right',
        width: '220px',
        cell: (row) => {
          const norm = row.status.trim().toUpperCase();
          if (!canWrite || norm === 'LOCKED') {
            return (
              <span className="text-xs text-slate-400">
                {norm === 'LOCKED' ? (isId ? 'Final / Terkunci' : 'Permanently Locked') : '—'}
              </span>
            );
          }

          return (
            <div className="flex items-center justify-end gap-1.5" onClick={(e) => e.stopPropagation()}>
              {norm === 'OPEN' ? (
                <Button
                  variant="outline"
                  size="xs"
                  isLoading={transitionMutation.isPending}
                  onClick={() => transitionMutation.mutate({ period: row, action: 'close' })}
                >
                  {isId ? 'Tutup (Close)' : 'Close'}
                </Button>
              ) : null}

              {norm === 'CLOSED' ? (
                <>
                  <Button
                    variant="outline"
                    size="xs"
                    leftIcon={<LockOpen className="h-3 w-3" />}
                    isLoading={transitionMutation.isPending}
                    onClick={() => transitionMutation.mutate({ period: row, action: 'reopen' })}
                  >
                    {isId ? 'Buka Ulang' : 'Reopen'}
                  </Button>
                  <Button
                    variant="danger"
                    size="xs"
                    leftIcon={<Lock className="h-3 w-3" />}
                    disabled={transitionMutation.isPending}
                    onClick={() => setConfirmLockPeriod(row)}
                  >
                    {isId ? 'Kunci' : 'Lock'}
                  </Button>
                </>
              ) : null}
            </div>
          );
        },
      },
    ],
    [canWrite, isId, locale, transitionMutation, yearById]
  );

  return (
    <div className="space-y-6">
      <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
        <section className="rounded-xl border border-slate-200 bg-white p-4 shadow-2xs dark:border-slate-800 dark:bg-slate-900">
          <div className="flex items-center justify-between gap-2">
            <div>
              <h2 className="flex items-center gap-2 text-sm font-semibold text-slate-900 dark:text-slate-100">
                <CalendarDays className="h-4 w-4 text-brand-600 dark:text-brand-400" aria-hidden="true" />
                {isId ? 'Kalender Fiskal' : 'Fiscal Calendars'}
              </h2>
              <p className="text-xs text-slate-500 dark:text-slate-400">
                {calendars.length} {isId ? 'kalender terdaftar' : 'registered calendars'}
              </p>
            </div>
            {canWrite ? (
              <Button
                variant="outline"
                size="xs"
                leftIcon={<Plus className="h-3.5 w-3.5" />}
                onClick={() => setCalendarDialogOpen(true)}
              >
                {isId ? 'Kalender Baru' : 'New Calendar'}
              </Button>
            ) : null}
          </div>

          <ul className="mt-3 divide-y divide-slate-100 text-xs dark:divide-slate-800">
            {calendars.length === 0 ? (
              <li className="py-4 text-center text-slate-500 dark:text-slate-400">
                {isId ? 'Belum ada kalender fiskal.' : 'No fiscal calendars configured.'}
              </li>
            ) : (
              calendars.map((c) => (
                <li key={c.id} className="flex items-center justify-between py-2">
                  <div>
                    <span className="font-mono font-semibold text-slate-900 dark:text-slate-100">
                      {c.code}
                    </span>{' '}
                    <span className="text-slate-600 dark:text-slate-300">- {c.name}</span>
                  </div>
                  <StatusBadge status="ACTIVE" label={c.periodType} tone="neutral" dot={false} />
                </li>
              ))
            )}
          </ul>
        </section>

        <section className="rounded-xl border border-slate-200 bg-white p-4 shadow-2xs dark:border-slate-800 dark:bg-slate-900">
          <div className="flex items-center justify-between gap-2">
            <div>
              <h2 className="text-sm font-semibold text-slate-900 dark:text-slate-100">
                {isId ? 'Tahun Fiskal' : 'Fiscal Years'}
              </h2>
              <p className="text-xs text-slate-500 dark:text-slate-400">
                {fiscalYears.length} {isId ? 'tahun buku aktif' : 'configured fiscal years'}
              </p>
            </div>
            {canWrite ? (
              <Button
                variant="outline"
                size="xs"
                disabled={calendars.length === 0}
                leftIcon={<Plus className="h-3.5 w-3.5" />}
                onClick={() => setYearDialogOpen(true)}
              >
                {isId ? 'Tahun Fiskal Baru' : 'New Fiscal Year'}
              </Button>
            ) : null}
          </div>

          <ul className="mt-3 divide-y divide-slate-100 text-xs dark:divide-slate-800">
            {fiscalYears.length === 0 ? (
              <li className="py-4 text-center text-slate-500 dark:text-slate-400">
                {isId ? 'Belum ada tahun fiskal.' : 'No fiscal years configured.'}
              </li>
            ) : (
              fiscalYears.map((y) => (
                <li key={y.id} className="flex items-center justify-between gap-2 py-2">
                  <div>
                    <span className="font-mono font-semibold text-slate-900 dark:text-slate-100">
                      {y.yearNo}
                    </span>{' '}
                    <span className="text-slate-700 dark:text-slate-300">{y.name}</span>
                    <p className="text-[11px] text-slate-500 dark:text-slate-400">
                      {calendarById.get(y.fiscalCalendarId)?.code ?? ''} · {y.startDate} → {y.endDate}
                    </p>
                  </div>
                  <StatusBadge status={y.status.toUpperCase()} />
                </li>
              ))
            )}
          </ul>
        </section>
      </div>

      {confirmLockPeriod ? (
        <div
          role="alert"
          className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-rose-200 bg-rose-50 p-3 text-xs dark:border-rose-800/70 dark:bg-rose-950/50"
        >
          <div className="flex items-center gap-2 text-rose-800 dark:text-rose-200">
            <ShieldAlert className="h-4 w-4 shrink-0" aria-hidden="true" />
            <span className="font-semibold">
              {isId
                ? `Kunci permanen Periode #${confirmLockPeriod.periodNo}? Periode yang terkunci tidak dapat dibuka ulang.`
                : `Permanently lock Period #${confirmLockPeriod.periodNo}? Locked periods cannot be reopened.`}
            </span>
          </div>
          <div className="flex items-center gap-2">
            <Button
              variant="danger"
              size="xs"
              isLoading={transitionMutation.isPending}
              onClick={() =>
                transitionMutation.mutate({ period: confirmLockPeriod, action: 'lock' })
              }
            >
              {isId ? 'Ya, Kunci Permanen' : 'Yes, Lock Period'}
            </Button>
            <Button variant="outline" size="xs" onClick={() => setConfirmLockPeriod(null)}>
              {isId ? 'Batal' : 'Cancel'}
            </Button>
          </div>
        </div>
      ) : null}

      <VirtualizedTable
        data={periods}
        columns={periodColumns}
        getRowId={(r) => r.id}
        isLoading={isLoading || periodsQuery.isLoading}
        error={error ?? periodsQuery.error}
        onRetry={() => {
          onRetry();
          void periodsQuery.refetch();
        }}
        emptyTitle={isId ? 'Belum Ada Periode Fiskal' : 'No Fiscal Periods Found'}
        emptyDescription={
          isId
            ? 'Tambahkan periode akuntansi bulanan atau kuartalan untuk tahun fiskal terpilih.'
            : 'Create monthly or quarterly accounting periods under your fiscal year.'
        }
        toolbar={{
          filters: (
            <div className="w-64">
              <Select
                aria-label={isId ? 'Filter Tahun Fiskal' : 'Filter Fiscal Year'}
                value={selectedYearId}
                onValueChange={setSelectedYearId}
                options={yearFilterOptions}
              />
            </div>
          ),
          actions: canWrite ? (
            <Button
              variant="primary"
              size="sm"
              disabled={fiscalYears.length === 0}
              leftIcon={<Plus className="h-3.5 w-3.5" />}
              onClick={() => setPeriodDialogOpen(true)}
            >
              {isId ? 'Tambah Periode' : 'New Period'}
            </Button>
          ) : null,
        }}
      />

      <FiscalPeriodDialogs
        isId={isId}
        calendars={calendars}
        fiscalYears={fiscalYears}
        yearById={yearById}
        selectedYearId={selectedYearId}
        periodsCount={periods.length}
        calendarDialogOpen={calendarDialogOpen}
        onCalendarDialogOpenChange={setCalendarDialogOpen}
        yearDialogOpen={yearDialogOpen}
        onYearDialogOpenChange={setYearDialogOpen}
        onYearCreated={setSelectedYearId}
        periodDialogOpen={periodDialogOpen}
        onPeriodDialogOpenChange={setPeriodDialogOpen}
      />
    </div>
  );
}
