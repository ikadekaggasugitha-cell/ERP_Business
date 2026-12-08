import { useQuery } from '@tanstack/react-query';
import * as TanstackRouter from '@tanstack/react-router';
import { ArrowRight, GitBranch } from 'lucide-react';
import { Fragment } from 'react';
import { useTranslation } from 'react-i18next';
import { apiClient } from '@/lib/api';
import { formatCurrency, formatDate, type SupportedLocale } from '@/lib/decimal';
import { formatShortRef } from '@/lib/format';
import { cn } from '@/lib/utils';
import { StatusBadge } from './StatusBadge';

type RouterLike = {
  navigate: (opts: { to: string }) => void;
};

let safeUseRouter: ((opts?: { warn?: boolean }) => RouterLike | null) | null = null;
try {
  if ('useRouter' in TanstackRouter && typeof TanstackRouter.useRouter === 'function') {
    safeUseRouter = TanstackRouter.useRouter as (opts?: { warn?: boolean }) => RouterLike | null;
  }
} catch {
  safeUseRouter = null;
}

export type DocumentFlowKind = 'P2P' | 'O2C';

export interface DocumentFlowNode {
  id: string;
  stage: number;
  moduleCode: string;
  docType: string;
  docNo: string;
  status: string;
  date?: string;
  amount?: string;
  currency?: string;
  route: string;
  isCurrent: boolean;
}

export interface DocumentFlowEdge {
  from: string;
  to: string;
  relation: string;
}

export interface DocumentFlowResponse {
  flow: DocumentFlowKind;
  rootType: string;
  rootRef: string;
  nodes: DocumentFlowNode[];
  edges: DocumentFlowEdge[];
}

export interface DocumentFlowGraphProps {
  flow: DocumentFlowKind;
  docType: string;
  docId: string;
  docRef?: string | null;
  locale?: SupportedLocale;
  onNavigate?: (node: DocumentFlowNode) => void;
  className?: string;
}

async function fetchDocumentFlow(params: {
  flow: DocumentFlowKind;
  docType: string;
  docId: string;
  docRef?: string | null;
}): Promise<DocumentFlowResponse> {
  const sp = new URLSearchParams({
    flow: params.flow,
    type: params.docType,
    id: params.docId,
  });
  if (params.docRef) {
    sp.set('ref', params.docRef);
  }
  return apiClient<DocumentFlowResponse>(`/document-flow?${sp.toString()}`);
}

export function DocumentFlowGraph({
  flow,
  docType,
  docId,
  docRef,
  locale = 'id',
  onNavigate,
  className,
}: DocumentFlowGraphProps) {
  const { t } = useTranslation();
  const router = safeUseRouter ? safeUseRouter({ warn: false }) : null;

  const query = useQuery({
    queryKey: ['document-flow', flow, docType, docId, docRef ?? ''],
    queryFn: () => fetchDocumentFlow({ flow, docType, docId, docRef }),
    enabled: Boolean(docId || docRef),
    retry: false,
    staleTime: 30_000,
  });

  const handleNodeClick = (node: DocumentFlowNode) => {
    if (node.isCurrent || !node.route) return;
    onNavigate?.(node);
    if (router && typeof router.navigate === 'function') {
      router.navigate({ to: node.route });
    }
  };

  const nodes = query.data?.nodes ?? [];

  return (
    <section
      aria-label={t('documentFlow.title')}
      className={cn(
        'rounded-lg border border-border bg-bg-subtle p-3',
        className
      )}
    >
      <div className="mb-2.5 flex items-center justify-between gap-2">
        <div className="flex items-center gap-1.5 text-xs font-semibold text-ink">
          <GitBranch className="h-3.5 w-3.5 text-accent" aria-hidden="true" />
          <span>{t('documentFlow.title')}</span>
        </div>
        <span className="rounded border border-border bg-surface px-1.5 py-0.5 font-mono text-xs font-medium text-ink-muted">
          {flow}
        </span>
      </div>

      {query.isLoading ? (
        <div className="flex items-center gap-2 overflow-x-auto pb-1" role="status">
          {[0, 1, 2].map((idx) => (
            <Fragment key={idx}>
              <div className="h-20 min-w-[164px] shrink-0 animate-pulse rounded-md border border-border bg-surface p-2.5">
                <div className="mb-2 h-3 w-16 rounded bg-border" />
                <div className="mb-1.5 h-3.5 w-24 rounded bg-border" />
                <div className="h-3 w-20 rounded bg-border" />
              </div>
              {idx < 2 ? (
                <ArrowRight className="h-4 w-4 shrink-0 text-ink-muted/50" aria-hidden="true" />
              ) : null}
            </Fragment>
          ))}
          <span className="sr-only">{t('documentFlow.loading')}</span>
        </div>
      ) : query.isError ? (
        <p className="text-xs text-ink-muted">{t('documentFlow.error')}</p>
      ) : nodes.length === 0 ? (
        <p className="text-xs text-ink-muted">{t('documentFlow.empty')}</p>
      ) : (
        <div className="flex items-stretch gap-2 overflow-x-auto pb-1">
          {nodes.map((node, index) => {
            const displayRef = formatShortRef(node.docNo || node.id);
            const hasRoute = Boolean(node.route) && !node.isCurrent;
            const formattedDate = node.date ? formatDate(node.date, locale) : null;
            const formattedAmount = node.amount
              ? formatCurrency(node.amount, node.currency || 'IDR', locale)
              : null;

            const cardContent = (
              <>
                <div className="flex items-center justify-between gap-2">
                  <span className="font-mono text-xs font-semibold text-ink-muted">
                    {node.moduleCode}
                  </span>
                  <StatusBadge status={node.status} />
                </div>

                <div className="mt-1.5 flex items-center justify-between gap-1.5">
                  <span
                    className="truncate font-mono text-xs font-semibold text-ink"
                    title={node.docNo || node.id}
                  >
                    {displayRef}
                  </span>
                  {node.isCurrent ? (
                    <span className="shrink-0 rounded bg-accent/15 px-1.5 py-0.5 text-xs font-medium text-accent">
                      {t('documentFlow.current')}
                    </span>
                  ) : null}
                </div>

                {(formattedDate || formattedAmount) ? (
                  <div className="mt-1.5 flex items-center justify-between gap-2 border-t border-border/70 pt-1.5 text-xs text-ink-muted">
                    <span className="truncate">{formattedDate ?? ''}</span>
                    {formattedAmount ? (
                      <span className="shrink-0 font-mono font-medium text-ink tabular-nums">
                        {formattedAmount}
                      </span>
                    ) : null}
                  </div>
                ) : null}
              </>
            );

            return (
              <Fragment key={`${node.docType}-${node.id}-${index}`}>
                {hasRoute ? (
                  <button
                    type="button"
                    onClick={() => handleNodeClick(node)}
                    className={cn(
                      'flex min-w-[172px] max-w-[220px] shrink-0 flex-col justify-between rounded-md border border-border bg-surface p-2.5 text-left transition-colors',
                      'hover:border-accent hover:bg-bg-hover focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent'
                    )}
                  >
                    {cardContent}
                  </button>
                ) : (
                  <div
                    aria-current={node.isCurrent ? 'step' : undefined}
                    className={cn(
                      'flex min-w-[172px] max-w-[220px] shrink-0 flex-col justify-between rounded-md border p-2.5 text-left',
                      node.isCurrent
                        ? 'border-accent bg-surface ring-1 ring-accent/35'
                        : 'border-border bg-surface/80'
                    )}
                  >
                    {cardContent}
                  </div>
                )}

                {index < nodes.length - 1 ? (
                  <div className="flex shrink-0 items-center">
                    <ArrowRight
                      className="h-4 w-4 text-ink-muted"
                      aria-hidden="true"
                    />
                  </div>
                ) : null}
              </Fragment>
            );
          })}
        </div>
      )}
    </section>
  );
}
