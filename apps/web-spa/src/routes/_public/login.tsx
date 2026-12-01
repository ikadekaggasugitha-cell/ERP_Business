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
  orgCodes: string[];
  adminTier: number;
  roles: string[];
  permissions: string[];
}

const GOVERNANCE_BASE_PERMISSIONS = [
  'org.read', 'org:read', 'org:write',
  'user:read', 'user:write',
  'security:read', 'security:write',
  'audit.read', 'audit:read',
  'masterdata:read', 'masterdata:write',
  'workflow:read', 'workflow:write',
  'dimension:read', 'dimension:write',
  'reporting.read', 'reporting:read',
];

const DEMO_PERSONAS: DemoPersona[] = [
  {
    id: '00000000-0000-0000-0000-000000000101',
    username: 'admin.system',
    fullName: 'Platform System Administrator (IT)',
    orgCode: 'HLD-01',
    orgCodes: ['HLD-01', 'SUB-PRO', 'SUB-LOG', 'BRC-JKT'],
    adminTier: 0,
    roles: ['SYSTEM_ADMIN'],
    permissions: [
      ...GOVERNANCE_BASE_PERMISSIONS,
      'localization:read', 'localization:write',
      'coa:read', 'coa:write', 'currency:read', 'currency:write',
    ],
  },
  {
    id: '00000000-0000-0000-0000-000000000102',
    username: 'admin.ho',
    fullName: 'Admin Utama Head Office (Holding)',
    orgCode: 'HLD-01',
    orgCodes: ['HLD-01', 'SUB-PRO', 'SUB-LOG', 'BRC-JKT'],
    adminTier: 1,
    roles: ['HOLDING_ADMIN'],
    permissions: [
      ...GOVERNANCE_BASE_PERMISSIONS,
      'localization:read', 'localization:write',
      'coa:read', 'coa:write', 'currency:read', 'currency:write',
      'consolidation:read', 'consolidation:write',
    ],
  },
  {
    id: '00000000-0000-0000-0000-000000000103',
    username: 'admin.properti',
    fullName: 'Admin Anak Perusahaan (Properti)',
    orgCode: 'SUB-PRO',
    orgCodes: ['SUB-PRO', 'BRC-JKT'],
    adminTier: 2,
    roles: ['SUBSIDIARY_ADMIN'],
    permissions: [...GOVERNANCE_BASE_PERMISSIONS, 'localization:read'],
  },
  {
    id: '00000000-0000-0000-0000-000000000104',
    username: 'admin.cabang',
    fullName: 'Admin Cabang Jakarta Selatan',
    orgCode: 'BRC-JKT',
    orgCodes: ['BRC-JKT'],
    adminTier: 3,
    roles: ['BRANCH_ADMIN'],
    permissions: [
      'org.read', 'org:read', 'user:read', 'user:write', 'audit.read', 'audit:read',
      'masterdata:read', 'masterdata:write', 'workflow:read',
      'asset:read', 'asset:write', 'dimension:read', 'localization:read', 'reporting.read',
    ],
  },
  {
    id: '00000000-0000-0000-0000-000000000199',
    username: 'executive.cfo',
    fullName: 'Direktur Utama / Executive Approver (L5)',
    orgCode: 'HLD-01',
    orgCodes: ['HLD-01', 'SUB-PRO', 'SUB-LOG', 'BRC-JKT'],
    adminTier: 99,
    roles: ['EXECUTIVE'],
    permissions: [
      'gl:read', 'gl:approve', 'ap:read', 'ap:approve', 'ar:read', 'ar:approve',
      'coa:read', 'currency:read', 'dimension:read', 'tax:read', 'tax:approve',
      'treasury:read', 'treasury:approve', 'fixedasset:read',
      'budget:read', 'budget:approve', 'financialclose:read', 'financialclose:approve',
      'consolidation:read', 'consolidation:approve',
      'procurement:read', 'procurement:approve', 'inventory:read', 'sales:read',
      'manufacturing:read', 'project:read', 'project:approve', 'asset:read',
      'maintenance:read', 'crm:read', 'hr:read', 'payroll:read', 'payroll:approve',
      'masterdata:read', 'workflow:read', 'workflow:approve', 'reporting.read', 'org:read',
    ],
  },
  {
    id: '00000000-0000-0000-0000-000000000201',
    username: 'finance.mgr',
    fullName: 'Kepala Divisi Finance & Accounting (L3)',
    orgCode: 'HLD-01',
    orgCodes: ['HLD-01', 'SUB-PRO'],
    adminTier: 99,
    roles: ['FINANCE_MANAGER'],
    permissions: [
      'gl.*', 'gl.create', 'gl.read', 'gl.update', 'gl.approve', 'gl:read', 'gl:write', 'gl:approve',
      'ap:read', 'ap:write', 'ap:approve', 'ar:read', 'ar:write', 'ar:approve',
      'coa:read', 'coa:write', 'tax:read', 'tax:write', 'tax:approve',
      'currency:read', 'currency:write', 'treasury:read', 'treasury:write', 'treasury:approve',
      'dimension:read', 'dimension:write', 'fixedasset:read', 'fixedasset:write',
      'budget:read', 'budget:write', 'budget:approve',
      'financialclose:read', 'financialclose:write', 'financialclose:approve',
      'consolidation:read', 'consolidation:write', 'consolidation:approve',
      'payroll:read', 'payroll:write', 'payroll:approve',
      'procurement:read', 'procurement:approve', 'inventory:read', 'sales:read',
      'manufacturing:read', 'project:read', 'asset:read', 'maintenance:read', 'crm:read',
      'masterdata:read', 'masterdata:write', 'workflow:read', 'workflow:write', 'workflow:approve',
      'reporting.read', 'org:read',
    ],
  },
  {
    id: '00000000-0000-0000-0000-000000000202',
    username: 'finance.staff',
    fullName: 'Staf Akuntansi (L1 Maker)',
    orgCode: 'SUB-PRO',
    orgCodes: ['SUB-PRO'],
    adminTier: 99,
    roles: ['FINANCE_STAFF'],
    permissions: [
      'gl.create', 'gl.read', 'gl.update', 'gl:read', 'gl:write',
      'ap:read', 'ap:write', 'ar:read', 'ar:write', 'tax:read', 'tax:write',
      'treasury:read', 'fixedasset:read', 'fixedasset:write',
      'coa:read', 'currency:read', 'dimension:read', 'budget:read',
      'reporting.read', 'workflow:read', 'workflow:write',
      'procurement:read', 'sales:read', 'masterdata:read', 'org:read',
    ],
  },
  {
    id: '00000000-0000-0000-0000-000000000203',
    username: 'procurement.mgr',
    fullName: 'Kepala Divisi Procurement (L3)',
    orgCode: 'SUB-PRO',
    orgCodes: ['SUB-PRO'],
    adminTier: 99,
    roles: ['PROCUREMENT_MANAGER'],
    permissions: [
      'procurement:read', 'procurement:write', 'procurement:approve',
      'inventory:read', 'ap:read', 'budget:read', 'asset:read',
      'masterdata:read', 'masterdata:write', 'workflow:read', 'workflow:write', 'workflow:approve',
      'reporting.read', 'org:read',
    ],
  },
  {
    id: '00000000-0000-0000-0000-000000000204',
    username: 'warehouse.mgr',
    fullName: 'Kepala Divisi Warehouse & Logistik (L3)',
    orgCode: 'SUB-LOG',
    orgCodes: ['SUB-LOG'],
    adminTier: 99,
    roles: ['WAREHOUSE_MANAGER'],
    permissions: [
      'inventory:read', 'inventory:write', 'asset:read', 'asset:write',
      'procurement:read', 'sales:read', 'maintenance:read',
      'masterdata:read', 'workflow:read', 'workflow:write', 'workflow:approve',
      'reporting.read', 'org:read',
    ],
  },
  {
    id: '00000000-0000-0000-0000-000000000205',
    username: 'sales.mgr',
    fullName: 'Kepala Divisi Sales & CRM (L3)',
    orgCode: 'SUB-PRO',
    orgCodes: ['SUB-PRO'],
    adminTier: 99,
    roles: ['SALES_MANAGER'],
    permissions: [
      'sales:read', 'sales:write', 'crm:read', 'crm:write',
      'ar:read', 'inventory:read', 'project:read',
      'masterdata:read', 'masterdata:write', 'workflow:read', 'workflow:write', 'workflow:approve',
      'reporting.read', 'org:read',
    ],
  },
  {
    id: '00000000-0000-0000-0000-000000000206',
    username: 'ops.mgr',
    fullName: 'Kepala Divisi Operations & Proyek (L3)',
    orgCode: 'SUB-PRO',
    orgCodes: ['SUB-PRO', 'BRC-JKT'],
    adminTier: 99,
    roles: ['OPERATIONS_MANAGER'],
    permissions: [
      'manufacturing:read', 'manufacturing:write',
      'project:read', 'project:write', 'project:approve',
      'asset:read', 'asset:write', 'maintenance:read', 'maintenance:write',
      'inventory:read', 'procurement:read', 'dimension:read', 'budget:read',
      'masterdata:read', 'workflow:read', 'workflow:write', 'workflow:approve',
      'reporting.read', 'org:read',
    ],
  },
  {
    id: '00000000-0000-0000-0000-000000000207',
    username: 'hr.mgr',
    fullName: 'Kepala Divisi HR & Payroll (L3)',
    orgCode: 'HLD-01',
    orgCodes: ['HLD-01'],
    adminTier: 99,
    roles: ['HR_MANAGER'],
    permissions: [
      'hr:read', 'hr:write', 'payroll:read', 'payroll:write', 'payroll:approve',
      'workflow:read', 'workflow:write', 'workflow:approve',
      'reporting.read', 'org:read', 'user:read',
    ],
  },
  {
    id: '00000000-0000-0000-0000-000000000208',
    username: 'auditor.it',
    fullName: 'Internal Auditor & IT Governance (Read-Only)',
    orgCode: 'HLD-01',
    orgCodes: ['HLD-01', 'SUB-PRO', 'SUB-LOG', 'BRC-JKT'],
    adminTier: 99,
    roles: ['AUDITOR'],
    permissions: [
      'gl:read', 'reporting.read', 'ap:read', 'ar:read', 'coa:read', 'tax:read',
      'currency:read', 'treasury:read', 'fixedasset:read', 'dimension:read',
      'budget:read', 'financialclose:read', 'consolidation:read', 'workflow:read',
      'inventory:read', 'procurement:read', 'sales:read', 'manufacturing:read',
      'project:read', 'asset:read', 'maintenance:read', 'crm:read',
      'hr:read', 'payroll:read', 'masterdata:read',
      'org:read', 'user:read', 'security:read', 'audit:read', 'localization:read',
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
    const allowedOrgs = DEFAULT_ORGANIZATIONS.filter((o) =>
      activePersona.orgCodes.includes(o.code),
    );
    const targetOrg =
      allowedOrgs.find((o) => o.code === activePersona.orgCode) ??
      allowedOrgs[0] ??
      DEFAULT_HOLDING_ORG;
    setDemoMode(true);
    setDemoAuth(
      {
        id: activePersona.id,
        username: activePersona.username,
        fullName: activePersona.fullName,
        email: `${activePersona.username}@sinergi.example.com`,
        activeOrgId: targetOrg.id,
        adminTier: activePersona.adminTier,
        roles: activePersona.roles,
        permissions: activePersona.permissions,
      },
      targetOrg,
      allowedOrgs.length > 0 ? allowedOrgs : [targetOrg],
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
