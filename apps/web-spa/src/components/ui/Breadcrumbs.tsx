import * as TanstackRouter from '@tanstack/react-router';
import { ChevronRight, Home } from 'lucide-react';
import { cn } from '../../lib/utils';

const Link = TanstackRouter.Link;
let safeUseRouter: ((opts?: { warn?: boolean }) => unknown) | null = null;
try {
  if ('useRouter' in TanstackRouter && typeof TanstackRouter.useRouter === 'function') {
    safeUseRouter = TanstackRouter.useRouter as (opts?: { warn?: boolean }) => unknown;
  }
} catch {
  safeUseRouter = null;
}

export interface BreadcrumbItem {
  label: string;
  to?: string;
}

export interface BreadcrumbsProps {
  items: BreadcrumbItem[];
  className?: string;
  showHome?: boolean;
}

export function Breadcrumbs({ items, className, showHome = true }: BreadcrumbsProps) {
  const hasRouter = Boolean(safeUseRouter ? safeUseRouter({ warn: false }) : true);

  return (
    <nav aria-label="Breadcrumb" className={cn('flex items-center text-xs text-ink-muted', className)}>
      <ol className="flex items-center flex-wrap gap-1.5">
        {showHome ? (
          <li className="inline-flex items-center gap-1.5">
            {hasRouter ? (
              <Link
                to="/"
                className="inline-flex min-h-11 min-w-11 -my-3.5 sm:min-h-0 sm:min-w-0 sm:my-0 items-center justify-center text-ink-muted hover:text-ink transition-colors"
                aria-label="Home"
              >
                <Home className="h-3.5 w-3.5" />
              </Link>
            ) : (
              <a
                href="/"
                className="inline-flex min-h-11 min-w-11 -my-3.5 sm:min-h-0 sm:min-w-0 sm:my-0 items-center justify-center text-ink-muted hover:text-ink transition-colors"
                aria-label="Home"
              >
                <Home className="h-3.5 w-3.5" />
              </a>
            )}
            {items.length > 0 ? <ChevronRight className="h-3.5 w-3.5 text-border-strong" /> : null}
          </li>
        ) : null}

        {items.map((item, idx) => {
          const isLast = idx === items.length - 1;
          return (
            <li key={`${item.label}-${idx}`} className="inline-flex items-center gap-1.5">
              {item.to && !isLast ? (
                hasRouter ? (
                  <Link
                    to={item.to as '/'}
                    className="hover:text-ink transition-colors font-medium"
                  >
                    {item.label}
                  </Link>
                ) : (
                  <a
                    href={item.to}
                    className="hover:text-ink transition-colors font-medium"
                  >
                    {item.label}
                  </a>
                )
              ) : (
                <span
                  aria-current={isLast ? 'page' : undefined}
                  className={cn(
                    isLast ? 'font-medium text-ink' : 'text-ink-muted'
                  )}
                >
                  {item.label}
                </span>
              )}
              {!isLast ? (
                <ChevronRight className="h-3.5 w-3.5 text-border-strong shrink-0" />
              ) : null}
            </li>
          );
        })}
      </ol>
    </nav>
  );
}
