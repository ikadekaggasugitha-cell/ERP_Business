import { useEffect, useRef } from 'react';

export const ERP_BARCODE_SCANNED_EVENT = 'erp:barcode-scanned';

export interface BarcodeScannedDetail {
  barcode: string;
  source?: string;
  timestamp?: number;
}

/**
 * Listens for hardware scanner CustomEvent('erp:barcode-scanned') dispatched
 * by Chrome Companion hardware-bridge.js on the host window.
 */
export function useBarcodeScanner(
  onScan: (barcode: string, detail: BarcodeScannedDetail) => void,
  enabled = true
): void {
  const onScanRef = useRef(onScan);
  onScanRef.current = onScan;

  useEffect(() => {
    if (!enabled || typeof window === 'undefined') {
      return;
    }
    const handler = (event: Event) => {
      const custom = event as CustomEvent<BarcodeScannedDetail | undefined>;
      const detail = custom.detail;
      const code = typeof detail?.barcode === 'string' ? detail.barcode.trim() : '';
      if (!code || !detail) {
        return;
      }
      onScanRef.current(code, { ...detail, barcode: code });
    };
    window.addEventListener(ERP_BARCODE_SCANNED_EVENT, handler);
    return () => window.removeEventListener(ERP_BARCODE_SCANNED_EVENT, handler);
  }, [enabled]);
}
