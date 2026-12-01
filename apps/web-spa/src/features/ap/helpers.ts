export type ApBadgeTone = 'neutral' | 'success' | 'warning' | 'danger' | 'info' | 'brand';

export function apStatusTone(status?: string): ApBadgeTone {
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
