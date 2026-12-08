import * as React from 'react';
import { Loader2 } from 'lucide-react';
import { cn } from '../../lib/utils';

export type ButtonVariant =
  | 'primary'
  | 'secondary'
  | 'outline'
  | 'ghost'
  | 'danger'
  | 'danger-soft'
  | 'success';

export type ButtonSize = 'xs' | 'sm' | 'md' | 'lg' | 'icon';

export interface ButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: ButtonVariant;
  size?: ButtonSize;
  isLoading?: boolean;
  leftIcon?: React.ReactNode;
  rightIcon?: React.ReactNode;
}

const VARIANT_CLASSES: Record<ButtonVariant, string> = {
  primary:
    'bg-accent text-accent-ink hover:bg-accent-hover active:bg-accent-active border border-transparent font-semibold',
  secondary:
    'bg-surface-muted text-ink hover:bg-border-subtle border border-border',
  outline:
    'bg-surface text-accent hover:bg-accent-soft border border-accent-border font-medium',
  ghost:
    'bg-transparent text-ink-2 hover:bg-surface-muted hover:text-ink border border-transparent',
  danger:
    'bg-bad-solid text-solid-ink hover:bg-bad-solid-hover active:opacity-90 border border-transparent',
  'danger-soft':
    'bg-rose-50 text-bad hover:opacity-90 border border-bad-border',
  success:
    'bg-ok-solid text-solid-ink hover:bg-ok-solid-hover active:opacity-90 border border-transparent',
};

const SIZE_CLASSES: Record<ButtonSize, string> = {
  xs: 'h-7 px-2.5 text-xs gap-1.5 rounded-md',
  sm: 'h-8 px-3 text-xs gap-1.5 rounded-lg',
  md: 'h-[var(--erp-control-h)] px-3.5 text-sm gap-2 rounded-lg',
  lg: 'h-10 px-4 text-sm gap-2 rounded-lg',
  icon: 'h-8 w-8 p-0 rounded-lg',
};

export const Button = React.forwardRef<HTMLButtonElement, ButtonProps>(
  (
    {
      className,
      variant = 'primary',
      size = 'md',
      isLoading = false,
      disabled,
      leftIcon,
      rightIcon,
      type = 'button',
      children,
      ...props
    },
    ref
  ) => {
    const isDisabled = disabled || isLoading;

    return (
      <button
        ref={ref}
        type={type}
        disabled={isDisabled}
        className={cn(
          'relative inline-flex items-center justify-center font-medium whitespace-nowrap transition-colors duration-150 cursor-pointer disabled:opacity-55 disabled:cursor-not-allowed disabled:pointer-events-none select-none',
          VARIANT_CLASSES[variant],
          SIZE_CLASSES[size],
          className
        )}
        {...props}
      >
        <span
          className={cn(
            'inline-flex items-center justify-center gap-[inherit]',
            isLoading && 'opacity-0'
          )}
        >
          {leftIcon ? <span className="shrink-0 flex items-center">{leftIcon}</span> : null}
          {children}
          {rightIcon ? <span className="shrink-0 flex items-center">{rightIcon}</span> : null}
        </span>
        {isLoading ? (
          <span className="absolute inset-0 flex items-center justify-center">
            <Loader2 className="h-3.5 w-3.5 animate-spin shrink-0" aria-hidden="true" />
          </span>
        ) : null}
      </button>
    );
  }
);

Button.displayName = 'Button';
