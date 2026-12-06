import * as React from 'react';
import { FolderOpen, RotateCcw } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { cn } from '../../lib/utils';
import { Button } from './Button';

export interface EmptyStateProps {
  title?: string;
  description?: string;
  action?: React.ReactNode;
  onResetFilters?: () => void;
  imageSrc?: string;
  className?: string;
}

export function EmptyState({
  title,
  description,
  action,
  onResetFilters,
  imageSrc,
  className,
}: EmptyStateProps) {
  const { t } = useTranslation();
  const [imgFailed, setImgFailed] = React.useState(false);

  return (
    <div
      className={cn(
        'flex flex-col items-center justify-center text-center py-12 px-6',
        className
      )}
    >
      {!imgFailed && imageSrc ? (
        <img
          src={imageSrc}
          alt=""
          onError={() => setImgFailed(true)}
          className="h-20 w-20 object-contain mb-3 opacity-85"
        />
      ) : (
        <div className="mb-3 flex h-12 w-12 items-center justify-center rounded-xl border border-accent-border bg-accent-soft text-accent">
          <FolderOpen className="h-5 w-5" aria-hidden="true" />
        </div>
      )}

      <h3 className="text-sm font-medium text-ink">
        {title ?? t('table.emptyTitle')}
      </h3>
      <p className="mt-1 max-w-md text-xs text-ink-muted leading-relaxed">
        {description ?? t('table.emptyDescription')}
      </p>

      {action || onResetFilters ? (
        <div className="mt-4 flex flex-wrap items-center justify-center gap-2">
          {onResetFilters ? (
            <Button
              variant="outline"
              size="sm"
              leftIcon={<RotateCcw className="h-3.5 w-3.5" />}
              onClick={onResetFilters}
            >
              {t('actions.resetFilters')}
            </Button>
          ) : null}
          {action}
        </div>
      ) : null}
    </div>
  );
}
