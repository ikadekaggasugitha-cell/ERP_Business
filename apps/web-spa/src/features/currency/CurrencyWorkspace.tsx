import { useMemo, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { ArrowLeftRight, Coins, Globe2, Layers, Plus } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { Button } from '../../components/ui/Button';
import { KpiCard } from '../../components/ui/KpiCard';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../../components/ui/Tabs';
import { showApiError } from '../../lib/feature-utils';
import { useAuthStore } from '../../store/auth-store';
import { useUiStore } from '../../store/ui-store';
import {
  currencyQueryKeys,
  deleteCurrency,
  deleteExchangeRate,
  fetchCurrencies,
  fetchExchangeRates,
  fetchExchangeRateTypes,
} from './api';
import {
  CurrencyFormDialog,
  ExchangeRateFormDialog,
  RateTypeFormDialog,
} from './CurrencyDialogs';
import { CurrencyDetailDrawer, ExchangeRateDetailDrawer } from './CurrencyDrawers';
import { CurrenciesTab, ExchangeRatesTab } from './CurrencyTables';
import { FxConverterCard } from './FxConverterCard';
import type { CurrencyDto, ExchangeRateDto } from './types';

export function CurrencyWorkspace() {
  const queryClient = useQueryClient();
  const { t } = useTranslation();
  const locale = useUiStore((s) => s.locale);
  const numberLocale = locale === 'id' ? 'id-ID' : 'en-US';
  const canWrite = useAuthStore((s) => s.hasPermission)('currency:write');

  const [activeTab, setActiveTab] = useState('currencies');

  const [currPage, setCurrPage] = useState(1);
  const [currActiveFilter, setCurrActiveFilter] = useState('ALL');
  const [currSearch, setCurrSearch] = useState('');
  const [currDialogOpen, setCurrDialogOpen] = useState(false);
  const [editingCurrency, setEditingCurrency] = useState<CurrencyDto | null>(null);
  const [selectedCurrency, setSelectedCurrency] = useState<CurrencyDto | null>(null);
  const [confirmDeleteCurrency, setConfirmDeleteCurrency] = useState(false);

  const [rateTypeDialogOpen, setRateTypeDialogOpen] = useState(false);

  const [ratePage, setRatePage] = useState(1);
  const [rateTypeFilter, setRateTypeFilter] = useState('ALL');
  const [rateSearch, setRateSearch] = useState('');
  const [rateDialogOpen, setRateDialogOpen] = useState(false);
  const [editingRate, setEditingRate] = useState<ExchangeRateDto | null>(null);
  const [selectedRate, setSelectedRate] = useState<ExchangeRateDto | null>(null);
  const [confirmDeleteRate, setConfirmDeleteRate] = useState(false);

  const currenciesQuery = useQuery({
    queryKey: currencyQueryKeys.currenciesList({
      page: currPage,
      size: 50,
      isActive: currActiveFilter,
    }),
    queryFn: () => fetchCurrencies({ page: currPage, size: 50, isActive: currActiveFilter }),
  });

  const rateTypesQuery = useQuery({
    queryKey: currencyQueryKeys.rateTypesList({ page: 1, size: 50 }),
    queryFn: () => fetchExchangeRateTypes({ page: 1, size: 50 }),
  });

  const ratesQuery = useQuery({
    queryKey: currencyQueryKeys.ratesList({ page: ratePage, size: 25, type: rateTypeFilter }),
    queryFn: () => fetchExchangeRates({ page: ratePage, size: 25, type: rateTypeFilter }),
  });

  const currencies = useMemo(() => currenciesQuery.data?.items ?? [], [currenciesQuery.data]);
  const currPageMeta = currenciesQuery.data?.page ?? {
    number: currPage,
    size: 50,
    totalElements: currencies.length,
    totalPages: 1,
  };
  const rateTypes = useMemo(() => rateTypesQuery.data?.items ?? [], [rateTypesQuery.data]);
  const rates = useMemo(() => ratesQuery.data?.items ?? [], [ratesQuery.data]);
  const ratePageMeta = ratesQuery.data?.page ?? {
    number: ratePage,
    size: 25,
    totalElements: rates.length,
    totalPages: 1,
  };

  const filteredCurrencies = useMemo(() => {
    const q = currSearch.trim().toLowerCase();
    if (!q) return currencies;
    return currencies.filter(
      (c) =>
        c.code.toLowerCase().includes(q) ||
        c.name.toLowerCase().includes(q) ||
        (c.numericCode ?? '').toLowerCase().includes(q),
    );
  }, [currencies, currSearch]);

  const filteredRates = useMemo(() => {
    const q = rateSearch.trim().toLowerCase();
    if (!q) return rates;
    return rates.filter(
      (r) =>
        r.fromCurrency.toLowerCase().includes(q) ||
        r.toCurrency.toLowerCase().includes(q) ||
        r.rateTypeCode.toLowerCase().includes(q) ||
        r.rateTypeName.toLowerCase().includes(q),
    );
  }, [rates, rateSearch]);

  const activeCurrencyCount = useMemo(
    () => currencies.filter((c) => c.isActive).length,
    [currencies],
  );

  const deleteCurrencyMutation = useMutation({
    mutationFn: (curr: CurrencyDto) => deleteCurrency(curr.id, curr.rowVersion),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: currencyQueryKeys.currenciesAll });
      setConfirmDeleteCurrency(false);
      setSelectedCurrency(null);
      toast.success('Currency deleted');
    },
    onError: (err) =>
      showApiError(err, 'Unable to delete currency (system ISO-4217 entries are protected)'),
  });

  const deleteRateMutation = useMutation({
    mutationFn: (rate: ExchangeRateDto) => deleteExchangeRate(rate.id, rate.rowVersion),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: currencyQueryKeys.ratesAll });
      setConfirmDeleteRate(false);
      setSelectedRate(null);
      toast.success('Exchange rate removed');
    },
    onError: (err) => showApiError(err, 'Unable to delete exchange rate'),
  });

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <div className="flex items-center gap-2.5">
            <h1 className="text-2xl font-bold tracking-tight text-slate-900">
              {t('nav.currency')} & FX Triangulation
            </h1>
            <span className="inline-flex items-center gap-1.5 rounded-full bg-slate-100 px-2.5 py-0.5 text-xs font-semibold text-slate-700">
              <span
                className={`h-1.5 w-1.5 rounded-full ${
                  currenciesQuery.isError || ratesQuery.isError
                    ? 'bg-rose-500'
                    : currenciesQuery.isFetching || ratesQuery.isFetching
                      ? 'bg-amber-500'
                      : 'bg-emerald-500'
                }`}
              />
              SVC-007 · FX
            </span>
          </div>
          <p className="mt-1 text-sm text-slate-500">
            ISO-4217 multi-currency registry, SPOT/CLOSING/AVERAGE exchange rates, and FX triangulation.
          </p>
        </div>

        {canWrite && (
          <div className="flex flex-wrap items-center gap-2">
            <Button
              variant="outline"
              leftIcon={<Layers className="h-4 w-4" />}
              onClick={() => setRateTypeDialogOpen(true)}
            >
              New Rate Type
            </Button>
            <Button
              variant="outline"
              leftIcon={<Coins className="h-4 w-4" />}
              onClick={() => {
                setEditingCurrency(null);
                setCurrDialogOpen(true);
              }}
            >
              Add Currency
            </Button>
            <Button
              leftIcon={<Plus className="h-4 w-4" />}
              onClick={() => {
                setEditingRate(null);
                setRateDialogOpen(true);
              }}
            >
              New Exchange Rate
            </Button>
          </div>
        )}
      </div>

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <KpiCard
          label="Currencies"
          value={currPageMeta.totalElements}
          subtitle={`${activeCurrencyCount} active (includes system ISO-4217)`}
          accent="brand"
          icon={<Globe2 className="h-4 w-4" />}
          isLoading={currenciesQuery.isLoading}
        />
        <KpiCard
          label="Exchange Rate Quotes"
          value={ratePageMeta.totalElements}
          subtitle="Direct & anchor pairs"
          accent="sky"
          icon={<ArrowLeftRight className="h-4 w-4" />}
          isLoading={ratesQuery.isLoading}
        />
        <KpiCard
          label="Rate Types"
          value={rateTypes.length}
          subtitle={
            rateTypes.length > 0
              ? rateTypes.map((rt) => rt.code).join(' · ')
              : 'SPOT · CLOSING · AVERAGE'
          }
          accent="emerald"
          icon={<Layers className="h-4 w-4" />}
          isLoading={rateTypesQuery.isLoading}
        />
        <KpiCard
          label="Triangulation Engine"
          value="Active"
          subtitle="Identity, Direct, Inverse, Anchor"
          accent="amber"
          icon={<Coins className="h-4 w-4" />}
        />
      </div>

      <FxConverterCard currencies={currencies} rateTypes={rateTypes} />

      <Tabs value={activeTab} onValueChange={setActiveTab}>
        <TabsList variant="underline">
          <TabsTrigger value="currencies" variant="underline">
            Currencies ({currPageMeta.totalElements})
          </TabsTrigger>
          <TabsTrigger value="rates" variant="underline">
            Exchange Rates & Rate Types ({ratePageMeta.totalElements})
          </TabsTrigger>
        </TabsList>

        <TabsContent value="currencies">
          <CurrenciesTab
            currencies={filteredCurrencies}
            isLoading={currenciesQuery.isLoading}
            error={currenciesQuery.error}
            onRetry={() => void currenciesQuery.refetch()}
            search={currSearch}
            onSearchChange={setCurrSearch}
            activeFilter={currActiveFilter}
            onActiveFilterChange={setCurrActiveFilter}
            page={currPage}
            pageMeta={currPageMeta}
            onPageChange={setCurrPage}
            onSelect={(row) => {
              setConfirmDeleteCurrency(false);
              setSelectedCurrency(row);
            }}
          />
        </TabsContent>

        <TabsContent value="rates">
          <ExchangeRatesTab
            rates={filteredRates}
            rateTypes={rateTypes}
            numberLocale={numberLocale}
            isLoading={ratesQuery.isLoading}
            error={ratesQuery.error}
            onRetry={() => void ratesQuery.refetch()}
            search={rateSearch}
            onSearchChange={setRateSearch}
            typeFilter={rateTypeFilter}
            onTypeFilterChange={setRateTypeFilter}
            page={ratePage}
            pageMeta={ratePageMeta}
            onPageChange={setRatePage}
            onSelect={(row) => {
              setConfirmDeleteRate(false);
              setSelectedRate(row);
            }}
          />
        </TabsContent>
      </Tabs>

      <CurrencyDetailDrawer
        currency={selectedCurrency}
        canWrite={canWrite}
        confirmDelete={confirmDeleteCurrency}
        isDeleting={deleteCurrencyMutation.isPending}
        onConfirmDeleteChange={setConfirmDeleteCurrency}
        onClose={() => {
          setConfirmDeleteCurrency(false);
          setSelectedCurrency(null);
        }}
        onDelete={(curr) => deleteCurrencyMutation.mutate(curr)}
        onEdit={(curr) => {
          setSelectedCurrency(null);
          setEditingCurrency(curr);
          setCurrDialogOpen(true);
        }}
      />

      <ExchangeRateDetailDrawer
        rate={selectedRate}
        numberLocale={numberLocale}
        canWrite={canWrite}
        confirmDelete={confirmDeleteRate}
        isDeleting={deleteRateMutation.isPending}
        onConfirmDeleteChange={setConfirmDeleteRate}
        onClose={() => {
          setConfirmDeleteRate(false);
          setSelectedRate(null);
        }}
        onDelete={(rate) => deleteRateMutation.mutate(rate)}
        onEdit={(rate) => {
          setSelectedRate(null);
          setEditingRate(rate);
          setRateDialogOpen(true);
        }}
      />

      <CurrencyFormDialog
        open={currDialogOpen}
        onOpenChange={setCurrDialogOpen}
        editingCurrency={editingCurrency}
      />

      <RateTypeFormDialog open={rateTypeDialogOpen} onOpenChange={setRateTypeDialogOpen} />

      <ExchangeRateFormDialog
        open={rateDialogOpen}
        onOpenChange={setRateDialogOpen}
        editingRate={editingRate}
        currencies={currencies}
        rateTypes={rateTypes}
      />
    </div>
  );
}
