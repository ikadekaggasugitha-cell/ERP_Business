import * as React from 'react';
import * as DialogPrimitive from '@radix-ui/react-dialog';
import { X } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { cn } from '../../lib/utils';

export type DrawerSize = 'md' | 'lg' | 'xl';

export interface SideDrawerProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onSave?: () => void;
  title: string;
  titleBadge?: React.ReactNode;
  description?: string;
  size?: DrawerSize;
  footer?: React.ReactNode;
  children: React.ReactNode;
  className?: string;
}

const DRAWER_WIDTH: Record<DrawerSize, string> = {
  md: 'sm:max-w-md',
  lg: 'sm:max-w-lg',
  xl: 'sm:max-w-2xl',
};

export function SideDrawer({
  open,
  onOpenChange,
  onSave,
  title,
  titleBadge,
  description,
  size = 'lg',
  footer,
  children,
  className,
}: SideDrawerProps) {
  const { t } = useTranslation();
  const hasDescription = Boolean(description?.trim());
  const containerRef = React.useRef<HTMLDivElement>(null);

  React.useEffect(() => {
    if (!open) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 's') {
        e.preventDefault();
        if (onSave) {
          onSave();
          return;
        }
        const root = containerRef.current;
        if (!root) return;
        const form = root.querySelector('form');
        if (form) {
          form.requestSubmit();
          return;
        }
        const submitBtn = root.querySelector<HTMLButtonElement>('button[type="submit"]:not(:disabled)');
        submitBtn?.click();
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [open, onSave]);

  return (
    <DialogPrimitive.Root open={open} onOpenChange={onOpenChange}>
      <DialogPrimitive.Portal>
        <DialogPrimitive.Overlay className="fixed inset-0 z-50 bg-scrim" />
        <DialogPrimitive.Content
          asChild
          {...(!hasDescription ? { 'aria-describedby': undefined } : {})}
        >
          <div
            ref={containerRef}
            className={cn(
              'animate-erp-drawer-in fixed z-50 flex flex-col border border-border bg-surface text-ink shadow-[var(--shadow-drawer)] focus:outline-none',
              'inset-x-0 bottom-0 max-h-[90vh] rounded-t-md',
              'sm:inset-y-0 sm:right-0 sm:left-auto sm:max-h-none sm:h-full sm:w-full sm:rounded-none sm:border-l',
              DRAWER_WIDTH[size],
              className
            )}
          >
            <div className="mx-auto mt-2 h-1 w-10 rounded-full bg-border-strong sm:hidden" />

            <div className="flex items-start justify-between gap-4 border-b border-border px-5 py-3.5">
              <div className="min-w-0">
                <div className="flex flex-wrap items-center gap-2">
                  <DialogPrimitive.Title className="text-[15px] font-semibold text-ink">
                    {title}
                  </DialogPrimitive.Title>
                  {titleBadge}
                </div>
                {hasDescription ? (
                  <DialogPrimitive.Description className="mt-0.5 text-xs text-ink-muted">
                    {description}
                  </DialogPrimitive.Description>
                ) : null}
              </div>

              <DialogPrimitive.Close
                aria-label={t('app.closePanel')}
                className="inline-flex h-7 w-7 shrink-0 items-center justify-center rounded text-ink-muted hover:bg-surface-muted hover:text-ink cursor-pointer transition-colors"
              >
                <X className="h-4 w-4" />
              </DialogPrimitive.Close>
            </div>

            <div className="flex-1 overflow-y-auto px-5 py-4">{children}</div>

            {footer ? (
              <div className="flex flex-wrap items-center justify-end gap-2 border-t border-border bg-surface-alt px-5 py-3">
                {footer}
              </div>
            ) : null}
          </div>
        </DialogPrimitive.Content>
      </DialogPrimitive.Portal>
    </DialogPrimitive.Root>
  );
}
