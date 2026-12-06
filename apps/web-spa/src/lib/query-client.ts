import { QueryClient, type Query } from '@tanstack/react-query';

const DETAIL_KEY_SEGMENTS = new Set([
  'detail',
  'instance-detail',
  'user-roles',
  'role-permissions',
  'employee',
  'employments',
  'compensations',
  'members',
  'wbs',
  'depreciations',
  'transactions',
]);

/**
 * Keeps previously rendered list/filter/page data mounted while the next queryKey fetches
 * so tables, trees, and dashboards update in-place without collapsing scrollHeight.
 * Detail-by-ID drawer queries opt out to avoid flashing a previously inspected record.
 */
export function keepListPreviousData<T>(
  previousData: T | undefined,
  previousQuery: Query | undefined
): T | undefined {
  if (!previousQuery) return undefined;
  const hasDetailSegment = previousQuery.queryKey.some(
    (part) => typeof part === 'string' && DETAIL_KEY_SEGMENTS.has(part)
  );
  return hasDetailSegment ? undefined : previousData;
}

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30 * 1000,
      gcTime: 5 * 60 * 1000,
      placeholderData: keepListPreviousData,
      retry: (failureCount, error) => {
        const status = (error as { status?: number } | null)?.status;
        if (status && [400, 401, 403, 404, 409, 422].includes(status)) {
          return false;
        }
        return failureCount < 2;
      },
      refetchOnWindowFocus: false,
    },
    mutations: {
      retry: false,
    },
  },
});
