import * as DropdownMenu from '@radix-ui/react-dropdown-menu';
import { Link, useNavigate } from '@tanstack/react-router';
import {
  Building2,
  Check,
  ChevronDown,
  LogOut,
  Menu,
  Moon,
  Rows2,
  Rows3,
  Search,
  Settings,
  Sun,
} from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { getAdminTierLabel, getDefaultLandingRoute } from '../../lib/permissions';
import { cn } from '../../lib/utils';
import { useAuthStore } from '../../store/auth-store';
import { useUiStore } from '../../store/ui-store';
import { BrandLogo } from '../ui/BrandLogo';
import { PortalSwitcher } from '../ui/PortalSwitcher';
import { NotificationPopover } from './NotificationPopover';

export function Navbar() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { user, activeOrg, organizations, setActiveOrg, isDemoSession, logout } =
    useAuthStore();
  const {
    portal,
    theme,
    toggleTheme,
    density,
    toggleDensity,
    locale,
    setLocale,
    isRealtimeConnected,
    demoMode,
    setDemoMode,
    setMobileDrawerOpen,
    setCommandPaletteOpen,
  } = useUiStore();

  const handleLogout = () => {
    setDemoMode(false);
    logout();
    void navigate({ to: '/login' });
  };

  const isOffline = isDemoSession || demoMode;
  const userInitials = (user?.fullName || user?.username || 'U').slice(0, 2).toUpperCase();
  const visiblePermissions = (user?.permissions ?? []).slice(0, 4);
  const adminTierLabel = getAdminTierLabel(user);
  const homeRoute = getDefaultLandingRoute(user).to;

  return (
    <header className="fixed top-0 inset-x-0 z-30 h-12 border-b border-shell-border bg-shell-bg text-shell-ink shadow-[var(--shadow-shell)]">
      <div className="flex h-full items-center justify-between gap-2 px-2.5 sm:px-4">
        {/* Left: Mobile Menu + Brand + Portal Switcher */}
        <div className="flex items-center gap-1.5 sm:gap-2.5 shrink-0">
          <button
            type="button"
            onClick={() => setMobileDrawerOpen(true)}
            aria-label={t('app.openMenu')}
            className="inline-flex h-8 w-8 items-center justify-center rounded-lg text-shell-muted hover:bg-shell-surface-hover hover:text-shell-ink md:hidden cursor-pointer transition-colors"
          >
            <Menu className="h-4.5 w-4.5" />
          </button>

          <Link to={homeRoute as '/'} className="flex items-center gap-2 shrink-0 whitespace-nowrap">
            <BrandLogo size="sm" inverted />
            <span className="hidden sm:inline whitespace-nowrap text-[14px] font-semibold tracking-tight text-shell-ink">
              {t('app.title')}
            </span>
          </Link>

          <span className="hidden lg:inline-block h-4 w-px bg-shell-border mx-1" aria-hidden="true" />

          <div className="hidden lg:block">
            <PortalSwitcher inverted />
          </div>
        </div>

        {/* Right Control-Plane Utilities */}
        <div className="flex items-center gap-1 sm:gap-2">
          {/* Command Palette Trigger (SAP Fiori Shell Search Bar) */}
          <button
            type="button"
            onClick={() => setCommandPaletteOpen(true)}
            aria-label={t('app.searchTrigger')}
            className="inline-flex h-8 shrink-0 items-center gap-2 rounded-lg border border-shell-border bg-shell-surface px-2 sm:px-3 text-xs text-shell-muted hover:bg-shell-surface-hover hover:text-shell-ink cursor-pointer transition-colors"
          >
            <Search className="h-3.5 w-3.5 shrink-0 text-shell-accent" aria-hidden="true" />
            <span className="hidden 2xl:inline max-w-44 truncate">
              {t('app.searchTrigger')}
            </span>
            <kbd className="hidden md:inline-flex rounded border border-shell-border bg-shell-bg/40 px-1.5 py-0.5 text-xs font-mono text-shell-muted whitespace-nowrap">
              ⌘K
            </kbd>
          </button>

          {/* Organization / Tenant RLS Switcher */}
          <DropdownMenu.Root modal={false}>
            <DropdownMenu.Trigger asChild>
              <button
                type="button"
                aria-label={t('app.orgSwitch')}
                className="inline-flex h-8 max-w-40 lg:max-w-60 items-center gap-1.5 rounded-lg border border-shell-border bg-shell-surface px-1.5 sm:px-2.5 text-xs font-medium text-shell-ink hover:bg-shell-surface-hover cursor-pointer transition-colors shrink-0"
              >
                <Building2 className="h-3.5 w-3.5 text-shell-accent shrink-0" aria-hidden="true" />
                <span className="whitespace-nowrap font-mono font-medium text-shell-ink">
                  {activeOrg?.code ?? 'ORG'}
                </span>
                {activeOrg?.name ? (
                  <span className="hidden lg:inline max-w-40 2xl:max-w-52 truncate text-shell-muted">
                    {activeOrg.name}
                  </span>
                ) : null}
                <ChevronDown className="h-3.5 w-3.5 text-shell-muted shrink-0" aria-hidden="true" />
              </button>
            </DropdownMenu.Trigger>

            <DropdownMenu.Portal>
              <DropdownMenu.Content
                align="end"
                sideOffset={6}
                className="z-50 w-80 overflow-hidden rounded-md border border-border bg-surface text-ink shadow-[var(--shadow-popover)]"
              >
                <div className="px-3.5 py-2.5 border-b border-border bg-surface-alt">
                  <DropdownMenu.Label className="text-xs font-semibold text-ink">
                    {t('app.orgSwitchTitle')}
                  </DropdownMenu.Label>
                  <p className="mt-0.5 text-xs text-ink-muted leading-snug">
                    {t('app.orgSwitchSubtitle')}
                  </p>
                </div>
                <div className="divide-y divide-border-subtle max-h-72 overflow-y-auto">
                  {organizations.map((org) => {
                    const selected = activeOrg?.id === org.id;
                    return (
                      <DropdownMenu.Item
                        key={org.id}
                        onSelect={() => setActiveOrg(org)}
                        className={cn(
                          'flex items-center justify-between gap-2.5 px-3.5 py-2 text-xs outline-none cursor-pointer transition-colors',
                          selected
                            ? 'bg-bg-selected text-ink'
                            : 'hover:bg-bg-hover focus:bg-bg-hover'
                        )}
                      >
                        <div className="min-w-0">
                          <div className="flex items-center gap-1.5 font-medium text-ink">
                            <span className="font-mono text-xs text-cool">{org.code}</span>
                            <span className="truncate">{org.name}</span>
                          </div>
                          <div className="mt-0.5 flex items-center gap-2 text-xs text-ink-muted">
                            <span className="font-mono">{org.functionalCurrency}</span>
                            <span className="truncate">{org.type}</span>
                          </div>
                        </div>
                        {selected ? (
                          <Check className="h-3.5 w-3.5 text-cool shrink-0" aria-hidden="true" />
                        ) : null}
                      </DropdownMenu.Item>
                    );
                  })}
                </div>
              </DropdownMenu.Content>
            </DropdownMenu.Portal>
          </DropdownMenu.Root>

          {/* Gateway Event Bus Readout */}
          <div
            aria-live="polite"
            title={isOffline ? t('app.demoBannerTitle') : isRealtimeConnected ? t('app.liveSse') : t('app.offlineSse')}
            className="hidden sm:inline-flex h-8 shrink-0 items-center gap-1.5 whitespace-nowrap rounded-lg border border-shell-border bg-shell-surface px-2 text-xs font-medium text-shell-ink"
          >
            <span
              className={cn(
                'h-1.5 w-1.5 rounded-full shrink-0',
                isOffline
                  ? 'bg-[var(--erp-toast-warn)]'
                  : isRealtimeConnected
                    ? 'bg-[var(--erp-toast-ok)]'
                    : 'bg-shell-muted'
              )}
              aria-hidden="true"
            />
            <span className="hidden xl:inline whitespace-nowrap font-mono text-xs text-shell-muted">BC-GW</span>
            <span className="hidden 2xl:inline whitespace-nowrap text-shell-ink">
              {isOffline
                ? t('app.demoShort')
                : isRealtimeConnected
                  ? t('app.liveSse')
                  : t('app.offlineSse')}
            </span>
          </div>

          <span className="hidden sm:inline-block h-4 w-px bg-shell-border mx-0.5" aria-hidden="true" />

          {/* Adaptive Content Density Toggle (Compact vs Cozy) */}
          <button
            type="button"
            onClick={toggleDensity}
            aria-label={t('app.toggleDensity')}
            title={`${t('app.toggleDensity')}: ${density === 'compact' ? t('app.densityCompact') : t('app.densityCozy')}`}
            className="hidden md:inline-flex h-8 items-center justify-center gap-1 rounded-lg border border-shell-border bg-shell-surface px-2 text-xs font-medium text-shell-ink hover:bg-shell-surface-hover cursor-pointer transition-colors"
          >
            {density === 'compact' ? (
              <Rows3 className="h-3.5 w-3.5 text-shell-accent shrink-0" aria-hidden="true" />
            ) : (
              <Rows2 className="h-3.5 w-3.5 text-shell-accent shrink-0" aria-hidden="true" />
            )}
            <span className="hidden xl:inline whitespace-nowrap">
              {density === 'compact' ? t('app.densityCompact') : t('app.densityCozy')}
            </span>
          </button>

          {/* Language Toggle ID/EN */}
          <button
            type="button"
            onClick={() => setLocale(locale === 'id' ? 'en' : 'id')}
            aria-label={t('app.switchLanguage')}
            className="hidden sm:inline-flex h-8 items-center justify-center rounded-lg border border-shell-border bg-shell-surface px-2 text-xs font-medium text-shell-ink hover:bg-shell-surface-hover cursor-pointer transition-colors"
          >
            {locale.toUpperCase()}
          </button>

          {/* Theme Toggle Light/Dark */}
          <button
            type="button"
            onClick={toggleTheme}
            aria-label={theme === 'dark' ? t('app.lightMode') : t('app.darkMode')}
            title={theme === 'dark' ? t('app.lightMode') : t('app.darkMode')}
            className="inline-flex h-8 w-8 items-center justify-center rounded-lg text-shell-muted hover:bg-shell-surface-hover hover:text-shell-ink cursor-pointer transition-colors"
          >
            {theme === 'dark' ? (
              <Sun className="h-4 w-4 text-[var(--erp-toast-warn)]" />
            ) : (
              <Moon className="h-4 w-4" />
            )}
          </button>

          {/* Notification Bell Popover */}
          <NotificationPopover inverted />

          {/* User Profile Menu */}
          <DropdownMenu.Root modal={false}>
            <DropdownMenu.Trigger asChild>
              <button
                type="button"
                aria-label={t('app.profile')}
                className="inline-flex h-8 shrink-0 items-center gap-1.5 rounded-lg border border-shell-border bg-shell-surface pl-1 pr-1.5 sm:pr-2.5 text-xs hover:bg-shell-surface-hover cursor-pointer transition-colors"
              >
                <span className="flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-accent text-accent-ink text-xs font-semibold">
                  {userInitials}
                </span>
                <span className="hidden xl:inline max-w-28 truncate font-medium text-shell-ink">
                  {user?.fullName || user?.username || 'User'}
                </span>
                <ChevronDown className="h-3.5 w-3.5 text-shell-muted hidden sm:inline shrink-0" aria-hidden="true" />
              </button>
            </DropdownMenu.Trigger>

            <DropdownMenu.Portal>
              <DropdownMenu.Content
                align="end"
                sideOffset={6}
                className="z-50 w-80 overflow-hidden rounded-xl border border-border bg-surface text-ink shadow-[var(--shadow-popover)]"
              >
                <div className="flex items-center gap-3 p-3.5 border-b border-border">
                  <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-accent text-accent-ink text-xs font-semibold">
                    {userInitials}
                  </span>
                        <div className="min-w-0">
                    <p className="text-sm font-semibold truncate text-ink">
                      {user?.fullName || user?.username}
                    </p>
                    <p className="text-xs text-ink-muted truncate">
                      {user?.email || user?.username}
                      {user?.roles?.length ? `, ${user.roles[0]}` : ''}
                    </p>
                    {adminTierLabel ? (
                      <span className="mt-1 inline-flex items-center rounded-[3px] border border-border bg-surface-alt px-1.5 py-0.5 text-xs font-medium text-ink-2">
                        {adminTierLabel}
                      </span>
                    ) : null}
                  </div>
                </div>

                <div className="bg-surface-alt p-3.5 border-b border-border space-y-2">
                  <p className="text-xs font-medium text-ink-muted">
                    {t('app.accessContextLabel')}
                  </p>
                  {visiblePermissions.length > 0 ? (
                    <div className="flex flex-wrap gap-1">
                      {visiblePermissions.map((perm) => (
                        <span
                          key={perm}
                          className="inline-flex items-center rounded-[3px] border border-border bg-surface px-1.5 py-0.5 text-xs font-mono text-ink-2"
                        >
                          {perm}
                        </span>
                      ))}
                      {(user?.permissions?.length ?? 0) > visiblePermissions.length ? (
                        <span className="inline-flex items-center rounded-[3px] border border-border bg-surface px-1.5 py-0.5 text-xs font-mono text-ink-muted">
                          +{(user?.permissions?.length ?? 0) - visiblePermissions.length}
                        </span>
                      ) : null}
                    </div>
                  ) : null}
                  <div className="space-y-0.5 text-xs text-ink-2">
                    <p className="truncate">
                      {t('app.activeEntity')}:{' '}
                      <span className="font-medium text-ink">
                        {activeOrg ? `${activeOrg.code}, ${activeOrg.name}` : '-'}
                      </span>
                    </p>
                    <p className="truncate text-ink-muted">
                      Portal: {t(`portals.${portal}`)} ({activeOrg?.functionalCurrency ?? 'IDR'})
                    </p>
                  </div>
                </div>

                <div className="flex items-center justify-between gap-2 p-2.5">
                  <DropdownMenu.Item
                    onSelect={() => void navigate({ to: '/settings' })}
                    className="flex flex-1 items-center justify-center gap-1.5 rounded border border-border bg-surface px-2.5 py-1.5 text-xs font-medium text-ink outline-none cursor-pointer hover:bg-surface-alt focus:bg-surface-alt"
                  >
                    <Settings className="h-3.5 w-3.5 text-ink-muted" />
                    <span>{t('app.preferencesAndSecurity')}</span>
                  </DropdownMenu.Item>

                  <DropdownMenu.Item
                    onSelect={handleLogout}
                    className="flex items-center justify-center gap-1.5 rounded border border-bad-border bg-bad-soft px-3 py-1.5 text-xs font-medium text-bad outline-none cursor-pointer hover:opacity-90 focus:opacity-90"
                  >
                    <LogOut className="h-3.5 w-3.5" />
                    <span>{t('app.logout')}</span>
                  </DropdownMenu.Item>
                </div>
              </DropdownMenu.Content>
            </DropdownMenu.Portal>
          </DropdownMenu.Root>
        </div>
      </div>
    </header>
  );
}
