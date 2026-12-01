import * as React from 'react';
import { zodResolver } from '@hookform/resolvers/zod';
import { createFileRoute, useNavigate } from '@tanstack/react-router';
import { useForm } from 'react-hook-form';
import { useTranslation } from 'react-i18next';
import { z } from 'zod';
import { LoginView, type LoginFormValues } from '../../features/auth/LoginView';
import { apiClient, ApiClientError } from '../../lib/api';
import {
  DEFAULT_HOLDING_ORG,
  DEFAULT_ORGANIZATIONS,
  useAuthStore,
} from '../../store/auth-store';
import { useUiStore } from '../../store/ui-store';
import type { Organization, User as UserType } from '../../types';

export const Route = createFileRoute('/_public/login')({
  component: LoginPage,
});

interface DemoPersona {
  id: string;
  username: string;
  fullName: string;
  orgCode: string;
  roles: string[];
  permissions: string[];
}

const ALL_BACKEND_PERMISSIONS: string[] = [
  'gl.*',
  'gl.create',
  'gl.read',
  'gl.update',
  'gl.approve',
  'gl.post',
  'gl.reverse',
  'gl.close_period',
  'reporting.read',
  'gl:read',
  'gl:write',
  'gl:approve',
  'ap:read',
  'ap:write',
  'ap:approve',
  'ar:read',
  'ar:write',
  'ar:approve',
  'coa:read',
  'coa:write',
  'tax:read',
  'tax:write',
  'tax:approve',
  'currency:read',
  'currency:write',
  'treasury:read',
  'treasury:write',
  'treasury:approve',
  'workflow:read',
  'workflow:write',
  'workflow:approve',
  'inventory:read',
  'inventory:write',
  'procurement:read',
  'procurement:write',
  'procurement:approve',
  'sales:read',
  'sales:write',
  'manufacturing:read',
  'manufacturing:write',
  'hr:read',
  'hr:write',
  'payroll:read',
  'payroll:write',
  'payroll:approve',
  'masterdata:read',
  'masterdata:write',
  'org:read',
  'org:write',
  'user:read',
  'user:write',
  'security:read',
  'security:write',
  'audit:read',
  'fixedasset:read',
  'fixedasset:write',
  'dimension:read',
  'dimension:write',
  'budget:read',
  'budget:write',
  'budget:approve',
  'financialclose:read',
  'financialclose:write',
  'financialclose:approve',
  'consolidation:read',
  'consolidation:write',
  'consolidation:approve',
  'project:read',
  'project:write',
  'project:approve',
  'asset:read',
  'asset:write',
  'maintenance:read',
  'maintenance:write',
  'crm:read',
  'crm:write',
  'localization:read',
  'localization:write',
];

const DEMO_PERSONAS: DemoPersona[] = [
  {
    id: '00000000-0000-0000-0000-000000000101',
    username: 'admin.finance',
    fullName: 'Chief Financial Officer',
    orgCode: 'HLD-01',
    roles: ['SYSTEM_ADMIN', 'FINANCE_MANAGER', 'ACCOUNTANT'],
    permissions: ALL_BACKEND_PERMISSIONS,
  },
  {
    id: '00000000-0000-0000-0000-000000000102',
    username: 'admin.ho',
    fullName: 'Admin Utama Head Office (Holding)',
    orgCode: 'HLD-01',
    roles: ['HOLDING_ADMIN', 'FINANCE_MANAGER'],
    permissions: ALL_BACKEND_PERMISSIONS,
  },
  {
    id: '00000000-0000-0000-0000-000000000103',
    username: 'admin.properti',
    fullName: 'Admin Anak Perusahaan (Properti)',
    orgCode: 'SUB-PRO',
    roles: ['SUBSIDIARY_ADMIN'],
    permissions: ALL_BACKEND_PERMISSIONS,
  },
  {
    id: '00000000-0000-0000-0000-000000000104',
    username: 'admin.cabang',
    fullName: 'Admin Cabang Jakarta Selatan',
    orgCode: 'BRC-JKT',
    roles: ['BRANCH_ADMIN'],
    permissions: [
      'gl.read', 'gl.create', 'ap:read', 'ap:write', 'ar:read', 'ar:write',
      'inventory:read', 'inventory:write', 'sales:read', 'sales:write',
      'procurement:read', 'procurement:write', 'user:read', 'user:write', 'org:read',
    ],
  },
  {
    id: '00000000-0000-0000-0000-000000000201',
    username: 'finance.mgr',
    fullName: 'Kepala Divisi Finance & Accounting',
    orgCode: 'HLD-01',
    roles: ['FINANCE_MANAGER', 'ACCOUNTANT'],
    permissions: [
      'gl.create', 'gl.read', 'gl.update', 'gl.approve',
      'ap.create', 'ap.read', 'ap.update', 'ap.approve',
      'ar.create', 'ar.read', 'ar.update', 'ar.approve',
      'tax.create', 'tax.read', 'tax.update', 'tax.approve',
      'treasury.create', 'treasury.read', 'treasury.update', 'treasury.approve',
      'procurement.read', 'procurement.approve', 'inventory.read', 'sales.read',
      'audit.read', 'reporting.read', 'org.read',
      'ap:read', 'ap:write', 'ar:read', 'ar:write', 'coa:read', 'coa:write',
      'tax:read', 'tax:write', 'currency:read', 'currency:write',
      'treasury:read', 'treasury:write', 'workflow:read', 'workflow:write', 'workflow:approve',
      'inventory:read', 'procurement:read', 'sales:read', 'manufacturing:read',
      'payroll:read', 'payroll:write', 'masterdata:read', 'masterdata:write',
      'org:read', 'audit:read',
    ],
  },
  {
    id: '00000000-0000-0000-0000-000000000203',
    username: 'procurement.mgr',
    fullName: 'Kepala Divisi Procurement',
    orgCode: 'SUB-PRO',
    roles: ['PROCUREMENT_MANAGER'],
    permissions: [
      'procurement:read', 'procurement:write', 'procurement:approve',
      'inventory:read', 'inventory:write', 'ap:read', 'masterdata:read', 'org:read',
    ],
  },
  {
    id: '00000000-0000-0000-0000-000000000204',
    username: 'warehouse.mgr',
    fullName: 'Kepala Divisi Warehouse & Logistik',
    orgCode: 'SUB-LOG',
    roles: ['WAREHOUSE_MANAGER'],
    permissions: [
      'inventory:read', 'inventory:write', 'procurement:read', 'sales:read',
      'masterdata:read', 'org:read',
    ],
  },
  {
    id: '00000000-0000-0000-0000-000000000205',
    username: 'sales.mgr',
    fullName: 'Kepala Divisi Sales & CRM',
    orgCode: 'SUB-PRO',
    roles: ['SALES_MANAGER'],
    permissions: [
      'sales:read', 'sales:write', 'ar:read', 'ar:write',
      'inventory:read', 'masterdata:read', 'org:read',
    ],
  },
  {
    id: '00000000-0000-0000-0000-000000000207',
    username: 'hr.mgr',
    fullName: 'Kepala Divisi HR & Payroll',
    orgCode: 'HLD-01',
    roles: ['HR_MANAGER'],
    permissions: [
      'hr:read', 'hr:write', 'payroll:read', 'payroll:write', 'payroll:approve',
      'workflow:read', 'workflow:approve', 'org:read', 'user:read',
    ],
  },
  {
    id: '00000000-0000-0000-0000-000000000208',
    username: 'auditor.it',
    fullName: 'Internal Auditor & IT Governance',
    orgCode: 'HLD-01',
    roles: ['AUDITOR'],
    permissions: [
      'gl.read', 'reporting.read', 'ap:read', 'ar:read', 'coa:read', 'tax:read',
      'currency:read', 'treasury:read', 'workflow:read', 'inventory:read',
      'procurement:read', 'sales:read', 'manufacturing:read', 'hr:read',
      'payroll:read', 'masterdata:read', 'org:read', 'user:read', 'security:read', 'audit:read',
    ],
  },
];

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
  const { setAuth, setDemoAuth } = useAuthStore();
  const { theme, toggleTheme, locale, setLocale, setDemoMode } = useUiStore();

  const loginSchema = React.useMemo(
    () =>
      z.object({
        orgCode: z.string().min(1, t('auth.validationOrgRequired')),
        username: z.string().min(2, t('auth.validationUsernameMin')),
        password: z.string().min(4, t('auth.validationPasswordMin')),
      }),
    [t],
  );

  const [selectedPersonaId, setSelectedPersonaId] = React.useState(DEMO_PERSONAS[0].id);
  const [serverError, setServerError] = React.useState<{
    message: string;
    correlationId?: string;
  } | null>(null);

  const {
    register,
    handleSubmit,
    watch,
    setValue,
    formState: { errors, isSubmitting },
  } = useForm<LoginFormValues>({
    resolver: zodResolver(loginSchema),
    defaultValues: { orgCode: 'HLD-01', username: '', password: '' },
  });

  const orgCodeValue = watch('orgCode');
  const activePersona =
    DEMO_PERSONAS.find((p) => p.id === selectedPersonaId) ?? DEMO_PERSONAS[0];

  const onSubmit = async (values: LoginFormValues) => {
    setServerError(null);
    setDemoMode(false);

    try {
      const res = await apiClient<LoginResponse>('/auth/login', {
        method: 'POST',
        skipAuthRedirect: true,
        body: JSON.stringify({
          orgCode: values.orgCode,
          username: values.username.trim(),
          password: values.password,
        }),
      });

      setAuth(res.user, res.token, res.activeOrg, res.organizations);
      void navigate({ to: '/' });
    } catch (err: unknown) {
      if (err instanceof ApiClientError) {
        setServerError({ message: err.message, correlationId: err.correlationId });
      } else {
        setServerError({
          message: err instanceof Error ? err.message : t('auth.loginFailed'),
        });
      }
    }
  };

  const handleOfflineDemoLogin = () => {
    const targetOrg =
      DEFAULT_ORGANIZATIONS.find((o) => o.code === activePersona.orgCode) ?? DEFAULT_HOLDING_ORG;
    setDemoMode(true);
    setDemoAuth(
      {
        id: activePersona.id,
        username: activePersona.username,
        fullName: activePersona.fullName,
        email: `${activePersona.username}@sinergi.example.com`,
        activeOrgId: targetOrg.id,
        roles: activePersona.roles,
        permissions: activePersona.permissions,
      },
      targetOrg,
      DEFAULT_ORGANIZATIONS,
    );
    void navigate({ to: '/' });
  };

  return (
    <LoginView
      theme={theme}
      locale={locale}
      onToggleTheme={toggleTheme}
      onToggleLocale={() => setLocale(locale === 'id' ? 'en' : 'id')}
      serverError={serverError}
      orgCodeValue={orgCodeValue}
      onOrgCodeChange={(v) => setValue('orgCode', v, { shouldValidate: true })}
      register={register}
      errors={errors}
      isSubmitting={isSubmitting}
      onSubmit={handleSubmit(onSubmit)}
      personas={DEMO_PERSONAS}
      activePersona={activePersona}
      onSelectPersona={setSelectedPersonaId}
      onOfflineDemoLogin={handleOfflineDemoLogin}
    />
  );
}
