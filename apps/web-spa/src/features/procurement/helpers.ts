import { toast } from 'sonner';
import { ApiClientError } from '../../lib/api';

export function showProcurementError(err: unknown, fallback: string) {
  if (err instanceof ApiClientError) {
    toast.error(err.message || fallback, {
      description: err.correlationId ? `Correlation ID: ${err.correlationId}` : undefined,
    });
    return;
  }
  toast.error(err instanceof Error ? err.message : fallback);
}

export function shortId(id: string): string {
  return id.length > 8 ? `${id.slice(0, 8)}...` : id;
}

export function indexById<T extends { id: string }>(items: T[]): Map<string, T> {
  return new Map(items.map((item) => [item.id, item]));
}

export function formatCodeName(
  map: Map<string, { code: string; name: string }>,
  id: string
): string {
  const match = map.get(id);
  return match ? `${match.code} — ${match.name}` : shortId(id);
}

export const PO_STATUS_TONE: Record<string, 'neutral' | 'info' | 'success'> = {
  Draft: 'neutral',
  Approved: 'info',
  Received: 'success',
};

export const PR_STATUS_TONE: Record<string, 'neutral' | 'warning' | 'success'> = {
  Draft: 'neutral',
  Submitted: 'warning',
  Approved: 'success',
};
