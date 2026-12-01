// --- Human Capital & Payroll (SVC-012, SVC-013) ---

export interface Employee {
  id: string;
  organizationId: string;
  employeeNo: string;
  fullName: string;
  email?: string;
  departmentName?: string;
  positionTitle?: string;
  employmentType: 'PERMANENT' | 'CONTRACT' | 'PROBATION' | string;
  hireDate: string;
  baseSalary?: string;
  currencyCode?: string;
  status: 'ACTIVE' | 'ON_LEAVE' | 'TERMINATED' | string;
  rowVersion?: number;
}

export interface PayrollRun {
  id: string;
  organizationId: string;
  runCode: string;
  periodStart: string;
  periodEnd: string;
  paymentDate: string;
  currencyCode: string;
  employeeCount: number;
  grossTotal: string;
  deductionsTotal: string;
  netTotal: string;
  status: 'DRAFT' | 'CALCULATED' | 'APPROVED' | 'PAID' | string;
  rowVersion?: number;
}
