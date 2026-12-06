import * as React from 'react';
import { cn } from '../../lib/utils';

export interface TextareaProps extends React.TextareaHTMLAttributes<HTMLTextAreaElement> {
  error?: boolean;
}

export const Textarea = React.forwardRef<HTMLTextAreaElement, TextareaProps>(
  ({ className, error, ...props }, ref) => {
    return (
      <textarea
        ref={ref}
        aria-invalid={error || undefined}
        className={cn(
          'w-full min-h-20 rounded border bg-surface px-3 py-2 text-[13px] text-ink placeholder:text-ink-muted transition-colors',
          error
            ? 'border-bad focus-visible:outline-2 focus-visible:outline-bad'
            : 'border-border-strong focus-visible:outline-2 focus-visible:outline-focus',
          'disabled:cursor-not-allowed disabled:opacity-55 disabled:bg-surface-muted disabled:text-ink-muted',
          className
        )}
        {...props}
      />
    );
  }
);

Textarea.displayName = 'Textarea';
