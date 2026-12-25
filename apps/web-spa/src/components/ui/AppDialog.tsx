import * as React from 'react';
import * as DialogPrimitive from '@radix-ui/react-dialog';
import { X } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { cn } from '../../lib/utils';

export type DialogSize = 'sm' | 'md' | 'lg' | 'xl' | '2xl';

export interface AppDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onSave?: () => void;
  title: string;
  description?: string;
  size?: DialogSize;
  footer?: React.ReactNode;
  children: React.ReactNode;
  className?: string;
}

const SIZE_MAP: Record<DialogSize, string> = {
  sm: 'max-w-sm',
  md: 'max-w-md',
  lg: 'max-w-lg',
  xl: 'max-w-2xl',
  '2xl': 'max-w-4xl',
};

export function AppDialog({
  open,
  onOpenChange,
  onSave,
  title,
  description,
  size = 'lg',
  footer,
  children,
  className,
}: AppDialogProps) {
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
        <div className="fixed inset-0 z-50 flex items-center justify-center p-4 overflow-y-auto">
          <DialogPrimitive.Content
            asChild
            {...(!hasDescription ? { 'aria-describedby': undefined } : {})}
          >
            <div
              ref={containerRef}
              className={cn(
                'animate-erp-dialog-in relative w-full rounded-md border border-border bg-surface text-ink shadow-[var(--shadow-dialog)] focus:outline-none',
                'flex flex-col max-h-[88vh]',
                SIZE_MAP[size],
                className
              )}
            >
              <div className="flex items-start justify-between gap-4 border-b border-border px-5 py-3.5">
                <div className="min-w-0">
                  <DialogPrimitive.Title className="text-[15px] font-semibold text-ink">
                    {title}
                  </DialogPrimitive.Title>
                  {hasDescription ? (
                    <DialogPrimitive.Description className="mt-0.5 text-xs text-ink-muted">
                      {description}
                    </DialogPrimitive.Description>
                  ) : null}
                </div>

                <DialogPrimitive.Close
                  aria-label={t('app.closeDialog')}
                  className="inline-flex h-7 w-7 min-h-11 min-w-11 sm:min-h-0 sm:min-w-0 shrink-0 items-center justify-center rounded text-ink-muted hover:bg-surface-muted hover:text-ink cursor-pointer transition-colors"
                >
                  <X className="h-4 w-4" />
                </DialogPrimitive.Close>
              </div>

              <div className="flex-1 overflow-y-auto px-5 py-4">{children}</div>

              {footer ? (
                <div className="flex flex-wrap items-center justify-end gap-2 border-t border-border bg-surface-alt px-5 py-3 rounded-b-md">
                  {footer}
                </div>
              ) : null}
            </div>
          </DialogPrimitive.Content>
        </div>
      </DialogPrimitive.Portal>
    </DialogPrimitive.Root>
  );
}
