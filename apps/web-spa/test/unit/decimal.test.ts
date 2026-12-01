import { describe, expect, it } from 'vitest';
import {
  Decimal,
  addDecimals,
  divideDecimals,
  formatCurrency,
  formatRate,
  isNonNegativeDecimal,
  isNonZeroDecimal,
  isPositiveDecimal,
  multiplyDecimals,
  subtractDecimals,
  sumLineAmounts,
  sumQtyUnitPriceLines,
} from '../../src/lib/decimal';
import * as utils from '../../src/lib/utils';

describe('Fixed-point Decimal Engine', () => {
  it('handles addition, subtraction, multiplication, and division without float drift', () => {
    expect(addDecimals('0.1', '0.2', 2)).toBe('0.30');
    expect(subtractDecimals('1000.00', '0.01', 2)).toBe('999.99');
    expect(multiplyDecimals('19.99', '100', 2)).toBe('1999.00');
    expect(divideDecimals('100', '3', 4)).toBe('33.3333');
    expect(() => divideDecimals('10', '0', 2)).toThrow('Division by zero');
  });

  it('supports comparison helpers and summation on Decimal instances', () => {
    const a = new Decimal('1500.25');
    const b = new Decimal('1500.2500');
    const c = new Decimal('2500.00');

    expect(a.equals(b)).toBe(true);
    expect(c.gt(a)).toBe(true);
    expect(a.lt(c)).toBe(true);
    expect(Decimal.sum(['100.10', '200.20', '-50.05'], 2).toString(2)).toBe('250.25');
  });

  it('formats currency and FX rates in both id-ID and en-US locales', () => {
    expect(formatCurrency('1250000.5', 'IDR', 'id')).toBe('Rp\u00a01.250.000,50');
    expect(formatCurrency('1250000.5', 'IDR', 'en')).toBe('Rp\u00a01,250,000.50');
    expect(formatRate('16250.5000', 'id')).toBe('16.250,5000');
    expect(formatRate('16250.5000', 'en')).toBe('16,250.5000');
  });

  it('expands scientific notation inputs accurately without float corruption', () => {
    expect(addDecimals('1e-7', '0.0000002', 7)).toBe('0.0000003');
    expect(addDecimals('1.5e2', '25', 2)).toBe('175.00');
    expect(formatRate(1e-4, 'id')).toBe('0,0001');
    expect(new Decimal('1e-4').equals('0.0001')).toBe(true);
  });

  it('validates positive, non-negative, and non-zero decimal strings accurately', () => {
    expect(isPositiveDecimal('1')).toBe(true);
    expect(isPositiveDecimal('0.00000000000000000001')).toBe(true);
    expect(isPositiveDecimal(' 42.50 ')).toBe(true);
    expect(isPositiveDecimal('0')).toBe(false);
    expect(isPositiveDecimal('0.0000')).toBe(false);
    expect(isPositiveDecimal('-1')).toBe(false);
    expect(isPositiveDecimal('')).toBe(false);
    expect(isPositiveDecimal('NaN')).toBe(false);
    expect(isPositiveDecimal('Infinity')).toBe(false);
    expect(isPositiveDecimal('1e5')).toBe(false);
    expect(isPositiveDecimal('1,000')).toBe(false);
    expect(isPositiveDecimal('12.')).toBe(false);

    expect(isNonNegativeDecimal('0')).toBe(true);
    expect(isNonNegativeDecimal('0.00')).toBe(true);
    expect(isNonNegativeDecimal('125.75')).toBe(true);
    expect(isNonNegativeDecimal('-0')).toBe(false);
    expect(isNonNegativeDecimal('-0.01')).toBe(false);
    expect(isNonNegativeDecimal('abc')).toBe(false);

    expect(isNonZeroDecimal('0.0001')).toBe(true);
    expect(isNonZeroDecimal('-0.0001')).toBe(true);
    expect(isNonZeroDecimal('-1500')).toBe(true);
    expect(isNonZeroDecimal('0')).toBe(false);
    expect(isNonZeroDecimal('-0.00')).toBe(false);
    expect(isNonZeroDecimal('')).toBe(false);
    expect(isNonZeroDecimal('Infinity')).toBe(false);
  });

  it('sums line amounts with exact fixed-point precision and ignores invalid inputs', () => {
    expect(sumLineAmounts([])).toBe('0.00');
    expect(sumLineAmounts([], 4)).toBe('0.0000');
    expect(sumLineAmounts([{ amount: '0.1' }, { amount: '0.2' }])).toBe('0.30');
    expect(
      sumLineAmounts([{ amount: '14250000000.0000' }, { amount: '8500000000.0000' }], 4)
    ).toBe('22750000000.0000');
    expect(
      sumLineAmounts([{ amount: '0.004' }, { amount: '0.004' }], 2)
    ).toBe('0.01');
    expect(
      sumLineAmounts([
        { amount: '100.25' },
        { amount: '' },
        { amount: 'abc' },
        { amount: '-50' },
        { amount: '49.75' },
      ])
    ).toBe('150.00');
  });

  it('sums quantity * unitPrice lines accurately across quantity, qty, and orderQty shapes', () => {
    expect(sumQtyUnitPriceLines([])).toBe('0.00');
    expect(
      sumQtyUnitPriceLines([
        { quantity: '0.1', unitPrice: '0.2' },
        { qty: '3', unitPrice: '19.99' },
        { orderQty: '2', unitPrice: '5.01' },
      ])
    ).toBe('70.01');
    expect(
      sumQtyUnitPriceLines([{ orderQty: '100000000', unitPrice: '16250.2550' }], 2)
    ).toBe('1625025500000.00');
    expect(
      sumQtyUnitPriceLines([
        { quantity: '1.5', unitPrice: '0.005' },
        { quantity: '1.5', unitPrice: '0.005' },
      ], 2)
    ).toBe('0.02');
    expect(
      sumQtyUnitPriceLines([
        { quantity: '10', unitPrice: '0' },
        { quantity: '-2', unitPrice: '100' },
        { quantity: 'bad', unitPrice: '100' },
        { quantity: '2', unitPrice: '25.125' },
      ], 4)
    ).toBe('50.2500');
  });

  it('re-exports all new decimal helpers from utils.ts', () => {
    expect(utils.isPositiveDecimal).toBe(isPositiveDecimal);
    expect(utils.isNonNegativeDecimal).toBe(isNonNegativeDecimal);
    expect(utils.isNonZeroDecimal).toBe(isNonZeroDecimal);
    expect(utils.sumLineAmounts).toBe(sumLineAmounts);
    expect(utils.sumQtyUnitPriceLines).toBe(sumQtyUnitPriceLines);
  });
});
