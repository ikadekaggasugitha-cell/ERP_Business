import * as React from 'react';
import * as TabsPrimitive from '@radix-ui/react-tabs';
import { cn } from '../../lib/utils';

export const Tabs = TabsPrimitive.Root;

export const TabsList = React.forwardRef<
  React.ComponentRef<typeof TabsPrimitive.List>,
  React.ComponentPropsWithoutRef<typeof TabsPrimitive.List> & { variant?: 'pills' | 'underline' }
>(({ className, variant = 'underline', ...props }, ref) => (
  <TabsPrimitive.List
    ref={ref}
    className={cn(
      'max-w-full overflow-x-auto [scrollbar-width:none] [&::-webkit-scrollbar]:hidden items-center gap-0.5',
      variant === 'pills'
        ? 'inline-flex rounded-lg bg-surface-muted p-0.5 text-ink-muted border border-border'
        : 'flex border-b border-border w-full gap-4',
      className
    )}
    {...props}
  />
));
TabsList.displayName = TabsPrimitive.List.displayName;

export const TabsTrigger = React.forwardRef<
  React.ComponentRef<typeof TabsPrimitive.Trigger>,
  React.ComponentPropsWithoutRef<typeof TabsPrimitive.Trigger> & { variant?: 'pills' | 'underline' }
>(({ className, variant = 'underline', ...props }, ref) => (
  <TabsPrimitive.Trigger
    ref={ref}
    className={cn(
      'inline-flex min-h-11 sm:min-h-0 shrink-0 items-center justify-center whitespace-nowrap text-xs font-medium transition-colors cursor-pointer disabled:pointer-events-none disabled:opacity-50',
      variant === 'pills'
        ? 'rounded-md border border-transparent px-2.5 py-1 text-ink-muted hover:text-ink data-[state=active]:bg-surface data-[state=active]:text-accent data-[state=active]:border-accent-border'
        : 'border-b-2 border-transparent px-3 py-2 text-ink-2 hover:text-ink data-[state=active]:border-accent data-[state=active]:text-accent',
      className
    )}
    {...props}
  />
));
TabsTrigger.displayName = TabsPrimitive.Trigger.displayName;

export const TabsContent = React.forwardRef<
  React.ComponentRef<typeof TabsPrimitive.Content>,
  React.ComponentPropsWithoutRef<typeof TabsPrimitive.Content>
>(({ className, ...props }, ref) => (
  <TabsPrimitive.Content
    ref={ref}
    className={cn('mt-3 focus-visible:outline-none', className)}
    {...props}
  />
));
TabsContent.displayName = TabsPrimitive.Content.displayName;
