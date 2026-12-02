// ============================================================
// sandbox/sandbox.js
// Sandboxed execution context for parsing third-party HTML/documents
// Runs inside an <iframe> with strict CSP — no access to Chrome APIs
// Communication via window.postMessage only
// Ref: ADR-012 (Chrome Extension Companion)
// ============================================================

(function () {
  'use strict';

  /**
   * Parse bank statement HTML table rows into structured JSON.
   * Handles common internet banking table formats.
   *
   * @param {string} html - Raw HTML string containing transaction tables
   * @returns {Array<Object>} Parsed transaction objects
   */
  function parseBankStatementHTML(html) {
    if (typeof DOMParser === 'undefined') return [];
    const parser = new DOMParser();
    const doc = parser.parseFromString(html, 'text/html');
    const transactions = [];

    // Find all table rows across any table on the page
    const tables = doc.querySelectorAll('table');

    for (const table of tables) {
      const rows = table.querySelectorAll('tr');
      if (rows.length < 2) continue; // Skip tables without data rows

      // Detect header row to map column indices
      const headerRow = rows[0];
      const headers = Array.from(headerRow.querySelectorAll('th, td')).map(
        (cell) => cell.textContent.trim().toLowerCase()
      );

      const columnMap = detectColumnMapping(headers);
      if (!columnMap) continue; // Skip tables that don't look like transaction data

      // Parse data rows
      for (let i = 1; i < rows.length; i++) {
        const cells = rows[i].querySelectorAll('td');
        if (cells.length < 3) continue; // Skip rows with too few columns

        const transaction = extractTransaction(cells, columnMap);
        if (transaction) {
          transactions.push(transaction);
        }
      }
    }

    return transactions;
  }

  /**
   * Detect column mapping from header text.
   * Returns an object mapping semantic names to column indices.
   */
  function detectColumnMapping(headers) {
    const map = { date: -1, description: -1, debit: -1, credit: -1, balance: -1 };

    const patterns = {
      date: /tanggal|date|tgl|posting/i,
      description: /keterangan|description|desc|uraian|narasi|remark/i,
      debit: /debit|debet|keluar|withdrawal|mutasi\s*db/i,
      credit: /kredit|credit|masuk|deposit|mutasi\s*cr/i,
      balance: /saldo|balance|sisa/i,
    };

    headers.forEach((header, idx) => {
      for (const [key, regex] of Object.entries(patterns)) {
        if (regex.test(header) && map[key] === -1) {
          map[key] = idx;
        }
      }
    });

    // At minimum we need both date and description to consider it valid
    if (map.date === -1 || map.description === -1) return null;

    return map;
  }

  /**
   * Extract a transaction object from table cells using the column map.
   */
  function extractTransaction(cells, columnMap) {
    const getText = (idx) =>
      idx >= 0 && idx < cells.length ? cells[idx].textContent.trim() : '';

    const rawDate = getText(columnMap.date);
    const description = getText(columnMap.description);

    if (!description) return null;

    return {
      date: normalizeDate(rawDate),
      description: description,
      debit: parseAmount(getText(columnMap.debit)),
      credit: parseAmount(getText(columnMap.credit)),
      balance: parseAmount(getText(columnMap.balance)),
    };
  }

  const { parseAmount, normalizeDate } =
    (typeof globalThis !== 'undefined' && globalThis.ErpBankParser) ||
    (typeof require === 'function' ? require('../content/bank-parser.js') : {});

  function replyWithParsedTable(event, targetOrigin, html, responseType, dataKey) {
    try {
      const transactions = parseBankStatementHTML(html || '');
      event.source.postMessage(
        {
          type: responseType,
          success: true,
          [dataKey]: transactions,
          count: transactions.length,
        },
        targetOrigin
      );
    } catch (err) {
      event.source.postMessage(
        {
          type: responseType,
          success: false,
          error: err.message,
          [dataKey]: [],
          count: 0,
        },
        targetOrigin
      );
    }
  }

  // --- Message listener: receive data from parent (side panel) ---
  if (typeof window !== 'undefined' && window.addEventListener) {
    window.addEventListener('message', (event) => {
      if (window.parent !== window && event.source !== window.parent) return;

      const targetOrigin = event.origin && event.origin !== 'null' ? event.origin : '*';
      const { type, payload } = event.data || {};

      if (type === 'PARSE_BANK_STATEMENT') {
        replyWithParsedTable(event, targetOrigin, payload?.html, 'BANK_STATEMENT_PARSED', 'transactions');
        return;
      }
    });
  }

  if (typeof module !== 'undefined' && module.exports) {
    module.exports = {
      parseBankStatementHTML,
      detectColumnMapping,
      normalizeDate,
      parseAmount,
    };
  }

  if (typeof console !== 'undefined' && console.log) {
    console.log('[ERP Companion] Sandbox loaded — isolated parsing context ready.');
  }
})();
