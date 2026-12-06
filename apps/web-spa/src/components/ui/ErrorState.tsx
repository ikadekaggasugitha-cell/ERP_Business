import * as React from 'react';
import { AlertTriangle, Check, Copy, RefreshCw } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { ApiClientError } from '../../lib/api';
import { cn } from '../../lib/utils';
import { Button } from './Button';

export interface ErrorStateProps {
  error?: unknown;
  title?: string;
  message?: string;
  code?: string;
  correlationId?: string;
  onRetry?: () => void;
  className?: string;
}

export function ErrorState({
  error,
  title,
  message,
  code,
  correlationId,
  onRetry,
  className,
}: ErrorStateProps) {
  const { t } = useTranslation();
  const [copied, setCopied] = React.useState(false);

  const apiErr = error instanceof ApiClientError ? error : null;
  const resolvedCode = code ?? apiErr?.code ?? 'REQUEST_FAILED';
  const resolvedMessage =
    message ??
    (error instanceof Error ? error.message : t('errors.boundaryDesc'));
  const resolvedCorrelation = correlationId ?? apiErr?.correlationId;

  const handleCopy = async () => {
    if (!resolvedCorrelation) return;
    try {
      await navigator.clipboard.writeText(resolvedCorrelation);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      // Ignore clipboard API failure in restricted environments
    }
  };

  return (
    <div
      role="alert"
      className={cn(
        'rounded-lg border border-bad-border bg-bad-soft p-6 text-center',
        className
      )}
    >
      <AlertTriangle className="mx-auto mb-3 h-6 w-6 text-bad" aria-hidden="true" />

      <h3 className="text-sm font-semibold text-ink">
        {title ?? t('errors.boundaryTitle')}
      </h3>
      <p className="mx-auto mt-1 max-w-lg text-xs text-ink-2 leading-relaxed">
        {resolvedMessage}
      </p>

      <div className="mt-3 flex flex-wrap items-center justify-center gap-2 text-xs">
        <span className="rounded border border-bad-border bg-surface px-2 py-0.5 text-bad">
          {t('errors.errorCode')}: <span className="font-mono">{resolvedCode}</span>
        </span>
        {resolvedCorrelation ? (
          <button
            type="button"
            onClick={handleCopy}
            className="inline-flex items-center gap-1 rounded border border-bad-border bg-surface px-2 py-0.5 text-ink-2 hover:bg-surface-alt cursor-pointer"
          >
            <span>
              CID: <span className="font-mono">{resolvedCorrelation.slice(0, 12)}…</span>
            </span>
            {copied ? (
              <Check className="h-3 w-3 text-ok" />
            ) : (
              <Copy className="h-3 w-3" />
            )}
          </button>
        ) : null}
      </div>

      {onRetry ? (
        <div className="mt-4">
          <Button
            variant="outline"
            size="sm"
            leftIcon={<RefreshCw className="h-3.5 w-3.5" />}
            onClick={onRetry}
          >
            {t('actions.retry')}
          </Button>
        </div>
      ) : null}
    </div>
  );
}
