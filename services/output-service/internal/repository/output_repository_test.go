package repository

import (
	"testing"

	"github.com/sinergiinvestasiproperti/erp/services/output-service/internal/outdb"
)

func TestCanonicalDocumentType(t *testing.T) {
	cases := map[string]string{
		"po": "PO", "PurchaseOrder": "PO", "purchase_order": "PO",
		"delivery": "Delivery", "surat_jalan": "Delivery",
		"invoice": "Invoice", "ar_invoice": "Invoice",
		"payslip": "Payslip", "slip gaji": "Payslip",
		"coa": "CoA", "budget": "budget",
	}
	for in, want := range cases {
		if got := CanonicalDocumentType(in); got != want {
			t.Errorf("CanonicalDocumentType(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMatchRulePriorityAndConditions(t *testing.T) {
	rules := []outdb.OutDeterminationRule{
		{ID: [16]byte{1}, ConditionField: "currencyCode", ConditionValue: "IDR"},
		{ID: [16]byte{2}, ConditionField: "*", ConditionValue: "*"},
	}
	got, ok := matchRule(rules, []byte(`{"currencyCode":"IDR","totalAmount":10}`))
	if !ok || got.ConditionField != "currencyCode" {
		t.Fatalf("expected first matching conditional rule, got %+v ok=%v", got, ok)
	}

	got, ok = matchRule(rules, []byte(`{"currencyCode":"USD"}`))
	if !ok || got.ConditionField != "*" {
		t.Fatalf("expected wildcard fallback rule, got %+v ok=%v", got, ok)
	}

	nested := []outdb.OutDeterminationRule{{ConditionField: "vendor.country", ConditionValue: "ID"}}
	got, ok = matchRule(nested, []byte(`{"vendor":{"country":"id"}}`))
	if !ok {
		t.Fatalf("expected case-insensitive nested match, got %+v", got)
	}

	if _, ok := matchRule(nil, []byte(`{}`)); ok {
		t.Fatal("expected no match with no rules")
	}
	if _, ok := matchRule([]outdb.OutDeterminationRule{{ConditionField: "status", ConditionValue: "Approved"}}, []byte(`{"status":"Draft"}`)); ok {
		t.Fatal("expected no match when condition differs")
	}
}
