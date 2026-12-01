import { useMemo } from 'react';
import { EmptyState } from '@/components/ui/EmptyState';
import { addDecimals, formatCurrency } from '@/lib/decimal';
import type { PayrollResult } from './payroll-api';
import type { PayrollText } from './payroll-i18n';

interface PayrollLinesSectionProps {
  results: PayrollResult[];
  employeeLookup: ReadonlyMap<string, string>;
  currencyCode: string;
  txt: PayrollText;
}

export function PayrollLinesSection({
  results,
  employeeLookup,
  currencyCode,
  txt,
}: PayrollLinesSectionProps) {
  const totals = useMemo(() => {
    let gross = '0';
    let deduction = '0';
    let tax = '0';
    let net = '0';
    for (const r of results) {
      gross = addDecimals(gross, r.grossAmount);
      deduction = addDecimals(deduction, r.deductionAmount);
      tax = addDecimals(tax, r.taxAmount);
      net = addDecimals(net, r.netAmount);
    }
    return { gross, deduction, tax, net };
  }, [results]);

  return (
    <>
      {/* Fixed-Point Summary Totals */}
      <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
        <div className="rounded-xl border border-[var(--border-subtle)] bg-[var(--surface-card)] p-3">
          <div className="text-xs text-[var(--text-muted)]">{txt.totalGross}</div>
          <div
            className="mt-1 font-mono text-sm font-semibold text-[var(--text-primary)]"
            data-testid="payroll-total-gross"
          >
            {formatCurrency(totals.gross, currencyCode)}
          </div>
        </div>
        <div className="rounded-xl border border-[var(--border-subtle)] bg-[var(--surface-card)] p-3">
          <div className="text-xs text-[var(--text-muted)]">{txt.totalDeductions}</div>
          <div className="mt-1 font-mono text-sm font-semibold text-[var(--text-primary)]">
            {formatCurrency(totals.deduction, currencyCode)}
          </div>
        </div>
        <div className="rounded-xl border border-[var(--border-subtle)] bg-[var(--surface-card)] p-3">
          <div className="text-xs text-[var(--text-muted)]">{txt.totalTax}</div>
          <div className="mt-1 font-mono text-sm font-semibold text-amber-700 dark:text-amber-300">
            {formatCurrency(totals.tax, currencyCode)}
          </div>
        </div>
        <div className="rounded-xl border border-emerald-500/30 bg-emerald-500/5 p-3">
          <div className="text-xs text-[var(--text-muted)]">{txt.totalNet}</div>
          <div
            className="mt-1 font-mono text-sm font-semibold text-emerald-700 dark:text-emerald-300"
            data-testid="payroll-total-net"
          >
            {formatCurrency(totals.net, currencyCode)}
          </div>
        </div>
      </div>

      {/* Results & Statutory Breakdown */}
      {results.length === 0 ? (
        <EmptyState
          title="No payslip calculation results yet"
          description="Run Calculate Payroll on a Draft batch to generate employee payslips and BPJS / PPh 21 deductions."
        />
      ) : (
        <div className="space-y-3">
          <h3 className="text-sm font-semibold text-[var(--text-primary)]">
            Employee Payslips ({results.length})
          </h3>
          {results.map((res) => (
            <div
              key={res.id}
              className="rounded-xl border border-[var(--border-subtle)] bg-[var(--surface-card)] p-4 text-sm"
            >
              <div className="flex flex-wrap items-center justify-between gap-2 border-b border-[var(--border-subtle)] pb-2">
                <span className="font-medium text-[var(--text-primary)]">
                  {employeeLookup.get(res.employeeId) ?? res.employeeId}
                </span>
                <span className="font-mono text-sm font-semibold text-emerald-700 dark:text-emerald-300">
                  Net: {formatCurrency(res.netAmount, currencyCode)}
                </span>
              </div>
              <div className="mt-2 grid grid-cols-3 gap-2 text-xs text-[var(--text-secondary)]">
                <div>Gross: {formatCurrency(res.grossAmount, currencyCode)}</div>
                <div>Deductions: {formatCurrency(res.deductionAmount, currencyCode)}</div>
                <div>Tax (PPh 21): {formatCurrency(res.taxAmount, currencyCode)}</div>
              </div>
              {res.statutoryContributions && res.statutoryContributions.length > 0 && (
                <div className="mt-3 rounded-lg bg-[var(--surface-subtle)] p-2.5 text-xs">
                  <div className="mb-1 font-medium text-[var(--text-muted)]">
                    Statutory Contributions (BPJS)
                  </div>
                  <div className="grid grid-cols-1 gap-1 sm:grid-cols-2">
                    {res.statutoryContributions.map((sc) => (
                      <div key={sc.id} className="flex justify-between font-mono">
                        <span>{sc.contributionType}</span>
                        <span>
                          EE {formatCurrency(sc.employeeAmount, currencyCode)} / ER{' '}
                          {formatCurrency(sc.employerAmount, currencyCode)}
                        </span>
                      </div>
                    ))}
                  </div>
                </div>
              )}
            </div>
          ))}
        </div>
      )}
    </>
  );
}
