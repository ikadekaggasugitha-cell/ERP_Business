import { cn } from '../../lib/utils';

export interface BrandLogoProps {
  size?: 'sm' | 'md' | 'lg';
  className?: string;
}

const SIZE_CLASSES: Record<NonNullable<BrandLogoProps['size']>, string> = {
  sm: 'h-7 w-7 rounded-md',
  md: 'h-8 w-8 rounded-lg',
  lg: 'h-10 w-10 rounded-xl',
};

/**
 * SAP Fiori Horizon geometric enterprise emblem calibrated to Horizon tokens.
 */
export function BrandLogo({ size = 'md', className }: BrandLogoProps) {
  return (
    <span
      className={cn(
        'inline-flex shrink-0 items-center justify-center border border-accent-border bg-accent-soft shadow-[var(--shadow-card)]',
        SIZE_CLASSES[size],
        className
      )}
      aria-hidden="true"
    >
      <svg viewBox="0 0 28 28" className="h-[74%] w-[74%]" fill="none">
        <path d="M 14 4.5 L 22.5 10 L 18.5 19 L 14 16 Z" fill="var(--erp-accent)" />
        <path d="M 14 4.5 L 5.5 10 L 9.5 19 L 14 13 Z" fill="var(--erp-ink)" />
        <path d="M 9.5 19 L 14 14.5 L 18.5 19 L 14 23.5 Z" fill="var(--erp-brand-400)" />
        <path d="M 14 6.2 L 17.5 10.5 L 14 13.5 L 10.5 10.5 Z" fill="var(--erp-accent-ink)" fillOpacity="0.92" />
      </svg>
    </span>
  );
}
