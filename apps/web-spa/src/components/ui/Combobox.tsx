import * as React from 'react';
import * as PopoverPrimitive from '@radix-ui/react-popover';
import { Check, ChevronsUpDown, Search, X } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { cn } from '../../lib/utils';

export interface ComboboxOption {
  value: string;
  label: string;
  subtitle?: string;
  keywords?: string[];
  disabled?: boolean;
}

export interface ComboboxProps {
  id?: string;
  value?: string;
  onValueChange: (value: string) => void;
  options: ComboboxOption[];
  placeholder?: string;
  searchPlaceholder?: string;
  emptyMessage?: string;
  allowClear?: boolean;
  disabled?: boolean;
  error?: boolean;
  className?: string;
}

export function Combobox({
  id,
  value,
  onValueChange,
  options,
  placeholder,
  searchPlaceholder,
  emptyMessage,
  allowClear = false,
  disabled = false,
  error = false,
  className,
}: ComboboxProps) {
  const { t } = useTranslation();
  const resolvedPlaceholder = placeholder ?? t('combobox.placeholder');
  const resolvedSearchPlaceholder = searchPlaceholder ?? t('combobox.searchPlaceholder');
  const resolvedEmptyMessage = emptyMessage ?? t('combobox.empty');
  const [open, setOpen] = React.useState(false);
  const [query, setQuery] = React.useState('');
  const [activeIndex, setActiveIndex] = React.useState(0);

  const selectedOption = React.useMemo(
    () => options.find((o) => o.value === value),
    [options, value]
  );

  const filtered = React.useMemo(() => {
    const q = query.trim().toLowerCase();
    if (!q) return options;
    return options.filter((o) => {
      if (o.label.toLowerCase().includes(q)) return true;
      if (o.subtitle && o.subtitle.toLowerCase().includes(q)) return true;
      if (o.value.toLowerCase().includes(q)) return true;
      return Boolean(o.keywords?.some((kw) => kw.toLowerCase().includes(q)));
    });
  }, [options, query]);

  React.useEffect(() => {
    setActiveIndex(0);
  }, [query, open]);

  const handleSelect = (opt: ComboboxOption) => {
    if (opt.disabled) return;
    onValueChange(opt.value);
    setOpen(false);
    setQuery('');
  };

  const handleKeyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
    if (filtered.length === 0) return;
    if (e.key === 'ArrowDown') {
      e.preventDefault();
      setActiveIndex((prev) => (prev + 1) % filtered.length);
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      setActiveIndex((prev) => (prev - 1 + filtered.length) % filtered.length);
    } else if (e.key === 'Enter') {
      e.preventDefault();
      const target = filtered[activeIndex];
      if (target) handleSelect(target);
    }
  };

  const showClear = Boolean(allowClear && value && !disabled);

  return (
    <PopoverPrimitive.Root open={open} onOpenChange={setOpen}>
      <div className="relative flex items-center w-full">
        <PopoverPrimitive.Trigger asChild>
          <button
            id={id}
            type="button"
            role="combobox"
            aria-expanded={open}
            aria-invalid={error || undefined}
            disabled={disabled}
            className={cn(
              'flex h-9 w-full items-center justify-between gap-2 rounded border bg-surface pl-3 text-[13px] text-ink text-left transition-colors cursor-pointer',
              showClear ? 'pr-8' : 'pr-3',
              error
                ? 'border-bad focus-visible:outline-2 focus-visible:outline-bad'
                : 'border-border-strong focus-visible:outline-2 focus-visible:outline-focus',
              'disabled:cursor-not-allowed disabled:opacity-55 disabled:bg-surface-muted',
              className
            )}
          >
            <span
              className={cn(
                'truncate',
                !selectedOption && 'text-ink-muted',
                showClear && 'pr-6'
              )}
            >
              {selectedOption ? selectedOption.label : resolvedPlaceholder}
            </span>
            <ChevronsUpDown className="h-4 w-4 text-ink-muted shrink-0" />
          </button>
        </PopoverPrimitive.Trigger>
        {showClear ? (
          <button
            type="button"
            aria-label={t('actions.clearSelection')}
            onClick={() => onValueChange('')}
            className="absolute right-8 inline-flex h-6 w-6 items-center justify-center rounded hover:bg-surface-muted text-ink-muted hover:text-ink cursor-pointer"
          >
            <X className="h-3.5 w-3.5" />
          </button>
        ) : null}
      </div>

      <PopoverPrimitive.Portal>
        <PopoverPrimitive.Content
          align="start"
          sideOffset={4}
          className="z-50 w-(--radix-popover-trigger-width) min-w-60 overflow-hidden rounded-md border border-border bg-surface text-ink shadow-[var(--shadow-popover)]"
        >
          <div className="flex items-center gap-2 border-b border-border px-3 py-2">
            <Search className="h-4 w-4 text-ink-muted shrink-0" />
            <input
              type="text"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              onKeyDown={handleKeyDown}
              placeholder={resolvedSearchPlaceholder}
              autoFocus
              className="w-full bg-transparent text-[13px] text-ink placeholder:text-ink-muted focus:outline-none"
            />
          </div>

          <div role="listbox" className="max-h-60 overflow-y-auto p-1">
            {filtered.length === 0 ? (
              <div className="py-6 text-center text-xs text-ink-muted">
                {resolvedEmptyMessage}
              </div>
            ) : (
              filtered.map((opt, idx) => {
                const isSelected = opt.value === value;
                const isHighlighted = idx === activeIndex;
                return (
                  <button
                    key={opt.value}
                    type="button"
                    role="option"
                    aria-selected={isSelected}
                    disabled={opt.disabled}
                    onMouseEnter={() => setActiveIndex(idx)}
                    onClick={() => handleSelect(opt)}
                    className={cn(
                      'flex w-full items-center justify-between gap-2 rounded px-2.5 py-1.5 text-left text-[13px] transition-colors cursor-pointer',
                      isHighlighted && 'bg-surface-muted',
                      isSelected && 'font-medium text-ink',
                      opt.disabled && 'opacity-40 cursor-not-allowed'
                    )}
                  >
                    <div className="min-w-0">
                      <div className="truncate">{opt.label}</div>
                      {opt.subtitle ? (
                        <div className="text-[11px] text-ink-muted truncate">
                          {opt.subtitle}
                        </div>
                      ) : null}
                    </div>
                    {isSelected ? (
                      <Check className="h-3.5 w-3.5 text-cool shrink-0" />
                    ) : null}
                  </button>
                );
              })
            )}
          </div>
        </PopoverPrimitive.Content>
      </PopoverPrimitive.Portal>
    </PopoverPrimitive.Root>
  );
}
