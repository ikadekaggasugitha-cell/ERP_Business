import { StatusBadge } from '../../components/ui/StatusBadge';
import { formatCurrency, formatRate } from '@/lib/decimal';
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
          <h3 className="text-xs font-bold text-slate-900 dark:text-slate-100">
            {isId ? 'Baris Akun & Nilai Fungsional' : 'Account Lines & Functional Values'}
          </h3>
          <span className="text-[11px] font-mono text-slate-500 dark:text-slate-400">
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
              <tr className="border-b border-border bg-surface-muted/70 text-[10.5px] font-bold uppercase tracking-wider text-slate-500 dark:bg-slate-800/70 dark:text-slate-400">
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
                    className="border-b border-border-subtle last:border-b-0 dark:border-slate-800/70"
                  >
                    <td className="px-3 py-2.5 font-mono text-slate-500">{line.lineNo}</td>
                    <td className="px-3 py-2.5">
                      <div className="font-mono font-bold text-brand-700 dark:text-brand-400">
                        {account ? account.code : line.accountId.slice(0, 8)}
                      </div>
                      {account ? (
                        <div className="text-[11px] text-slate-600 dark:text-slate-300">
                          {account.name}
                        </div>
                      ) : null}
                    </td>
                    <td className="px-3 py-2.5 text-slate-600 dark:text-slate-300">
                      {line.description || '—'}
                    </td>
                    <td className="px-3 py-2.5 text-right font-money text-slate-800 dark:text-slate-200">
                      {formatCurrency(line.debitAmount, entry.currencyCode, locale)}
                    </td>
                    <td className="px-3 py-2.5 text-right font-money text-slate-800 dark:text-slate-200">
                      {formatCurrency(line.creditAmount, entry.currencyCode, locale)}
                    </td>
                    <td className="px-3 py-2.5 text-right font-money text-slate-600 dark:text-slate-400">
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
                  className="px-3 py-2.5 text-xs font-bold text-slate-700 dark:text-slate-200"
                >
                  {isId ? 'TOTAL TRANSAKSI & REKONSILIASI' : 'TOTAL & RECONCILIATION'}
                </td>
                <td className="px-3 py-2.5 text-right font-money text-slate-900 dark:text-slate-100">
                  {formatCurrency(entry.totalDebit, entry.currencyCode, locale)}
                </td>
                <td className="px-3 py-2.5 text-right font-money text-slate-900 dark:text-slate-100">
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

      <div className="rounded-xl border border-border bg-surface-alt/80 dark:bg-slate-800/40 p-4 text-xs">
        <div className="flex flex-wrap items-center justify-between gap-2 pb-2.5 border-b border-border-subtle dark:border-slate-800">
          <span className="font-bold text-slate-900 dark:text-slate-100">
            {isId ? 'Kepatuhan Tri-Currency (ADR-014)' : 'Tri-Currency Compliance (ADR-014)'}
          </span>
          <span className="font-mono text-[11px] text-slate-500 dark:text-slate-400">
            {entry.currencyCode} @ {formatRate(entry.exchangeRate, locale)}
          </span>
        </div>
        <dl className="mt-3 grid grid-cols-1 gap-3 sm:grid-cols-3">
          <div>
            <dt className="text-[10px] font-bold uppercase tracking-wider text-slate-500 dark:text-slate-400">
              {isId ? '1. MATA UANG TRANSAKSI' : '1. TRANSACTION CURRENCY'}
            </dt>
            <dd className="mt-1 font-money font-bold text-slate-900 dark:text-slate-100">
              {formatCurrency(entry.totalDebit, entry.currencyCode, locale)}
            </dd>
          </div>
          <div>
            <dt className="text-[10px] font-bold uppercase tracking-wider text-slate-500 dark:text-slate-400">
              {isId ? '2. FUNGSIONAL ENTITAS' : '2. FUNCTIONAL CURRENCY'}
            </dt>
            <dd className="mt-1 font-money font-bold text-slate-900 dark:text-slate-100">
              {formatCurrency(functionalTotal, ledgerInfo?.currencyCode || 'IDR', locale)}
            </dd>
          </div>
          <div>
            <dt className="text-[10px] font-bold uppercase tracking-wider text-slate-500 dark:text-slate-400">
              {isId ? '3. AUDIT KONKURENSI' : '3. CONCURRENCY & AUDIT'}
            </dt>
            <dd className="mt-1 font-mono font-bold text-slate-900 dark:text-slate-100">
              If-Match v{entry.rowVersion}
            </dd>
          </div>
        </dl>
      </div>
    </>
  );
}
