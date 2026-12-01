import * as React from 'react';
import {
  AlertTriangle,
  ArrowRight,
  Building2,
  KeyRound,
  Lock,
  Moon,
  ShieldCheck,
  Sun,
  User as UserIcon,
} from 'lucide-react';
import type { FieldErrors, UseFormRegister } from 'react-hook-form';
import { useTranslation } from 'react-i18next';
import { Button } from '../../components/ui/Button';
import { FormField } from '../../components/ui/FormField';
import { Input } from '../../components/ui/Input';
import { Select } from '../../components/ui/Select';

export interface LoginFormValues {
  orgCode: string;
  username: string;
  password: string;
}

export interface DemoPersonaOption {
  id: string;
  username: string;
  fullName: string;
}

interface LoginViewProps {
  theme: 'light' | 'dark';
  locale: 'id' | 'en';
  onToggleTheme: () => void;
  onToggleLocale: () => void;
  serverError: { message: string; correlationId?: string } | null;
  orgCodeValue: string;
  onOrgCodeChange: (v: string) => void;
  register: UseFormRegister<LoginFormValues>;
  errors: FieldErrors<LoginFormValues>;
  isSubmitting: boolean;
  onSubmit: React.FormEventHandler<HTMLFormElement>;
  personas: DemoPersonaOption[];
  activePersona: DemoPersonaOption;
  onSelectPersona: (id: string) => void;
  onOfflineDemoLogin: () => void;
}

const ORG_OPTIONS = [
  {
    value: 'HLD-01',
    label: 'HLD-01 · PT Sinergi Investasi Properti (Head Office / Holding)',
  },
  {
    value: 'SUB-PRO',
    label: 'SUB-PRO · PT Sinergi Properti Jakarta (Anak Perusahaan)',
  },
  {
    value: 'SUB-LOG',
    label: 'SUB-LOG · PT Sinergi Logistik Nusantara (Anak Perusahaan)',
  },
  {
    value: 'BRC-JKT',
    label: 'BRC-JKT · Cabang Jakarta Selatan (Branch)',
  },
];

export function LoginView({
  theme,
  locale,
  onToggleTheme,
  onToggleLocale,
  serverError,
  orgCodeValue,
  onOrgCodeChange,
  register,
  errors,
  isSubmitting,
  onSubmit,
  personas,
  activePersona,
  onSelectPersona,
  onOfflineDemoLogin,
}: LoginViewProps) {
  const { t } = useTranslation();
  const [logoFailed, setLogoFailed] = React.useState(false);

  return (
    <div className="min-h-screen grid lg:grid-cols-2 bg-slate-50 dark:bg-slate-950">
      <div className="hidden lg:flex flex-col justify-between bg-brand-900 text-white p-10 relative overflow-hidden">
        <div
          aria-hidden="true"
          className="absolute inset-0 opacity-20 bg-[radial-gradient(circle_at_20%_20%,#3b82f6,transparent_55%),radial-gradient(circle_at_80%_80%,#0ea5e9,transparent_45%)]"
        />

        <div className="relative z-10 flex items-center gap-3">
          {!logoFailed ? (
            <img
              src="/brand-logo.png"
              alt={t('app.title')}
              onError={() => setLogoFailed(true)}
              className="h-10 w-10 rounded-xl bg-white/10 p-1 object-contain"
            />
          ) : (
            <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-white/15 font-bold text-sm">
              ERP
            </div>
          )}
          <div>
            <div className="text-base font-bold tracking-tight">{t('app.title')}</div>
            <div className="text-xs text-brand-200">{t('app.subtitle')}</div>
          </div>
        </div>

        <div className="relative z-10 max-w-md space-y-5">
          <div className="inline-flex items-center gap-2 rounded-full border border-white/15 bg-white/10 px-3 py-1 text-xs font-medium text-brand-100">
            <ShieldCheck className="h-3.5 w-3.5 text-emerald-400" />
            <span>30 Microservices · Row-Level Security · Fixed-Point BigInt</span>
          </div>
          <h2 className="text-3xl font-bold tracking-tight leading-tight">
            {t('auth.welcomeBack')}
          </h2>
          <p className="text-sm text-brand-100/85 leading-relaxed">{t('auth.subtitle')}</p>
        </div>

        <div className="relative z-10 flex items-center justify-between text-xs text-brand-200/80 border-t border-white/10 pt-5">
          <span>PT Sinergi Investasi Properti Tbk</span>
          <span className="font-mono">API Gateway v1</span>
        </div>
      </div>

      <div className="flex flex-col justify-center items-center p-5 sm:p-10 relative">
        <div className="absolute top-4 right-4 sm:top-6 sm:right-6 flex items-center gap-2">
          <button
            type="button"
            onClick={onToggleLocale}
            className="inline-flex h-8 items-center rounded-lg border border-slate-200 bg-white px-2.5 text-xs font-mono font-semibold text-slate-700 hover:bg-slate-50 dark:border-slate-800 dark:bg-slate-900 dark:text-slate-200 cursor-pointer"
          >
            {locale.toUpperCase()}
          </button>
          <button
            type="button"
            onClick={onToggleTheme}
            aria-label={theme === 'dark' ? t('app.lightMode') : t('app.darkMode')}
            className="inline-flex h-8 w-8 items-center justify-center rounded-lg border border-slate-200 bg-white text-slate-600 hover:bg-slate-50 dark:border-slate-800 dark:bg-slate-900 dark:text-slate-300 cursor-pointer"
          >
            {theme === 'dark' ? (
              <Sun className="h-4 w-4 text-amber-400" />
            ) : (
              <Moon className="h-4 w-4" />
            )}
          </button>
        </div>

        <div className="w-full max-w-md space-y-6">
          <div className="rounded-2xl border border-slate-200 bg-white p-6 sm:p-8 shadow-sm dark:border-slate-800 dark:bg-slate-900 space-y-5">
            <div className="space-y-1">
              <div className="inline-flex p-2.5 rounded-xl bg-brand-50 text-brand-700 dark:bg-brand-950/60 dark:text-brand-400 mb-1">
                <Lock className="h-5 w-5" />
              </div>
              <h1 className="text-xl font-bold text-slate-900 dark:text-slate-100">
                {t('auth.welcomeBack')}
              </h1>
              <p className="text-xs text-slate-500 dark:text-slate-400">{t('app.subtitle')}</p>
            </div>

            {serverError ? (
              <div
                role="alert"
                className="rounded-xl border border-rose-200 bg-rose-50 px-3.5 py-2.5 text-xs text-rose-800 dark:border-rose-900/60 dark:bg-rose-950/40 dark:text-rose-200 space-y-1"
              >
                <div className="font-semibold">{serverError.message}</div>
                {serverError.correlationId ? (
                  <div className="font-mono text-[10px] opacity-80">
                    CID: {serverError.correlationId}
                  </div>
                ) : null}
              </div>
            ) : null}

            <form onSubmit={onSubmit} className="space-y-4" noValidate>
              <FormField
                label={t('app.orgSwitch')}
                htmlFor="orgCode"
                required
                error={errors.orgCode?.message}
              >
                <Select
                  id="orgCode"
                  value={orgCodeValue}
                  onValueChange={onOrgCodeChange}
                  options={ORG_OPTIONS}
                />
              </FormField>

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
                rightIcon={<ArrowRight className="h-4 w-4" />}
                className="w-full"
              >
                {isSubmitting ? t('auth.signingIn') : t('auth.signIn')}
              </Button>
            </form>

            <div className="relative pt-2">
              <div className="relative flex justify-center text-[11px] uppercase">
                <span className="bg-white dark:bg-slate-900 px-2 text-slate-400">
                  {t('auth.orDivider')}
                </span>
              </div>
            </div>

            <div className="rounded-xl border border-amber-200/80 bg-amber-50/50 p-3.5 space-y-3 dark:border-amber-900/50 dark:bg-amber-950/20">
              <div className="flex items-start gap-2 text-[11px] text-amber-800 dark:text-amber-300">
                <AlertTriangle className="h-4 w-4 shrink-0 mt-0.5 text-amber-600 dark:text-amber-400" />
                <span>{t('auth.demoHint')}</span>
              </div>

              <div className="space-y-1.5">
                <span className="block text-[10px] font-semibold uppercase tracking-wider text-slate-500 dark:text-slate-400">
                  {t('auth.chooseDemoPersona')}
                </span>
                <div className="grid grid-cols-3 gap-1.5">
                  {personas.map((persona) => {
                    const selected = persona.id === activePersona.id;
                    return (
                      <button
                        key={persona.id}
                        type="button"
                        onClick={() => onSelectPersona(persona.id)}
                        className={
                          selected
                            ? 'rounded-lg border border-brand-600 bg-brand-50 px-2 py-1.5 text-[11px] font-semibold text-brand-800 dark:border-brand-500 dark:bg-brand-950/60 dark:text-brand-300 cursor-pointer truncate'
                            : 'rounded-lg border border-slate-200 bg-white px-2 py-1.5 text-[11px] font-medium text-slate-600 hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300 cursor-pointer truncate'
                        }
                        title={persona.fullName}
                      >
                        <Building2 className="inline h-3 w-3 mr-1 opacity-70" />
                        {persona.username.split('.')[0]}
                      </button>
                    );
                  })}
                </div>
              </div>

              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={onOfflineDemoLogin}
                className="w-full border-amber-300 bg-white hover:bg-amber-50 text-amber-900 dark:border-amber-800 dark:bg-slate-900 dark:text-amber-200 dark:hover:bg-slate-800"
              >
                {t('auth.demoButton')} ({activePersona.username})
              </Button>
            </div>
          </div>

          <div className="flex flex-wrap items-center justify-center gap-x-4 gap-y-1 text-[11px] text-slate-500 dark:text-slate-400">
            <a
              href="/privacy"
              className="hover:text-brand-600 dark:hover:text-brand-400 underline-offset-2 hover:underline"
            >
              Privacy Policy
            </a>
            <span aria-hidden="true">·</span>
            <a
              href="/terms"
              className="hover:text-brand-600 dark:hover:text-brand-400 underline-offset-2 hover:underline"
            >
              Terms of Service
            </a>
            <span aria-hidden="true">·</span>
            <a
              href="/delete-account"
              className="hover:text-brand-600 dark:hover:text-brand-400 underline-offset-2 hover:underline"
            >
              Delete Account
            </a>
          </div>
        </div>
      </div>
    </div>
  );
}
