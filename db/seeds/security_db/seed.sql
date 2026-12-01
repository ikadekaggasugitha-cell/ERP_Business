-- Seed: security_db (system RBAC). Idempotent. Run: psql -d security_db -f this
\set ON_ERROR_STOP on
\if :{?org_id} \else \set org_id '00000000-0000-0000-0000-000000000000' \endif
\if :{?actor}  \else \set actor  '00000000-0000-0000-0000-000000000001' \endif

-- Permissions: both dot-separated (<module>.<action>) and colon-separated (<module>:<action>)
-- across all 30 microservice modules (matching services/api-gateway rolePermissions).
INSERT INTO sec.permission (organization_id, code, module, action, created_by)
SELECT :'org_id', m || '.' || a, m, a, :'actor'
FROM (VALUES
  ('org'),('user'),('security'),('masterdata'),('workflow'),('audit'),
  ('gl'),('coa'),('ap'),('ar'),('tax'),('treasury'),('currency'),('reporting'),
  ('procurement'),('inventory'),('manufacturing'),('sales'),('hr'),('payroll'),
  ('dimension'),('localization'),('fixedasset'),('budget'),('financialclose'),
  ('consolidation'),('project'),('asset'),('maintenance'),('crm')
) mods(m)
CROSS JOIN (VALUES ('create'),('read'),('update'),('delete'),('approve')) acts(a)
ON CONFLICT (organization_id, code) DO NOTHING;

INSERT INTO sec.permission (organization_id, code, module, action, created_by)
SELECT :'org_id', m || ':' || a, m, a, :'actor'
FROM (VALUES
  ('org'),('user'),('security'),('masterdata'),('workflow'),('audit'),
  ('gl'),('coa'),('ap'),('ar'),('tax'),('treasury'),('currency'),('reporting'),
  ('procurement'),('inventory'),('manufacturing'),('sales'),('hr'),('payroll'),
  ('dimension'),('localization'),('fixedasset'),('budget'),('financialclose'),
  ('consolidation'),('project'),('asset'),('maintenance'),('crm')
) mods(m)
CROSS JOIN (VALUES ('read'),('write'),('approve')) acts(a)
ON CONFLICT (organization_id, code) DO NOTHING;

-- System roles: 4 tiered governance admins + L5 executive + L3/L2/L1 division hierarchy + oversight
INSERT INTO sec.role (id, organization_id, code, name, is_system, admin_tier, default_scope_type, created_by) VALUES
  (CASE WHEN :'org_id'::uuid = '00000000-0000-0000-0000-000000000000'::uuid THEN '5e000000-0000-4000-8000-000000000001'::uuid ELSE md5(:'org_id' || ':role:SYSTEM_ADMIN')::uuid END,           :'org_id','SYSTEM_ADMIN',           'System Administrator (Platform IT)',       true, 0,  'all',          :'actor'),
  (CASE WHEN :'org_id'::uuid = '00000000-0000-0000-0000-000000000000'::uuid THEN '5e000000-0000-4000-8000-000000000002'::uuid ELSE md5(:'org_id' || ':role:HOLDING_ADMIN')::uuid END,          :'org_id','HOLDING_ADMIN',          'Head Office / Holding Administrator',      true, 1,  'holding',      :'actor'),
  (CASE WHEN :'org_id'::uuid = '00000000-0000-0000-0000-000000000000'::uuid THEN '5e000000-0000-4000-8000-000000000003'::uuid ELSE md5(:'org_id' || ':role:SUBSIDIARY_ADMIN')::uuid END,       :'org_id','SUBSIDIARY_ADMIN',       'Subsidiary / Company Administrator',       true, 2,  'subsidiary',   :'actor'),
  (CASE WHEN :'org_id'::uuid = '00000000-0000-0000-0000-000000000000'::uuid THEN '5e000000-0000-4000-8000-000000000004'::uuid ELSE md5(:'org_id' || ':role:BRANCH_ADMIN')::uuid END,           :'org_id','BRANCH_ADMIN',           'Branch / Unit Administrator',              true, 3,  'branch',       :'actor'),
  (CASE WHEN :'org_id'::uuid = '00000000-0000-0000-0000-000000000000'::uuid THEN '5e000000-0000-4000-8000-000000000005'::uuid ELSE md5(:'org_id' || ':role:FINANCE_MANAGER')::uuid END,        :'org_id','FINANCE_MANAGER',        'Finance & Accounting Manager (L3)',        true, 99, 'organization', :'actor'),
  (CASE WHEN :'org_id'::uuid = '00000000-0000-0000-0000-000000000000'::uuid THEN '5e000000-0000-4000-8000-000000000006'::uuid ELSE md5(:'org_id' || ':role:ACCOUNTANT')::uuid END,             :'org_id','ACCOUNTANT',             'Accountant (L1)',                          true, 99, 'organization', :'actor'),
  (CASE WHEN :'org_id'::uuid = '00000000-0000-0000-0000-000000000000'::uuid THEN '5e000000-0000-4000-8000-000000000007'::uuid ELSE md5(:'org_id' || ':role:TAX_TREASURY_OFFICER')::uuid END,   :'org_id','TAX_TREASURY_OFFICER',   'Tax & Treasury Officer (L2)',              true, 99, 'organization', :'actor'),
  (CASE WHEN :'org_id'::uuid = '00000000-0000-0000-0000-000000000000'::uuid THEN '5e000000-0000-4000-8000-000000000008'::uuid ELSE md5(:'org_id' || ':role:PROCUREMENT_MANAGER')::uuid END,    :'org_id','PROCUREMENT_MANAGER',    'Procurement Manager (L3)',                 true, 99, 'organization', :'actor'),
  (CASE WHEN :'org_id'::uuid = '00000000-0000-0000-0000-000000000000'::uuid THEN '5e000000-0000-4000-8000-000000000009'::uuid ELSE md5(:'org_id' || ':role:WAREHOUSE_MANAGER')::uuid END,      :'org_id','WAREHOUSE_MANAGER',      'Warehouse & Logistics Manager (L3)',       true, 99, 'organization', :'actor'),
  (CASE WHEN :'org_id'::uuid = '00000000-0000-0000-0000-000000000000'::uuid THEN '5e000000-0000-4000-8000-000000000010'::uuid ELSE md5(:'org_id' || ':role:SALES_MANAGER')::uuid END,          :'org_id','SALES_MANAGER',          'Sales & CRM Manager (L3)',                 true, 99, 'organization', :'actor'),
  (CASE WHEN :'org_id'::uuid = '00000000-0000-0000-0000-000000000000'::uuid THEN '5e000000-0000-4000-8000-000000000011'::uuid ELSE md5(:'org_id' || ':role:OPERATIONS_MANAGER')::uuid END,     :'org_id','OPERATIONS_MANAGER',     'Operations, Project & Maintenance Mgr (L3)',true, 99, 'organization', :'actor'),
  (CASE WHEN :'org_id'::uuid = '00000000-0000-0000-0000-000000000000'::uuid THEN '5e000000-0000-4000-8000-000000000012'::uuid ELSE md5(:'org_id' || ':role:HR_MANAGER')::uuid END,             :'org_id','HR_MANAGER',             'HR & Payroll Manager (L3)',                true, 99, 'organization', :'actor'),
  (CASE WHEN :'org_id'::uuid = '00000000-0000-0000-0000-000000000000'::uuid THEN '5e000000-0000-4000-8000-000000000013'::uuid ELSE md5(:'org_id' || ':role:AUDITOR')::uuid END,                :'org_id','AUDITOR',                'Internal Auditor (Read-Only)',             true, 99, 'organization', :'actor'),
  (CASE WHEN :'org_id'::uuid = '00000000-0000-0000-0000-000000000000'::uuid THEN '5e000000-0000-4000-8000-000000000014'::uuid ELSE md5(:'org_id' || ':role:STAFF_OPERATOR')::uuid END,         :'org_id','STAFF_OPERATOR',         'Operational Staff (Legacy)',               true, 99, 'organization', :'actor'),
  (CASE WHEN :'org_id'::uuid = '00000000-0000-0000-0000-000000000000'::uuid THEN '5e000000-0000-4000-8000-000000000015'::uuid ELSE md5(:'org_id' || ':role:VIEWER')::uuid END,                 :'org_id','VIEWER',                 'Business Viewer (Read-Only)',              true, 99, 'organization', :'actor'),
  (CASE WHEN :'org_id'::uuid = '00000000-0000-0000-0000-000000000000'::uuid THEN '5e000000-0000-4000-8000-000000000016'::uuid ELSE md5(:'org_id' || ':role:EXECUTIVE')::uuid END,              :'org_id','EXECUTIVE',              'Executive / Board Approver (L5)',          true, 99, 'organization', :'actor'),
  (CASE WHEN :'org_id'::uuid = '00000000-0000-0000-0000-000000000000'::uuid THEN '5e000000-0000-4000-8000-000000000017'::uuid ELSE md5(:'org_id' || ':role:FINANCE_SUPERVISOR')::uuid END,     :'org_id','FINANCE_SUPERVISOR',     'Finance Supervisor (L2)',                  true, 99, 'organization', :'actor'),
  (CASE WHEN :'org_id'::uuid = '00000000-0000-0000-0000-000000000000'::uuid THEN '5e000000-0000-4000-8000-000000000018'::uuid ELSE md5(:'org_id' || ':role:FINANCE_STAFF')::uuid END,          :'org_id','FINANCE_STAFF',          'Finance & Accounting Staff (L1)',          true, 99, 'organization', :'actor'),
  (CASE WHEN :'org_id'::uuid = '00000000-0000-0000-0000-000000000000'::uuid THEN '5e000000-0000-4000-8000-000000000019'::uuid ELSE md5(:'org_id' || ':role:PROCUREMENT_SUPERVISOR')::uuid END, :'org_id','PROCUREMENT_SUPERVISOR', 'Procurement Supervisor (L2)',              true, 99, 'organization', :'actor'),
  (CASE WHEN :'org_id'::uuid = '00000000-0000-0000-0000-000000000000'::uuid THEN '5e000000-0000-4000-8000-000000000020'::uuid ELSE md5(:'org_id' || ':role:PROCUREMENT_STAFF')::uuid END,      :'org_id','PROCUREMENT_STAFF',      'Procurement Staff (L1)',                   true, 99, 'organization', :'actor'),
  (CASE WHEN :'org_id'::uuid = '00000000-0000-0000-0000-000000000000'::uuid THEN '5e000000-0000-4000-8000-000000000021'::uuid ELSE md5(:'org_id' || ':role:WAREHOUSE_SUPERVISOR')::uuid END,   :'org_id','WAREHOUSE_SUPERVISOR',   'Warehouse & Logistics Supervisor (L2)',    true, 99, 'organization', :'actor'),
  (CASE WHEN :'org_id'::uuid = '00000000-0000-0000-0000-000000000000'::uuid THEN '5e000000-0000-4000-8000-000000000022'::uuid ELSE md5(:'org_id' || ':role:WAREHOUSE_STAFF')::uuid END,        :'org_id','WAREHOUSE_STAFF',        'Warehouse & Logistics Staff (L1)',         true, 99, 'organization', :'actor'),
  (CASE WHEN :'org_id'::uuid = '00000000-0000-0000-0000-000000000000'::uuid THEN '5e000000-0000-4000-8000-000000000023'::uuid ELSE md5(:'org_id' || ':role:SALES_SUPERVISOR')::uuid END,       :'org_id','SALES_SUPERVISOR',       'Sales & CRM Supervisor (L2)',              true, 99, 'organization', :'actor'),
  (CASE WHEN :'org_id'::uuid = '00000000-0000-0000-0000-000000000000'::uuid THEN '5e000000-0000-4000-8000-000000000024'::uuid ELSE md5(:'org_id' || ':role:SALES_STAFF')::uuid END,            :'org_id','SALES_STAFF',            'Sales & CRM Staff (L1)',                   true, 99, 'organization', :'actor'),
  (CASE WHEN :'org_id'::uuid = '00000000-0000-0000-0000-000000000000'::uuid THEN '5e000000-0000-4000-8000-000000000025'::uuid ELSE md5(:'org_id' || ':role:OPERATIONS_SUPERVISOR')::uuid END,  :'org_id','OPERATIONS_SUPERVISOR',  'Operations & Maintenance Supervisor (L2)', true, 99, 'organization', :'actor'),
  (CASE WHEN :'org_id'::uuid = '00000000-0000-0000-0000-000000000000'::uuid THEN '5e000000-0000-4000-8000-000000000026'::uuid ELSE md5(:'org_id' || ':role:OPERATIONS_STAFF')::uuid END,       :'org_id','OPERATIONS_STAFF',       'Operations & Project Staff (L1)',          true, 99, 'organization', :'actor'),
  (CASE WHEN :'org_id'::uuid = '00000000-0000-0000-0000-000000000000'::uuid THEN '5e000000-0000-4000-8000-000000000027'::uuid ELSE md5(:'org_id' || ':role:HR_SUPERVISOR')::uuid END,          :'org_id','HR_SUPERVISOR',          'HR Supervisor (L2)',                       true, 99, 'organization', :'actor'),
  (CASE WHEN :'org_id'::uuid = '00000000-0000-0000-0000-000000000000'::uuid THEN '5e000000-0000-4000-8000-000000000028'::uuid ELSE md5(:'org_id' || ':role:HR_STAFF')::uuid END,               :'org_id','HR_STAFF',               'HR Staff (L1, Non-Payroll)',               true, 99, 'organization', :'actor')
ON CONFLICT (organization_id, code) DO UPDATE
  SET admin_tier = EXCLUDED.admin_tier,
      default_scope_type = EXCLUDED.default_scope_type,
      name = EXCLUDED.name;

-- Re-sync system role grants cleanly so tightening SoD revokes stale over-privileged mappings on re-seed.
DELETE FROM sec.role_permission rp
USING sec.role r
WHERE rp.role_id = r.id
  AND r.organization_id = :'org_id'
  AND r.is_system = true;

-- SYSTEM_ADMIN (Tier 0): platform & governance setup only (SoD: no transactional money/ops approvals)
INSERT INTO sec.role_permission (organization_id, role_id, permission_id, created_by)
SELECT :'org_id', r.id, p.id, :'actor'
FROM sec.role r JOIN sec.permission p ON p.organization_id = r.organization_id
  AND (
    (p.module IN ('org','user','security','localization','masterdata','workflow','coa','currency','dimension') AND p.action IN ('create','read','update','write'))
    OR (p.module IN ('audit','reporting') AND p.action = 'read')
  )
WHERE r.organization_id = :'org_id' AND r.code = 'SYSTEM_ADMIN'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- HOLDING_ADMIN (Tier 1): group governance + consolidation setup (no transactional approvals)
INSERT INTO sec.role_permission (organization_id, role_id, permission_id, created_by)
SELECT :'org_id', r.id, p.id, :'actor'
FROM sec.role r JOIN sec.permission p ON p.organization_id = r.organization_id
  AND (
    (p.module IN ('org','user','security','localization','masterdata','workflow','coa','currency','dimension','consolidation') AND p.action IN ('create','read','update','write'))
    OR (p.module IN ('audit','reporting') AND p.action = 'read')
  )
WHERE r.organization_id = :'org_id' AND r.code = 'HOLDING_ADMIN'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- SUBSIDIARY_ADMIN (Tier 2): local company governance, excluding consolidation & money approvals
INSERT INTO sec.role_permission (organization_id, role_id, permission_id, created_by)
SELECT :'org_id', r.id, p.id, :'actor'
FROM sec.role r JOIN sec.permission p ON p.organization_id = r.organization_id
  AND (
    (p.module IN ('org','user','security','masterdata','workflow','dimension') AND p.action IN ('create','read','update','write'))
    OR (p.module IN ('audit','localization','reporting') AND p.action = 'read')
  )
WHERE r.organization_id = :'org_id' AND r.code = 'SUBSIDIARY_ADMIN'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- BRANCH_ADMIN (Tier 3): local user & operational asset setup; no RBAC, org-tree, finance, or consolidation write
INSERT INTO sec.role_permission (organization_id, role_id, permission_id, created_by)
SELECT :'org_id', r.id, p.id, :'actor'
FROM sec.role r JOIN sec.permission p ON p.organization_id = r.organization_id
  AND (
    (p.module IN ('user','masterdata','asset') AND p.action IN ('create','read','update','write'))
    OR (p.module IN ('org','audit','workflow','dimension','localization','reporting') AND p.action = 'read')
  )
WHERE r.organization_id = :'org_id' AND r.code = 'BRANCH_ADMIN'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- Default role_scope entries for tiered admin roles
INSERT INTO sec.role_scope (organization_id, role_id, scope_type, created_by)
SELECT :'org_id', r.id, r.default_scope_type, :'actor'
FROM sec.role r
WHERE r.organization_id = :'org_id'
  AND r.code IN ('SYSTEM_ADMIN','HOLDING_ADMIN','SUBSIDIARY_ADMIN','BRANCH_ADMIN')
  AND NOT EXISTS (
    SELECT 1 FROM sec.role_scope rs
    WHERE rs.role_id = r.id AND rs.scope_type = r.default_scope_type AND rs.deleted_at IS NULL
  );

-- EXECUTIVE (L5): read-only business/BI + strategic approval (no daily data entry or Portal Admin)
INSERT INTO sec.role_permission (organization_id, role_id, permission_id, created_by)
SELECT :'org_id', r.id, p.id, :'actor'
FROM sec.role r JOIN sec.permission p ON p.organization_id = r.organization_id
  AND (
    (p.module NOT IN ('user','security','audit','localization') AND p.action = 'read')
    OR (p.module IN ('workflow','gl','ap','ar','tax','treasury','budget','financialclose','consolidation','procurement','payroll','project') AND p.action = 'approve')
  )
WHERE r.organization_id = :'org_id' AND r.code = 'EXECUTIVE'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- AUDITOR -> 100% read-only across all 30 modules
INSERT INTO sec.role_permission (organization_id, role_id, permission_id, created_by)
SELECT :'org_id', r.id, p.id, :'actor'
FROM sec.role r JOIN sec.permission p ON p.organization_id = r.organization_id AND p.action = 'read'
WHERE r.organization_id = :'org_id' AND r.code = 'AUDITOR'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- VIEWER -> business read-only (no Admin Portal, Audit, Security, User, or Payroll PII)
INSERT INTO sec.role_permission (organization_id, role_id, permission_id, created_by)
SELECT :'org_id', r.id, p.id, :'actor'
FROM sec.role r JOIN sec.permission p ON p.organization_id = r.organization_id AND p.action = 'read'
WHERE r.organization_id = :'org_id'
  AND r.code = 'VIEWER'
  AND p.module IN ('gl','ap','ar','coa','currency','dimension','budget','inventory','procurement','sales','manufacturing','project','asset','maintenance','crm','masterdata','reporting','org')
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- FINANCE_MANAGER (L3)
INSERT INTO sec.role_permission (organization_id, role_id, permission_id, created_by)
SELECT :'org_id', r.id, p.id, :'actor'
FROM sec.role r JOIN sec.permission p ON p.organization_id = r.organization_id
  AND (
    (p.module IN ('gl','coa','ap','ar','tax','treasury','currency','dimension','fixedasset','budget','financialclose','consolidation','workflow','masterdata','payroll') AND p.action IN ('create','read','update','write','approve'))
    OR (p.module = 'procurement' AND p.action IN ('read','approve'))
    OR (p.module IN ('reporting','org','inventory','sales','manufacturing','localization','project','asset','maintenance','crm') AND p.action = 'read')
  )
WHERE r.organization_id = :'org_id' AND r.code = 'FINANCE_MANAGER'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- FINANCE_SUPERVISOR (L2)
INSERT INTO sec.role_permission (organization_id, role_id, permission_id, created_by)
SELECT :'org_id', r.id, p.id, :'actor'
FROM sec.role r JOIN sec.permission p ON p.organization_id = r.organization_id
  AND (
    (p.module IN ('gl','ap','ar','tax','treasury','fixedasset','financialclose') AND p.action IN ('create','read','update','write'))
    OR (p.module = 'workflow' AND p.action IN ('read','write','approve'))
    OR (p.module IN ('coa','currency','dimension','budget','reporting','procurement','sales','inventory','masterdata','org') AND p.action = 'read')
  )
WHERE r.organization_id = :'org_id' AND r.code = 'FINANCE_SUPERVISOR'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- ACCOUNTANT & FINANCE_STAFF (L1)
INSERT INTO sec.role_permission (organization_id, role_id, permission_id, created_by)
SELECT :'org_id', r.id, p.id, :'actor'
FROM sec.role r JOIN sec.permission p ON p.organization_id = r.organization_id
  AND (
    (p.module IN ('gl','ap','ar','tax','fixedasset') AND p.action IN ('create','read','update','write'))
    OR (p.module = 'workflow' AND p.action IN ('read','write'))
    OR (p.module IN ('coa','currency','treasury','dimension','budget','financialclose','reporting','inventory','procurement','sales','manufacturing','masterdata','org') AND p.action = 'read')
  )
WHERE r.organization_id = :'org_id' AND r.code IN ('ACCOUNTANT','FINANCE_STAFF')
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- TAX_TREASURY_OFFICER (L2 specialist; no self-approve)
INSERT INTO sec.role_permission (organization_id, role_id, permission_id, created_by)
SELECT :'org_id', r.id, p.id, :'actor'
FROM sec.role r JOIN sec.permission p ON p.organization_id = r.organization_id
  AND (
    (p.module IN ('tax','treasury','currency') AND p.action IN ('create','read','update','write'))
    OR (p.module = 'workflow' AND p.action IN ('read','write'))
    OR (p.module IN ('ap','ar','gl','coa','reporting','org') AND p.action = 'read')
  )
WHERE r.organization_id = :'org_id' AND r.code = 'TAX_TREASURY_OFFICER'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- PROCUREMENT_MANAGER (L3; SoD: inventory & AP read-only)
INSERT INTO sec.role_permission (organization_id, role_id, permission_id, created_by)
SELECT :'org_id', r.id, p.id, :'actor'
FROM sec.role r JOIN sec.permission p ON p.organization_id = r.organization_id
  AND (
    (p.module IN ('procurement','workflow') AND p.action IN ('create','read','update','write','approve'))
    OR (p.module = 'masterdata' AND p.action IN ('read','write'))
    OR (p.module IN ('inventory','ap','budget','asset','reporting','org') AND p.action = 'read')
  )
WHERE r.organization_id = :'org_id' AND r.code = 'PROCUREMENT_MANAGER'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- PROCUREMENT_SUPERVISOR (L2)
INSERT INTO sec.role_permission (organization_id, role_id, permission_id, created_by)
SELECT :'org_id', r.id, p.id, :'actor'
FROM sec.role r JOIN sec.permission p ON p.organization_id = r.organization_id
  AND (
    (p.module = 'procurement' AND p.action IN ('create','read','update','write'))
    OR (p.module = 'workflow' AND p.action IN ('read','write','approve'))
    OR (p.module IN ('inventory','ap','budget','masterdata','org') AND p.action = 'read')
  )
WHERE r.organization_id = :'org_id' AND r.code = 'PROCUREMENT_SUPERVISOR'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- PROCUREMENT_STAFF (L1)
INSERT INTO sec.role_permission (organization_id, role_id, permission_id, created_by)
SELECT :'org_id', r.id, p.id, :'actor'
FROM sec.role r JOIN sec.permission p ON p.organization_id = r.organization_id
  AND (
    (p.module = 'procurement' AND p.action IN ('create','read','update','write'))
    OR (p.module = 'workflow' AND p.action IN ('read','write'))
    OR (p.module IN ('inventory','budget','masterdata','org') AND p.action = 'read')
  )
WHERE r.organization_id = :'org_id' AND r.code = 'PROCUREMENT_STAFF'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- WAREHOUSE_MANAGER (L3) & WAREHOUSE_SUPERVISOR (L2)
INSERT INTO sec.role_permission (organization_id, role_id, permission_id, created_by)
SELECT :'org_id', r.id, p.id, :'actor'
FROM sec.role r JOIN sec.permission p ON p.organization_id = r.organization_id
  AND (
    (p.module IN ('inventory','asset') AND p.action IN ('create','read','update','write'))
    OR (p.module = 'workflow' AND p.action IN ('read','write','approve'))
    OR (p.module IN ('procurement','sales','maintenance','masterdata','org') AND p.action = 'read')
    OR (r.code = 'WAREHOUSE_MANAGER' AND p.module = 'reporting' AND p.action = 'read')
  )
WHERE r.organization_id = :'org_id' AND r.code IN ('WAREHOUSE_MANAGER','WAREHOUSE_SUPERVISOR')
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- WAREHOUSE_STAFF (L1)
INSERT INTO sec.role_permission (organization_id, role_id, permission_id, created_by)
SELECT :'org_id', r.id, p.id, :'actor'
FROM sec.role r JOIN sec.permission p ON p.organization_id = r.organization_id
  AND (
    (p.module = 'inventory' AND p.action IN ('create','read','update','write'))
    OR (p.module IN ('asset','procurement','sales','masterdata','workflow','org') AND p.action = 'read')
  )
WHERE r.organization_id = :'org_id' AND r.code = 'WAREHOUSE_STAFF'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- SALES_MANAGER (L3) & SALES_SUPERVISOR (L2) (SoD: AR read-only)
INSERT INTO sec.role_permission (organization_id, role_id, permission_id, created_by)
SELECT :'org_id', r.id, p.id, :'actor'
FROM sec.role r JOIN sec.permission p ON p.organization_id = r.organization_id
  AND (
    (p.module IN ('sales','crm') AND p.action IN ('create','read','update','write'))
    OR (p.module = 'workflow' AND p.action IN ('read','write','approve'))
    OR (r.code = 'SALES_MANAGER' AND p.module = 'masterdata' AND p.action IN ('read','write'))
    OR (r.code = 'SALES_SUPERVISOR' AND p.module = 'masterdata' AND p.action = 'read')
    OR (p.module IN ('ar','inventory','org') AND p.action = 'read')
    OR (r.code = 'SALES_MANAGER' AND p.module IN ('project','reporting') AND p.action = 'read')
  )
WHERE r.organization_id = :'org_id' AND r.code IN ('SALES_MANAGER','SALES_SUPERVISOR')
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- SALES_STAFF (L1)
INSERT INTO sec.role_permission (organization_id, role_id, permission_id, created_by)
SELECT :'org_id', r.id, p.id, :'actor'
FROM sec.role r JOIN sec.permission p ON p.organization_id = r.organization_id
  AND (
    (p.module IN ('sales','crm') AND p.action IN ('create','read','update','write'))
    OR (p.module = 'workflow' AND p.action IN ('read','write'))
    OR (p.module IN ('ar','inventory','masterdata','org') AND p.action = 'read')
  )
WHERE r.organization_id = :'org_id' AND r.code = 'SALES_STAFF'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- OPERATIONS_MANAGER (L3)
INSERT INTO sec.role_permission (organization_id, role_id, permission_id, created_by)
SELECT :'org_id', r.id, p.id, :'actor'
FROM sec.role r JOIN sec.permission p ON p.organization_id = r.organization_id
  AND (
    (p.module IN ('manufacturing','asset','maintenance') AND p.action IN ('create','read','update','write'))
    OR (p.module IN ('project','workflow') AND p.action IN ('create','read','update','write','approve'))
    OR (p.module IN ('inventory','procurement','dimension','budget','masterdata','reporting','org') AND p.action = 'read')
  )
WHERE r.organization_id = :'org_id' AND r.code = 'OPERATIONS_MANAGER'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- OPERATIONS_SUPERVISOR (L2)
INSERT INTO sec.role_permission (organization_id, role_id, permission_id, created_by)
SELECT :'org_id', r.id, p.id, :'actor'
FROM sec.role r JOIN sec.permission p ON p.organization_id = r.organization_id
  AND (
    (p.module IN ('manufacturing','project','maintenance') AND p.action IN ('create','read','update','write'))
    OR (p.module = 'workflow' AND p.action IN ('read','write','approve'))
    OR (p.module IN ('inventory','asset','procurement','masterdata','org') AND p.action = 'read')
  )
WHERE r.organization_id = :'org_id' AND r.code = 'OPERATIONS_SUPERVISOR'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- OPERATIONS_STAFF (L1)
INSERT INTO sec.role_permission (organization_id, role_id, permission_id, created_by)
SELECT :'org_id', r.id, p.id, :'actor'
FROM sec.role r JOIN sec.permission p ON p.organization_id = r.organization_id
  AND (
    (p.module IN ('manufacturing','project','maintenance') AND p.action IN ('create','read','update','write'))
    OR (p.module IN ('inventory','asset','masterdata','workflow','org') AND p.action = 'read')
  )
WHERE r.organization_id = :'org_id' AND r.code = 'OPERATIONS_STAFF'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- HR_MANAGER (L3)
INSERT INTO sec.role_permission (organization_id, role_id, permission_id, created_by)
SELECT :'org_id', r.id, p.id, :'actor'
FROM sec.role r JOIN sec.permission p ON p.organization_id = r.organization_id
  AND (
    (p.module = 'hr' AND p.action IN ('create','read','update','write'))
    OR (p.module IN ('payroll','workflow') AND p.action IN ('create','read','update','write','approve'))
    OR (p.module IN ('reporting','org','user') AND p.action = 'read')
  )
WHERE r.organization_id = :'org_id' AND r.code = 'HR_MANAGER'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- HR_SUPERVISOR (L2; payroll read-only)
INSERT INTO sec.role_permission (organization_id, role_id, permission_id, created_by)
SELECT :'org_id', r.id, p.id, :'actor'
FROM sec.role r JOIN sec.permission p ON p.organization_id = r.organization_id
  AND (
    (p.module = 'hr' AND p.action IN ('create','read','update','write'))
    OR (p.module = 'workflow' AND p.action IN ('read','write','approve'))
    OR (p.module IN ('payroll','org') AND p.action = 'read')
  )
WHERE r.organization_id = :'org_id' AND r.code = 'HR_SUPERVISOR'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- HR_STAFF (L1; zero payroll access)
INSERT INTO sec.role_permission (organization_id, role_id, permission_id, created_by)
SELECT :'org_id', r.id, p.id, :'actor'
FROM sec.role r JOIN sec.permission p ON p.organization_id = r.organization_id
  AND (
    (p.module = 'hr' AND p.action IN ('create','read','update','write'))
    OR (p.module = 'workflow' AND p.action IN ('read','write'))
    OR (p.module = 'org' AND p.action = 'read')
  )
WHERE r.organization_id = :'org_id' AND r.code = 'HR_STAFF'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- STAFF_OPERATOR (legacy minimal operational draft maker)
INSERT INTO sec.role_permission (organization_id, role_id, permission_id, created_by)
SELECT :'org_id', r.id, p.id, :'actor'
FROM sec.role r JOIN sec.permission p ON p.organization_id = r.organization_id
  AND (
    (p.module IN ('inventory','maintenance') AND p.action IN ('create','read','update','write'))
    OR (p.module IN ('asset','masterdata','workflow','org') AND p.action = 'read')
  )
WHERE r.organization_id = :'org_id' AND r.code = 'STAFF_OPERATOR'
ON CONFLICT (role_id, permission_id) DO NOTHING;
