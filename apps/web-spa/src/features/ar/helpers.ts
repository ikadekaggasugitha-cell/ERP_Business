export type ArBadgeTone = 'neutral' | 'success' | 'warning' | 'danger' | 'info' | 'brand';

export function arStatusTone(status?: string): ArBadgeTone {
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
