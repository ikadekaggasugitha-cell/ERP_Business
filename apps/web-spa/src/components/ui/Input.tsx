import * as React from 'react';
import { cn } from '../../lib/utils';

export interface InputProps extends React.InputHTMLAttributes<HTMLInputElement> {
  error?: boolean;
  numeric?: boolean;
  leftIcon?: React.ReactNode;
  rightAdornment?: React.ReactNode;
}

export const Input = React.forwardRef<HTMLInputElement, InputProps>(
  ({ className, error, numeric, leftIcon, rightAdornment, type = 'text', ...props }, ref) => {
    const baseInputClass = cn(
      'w-full h-[var(--erp-control-h)] min-h-11 sm:min-h-0 rounded-lg border bg-surface px-3 text-[length:var(--erp-control-text)] text-ink placeholder:text-ink-muted transition-colors',
      error
        ? 'border-bad focus-visible:outline-2 focus-visible:outline-bad'
        : 'border-border-strong hover:border-ink-2 focus-visible:outline-2 focus-visible:outline-focus',
      'disabled:cursor-not-allowed disabled:opacity-55 disabled:bg-surface-muted disabled:text-ink-muted',
      numeric && 'font-money text-right',
      leftIcon ? 'pl-9' : '',
      rightAdornment ? 'pr-10' : '',
      className
    );

    if (!leftIcon && !rightAdornment) {
      return <input ref={ref} type={type} className={baseInputClass} aria-invalid={error || undefined} {...props} />;
    }

    return (
      <div className="relative flex items-center w-full">
        {leftIcon ? (
          <span className="pointer-events-none absolute left-3 text-ink-muted flex items-center">
            {leftIcon}
          </span>
        ) : null}
        <input ref={ref} type={type} className={baseInputClass} aria-invalid={error || undefined} {...props} />
        {rightAdornment ? (
          <span className="absolute right-2.5 flex items-center text-ink-muted">
            {rightAdornment}
          </span>
        ) : null}
      </div>
    );
  }
);

Input.displayName = 'Input';
