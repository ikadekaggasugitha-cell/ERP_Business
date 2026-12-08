import * as React from 'react';
import * as PopoverPrimitive from '@radix-ui/react-popover';
import {
  AlertCircle,
  AlertTriangle,
  Bell,
  CheckCheck,
  CheckCircle2,
  Info,
  Trash2,
} from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { cn, formatDateTime } from '../../lib/utils';
import { useUiStore, type UiNotification } from '../../store/ui-store';
import { Button } from '../ui/Button';

const TYPE_ICON: Record<UiNotification['type'], React.ReactNode> = {
  success: <CheckCircle2 className="h-4 w-4 text-ok shrink-0" aria-hidden="true" />,
  warning: <AlertTriangle className="h-4 w-4 text-warn shrink-0" aria-hidden="true" />,
  error: <AlertCircle className="h-4 w-4 text-bad shrink-0" aria-hidden="true" />,
  info: <Info className="h-4 w-4 text-info shrink-0" aria-hidden="true" />,
};

export interface NotificationPopoverProps {
  inverted?: boolean;
}

export function NotificationPopover({ inverted = false }: NotificationPopoverProps) {
  const { t } = useTranslation();
  const { notifications, locale, markAsRead, markAllAsRead, clearNotifications } =
    useUiStore();
  const unreadCount = notifications.filter((n) => !n.read).length;

  return (
    <PopoverPrimitive.Root>
      <PopoverPrimitive.Trigger asChild>
        <button
          type="button"
          aria-label={t('app.notifications')}
          className={cn(
            'relative inline-flex h-8 w-8 items-center justify-center rounded-lg cursor-pointer transition-colors',
            inverted
              ? 'text-shell-muted hover:bg-shell-surface-hover hover:text-shell-ink'
              : 'text-ink-2 hover:bg-surface-muted hover:text-ink'
          )}
        >
          <Bell className="h-4 w-4" />
          {unreadCount > 0 ? (
            <span className="absolute right-0.5 top-0.5 inline-flex min-w-4 h-4 items-center justify-center rounded-[3px] bg-accent px-1 text-xs font-semibold text-accent-ink leading-none">
              {unreadCount > 99 ? '99+' : unreadCount}
            </span>
          ) : null}
        </button>
      </PopoverPrimitive.Trigger>

      <PopoverPrimitive.Portal>
        <PopoverPrimitive.Content
          align="end"
          sideOffset={6}
          className="z-50 w-80 sm:w-96 overflow-hidden rounded-md border border-border bg-surface text-ink shadow-[var(--shadow-popover)]"
        >
          <div className="flex items-center justify-between border-b border-border px-3.5 py-2.5 bg-surface-alt">
            <div className="flex items-center gap-2">
              <span className="text-xs font-semibold text-ink">{t('app.notifications')}</span>
              {unreadCount > 0 ? (
                <span className="rounded-[3px] border border-bad-border bg-bad-soft px-1.5 py-0.5 text-xs font-medium text-bad">
                  {t('app.newCount', { count: unreadCount })}
                </span>
              ) : null}
            </div>

            <div className="flex items-center gap-1">
              {unreadCount > 0 ? (
                <Button
                  variant="ghost"
                  size="xs"
                  leftIcon={<CheckCheck className="h-3.5 w-3.5" />}
                  onClick={markAllAsRead}
                >
                  {t('app.markAllRead')}
                </Button>
              ) : null}
              {notifications.length > 0 ? (
                <Button
                  variant="ghost"
                  size="xs"
                  aria-label={t('app.clearAll')}
                  onClick={clearNotifications}
                >
                  <Trash2 className="h-3.5 w-3.5 text-ink-muted hover:text-bad" />
                </Button>
              ) : null}
            </div>
          </div>

          <div className="max-h-80 overflow-y-auto divide-y divide-border-subtle">
            {notifications.length === 0 ? (
              <div className="py-10 px-4 text-center text-xs text-ink-muted">
                {t('app.noNotifications')}
              </div>
            ) : (
              notifications.map((item) => (
                <button
                  key={item.id}
                  type="button"
                  onClick={() => markAsRead(item.id)}
                  className={cn(
                    'flex w-full items-start gap-2.5 px-3.5 py-2.5 text-left transition-colors cursor-pointer hover:bg-bg-hover',
                    !item.read && 'bg-info-soft/50 border-l-2 border-l-info'
                  )}
                >
                  <div className="mt-0.5">{TYPE_ICON[item.type]}</div>
                  <div className="min-w-0 flex-1 space-y-0.5">
                    <div className="flex items-center justify-between gap-2">
                      <span className="text-xs font-semibold text-ink truncate">
                        {item.title}
                      </span>
                      <span className="text-xs font-mono text-ink-muted shrink-0">
                        {formatDateTime(item.timestamp, locale)}
                      </span>
                    </div>
                    <p className="text-xs text-ink-2 leading-snug">{item.message}</p>
                  </div>
                </button>
              ))
            )}
          </div>
        </PopoverPrimitive.Content>
      </PopoverPrimitive.Portal>
    </PopoverPrimitive.Root>
  );
}
