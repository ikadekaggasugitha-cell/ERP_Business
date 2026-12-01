import * as React from 'react';
import { toast } from 'sonner';
import { AppDialog } from '@/components/ui/AppDialog';
import { Button } from '@/components/ui/Button';
import { FormField } from '@/components/ui/FormField';
import { Input } from '@/components/ui/Input';
import { Select } from '@/components/ui/Select';
import { formatCurrency } from '@/lib/decimal';
import { showApiError, todayIso } from '@/lib/feature-utils';
import type { AppLocale } from '@/types';
import {
  useCreateCategoryMutation,
  useCreateFixedAssetMutation,
  useDepreciateAssetMutation,
  useDisposeAssetMutation,
  type AssetCategoryDto,
  type FixedAssetDto,
} from './fixedasset-api';

const ZERO_UUID = '00000000-0000-0000-0000-000000000001';

const DEPRECIATION_METHOD_OPTIONS = [
  { value: 'StraightLine', label: 'Straight Line' },
  { value: 'DecliningBalance', label: 'Declining Balance' },
  { value: 'UnitsOfProduction', label: 'Units of Production' },
];

interface CreateCategoryDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

export function CreateCategoryDialog({ open, onOpenChange }: CreateCategoryDialogProps) {
  const [catCode, setCatCode] = React.useState('');
  const [catName, setCatName] = React.useState('');
  const [catMethod, setCatMethod] = React.useState('StraightLine');
  const [catLife, setCatLife] = React.useState('60');
  const createCat = useCreateCategoryMutation();

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      await createCat.mutateAsync({
        code: catCode.trim(),
        name: catName.trim(),
        defaultDepreciationMethod: catMethod,
        defaultUsefulLifeMonths: Number(catLife) || 60,
      });
      toast.success('Asset category created');
      onOpenChange(false);
      setCatCode('');
      setCatName('');
    } catch (err) {
      showApiError(err, 'Failed to create category');
    }
  };

  return (
    <AppDialog open={open} onOpenChange={onOpenChange} title="Create Asset Category">
      <form onSubmit={handleSubmit} className="space-y-4">
        <FormField label="Code" htmlFor="faCatCode" required>
          <Input id="faCatCode" value={catCode} onChange={(e) => setCatCode(e.target.value)} placeholder="BLDG" required />
        </FormField>
        <FormField label="Name" htmlFor="faCatName" required>
          <Input id="faCatName" value={catName} onChange={(e) => setCatName(e.target.value)} placeholder="Buildings & Structures" required />
        </FormField>
        <div className="grid grid-cols-2 gap-3">
          <FormField label="Default Method" htmlFor="faCatMethod">
            <Select id="faCatMethod" value={catMethod} onValueChange={setCatMethod} options={DEPRECIATION_METHOD_OPTIONS} />
          </FormField>
          <FormField label="Useful Life (Months)" htmlFor="faCatLife">
            <Input id="faCatLife" type="number" min={1} value={catLife} onChange={(e) => setCatLife(e.target.value)} />
          </FormField>
        </div>
        <div className="flex justify-end gap-2">
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>Cancel</Button>
          <Button type="submit" variant="primary" isLoading={createCat.isPending}>Create</Button>
        </div>
      </form>
    </AppDialog>
  );
}

interface CreateFixedAssetDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  orgId: string | undefined;
  categories: AssetCategoryDto[];
}

export function CreateFixedAssetDialog({
  open,
  onOpenChange,
  orgId,
  categories,
}: CreateFixedAssetDialogProps) {
  const [assetNo, setAssetNo] = React.useState('');
  const [assetName, setAssetName] = React.useState('');
  const [assetCategoryId, setAssetCategoryId] = React.useState('');
  const [acqDate, setAcqDate] = React.useState(todayIso);
  const [acqCost, setAcqCost] = React.useState('100000000');
  const [salvageVal, setSalvageVal] = React.useState('0');
  const [usefulLife, setUsefulLife] = React.useState('60');
  const [depMethod, setDepMethod] = React.useState('StraightLine');
  const createAsset = useCreateFixedAssetMutation();

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!orgId) return;
    try {
      await createAsset.mutateAsync({
        assetNo: assetNo.trim(),
        name: assetName.trim(),
        assetCategoryId: assetCategoryId || categories[0]?.id || ZERO_UUID,
        financialOrganizationRef: orgId,
        acquisitionDate: acqDate,
        acquisitionCost: acqCost,
        salvageValue: salvageVal,
        usefulLifeMonths: Number(usefulLife) || 60,
        depreciationMethod: depMethod,
        assetAccountId: ZERO_UUID,
        accumDepreciationAccountId: ZERO_UUID,
        depreciationExpenseAccountId: ZERO_UUID,
      });
      toast.success('Fixed asset draft created');
      onOpenChange(false);
      setAssetNo('');
      setAssetName('');
    } catch (err) {
      showApiError(err, 'Failed to create fixed asset');
    }
  };

  return (
    <AppDialog open={open} onOpenChange={onOpenChange} title="Register Fixed Asset">
      <form onSubmit={handleSubmit} className="space-y-3">
        <div className="grid grid-cols-2 gap-3">
          <FormField label="Asset No" htmlFor="faNo" required>
            <Input id="faNo" value={assetNo} onChange={(e) => setAssetNo(e.target.value)} placeholder="FA-2026-001" required />
          </FormField>
          <FormField label="Category" htmlFor="faCat" required>
            <Select
              id="faCat"
              value={assetCategoryId || categories[0]?.id || ''}
              onValueChange={setAssetCategoryId}
              options={categories.map((c) => ({ value: c.id, label: `${c.code} · ${c.name}` }))}
            />
          </FormField>
        </div>
        <FormField label="Asset Name" htmlFor="faName" required>
          <Input id="faName" value={assetName} onChange={(e) => setAssetName(e.target.value)} placeholder="Tower A HVAC Chiller" required />
        </FormField>
        <div className="grid grid-cols-3 gap-3">
          <FormField label="Acquisition Date" htmlFor="faAcqDate" required>
            <Input id="faAcqDate" type="date" value={acqDate} onChange={(e) => setAcqDate(e.target.value)} required />
          </FormField>
          <FormField label="Acquisition Cost" htmlFor="faCost" required>
            <Input id="faCost" value={acqCost} onChange={(e) => setAcqCost(e.target.value)} required />
          </FormField>
          <FormField label="Salvage Value" htmlFor="faSalvage">
            <Input id="faSalvage" value={salvageVal} onChange={(e) => setSalvageVal(e.target.value)} />
          </FormField>
        </div>
        <div className="grid grid-cols-2 gap-3">
          <FormField label="Method" htmlFor="faMethod">
            <Select id="faMethod" value={depMethod} onValueChange={setDepMethod} options={DEPRECIATION_METHOD_OPTIONS} />
          </FormField>
          <FormField label="Useful Life (Months)" htmlFor="faLife">
            <Input id="faLife" type="number" min={1} value={usefulLife} onChange={(e) => setUsefulLife(e.target.value)} />
          </FormField>
        </div>
        <div className="flex justify-end gap-2 pt-2">
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>Cancel</Button>
          <Button type="submit" variant="primary" isLoading={createAsset.isPending}>Create Draft</Button>
        </div>
      </form>
    </AppDialog>
  );
}

interface DepreciateAssetDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  asset: FixedAssetDto | null;
  currency: string;
  locale: AppLocale;
  onCompleted: () => void;
}

export function DepreciateAssetDialog({
  open,
  onOpenChange,
  asset,
  currency,
  locale,
  onCompleted,
}: DepreciateAssetDialogProps) {
  const [fiscalPeriodRef, setFiscalPeriodRef] = React.useState(ZERO_UUID);
  const [runDate, setRunDate] = React.useState(todayIso);
  const depreciate = useDepreciateAssetMutation();

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!asset) return;
    try {
      const res = await depreciate.mutateAsync({
        id: asset.id,
        rowVersion: asset.rowVersion,
        fiscalPeriodRef,
        runDate,
      });
      toast.success(`Depreciation posted: ${formatCurrency(res.depreciationAmount, currency, locale)}`);
      onOpenChange(false);
      onCompleted();
    } catch (err) {
      showApiError(err, 'Depreciation failed');
    }
  };

  return (
    <AppDialog open={open} onOpenChange={onOpenChange} title="Post Monthly Depreciation" size="sm">
      <form onSubmit={handleSubmit} className="space-y-4">
        <FormField label="Fiscal Period UUID" htmlFor="depPeriod" required>
          <Input id="depPeriod" value={fiscalPeriodRef} onChange={(e) => setFiscalPeriodRef(e.target.value)} required />
        </FormField>
        <FormField label="Run Date" htmlFor="depDate" required>
          <Input id="depDate" type="date" value={runDate} onChange={(e) => setRunDate(e.target.value)} required />
        </FormField>
        <div className="flex justify-end gap-2">
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>Cancel</Button>
          <Button type="submit" variant="primary" isLoading={depreciate.isPending}>Post Depreciation</Button>
        </div>
      </form>
    </AppDialog>
  );
}

interface DisposeAssetDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  asset: FixedAssetDto | null;
  onCompleted: () => void;
}

export function DisposeAssetDialog({
  open,
  onOpenChange,
  asset,
  onCompleted,
}: DisposeAssetDialogProps) {
  const [disposalDate, setDisposalDate] = React.useState(todayIso);
  const [proceedsAmount, setProceedsAmount] = React.useState('0');
  const dispose = useDisposeAssetMutation();

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!asset) return;
    try {
      await dispose.mutateAsync({
        id: asset.id,
        rowVersion: asset.rowVersion,
        transactionDate: disposalDate,
        proceedsAmount,
      });
      toast.success(`Asset ${asset.assetNo} disposed`);
      onOpenChange(false);
      onCompleted();
    } catch (err) {
      showApiError(err, 'Disposal failed');
    }
  };

  return (
    <AppDialog open={open} onOpenChange={onOpenChange} title="Dispose Fixed Asset" size="sm">
      <form onSubmit={handleSubmit} className="space-y-4">
        <FormField label="Disposal Date" htmlFor="dispDate" required>
          <Input id="dispDate" type="date" value={disposalDate} onChange={(e) => setDisposalDate(e.target.value)} required />
        </FormField>
        <FormField label="Proceeds Amount" htmlFor="dispProceeds" required>
          <Input id="dispProceeds" value={proceedsAmount} onChange={(e) => setProceedsAmount(e.target.value)} required />
        </FormField>
        <div className="flex justify-end gap-2">
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>Cancel</Button>
          <Button type="submit" variant="danger" isLoading={dispose.isPending}>Confirm Disposal</Button>
        </div>
      </form>
    </AppDialog>
  );
}
