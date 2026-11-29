export function paymentStatusTone(
  status?: string,
): 'neutral' | 'success' | 'warning' | 'danger' | 'info' | 'brand' {
  switch ((status ?? '').toUpperCase()) {
    case 'SETTLED':
      return 'success';
    case 'RECONCILED':
      return 'brand';
    case 'FAILED':
    case 'CANCELLED':
      return 'danger';
    default:
      return 'neutral';
  }
}
