import * as React from 'react';
import * as DialogPrimitive from '@radix-ui/react-dialog';
import { Command } from 'cmdk';
import { useNavigate } from '@tanstack/react-router';
import {
  Search,
  Building2,
  Sun,
  Moon,
  Languages,
  ArrowRight,
  Compass,
  Layers,
  Rows2,
  Rows3,
} from 'lucide-react';
import { useTranslation } from 'react-i18next';
import {
  filterNavByPortalAndPermission,
  getAvailablePortals,
} from '../../lib/permissions';
import { useAuthStore } from '../../store/auth-store';
import { useUiStore } from '../../store/ui-store';
import type { PortalMode } from '../../types';

export function CommandPalette() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { user, activeOrg, organizations, setActiveOrg, isAuthenticated } = useAuthStore();
  const {
    portal,
    commandPaletteOpen,
    setCommandPaletteOpen,
    theme,
    setTheme,
    density,
    toggleDensity,
    locale,
    setLocale,
    setPortal,
  } = useUiStore();

  React.useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        setCommandPaletteOpen(!useUiStore.getState().commandPaletteOpen);
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [setCommandPaletteOpen]);

  const permittedModules = React.useMemo(
    () =>
      getAvailablePortals(user).flatMap((p) =>
        filterNavByPortalAndPermission(p, user)
      ),
    [user]
  );

  const runAndClose = (fn: () => void) => {
    setCommandPaletteOpen(false);
    fn();
  };

  const navigateModule = (to: string, targetPortal: PortalMode) => {
    runAndClose(() => {
      setPortal(targetPortal);
      void navigate({ to: to as '/' });
    });
  };

  if (!isAuthenticated) return null;

  return (
    <DialogPrimitive.Root open={commandPaletteOpen} onOpenChange={setCommandPaletteOpen}>
      <DialogPrimitive.Portal>
        <DialogPrimitive.Overlay className="fixed inset-0 z-50 bg-scrim" />
        <DialogPrimitive.Content
          aria-label={t('commandPalette.title')}
          className="fixed left-1/2 top-[14%] z-50 w-[92vw] max-w-xl -translate-x-1/2 overflow-hidden rounded-md border border-border bg-surface shadow-[var(--shadow-dialog)]"
        >
          <DialogPrimitive.Title className="sr-only">
            {t('commandPalette.title')}
          </DialogPrimitive.Title>
          <DialogPrimitive.Description className="sr-only">
            {t('commandPalette.placeholder')}
          </DialogPrimitive.Description>
          <Command
            label={t('commandPalette.title')}
            className="flex flex-col text-ink"
          >
            <div className="flex items-center gap-2.5 border-b border-border px-3.5 py-2.5">
              <Search className="h-4 w-4 text-ink-muted shrink-0" />
              <Command.Input
                autoFocus
                placeholder={t('commandPalette.placeholder')}
                className="w-full bg-transparent text-[13px] text-ink placeholder:text-ink-muted focus:outline-none"
              />
              <kbd className="hidden sm:inline-flex items-center rounded border border-border bg-surface-alt px-1.5 py-0.5 text-xs font-mono text-ink-muted">
                ESC
              </kbd>
            </div>

            <Command.List className="max-h-96 overflow-y-auto p-1.5">
              <Command.Empty className="py-10 text-center text-xs text-ink-muted">
                {t('commandPalette.noResults')}
              </Command.Empty>

              <Command.Group
                heading={t('commandPalette.groupNavigation')}
                className="px-2 py-1 text-xs font-medium text-ink-muted"
              >
                {permittedModules.map((mod) => (
                  <Command.Item
                    key={mod.id}
                    value={`${t(mod.labelKey, mod.defaultLabel)} ${mod.serviceId} ${mod.tcode ?? ''} ${mod.keywords.join(' ')}`}
                    onSelect={() => navigateModule(mod.to, mod.portal)}
                    className="flex items-center justify-between rounded border border-transparent px-2.5 py-1.5 text-[13px] font-normal text-ink cursor-pointer aria-selected:border-border aria-selected:bg-bg-hover"
                  >
                    <div className="flex items-center gap-2 min-w-0">
                      <Compass className="h-3.5 w-3.5 text-ink-muted shrink-0" aria-hidden="true" />
                      <span className="truncate font-medium">
                        {t(mod.labelKey, mod.defaultLabel)}
                      </span>
                      {mod.tcode ? (
                        <span className="rounded-[3px] border border-context-border bg-context-bg px-1.5 py-0.5 text-xs font-mono font-semibold text-context-ink">
                          {mod.tcode}
                        </span>
                      ) : null}
                      <span className="rounded-[3px] border border-border bg-surface-alt px-1.5 py-0.5 text-xs font-mono text-ink-muted">
                        {mod.serviceId}
                      </span>
                    </div>
                    <ArrowRight className="h-3.5 w-3.5 text-ink-muted shrink-0" />
                  </Command.Item>
                ))}
              </Command.Group>

              <Command.Separator className="my-1.5 h-px bg-border-subtle" />

              <Command.Group
                heading={t('commandPalette.groupQuickActions')}
                className="px-2 py-1 text-xs font-medium text-ink-muted"
              >
                <Command.Item
                  value="toggle theme light dark mode tema terang gelap"
                  onSelect={() =>
                    runAndClose(() => setTheme(theme === 'dark' ? 'light' : 'dark'))
                  }
                  className="flex items-center gap-2.5 rounded px-2.5 py-1.5 text-[13px] text-ink cursor-pointer aria-selected:bg-surface-alt"
                >
                  {theme === 'dark' ? (
                    <Sun className="h-3.5 w-3.5 text-warn" />
                  ) : (
                    <Moon className="h-3.5 w-3.5 text-ink-muted" />
                  )}
                  <span>
                    {theme === 'dark'
                      ? t('commandPalette.switchToLight')
                      : t('commandPalette.switchToDark')}
                  </span>
                </Command.Item>

                <Command.Item
                  value="toggle language locale indonesia english bahasa"
                  onSelect={() =>
                    runAndClose(() => setLocale(locale === 'id' ? 'en' : 'id'))
                  }
                  className="flex items-center gap-2.5 rounded px-2.5 py-1.5 text-[13px] text-ink cursor-pointer aria-selected:bg-surface-alt"
                >
                  <Languages className="h-3.5 w-3.5 text-cool" />
                  <span>
                    {locale === 'id'
                      ? t('commandPalette.switchToEn')
                      : t('commandPalette.switchToId')}
                  </span>
                </Command.Item>

                <Command.Item
                  value="toggle density compact cozy table spacing kepadatan tabel"
                  onSelect={() => runAndClose(() => toggleDensity())}
                  className="flex items-center gap-2.5 rounded px-2.5 py-1.5 text-[13px] text-ink cursor-pointer aria-selected:bg-bg-hover"
                >
                  {density === 'compact' ? (
                    <Rows2 className="h-3.5 w-3.5 text-cool" />
                  ) : (
                    <Rows3 className="h-3.5 w-3.5 text-cool" />
                  )}
                  <span>
                    {density === 'compact'
                      ? t('commandPalette.switchDensityCozy')
                      : t('commandPalette.switchDensityCompact')}
                  </span>
                </Command.Item>

                {getAvailablePortals(user).map((p) => (
                  <Command.Item
                    key={p}
                    value={`portal ${p} ${t(`portals.${p}`)}`}
                    onSelect={() =>
                      runAndClose(() => {
                        setPortal(p);
                        const permitted = filterNavByPortalAndPermission(p, user);
                        const fallbackRoute = permitted[0]?.to;
                        if (fallbackRoute) {
                          void navigate({ to: fallbackRoute as '/' });
                        }
                      })
                    }
                    className="flex items-center gap-2.5 rounded px-2.5 py-1.5 text-[13px] text-ink cursor-pointer aria-selected:bg-surface-alt"
                  >
                    <Layers className="h-3.5 w-3.5 text-ink-muted" />
                    <span>
                      {t('commandPalette.switchPortalPrefix')}: {t(`portals.${p}`)}
                    </span>
                  </Command.Item>
                ))}

                {organizations.map((org) => (
                  <Command.Item
                    key={org.id}
                    value={`org entity branch holding ${org.code} ${org.name}`}
                    onSelect={() => runAndClose(() => setActiveOrg(org))}
                    className="flex items-center justify-between rounded px-2.5 py-1.5 text-[13px] text-ink cursor-pointer aria-selected:bg-surface-alt"
                  >
                    <div className="flex items-center gap-2.5 min-w-0">
                      <Building2 className="h-3.5 w-3.5 text-ink-muted shrink-0" />
                      <span className="truncate">
                        {org.code}: {org.name}
                      </span>
                    </div>
                    {activeOrg?.id === org.id ? (
                      <span className="text-xs font-medium text-ok">
                        Active
                      </span>
                    ) : null}
                  </Command.Item>
                ))}
              </Command.Group>
            </Command.List>

            <div className="flex items-center justify-between gap-2 border-t border-border bg-surface-alt px-3.5 py-2 text-xs text-ink-muted">
              <span>{t('commandPalette.footerNavHint')}</span>
              <span className="font-medium text-ink">
                Portal: {t(`portals.${portal}Short`)}
              </span>
            </div>
          </Command>
        </DialogPrimitive.Content>
      </DialogPrimitive.Portal>
    </DialogPrimitive.Root>
  );
}
