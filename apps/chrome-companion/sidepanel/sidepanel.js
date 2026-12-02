// ERP Enterprise Companion — Side Panel Logic (Manifest V3)
// Complies with MV3 strict CSP: no inline scripts, no inline onclick handlers.

const DEFAULT_API_URL = 'http://localhost:8000/api/v1';
const DEFAULT_ORG_ID = '11111111-1111-1111-1111-111111111111';

let pendingDocs = [];
let activeRejectId = null;
let taxInvoices = [];

// --- DOM & Messaging Helpers ---

function $(id) {
  return document.getElementById(id);
}

function getInputValue(id, fallback = '') {
  return $(id)?.value.trim() || fallback;
}

function setInputValue(id, value) {
  const el = $(id);
  if (el) el.value = value;
}

function onClick(id, handler) {
  $(id)?.addEventListener('click', handler);
}

function sendRuntimeMessage(message) {
  return chrome.runtime.sendMessage(message);
}

async function sendToActiveTab(message) {
  const [activeTab] = await chrome.tabs.query({ active: true, currentWindow: true });
  if (!activeTab?.id) {
    showToast('Tidak ada tab aktif.', 'error');
    return { hasTab: false, response: null };
  }
  const response = await chrome.tabs.sendMessage(activeTab.id, message);
  return { hasTab: true, response };
}

function refreshSessionData() {
  return Promise.all([loadConnectionStatus(), loadTaxInvoices(), loadPendingApprovals()]);
}

function escapeHtml(str) {
  return String(str ?? '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;');
}

// --- Pure DTO Formatters ---

function mapTaxInvoiceToAutofillPayload(inv = {}) {
  return {
    invoiceNo: inv.sourceDocumentRef || inv.invoiceNo || inv.efakturNo || inv.id || '',
    customerNPWP: inv.customerNPWP || inv.npwp || '',
    customerName: inv.customerName || inv.counterpartyName || '',
    customerAddress: inv.customerAddress || '',
    dppAmount: inv.baseAmount ?? inv.dppAmount ?? '',
    ppnAmount: inv.taxAmount ?? inv.ppnAmount ?? '',
    taxInvoiceDate:
      inv.taxInvoiceDate || (typeof inv.createdAt === 'string' ? inv.createdAt.slice(0, 10) : ''),
  };
}

function formatTaxInvoiceOptionLabel(inv = {}) {
  const ref = inv.sourceDocumentRef || inv.efakturNo || inv.id || 'Faktur';
  const dpp = inv.baseAmount ?? inv.dppAmount ?? '0';
  const ppn = inv.taxAmount ?? inv.ppnAmount ?? '0';
  const status = inv.efakturStatus || 'DRAFT';
  return `${ref} — DPP ${dpp} / PPN ${ppn} (${status})`;
}

// --- Navigation Tabs ---

function initTabs() {
  const tabBtns = document.querySelectorAll('.tab-btn');
  tabBtns.forEach((btn) => {
    btn.addEventListener('click', () => {
      tabBtns.forEach((b) => b.classList.remove('active'));
      document.querySelectorAll('.tab-pane').forEach((p) => p.classList.remove('active'));
      btn.classList.add('active');
      $(`tab-${btn.dataset.tab}`)?.classList.add('active');
    });
  });
}

// --- Approvals Event Handlers ---

async function onRefreshClick() {
  showToast('Menyinkronkan data dengan Kong Gateway...', 'info');
  const resp = await sendRuntimeMessage({ action: 'SYNC_NOW' });
  if (resp?.success) {
    pendingDocs = resp.docs || [];
    renderPendingApprovals();
    updateLastSyncLabel(resp.lastSyncTime);
    showToast('Data berhasil diperbarui.', 'success');
  } else {
    showToast(resp?.error || 'Gagal sinkronisasi data.', 'error');
  }
  await Promise.all([loadTaxInvoices(), loadConnectionStatus()]);
}

async function onApprovalsListClick(event) {
  const button = event.target.closest('button[data-action]');
  if (!button) return;

  const { action, docId } = button.dataset;
  if (!docId) return;

  if (action === 'approve') {
    await handleApprove(docId);
  } else if (action === 'open-reject') {
    activeRejectId = activeRejectId === docId ? null : docId;
    renderPendingApprovals();
  } else if (action === 'cancel-reject') {
    activeRejectId = null;
    renderPendingApprovals();
  } else if (action === 'confirm-reject') {
    const reason = getInputValue(`reject-reason-${docId}`, 'Data dokumen tidak lengkap / revisi');
    await handleReject(docId, reason);
  }
}

function bindApprovalListeners() {
  onClick('refreshBtn', onRefreshClick);
  onClick('approvalsList', onApprovalsListClick);
}

// --- Tax (e-Faktur / DJP) Event Handlers ---

async function onInjectTaxClick() {
  const selected = getSelectedTaxInvoice();
  if (!selected) {
    showToast('Pilih faktur pajak live dari tax-service terlebih dahulu.', 'error');
    return;
  }

  const payload = mapTaxInvoiceToAutofillPayload(selected);
  const labelRef = payload.invoiceNo || selected.id;

  try {
    const { hasTab, response } = await sendToActiveTab({ action: 'INJECT_TAX_INVOICE', payload });
    if (!hasTab) return;
    if (response?.success) {
      showToast(
        `Data faktur ${labelRef} (${response.filled?.length || 0} kolom) berhasil diinjeksi!`,
        'success'
      );
    } else {
      showToast('Kolom formulir e-Faktur tidak ditemukan pada halaman ini.', 'error');
    }
  } catch (err) {
    console.warn('[ERP Companion] Tax content script unreachable:', err);
    showToast('Buka halaman resmi DJP Online (pajak.go.id) untuk menginjeksi faktur.', 'error');
  }
}

async function onScanFieldsClick() {
  try {
    const { hasTab, response } = await sendToActiveTab({ action: 'SCAN_FIELDS' });
    if (!hasTab) return;
    const detected = response?.detected || [];
    if (detected.length > 0) {
      showToast(`Terdeteksi ${detected.length} kolom: ${detected.join(', ')}`, 'success');
    } else {
      showToast('Tidak ada kolom e-Faktur yang terdeteksi di tab ini.', 'info');
    }
  } catch {
    showToast('Buka halaman DJP Online (pajak.go.id) untuk memindai formulir.', 'error');
  }
}

async function onExtractConfirmationClick() {
  try {
    const { hasTab, response } = await sendToActiveTab({ action: 'EXTRACT_TAX_CONFIRMATION' });
    if (!hasTab) return;
    const confirmation = response?.confirmation;
    if (confirmation?.nsfp || confirmation?.ntte) {
      if (confirmation.nsfp) setInputValue('efakturNoInput', confirmation.nsfp);
      if (confirmation.ntte) setInputValue('ntteInput', confirmation.ntte);
      showToast('Konfirmasi NSFP/NTTE berhasil diambil dari halaman DJP.', 'success');
    } else {
      showToast('NSFP atau NTTE tidak ditemukan pada halaman tab aktif.', 'info');
    }
  } catch {
    showToast('Buka halaman konfirmasi DJP Online (pajak.go.id) untuk mengambil NSFP/NTTE.', 'error');
  }
}

async function onReportTaxClick() {
  const selected = getSelectedTaxInvoice();
  if (!selected) {
    showToast('Pilih faktur pajak yang akan dilaporkan terlebih dahulu.', 'error');
    return;
  }

  const resp = await sendRuntimeMessage({
    action: 'REPORT_TAX_INVOICE',
    payload: {
      id: selected.id,
      rowVersion: selected.rowVersion,
      efakturNo: getInputValue('efakturNoInput', selected.efakturNo || ''),
      ntte: getInputValue('ntteInput'),
    },
  });

  if (resp?.success) {
    showToast(resp.message || 'Faktur pajak berhasil dilaporkan ke ERP.', 'success');
    setInputValue('ntteInput', '');
    await loadTaxInvoices();
  } else {
    showToast(resp?.error || 'Gagal melaporkan faktur pajak ke tax-service.', 'error');
  }
}

function bindTaxListeners() {
  onClick('reloadTaxInvoicesBtn', loadTaxInvoices);
  $('invoiceSelect')?.addEventListener('change', syncSelectedTaxInvoiceFields);
  onClick('injectTaxBtn', onInjectTaxClick);
  onClick('scanFieldsBtn', onScanFieldsClick);
  onClick('extractConfirmationBtn', onExtractConfirmationClick);
  onClick('reportTaxBtn', onReportTaxClick);
}

// --- Bank Extractor & Sandbox Event Handlers ---

async function onExtractBankClick() {
  try {
    const { hasTab, response: extracted } = await sendToActiveTab({
      action: 'EXTRACT_BANK_STATEMENT',
    });
    if (!hasTab) return;

    if (!extracted?.success) {
      showToast('Gagal membaca tabel mutasi bank pada halaman ini.', 'error');
      return;
    }

    if ((extracted.transactions || []).length === 0) {
      showToast('Tabel transaksi tidak ditemukan di halaman bank ini.', 'info');
      return;
    }

    const saved = await sendRuntimeMessage({
      action: 'BANK_STATEMENT_EXTRACTED',
      transactions: extracted.transactions,
      bankName: extracted.bankName,
      accountNumber: extracted.accountNumber,
    });

    if (saved?.success && saved.extraction) {
      renderBankSummary(saved.extraction);
      if (saved.syncedToErp === false && saved.syncError) {
        showToast(`Disimpan lokal, gagal sinkron ERP: ${saved.syncError}`, 'error');
      } else {
        showToast(`${saved.count} mutasi ${extracted.bankName} siap direkonsiliasi.`, 'success');
      }
    }
  } catch {
    showToast(
      'Buka portal internet banking (BCA/BNI/Mandiri) atau gunakan Sandbox HTML parser.',
      'error'
    );
  }
}

function onParseSandboxClick() {
  const html = $('rawBankHtmlInput')?.value || '';
  const sandboxFrame = $('parserSandbox');
  if (!html.trim()) {
    showToast('Tempel HTML tabel mutasi bank terlebih dahulu.', 'info');
    return;
  }
  if (!sandboxFrame?.contentWindow) {
    showToast('Sandbox parser belum siap.', 'error');
    return;
  }

  sandboxFrame.contentWindow.postMessage({ type: 'PARSE_BANK_STATEMENT', payload: { html } }, '*');
}

function bindBankListeners() {
  onClick('extractBankBtn', onExtractBankClick);
  onClick('parseSandboxBtn', onParseSandboxClick);
}

// --- Gateway, Token & OIDC Settings Event Handlers ---

async function onSaveSettingsClick() {
  const token = getInputValue('bearerTokenInput');
  const resp = await sendRuntimeMessage({
    action: 'SAVE_SETTINGS',
    payload: {
      apiUrl: getInputValue('apiUrlInput', DEFAULT_API_URL),
      orgId: getInputValue('orgIdInput', DEFAULT_ORG_ID),
      ...(token ? { token } : {}),
      oidcAuthUrl: getInputValue('oidcAuthUrlInput'),
      oidcTokenUrl: getInputValue('oidcTokenUrlInput'),
      oidcClientId: getInputValue('oidcClientIdInput'),
    },
  });

  if (resp?.success) {
    setInputValue('bearerTokenInput', '');
    updateTokenHint(Boolean(resp.hasToken));
    showToast('Konfigurasi Gateway & Token disimpan.', 'success');
    await refreshSessionData();
  } else {
    showToast(resp?.error || 'Gagal menyimpan konfigurasi.', 'error');
  }
}

async function onClearTokenClick() {
  const resp = await sendRuntimeMessage({ action: 'CLEAR_TOKEN' });
  setInputValue('bearerTokenInput', '');

  if (resp?.success) {
    updateTokenHint(false);
    showToast('Token sesi berhasil dihapus.', 'info');
    await refreshSessionData();
  } else {
    showToast('Gagal menghapus token sesi.', 'error');
  }
}

async function onOidcLoginClick() {
  const resp = await sendRuntimeMessage({
    action: 'START_OIDC_PKCE',
    payload: {
      authUrl: getInputValue('oidcAuthUrlInput'),
      tokenUrl: getInputValue('oidcTokenUrlInput'),
      clientId: getInputValue('oidcClientIdInput'),
    },
  });

  if (resp?.success) {
    updateTokenHint(true);
    showToast(resp.message || 'Login SSO OIDC PKCE berhasil.', 'success');
    await refreshSessionData();
  } else {
    showToast(resp?.error || 'Login SSO OIDC PKCE gagal.', 'error');
  }
}

function bindSettingsListeners() {
  onClick('saveSettingsBtn', onSaveSettingsClick);
  onClick('clearTokenBtn', onClearTokenClick);
  onClick('oidcLoginBtn', onOidcLoginClick);
}

function initListeners() {
  bindApprovalListeners();
  bindTaxListeners();
  bindBankListeners();
  bindSettingsListeners();
}

function initSandboxBridge() {
  const sandboxFrame = $('parserSandbox');
  window.addEventListener('message', async (event) => {
    if (!sandboxFrame || event.source !== sandboxFrame.contentWindow) return;

    const { type, success, transactions = [], error } = event.data || {};
    if (type !== 'BANK_STATEMENT_PARSED') return;

    if (!success) {
      showToast(`Sandbox parser error: ${error}`, 'error');
      return;
    }

    if (transactions.length === 0) {
      showToast('Tidak ada baris transaksi terdeteksi dari HTML.', 'info');
      return;
    }

    const saved = await sendRuntimeMessage({
      action: 'BANK_STATEMENT_EXTRACTED',
      transactions,
      bankName: 'Sandbox HTML Import',
      accountNumber: '',
    });

    if (saved?.success && saved.extraction) {
      renderBankSummary(saved.extraction);
      showToast(`${transactions.length} transaksi diparsing aman di Sandbox.`, 'success');
    }
  });
}

// --- Tax Invoices State & Rendering ---

function getSelectedTaxInvoice() {
  const selectedId = $('invoiceSelect')?.value || '';
  if (!selectedId) return null;
  return taxInvoices.find((inv) => String(inv.id) === String(selectedId)) || null;
}

function syncSelectedTaxInvoiceFields() {
  const selected = getSelectedTaxInvoice();
  setInputValue('efakturNoInput', selected?.efakturNo || '');
}

function setTaxInvoiceBanner(message, variant = '') {
  const banner = $('taxInvoiceState');
  if (!banner) return;
  banner.textContent = message;
  banner.className = `tax-state-banner${variant ? ` state-${variant}` : ''}`;
}

function applyTaxControlsState({ message, variant, optionHtml, disabled }) {
  setTaxInvoiceBanner(message, variant);
  const select = $('invoiceSelect');
  const injectBtn = $('injectTaxBtn');
  const reportBtn = $('reportTaxBtn');
  if (select) {
    select.innerHTML = optionHtml;
    select.disabled = disabled;
  }
  if (injectBtn) injectBtn.disabled = disabled;
  if (reportBtn) reportBtn.disabled = disabled;
  syncSelectedTaxInvoiceFields();
}

async function loadTaxInvoices() {
  setTaxInvoiceBanner('Memuat faktur pajak live dari tax-service...');

  let resp;
  try {
    resp = await sendRuntimeMessage({ action: 'GET_TAX_INVOICES' });
  } catch (err) {
    resp = {
      success: false,
      authenticated: true,
      error: err?.message || 'Service worker tidak merespons.',
    };
  }

  taxInvoices = [];

  if (!resp || resp.authenticated === false) {
    applyTaxControlsState({
      message:
        resp?.message ||
        'Belum login. Simpan Bearer Token atau login OIDC PKCE di tab Sesi & Status untuk memuat faktur pajak.',
      variant: 'warning',
      optionHtml: '<option value="">— Login diperlukan untuk memuat faktur —</option>',
      disabled: true,
    });
    return;
  }

  if (!resp.success) {
    applyTaxControlsState({
      message: `Gagal memuat faktur pajak: ${resp.error || 'Kesalahan gateway.'}`,
      variant: 'error',
      optionHtml: '<option value="">— Gagal memuat data tax-service —</option>',
      disabled: true,
    });
    return;
  }

  taxInvoices = Array.isArray(resp.invoices) ? resp.invoices : [];
  if (taxInvoices.length === 0) {
    applyTaxControlsState({
      message: 'Tidak ada faktur pajak ditemukan pada organisasi ini.',
      variant: 'warning',
      optionHtml: '<option value="">— Tidak ada faktur pajak —</option>',
      disabled: true,
    });
    return;
  }

  const optionHtml = taxInvoices
    .map(
      (inv) =>
        `<option value="${escapeHtml(inv.id)}">${escapeHtml(formatTaxInvoiceOptionLabel(inv))}</option>`
    )
    .join('');

  applyTaxControlsState({
    message: `${taxInvoices.length} faktur pajak live dimuat dari tax-service.`,
    variant: 'success',
    optionHtml,
    disabled: false,
  });
}

// --- Approvals Rendering & Actions ---

async function loadPendingApprovals() {
  const response = await sendRuntimeMessage({ action: 'GET_PENDING_APPROVALS' });
  if (response?.success) {
    pendingDocs = response.docs || [];
    updateLastSyncLabel(response.lastSyncTime);
  }
  renderPendingApprovals();
}

function renderApprovalCard(doc) {
  const id = escapeHtml(doc.id);
  const rejectMarkup =
    activeRejectId === doc.id
      ? `
        <div class="reject-box">
          <input id="reject-reason-${id}" type="text" class="text-input" placeholder="Alasan penolakan (wajib untuk audit)..." value="Data dokumen tidak lengkap / revisi">
          <div class="reject-actions">
            <button class="btn-reject" type="button" data-action="cancel-reject" data-doc-id="${id}">Batal</button>
            <button class="btn-reject-confirm" type="button" data-action="confirm-reject" data-doc-id="${id}">Konfirmasi Tolak</button>
          </div>
        </div>
      `
      : '';

  return `
    <div class="card" id="card-${id}">
      <div class="card-header">
        <span class="card-id">${id}</span>
        <span class="card-type">${escapeHtml(doc.type)}</span>
      </div>
      <div class="card-desc">${escapeHtml(doc.vendor)} · Diajukan oleh: ${escapeHtml(doc.requestedBy)}</div>
      <div class="card-amount">${escapeHtml(doc.amount)}</div>
      <div class="card-actions">
        <button class="btn-approve" type="button" data-action="approve" data-doc-id="${id}">
          Setujui Dokumen
        </button>
        <button class="btn-reject" type="button" data-action="open-reject" data-doc-id="${id}">
          Tolak
        </button>
      </div>
      ${rejectMarkup}
    </div>
  `;
}

function renderPendingApprovals() {
  const container = $('approvalsList');
  const badge = $('approvalBadge');
  if (!container) return;

  if (badge) badge.textContent = String(pendingDocs.length);

  if (pendingDocs.length === 0) {
    container.innerHTML = `
      <div class="card card-empty">
        <p>Tidak ada dokumen yang menunggu persetujuan Anda saat ini.</p>
      </div>
    `;
    return;
  }

  container.innerHTML = pendingDocs.map(renderApprovalCard).join('');
}

async function handleApprove(docId) {
  const card = $(`card-${docId}`);
  if (card) {
    card.style.opacity = '0.5';
    card.style.pointerEvents = 'none';
  }

  try {
    const response = await sendRuntimeMessage({
      action: 'APPROVE_DOCUMENT',
      documentId: docId,
      notes: 'Disetujui via ERP Chrome Companion Side Panel',
    });

    if (response?.success) {
      pendingDocs = response.docs || pendingDocs.filter((d) => d.id !== docId);
      renderPendingApprovals();
      showToast(`Dokumen ${docId} berhasil disetujui (Selective EOS).`, 'success');
    } else {
      throw new Error(response?.error || 'Approval gagal');
    }
  } catch (err) {
    showToast(`Gagal menyetujui ${docId}: ${err.message}`, 'error');
    if (card) {
      card.style.opacity = '1';
      card.style.pointerEvents = 'auto';
    }
  }
}

async function handleReject(docId, reason) {
  try {
    const response = await sendRuntimeMessage({
      action: 'REJECT_DOCUMENT',
      documentId: docId,
      notes: reason,
    });

    if (response?.success) {
      activeRejectId = null;
      pendingDocs = response.docs || pendingDocs.filter((d) => d.id !== docId);
      renderPendingApprovals();
      showToast(`Dokumen ${docId} ditolak.`, 'info');
    } else {
      throw new Error(response?.error || 'Penolakan gagal');
    }
  } catch (err) {
    showToast(`Gagal menolak ${docId}: ${err.message}`, 'error');
  }
}

// --- Bank Summary, Settings, Status & Toast ---

async function loadLastBankExtraction() {
  const resp = await sendRuntimeMessage({ action: 'GET_LAST_BANK_EXTRACTION' });
  if (resp?.success && resp.extraction) {
    renderBankSummary(resp.extraction);
  }
}

function renderBankSummary(extraction) {
  const box = $('bankSummaryBox');
  const list = $('bankPreviewList');
  if (!box || !list) return;

  const txns = extraction.transactions || [];
  box.hidden = false;
  const title = $('bankSummaryTitle');
  const count = $('bankSummaryCount');
  const meta = $('bankSummaryMeta');

  if (title) title.textContent = extraction.bankName || 'Mutasi Bank';
  if (count) count.textContent = `${txns.length} baris`;
  if (meta) {
    const acct = extraction.accountNumber ? `Rek: ${extraction.accountNumber} · ` : '';
    const time = extraction.extractedAt
      ? new Date(extraction.extractedAt).toLocaleTimeString('id-ID')
      : '-';
    meta.textContent = `${acct}Diekstrak pukul ${time}`;
  }

  list.innerHTML = txns
    .slice(0, 5)
    .map((tx) => {
      const isCredit = Number(tx.credit) > 0;
      const amt = isCredit ? Number(tx.credit) : Number(tx.debit);
      const formatted = new Intl.NumberFormat('id-ID').format(amt || 0);
      return `
        <li class="bank-preview-item">
          <span class="bank-preview-desc">${escapeHtml(tx.date || '-')} · ${escapeHtml(tx.description)}</span>
          <span class="bank-preview-amt ${isCredit ? 'credit' : 'debit'}">${isCredit ? '+' : '-'}${escapeHtml(formatted)}</span>
        </li>
      `;
    })
    .join('');
}

function updateTokenHint(hasToken) {
  const hint = $('tokenStatusHint');
  if (!hint) return;
  hint.textContent = hasToken
    ? 'Token Bearer aktif tersimpan di chrome.storage.session.'
    : 'Belum ada token aktif (mode dev-offline untuk antrean, tax-service nonaktif).';
}

async function loadSettings() {
  const resp = await sendRuntimeMessage({ action: 'GET_SETTINGS' });
  if (!resp?.success) return;

  setInputValue('apiUrlInput', resp.apiUrl || DEFAULT_API_URL);
  setInputValue('orgIdInput', resp.orgId || DEFAULT_ORG_ID);
  setInputValue('oidcAuthUrlInput', resp.oidcAuthUrl || '');
  setInputValue('oidcTokenUrlInput', resp.oidcTokenUrl || '');
  setInputValue('oidcClientIdInput', resp.oidcClientId || '');
  updateTokenHint(Boolean(resp.hasToken));
}

async function loadConnectionStatus() {
  const gwLabel = $('gatewayStatusLabel');
  const authLabel = $('authSessionStatusLabel');
  const resp = await sendRuntimeMessage({ action: 'CHECK_GATEWAY_STATUS' });
  if (!resp?.success) return;

  if (gwLabel) {
    gwLabel.textContent = resp.gatewayReachable
      ? `Terhubung (${resp.gatewayService || 'Gateway'})`
      : `Tidak Terjangkau (${resp.gatewayError || 'Offline'})`;
    gwLabel.className = `status-value ${resp.gatewayReachable ? 'green' : 'red'}`;
  }

  if (authLabel) {
    authLabel.textContent = resp.hasToken
      ? 'Aktif (Bearer / OIDC)'
      : 'Belum Login (Dev Offline)';
    authLabel.className = `status-value ${resp.hasToken ? 'green' : 'amber'}`;
  }
}

function updateLastSyncLabel(timestamp) {
  const label = $('lastSyncLabel');
  if (!label) return;
  const d = timestamp ? new Date(timestamp) : new Date();
  label.textContent = `${d.getHours()}:${String(d.getMinutes()).padStart(2, '0')}:${String(d.getSeconds()).padStart(2, '0')}`;
}

function showToast(message, type = 'info') {
  const container = $('toastContainer');
  if (!container) return;

  const toast = document.createElement('div');
  toast.className = `toast ${type === 'success' ? 'success' : type === 'error' ? 'error' : ''}`;
  toast.textContent = message;
  container.appendChild(toast);

  setTimeout(() => {
    toast.style.opacity = '0';
    toast.style.transition = 'opacity 0.3s ease';
    setTimeout(() => toast.remove(), 300);
  }, 3000);
}

// --- Bootstrap & Test Exports ---

if (typeof document !== 'undefined') {
  document.addEventListener('DOMContentLoaded', async () => {
    initTabs();
    initListeners();
    initSandboxBridge();
    await Promise.all([
      loadPendingApprovals(),
      loadTaxInvoices(),
      loadLastBankExtraction(),
      loadSettings(),
      loadConnectionStatus(),
    ]);
  });
}

if (typeof module !== 'undefined' && module.exports) {
  module.exports = {
    mapTaxInvoiceToAutofillPayload,
    formatTaxInvoiceOptionLabel,
  };
}
