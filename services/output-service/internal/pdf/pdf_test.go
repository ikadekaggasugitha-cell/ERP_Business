package pdf

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestRenderSubstitutesPlaceholdersAndProducesValidPDF(t *testing.T) {
	payload, _ := json.Marshal(map[string]any{
		"poNo":   "PO-2026-001",
		"vendor": map[string]any{"name": "PT Maju (Jaya)"},
	})
	title, out := Render("Purchase Order {{poNo}}", "Vendor: {{vendor.name}}\nTotal: Rp 1.000", payload)
	if title != "Purchase Order PO-2026-001" {
		t.Fatalf("title = %q", title)
	}
	if !bytes.HasPrefix(out, []byte("%PDF-1.4\n")) {
		t.Fatalf("missing PDF header: %q", out[:min(10, len(out))])
	}
	if !bytes.Contains(out, []byte("%%EOF")) {
		t.Fatal("missing EOF trailer")
	}
	if !bytes.Contains(out, []byte("(Vendor: PT Maju \\(Jaya\\))")) {
		t.Fatalf("expected escaped substituted body in PDF")
	}
	if !bytes.Contains(out, []byte("(Total: Rp 1.000)")) {
		t.Fatal("expected second body line in PDF")
	}
}

func TestRenderFallsBackToSortedKeyValues(t *testing.T) {
	title, out := Render("", "", []byte(`{"zeta":"last","alpha":"first"}`))
	if title != "Output Document" {
		t.Fatalf("title = %q", title)
	}
	if !bytes.Contains(out, []byte("(alpha: first)")) || !bytes.Contains(out, []byte("(zeta: last)")) {
		t.Fatalf("fallback body missing in PDF")
	}
	if bytes.Index(out, []byte("alpha")) > bytes.Index(out, []byte("zeta")) {
		t.Fatal("fallback keys should be sorted")
	}
}

func TestEscapeTextAndWrap(t *testing.T) {
	if got := escapeText(`a\b(c)d`); got != `a\\b\(c\)d` {
		t.Fatalf("escapeText = %q", got)
	}
	long := strings.Repeat("kata ", 40)
	lines := wrap(long, 40)
	if len(lines) == 0 {
		t.Fatal("expected wrapped lines")
	}
	for _, ln := range lines {
		if len([]rune(ln)) > 40 {
			t.Fatalf("line exceeds limit: %d", len([]rune(ln)))
		}
	}
}
