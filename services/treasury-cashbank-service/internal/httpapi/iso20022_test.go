package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

func TestParseCamt053AndRenderPain001(t *testing.T) {
	camtXML := `<?xml version="1.0" encoding="UTF-8"?>
<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.02">
  <BkToCstmrStmt>
    <Stmt>
      <Ntry>
        <Amt Ccy="IDR">1250000.50</Amt>
        <CdtDbtInd>CRDT</CdtDbtInd>
        <BookgDt><Dt>2026-12-10</Dt></BookgDt>
        <NtryRef>CR-001</NtryRef>
        <AddtlNtryInf>Pelunasan Customer INV-01</AddtlNtryInf>
      </Ntry>
      <Ntry>
        <Amt Ccy="IDR">350000.25</Amt>
        <CdtDbtInd>DBIT</CdtDbtInd>
        <BookgDt><Dt>2026-12-11</Dt></BookgDt>
        <NtryRef>DB-002</NtryRef>
        <AddtlNtryInf>Biaya Transfer Vendor</AddtlNtryInf>
      </Ntry>
    </Stmt>
  </BkToCstmrStmt>
</Document>`

	lines, err := ParseCamt053([]byte(camtXML))
	if err != nil {
		t.Fatalf("ParseCamt053: %v", err)
	}
	if len(lines) != 2 || lines[0].AmountStr != "1250000.5000" || lines[1].AmountStr != "-350000.2500" {
		t.Fatalf("unexpected parsed camt.053 lines: %+v", lines)
	}

	store := &fakeTreasuryStore{}
	mux := http.NewServeMux()
	NewServer(store).Register(mux)
	h := httpx.Middleware(mux)

	bankID := "10000000-0000-0000-0000-000000000101"
	req := httptest.NewRequest(http.MethodPost, "/bank-accounts/"+bankID+"/statements/import-camt053", strings.NewReader(camtXML))
	req.Header.Set("Content-Type", "application/xml")
	req.Header.Set("X-Organization-Id", uuid.NewString())
	req.Header.Set("X-User-Id", uuid.NewString())
	req.Header.Set("X-Permissions", "treasury:write")
	req.Header.Set("Idempotency-Key", "camt-1")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated || !strings.Contains(rec.Body.String(), `"importedCount":2`) {
		t.Fatalf("import-camt053 got %d: %s", rec.Code, rec.Body.String())
	}

	expReq := httptest.NewRequest(http.MethodGet, "/payments/export/disbursement?format=PAIN001", nil)
	expReq.Header.Set("X-Organization-Id", uuid.NewString())
	expReq.Header.Set("X-User-Id", uuid.NewString())
	expReq.Header.Set("X-Permissions", "treasury:read")
	expRec := httptest.NewRecorder()
	h.ServeHTTP(expRec, expReq)
	if expRec.Code != http.StatusOK || !strings.Contains(expRec.Header().Get("Content-Type"), "application/xml") {
		t.Fatalf("export pain.001 got %d ct=%q: %s", expRec.Code, expRec.Header().Get("Content-Type"), expRec.Body.String())
	}
	if !strings.Contains(expRec.Body.String(), "pain.001.001.03") || !strings.Contains(expRec.Body.String(), "<EndToEndId>PAY-001</EndToEndId>") {
		t.Fatalf("unexpected pain.001 XML: %s", expRec.Body.String())
	}
}
