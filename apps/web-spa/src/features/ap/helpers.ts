import type { StatusTone } from '@/components/ui/StatusBadge';

export function apStatusTone(status?: string): StatusTone {
  switch ((status ?? '').toUpperCase()) {
    case 'RECORDED':
    case 'PAID':
    case 'POSTED':
      return 'success';
    case 'PARTIAL':
    case 'PENDING':
      return 'warning';
    case 'VOIDED':
    case 'CANCELLED':
      return 'danger';
    default:
      return 'neutral';
  }
}
