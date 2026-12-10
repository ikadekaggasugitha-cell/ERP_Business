package platform

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestDecimalParseFormatAndSum(t *testing.T) {
	if _, err := ParseNumeric("invalid-num"); err == nil {
		t.Fatal("expected error for malformed decimal")
	}
	n, err := ParseNumeric("1234.5600")
	if err != nil {
		t.Fatalf("ParseNumeric: %v", err)
	}
	if got := FormatNumeric(n, 4); got != "1234.5600" {
		t.Fatalf("FormatNumeric = %q, want 1234.5600", got)
	}
	sum, err := SumRatStrings("0.10", "0.20")
	if err != nil {
		t.Fatalf("SumRatStrings: %v", err)
	}
	if sum.Cmp(big.NewRat(3, 10)) != 0 {
		t.Fatalf("expected exact 0.3, got %s", sum.FloatString(10))
	}
}

func TestCryptoEncryptDecryptAndBlindIndex(t *testing.T) {
	t.Setenv("APP_ENV", "dev")
	key, err := LoadPIIKey()
	if err != nil {
		t.Fatalf("LoadPIIKey: %v", err)
	}
	nik := "3174012345678901"
	enc, err := EncryptField(key, nik)
	if err != nil {
		t.Fatalf("EncryptField: %v", err)
	}
	if enc == nik {
		t.Fatal("ciphertext must differ from plaintext")
	}
	dec, err := DecryptField(key, enc)
	if err != nil || dec != nik {
		t.Fatalf("DecryptField = %q, err=%v, want %q", dec, err, nik)
	}
	h1 := HashLookup(key, " "+nik+" ")
	h2 := HashLookup(key, nik)
	if h1 == "" || h1 != h2 {
		t.Fatalf("HashLookup mismatch: %q vs %q", h1, h2)
	}
	if masked := MaskNationalID(nik); masked != "************8901" {
		t.Fatalf("MaskNationalID = %q", masked)
	}
}

func TestPIIKeyringRotationDecryptAndBlindIndex(t *testing.T) {
	oldKeyHex := "1111111111111111111111111111111111111111111111111111111111111111"
	newKeyHex := "2222222222222222222222222222222222222222222222222222222222222222"

	// Encrypt and hash with old key before rotation.
	t.Setenv("APP_ENV", "production")
	t.Setenv("PII_ENCRYPTION_KEY", oldKeyHex)
	t.Setenv("PII_ENCRYPTION_KEY_CURRENT_VERSION", "1")
	oldKR, err := LoadPIIKeyring()
	if err != nil {
		t.Fatalf("LoadPIIKeyring old: %v", err)
	}
	if oldKR.CurrentVersionTag() != "v1" {
		t.Fatalf("CurrentVersionTag = %q, want v1", oldKR.CurrentVersionTag())
	}
	oldCipher, err := oldKR.EncryptField("3174011234560009")
	if err != nil {
		t.Fatalf("oldKR.EncryptField: %v", err)
	}
	oldHash := oldKR.HashLookup("3174011234560009")

	// Rotate to new key while keeping old key via PII_ENCRYPTION_KEY_PREVIOUS.
	t.Setenv("PII_ENCRYPTION_KEY", newKeyHex)
	t.Setenv("PII_ENCRYPTION_KEY_PREVIOUS", oldKeyHex)
	t.Setenv("PII_ENCRYPTION_KEY_CURRENT_VERSION", "2")
	newKR, err := LoadPIIKeyring()
	if err != nil {
		t.Fatalf("LoadPIIKeyring rotated: %v", err)
	}
	if newKR.CurrentVersionTag() != "v2" {
		t.Fatalf("CurrentVersionTag = %q, want v2", newKR.CurrentVersionTag())
	}
	gotOld, err := newKR.DecryptField("v1", oldCipher)
	if err != nil || gotOld != "3174011234560009" {
		t.Fatalf("DecryptField after rotation got=%q err=%v", gotOld, err)
	}
	newCipher, err := newKR.EncryptField("9876543210")
	if err != nil {
		t.Fatalf("newKR.EncryptField: %v", err)
	}
	gotNew, err := newKR.DecryptField("", newCipher)
	if err != nil || gotNew != "9876543210" {
		t.Fatalf("DecryptField new cipher got=%q err=%v", gotNew, err)
	}
	candidates := newKR.HashLookupCandidates("3174011234560009")
	var matchedOld bool
	for _, h := range candidates {
		if h == oldHash {
			matchedOld = true
			break
		}
	}
	if !matchedOld || len(candidates) < 2 {
		t.Fatalf("HashLookupCandidates missing previous key hash: candidates=%v", candidates)
	}
}

func TestClassifyPGErrorAndEmptyScope(t *testing.T) {
	if ClassifyPGError(pgx.ErrNoRows) != PGNotFound {
		t.Fatal("expected PGNotFound for ErrNoRows")
	}
	if ClassifyPGError(&pgconn.PgError{Code: "42501"}) != PGRLS {
		t.Fatal("expected PGRLS for 42501")
	}
	if ClassifyPGError(errors.New("other")) != PGUnknown {
		t.Fatal("expected PGUnknown")
	}
	db := &DB{}
	if err := db.WithOrgScope(context.Background(), nil, nil); err == nil {
		t.Fatal("expected empty org scope to fail")
	}
}

func TestRequireTLSInProduction(t *testing.T) {
	cases := []struct {
		name    string
		env     string
		dsn     string
		wantErr bool
	}{
		{"dev allows disable", "development", "postgres://u@h:5432/db?sslmode=disable", false},
		{"prod rejects disable", "production", "postgres://u@h:5432/db?sslmode=disable", true},
		{"prod rejects prefer", "production", "postgres://u@h:5432/db?sslmode=prefer", true},
		{"prod rejects allow", "production", "postgres://u@h:5432/db?sslmode=allow", true},
		{"prod accepts require", "production", "postgres://u@h:5432/db?sslmode=require", false},
		{"prod accepts verify-full", "production", "postgres://u@h:5432/db?sslmode=verify-full", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("APP_ENV", tc.env)
			cfg, err := pgxpool.ParseConfig(tc.dsn)
			if err != nil {
				t.Fatal(err)
			}
			if got := requireTLSInProduction(cfg); (got != nil) != tc.wantErr {
				t.Fatalf("wantErr=%v got=%v", tc.wantErr, got)
			}
		})
	}
}

func TestOptionalDateAndTimestampHelpers(t *testing.T) {
	// ParseOptionalDate: nil and blank return invalid date without error.
	d, err := ParseOptionalDate(nil)
	if err != nil || d.Valid {
		t.Fatalf("ParseOptionalDate(nil) = (%+v, %v), want invalid/nil", d, err)
	}
	blank := "   "
	d, err = ParseOptionalDate(&blank)
	if err != nil || d.Valid {
		t.Fatalf("ParseOptionalDate(blank) = (%+v, %v), want invalid/nil", d, err)
	}
	validRaw := " 2026-11-29 "
	d, err = ParseOptionalDate(&validRaw)
	if err != nil || !d.Valid || FormatDate(d) != "2026-11-29" {
		t.Fatalf("ParseOptionalDate(valid) = (%+v, %v)", d, err)
	}
	badRaw := "29-11-2026"
	if _, err := ParseOptionalDate(&badRaw); err == nil {
		t.Fatal("expected error for malformed date")
	}

	// FormatOptionalDate
	if got := FormatOptionalDate(pgtype.Date{}); got != nil {
		t.Fatalf("FormatOptionalDate(invalid) = %v, want nil", *got)
	}
	if got := FormatOptionalDate(d); got == nil || *got != "2026-11-29" {
		t.Fatalf("FormatOptionalDate(valid) = %v, want 2026-11-29", got)
	}

	// FormatOptionalTimestamp
	if got := FormatOptionalTimestamp(pgtype.Timestamptz{}); got != nil {
		t.Fatalf("FormatOptionalTimestamp(invalid) = %v, want nil", *got)
	}
	wib := time.FixedZone("WIB", 7*3600)
	ts := pgtype.Timestamptz{
		Time:  time.Date(2026, 11, 29, 19, 30, 0, 0, wib),
		Valid: true,
	}
	if got := FormatOptionalTimestamp(ts); got == nil || *got != "2026-11-29T12:30:00Z" {
		t.Fatalf("FormatOptionalTimestamp(valid) = %v, want 2026-11-29T12:30:00Z", got)
	}
}
