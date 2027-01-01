package repository

import (
	"math/big"
	"testing"
)

func TestConvertUOMQuantityExactRat(t *testing.T) {
	out, err := ConvertUOMQuantity(big.NewRat(3, 2), big.NewRat(12, 1), big.NewRat(4, 1))
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	// 1.5 * 12 / 4 = 4.5
	if out.Cmp(big.NewRat(9, 2)) != 0 {
		t.Fatalf("expected 9/2, got %s", out.RatString())
	}
	if _, err := ConvertUOMQuantity(big.NewRat(1, 1), big.NewRat(0, 1), big.NewRat(1, 1)); err == nil {
		t.Fatal("expected error for zero factor")
	}
}
