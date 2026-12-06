import { Button } from '../../components/ui/Button';
import { EmptyState } from '../../components/ui/EmptyState';
import { ErrorState } from '../../components/ui/ErrorState';
import { Input } from '../../components/ui/Input';
import { Switch } from '../../components/ui/Switch';
import type { SecurityPermission, SecurityRole } from './admin-api';

type ModuleAccessMode = 'none' | 'view' | 'full' | 'custom';

function getModuleAccessMode(
  perms: SecurityPermission[],
  grantedSet: Set<string>,
): ModuleAccessMode {
  const granted = perms.filter((p) => grantedSet.has(p.id));
  if (granted.length === 0) return 'none';
  if (granted.length === perms.length) return 'full';
  const readPerms = perms.filter((p) => p.action.toLowerCase() === 'read');
  if (
    readPerms.length > 0 &&
    granted.length === readPerms.length &&
    granted.every((p) => p.action.toLowerCase() === 'read')
  ) {
    return 'view';
  }
  return 'custom';
}

interface PermissionMatrixTabProps {
  isId: boolean;
  canWrite: boolean;
  callerTier: number;
  activeRole: SecurityRole | null;
  moduleFilter: string;
  onModuleFilterChange: (value: string) => void;
  permissionsByModule: Array<[string, SecurityPermission[]]>;
  grantedSet: Set<string>;
  hasError: boolean;
  error: unknown;
  onRetry: () => void;
  isBusy: boolean;
  rolePermsLoading: boolean;
  onApplyModuleMode: (
    modName: string,
    perms: SecurityPermission[],
    mode: 'none' | 'view' | 'full',
  ) => void;
  onTogglePermission: (perm: SecurityPermission, currentlyGranted: boolean) => void;
}

export function PermissionMatrixTab({
  isId,
  canWrite,
  callerTier,
  activeRole,
  moduleFilter,
  onModuleFilterChange,
  permissionsByModule,
  grantedSet,
  hasError,
  error,
  onRetry,
  isBusy,
  rolePermsLoading,
  onApplyModuleMode,
  onTogglePermission,
}: PermissionMatrixTabProps) {
  return (
    <div className="space-y-4 lg:col-span-8">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 className="text-base font-semibold text-[var(--text-primary)]">
            {activeRole ? `${activeRole.code} — ${activeRole.name}` : 'Select a role'}
          </h2>
          <p className="text-xs text-[var(--text-muted)]">
            {isId
              ? 'Pilih preset per modul (Tidak Ada / Lihat Saja / Akses Penuh) atau atur izin detail di bawah.'
              : 'Pick a per-module preset (No Access / View Only / Full Access) or toggle individual permissions below.'}
          </p>
        </div>
        <div className="w-52">
          <Input
            value={moduleFilter}
            onChange={(e) => onModuleFilterChange(e.target.value)}
            placeholder="Filter module (e.g. hr)..."
          />
        </div>
      </div>

      {activeRole?.isSystem && canWrite && (
        <div
          role="status"
          className="rounded-xl border border-amber-500/30 bg-amber-500/10 px-4 py-2.5 text-xs text-amber-800 dark:text-amber-300"
        >
          {isId
            ? 'Peran sistem terkunci di server. Klik "New Role" untuk membuat peran kustom, lalu atur akses tiap modul (Lihat Saja / Akses Penuh) dan tugaskan ke user.'
            : 'System roles are locked on the server. Click "New Role" to create a custom role, assign per-module View Only or Full Access, then bind it to users.'}
        </div>
      )}

      {hasError ? (
        <ErrorState error={error} onRetry={onRetry} />
      ) : permissionsByModule.length === 0 ? (
        <EmptyState title="No permissions found for matrix" />
      ) : (
        <div className="space-y-4">
          {permissionsByModule.map(([modName, perms]) => {
            const mode = getModuleAccessMode(perms, grantedSet);
            const isRestrictedCons = modName === 'consolidation' && callerTier >= 2;
            const presetDisabled =
              !canWrite ||
              Boolean(activeRole?.isSystem) ||
              isRestrictedCons ||
              rolePermsLoading ||
              isBusy;
            return (
              <div
                key={modName}
                className="rounded-xl border border-[var(--border-subtle)] bg-[var(--surface-card)] p-4"
              >
                <div className="mb-3 flex flex-wrap items-center justify-between gap-2 border-b border-[var(--border-subtle)] pb-2.5">
                  <div className="flex items-center gap-2">
                    <span className="text-xs font-semibold text-[var(--text-primary)]">
                      Module: <span className="font-mono">{modName}</span>
                    </span>
                    <span className="text-xs text-[var(--text-muted)]">
                      {perms.filter((p) => grantedSet.has(p.id)).length} / {perms.length}
                    </span>
                    {mode === 'custom' && (
                      <span className="rounded bg-sky-500/15 px-1.5 py-0.5 text-[10px] font-semibold text-sky-700 dark:text-sky-300">
                        Custom
                      </span>
                    )}
                  </div>
                  <div
                    role="group"
                    aria-label={`Access level for ${modName}`}
                    className="inline-flex items-center gap-1"
                  >
                    <Button
                      size="xs"
                      variant={mode === 'none' ? 'primary' : 'outline'}
                      disabled={presetDisabled}
                      onClick={() => onApplyModuleMode(modName, perms, 'none')}
                    >
                      {isId ? 'Tidak Ada' : 'No Access'}
                    </Button>
                    <Button
                      size="xs"
                      variant={mode === 'view' ? 'primary' : 'outline'}
                      disabled={presetDisabled}
                      onClick={() => onApplyModuleMode(modName, perms, 'view')}
                    >
                      {isId ? 'Lihat Saja' : 'View Only'}
                    </Button>
                    <Button
                      size="xs"
                      variant={mode === 'full' ? 'primary' : 'outline'}
                      disabled={presetDisabled}
                      onClick={() => onApplyModuleMode(modName, perms, 'full')}
                    >
                      {isId ? 'Akses Penuh' : 'Full Access'}
                    </Button>
                  </div>
                </div>

                <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
                  {perms.map((perm) => {
                    const isGranted = grantedSet.has(perm.id);
                    return (
                      <div
                        key={perm.id}
                        className="flex items-center justify-between rounded-lg border border-[var(--border-subtle)] bg-[var(--surface-subtle)] px-3 py-2 text-sm"
                      >
                        <div>
                          <div className="font-mono text-xs font-semibold text-[var(--text-primary)]">
                            {perm.code}
                          </div>
                          <div className="text-[11px] text-[var(--text-muted)]">
                            action: {perm.action}
                          </div>
                        </div>
                        <Switch
                          checked={isGranted}
                          disabled={!canWrite || isRestrictedCons || isBusy}
                          label={`Toggle ${perm.code}`}
                          onCheckedChange={() => onTogglePermission(perm, isGranted)}
                        />
                      </div>
                    );
                  })}
                </div>
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}
