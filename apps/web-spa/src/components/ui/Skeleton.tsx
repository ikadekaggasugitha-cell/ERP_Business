import { cn } from '../../lib/utils';

export function Skeleton({ className }: { className?: string }) {
  return (
    <div
      aria-hidden="true"
      className={cn('animate-pulse rounded-[3px] bg-surface-muted', className)}
    />
  );
}

export function KpiSkeleton({ className }: { className?: string }) {
  return (
    <div
      aria-hidden="true"
      className={cn(
        'rounded-md border border-border bg-surface px-4 py-3.5 space-y-2.5',
        className
      )}
    >
      <div className="flex items-center justify-between">
        <Skeleton className="h-3 w-28" />
        <Skeleton className="h-3 w-12" />
      </div>
      <Skeleton className="h-6 w-36" />
      <Skeleton className="h-3 w-24" />
    </div>
  );
}

export function CardSkeleton({ className }: { className?: string }) {
  return (
    <div
      aria-hidden="true"
      className={cn(
        'rounded-md border border-border bg-surface p-4 space-y-3',
        className
      )}
    >
      <div className="space-y-1.5">
        <Skeleton className="h-4 w-44" />
        <Skeleton className="h-3 w-64" />
      </div>
      <Skeleton className="h-32 w-full rounded" />
    </div>
  );
}

export function TableSkeleton({
  rows = 6,
  columns = 5,
}: {
  rows?: number;
  columns?: number;
}) {
  return (
    <div aria-hidden="true" className="divide-y divide-border-subtle">
      {Array.from({ length: rows }).map((_, rowIdx) => (
        <div key={rowIdx} className="flex items-center gap-4 px-3.5 py-3">
          {Array.from({ length: columns }).map((__, colIdx) => (
            <Skeleton
              key={colIdx}
              className={cn(
                'h-3.5 flex-1',
                colIdx === 0 && 'max-w-28',
                colIdx === columns - 1 && 'max-w-20'
              )}
            />
          ))}
        </div>
      ))}
    </div>
  );
}
