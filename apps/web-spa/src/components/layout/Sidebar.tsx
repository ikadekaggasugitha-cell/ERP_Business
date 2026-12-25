import * as React from 'react';
import * as DialogPrimitive from '@radix-ui/react-dialog';
import { Link, useRouterState } from '@tanstack/react-router';
import {
  ArrowRightLeft,
  BarChart3,
  BookOpen,
  Boxes,
  Building2,
  CalendarCheck2,
  CalendarClock,
  CheckSquare,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  Coins,
  Contact,
  CreditCard,
  Factory,
  FileSearch,
  FileSpreadsheet,
  FolderKanban,
  FolderTree,
  Handshake,
  Hash,
  Landmark,
  Layers,
  LayoutDashboard,
  Network,
  Package,
  PieChart,
  Printer,
  Receipt,
  ShieldAlert,
  ShoppingCart,
  SlidersHorizontal,
  TrendingUp,
  UserCog,
  Users,
  Wallet,
  Wrench,
  X,
} from 'lucide-react';
import { useTranslation } from 'react-i18next';
import {
  filterNavByPortalAndPermission,
  type PortalNavGroup,
  type PortalNavItem,
} from '../../lib/permissions';
import { cn } from '../../lib/utils';
import { useAuthStore } from '../../store/auth-store';
import { useUiStore } from '../../store/ui-store';
import { BrandLogo } from '../ui/BrandLogo';
import { PortalSwitcher } from '../ui/PortalSwitcher';

const MODULE_ICONS: Record<string, typeof LayoutDashboard> = {
  dashboard: LayoutDashboard,
  journals: BookOpen,
  coa: FolderTree,
  ap: CreditCard,
  ar: Receipt,
  tax: FileSpreadsheet,
  treasury: Landmark,
  currency: Coins,
  fixedAssets: Building2,
  dimensions: SlidersHorizontal,
  budgets: PieChart,
  financialClose: CalendarCheck2,
  consolidation: Layers,
  procurement: ShoppingCart,
  inventory: Package,
  sales: TrendingUp,
  manufacturing: Factory,
  projects: FolderKanban,
  assets: Boxes,
  maintenance: Wrench,
  crm: Handshake,
  hr: Users,
  payroll: Wallet,
  workflow: CheckSquare,
  masterdata: Contact,
  'output-management': Printer,
  'application-jobs': CalendarClock,
  'number-ranges': Hash,
  'migration-cockpit': ArrowRightLeft,
  organizations: Network,
  users: UserCog,
  security: ShieldAlert,
  audit: FileSearch,
  reports: BarChart3,
};

const GROUP_ORDER: PortalNavGroup[] = [
  'overview',
  'finance',
  'controlling',
  'supply_chain',
  'sales_cx',
  'asset_project',
  'human_capital',
  'governance',
  'platform',
  'bi',
];

function groupNavItems(items: PortalNavItem[]): Array<{ group: PortalNavGroup; items: PortalNavItem[] }> {
  const map = new Map<PortalNavGroup, PortalNavItem[]>();
  for (const item of items) {
    const existing = map.get(item.group) ?? [];
    existing.push(item);
    map.set(item.group, existing);
  }
  return GROUP_ORDER.filter((g) => map.has(g)).map((g) => ({
    group: g,
    items: map.get(g) ?? [],
  }));
}

export function Sidebar() {
  const { t } = useTranslation();
  const pathname = useRouterState({ select: (s) => s.location.pathname });
  const { user, activeOrg } = useAuthStore();
  const {
    portal,
    sidebarCollapsed,
    toggleSidebar,
    mobileDrawerOpen,
    setMobileDrawerOpen,
  } = useUiStore();

  const navItems = React.useMemo(
    () => filterNavByPortalAndPermission(portal, user),
    [portal, user]
  );
  const grouped = React.useMemo(() => groupNavItems(navItems), [navItems]);

  React.useEffect(() => {
    setMobileDrawerOpen(false);
  }, [pathname, setMobileDrawerOpen]);

  React.useEffect(() => {
    if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') {
      return;
    }
    const mq = window.matchMedia('(min-width: 768px)');
    const onChange = (e: MediaQueryListEvent) => {
      if (e.matches) {
        setMobileDrawerOpen(false);
      }
    };
    mq.addEventListener('change', onChange);
    return () => mq.removeEventListener('change', onChange);
  }, [setMobileDrawerOpen]);

  const isRouteActive = React.useCallback(
    (to: string) => {
      if (to === '/') return pathname === '/';
      return pathname === to || pathname.startsWith(`${to}/`);
    },
    [pathname]
  );

  const activeGroup = React.useMemo(
    () => grouped.find(({ items }) => items.some((item) => isRouteActive(item.to)))?.group ?? null,
    [grouped, isRouteActive]
  );

  const [expandedGroups, setExpandedGroups] = React.useState<Set<PortalNavGroup>>(() => {
    const initial = new Set<PortalNavGroup>(['overview', 'finance', 'platform', 'bi']);
    if (activeGroup) initial.add(activeGroup);
    return initial;
  });

  React.useEffect(() => {
    if (activeGroup) {
      setExpandedGroups((prev) => {
        if (prev.has(activeGroup)) return prev;
        const next = new Set(prev);
        next.add(activeGroup);
        return next;
      });
    }
  }, [activeGroup]);

  const toggleGroup = (group: PortalNavGroup) => {
    setExpandedGroups((prev) => {
      const next = new Set(prev);
      if (next.has(group)) {
        next.delete(group);
      } else {
        next.add(group);
      }
      return next;
    });
  };

  const renderLinks = (collapsed: boolean, onSelect?: () => void) => (
    <nav aria-label="Main Navigation" className="flex-1 overflow-y-auto px-2 py-2.5 space-y-2.5">
      {grouped.map(({ group, items }) => {
        const isGroupExpanded = collapsed || expandedGroups.has(group);
        return (
        <div key={group} className="space-y-1">
            {!collapsed ? (
              <button
            type="button"
                onClick={() => toggleGroup(group)}
                aria-expanded={isGroupExpanded}
                className="flex w-full items-center justify-between gap-1 rounded-md px-2 py-1 text-left text-xs font-semibold text-ink-muted hover:bg-surface-alt hover:text-ink transition-colors cursor-pointer"
              >
                <span className="truncate">{t(`groups.${group}`)}</span>
                {isGroupExpanded ? (
                  <ChevronDown className="h-3.5 w-3.5 shrink-0 text-ink-muted" aria-hidden="true" />
                ) : (
                  <ChevronRight className="h-3.5 w-3.5 shrink-0 text-ink-muted" aria-hidden="true" />
                )}
              </button>
            ) : (
            <div className="mx-2 my-1 h-px bg-border-subtle" />
            )}

            {isGroupExpanded
              ? items.map((item) => {
                  const Icon = MODULE_ICONS[item.id] ?? LayoutDashboard;
                  const active = isRouteActive(item.to);
                  const label = t(item.labelKey, item.defaultLabel);

                  return (
                    <Link
                      key={item.id}
                      to={item.to as '/'}
                      onClick={onSelect}
                aria-current={active ? 'page' : undefined}
                title={collapsed ? `${label} (${item.serviceId})` : undefined}
                      className={cn(
                        'group relative flex items-center gap-2 rounded-lg border px-3 py-1.5 text-[12.5px] transition-colors',
                  collapsed && 'justify-center px-0',
                        active
                          ? 'border-border bg-surface-muted text-ink font-semibold before:absolute before:inset-y-1.5 before:left-0 before:w-[3px] before:rounded-full before:bg-ink'
                          : 'border-transparent text-ink-2 hover:bg-surface-alt hover:text-ink'
                      )}
                    >
                      <Icon
                        className={cn(
                    'h-3.5 w-3.5 shrink-0 transition-colors',
                          active ? 'text-ink' : 'text-ink-muted group-hover:text-ink'
                        )}
                      />
                      {!collapsed ? (
                        <>
                    <span className="flex-1 truncate">{label}</span>
                          <span
                            className={cn(
                        'font-mono text-xs shrink-0',
                              active ? 'text-ink' : 'text-ink-muted opacity-75 group-hover:opacity-100'
                            )}
                          >
                            {item.serviceId}
                          </span>
                        </>
                      ) : null}
                    </Link>
                  );
                })
              : null}
          </div>
        );
      })}
    </nav>
  );

  return (
    <>
      {/* Desktop Collapsible Rail */}
      <aside
        className={cn(
          'hidden md:flex flex-col fixed left-0 top-12 bottom-0 z-20 border-r border-border bg-chrome',
          sidebarCollapsed ? 'w-14' : 'w-[236px]'
        )}
      >
        {!sidebarCollapsed ? (
          <div className="border-b border-border p-2 lg:hidden">
            <PortalSwitcher compact />
          </div>
        ) : null}

        {renderLinks(sidebarCollapsed)}

        <div className="border-t border-border p-2 space-y-1.5">
          {!sidebarCollapsed ? (
            <div className="px-2 py-1 text-xs space-y-0.5">
              <div className="font-medium text-ink truncate">
                {t('app.sidebarComplianceTitle')}
              </div>
              <p className="truncate text-xs text-ink-muted">
                {t('app.functionalShort')}:{' '}
                <span className="font-mono font-medium text-ink-2">
                  {activeOrg?.functionalCurrency ?? 'IDR'}
                </span>{' '}
                <span className="font-mono text-ink-muted">
                  ({activeOrg?.code ?? 'ORG'})
                </span>
              </p>
            </div>
          ) : null}

          <button
            type="button"
            onClick={toggleSidebar}
            aria-label={
              sidebarCollapsed ? t('app.expandSidebar') : t('app.collapseSidebar')
            }
            className="flex w-full items-center justify-center gap-1.5 rounded border border-transparent py-1.5 text-xs font-medium text-ink-muted hover:bg-surface-muted hover:text-ink cursor-pointer transition-colors"
          >
            {sidebarCollapsed ? (
              <ChevronRight className="h-4 w-4" />
            ) : (
              <>
                <ChevronLeft className="h-3.5 w-3.5" />
                <span>{t('app.collapseSidebar')}</span>
              </>
            )}
          </button>
        </div>
      </aside>

      {/* Mobile Slide-Over Navigation Drawer */}
      <DialogPrimitive.Root open={mobileDrawerOpen} onOpenChange={setMobileDrawerOpen}>
        <DialogPrimitive.Portal>
          <DialogPrimitive.Overlay className="fixed inset-0 z-50 bg-scrim md:hidden" />
          <DialogPrimitive.Content
            aria-label={t('nav.mobileMenuLabel')}
            className="fixed inset-y-0 left-0 z-50 flex w-72 max-w-[85vw] flex-col border-r border-border bg-chrome shadow-[var(--shadow-drawer)] focus:outline-none md:hidden"
          >
            <DialogPrimitive.Description className="sr-only">
              {t('app.subtitle')}
            </DialogPrimitive.Description>
            <div className="flex h-12 items-center justify-between border-b border-border px-3.5">
              <div className="flex items-center gap-2">
                <BrandLogo size="sm" />
                <DialogPrimitive.Title className="text-[13px] font-semibold text-ink">
                  {t('app.title')}
                </DialogPrimitive.Title>
              </div>
              <DialogPrimitive.Close
                aria-label={t('app.closeMenu')}
                className="inline-flex h-8 w-8 items-center justify-center rounded text-ink-muted hover:bg-surface-muted hover:text-ink cursor-pointer transition-colors"
              >
                <X className="h-4.5 w-4.5" />
              </DialogPrimitive.Close>
            </div>

            <div className="border-b border-border p-2.5">
              <PortalSwitcher compact />
            </div>

            {renderLinks(false, () => setMobileDrawerOpen(false))}
          </DialogPrimitive.Content>
        </DialogPrimitive.Portal>
      </DialogPrimitive.Root>
    </>
  );
}
