import * as React from 'react';
import { zodResolver } from '@hookform/resolvers/zod';
import { createFileRoute, useNavigate } from '@tanstack/react-router';
import { useForm } from 'react-hook-form';
import { useTranslation } from 'react-i18next';
import { z } from 'zod';
import { LoginView, type LoginFormValues } from '../../features/auth/LoginView';
import { apiClient, ApiClientError } from '../../lib/api';
import { getDefaultLandingRoute } from '../../lib/permissions';
import { useAuthStore } from '../../store/auth-store';
import { useUiStore } from '../../store/ui-store';
import type { Organization, User as UserType } from '../../types';

export const Route = createFileRoute('/_public/login')({
  component: LoginPage,
});

interface LoginResponse {
  token: string;
  streamTicket?: string;
  expiresIn?: number;
  user: UserType;
  activeOrg: Organization;
  organizations: Organization[];
}

function LoginPage() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const setAuth = useAuthStore((s) => s.setAuth);
  const { theme, toggleTheme, locale, setLocale, setDemoMode, setPortal } = useUiStore();

  const loginSchema = React.useMemo(
    () =>
      z.object({
        username: z.string().min(2, t('auth.validationUsernameMin')),
        password: z.string().min(4, t('auth.validationPasswordMin')),
      }),
    [t],
  );

  const [isDemoSubmitting, setIsDemoSubmitting] = React.useState(false);
  const [serverError, setServerError] = React.useState<{
    message: string;
    correlationId?: string;
  } | null>(null);

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<LoginFormValues>({
    resolver: zodResolver(loginSchema),
    defaultValues: { username: '', password: '' },
  });

  const performLogin = async (username: string, password: string, demoSession: boolean) => {
    setServerError(null);
    const res = await apiClient<LoginResponse>('/auth/login', {
      method: 'POST',
      skipAuthRedirect: true,
      body: JSON.stringify({ username, password }),
    });
    setDemoMode(demoSession);
    setAuth(res.user, res.token, res.activeOrg, res.organizations);
    const landing = getDefaultLandingRoute(res.user);
    setPortal(landing.portal);
    void navigate({ to: landing.to as '/' });
  };

  const handleLoginError = (err: unknown) => {
    if (err instanceof ApiClientError) {
      setServerError({ message: err.message, correlationId: err.correlationId });
    } else {
      setServerError({
        message: err instanceof Error ? err.message : t('auth.loginFailed'),
      });
    }
  };

  const onSubmit = async (values: LoginFormValues) => {
    try {
      await performLogin(values.username.trim(), values.password, false);
    } catch (err: unknown) {
      handleLoginError(err);
    }
  };

  const handleDemoLogin = async () => {
    setIsDemoSubmitting(true);
    try {
      await performLogin('demo', 'demo', true);
    } catch (err: unknown) {
      handleLoginError(err);
    } finally {
      setIsDemoSubmitting(false);
    }
  };

  return (
    <LoginView
      theme={theme}
      locale={locale}
      onToggleTheme={toggleTheme}
      onToggleLocale={() => setLocale(locale === 'id' ? 'en' : 'id')}
      serverError={serverError}
      register={register}
      errors={errors}
      isSubmitting={isSubmitting}
      isDemoSubmitting={isDemoSubmitting}
      onSubmit={handleSubmit(onSubmit)}
      onDemoLogin={() => void handleDemoLogin()}
    />
  );
}
