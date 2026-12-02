// Shared bank statement amount & date parser for content/bank-extractor.js and sandbox/sandbox.js.
(function (root) {
  'use strict';

  function normalizeSingleSeparator(cleaned, sep) {
    const parts = cleaned.split(sep);
    if (parts.length !== 2) {
      return cleaned.split(sep).join('');
    }
    if (parts[1].length === 3 && parts[0].length <= 3) {
      return parts[0] + parts[1];
    }
    return sep === ',' ? `${parts[0]}.${parts[1]}` : cleaned;
  }

  /**
   * Parse Indonesian (1.234.567,89 / 1234,56) and international (1,234.56 / 1234.56) currency amounts.
   */
  function parseAmount(raw) {
    if (!raw || String(raw).trim() === '' || String(raw).trim() === '-') return 0;

    let cleaned = String(raw).replace(/[Rp\s]/gi, '').trim();
    if (!cleaned || cleaned === '-') return 0;

    const isNegative = cleaned.startsWith('-') || /^\(.*\)$/.test(cleaned);
    cleaned = cleaned.replace(/[()\-]/g, '').trim();

    const hasComma = cleaned.includes(',');
    const hasDot = cleaned.includes('.');

    if (hasComma && hasDot) {
      cleaned =
        cleaned.lastIndexOf(',') > cleaned.lastIndexOf('.')
          ? cleaned.replace(/\./g, '').replace(',', '.')
          : cleaned.replace(/,/g, '');
    } else if (hasComma) {
      cleaned = normalizeSingleSeparator(cleaned, ',');
    } else if (hasDot) {
      cleaned = normalizeSingleSeparator(cleaned, '.');
    }

    const value = parseFloat(cleaned);
    if (isNaN(value)) return 0;
    return isNegative ? -value : value;
  }

  /**
   * Normalize DD/MM/YYYY, DD-MM-YYYY, and DD MMM YYYY dates to YYYY-MM-DD.
   */
  function normalizeDate(raw) {
    if (!raw) return '';

    const ddmmyyyy = raw.match(/(\d{1,2})[/\-.](\d{1,2})[/\-.](\d{4})/);
    if (ddmmyyyy) {
      const [, day, month, year] = ddmmyyyy;
      return `${year}-${month.padStart(2, '0')}-${day.padStart(2, '0')}`;
    }

    const months = {
      jan: '01', feb: '02', mar: '03', apr: '04', mei: '05', may: '05',
      jun: '06', jul: '07', agu: '08', aug: '08', sep: '09', okt: '10',
      oct: '10', nov: '11', des: '12', dec: '12',
    };
    const dmy = raw.match(/(\d{1,2})\s+([a-zA-Z]{3})\s+(\d{4})/);
    if (dmy) {
      const [, day, mon, year] = dmy;
      const mm = months[mon.toLowerCase().substring(0, 3)] || '01';
      return `${year}-${mm}-${day.padStart(2, '0')}`;
    }

    return raw;
  }

  const api = { normalizeSingleSeparator, parseAmount, normalizeDate };

  if (root) {
    root.ErpBankParser = api;
  }
  if (typeof module !== 'undefined' && module.exports) {
    module.exports = api;
  }
})(typeof globalThis !== 'undefined' ? globalThis : this);
