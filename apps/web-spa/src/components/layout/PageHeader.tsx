import * as React from 'react';
import { cn } from '../../lib/utils';
import { Breadcrumbs, type BreadcrumbItem } from '../ui/Breadcrumbs';

export interface PageHeaderProps {
  breadcrumbs?: BreadcrumbItem[];
  title: React.ReactNode;
  moduleCode?: string;
  badges?: React.ReactNode;
  subtitle?: React.ReactNode;
  actions?: React.ReactNode;
  className?: string;
}

/**
 * Canonical SAP Fiori Horizon Dynamic Page Header used across module workspaces.
 */
export function PageHeader({
  breadcrumbs,
  title,
  moduleCode,
  badges,
  subtitle,
  actions,
  className,
}: PageHeaderProps) {
  return (
    <header
      className={cn(
        'flex flex-col gap-3 border-b border-border pb-4 lg:flex-row lg:items-end lg:justify-between',
        className
      )}
    >
      <div className="min-w-0">
        {breadcrumbs && breadcrumbs.length > 0 ? <Breadcrumbs items={breadcrumbs} /> : null}
        <div
          className={cn(
            'flex flex-wrap items-center gap-2',
            breadcrumbs && breadcrumbs.length > 0 && 'mt-1.5'
          )}
        >
          <h1 className="text-[22px] leading-tight font-semibold tracking-tight text-ink">{title}</h1>
          {moduleCode ? (
            <span className="inline-flex items-center rounded-md border border-context-border bg-context-bg px-2 py-0.5 font-mono text-xs font-semibold text-context-ink shrink-0">
              {moduleCode}
            </span>
          ) : null}
          {badges}
        </div>
        {subtitle ? <p className="mt-1 text-sm text-ink-muted">{subtitle}</p> : null}
      </div>
      {actions ? <div className="flex flex-wrap items-center gap-2 shrink-0">{actions}</div> : null}
    </header>
  );
}
