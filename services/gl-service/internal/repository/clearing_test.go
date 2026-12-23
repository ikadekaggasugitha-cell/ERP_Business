package repository

import (
	"errors"
	"math/big"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/gl-service/internal/gldb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func clearingNum(t *testing.T, raw string) pgtype.Numeric {
	t.Helper()
	n, err := platform.ParseNumeric(raw)
	if err != nil {
		t.Fatalf("ParseNumeric(%q): %v", raw, err)
	}
	return n
}

func clearingItem(t *testing.T, status, remaining, remainingFn, rate string) gldb.GlOpenItem {
	t.Helper()
	return gldb.GlOpenItem{
		ID:                        uuid.New(),
		OrganizationID:            uuid.New(),
		AccountID:                 uuid.New(),
		SourceModule:              "AP",
		SourceDocumentRef:         "PI-001",
		Side:                      "Credit",
		CurrencyCode:              "USD",
		ExchangeRate:              clearingNum(t, rate),
		RemainingAmount:           clearingNum(t, remaining),
		RemainingFunctionalAmount: clearingNum(t, remainingFn),
		Status:                    status,
		RowVersion:                1,
	}
}

func assertClearingAPIError(t *testing.T, err error, status int, code string) {
	t.Helper()
	var ae *httpx.APIError
	if !errors.As(err, &ae) {
		t.Fatalf("error = %v, want APIError status=%d code=%s", err, status, code)
	}
	if ae.Status != status || ae.Code != code {
		t.Fatalf("APIError = (%d, %q), want (%d, %q): %s", ae.Status, ae.Code, status, code, ae.Message)
	}
}

func assertNumericString(t *testing.T, n pgtype.Numeric, want string) {
	t.Helper()
	if got := platform.FormatNumeric(n, 4); got != want {
		t.Fatalf("numeric = %s, want %s", got, want)
	}
}

func TestComputeOpenItemClearingPartialUsesExactRate(t *testing.T) {
	item := clearingItem(t, "Open", "100.0000", "1500000.0000", "15000.00000000")
	calc, err := computeOpenItemClearing(item, big.NewRat(30, 1))
	if err != nil {
		t.Fatalf("computeOpenItemClearing: %v", err)
	}
	if calc.status != "PartiallyCleared" {
		t.Fatalf("status = %q, want PartiallyCleared", calc.status)
	}
	assertNumericString(t, calc.amount, "30.0000")
	assertNumericString(t, calc.clearedFunctional, "450000.0000")
	assertNumericString(t, calc.remainingAmount, "70.0000")
	assertNumericString(t, calc.remainingFunc, "1050000.0000")
}

func TestComputeOpenItemClearingFullDefaultUsesStoredFunctionalResidual(t *testing.T) {
	item := clearingItem(t, "PartiallyCleared", "70.1234", "1051851.1234", "15000.00000000")
	calc, err := computeOpenItemClearing(item, nil)
	if err != nil {
		t.Fatalf("computeOpenItemClearing: %v", err)
	}
	if calc.status != "Cleared" {
		t.Fatalf("status = %q, want Cleared", calc.status)
	}
	assertNumericString(t, calc.amount, "70.1234")
	assertNumericString(t, calc.clearedFunctional, "1051851.1234")
	assertNumericString(t, calc.remainingAmount, "0.0000")
	assertNumericString(t, calc.remainingFunc, "0.0000")

	explicit, err := computeOpenItemClearing(item, big.NewRat(701234, 10000))
	if err != nil {
		t.Fatalf("explicit full clear: %v", err)
	}
	if explicit.status != "Cleared" || platform.FormatNumeric(explicit.clearedFunctional, 4) != "1051851.1234" {
		t.Fatalf("explicit full clear = %+v", explicit)
	}
}

func TestComputeOpenItemClearingRejectsOverClearAndInvalidAmounts(t *testing.T) {
	item := clearingItem(t, "Open", "100.0000", "1500000.0000", "15000.00000000")

	_, err := computeOpenItemClearing(item, big.NewRat(1000001, 10000))
	assertClearingAPIError(t, err, 422, "OPEN_ITEM_OVER_CLEARED")

	_, err = computeOpenItemClearing(item, new(big.Rat))
	assertClearingAPIError(t, err, 400, "VALIDATION_ERROR")

	_, err = computeOpenItemClearing(item, big.NewRat(-5, 1))
	assertClearingAPIError(t, err, 400, "VALIDATION_ERROR")

	_, err = computeOpenItemClearing(item, big.NewRat(1, 100000))
	assertClearingAPIError(t, err, 400, "VALIDATION_ERROR")
}

func TestComputeOpenItemClearingRejectsAlreadyClearedAndFunctionalOverdraw(t *testing.T) {
	cleared := clearingItem(t, "Cleared", "100.0000", "1500000.0000", "15000.00000000")
	_, err := computeOpenItemClearing(cleared, nil)
	assertClearingAPIError(t, err, 409, "OPEN_ITEM_ALREADY_CLEARED")

	zeroRemaining := clearingItem(t, "Open", "0.0000", "0.0000", "15000.00000000")
	_, err = computeOpenItemClearing(zeroRemaining, nil)
	assertClearingAPIError(t, err, 409, "OPEN_ITEM_ALREADY_CLEARED")

	tinyFunctional := clearingItem(t, "PartiallyCleared", "1.0000", "0.0001", "1.00000000")
	_, err = computeOpenItemClearing(tinyFunctional, big.NewRat(1, 2))
	assertClearingAPIError(t, err, 422, "OPEN_ITEM_OVER_CLEARED")
}

func TestComputeOpenItemClearingFallsBackToRateOneWhenInvalid(t *testing.T) {
	item := clearingItem(t, "Open", "10.0000", "10.0000", "0")
	item.ExchangeRate = pgtype.Numeric{}
	calc, err := computeOpenItemClearing(item, big.NewRat(4, 1))
	if err != nil {
		t.Fatalf("computeOpenItemClearing: %v", err)
	}
	assertNumericString(t, calc.clearedFunctional, "4.0000")
	assertNumericString(t, calc.remainingAmount, "6.0000")
	assertNumericString(t, calc.remainingFunc, "6.0000")
}

func TestClearingJournalNoPrefixes(t *testing.T) {
	manual := clearingJournalNo("MANUAL")
	if !strings.HasPrefix(manual, "CLR-") || len(manual) != len("CLR-")+32 {
		t.Fatalf("manual journal no = %q", manual)
	}
	writeOff := clearingJournalNo("GRIR_WRITEOFF")
	if !strings.HasPrefix(writeOff, "MR11-") || len(writeOff) != len("MR11-")+32 {
		t.Fatalf("write-off journal no = %q", writeOff)
	}
}
