import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Percent, Plus, Trash2 } from 'lucide-react';
import { toast } from 'sonner';
import { Button } from '@/components/ui/Button';
import { FormField } from '@/components/ui/FormField';
import { Input } from '@/components/ui/Input';
import { Select } from '@/components/ui/Select';
import { StatusBadge } from '@/components/ui/StatusBadge';
import { apiClient, unwrapListResponse } from '@/lib/api';
import { formatNumber, type SupportedLocale } from '@/lib/decimal';
import { showApiError } from '@/lib/feature-utils';
import type { ListEnvelope } from '@/types';

export interface PricingConditionDto {
  id: string;
  code: string;
  name: string;
  conditionType: 'DISCOUNT_PCT' | 'DISCOUNT_AMT' | 'SURCHARGE_PCT' | 'TAX_PCT' | string;
  customerId?: string;
  itemId?: string;
  minQty: string;
  value: string;
  priority: number;
  isActive: boolean;
  rowVersion: number;
}

export interface PricingConditionsTabProps {
  canWrite: boolean;
  locale: SupportedLocale;
}

export function PricingConditionsTab({ canWrite, locale }: PricingConditionsTabProps) {
  const queryClient = useQueryClient();
  const [code, setCode] = useState('');
  const [name, setName] = useState('');
  const [conditionType, setConditionType] = useState('DISCOUNT_PCT');
  const [minQty, setMinQty] = useState('0');
  const [value, setValue] = useState('10');
  const [priority, setPriority] = useState('10');

  const conditionsQuery = useQuery({
    queryKey: ['pricing-conditions'],
    retry: false,
    queryFn: async () => {
      const res = await apiClient<ListEnvelope<PricingConditionDto> | PricingConditionDto[]>(
        '/pricing-conditions',
        { query: { page: 1, size: 50 } }
      );
      return unwrapListResponse(res).items;
    },
  });

  const createMutation = useMutation({
    mutationFn: () =>
      apiClient<PricingConditionDto>('/pricing-conditions', {
        method: 'POST',
        idempotencyKey: crypto.randomUUID(),
        body: JSON.stringify({
          code: code.trim().toUpperCase(),
          name: name.trim(),
          conditionType,
          minQty: minQty.trim() || '0',
          value: value.trim() || '0',
          priority: Number.parseInt(priority, 10) || 10,
          isActive: true,
        }),
      }),
    onSuccess: (created) => {
      toast.success(`Pricing condition ${created.code} created`);
      setCode('');
      setName('');
      void queryClient.invalidateQueries({ queryKey: ['pricing-conditions'] });
    },
    onError: (err) => showApiError(err, 'Failed to create pricing condition'),
  });

  const deleteMutation = useMutation({
    mutationFn: (id: string) =>
      apiClient<unknown>(`/pricing-conditions/${encodeURIComponent(id)}`, { method: 'DELETE' }),
    onSuccess: () => {
      toast.success('Pricing condition removed');
      void queryClient.invalidateQueries({ queryKey: ['pricing-conditions'] });
    },
    onError: (err) => showApiError(err, 'Failed to remove pricing condition'),
  });

  const conditions = conditionsQuery.data ?? [];

  return (
    <div className="space-y-4">
      {canWrite ? (
        <div className="rounded-xl border border-border bg-surface p-4">
          <div className="mb-3 flex items-center gap-2">
            <Percent className="h-4 w-4 text-accent" aria-hidden="true" />
            <h2 className="text-sm font-semibold text-ink">New Condition Record (VK11)</h2>
          </div>
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-6">
            <FormField label="Code" htmlFor="pc-code">
              <Input
                id="pc-code"
                placeholder="DISC10"
                value={code}
                onChange={(e) => setCode(e.target.value)}
              />
            </FormField>
            <FormField label="Name" htmlFor="pc-name" className="sm:col-span-2">
              <Input
                id="pc-name"
                placeholder="Volume Discount 10%"
                value={name}
                onChange={(e) => setName(e.target.value)}
              />
            </FormField>
            <FormField label="Type" htmlFor="pc-type">
              <Select
                id="pc-type"
                value={conditionType}
                onValueChange={setConditionType}
                options={[
                  { value: 'DISCOUNT_PCT', label: 'Discount %' },
                  { value: 'DISCOUNT_AMT', label: 'Discount Amount' },
                  { value: 'SURCHARGE_PCT', label: 'Surcharge %' },
                  { value: 'TAX_PCT', label: 'Tax %' },
                ]}
              />
            </FormField>
            <FormField label="Min Qty" htmlFor="pc-min-qty">
              <Input
                id="pc-min-qty"
                value={minQty}
                onChange={(e) => setMinQty(e.target.value)}
              />
            </FormField>
            <FormField label="Value / Priority" htmlFor="pc-value">
              <div className="flex gap-1.5">
                <Input
                  id="pc-value"
                  aria-label="Condition Value"
                  value={value}
                  onChange={(e) => setValue(e.target.value)}
                />
                <Input
                  aria-label="Priority"
                  className="w-16"
                  value={priority}
                  onChange={(e) => setPriority(e.target.value)}
                />
              </div>
            </FormField>
          </div>
          <div className="mt-3 flex justify-end">
            <Button
              variant="primary"
              size="sm"
              leftIcon={<Plus className="h-3.5 w-3.5" />}
              isLoading={createMutation.isPending}
              disabled={!code.trim() || !name.trim()}
              onClick={() => createMutation.mutate()}
            >
              Add Condition
            </Button>
          </div>
        </div>
      ) : null}

      <div className="rounded-xl border border-border bg-surface">
        <div className="border-b border-border px-4 py-2.5 text-xs font-semibold text-ink-2">
          Active Pricing Conditions ({conditions.length})
        </div>
        {conditionsQuery.isLoading ? (
          <p className="p-4 text-xs text-ink-muted">Loading pricing conditions…</p>
        ) : conditions.length === 0 ? (
          <p className="p-4 text-xs text-ink-muted">
            No multi-tier pricing conditions configured yet.
          </p>
        ) : (
          <div className="divide-y divide-border">
            {conditions.map((c) => (
              <div
                key={c.id}
                className="flex flex-wrap items-center justify-between gap-3 px-4 py-2.5 text-xs"
              >
                <div className="flex flex-wrap items-center gap-2">
                  <span className="font-mono font-semibold text-ink">{c.code}</span>
                  <span className="font-medium text-ink-2">{c.name}</span>
                  <StatusBadge status="ACTIVE" label={c.conditionType} tone="info" />
                  <StatusBadge
                    status={c.isActive ? 'ACTIVE' : 'INACTIVE'}
                    label={c.isActive ? 'Active' : 'Inactive'}
                  />
                </div>
                <div className="flex items-center gap-3">
                  <span className="font-mono text-ink-muted tabular-nums">
                    Min {formatNumber(c.minQty, 2, locale)} · Prio {c.priority}
                  </span>
                  <span className="font-money font-semibold text-ink tabular-nums">
                    {formatNumber(c.value, 2, locale)}
                    {c.conditionType.endsWith('_PCT') ? '%' : ''}
                  </span>
                  {canWrite ? (
                    <Button
                      size="xs"
                      variant="ghost"
                      aria-label={`Delete ${c.code}`}
                      className="text-rose-600"
                      onClick={() => deleteMutation.mutate(c.id)}
                    >
                      <Trash2 className="h-3.5 w-3.5" />
                    </Button>
                  ) : null}
                </div>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
