import { AlertTriangle, Bookmark, Check, Info, Minus, X } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { cn } from '../../lib/utils';

export type StatusTone = 'neutral' | 'success' | 'warning' | 'danger' | 'info' | 'brand';

export interface StatusBadgeProps {
  status: string;
  label?: string;
  tone?: StatusTone;
  showIcon?: boolean;
  dot?: boolean;
  className?: string;
}

const STATUS_TONE_MAP: Record<string, StatusTone> = {
  DRAFT: 'neutral',
  PENDING: 'warning',
  SOFT_CLOSED: 'warning',
  PARTIAL: 'warning',
  ON_LEAVE: 'warning',
  SUBMITTED: 'info',
  RELEASED: 'info',
  IN_PROGRESS: 'info',
  OPEN: 'info',
  CALCULATED: 'info',
  POSTED: 'success',
  APPROVED: 'success',
  SETTLED: 'success',
  PAID: 'success',
  ACTIVE: 'success',
  CONFIRMED: 'success',
  COMPLETED: 'success',
  MATCHED: 'success',
  ISSUED: 'brand',
  REPORTED: 'brand',
  CONVERTED: 'brand',
  REVERSED: 'danger',
  REJECTED: 'danger',
  VOIDED: 'danger',
  CANCELLED: 'danger',
  FAILED: 'danger',
  HARD_CLOSED: 'neutral',
  CLOSED: 'neutral',
  INACTIVE: 'neutral',
  LOCKED: 'danger',
  DISABLED: 'neutral',
  TERMINATED: 'danger',
  RECEIVED: 'success',
  DELIVERED: 'success',
  RECORDED: 'info',
  DISPATCHED: 'info',
  PARTIALLY_RECEIVED: 'warning',
  PARTIALLY_PAID: 'warning',
};

const TONE_CLASSES: Record<StatusTone, string> = {
  neutral: 'bg-surface-muted text-ink-2 border-border',
  success: 'bg-ok-soft text-ok border-ok-border',
  warning: 'bg-warn-soft text-warn border-warn-border',
  danger: 'bg-bad-soft text-bad border-bad-border',
  info: 'bg-info-soft text-info border-info-border',
  brand: 'bg-sys-soft text-sys border-sys-border',
};

const DOT_CLASSES: Record<StatusTone, string> = {
  neutral: 'bg-ink-muted',
  success: 'bg-ok',
  warning: 'bg-warn',
  danger: 'bg-bad',
  info: 'bg-info',
  brand: 'bg-sys',
};

const TONE_ICONS: Record<StatusTone, typeof Check> = {
  neutral: Minus,
  success: Check,
  warning: AlertTriangle,
  danger: X,
  info: Info,
  brand: Bookmark,
};

export function StatusBadge({
  status,
  label,
  tone,
  showIcon = true,
  dot = false,
  className,
}: StatusBadgeProps) {
  const { t } = useTranslation();
  const normalized = (status || 'UNKNOWN').trim().toUpperCase();
  const resolvedTone = tone ?? STATUS_TONE_MAP[normalized] ?? 'neutral';
  const translated = label ?? t(`statuses.${normalized}`, { defaultValue: status });
  const Icon = TONE_ICONS[resolvedTone];

  return (
    <span
      className={cn(
        'inline-flex items-center gap-1.5 rounded-md border px-2 py-0.5 text-xs font-medium whitespace-nowrap',
        TONE_CLASSES[resolvedTone],
        className
      )}
    >
      {showIcon ? (
        <Icon className="h-3 w-3 shrink-0" aria-hidden="true" />
      ) : dot ? (
        <span className={cn('h-1.5 w-1.5 rounded-full shrink-0', DOT_CLASSES[resolvedTone])} aria-hidden="true" />
      ) : null}
      <span>{translated}</span>
    </span>
  );
}
