import { toast } from 'sonner';
import { ApiClientError } from './api';

export const UUID_REGEX =
  /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export type QueryParamValue = string | number | boolean | undefined | null;
export type QueryParamRecord = Record<string, QueryParamValue>;

export interface CodeNameRecord {
  code?: string | null;
  name?: string | null;
}

/**
 * Displays a standardized error toast, attaching the backend correlationId when present.
 */
export function showApiError(err: unknown, fallback: string): void {
  if (err instanceof ApiClientError) {
    toast.error(err.message || fallback, {
      description: err.correlationId ? `Correlation ID: ${err.correlationId}` : undefined,
    });
    return;
  }
  toast.error(err instanceof Error && err.message ? err.message : fallback);
}

/**
 * Truncates long identifiers (such as UUIDs) to 8 characters with an ellipsis.
 */
export function shortId(id: string): string {
  return id.length > 8 ? `${id.slice(0, 8)}...` : id;
}

/**
 * Builds an O(1) lookup Map keyed by `item.id`.
 */
export function indexById<T extends { id: string }>(items: readonly T[]): Map<string, T> {
  return new Map(items.map((item) => [item.id, item]));
}

/**
 * Formats a `{ code, name }` record (or looks up an ID from a Map) as `CODE — Name`.
 */
export function formatCodeName(
  record: CodeNameRecord | undefined,
  fallbackId?: string
): string;
export function formatCodeName(
  map: ReadonlyMap<string, CodeNameRecord>,
  id: string
): string;
export function formatCodeName(
  recordOrMap: CodeNameRecord | ReadonlyMap<string, CodeNameRecord> | undefined,
  fallbackId?: string
): string {
  const record =
    recordOrMap instanceof Map
      ? fallbackId
        ? recordOrMap.get(fallbackId)
        : undefined
      : recordOrMap;

  const code = record?.code?.trim() ?? '';
  const name = record?.name?.trim() ?? '';
  if (code && name) return `${code} — ${name}`;
  if (code) return code;
  if (name) return name;
  return fallbackId ? shortId(fallbackId) : '-';
}

/**
 * Returns today's UTC date formatted as `YYYY-MM-DD`.
 */
export function todayIso(): string {
  return new Date().toISOString().slice(0, 10);
}

/**
 * Adds `days` to a `YYYY-MM-DD` (or ISO) date string, or to today's UTC date when passed a single number.
 */
export function addDaysIso(baseDate: string, days: number): string;
export function addDaysIso(days: number): string;
export function addDaysIso(baseDateOrDays: string | number, maybeDays?: number): string {
  if (typeof baseDateOrDays === 'number') {
    const date = new Date();
    date.setUTCDate(date.getUTCDate() + baseDateOrDays);
    return date.toISOString().slice(0, 10);
  }

  const days = maybeDays ?? 0;
  const trimmed = baseDateOrDays.trim();
  const parsed = /^\d{4}-\d{2}-\d{2}$/.test(trimmed)
    ? new Date(`${trimmed}T00:00:00Z`)
    : new Date(trimmed);
  const date = Number.isNaN(parsed.getTime()) ? new Date() : parsed;
  date.setUTCDate(date.getUTCDate() + days);
  return date.toISOString().slice(0, 10);
}

/**
 * Trims an optional string and collapses empty/whitespace strings to `undefined`.
 */
export function cleanOptional(val: string | undefined | null): string | undefined {
  const trimmed = val?.trim();
  return trimmed ? trimmed : undefined;
}

/**
 * Builds a `URLSearchParams` object omitting `undefined`, `null`, empty strings, and `NaN`.
 */
export function buildSearchParams(params: QueryParamRecord): URLSearchParams {
  const sp = new URLSearchParams();
  for (const [key, value] of Object.entries(params)) {
    if (value === undefined || value === null || value === '') continue;
    if (typeof value === 'number' && Number.isNaN(value)) continue;
    sp.set(key, String(value));
  }
  return sp;
}

/**
 * Builds a `?k=v&...` query string omitting empty/null/undefined values, or `''` when empty.
 */
export function buildQuery(params: QueryParamRecord): string {
  const qs = buildSearchParams(params).toString();
  return qs ? `?${qs}` : '';
}
