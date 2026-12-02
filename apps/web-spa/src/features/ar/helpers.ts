import type { StatusTone } from '@/components/ui/StatusBadge';

export function arStatusTone(status?: string): StatusTone {
  switch ((status ?? '').toUpperCase()) {
    case 'PAID':
      return 'success';
    case 'ISSUED':
      return 'brand';
    case 'OVERDUE':
    case 'VOIDED':
      return 'danger';
    default:
      return 'neutral';
  }
}
