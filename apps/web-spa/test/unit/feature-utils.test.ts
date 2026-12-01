import { beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('sonner', () => ({
  toast: {
    error: vi.fn(),
  },
}));

import { toast } from 'sonner';
import { ApiClientError } from '../../src/lib/api';
import {
  addDaysIso,
  buildQuery,
  buildSearchParams,
  cleanOptional,
  formatCodeName,
  indexById,
  shortId,
  showApiError,
  todayIso,
} from '../../src/lib/feature-utils';

describe('Shared Feature Utilities', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  describe('showApiError', () => {
    it('formats ApiClientError with correlationId description', () => {
      const err = new ApiClientError('CONFLICT', 'Period is closed', 409, 'corr-abc-123');
      showApiError(err, 'Fallback error');

      expect(toast.error).toHaveBeenCalledWith('Period is closed', {
        description: 'Correlation ID: corr-abc-123',
      });
    });

    it('uses fallback when ApiClientError message is empty and omits undefined correlationId', () => {
      const err = new ApiClientError('ERR', '', 500);
      showApiError(err, 'Unable to save invoice');

      expect(toast.error).toHaveBeenCalledWith('Unable to save invoice', {
        description: undefined,
      });
    });

    it('handles standard Error and non-Error values cleanly', () => {
      showApiError(new Error('Network timeout'), 'Fallback');
      expect(toast.error).toHaveBeenCalledWith('Network timeout');

      showApiError(new Error(''), 'Empty error fallback');
      expect(toast.error).toHaveBeenCalledWith('Empty error fallback');

      showApiError('unexpected string error', 'Unknown failure');
      expect(toast.error).toHaveBeenCalledWith('Unknown failure');
    });
  });

  describe('shortId', () => {
    it('truncates IDs longer than 8 characters and preserves short IDs', () => {
      expect(shortId('11111111-2222-3333-4444-555555555555')).toBe('11111111...');
      expect(shortId('123456789')).toBe('12345678...');
      expect(shortId('12345678')).toBe('12345678');
      expect(shortId('PO-01')).toBe('PO-01');
      expect(shortId('')).toBe('');
    });
  });

  describe('indexById', () => {
    it('indexes readonly arrays by id in O(1) Map lookup', () => {
      const items = [
        { id: 'v1', code: 'V-01', name: 'Acme' },
        { id: 'v2', code: 'V-02', name: 'Globex' },
      ] as const;

      const map = indexById(items);
      expect(map.size).toBe(2);
      expect(map.get('v1')?.name).toBe('Acme');
      expect(map.get('v2')?.code).toBe('V-02');
      expect(map.get('missing')).toBeUndefined();
    });
  });

  describe('formatCodeName', () => {
    it('formats record objects with code, name, or fallbackId', () => {
      expect(formatCodeName({ code: 'V001', name: 'PT Sinergi' })).toBe('V001 — PT Sinergi');
      expect(formatCodeName({ code: 'V001', name: null })).toBe('V001');
      expect(formatCodeName({ code: '', name: 'PT Sinergi' })).toBe('PT Sinergi');
      expect(formatCodeName({}, '11111111-2222-3333-4444-555555555555')).toBe('11111111...');
      expect(formatCodeName(undefined, 'short-id')).toBe('short-id');
      expect(formatCodeName(undefined)).toBe('-');
    });

    it('supports Map lookup overload matching feature workspace patterns', () => {
      const map = indexById([
        { id: 'aaaaaaaa-1111-2222-3333-444444444444', code: 'WH-JKT', name: 'Jakarta Main' },
      ]);

      expect(formatCodeName(map, 'aaaaaaaa-1111-2222-3333-444444444444')).toBe(
        'WH-JKT — Jakarta Main'
      );
      expect(formatCodeName(map, 'bbbbbbbb-1111-2222-3333-444444444444')).toBe('bbbbbbbb...');
    });
  });

  describe('todayIso and addDaysIso', () => {
    it('returns YYYY-MM-DD for todayIso', () => {
      expect(todayIso()).toMatch(/^\d{4}-\d{2}-\d{2}$/);
    });

    it('adds positive and negative days across month and leap-year boundaries', () => {
      expect(addDaysIso('2026-01-31', 1)).toBe('2026-02-01');
      expect(addDaysIso('2026-01-31', 30)).toBe('2026-03-02');
      expect(addDaysIso('2024-02-28', 1)).toBe('2024-02-29');
      expect(addDaysIso('2026-03-01', -1)).toBe('2026-02-28');
      expect(addDaysIso('2026-12-30', 5)).toBe('2027-01-04');
    });

    it('supports single-argument offset from today', () => {
      expect(addDaysIso(0)).toBe(todayIso());
      expect(addDaysIso(30)).toBe(addDaysIso(todayIso(), 30));
    });
  });

  describe('cleanOptional', () => {
    it('trims strings and returns undefined for empty, whitespace, null, or undefined', () => {
      expect(cleanOptional('  hello  ')).toBe('hello');
      expect(cleanOptional('')).toBeUndefined();
      expect(cleanOptional('   ')).toBeUndefined();
      expect(cleanOptional(null)).toBeUndefined();
      expect(cleanOptional(undefined)).toBeUndefined();
    });
  });

  describe('buildQuery and buildSearchParams', () => {
    it('skips empty, null, undefined, and NaN values while preserving false and 0', () => {
      expect(
        buildQuery({
          page: 1,
          size: 25,
          active: false,
          zero: 0,
          status: 'POSTED',
          empty: '',
          nil: null,
          missing: undefined,
          notANumber: Number.NaN,
        })
      ).toBe('?page=1&size=25&active=false&zero=0&status=POSTED');

      expect(buildQuery({ a: undefined, b: null, c: '' })).toBe('');
      expect(buildQuery({})).toBe('');
    });

    it('returns URLSearchParams directly via buildSearchParams', () => {
      const sp = buildSearchParams({ page: 2, search: 'PT Baja', filter: null });
      expect(sp).toBeInstanceOf(URLSearchParams);
      expect(sp.get('page')).toBe('2');
      expect(sp.get('search')).toBe('PT Baja');
      expect(sp.has('filter')).toBe(false);
    });
  });
});
