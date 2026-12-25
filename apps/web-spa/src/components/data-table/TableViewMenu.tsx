import * as React from 'react';
import { ChevronDown, Save, SlidersHorizontal, Trash2 } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button } from '../ui/Button';
import { Input } from '../ui/Input';
import type { TableSortState } from './VirtualizedTable';
import {
  createTableVariant,
  deleteTableVariant,
  listTableVariants,
  updateTableVariant,
  type TableVariant,
} from '../../lib/table-variants-api';

export interface TableViewColumn {
  key: string;
  header: string;
}

export interface TableViewMenuProps {
  tableKey: string;
  columns: TableViewColumn[];
  visibleKeys: string[] | null;
  onVisibleKeysChange: (keys: string[] | null) => void;
  sort?: TableSortState | null;
  onSortChange?: (sort: TableSortState) => void;
  filters: Record<string, unknown>;
  onApplyFilters?: (filters: Record<string, unknown>) => void;
}

export function TableViewMenu({
  tableKey,
  columns,
  visibleKeys,
  onVisibleKeysChange,
  sort,
  onSortChange,
  filters,
  onApplyFilters,
}: TableViewMenuProps) {
  const { t } = useTranslation();
  const panelId = React.useId();
  const rootRef = React.useRef<HTMLDivElement>(null);
  const autoAppliedRef = React.useRef<string | null>(null);
  const callbacksRef = React.useRef({ onSortChange, onApplyFilters, onVisibleKeysChange });
  callbacksRef.current = { onSortChange, onApplyFilters, onVisibleKeysChange };
  const columnsRef = React.useRef(columns);
  columnsRef.current = columns;

  const [open, setOpen] = React.useState(false);
  const [views, setViews] = React.useState<TableVariant[]>([]);
  const [loading, setLoading] = React.useState(false);
  const [loadError, setLoadError] = React.useState(false);
  const [reloadToken, setReloadToken] = React.useState(0);
  const [selectedId, setSelectedId] = React.useState<string | null>(null);
  const [name, setName] = React.useState('');
  const [isDefault, setIsDefault] = React.useState(false);
  const [saving, setSaving] = React.useState(false);
  const [deletingId, setDeletingId] = React.useState<string | null>(null);
  const [notice, setNotice] = React.useState<string | null>(null);

  const visibleSet = React.useMemo(
    () => new Set(visibleKeys ?? columns.map((c) => c.key)),
    [visibleKeys, columns]
  );
  const visibleCount = columns.filter((c) => visibleSet.has(c.key)).length;

  const applyView = React.useCallback((view: TableVariant) => {
    const cols = columnsRef.current;
    const known = new Set(cols.map((c) => c.key));
    const savedKeys = view.columns.filter((key) => known.has(key));
    callbacksRef.current.onVisibleKeysChange(
      savedKeys.length > 0 && savedKeys.length < cols.length ? savedKeys : null
    );
    const firstSort = view.sort?.[0];
    if (firstSort && callbacksRef.current.onSortChange) {
      callbacksRef.current.onSortChange({ key: firstSort.key, direction: firstSort.direction });
    }
    if (callbacksRef.current.onApplyFilters) {
      callbacksRef.current.onApplyFilters(view.filters ?? {});
    }
    setSelectedId(view.id);
    setName(view.name);
    setIsDefault(view.isDefault);
  }, []);

  React.useEffect(() => {
    setOpen(false);
    setViews([]);
    setSelectedId(null);
    setName('');
    setIsDefault(false);
    setNotice(null);
    setLoadError(false);
    autoAppliedRef.current = null;
  }, [tableKey]);

  React.useEffect(() => {
    const controller = new AbortController();
    setLoading(true);
    setLoadError(false);
    void listTableVariants(tableKey, controller.signal)
      .then((rows) => {
        setViews(rows);
        setLoading(false);
        if (autoAppliedRef.current !== tableKey) {
          autoAppliedRef.current = tableKey;
          const preferred = rows.find((v) => v.isDefault) ?? null;
          if (preferred) applyView(preferred);
        }
      })
      .catch((err) => {
        if (controller.signal.aborted) return;
        setLoading(false);
        setLoadError(true);
        setViews([]);
        void err;
      });
    return () => controller.abort();
  }, [tableKey, reloadToken, applyView]);

  React.useEffect(() => {
    if (!open) return;
    const onPointerDown = (e: MouseEvent) => {
      if (!rootRef.current?.contains(e.target as Node)) setOpen(false);
    };
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setOpen(false);
    };
    document.addEventListener('mousedown', onPointerDown);
    document.addEventListener('keydown', onKeyDown);
    return () => {
      document.removeEventListener('mousedown', onPointerDown);
      document.removeEventListener('keydown', onKeyDown);
    };
  }, [open]);

  const matchingView =
    views.find((v) => v.name.toLowerCase() === name.trim().toLowerCase()) ?? null;

  const toggleColumn = (key: string, checked: boolean) => {
    const next = new Set(visibleSet);
    if (checked) next.add(key);
    else if (visibleCount > 1) next.delete(key);
    const nextKeys = columns.map((c) => c.key).filter((k) => next.has(k));
    onVisibleKeysChange(nextKeys.length === columns.length ? null : nextKeys);
  };

  const handleSave = async () => {
    const trimmed = name.trim();
    if (!trimmed) {
      setNotice(t('table.views.nameRequired'));
      return;
    }
    setSaving(true);
    setNotice(null);
    const input = {
      tableKey,
      name: trimmed,
      filters,
      columns: visibleKeys ?? columns.map((c) => c.key),
      sort: sort ? [sort] : [],
      isDefault,
    };
    try {
      const existing =
        views.find((v) => v.name.toLowerCase() === trimmed.toLowerCase()) ?? null;
      const saved = existing
        ? await updateTableVariant(existing.id, existing.rowVersion, input)
        : await createTableVariant(input);
      setViews((prev) => {
        const rest = prev.filter((v) => v.id !== saved.id);
        if (saved.isDefault) {
          return [
            ...rest.map((v) =>
              v.isDefault
                ? { ...v, isDefault: false, rowVersion: v.rowVersion + 1 }
                : v
            ),
            saved,
          ];
        }
        return [...rest, saved];
      });
      setSelectedId(saved.id);
      setName(saved.name);
      setIsDefault(saved.isDefault);
      setNotice(t('table.views.saved'));
    } catch (err) {
      setNotice(err instanceof Error && err.message ? err.message : t('table.views.saveError'));
    } finally {
      setSaving(false);
    }
  };

  const handleDelete = async (view: TableVariant) => {
    setDeletingId(view.id);
    setNotice(null);
    try {
      await deleteTableVariant(view.id, view.rowVersion);
      setViews((prev) => prev.filter((v) => v.id !== view.id));
      if (selectedId === view.id) {
        setSelectedId(null);
        setName('');
        setIsDefault(false);
      }
      setNotice(t('table.views.deleted'));
    } catch (err) {
      setNotice(err instanceof Error && err.message ? err.message : t('table.views.deleteError'));
    } finally {
      setDeletingId(null);
    }
  };

  return (
    <div ref={rootRef} className="relative">
      <Button
        variant="secondary"
        size="sm"
        className="min-h-11 sm:min-h-0"
        aria-expanded={open}
        aria-controls={panelId}
        leftIcon={<SlidersHorizontal className="h-3.5 w-3.5" />}
        rightIcon={<ChevronDown className="h-3.5 w-3.5" />}
        onClick={() => setOpen((v) => !v)}
      >
        {t('table.views.button')}
      </Button>
      {open ? (
        <div
          id={panelId}
          role="dialog"
          aria-label={t('table.views.title')}
          className="absolute right-0 z-30 mt-1.5 w-80 max-w-[calc(100vw-2rem)] rounded-md border border-border bg-surface p-3 shadow-[var(--shadow-popover)] text-left"
        >
          <div className="flex items-center justify-between gap-2">
            <h3 className="text-xs font-semibold text-ink">{t('table.views.title')}</h3>
          </div>

          <div className="mt-2 space-y-1">
            {loading ? (
              <p className="text-xs text-ink-muted">{t('table.views.loading')}</p>
            ) : loadError ? (
              <div className="flex items-center justify-between gap-2 text-xs text-bad">
                <span>{t('table.views.loadError')}</span>
                <Button
                  variant="outline"
                  size="xs"
                  onClick={() => setReloadToken((n) => n + 1)}
                >
                  {t('actions.retry')}
                </Button>
              </div>
            ) : views.length === 0 ? (
              <p className="text-xs text-ink-muted">{t('table.views.empty')}</p>
            ) : (
              <ul className="max-h-36 space-y-0.5 overflow-y-auto">
                {views.map((view) => {
                  const active = view.id === selectedId;
                  return (
                    <li key={view.id} className="flex items-center gap-1">
                      <button
                        type="button"
                        aria-pressed={active}
                        onClick={() => {
                          applyView(view);
                          setNotice(null);
                        }}
                        className={`flex min-w-0 flex-1 items-center justify-between gap-2 rounded px-2 py-1.5 text-left text-xs transition-colors cursor-pointer ${
                          active ? 'bg-surface-muted font-medium text-ink' : 'text-ink-2 hover:bg-surface-muted'
                        }`}
                      >
                        <span className="truncate">{view.name}</span>
                        {view.isDefault ? (
                          <span className="shrink-0 rounded-[3px] border border-border bg-surface-muted px-1.5 py-0.5 text-[10px] font-medium text-ink-muted">
                            {t('table.views.defaultBadge')}
                          </span>
                        ) : null}
                      </button>
                      <Button
                        variant="ghost"
                        size="xs"
                        aria-label={`${t('table.views.delete')} ${view.name}`}
                        isLoading={deletingId === view.id}
                        disabled={deletingId !== null}
                        onClick={() => void handleDelete(view)}
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                      </Button>
                    </li>
                  );
                })}
              </ul>
            )}
          </div>

          <div className="mt-3 border-t border-border-subtle pt-3">
            <p className="text-xs font-medium text-ink-2">{t('table.views.columns')}</p>
            <div className="mt-1.5 grid max-h-36 grid-cols-1 gap-1 overflow-y-auto">
              {columns.map((col) => {
                const checked = visibleSet.has(col.key);
                return (
                  <label
                    key={col.key}
                    className="flex items-center gap-2 rounded px-1 py-1 text-xs text-ink-2 hover:bg-surface-muted cursor-pointer"
                  >
                    <input
                      type="checkbox"
                      checked={checked}
                      disabled={checked && visibleCount <= 1}
                      onChange={(e) => toggleColumn(col.key, e.target.checked)}
                      className="h-3.5 w-3.5 accent-[var(--erp-accent)]"
                    />
                    <span className="truncate">{col.header}</span>
                  </label>
                );
              })}
            </div>
          </div>

          <div className="mt-3 border-t border-border-subtle pt-3 space-y-2">
            <Input
              value={name}
              onChange={(e) => {
                setName(e.target.value);
                setNotice(null);
              }}
              placeholder={t('table.views.namePlaceholder')}
              aria-label={t('table.views.namePlaceholder')}
              maxLength={120}
              className="h-8 text-xs"
            />
            <label className="flex items-center gap-2 text-xs text-ink-2 cursor-pointer">
              <input
                type="checkbox"
                checked={isDefault}
                onChange={(e) => setIsDefault(e.target.checked)}
                className="h-3.5 w-3.5 accent-[var(--erp-accent)]"
              />
              {t('table.views.default')}
            </label>
            <Button
              size="sm"
              className="w-full"
              isLoading={saving}
              disabled={saving || loading}
              leftIcon={<Save className="h-3.5 w-3.5" />}
              onClick={() => void handleSave()}
            >
              {matchingView ? t('table.views.saveUpdate') : t('table.views.save')}
            </Button>
            {notice ? (
              <p role="status" className="text-xs text-ink-muted">
                {notice}
              </p>
            ) : null}
          </div>
        </div>
      ) : null}
    </div>
  );
}
