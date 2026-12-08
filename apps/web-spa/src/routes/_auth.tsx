import * as React from 'react';
import { createFileRoute, Outlet, redirect, useNavigate, useRouterState } from '@tanstack/react-router';
import { AlertTriangle, ShieldAlert } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { MobileBottomNav } from '../components/layout/MobileBottomNav';
import { Navbar } from '../components/layout/Navbar';
import { Sidebar } from '../components/layout/Sidebar';
import { Button } from '../components/ui/Button';
import { DomainErrorBoundary } from '../components/ui/DomainErrorBoundary';
import { canAccessRoute, getAvailablePortals, getDefaultLandingRoute, PORTAL_MODULES } from '../lib/permissions';
import { useRealtimeEvents } from '../lib/use-realtime-events';
import { cn } from '../lib/utils';
import { useAuthStore } from '../store/auth-store';
import { useUiStore } from '../store/ui-store';

export const Route = createFileRoute('/_auth')({
  beforeLoad: async () => {
    const store = useAuthStore.getState();
    const ok = store.isAuthenticated ? true : await store.hydrateSession();
    if (!ok) {
      throw redirect({ to: '/login' });
    }
  },
  component: AuthLayout,
});

function AuthLayout() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const pathname = useRouterState({ select: (s) => s.location.pathname });
  const { portal, setPortal, sidebarCollapsed, demoMode, setDemoMode, locale } = useUiStore();
  const { user, activeOrg, isDemoSession, logout } = useAuthStore();

  useRealtimeEvents();

  const allowedPortals = React.useMemo(() => getAvailablePortals(user), [user]);
  const defaultLanding = React.useMemo(() => getDefaultLandingRoute(user), [user]);
  const routeAllowed = React.useMemo(() => canAccessRoute(user, pathname), [user, pathname]);

  React.useEffect(() => {
    const matched = PORTAL_MODULES.find((m) =>
      m.to === '/' ? pathname === '/' : pathname === m.to || pathname.startsWith(`${m.to}/`)
    );
    if (matched && allowedPortals.includes(matched.portal)) {
      if (matched.portal !== portal) {
        setPortal(matched.portal);
      }
      return;
    }
    if (allowedPortals.length > 0 && !allowedPortals.includes(portal)) {
      setPortal(allowedPortals[0]);
    }
  }, [pathname, allowedPortals, portal, setPortal]);

  React.useEffect(() => {
    if (pathname === '/' && !routeAllowed && defaultLanding.to !== '/') {
      setPortal(defaultLanding.portal);
      void navigate({ to: defaultLanding.to as '/', replace: true });
    }
  }, [pathname, routeAllowed, defaultLanding, setPortal, navigate]);

  const isId = locale === 'id';

  const handleExitDemo = () => {
    setDemoMode(false);
    logout();
    void navigate({ to: '/login' });
  };

  return (
    <div className="min-h-screen flex flex-col bg-canvas">
      <Navbar />
      <div className="flex flex-1 min-w-0 pt-12">
        <Sidebar />
        <main
          className={cn(
            'flex-1 min-w-0 px-3 pt-4 pb-20 sm:px-5 sm:pt-5 md:pb-6',
            sidebarCollapsed ? 'md:ml-14' : 'md:ml-[236px]'
          )}
        >
          <div className="max-w-[1600px] mx-auto space-y-4">
            {isDemoSession || demoMode ? (
              <div
                role="status"
                className="flex flex-wrap items-center justify-between gap-3 rounded-md border border-warn-border bg-warn-soft px-3.5 py-2 text-xs text-ink"
              >
                <div className="flex items-center gap-2 min-w-0">
                  <AlertTriangle className="h-4 w-4 text-warn shrink-0" aria-hidden="true" />
                  <div className="min-w-0">
                    <span className="font-semibold">{t('app.demoBannerTitle')}: </span>
                    <span className="text-ink-2">{t('app.demoBannerDesc')}</span>
                  </div>
                </div>
                <Button variant="outline" size="xs" onClick={handleExitDemo}>
                  {t('app.exitDemo')}
                </Button>
              </div>
            ) : null}

            <DomainErrorBoundary resetKey={`${pathname}:${activeOrg?.id ?? ''}`}>
              {routeAllowed ? (
                <Outlet />
              ) : (
                <section
                  role="alert"
                  className="rounded-md border border-bad-border bg-surface p-8 text-center space-y-3"
                >
                  <ShieldAlert className="mx-auto h-6 w-6 text-bad" aria-hidden="true" />
                  <h1 className="text-base font-medium text-ink">
                    {isId ? 'Akses Modul Ditolak (403)' : 'Module Access Restricted (403)'}
                  </h1>
                  <p className="mx-auto max-w-md text-xs text-ink-muted">
                    {isId
                      ? 'Peran dan divisi akun Anda tidak memiliki izin untuk membuka modul ini sesuai kebijakan RBAC & Least Privilege.'
                      : 'Your assigned role and division do not have permission to access this module under RBAC & Least Privilege policy.'}
                  </p>
                  <div className="pt-1">
                    <Button
                      variant="primary"
                      size="sm"
                      onClick={() => {
                        setPortal(defaultLanding.portal);
                        void navigate({ to: defaultLanding.to as '/' });
                      }}
                    >
                      {isId ? 'Kembali ke Beranda' : 'Back to Home'}
                    </Button>
                  </div>
                </section>
              )}
            </DomainErrorBoundary>
          </div>
        </main>
      </div>
      <MobileBottomNav />
    </div>
  );
}
