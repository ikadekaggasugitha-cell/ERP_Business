import * as React from 'react';
import {
  observeElementRect as defaultObserveElementRect,
  useVirtualizer,
} from '@tanstack/react-virtual';
import {
  ArrowDown,
  ArrowUp,
  ArrowUpDown,
  ChevronLeft,
  ChevronRight,
  Download,
  Search,
} from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { cn } from '../../lib/utils';
import { useUiStore } from '../../store/ui-store';
import { Button } from '../ui/Button';
import { EmptyState } from '../ui/EmptyState';
import { ErrorState } from '../ui/ErrorState';
import { Input } from '../ui/Input';
import { TableSkeleton } from '../ui/Skeleton';
import { TableViewMenu } from './TableViewMenu';

export interface ColumnDef<T> {
  id?: string;
  header: string;
  accessorKey?: keyof T;
  cell?: (row: T) => React.ReactNode;
  width?: string;
  className?: string;
  sortKey?: string;
  align?: 'left' | 'right' | 'center';
}

export interface TableSortState {
  key: string;
  direction: 'asc' | 'desc';
}

export interface TableToolbarConfig {
  searchValue?: string;
  onSearchChange?: (value: string) => void;
  searchPlaceholder?: string;
  filters?: React.ReactNode;
  actions?: React.ReactNode;
  onExportCsv?: () => void;
}

export interface TablePaginationConfig {
  page: number;
  size: number;
  totalElements: number;
  totalPages: number;
  pageBase?: 0 | 1;
  onPageChange: (nextPage: number) => void;
}

export interface VirtualizedTableProps<T> {
  data: T[];
  columns: ColumnDef<T>[];
  rowHeight?: number;
  tableHeight?: number | string;
  stickyFirstColumn?: boolean;
  onRowClick?: (row: T) => void;
  isLoading?: boolean;
  isFetching?: boolean;
  error?: unknown;
  onRetry?: () => void;
  emptyTitle?: string;
  emptyDescription?: string;
  onResetFilters?: () => void;
  toolbar?: TableToolbarConfig;
  sort?: TableSortState | null;
  onSortChange?: (sort: TableSortState) => void;
  pagination?: TablePaginationConfig;
  getRowId?: (row: T, index: number) => string;
  selectedRowId?: string | null;
  rowClassName?: (row: T) => string;
  className?: string;
  /** Stable key enabling Saved Views (filters, columns, sort) for this table. */
  tableKey?: string;
  filterValues?: Record<string, unknown>;
  onApplyFilters?: (filters: Record<string, unknown>) => void;
}

const EMPTY_FILTERS: Record<string, unknown> = {};

function columnKey<T>(col: ColumnDef<T>, index: number): string {
  if (col.id) return col.id;
  if (typeof col.accessorKey === 'string') return col.accessorKey;
  return col.header || `column-${index}`;
}

function useIsSmallViewport(): boolean {
  const [isSmall, setIsSmall] = React.useState(false);

  React.useEffect(() => {
    if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') {
      return;
    }
    const mq = window.matchMedia('(max-width: 639px)');
    const sync = () => setIsSmall(mq.matches);
    sync();
    mq.addEventListener('change', sync);
    return () => mq.removeEventListener('change', sync);
  }, []);

  return isSmall;
}

export function VirtualizedTable<T>({
  data,
  columns,
  rowHeight,
  tableHeight = 'calc(100vh - 280px)',
  stickyFirstColumn,
  onRowClick,
  isLoading = false,
  isFetching = false,
  error,
  onRetry,
  emptyTitle,
  emptyDescription,
  onResetFilters,
  toolbar,
  sort,
  onSortChange,
  pagination,
  getRowId,
  selectedRowId,
  rowClassName,
  className,
  tableKey,
  filterValues,
  onApplyFilters,
}: VirtualizedTableProps<T>) {
  const { t } = useTranslation();
  const density = useUiStore((s) => s.density);
  const resolvedRowHeight = rowHeight ?? (density === 'cozy' ? 44 : 34);
  const columnKeys = React.useMemo(
    () => columns.map((col, index) => columnKey(col, index)),
    [columns]
  );
  const [visibleKeys, setVisibleKeys] = React.useState<string[] | null>(null);
  const visibleColumns = React.useMemo(() => {
    if (!visibleKeys) return columns;
    const allowed = new Set(visibleKeys);
    const filtered = columns.filter((_, index) => allowed.has(columnKeys[index]));
    return filtered.length > 0 ? filtered : columns;
  }, [columns, columnKeys, visibleKeys]);
  const useStickyCol = stickyFirstColumn ?? visibleColumns.length >= 6;
  const useZebra = visibleColumns.length > 6;
  const minTableWidth = useStickyCol
    ? `${Math.max(visibleColumns.length * 135, 780)}px`
    : undefined;

  React.useEffect(() => {
    setVisibleKeys(null);
  }, [tableKey]);

  const parentRef = React.useRef<HTMLDivElement>(null);
  const searchInputRef = React.useRef<HTMLInputElement>(null);
  const [focusedIndex, setFocusedIndex] = React.useState<number>(-1);
  const [focusedColIndex, setFocusedColIndex] = React.useState<number>(0);
  const isMobile = useIsSmallViewport();
  const hasSearch = Boolean(toolbar?.onSearchChange);

  const rowVirtualizer = useVirtualizer({
    count: data.length,
    getScrollElement: () => parentRef.current,
    estimateSize: () => resolvedRowHeight,
    overscan: 8,
    initialRect: { width: 960, height: 480 },
    observeElementRect: (instance, cb) =>
      defaultObserveElementRect(instance, (rect) => {
        cb({
          width: rect.width > 0 ? rect.width : 960,
          height: rect.height > 0 ? rect.height : 480,
        });
      }),
  });

  React.useEffect(() => {
    rowVirtualizer.measure();
  }, [resolvedRowHeight, rowVirtualizer]);

  React.useEffect(() => {
    if (!hasSearch || typeof window === 'undefined') return;
    const handleSlash = (e: KeyboardEvent) => {
      if (e.key !== '/' || e.ctrlKey || e.metaKey || e.altKey) return;
      const target = e.target as HTMLElement | null;
      if (
        target &&
        (['INPUT', 'TEXTAREA', 'SELECT'].includes(target.tagName) || target.isContentEditable)
      ) {
        return;
      }
      e.preventDefault();
      searchInputRef.current?.focus();
      searchInputRef.current?.select();
    };
    window.addEventListener('keydown', handleSlash);
    return () => window.removeEventListener('keydown', handleSlash);
  }, [hasSearch]);

  const handleSortClick = (col: ColumnDef<T>) => {
    if (!col.sortKey || !onSortChange) return;
    const isCurrent = sort?.key === col.sortKey;
    const nextDir: 'asc' | 'desc' = isCurrent && sort.direction === 'asc' ? 'desc' : 'asc';
    onSortChange({ key: col.sortKey, direction: nextDir });
  };

  const handleGridKeyDown = (e: React.KeyboardEvent<HTMLDivElement>) => {
    if (e.key === '/' && hasSearch) {
      e.preventDefault();
      searchInputRef.current?.focus();
      searchInputRef.current?.select();
      return;
    }
    if (data.length === 0) return;
    if (e.key === 'ArrowDown') {
      e.preventDefault();
      const next = focusedIndex < data.length - 1 ? focusedIndex + 1 : 0;
      setFocusedIndex(next);
      rowVirtualizer.scrollToIndex(next);
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      const prev = focusedIndex > 0 ? focusedIndex - 1 : data.length - 1;
      setFocusedIndex(prev);
      rowVirtualizer.scrollToIndex(prev);
    } else if (e.key === 'ArrowRight' && visibleColumns.length > 0) {
      e.preventDefault();
      if (focusedIndex < 0) setFocusedIndex(0);
      setFocusedColIndex((c) => (c + 1) % visibleColumns.length);
    } else if (e.key === 'ArrowLeft' && visibleColumns.length > 0) {
      e.preventDefault();
      if (focusedIndex < 0) setFocusedIndex(0);
      setFocusedColIndex((c) => (c - 1 + visibleColumns.length) % visibleColumns.length);
    } else if (e.key === 'Enter' && focusedIndex >= 0 && focusedIndex < data.length) {
      e.preventDefault();
      onRowClick?.(data[focusedIndex]);
    }
  };

  const resolveRowKey = (row: T, index: number): string | number => {
    if (getRowId) return getRowId(row, index);
    const maybeId = (row as { id?: string | number })?.id;
    return maybeId ?? index;
  };

  const renderCellContent = (row: T, col: ColumnDef<T>): React.ReactNode => {
    if (col.cell) return col.cell(row);
    if (col.accessorKey) {
      const val = row[col.accessorKey];
      return val !== undefined && val !== null ? String(val) : '-';
    }
    return '-';
  };

  return (
    <div
      className={cn(
        'relative w-full rounded-xl border border-border bg-surface shadow-[var(--shadow-card)] overflow-hidden',
        className
      )}
    >
      {isFetching && data.length > 0 ? (
        <div
          aria-hidden="true"
          className="pointer-events-none absolute inset-x-0 top-0 z-10 h-0.5 bg-cool/70 animate-pulse"
        />
      ) : null}
      {toolbar || tableKey ? (
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2.5 border-b border-border bg-surface-alt px-3.5 py-2.5">
          <div className="flex flex-wrap items-center gap-2 flex-1 min-w-0">
            {toolbar?.onSearchChange ? (
              <div className="w-full sm:w-64">
                <Input
                  ref={searchInputRef}
                  value={toolbar?.searchValue ?? ''}
                  onChange={(e) => toolbar?.onSearchChange?.(e.target.value)}
                  placeholder={toolbar?.searchPlaceholder ?? t('table.searchPlaceholder')}
                  leftIcon={<Search className="h-3.5 w-3.5" />}
                  className="h-8"
                />
              </div>
            ) : null}
            {toolbar?.filters ? (
              <div className="flex flex-wrap items-center gap-2 [&>button[role=combobox]]:w-full [&>button[role=combobox]]:sm:w-48">
                {toolbar.filters}
              </div>
            ) : null}
          </div>

          <div className="flex flex-wrap items-center gap-2 shrink-0">
            {toolbar?.onExportCsv ? (
              <Button
                    variant="outline"
                size="sm"
                leftIcon={<Download className="h-3.5 w-3.5" />}
                onClick={toolbar.onExportCsv}
              >
                {t('actions.exportCsv')}
              </Button>
            ) : null}
            {toolbar?.actions}
            {tableKey ? (
              <TableViewMenu
                tableKey={tableKey}
                columns={columns.map((col, index) => ({
                  key: columnKeys[index],
                  header: col.header,
                }))}
                visibleKeys={visibleKeys}
                onVisibleKeysChange={setVisibleKeys}
                sort={sort}
                onSortChange={onSortChange}
                filters={filterValues ?? EMPTY_FILTERS}
                onApplyFilters={onApplyFilters}
              />
            ) : null}
          </div>
        </div>
      ) : null}

      {isLoading && data.length === 0 ? (
        <div style={{ minHeight: tableHeight }}>
          <TableSkeleton rows={6} columns={Math.min(visibleColumns.length, 6)} />
        </div>
      ) : error && data.length === 0 ? (
        <div className="flex items-center justify-center p-6" style={{ minHeight: tableHeight }}>
          <div className="w-full">
            <ErrorState error={error} onRetry={onRetry} />
          </div>
        </div>
      ) : data.length === 0 ? (
        <div className="flex items-center justify-center" style={{ minHeight: tableHeight }}>
          <EmptyState
            title={emptyTitle}
            description={emptyDescription}
            onResetFilters={onResetFilters}
          />
        </div>
      ) : isMobile ? (
        <div className="divide-y divide-border-subtle max-h-[70vh] overflow-y-auto">
          {data.map((row, idx) => (
            <div
              key={resolveRowKey(row, idx)}
              onClick={() => onRowClick?.(row)}
              role={onRowClick ? 'button' : undefined}
              tabIndex={onRowClick ? 0 : undefined}
              onKeyDown={(e) => {
                if (onRowClick && (e.key === 'Enter' || e.key === ' ')) {
                  e.preventDefault();
                  onRowClick(row);
                }
              }}
              className={cn(
                'p-3.5 space-y-1.5 text-[13px] text-ink',
                onRowClick && 'cursor-pointer active:bg-surface-muted',
                rowClassName?.(row)
              )}
            >
              {visibleColumns.map((col, colIdx) => (
                <div key={colIdx} className="flex items-start justify-between gap-3 text-xs">
                  <span className="font-medium text-ink-muted shrink-0">
                    {col.header}
                  </span>
                  <span className={cn('text-right truncate', col.className)}>
                    {renderCellContent(row, col)}
                  </span>
                </div>
              ))}
            </div>
          ))}
        </div>
      ) : (
        <div
          role="grid"
          aria-rowcount={data.length}
          aria-colcount={visibleColumns.length}
          tabIndex={0}
          onKeyDown={handleGridKeyDown}
          className="focus:outline-none overflow-x-auto"
        >
          <div style={{ minWidth: minTableWidth }} className="w-full">
            {/* Sticky Table Header */}
            <div
              role="row"
              className="flex bg-surface-alt border-b border-border text-xs font-semibold text-ink-2 py-2 px-3.5"
            >
              {visibleColumns.map((col, index) => {
                const isSorted = Boolean(col.sortKey && sort?.key === col.sortKey);
                const isStickyHeader = useStickyCol && index === 0;
                const alignClass =
                  col.align === 'right'
                    ? 'justify-end text-right'
                    : col.align === 'center'
                      ? 'justify-center text-center'
                      : 'justify-start text-left';

                return (
                  <div
                    key={index}
                    role="columnheader"
                    aria-sort={
                      isSorted
                        ? sort?.direction === 'asc'
                          ? 'ascending'
                          : 'descending'
                        : undefined
                    }
                    className={cn(
                      'shrink-0 px-2 flex items-center truncate',
                      isStickyHeader && 'sticky left-0 z-10 bg-surface-alt border-r border-border-subtle',
                      alignClass,
                      col.className
                    )}
                    style={{ width: col.width || `${100 / visibleColumns.length}%` }}
                  >
                    {col.sortKey && onSortChange ? (
                      <button
                        type="button"
                        onClick={() => handleSortClick(col)}
                        className="inline-flex items-center gap-1 hover:text-ink cursor-pointer transition-colors"
                      >
                        <span className="truncate">{col.header}</span>
                        {isSorted ? (
                          sort?.direction === 'asc' ? (
                            <ArrowUp className="h-3.5 w-3.5 text-cool shrink-0" />
                          ) : (
                            <ArrowDown className="h-3.5 w-3.5 text-cool shrink-0" />
                          )
                        ) : (
                          <ArrowUpDown className="h-3 w-3 opacity-45 shrink-0" />
                        )}
                      </button>
                    ) : (
                      <span className="truncate">{col.header}</span>
                    )}
                  </div>
                );
              })}
            </div>

            {/* Virtual Scroll Body */}
            <div
              ref={parentRef}
              className="overflow-y-auto overflow-x-hidden relative"
              style={{ height: tableHeight }}
            >
              <div
                style={{
                  height: `${rowVirtualizer.getTotalSize()}px`,
                  width: '100%',
                  position: 'relative',
                }}
              >
                {rowVirtualizer.getVirtualItems().map((virtualRow) => {
                  const row = data[virtualRow.index];
                  if (!row) return null;
                  const rowKey = resolveRowKey(row, virtualRow.index);
                  const isFocused = focusedIndex === virtualRow.index;
                  const isZebra = useZebra && virtualRow.index % 2 === 1;
                  const isSelected =
                    selectedRowId !== null &&
                    selectedRowId !== undefined &&
                    String(rowKey) === selectedRowId;
                  return (
                    <div
                      key={rowKey}
                      role="row"
                      aria-rowindex={virtualRow.index + 1}
                      aria-selected={isSelected || undefined}
                      onClick={() => {
                        setFocusedIndex(virtualRow.index);
                        onRowClick?.(row);
                      }}
                      className={cn(
                        'group flex items-center px-3.5 border-b border-border-subtle text-[13px] text-ink transition-colors hover:bg-bg-hover',
                        onRowClick && 'cursor-pointer',
                        isZebra && 'bg-bg-subtle/60',
                        isFocused && 'bg-bg-hover',
                        isSelected && 'bg-bg-selected font-medium',
                        rowClassName?.(row)
                      )}
                      style={{
                        position: 'absolute',
                        top: 0,
                        left: 0,
                        width: '100%',
                        height: `${virtualRow.size}px`,
                        transform: `translateY(${virtualRow.start}px)`,
                      }}
                    >
                      {visibleColumns.map((col, colIndex) => {
                        const isStickyCell = useStickyCol && colIndex === 0;
                        const isFocusedCell = isFocused && focusedColIndex === colIndex;
                        return (
                          <div
                            key={colIndex}
                            role="gridcell"
                            aria-colindex={colIndex + 1}
                            data-focused-cell={isFocusedCell ? 'true' : undefined}
                            onClick={() => setFocusedColIndex(colIndex)}
                            className={cn(
                              'shrink-0 px-2 truncate',
                              isFocusedCell && 'ring-1 ring-inset ring-focus rounded-sm',
                              isStickyCell &&
                                cn(
                                  'sticky left-0 z-10 h-full flex items-center border-r border-border-subtle transition-colors group-hover:bg-bg-hover',
                                  isSelected
                                    ? 'bg-bg-selected'
                                    : isFocused
                                      ? 'bg-bg-hover'
                                      : isZebra
                                        ? 'bg-bg-subtle'
                                        : 'bg-surface'
                                ),
                              col.align === 'right' && 'text-right',
                              col.align === 'center' && 'text-center',
                              col.className
                            )}
                            style={{ width: col.width || `${100 / visibleColumns.length}%` }}
                          >
                            {renderCellContent(row, col)}
                          </div>
                        );
                      })}
                    </div>
                  );
                })}
              </div>
            </div>
          </div>
        </div>
      )}

      {pagination
        ? (() => {
            const pageBase = pagination.pageBase ?? 1;
            const displayPage =
              pageBase === 0 ? pagination.page + 1 : Math.max(pagination.page, 1);
            const safeTotalPages = Math.max(pagination.totalPages, 1);
            const isFirstPage = pageBase === 0 ? pagination.page <= 0 : pagination.page <= 1;
            const isLastPage = displayPage >= safeTotalPages;
            return (
              <div className="flex flex-wrap items-center justify-between gap-3 border-t border-border bg-surface-alt px-3.5 py-2 text-xs text-ink-muted">
                <span>
                  {t('table.rowsCount', {
                    shown: data.length,
                    total: pagination.totalElements,
                  })}
                </span>
                <div className="flex items-center gap-2">
                  <span>
                    {t('table.pageInfo', {
                      page: displayPage,
                      totalPages: safeTotalPages,
                    })}
                  </span>
                  <Button
                variant="outline"
                    size="xs"
                    disabled={isFirstPage}
                    onClick={() => pagination.onPageChange(pagination.page - 1)}
                    aria-label={t('actions.previous')}
                  >
                    <ChevronLeft className="h-3.5 w-3.5" />
                  </Button>
                  <Button
                variant="outline"
                    size="xs"
                    disabled={isLastPage}
                    onClick={() => pagination.onPageChange(pagination.page + 1)}
                    aria-label={t('actions.next')}
                  >
                    <ChevronRight className="h-3.5 w-3.5" />
                  </Button>
                </div>
              </div>
            );
          })()
        : null}
    </div>
  );
}
