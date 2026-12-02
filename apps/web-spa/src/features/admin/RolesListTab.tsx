import { Lock, Trash2 } from 'lucide-react';
import { Button } from '../../components/ui/Button';
import type { SecurityRole } from './admin-api';

interface RolesListTabProps {
  roles: SecurityRole[];
  effectiveRoleId: string | null;
  canWrite: boolean;
  deletePending: boolean;
  onSelectRole: (roleId: string) => void;
  onEditRole: (role: SecurityRole) => void;
  onDeleteRole: (role: SecurityRole) => void;
}

export function RolesListTab({
  roles,
  effectiveRoleId,
  canWrite,
  deletePending,
  onSelectRole,
  onEditRole,
  onDeleteRole,
}: RolesListTabProps) {
  return (
    <div className="space-y-2 lg:col-span-4">
      {roles.map((role) => {
        const selected = role.id === effectiveRoleId;
        return (
          <div
            key={role.id}
            onClick={() => onSelectRole(role.id)}
            role="button"
            tabIndex={0}
            onKeyDown={(e) => {
              if (e.key === 'Enter' || e.key === ' ') onSelectRole(role.id);
            }}
            className={`flex cursor-pointer items-center justify-between rounded-xl border p-3 text-sm transition ${
              selected
                ? 'border-brand-500 bg-brand-500/10'
                : 'border-[var(--border-subtle)] bg-[var(--surface-card)] hover:bg-[var(--surface-subtle)]'
            }`}
          >
            <div>
              <div className="flex items-center gap-1.5 font-mono text-xs font-semibold text-[var(--text-primary)]">
                {role.code}
                {role.isSystem && (
                  <span
                    title="System Role Locked"
                    className="inline-flex items-center gap-0.5 rounded bg-slate-500/15 px-1.5 py-0.5 text-[10px] text-slate-600 dark:text-slate-300"
                  >
                    <Lock className="h-2.5 w-2.5" />
                    SYSTEM
                  </span>
                )}
              </div>
              <div className="text-xs text-[var(--text-secondary)]">{role.name}</div>
            </div>

            {canWrite && (
              <div className="flex items-center gap-1" onClick={(e) => e.stopPropagation()}>
                <Button size="sm" variant="ghost" onClick={() => onEditRole(role)}>
                  Edit
                </Button>
                {!role.isSystem && (
                  <Button
                    size="sm"
                    variant="ghost"
                    aria-label={`Delete role ${role.code}`}
                    onClick={() => onDeleteRole(role)}
                    disabled={deletePending}
                  >
                    <Trash2 className="h-3.5 w-3.5 text-rose-600" />
                  </Button>
                )}
              </div>
            )}
          </div>
        );
      })}
    </div>
  );
}
