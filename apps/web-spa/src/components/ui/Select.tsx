import * as SelectPrimitive from '@radix-ui/react-select';
import { Check, ChevronDown, ChevronUp } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { cn } from '../../lib/utils';

export interface SelectOption {
  value: string;
  label: string;
  description?: string;
  disabled?: boolean;
}

export interface SelectProps {
  id?: string;
  value?: string;
  defaultValue?: string;
  onValueChange?: (value: string) => void;
  options: SelectOption[];
  placeholder?: string;
  disabled?: boolean;
  error?: boolean;
  className?: string;
  'aria-label'?: string;
}

export function Select({
  id,
  value,
  defaultValue,
  onValueChange,
  options,
  placeholder,
  disabled,
  error,
  className,
  'aria-label': ariaLabel,
}: SelectProps) {
  const { t } = useTranslation();
  const resolvedPlaceholder = placeholder ?? t('select.placeholder');

  return (
    <SelectPrimitive.Root
      value={value}
      defaultValue={defaultValue}
      onValueChange={onValueChange}
      disabled={disabled}
    >
      <SelectPrimitive.Trigger
        id={id}
        aria-label={ariaLabel}
        aria-invalid={error || undefined}
        className={cn(
          'flex h-[var(--erp-control-h)] min-h-11 sm:min-h-0 w-full items-center justify-between gap-2 rounded-lg border bg-surface px-3 text-left text-[length:var(--erp-control-text)] text-ink transition-colors cursor-pointer [&>span]:truncate [&>span]:min-w-0',
          'data-placeholder:text-ink-muted',
          error
            ? 'border-bad focus-visible:outline-2 focus-visible:outline-bad'
            : 'border-border-strong hover:border-ink-2 focus-visible:outline-2 focus-visible:outline-focus',
          'disabled:cursor-not-allowed disabled:opacity-55 disabled:bg-surface-muted',
          className
        )}
      >
        <SelectPrimitive.Value placeholder={resolvedPlaceholder} />
        <SelectPrimitive.Icon asChild>
          <ChevronDown className="h-4 w-4 text-ink-muted shrink-0" />
        </SelectPrimitive.Icon>
      </SelectPrimitive.Trigger>

      <SelectPrimitive.Portal>
        <SelectPrimitive.Content
          position="popper"
          sideOffset={4}
          className="z-50 max-h-72 min-w-(--radix-select-trigger-width) overflow-hidden rounded-xl border border-border bg-surface text-ink shadow-[var(--shadow-popover)]"
        >
          <SelectPrimitive.ScrollUpButton className="flex items-center justify-center py-1 text-ink-muted">
            <ChevronUp className="h-4 w-4" />
          </SelectPrimitive.ScrollUpButton>

          <SelectPrimitive.Viewport className="p-1">
            {options.map((opt) => (
              <SelectPrimitive.Item
                key={opt.value}
                value={opt.value}
                disabled={opt.disabled}
                className={cn(
                  'relative flex w-full cursor-pointer select-none items-center justify-between rounded py-1.5 pl-2.5 pr-8 text-[13px] outline-none transition-colors',
                  'data-highlighted:bg-surface-muted data-highlighted:text-ink',
                  'data-disabled:pointer-events-none data-disabled:opacity-40'
                )}
              >
                <div className="min-w-0">
                  <SelectPrimitive.ItemText>{opt.label}</SelectPrimitive.ItemText>
                  {opt.description ? (
                    <p className="text-xs text-ink-muted truncate">
                      {opt.description}
                    </p>
                  ) : null}
                </div>
                <SelectPrimitive.ItemIndicator className="absolute right-2 inline-flex items-center text-cool">
                  <Check className="h-3.5 w-3.5" />
                </SelectPrimitive.ItemIndicator>
              </SelectPrimitive.Item>
            ))}
          </SelectPrimitive.Viewport>

          <SelectPrimitive.ScrollDownButton className="flex items-center justify-center py-1 text-ink-muted">
            <ChevronDown className="h-4 w-4" />
          </SelectPrimitive.ScrollDownButton>
        </SelectPrimitive.Content>
      </SelectPrimitive.Portal>
    </SelectPrimitive.Root>
  );
}
