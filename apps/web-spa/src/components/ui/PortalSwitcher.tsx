import { useNavigate } from '@tanstack/react-router';
import { Briefcase, ShieldCheck, BarChart3 } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { cn } from '../../lib/utils';
import {
  filterNavByPortalAndPermission,
  getAvailablePortals,
} from '../../lib/permissions';
import { useAuthStore } from '../../store/auth-store';
import { useUiStore } from '../../store/ui-store';
import type { PortalMode } from '../../types';

export interface PortalSwitcherProps {
  compact?: boolean;
  inverted?: boolean;
  onSwitched?: (portal: PortalMode) => void;
  className?: string;
}

const PORTAL_META: Array<{
  id: PortalMode;
  labelKey: string;
  shortKey: string;
  icon: typeof Briefcase;
}> = [
  {
    id: 'backoffice',
    labelKey: 'portals.backoffice',
    shortKey: 'portals.backofficeShort',
    icon: Briefcase,
  },
  {
    id: 'admin',
    labelKey: 'portals.admin',
    shortKey: 'portals.adminShort',
    icon: ShieldCheck,
  },
  {
    id: 'reporting',
    labelKey: 'portals.reporting',
    shortKey: 'portals.reportingShort',
    icon: BarChart3,
  },
];

export function PortalSwitcher({ compact = false, inverted = false, onSwitched, className }: PortalSwitcherProps) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { portal, setPortal } = useUiStore();
  const { user } = useAuthStore();
  const allowedPortals = getAvailablePortals(user);
  const visiblePortals = PORTAL_META.filter((item) => allowedPortals.includes(item.id));

  if (visiblePortals.length <= 1) {
    return null;
  }

  const handleSelect = (nextPortal: PortalMode) => {
    setPortal(nextPortal);
    const items = filterNavByPortalAndPermission(nextPortal, user);
    const landing = items[0]?.to;
    if (landing) {
      void navigate({ to: landing as '/' });
    }
    onSwitched?.(nextPortal);
  };

  return (
    <div
      role="tablist"
      aria-label={t('app.portalSwitch')}
      className={cn(
        compact
          ? 'inline-flex w-full items-center gap-0.5 rounded-lg bg-surface-muted p-0.5 border border-border shrink-0'
          : 'inline-flex h-12 items-stretch gap-1 shrink-0',
        className
      )}
    >
      {visiblePortals.map((item) => {
        const Icon = item.icon;
        const active = portal === item.id;
        return (
          <button
            key={item.id}
            type="button"
            role="tab"
            aria-selected={active}
            onClick={() => handleSelect(item.id)}
            title={t(item.labelKey)}
            className={cn(
              'inline-flex items-center justify-center gap-1.5 whitespace-nowrap shrink-0 text-xs transition-colors cursor-pointer',
              compact
                ? cn(
                    'flex-1 h-7 rounded-md px-1.5 text-xs font-medium border',
                    active
                      ? 'bg-accent-soft text-accent border-accent-border font-medium'
                      : 'border-transparent text-ink-muted hover:text-ink'
                  )
                : inverted
                  ? cn(
                      'px-2.5 border-b-2 text-[13px] font-medium',
                      active
                        ? 'border-shell-accent text-shell-ink'
                        : 'border-transparent text-shell-muted hover:text-shell-ink hover:border-shell-border'
                    )
                  : cn(
                      'px-2.5 border-b-2 text-[13px] font-medium',
                      active
                        ? 'border-accent text-accent'
                        : 'border-transparent text-ink-2 hover:text-ink hover:border-border-strong'
                    )
            )}
          >
            {!compact ? (
              <Icon
                className={cn(
                  'h-3.5 w-3.5 shrink-0',
                  inverted
                    ? active
                      ? 'text-shell-accent'
                      : 'text-shell-muted'
                    : active
                      ? 'text-accent'
                      : 'text-ink-muted'
                )}
              />
            ) : null}
            <span>{t(item.shortKey)}</span>
          </button>
        );
      })}
    </div>
  );
}
