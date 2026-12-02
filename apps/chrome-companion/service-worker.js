// ERP Enterprise Companion — Background Service Worker (Manifest V3)
// Adheres strictly to ephemeral lifecycle: state in chrome.storage.session/local, alarms for scheduling
// Ref: ADR-012 (Enterprise Chrome Extension Companion)

const DEFAULT_API_URL = 'http://localhost:8000/api/v1';
const DEFAULT_ORG_ID = '11111111-1111-1111-1111-111111111111';

const DEFAULT_DEV_APPROVALS = [
  {
    id: 'PO-2026-004',
    type: 'Purchase Order',
    vendor: 'PT Steel Pipe Industry of Indonesia',
    amount: 'Rp 450.000.000',
    requestedBy: 'Budi Santoso (Procurement Lead)',
  },
  {
    id: 'JV-2026-012',
    type: 'Journal Entry',
    vendor: 'Revaluasi Selisih Kurs Valas (USD)',
    amount: 'USD 25,000.00 (Rp 406.250.000)',
    requestedBy: 'Siti Rahma (GL Accountant)',
  },
  {
    id: 'PAY-2026-003',
    type: 'Payment Voucher',
    vendor: 'Pelunasan Sewa Gedung Kantor Cabang',
    amount: 'Rp 85.000.000',
    requestedBy: 'Ahmad Fauzi (Treasury)',
  },
];

// --- Low-Level Normalization Helpers ---

function cleanStr(val) {
  return String(val ?? '').trim();
}

function isPresent(val) {
  return val !== undefined && val !== null && cleanStr(val) !== '';
}

function normalizeApiUrl(raw) {
  return cleanStr(raw || DEFAULT_API_URL).replace(/\/+$/, '') || DEFAULT_API_URL;
}

function normalizeOrgId(raw) {
  return cleanStr(raw || DEFAULT_ORG_ID) || DEFAULT_ORG_ID;
}

function extractListPayload(json) {
  if (Array.isArray(json)) return json;
  if (Array.isArray(json?.data)) return json.data;
  return [];
}

// --- Extension Configuration & Token Storage ---

async function getExtensionConfig() {
  const localData =
    (chrome.storage?.local?.get &&
      (await chrome.storage.local.get([
        'token',
        'apiUrl',
        'orgId',
        'userId',
        'oidcAuthUrl',
        'oidcTokenUrl',
        'oidcClientId',
      ]))) ||
    {};

  let sessionToken = '';
  if (chrome.storage?.session?.get) {
    const sessionData = await chrome.storage.session.get(['token']);
    sessionToken = sessionData?.token || '';
  }

  return {
    token: cleanStr(sessionToken || localData?.token),
    apiUrl: normalizeApiUrl(localData?.apiUrl),
    orgId: normalizeOrgId(localData?.orgId),
    userId: cleanStr(localData?.userId),
    oidcAuthUrl: cleanStr(localData?.oidcAuthUrl),
    oidcTokenUrl: cleanStr(localData?.oidcTokenUrl),
    oidcClientId: cleanStr(localData?.oidcClientId),
  };
}

async function saveStoredToken(token) {
  const cleanToken = cleanStr(token);
  if (!cleanToken) return;
  if (chrome.storage?.session?.set) {
    await chrome.storage.session.set({ token: cleanToken });
    if (chrome.storage?.local?.remove) {
      await chrome.storage.local.remove('token');
    }
  } else if (chrome.storage?.local?.set) {
    await chrome.storage.local.set({ token: cleanToken });
  }
}

async function clearStoredToken() {
  if (chrome.storage?.session?.remove) {
    await chrome.storage.session.remove('token');
  }
  if (chrome.storage?.local?.remove) {
    await chrome.storage.local.remove('token');
  }
}

// --- OIDC PKCE (S256) Authentication ---

function base64UrlEncode(bytes) {
  let binary = '';
  const arr = bytes instanceof Uint8Array ? bytes : new Uint8Array(bytes);
  for (let i = 0; i < arr.length; i += 1) {
    binary += String.fromCharCode(arr[i]);
  }
  return btoa(binary).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}

function generatePkceVerifier(byteLength = 32) {
  const bytes = new Uint8Array(byteLength);
  crypto.getRandomValues(bytes);
  return base64UrlEncode(bytes);
}

async function derivePkceChallenge(verifier) {
  const encoded = new TextEncoder().encode(String(verifier || ''));
  const digest = await crypto.subtle.digest('SHA-256', encoded);
  return base64UrlEncode(new Uint8Array(digest));
}

async function resolveOidcConfig(options) {
  const stored = await getExtensionConfig();
  const authUrl = cleanStr(options.authUrl || stored.oidcAuthUrl);
  const tokenUrl = cleanStr(options.tokenUrl || stored.oidcTokenUrl);
  const clientId = cleanStr(options.clientId || stored.oidcClientId);
  const scope = cleanStr(options.scope || 'openid profile email');

  if (!authUrl || !clientId) {
    return {
      error: 'OIDC Authorization URL dan Client ID wajib diisi untuk login PKCE.',
    };
  }

  let parsedAuth;
  try {
    parsedAuth = new URL(authUrl);
  } catch {
    return { error: 'Format OIDC Authorization URL tidak valid.' };
  }
  if (!isAllowedOidcUrl(parsedAuth)) {
    return { error: 'OIDC Authorization URL wajib menggunakan HTTPS.' };
  }

  return { parsedAuth, authUrl, tokenUrl, clientId, scope };
}

function isAllowedOidcUrl(parsedUrl) {
  if (parsedUrl.protocol === 'https:') return true;
  if (parsedUrl.protocol === 'http:') {
    return (
      parsedUrl.hostname === 'localhost' ||
      parsedUrl.hostname === '127.0.0.1' ||
      parsedUrl.hostname === '[::1]'
    );
  }
  return false;
}

function buildOidcAuthorizeUrl({
  parsedAuth,
  clientId,
  redirectUri,
  tokenUrl,
  scope,
  state,
  codeChallenge,
}) {
  parsedAuth.searchParams.set('client_id', clientId);
  parsedAuth.searchParams.set('redirect_uri', redirectUri);
  parsedAuth.searchParams.set('response_type', tokenUrl ? 'code' : 'token');
  parsedAuth.searchParams.set('scope', scope);
  parsedAuth.searchParams.set('state', state);
  parsedAuth.searchParams.set('code_challenge', codeChallenge);
  parsedAuth.searchParams.set('code_challenge_method', 'S256');
  return parsedAuth.toString();
}

function parseOidcCallback(callbackUrl, expectedState) {
  const parsedCallback = new URL(callbackUrl);
  const hashParams = new URLSearchParams(parsedCallback.hash.replace(/^#/, ''));
  const queryParams = parsedCallback.searchParams;
  const pickParam = (name) => queryParams.get(name) || hashParams.get(name);

  const returnedError = pickParam('error');
  if (returnedError) {
    const desc = pickParam('error_description') || returnedError;
    return { error: `OIDC error: ${desc}` };
  }

  const returnedState = pickParam('state');
  if (!returnedState || returnedState !== expectedState) {
    return { error: 'State OIDC tidak cocok atau hilang (kemungkinan CSRF).' };
  }

  return {
    accessToken: hashParams.get('access_token') || '',
    authCode: queryParams.get('code') || hashParams.get('code') || '',
  };
}

async function exchangeOidcAuthCode({
  tokenUrl,
  clientId,
  authCode,
  redirectUri,
  codeVerifier,
}) {
  if (!tokenUrl) {
    return {
      error: 'OIDC Token URL wajib diisi untuk menukar authorization code PKCE.',
    };
  }
  let parsedTokenUrl;
  try {
    parsedTokenUrl = new URL(tokenUrl);
  } catch {
    return { error: 'Format OIDC Token URL tidak valid.' };
  }
  if (!isAllowedOidcUrl(parsedTokenUrl)) {
    return { error: 'OIDC Token URL wajib menggunakan HTTPS.' };
  }

  const body = new URLSearchParams({
    grant_type: 'authorization_code',
    client_id: clientId,
    code: authCode,
    redirect_uri: redirectUri,
    code_verifier: codeVerifier,
  });

  const tokenResp = await fetch(tokenUrl, {
    method: 'POST',
    headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
    body: body.toString(),
  });

  if (!tokenResp.ok) {
    return {
      error: await parseGatewayError(
        tokenResp,
        `Penukaran token OIDC gagal (HTTP ${tokenResp.status})`
      ),
    };
  }

  const tokenJson = await tokenResp.json();
  return { accessToken: cleanStr(tokenJson?.access_token) };
}

async function launchOidcPkceFlow(options = {}) {
  if (typeof chrome === 'undefined' || !chrome.identity?.launchWebAuthFlow) {
    return {
      success: false,
      error: 'chrome.identity.launchWebAuthFlow tidak tersedia pada environment ini.',
    };
  }

  const cfg = await resolveOidcConfig(options);
  if (cfg.error) {
    return { success: false, error: cfg.error };
  }

  const redirectUri =
    typeof chrome.identity.getRedirectURL === 'function'
      ? chrome.identity.getRedirectURL('oidc-callback')
      : 'https://invalid.chromiumapp.org/oidc-callback';

  const codeVerifier = generatePkceVerifier(32);
  const codeChallenge = await derivePkceChallenge(codeVerifier);
  const state = generatePkceVerifier(16);
  const authorizeUrl = buildOidcAuthorizeUrl({
    parsedAuth: cfg.parsedAuth,
    clientId: cfg.clientId,
    redirectUri,
    tokenUrl: cfg.tokenUrl,
    scope: cfg.scope,
    state,
    codeChallenge,
  });

  let callbackUrl;
  try {
    callbackUrl = await chrome.identity.launchWebAuthFlow({
      url: authorizeUrl,
      interactive: options.interactive !== false,
    });
  } catch (err) {
    return {
      success: false,
      error: err?.message || 'Autentikasi OIDC PKCE dibatalkan atau gagal.',
    };
  }

  if (!callbackUrl) {
    return { success: false, error: 'Callback OIDC kosong.' };
  }

  const callback = parseOidcCallback(callbackUrl, state);
  if (callback.error) {
    return { success: false, error: callback.error };
  }

  let { accessToken } = callback;
  if (!accessToken && callback.authCode) {
    const exchanged = await exchangeOidcAuthCode({
      tokenUrl: cfg.tokenUrl,
      clientId: cfg.clientId,
      authCode: callback.authCode,
      redirectUri,
      codeVerifier,
    });
    if (exchanged.error) {
      return { success: false, error: exchanged.error };
    }
    accessToken = exchanged.accessToken;
  }

  if (!accessToken) {
    return { success: false, error: 'Respons OIDC tidak menyertakan access_token.' };
  }

  await saveStoredToken(accessToken);
  if (chrome.storage?.local?.set) {
    await chrome.storage.local.set({
      oidcAuthUrl: cfg.authUrl,
      oidcTokenUrl: cfg.tokenUrl,
      oidcClientId: cfg.clientId,
    });
  }

  return {
    success: true,
    hasToken: true,
    authMode: 'LIVE_BEARER',
    message: 'Login OIDC PKCE berhasil dan token sesi disimpan.',
  };
}

// --- Gateway HTTP & Badge Helpers ---

function buildGatewayHeaders({
  token,
  orgId,
  userId,
  contentType = false,
  idempotencyKey = '',
  ifMatch = undefined,
}) {
  const headers = {
    'X-Correlation-Id': crypto.randomUUID(),
    'X-Organization-Id': orgId || DEFAULT_ORG_ID,
  };
  if (token) headers.Authorization = `Bearer ${token}`;
  if (userId) headers['X-User-Id'] = userId;
  if (contentType) headers['Content-Type'] = 'application/json';
  if (idempotencyKey) headers['Idempotency-Key'] = idempotencyKey;
  if (isPresent(ifMatch)) headers['If-Match'] = cleanStr(ifMatch);
  return headers;
}

async function parseGatewayError(response, fallbackMsg) {
  try {
    const errJson = await response.json();
    const msg = errJson?.error?.message || errJson?.message;
    if (msg) return `${msg} (HTTP ${response.status})`;
  } catch {
    // Non-JSON error bodies fall through to HTTP status fallback
  }
  return fallbackMsg || `Gateway mengembalikan HTTP ${response.status}`;
}

function buildHealthUrl(apiUrl) {
  try {
    const parsed = new URL(apiUrl || DEFAULT_API_URL);
    const basePath = parsed.pathname
      .replace(/\/api\/v\d+\/?$/i, '')
      .replace(/\/v\d+\/?$/i, '')
      .replace(/\/+$/, '');
    return `${parsed.origin}${basePath}/healthz`;
  } catch {
    return 'http://localhost:8000/healthz';
  }
}

function getExtensionVersion() {
  try {
    return chrome.runtime?.getManifest?.()?.version || '1.0.0';
  } catch {
    return '1.0.0';
  }
}

async function updateBadgeCount(count) {
  if (typeof chrome === 'undefined' || !chrome.action) return;
  if (count > 0) {
    await chrome.action.setBadgeText({ text: String(count) });
    await chrome.action.setBadgeBackgroundColor({ color: '#2563eb' });
  } else {
    await chrome.action.setBadgeText({ text: '' });
  }
}

// --- Workflow Approvals Sync & Decisions ---

async function persistApprovalState({ docs, mode, error = null }) {
  const count = docs.length;
  await chrome.storage.session.set({
    pendingDocs: docs,
    pendingCount: count,
    lastSyncTime: Date.now(),
    approvalMode: mode,
    lastSyncError: error,
  });
  await updateBadgeCount(count);
  return { docs, count, mode, error };
}

async function syncPendingApprovals() {
  try {
    const { token, apiUrl, orgId, userId } = await getExtensionConfig();
    const sessionState = (await chrome.storage.session.get(['pendingDocs', 'approvalMode'])) || {};

    if (token) {
      const response = await fetch(`${apiUrl}/workflow-tasks?status=PENDING`, {
        headers: buildGatewayHeaders({ token, orgId, userId }),
      });

      if (!response.ok) {
        const errMsg = await parseGatewayError(response);
        const existingLiveDocs =
          sessionState.approvalMode === 'live' && Array.isArray(sessionState.pendingDocs)
            ? sessionState.pendingDocs
            : [];
        return persistApprovalState({ docs: existingLiveDocs, mode: 'live-error', error: errMsg });
      }

      const docs = extractListPayload(await response.json());
      return persistApprovalState({ docs, mode: 'live' });
    }

    const docs =
      sessionState.approvalMode === 'dev-offline' && Array.isArray(sessionState.pendingDocs)
        ? sessionState.pendingDocs
        : DEFAULT_DEV_APPROVALS;
    return persistApprovalState({ docs, mode: 'dev-offline' });
  } catch (err) {
    console.error('[ERP Companion] Failed to sync pending approvals:', err);
    const { token } = await getExtensionConfig();
    if (token) {
      return persistApprovalState({ docs: [], mode: 'live-error', error: err.message });
    }

    const { pendingDocs = DEFAULT_DEV_APPROVALS } = await chrome.storage.session.get('pendingDocs');
    await updateBadgeCount(pendingDocs.length);
    return { docs: pendingDocs, count: pendingDocs.length, mode: 'dev-offline', error: null };
  }
}

async function submitWorkflowDecision(documentId, decision, notes, rowVersion) {
  const { token, apiUrl, orgId, userId } = await getExtensionConfig();
  const sessionState = (await chrome.storage.session.get('pendingDocs')) || {};
  const pendingDocs = Array.isArray(sessionState.pendingDocs)
    ? sessionState.pendingDocs
    : DEFAULT_DEV_APPROVALS;
  const matchedDoc = pendingDocs.find((doc) => String(doc.id) === String(documentId));
  const resolvedRowVersion = isPresent(rowVersion) ? rowVersion : matchedDoc?.rowVersion;

  if (token) {
    const headers = buildGatewayHeaders({
      token,
      orgId,
      userId,
      contentType: true,
      idempotencyKey: `${decision}-${documentId}-${Date.now()}`,
      ifMatch: resolvedRowVersion,
    });

    const action = decision.toLowerCase() === 'reject' ? 'reject' : 'approve';
    const cleanComment = cleanStr(notes);
    const response = await fetch(
      `${apiUrl}/workflow-tasks/${encodeURIComponent(documentId)}/${action}`,
      {
        method: 'POST',
        headers,
        body: JSON.stringify(cleanComment ? { comment: cleanComment } : {}),
      }
    );

    if (!response.ok) {
      throw new Error(await parseGatewayError(response));
    }
  }

  const nextDocs = pendingDocs.filter((doc) => String(doc.id) !== String(documentId));
  const nextCount = nextDocs.length;
  await chrome.storage.session.set({ pendingDocs: nextDocs, pendingCount: nextCount });
  await updateBadgeCount(nextCount);
  return { nextDocs, nextCount };
}

// --- Tax Service (e-Faktur) Operations ---

async function getTaxInvoices(params = {}) {
  const { token, apiUrl, orgId, userId } = await getExtensionConfig();
  if (!token) {
    return {
      success: true,
      authenticated: false,
      offline: true,
      invoices: [],
      message: 'Belum login / token Bearer belum dikonfigurasi.',
    };
  }

  try {
    const qs = new URLSearchParams();
    if (params?.efakturStatus) {
      qs.set('efakturStatus', cleanStr(params.efakturStatus));
    }
    const querySuffix = qs.toString() ? `?${qs.toString()}` : '';
    const response = await fetch(`${apiUrl}/tax-invoices${querySuffix}`, {
      headers: buildGatewayHeaders({ token, orgId, userId }),
    });

    if (!response.ok) {
      return {
        success: false,
        authenticated: true,
        offline: false,
        statusCode: response.status,
        invoices: [],
        error: await parseGatewayError(response),
      };
    }

    return {
      success: true,
      authenticated: true,
      offline: false,
      invoices: extractListPayload(await response.json()),
    };
  } catch (err) {
    return {
      success: false,
      authenticated: true,
      offline: true,
      invoices: [],
      error: err.message,
    };
  }
}

async function reportTaxInvoice(input = {}) {
  const targetId = cleanStr(input.id || input.invoiceId);
  if (!targetId) {
    return { success: false, error: 'ID faktur pajak wajib dipilih.' };
  }

  const { token, apiUrl, orgId, userId } = await getExtensionConfig();
  if (!token) {
    return {
      success: false,
      authenticated: false,
      error: 'Token Bearer diperlukan untuk melaporkan e-Faktur ke API Gateway.',
    };
  }

  if (!isPresent(input.rowVersion)) {
    return {
      success: false,
      authenticated: true,
      error: 'rowVersion (If-Match) faktur pajak wajib tersedia untuk pelaporan.',
    };
  }

  // Strict JSON DTO for services/tax-service reportReq (DisallowUnknownFields)
  const payload = {};
  if (isPresent(input.efakturNo)) payload.efakturNo = cleanStr(input.efakturNo);
  if (isPresent(input.ntte)) payload.ntte = cleanStr(input.ntte);

  try {
    const response = await fetch(`${apiUrl}/tax-invoices/${encodeURIComponent(targetId)}/report`, {
      method: 'POST',
      headers: buildGatewayHeaders({
        token,
        orgId,
        userId,
        contentType: true,
        idempotencyKey: `tax-report-${targetId}-${Date.now()}`,
        ifMatch: input.rowVersion,
      }),
      body: JSON.stringify(payload),
    });

    if (!response.ok) {
      return {
        success: false,
        authenticated: true,
        statusCode: response.status,
        error: await parseGatewayError(response),
      };
    }

    const invoice = await response.json();
    return {
      success: true,
      authenticated: true,
      invoice,
      message: `Faktur ${invoice?.sourceDocumentRef || targetId} berhasil dilaporkan.`,
    };
  } catch (err) {
    return {
      success: false,
      authenticated: true,
      offline: true,
      error: err.message,
    };
  }
}

// --- Gateway Connectivity Probe ---

async function checkGatewayStatus() {
  const { token, apiUrl, orgId } = await getExtensionConfig();
  const healthUrl = buildHealthUrl(apiUrl);
  const controller = typeof AbortController !== 'undefined' ? new AbortController() : null;
  const timer = controller ? setTimeout(() => controller.abort(), 3000) : null;

  let gatewayReachable = false;
  let gatewayStatusCode = null;
  let gatewayService = null;
  let gatewayError = null;

  try {
    const response = await fetch(healthUrl, {
      method: 'GET',
      ...(controller ? { signal: controller.signal } : {}),
    });
    gatewayStatusCode = response.status;
    if (response.ok) {
      gatewayReachable = true;
      try {
        const json = await response.json();
        gatewayService = json?.service || null;
      } catch {
        // Empty 200 body still counts as reachable
      }
    } else {
      gatewayError = `HTTP ${response.status}`;
    }
  } catch (err) {
    gatewayError =
      err?.name === 'AbortError' ? 'Timeout (/healthz)' : err?.message || 'Tidak terjangkau';
  } finally {
    if (timer) clearTimeout(timer);
  }

  return {
    success: true,
    gatewayReachable,
    gatewayStatusCode,
    gatewayService,
    gatewayError,
    healthUrl,
    apiUrl,
    orgId,
    hasToken: Boolean(token),
    authMode: token ? 'LIVE_BEARER' : 'DEV_OFFLINE',
  };
}

// --- Runtime Message Handlers ---

async function handleOpenSidePanel(_message, sender) {
  let windowId = sender?.tab?.windowId;
  if (!windowId && chrome.windows?.getLastFocused) {
    const focusedWindow = await chrome.windows.getLastFocused();
    windowId = focusedWindow?.id;
  }
  if (windowId && chrome.sidePanel?.open) {
    await chrome.sidePanel.open({ windowId });
  }
  return { success: true };
}

async function handleGetPendingApprovals() {
  const { token } = await getExtensionConfig();
  const {
    pendingDocs = DEFAULT_DEV_APPROVALS,
    pendingCount = pendingDocs.length,
    lastSyncTime,
    approvalMode = token ? 'live' : 'dev-offline',
    lastSyncError = null,
  } = await chrome.storage.session.get([
    'pendingDocs',
    'pendingCount',
    'lastSyncTime',
    'approvalMode',
    'lastSyncError',
  ]);
  return {
    success: true,
    docs: pendingDocs,
    count: pendingCount ?? pendingDocs.length,
    lastSyncTime,
    approvalMode,
    lastSyncError,
    hasToken: Boolean(token),
  };
}

async function handleSyncNow() {
  const { docs, count, mode, error } = await syncPendingApprovals();
  const { lastSyncTime } = await chrome.storage.session.get('lastSyncTime');
  return {
    success: mode !== 'live-error',
    docs,
    count,
    mode,
    error,
    lastSyncTime,
  };
}

function makeWorkflowDecisionHandler(decision, successVerb) {
  return async (message) => {
    const { documentId, notes = '', rowVersion } = message;
    const { nextDocs, nextCount } = await submitWorkflowDecision(
      documentId,
      decision,
      notes,
      rowVersion
    );
    return {
      success: true,
      docs: nextDocs,
      count: nextCount,
      message: `Dokumen ${documentId} ${successVerb}.`,
    };
  };
}

async function handleHardwareBarcodeScanned(message) {
  const cleanBarcode = cleanStr(message?.barcode);
  if (!cleanBarcode) {
    return { success: false, error: 'Barcode kosong.' };
  }
  const scanRecord = {
    barcode: cleanBarcode,
    source: String(message?.source || 'UNKNOWN'),
    timestamp: Number(message?.timestamp) || Date.now(),
  };
  if (chrome.storage?.session?.set) {
    await chrome.storage.session.set({ lastBarcodeScan: scanRecord });
  }
  if (chrome.storage?.local?.set) {
    await chrome.storage.local.set({ lastBarcodeScan: scanRecord });
  }
  return { success: true, scan: scanRecord };
}

async function handleGetLastBarcodeScan() {
  let scan = null;
  if (chrome.storage?.session?.get) {
    const sess = await chrome.storage.session.get('lastBarcodeScan');
    if (sess?.lastBarcodeScan) scan = sess.lastBarcodeScan;
  }
  if (!scan && chrome.storage?.local?.get) {
    const local = await chrome.storage.local.get('lastBarcodeScan');
    if (local?.lastBarcodeScan) scan = local.lastBarcodeScan;
  }
  return { success: true, scan };
}

async function handleBankStatementExtracted(message) {
  const { transactions = [], bankName = 'Unknown Bank', accountNumber = '' } = message;
  const extractionRecord = {
    transactions,
    bankName,
    accountNumber,
    extractedAt: Date.now(),
  };

  await chrome.storage.local.set({ lastBankExtraction: extractionRecord });

  const { token, apiUrl, orgId, userId } = await getExtensionConfig();
  let syncedToErp = false;
  let syncError = '';
  if (token) {
    try {
      const resp = await fetch(`${apiUrl}/bank-statement-lines`, {
        method: 'POST',
        headers: buildGatewayHeaders({
          token,
          orgId,
          userId,
          contentType: true,
          idempotencyKey: `bank-extract-${bankName}-${Date.now()}`,
        }),
        body: JSON.stringify({
          lines: transactions,
          bankName,
          accountNumber,
          origin: 'chrome-extension',
          extension_version: getExtensionVersion(),
        }),
      });
      syncedToErp = resp.ok;
      if (!resp.ok) {
        syncError = await parseGatewayError(resp, `Sinkronisasi mutasi bank gagal (HTTP ${resp.status})`);
      }
    } catch (err) {
      syncedToErp = false;
      syncError = err?.message || 'Gagal terhubung ke ERP Gateway';
    }
  }

  return {
    success: true,
    count: transactions.length,
    syncedToErp,
    ...(syncError ? { syncError } : {}),
    extraction: extractionRecord,
  };
}

async function handleGetLastBankExtraction() {
  const { lastBankExtraction = null } = await chrome.storage.local.get('lastBankExtraction');
  return { success: true, extraction: lastBankExtraction };
}

async function handleSaveSettings(message) {
  const {
    apiUrl = DEFAULT_API_URL,
    orgId = DEFAULT_ORG_ID,
    token,
    clearToken = false,
    oidcAuthUrl,
    oidcTokenUrl,
    oidcClientId,
  } = message.payload || {};

  const cleanApiUrl = normalizeApiUrl(apiUrl);
  const cleanOrgId = normalizeOrgId(orgId);
  const localUpdate = { apiUrl: cleanApiUrl, orgId: cleanOrgId };

  if (oidcAuthUrl !== undefined) localUpdate.oidcAuthUrl = cleanStr(oidcAuthUrl);
  if (oidcTokenUrl !== undefined) localUpdate.oidcTokenUrl = cleanStr(oidcTokenUrl);
  if (oidcClientId !== undefined) localUpdate.oidcClientId = cleanStr(oidcClientId);

  await chrome.storage.local.set(localUpdate);

  if (clearToken) {
    await clearStoredToken();
  } else if (typeof token === 'string' && token.trim() !== '') {
    await saveStoredToken(token.trim());
  }

  const activeConfig = await getExtensionConfig();
  return {
    success: true,
    apiUrl: cleanApiUrl,
    orgId: cleanOrgId,
    oidcAuthUrl: activeConfig.oidcAuthUrl,
    oidcTokenUrl: activeConfig.oidcTokenUrl,
    oidcClientId: activeConfig.oidcClientId,
    hasToken: Boolean(activeConfig.token),
  };
}

async function handleClearToken() {
  await clearStoredToken();
  return { success: true, hasToken: false };
}

async function handleGetSettings() {
  const { token, apiUrl, orgId, oidcAuthUrl, oidcTokenUrl, oidcClientId } =
    await getExtensionConfig();
  return {
    success: true,
    apiUrl,
    orgId,
    oidcAuthUrl,
    oidcTokenUrl,
    oidcClientId,
    hasToken: Boolean(token),
  };
}

const MESSAGE_HANDLERS = Object.assign(Object.create(null), {
  OPEN_SIDE_PANEL: handleOpenSidePanel,
  GET_PENDING_APPROVALS: handleGetPendingApprovals,
  SYNC_NOW: handleSyncNow,
  APPROVE_DOCUMENT: makeWorkflowDecisionHandler('APPROVE', 'berhasil disetujui'),
  REJECT_DOCUMENT: makeWorkflowDecisionHandler('REJECT', 'ditolak'),
  GET_TAX_INVOICES: (message) => getTaxInvoices(message.params || message),
  REPORT_TAX_INVOICE: (message) => reportTaxInvoice(message.payload || message),
  HARDWARE_BARCODE_SCANNED: handleHardwareBarcodeScanned,
  GET_LAST_BARCODE_SCAN: handleGetLastBarcodeScan,
  CHECK_GATEWAY_STATUS: checkGatewayStatus,
  BANK_STATEMENT_EXTRACTED: handleBankStatementExtracted,
  GET_LAST_BANK_EXTRACTION: handleGetLastBankExtraction,
  SAVE_SETTINGS: handleSaveSettings,
  START_OIDC_PKCE: (message) => launchOidcPkceFlow(message.payload || message),
  CLEAR_TOKEN: handleClearToken,
  GET_SETTINGS: handleGetSettings,
});

const PRIVILEGED_ACTIONS = new Set([
  'SAVE_SETTINGS',
  'CLEAR_TOKEN',
  'APPROVE_DOCUMENT',
  'REJECT_DOCUMENT',
  'REPORT_TAX_INVOICE',
  'START_OIDC_PKCE',
  'GET_SETTINGS',
]);

async function handleMessage(message, sender = {}) {
  const msgType = message?.action || message?.type;
  const handler = MESSAGE_HANDLERS[msgType];
  if (!handler) {
    return { success: false, error: 'Unknown action' };
  }
  if (PRIVILEGED_ACTIONS.has(msgType) && sender && sender.tab) {
    return { success: false, error: 'Unauthorized sender' };
  }
  return handler(message, sender);
}

// --- MV3 Lifecycle Registration ---

function registerChromeListeners() {
  if (typeof chrome === 'undefined') return;

  if (chrome.sidePanel) {
    chrome.sidePanel
      .setPanelBehavior({ openPanelOnActionClick: true })
      .catch((error) => console.error('[ERP Companion] Failed to set panel behavior:', error));
  }

  if (chrome.runtime?.onInstalled) {
    chrome.runtime.onInstalled.addListener(async (details) => {
      console.log('[ERP Companion] Lifecycle event:', details.reason);
      await persistApprovalState({ docs: DEFAULT_DEV_APPROVALS, mode: 'dev-offline' });
      await chrome.alarms.create('syncApprovalsAlarm', { periodInMinutes: 5 });
      await syncPendingApprovals();
    });
  }

  if (chrome.runtime?.onStartup) {
    chrome.runtime.onStartup.addListener(async () => {
      console.log('[ERP Companion] Browser startup: restoring badge and state');
      const { pendingCount = 0 } = await chrome.storage.session.get('pendingCount');
      await updateBadgeCount(pendingCount);
      await syncPendingApprovals();
    });
  }

  if (chrome.alarms?.onAlarm) {
    chrome.alarms.onAlarm.addListener(async (alarm) => {
      if (alarm.name === 'syncApprovalsAlarm') {
        await syncPendingApprovals();
      }
    });
  }

  if (chrome.runtime?.onMessage) {
    chrome.runtime.onMessage.addListener((message, sender, sendResponse) => {
      (async () => {
        try {
          sendResponse(await handleMessage(message, sender));
        } catch (error) {
          console.error('[ERP Companion] Service worker error:', error);
          sendResponse({ success: false, error: error.message });
        }
      })();
      return true;
    });
  }
}

registerChromeListeners();

if (typeof module !== 'undefined' && module.exports) {
  module.exports = {
    DEFAULT_API_URL,
    DEFAULT_ORG_ID,
    DEFAULT_DEV_APPROVALS,
    buildHealthUrl,
    buildGatewayHeaders,
    getExtensionConfig,
    saveStoredToken,
    clearStoredToken,
    base64UrlEncode,
    generatePkceVerifier,
    derivePkceChallenge,
    launchOidcPkceFlow,
    checkGatewayStatus,
    syncPendingApprovals,
    submitWorkflowDecision,
    getTaxInvoices,
    reportTaxInvoice,
    handleMessage,
  };
}
