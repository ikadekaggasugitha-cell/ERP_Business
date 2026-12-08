import { StatusBadge } from '../../components/ui/StatusBadge';
import { formatCurrency, formatRate } from '@/lib/decimal';
import { formatShortRef } from '@/lib/format';
import type { AppLocale } from '../../types';
import type { AccountLookupDto, JournalEntryDto, LedgerLookupDto } from './journals-types';

export interface JournalLinesTableProps {
  entry: JournalEntryDto;
  normalizedStatus: string;
  accountsById: Map<string, AccountLookupDto>;
  ledgerInfo?: LedgerLookupDto;
  isBalanced: boolean;
  functionalTotal: string;
  locale: AppLocale;
  isId: boolean;
}

export function JournalLinesTable({
  entry,
  normalizedStatus,
  accountsById,
  ledgerInfo,
  isBalanced,
  functionalTotal,
  locale,
  isId,
}: JournalLinesTableProps) {
  return (
    <>
      <div className="space-y-2">
        <div className="flex items-center justify-between gap-2">
          <h3 className="text-xs font-bold text-ink">
            {isId ? 'Baris Akun & Nilai Fungsional' : 'Account Lines & Functional Values'}
          </h3>
          <span className="text-xs font-mono text-ink-muted">
            {(entry.lines ?? []).length} {isId ? 'baris' : 'lines'} ·{' '}
            {normalizedStatus === 'POSTED'
              ? isId
                ? 'Terposting ke GL'
                : 'Posted to GL'
              : normalizedStatus || entry.status}
          </span>
        </div>

        <div className="overflow-x-auto rounded-xl border border-border">
          <table className="w-full border-collapse text-left text-xs">
            <thead>
              <tr className="border-b border-border bg-surface-alt text-xs font-medium text-ink-muted">
                <th scope="col" className="px-3 py-2.5">
                  #
                </th>
                <th scope="col" className="px-3 py-2.5">
                  {isId ? 'Akun GL' : 'GL Account'}
                </th>
                <th scope="col" className="px-3 py-2.5">
                  {isId ? 'Keterangan' : 'Description'}
                </th>
                <th scope="col" className="px-3 py-2.5 text-right">
                  Debit
                </th>
                <th scope="col" className="px-3 py-2.5 text-right">
                  {isId ? 'Kredit' : 'Credit'}
                </th>
                <th scope="col" className="px-3 py-2.5 text-right">
                  {isId ? 'Fungsional' : 'Functional'}
                </th>
              </tr>
            </thead>
            <tbody>
              {(entry.lines ?? []).map((line) => {
                const account = accountsById.get(line.accountId);
                return (
                  <tr
                    key={line.id ?? `${line.lineNo}-${line.accountId}`}
                    className="border-b border-border-subtle last:border-b-0"
                  >
                    <td className="px-3 py-2.5 font-mono text-ink-muted">{line.lineNo}</td>
                    <td className="px-3 py-2.5">
                      <div className="font-mono font-bold text-brand-700 dark:text-brand-400">
                        {account ? account.code : line.accountId.slice(0, 8)}
                      </div>
                      {account ? (
                        <div className="text-xs text-ink-2">
                          {account.name}
                        </div>
                      ) : null}
                      {(line.profitCenterId || line.businessPartnerId || line.costCenterId) ? (
                        <div className="mt-1 flex flex-wrap gap-1 font-mono text-xs text-ink-muted">
                          {line.profitCenterId ? (
                            <span className="rounded border border-border bg-surface-alt px-1.5 py-0.5">
                              PC {formatShortRef(line.profitCenterId)}
                            </span>
                          ) : null}
                          {line.businessPartnerId ? (
                            <span className="rounded border border-border bg-surface-alt px-1.5 py-0.5">
                              BP {formatShortRef(line.businessPartnerId)}
                            </span>
                          ) : null}
                          {line.costCenterId ? (
                            <span className="rounded border border-border bg-surface-alt px-1.5 py-0.5">
                              CC {formatShortRef(line.costCenterId)}
                            </span>
                          ) : null}
                        </div>
                      ) : null}
                    </td>
                    <td className="px-3 py-2.5 text-ink-2">
                      {line.description || '—'}
                    </td>
                    <td className="px-3 py-2.5 text-right font-money text-ink">
                      {formatCurrency(line.debitAmount, entry.currencyCode, locale)}
                    </td>
                    <td className="px-3 py-2.5 text-right font-money text-ink">
                      {formatCurrency(line.creditAmount, entry.currencyCode, locale)}
                    </td>
                    <td className="px-3 py-2.5 text-right font-money text-ink-muted">
                      {formatCurrency(line.functionalAmount, 'IDR', locale)}
                    </td>
                  </tr>
                );
              })}
            </tbody>
            <tfoot>
              <tr className="border-t border-border bg-brand-50/50 font-semibold dark:bg-brand-950/30">
                <td
                  colSpan={3}
                  className="px-3 py-2.5 text-xs font-bold text-ink-2"
                >
                  {isId ? 'TOTAL TRANSAKSI & REKONSILIASI' : 'TOTAL & RECONCILIATION'}
                </td>
                <td className="px-3 py-2.5 text-right font-money text-ink">
                  {formatCurrency(entry.totalDebit, entry.currencyCode, locale)}
                </td>
                <td className="px-3 py-2.5 text-right font-money text-ink">
                  {formatCurrency(entry.totalCredit, entry.currencyCode, locale)}
                </td>
                <td className="px-3 py-2.5 text-right">
                  <StatusBadge
                    status={isBalanced ? 'POSTED' : 'REJECTED'}
                    label={
                      isBalanced
                        ? isId
                          ? 'Seimbang'
                          : 'Balanced'
                        : isId
                          ? 'Selisih'
                          : 'Unbalanced'
                    }
                  />
                </td>
              </tr>
            </tfoot>
          </table>
        </div>
      </div>

      <div className="rounded-xl border border-border bg-surface-alt/80  p-4 text-xs">
        <div className="flex flex-wrap items-center justify-between gap-2 pb-2.5 border-b border-border-subtle">
          <span className="font-bold text-ink">
            {isId ? 'Kepatuhan Tri-Currency (ADR-014)' : 'Tri-Currency Compliance (ADR-014)'}
          </span>
          <span className="font-mono text-xs text-ink-muted">
            {entry.currencyCode} @ {formatRate(entry.exchangeRate, locale)}
          </span>
        </div>
        <dl className="mt-3 grid grid-cols-1 gap-3 sm:grid-cols-3">
          <div>
            <dt className="text-xs font-medium text-ink-muted">
              {isId ? '1. Mata uang transaksi' : '1. Transaction currency'}
            </dt>
            <dd className="mt-1 font-money font-bold text-ink">
              {formatCurrency(entry.totalDebit, entry.currencyCode, locale)}
            </dd>
          </div>
          <div>
            <dt className="text-xs font-medium text-ink-muted">
              {isId ? '2. Fungsional entitas' : '2. Functional currency'}
            </dt>
            <dd className="mt-1 font-money font-bold text-ink">
              {formatCurrency(functionalTotal, ledgerInfo?.currencyCode || 'IDR', locale)}
            </dd>
          </div>
          <div>
            <dt className="text-xs font-medium text-ink-muted">
              {isId ? '3. Audit konkurensi' : '3. Concurrency & audit'}
            </dt>
            <dd className="mt-1 font-mono font-bold text-ink">
              If-Match v{entry.rowVersion}
            </dd>
          </div>
        </dl>
      </div>
    </>
  );
}
