import * as React from 'react';
import { ArrowDownRight, ArrowUpRight, Minus } from 'lucide-react';
import { cn } from '../../lib/utils';
import { KpiSkeleton } from './Skeleton';
import type { StatusTone } from './StatusBadge';

export interface KpiCardProps {
  label: string;
  value: string | React.ReactNode;
  serviceId?: string;
  subtitle?: string;
  delta?: string;
  deltaDirection?: 'up' | 'down' | 'flat';
  badge?: string;
  badgeTone?: StatusTone;
  freshness?: string;
  icon?: React.ReactNode;
  accent?: 'brand' | 'emerald' | 'amber' | 'rose' | 'sky';
  isLoading?: boolean;
  onClick?: () => void;
  className?: string;
}

const BADGE_TONE_CLASSES: Record<StatusTone, string> = {
  neutral: 'border-border bg-surface-muted text-ink-2',
  success: 'border-ok-border bg-ok-soft text-ok',
  warning: 'border-warn-border bg-warn-soft text-warn',
  danger: 'border-bad-border bg-bad-soft text-bad',
  info: 'border-info-border bg-info-soft text-info',
  brand: 'border-sys-border bg-sys-soft text-sys',
};

export function KpiCard({
  label,
  value,
  serviceId,
  subtitle,
  delta,
  deltaDirection = 'flat',
  badge,
  badgeTone = 'neutral',
  freshness,
  icon,
  isLoading = false,
  onClick,
  className,
}: KpiCardProps) {
  if (isLoading) {
    return <KpiSkeleton className={className} />;
  }

  const Wrapper = onClick ? 'button' : 'div';

  return (
    <Wrapper
      type={onClick ? 'button' : undefined}
      onClick={onClick}
      className={cn(
        'w-full text-left rounded-xl border border-border bg-surface px-4 py-3.5 shadow-[var(--shadow-card)] transition-colors',
        onClick && 'cursor-pointer hover:border-accent-border hover:bg-surface-alt',
        className
      )}
    >
      <div className="flex items-center justify-between gap-2">
        <span className="text-xs font-medium text-ink-muted truncate">
          {label}
        </span>
        {serviceId ? (
          <span className="font-mono text-[10px] text-ink-muted shrink-0">
            {serviceId}
          </span>
        ) : icon ? (
          <span className="text-ink-muted shrink-0" aria-hidden="true">
            {icon}
          </span>
        ) : null}
      </div>

      <div className="mt-2 text-[17px] sm:text-[18px] 2xl:text-[20px] font-semibold tracking-tight text-ink tabular-nums truncate">
        {value}
      </div>

      {delta || badge || subtitle || freshness ? (
        <div className="mt-2.5 flex flex-wrap items-center justify-between gap-2 text-xs">
          <div className="flex items-center gap-2 min-w-0">
            {badge ? (
              <span
                className={cn(
                  'inline-flex items-center rounded-[3px] border px-1.5 py-0.5 text-[11px] font-medium whitespace-nowrap shrink-0',
                  BADGE_TONE_CLASSES[badgeTone]
                )}
              >
                {badge}
              </span>
            ) : null}
            {delta ? (
              <span
                className={cn(
                  'inline-flex items-center gap-0.5 font-medium font-money',
                  deltaDirection === 'up' && 'text-ok',
                  deltaDirection === 'down' && 'text-bad',
                  deltaDirection === 'flat' && 'text-ink-muted'
                )}
              >
                {deltaDirection === 'up' ? (
                  <ArrowUpRight className="h-3.5 w-3.5" />
                ) : deltaDirection === 'down' ? (
                  <ArrowDownRight className="h-3.5 w-3.5" />
                ) : (
                  <Minus className="h-3 w-3" />
                )}
                {delta}
              </span>
            ) : null}
            {subtitle ? (
              <span className="text-[11px] text-ink-muted truncate">{subtitle}</span>
            ) : null}
          </div>

          {freshness ? (
            <span className="text-[11px] text-ink-muted shrink-0 font-mono">
              {freshness}
            </span>
          ) : null}
        </div>
      ) : null}
    </Wrapper>
  );
}
