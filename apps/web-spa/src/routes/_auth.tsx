import * as React from 'react';
import { createFileRoute, Outlet, redirect, useNavigate, useRouterState } from '@tanstack/react-router';
import { AlertTriangle, ShieldAlert } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { MobileBottomNav } from '../components/layout/MobileBottomNav';
import { Navbar } from '../components/layout/Navbar';
import { Sidebar } from '../components/layout/Sidebar';
import { Button } from '../components/ui/Button';
import { DomainErrorBoundary } from '../components/ui/DomainErrorBoundary';
import { canAccessRoute, getAvailablePortals, getDefaultLandingRoute } from '../lib/permissions';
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
    if (allowedPortals.length > 0 && !allowedPortals.includes(portal)) {
      setPortal(allowedPortals[0]);
    }
  }, [allowedPortals, portal, setPortal]);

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
      <div className="flex flex-1 min-w-0">
        <Sidebar />
        <main
          className={cn(
            'flex-1 min-w-0 px-4 pt-4 pb-24 sm:px-6 sm:pt-6 md:pb-8 transition-all duration-200',
            sidebarCollapsed ? 'md:ml-16' : 'md:ml-64'
          )}
        >
          <div className="max-w-[1400px] mx-auto space-y-5">
            {isDemoSession || demoMode ? (
              <div
                role="status"
                className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-amber-200 bg-amber-50 px-4 py-2.5 text-xs text-amber-900 dark:border-amber-800/70 dark:bg-amber-950/40 dark:text-amber-200"
              >
                <div className="flex items-center gap-2 min-w-0">
                  <AlertTriangle className="h-4 w-4 text-amber-600 dark:text-amber-400 shrink-0" />
                  <div className="min-w-0">
                    <span className="font-bold">{t('app.demoBannerTitle')}: </span>
                    <span className="text-amber-800 dark:text-amber-300">
                      {t('app.demoBannerDesc')}
                    </span>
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
                  className="rounded-2xl border border-rose-200 bg-surface p-8 text-center space-y-3 dark:border-rose-900/60"
                >
                  <div className="mx-auto flex h-12 w-12 items-center justify-center rounded-xl bg-rose-50 text-rose-600 dark:bg-rose-950/50 dark:text-rose-400">
                    <ShieldAlert className="h-6 w-6" />
                  </div>
                  <h1 className="text-base font-bold text-slate-900 dark:text-slate-100">
                    {isId ? 'Akses Modul Ditolak (403)' : 'Module Access Restricted (403)'}
                  </h1>
                  <p className="mx-auto max-w-md text-xs text-slate-600 dark:text-slate-400">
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
