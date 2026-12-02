import type { StatusTone } from '@/components/ui/StatusBadge';

export function efakturTone(status?: string): StatusTone {
  switch ((status ?? '').toUpperCase()) {
    case 'REPORTED':
      return 'brand';
    case 'APPROVED':
      return 'success';
    case 'REJECTED':
      return 'danger';
    default:
      return 'neutral';
  }
}
