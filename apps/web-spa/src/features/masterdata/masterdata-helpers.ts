export const PARTY_TYPE_BADGE: Record<
  string,
  { label: string; tone: 'brand' | 'info' | 'warning' }
> = {
  customer: { label: 'Customer', tone: 'info' },
  vendor: { label: 'Vendor', tone: 'warning' },
  both: { label: 'Both', tone: 'brand' },
};

export const ITEM_TYPE_BADGE: Record<
  string,
  { label: string; tone: 'success' | 'info' | 'neutral' }
> = {
  stock: { label: 'Stock', tone: 'success' },
  service: { label: 'Service', tone: 'info' },
  asset: { label: 'Asset', tone: 'neutral' },
};
