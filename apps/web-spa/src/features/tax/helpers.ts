export type TaxBadgeTone = 'neutral' | 'success' | 'warning' | 'danger' | 'info' | 'brand';

export function efakturTone(status?: string): TaxBadgeTone {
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
