import * as React from 'react';
import {
  ArrowRight,
  Eye,
  KeyRound,
  Moon,
  Sun,
  User as UserIcon,
} from 'lucide-react';
import type { FieldErrors, UseFormRegister } from 'react-hook-form';
import { useTranslation } from 'react-i18next';
import { Button } from '../../components/ui/Button';
import { BrandLogo } from '../../components/ui/BrandLogo';
import { FormField } from '../../components/ui/FormField';
import { Input } from '../../components/ui/Input';

export interface LoginFormValues {
  username: string;
  password: string;
}

interface LoginViewProps {
  theme: 'light' | 'dark';
  locale: 'id' | 'en';
  onToggleTheme: () => void;
  onToggleLocale: () => void;
  serverError: { message: string; correlationId?: string } | null;
  register: UseFormRegister<LoginFormValues>;
  errors: FieldErrors<LoginFormValues>;
  isSubmitting: boolean;
  isDemoSubmitting: boolean;
  onSubmit: React.FormEventHandler<HTMLFormElement>;
  onDemoLogin: () => void;
}

const SERVICE_DOMAINS = [
  {
    code: 'FI / CO',
    nameId: 'Buku Besar, AP/AR, Pajak, Kas & Controlling',
    nameEn: 'General Ledger, AP/AR, Tax, Cash & Controlling',
  },
  {
    code: 'MM / PP / SD',
    nameId: 'Pengadaan, Persediaan, Produksi & Penjualan',
    nameEn: 'Procurement, Inventory, Production & Sales',
  },
  {
    code: 'EAM / PS / HCM',
    nameId: 'Aset Operasional, Proyek WBS, SDM & Penggajian',
    nameEn: 'Enterprise Assets, Projects, Human Capital & Payroll',
  },
  {
    code: 'MDG / BC / GRC',
    nameId: 'Business Partner, Alur Kerja, Basis & Jejak Audit',
    nameEn: 'Master Data, Workflows, Basis & Audit Compliance',
  },
];

export function LoginView({
  theme,
  locale,
  onToggleTheme,
  onToggleLocale,
  serverError,
  register,
  errors,
  isSubmitting,
  isDemoSubmitting,
  onSubmit,
  onDemoLogin,
}: LoginViewProps) {
  const { t } = useTranslation();
  const isId = locale === 'id';

  return (
    <div className="min-h-screen grid lg:grid-cols-[1.15fr_0.85fr] bg-canvas text-ink">
      {/* Left Column: Microservice Bounded-Context Directory */}
      <div className="hidden lg:flex flex-col justify-between bg-chrome border-r border-border p-8 xl:p-12">
        <div className="flex items-center justify-between gap-4">
          <div className="flex items-center gap-2.5">
            <BrandLogo size="md" />
            <div>
              <div className="text-sm font-semibold tracking-tight text-ink">
                {t('app.title')}
              </div>
              <div className="text-xs text-ink-muted">{t('app.subtitle')}</div>
            </div>
          </div>
          <span className="rounded-md border border-accent-border bg-accent-soft px-2 py-0.5 font-mono text-[11px] font-semibold text-accent">
            BC-GW
          </span>
        </div>

        <div className="max-w-lg space-y-5">
          <div className="space-y-2">
            <h2 className="text-2xl font-semibold tracking-tight leading-snug text-ink">
                {t('auth.welcomeBack')}
            </h2>
            <p className="text-[13px] text-ink-2 leading-relaxed">{t('auth.subtitle')}</p>
          </div>

          <div className="rounded-xl border border-border bg-surface shadow-[var(--shadow-card)] overflow-hidden">
            <div className="flex items-center justify-between border-b border-border bg-surface-alt px-3.5 py-2.5 text-xs font-semibold text-ink-muted">
              <span>{isId ? 'Direktori Layanan Domain' : 'Domain Service Directory'}</span>
              <span className="font-mono text-[11px] text-accent">RLS</span>
            </div>
            <div className="divide-y divide-border-subtle">
              {SERVICE_DOMAINS.map((svc) => (
                <div
                  key={svc.code}
                  className="flex items-center justify-between gap-4 px-3.5 py-2.5 text-xs"
                >
                  <span className="text-ink font-medium truncate">
                    {isId ? svc.nameId : svc.nameEn}
                  </span>
                  <span className="font-mono text-[11px] font-semibold text-accent shrink-0">
                    {svc.code}
                  </span>
                </div>
              ))}
            </div>
          </div>
        </div>

        <div className="flex items-center justify-between text-xs text-ink-muted border-t border-border pt-4">
          <span>PT Sinergi Investasi Properti Tbk</span>
          <span>API Gateway v1</span>
        </div>
      </div>

      {/* Right Column: Authentication Panel */}
      <div className="flex flex-col justify-center items-center p-4 sm:p-8 relative">
        <div className="absolute top-4 right-4 sm:top-5 sm:right-6 flex items-center gap-1.5">
          <button
                  type="button"
            onClick={onToggleLocale}
            className="inline-flex h-8 items-center rounded-lg border border-border bg-surface px-2.5 text-xs font-medium text-ink-2 hover:border-accent-border hover:text-ink cursor-pointer transition-colors"
          >
            {locale.toUpperCase()}
          </button>
          <button
                  type="button"
            onClick={onToggleTheme}
            aria-label={theme === 'dark' ? t('app.lightMode') : t('app.darkMode')}
            className="inline-flex h-8 w-8 items-center justify-center rounded-lg border border-border bg-surface text-ink-2 hover:border-accent-border hover:text-ink cursor-pointer transition-colors"
          >
            {theme === 'dark' ? (
              <Sun className="h-3.5 w-3.5 text-warn" />
            ) : (
              <Moon className="h-3.5 w-3.5" />
            )}
          </button>
        </div>

        <div className="w-full max-w-md space-y-4">
          <div className="rounded-xl border border-border bg-surface shadow-[var(--shadow-card)] overflow-hidden">
            <div className="border-b border-border bg-surface-alt px-6 py-4 space-y-1">
              <div className="flex items-center gap-2 mb-2 lg:hidden">
                <BrandLogo size="sm" />
                <span className="text-xs font-semibold text-ink">{t('app.title')}</span>
                <span className="font-mono text-[10px] text-ink-muted">BC-GW</span>
              </div>
              <h1 className="text-lg font-semibold tracking-tight text-ink">
              {t('auth.welcomeBack')}
              </h1>
              <p className="text-xs text-ink-muted">{t('app.subtitle')}</p>
            </div>

            <div className="p-6 space-y-5">
              {serverError ? (
                <div
                  role="alert"
                  className="rounded border border-bad-border bg-bad-soft px-3.5 py-2.5 text-xs text-bad space-y-1"
                >
                  <div className="font-medium">{serverError.message}</div>
                  {serverError.correlationId ? (
                    <div className="text-[11px] text-ink-2">
                      CID: <span className="font-mono">{serverError.correlationId}</span>
                    </div>
                  ) : null}
                </div>
              ) : null}

              <form onSubmit={onSubmit} className="space-y-4" noValidate>
                <FormField
                  label={t('auth.usernameLabel')}
                  htmlFor="username"
                  required
                  error={errors.username?.message}
                >
                  <Input
                    id="username"
                    autoComplete="username"
                    placeholder={t('auth.usernamePlaceholder')}
                    leftIcon={<UserIcon className="h-4 w-4" />}
                    error={Boolean(errors.username)}
                    {...register('username')}
                  />
                </FormField>

                <FormField
                  label={t('auth.passwordLabel')}
                  htmlFor="password"
                  required
                  error={errors.password?.message}
                >
                  <Input
                    id="password"
                    type="password"
                    autoComplete="current-password"
                    placeholder={t('auth.passwordPlaceholder')}
                    leftIcon={<KeyRound className="h-4 w-4" />}
                    error={Boolean(errors.password)}
                    {...register('password')}
                  />
                </FormField>

                <Button
                  type="submit"
                  variant="primary"
                  size="lg"
                  isLoading={isSubmitting}
                  disabled={isSubmitting || isDemoSubmitting}
                  rightIcon={<ArrowRight className="h-4 w-4" />}
                  className="w-full"
                >
                  {isSubmitting ? t('auth.signingIn') : t('auth.signIn')}
                </Button>
              </form>

              <div className="border-t border-border pt-4 space-y-2.5">
                <div className="flex items-start gap-2 text-xs text-ink-muted">
                  <Eye className="h-4 w-4 shrink-0 mt-0.5 text-ink-muted" aria-hidden="true" />
                  <span>{t('auth.demoHint')}</span>
                </div>

                <Button
            type="button"
                  variant="outline"
                  size="sm"
                  isLoading={isDemoSubmitting}
                  disabled={isSubmitting || isDemoSubmitting}
                  onClick={onDemoLogin}
                  leftIcon={<Eye className="h-4 w-4" />}
                  className="w-full"
                >
                  {t('auth.demoButton')}
                </Button>
              </div>
            </div>
          </div>

          <div className="flex flex-wrap items-center justify-center gap-x-5 gap-y-1 text-xs text-ink-muted">
            <a href="/privacy" className="hover:text-ink underline-offset-2 hover:underline">
              Privacy Policy
            </a>
            <a href="/terms" className="hover:text-ink underline-offset-2 hover:underline">
              Terms of Service
            </a>
          </div>
        </div>
      </div>
    </div>
  );
}
