package repository

import (
	"context"
	"errors"
	"math/big"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/gl-service/internal/gldb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type ClearOpenItemParams struct {
	OrganizationID  uuid.UUID
	OpenItemID      uuid.UUID
	RowVersion      int32
	OffsetAccountID uuid.UUID
	Amount          *big.Rat
	ClearingDate    pgtype.Date
	Description     string
	CorrelationID   uuid.UUID
	Actor           uuid.UUID
}

type ClearGRIRClearingParams struct {
	OrganizationID  uuid.UUID
	GrIrClearingID  uuid.UUID
	RowVersion      int32
	OffsetAccountID uuid.UUID
	Amount          *big.Rat
	ClearingDate    pgtype.Date
	Description     string
	CorrelationID   uuid.UUID
	Actor           uuid.UUID
}

type ClearOpenItemResult struct {
	OpenItem         gldb.GlOpenItem
	GrIrClearing     *gldb.GlGrIrClearing
	ClearingDocument gldb.GlClearingDocument
	JournalEntry     gldb.GlJournalEntry
}

type clearingAmounts struct {
	amount            pgtype.Numeric
	clearedFunctional pgtype.Numeric
	remainingAmount   pgtype.Numeric
	remainingFunc     pgtype.Numeric
	status            string
}

func zeroNumeric() pgtype.Numeric {
	n, _ := platform.ParseNumeric("0")
	return n
}

func oneNumeric() pgtype.Numeric {
	n, _ := platform.ParseNumeric("1")
	return n
}

func roundRat(n *big.Rat, scale int) (*big.Rat, pgtype.Numeric, error) {
	num, err := platform.RatToNumeric(n, scale)
	if err != nil {
		return nil, pgtype.Numeric{}, err
	}
	return platform.NumericToRat(num), num, nil
}

// computeOpenItemClearing validates amount against the open item and computes
// exact residual functional amounts (full close uses the stored remainder).
func computeOpenItemClearing(item gldb.GlOpenItem, rawAmount *big.Rat) (clearingAmounts, error) {
	if strings.EqualFold(item.Status, "Cleared") {
		return clearingAmounts{}, httpx.Conflict("OPEN_ITEM_ALREADY_CLEARED", "open item sudah lunas")
	}
	remaining := platform.NumericToRat(item.RemainingAmount)
	remainingFn := platform.NumericToRat(item.RemainingFunctionalAmount)
	if remaining.Sign() <= 0 {
		return clearingAmounts{}, httpx.Conflict("OPEN_ITEM_ALREADY_CLEARED", "open item sudah lunas")
	}
	amount := new(big.Rat).Set(remaining)
	if rawAmount != nil {
		amount.Set(rawAmount)
	}
	if amount.Sign() <= 0 {
		return clearingAmounts{}, httpx.BadRequest("amount harus > 0")
	}
	amountRat, amountNum, err := roundRat(amount, 4)
	if err != nil {
		return clearingAmounts{}, err
	}
	if amountRat.Sign() <= 0 {
		return clearingAmounts{}, httpx.BadRequest("amount harus > 0")
	}
	if amountRat.Cmp(remaining) > 0 {
		return clearingAmounts{}, httpx.Unprocessable("OPEN_ITEM_OVER_CLEARED", "amount melebihi sisa open item",
			httpx.Detail{Field: "amount", Issue: "amount=" + amountRat.FloatString(4) + ", remaining=" + remaining.FloatString(4)})
	}

	if amountRat.Cmp(remaining) == 0 {
		return clearingAmounts{
			amount:            amountNum,
			clearedFunctional: item.RemainingFunctionalAmount,
			remainingAmount:   zeroNumeric(),
			remainingFunc:     zeroNumeric(),
			status:            "Cleared",
		}, nil
	}

	rate := platform.NumericToRat(item.ExchangeRate)
	if !item.ExchangeRate.Valid || rate.Sign() <= 0 {
		rate = big.NewRat(1, 1)
	}
	fnRat, fnNum, err := roundRat(new(big.Rat).Mul(amountRat, rate), 4)
	if err != nil {
		return clearingAmounts{}, err
	}
	newRemaining := new(big.Rat).Sub(remaining, amountRat)
	newRemainingFn := new(big.Rat).Sub(remainingFn, fnRat)
	if newRemaining.Sign() < 0 || newRemainingFn.Sign() < 0 {
		return clearingAmounts{}, httpx.Unprocessable("OPEN_ITEM_OVER_CLEARED", "functional sisa open item menjadi negatif",
			httpx.Detail{Field: "amount", Issue: "functional=" + fnRat.FloatString(4)})
	}
	remRat, remNum, err := roundRat(newRemaining, 4)
	if err != nil {
		return clearingAmounts{}, err
	}
	remFnRat, remFnNum, err := roundRat(newRemainingFn, 4)
	if err != nil {
		return clearingAmounts{}, err
	}
	if remRat.Sign() <= 0 || remFnRat.Sign() < 0 {
		return clearingAmounts{}, httpx.Unprocessable("OPEN_ITEM_OVER_CLEARED", "amount melebihi sisa open item",
			httpx.Detail{Field: "amount", Issue: "remaining=" + remRat.FloatString(4)})
	}
	return clearingAmounts{
		amount:            amountNum,
		clearedFunctional: fnNum,
		remainingAmount:   remNum,
		remainingFunc:     remFnNum,
		status:            "PartiallyCleared",
	}, nil
}

func clearingJournalNo(clearingType string) string {
	prefix := "CLR-"
	if clearingType == "GRIR_WRITEOFF" {
		prefix = "MR11-"
	}
	return prefix + strings.ReplaceAll(uuid.NewString(), "-", "")
}

func (r *JournalRepository) ListOpenItems(
	ctx context.Context,
	scope []uuid.UUID,
	p gldb.ListOpenItemsParams,
) ([]gldb.GlOpenItem, int64, error) {
	var rows []gldb.GlOpenItem
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := gldb.New(tx)
		var err error
		rows, err = q.ListOpenItems(ctx, p)
		if err != nil {
			return err
		}
		total, err = q.CountOpenItems(ctx, gldb.CountOpenItemsParams{
			AccountID:         p.AccountID,
			Status:            p.Status,
			SourceModule:      p.SourceModule,
			SourceDocumentRef: p.SourceDocumentRef,
		})
		return err
	})
	return rows, total, err
}

func (r *JournalRepository) ListGRIRClearings(
	ctx context.Context,
	scope []uuid.UUID,
	p gldb.ListGRIRClearingsParams,
) ([]gldb.GlGrIrClearing, int64, error) {
	var rows []gldb.GlGrIrClearing
	var total int64
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := gldb.New(tx)
		var err error
		rows, err = q.ListGRIRClearings(ctx, p)
		if err != nil {
			return err
		}
		total, err = q.CountGRIRClearings(ctx, gldb.CountGRIRClearingsParams{
			Status:   p.Status,
			VendorID: p.VendorID,
			GrRef:    p.GrRef,
			PoRef:    p.PoRef,
		})
		return err
	})
	return rows, total, err
}

func (r *JournalRepository) ClearOpenItem(
	ctx context.Context,
	scope []uuid.UUID,
	in ClearOpenItemParams,
) (ClearOpenItemResult, error) {
	var out ClearOpenItemResult
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := gldb.New(tx)
		preview, err := q.GetOpenItem(ctx, in.OpenItemID)
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.NotFound("open item tidak ditemukan")
		}
		if err != nil {
			return err
		}
		if preview.OrganizationID != in.OrganizationID {
			return httpx.NotFound("open item tidak ditemukan")
		}

		var grir *gldb.GlGrIrClearing
		if strings.EqualFold(preview.SourceModule, "GRIR") {
			gr, err := q.GetGRIRClearingByRefForUpdate(ctx, gldb.GetGRIRClearingByRefForUpdateParams{
				OrganizationID:  in.OrganizationID,
				GoodsReceiptRef: preview.SourceDocumentRef,
			})
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.Conflict("GRIR_CLEARING_MISSING", "gr_ir_clearing untuk open item GRIR tidak ditemukan")
			}
			if err != nil {
				return err
			}
			grir = &gr
		}

		item, err := q.GetOpenItemForUpdate(ctx, in.OpenItemID)
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.NotFound("open item tidak ditemukan")
		}
		if err != nil {
			return err
		}
		if item.OrganizationID != in.OrganizationID {
			return httpx.NotFound("open item tidak ditemukan")
		}
		if item.RowVersion != in.RowVersion {
			return httpx.Conflict("STALE_ROW_VERSION", "rowVersion open item basi")
		}

		out, err = postClearingTx(ctx, q, clearingTxInput{
			organizationID:  in.OrganizationID,
			item:            item,
			grir:            grir,
			clearingType:    "MANUAL",
			offsetAccountID: in.OffsetAccountID,
			amount:          in.Amount,
			clearingDate:    in.ClearingDate,
			description:     in.Description,
			actor:           in.Actor,
			correlationID:   in.CorrelationID,
		})
		return err
	})
	return out, err
}

func (r *JournalRepository) ClearGRIRClearing(
	ctx context.Context,
	scope []uuid.UUID,
	in ClearGRIRClearingParams,
) (ClearOpenItemResult, error) {
	var out ClearOpenItemResult
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := gldb.New(tx)
		gr, err := q.GetGRIRClearingForUpdate(ctx, in.GrIrClearingID)
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.NotFound("gr-ir clearing tidak ditemukan")
		}
		if err != nil {
			return err
		}
		if gr.OrganizationID != in.OrganizationID {
			return httpx.NotFound("gr-ir clearing tidak ditemukan")
		}
		if gr.RowVersion != in.RowVersion {
			return httpx.Conflict("STALE_ROW_VERSION", "rowVersion gr-ir clearing basi")
		}
		item, err := q.GetOpenItemBySourceForUpdate(ctx, gldb.GetOpenItemBySourceForUpdateParams{
			OrganizationID:    in.OrganizationID,
			SourceModule:      "GRIR",
			SourceDocumentRef: gr.GoodsReceiptRef,
			Side:              "Credit",
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.NotFound("open item GRIR tidak ditemukan")
		}
		if err != nil {
			return err
		}
		if item.OrganizationID != in.OrganizationID {
			return httpx.NotFound("open item GRIR tidak ditemukan")
		}
		out, err = postClearingTx(ctx, q, clearingTxInput{
			organizationID:  in.OrganizationID,
			item:            item,
			grir:            &gr,
			clearingType:    "GRIR_WRITEOFF",
			offsetAccountID: in.OffsetAccountID,
			amount:          in.Amount,
			clearingDate:    in.ClearingDate,
			description:     in.Description,
			actor:           in.Actor,
			correlationID:   in.CorrelationID,
		})
		return err
	})
	return out, err
}

type clearingTxInput struct {
	organizationID  uuid.UUID
	item            gldb.GlOpenItem
	grir            *gldb.GlGrIrClearing
	clearingType    string
	offsetAccountID uuid.UUID
	amount          *big.Rat
	clearingDate    pgtype.Date
	description     string
	actor           uuid.UUID
	correlationID   uuid.UUID
}

func postClearingTx(ctx context.Context, q *gldb.Queries, in clearingTxInput) (ClearOpenItemResult, error) {
	var out ClearOpenItemResult
	if in.offsetAccountID == uuid.Nil {
		return out, httpx.BadRequest("offsetAccountId wajib diisi")
	}
	if !in.clearingDate.Valid {
		return out, httpx.BadRequest("clearingDate wajib diisi")
	}
	if in.actor == uuid.Nil {
		return out, httpx.BadRequest("actor wajib diisi")
	}
	calc, err := computeOpenItemClearing(in.item, in.amount)
	if err != nil {
		return out, err
	}
	if in.item.JournalEntryID == nil {
		return out, httpx.Unprocessable("OPEN_ITEM_JOURNAL_MISSING", "jurnal asal open item tidak ditemukan")
	}
	orig, err := q.GetJournalEntryByID(ctx, *in.item.JournalEntryID)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, httpx.Unprocessable("OPEN_ITEM_JOURNAL_MISSING", "jurnal asal open item tidak ditemukan")
	}
	if err != nil {
		return out, err
	}
	if orig.OrganizationID != in.organizationID {
		return out, httpx.Unprocessable("OPEN_ITEM_JOURNAL_MISSING", "jurnal asal open item tidak ditemukan")
	}
	if err := checkFiscalPeriodOpen(ctx, q, in.organizationID, orig.FiscalPeriodID); err != nil {
		return out, err
	}

	rate := in.item.ExchangeRate
	if !rate.Valid || platform.NumericToRat(rate).Sign() <= 0 {
		rate = oneNumeric()
	}
	currency := strings.ToUpper(strings.TrimSpace(in.item.CurrencyCode))
	if currency == "" {
		currency = "IDR"
	}
	corr := in.correlationID
	if corr == uuid.Nil {
		corr = uuid.New()
	}
	journalNo := clearingJournalNo(in.clearingType)
	desc := strings.TrimSpace(in.description)
	if desc == "" {
		desc = "Open item clearing " + in.item.SourceDocumentRef
		if in.clearingType == "GRIR_WRITEOFF" {
			desc = "GR/IR write-off " + in.item.SourceDocumentRef
		}
	}
	srcRef := in.item.SourceDocumentRef
	srcModule := "GL"
	zero := zeroNumeric()

	itemLine := gldb.CreateJournalLineParams{
		OrganizationID:    in.organizationID,
		LineNo:            1,
		AccountID:         in.item.AccountID,
		FunctionalAmount:  calc.clearedFunctional,
		BusinessPartnerID: in.item.BusinessPartnerID,
		Description:       &desc,
		CreatedBy:         in.actor,
	}
	offsetLine := gldb.CreateJournalLineParams{
		OrganizationID:   in.organizationID,
		LineNo:           2,
		AccountID:        in.offsetAccountID,
		FunctionalAmount: calc.clearedFunctional,
		Description:      &desc,
		CreatedBy:        in.actor,
	}
	if strings.EqualFold(in.item.Side, "Debit") {
		itemLine.CreditAmount = calc.amount
		itemLine.DebitAmount = zero
		offsetLine.DebitAmount = calc.amount
		offsetLine.CreditAmount = zero
	} else {
		itemLine.DebitAmount = calc.amount
		itemLine.CreditAmount = zero
		offsetLine.CreditAmount = calc.amount
		offsetLine.DebitAmount = zero
	}

	entry := gldb.CreateJournalEntryParams{
		OrganizationID:          in.organizationID,
		JournalNo:               journalNo,
		FinancialOrganizationID: orig.FinancialOrganizationID,
		LedgerID:                orig.LedgerID,
		FiscalPeriodID:          orig.FiscalPeriodID,
		PostingDate:             in.clearingDate,
		JournalSource:           "Clearing",
		SourceModule:            &srcModule,
		SourceDocumentRef:       &srcRef,
		CurrencyCode:            currency,
		ExchangeRate:            rate,
		CorrelationID:           corr,
		CreatedBy:               in.actor,
	}
	row, err := q.CreateJournalEntry(ctx, entry)
	if err != nil {
		return out, err
	}
	lines := []gldb.CreateJournalLineParams{itemLine, offsetLine}
	listLines := make([]gldb.ListJournalLinesRow, 0, len(lines))
	for i := range lines {
		lines[i].JournalEntryID = row.ID
		lines[i].PostingDate = row.PostingDate
		if err := q.CreateJournalLine(ctx, lines[i]); err != nil {
			return out, err
		}
		listLines = append(listLines, gldb.ListJournalLinesRow{
			LineNo:            lines[i].LineNo,
			AccountID:         lines[i].AccountID,
			DebitAmount:       lines[i].DebitAmount,
			CreditAmount:      lines[i].CreditAmount,
			FunctionalAmount:  lines[i].FunctionalAmount,
			BusinessPartnerID: lines[i].BusinessPartnerID,
			Description:       lines[i].Description,
		})
	}
	if _, err := q.PostJournalEntry(ctx, gldb.PostJournalEntryParams{
		ID:          row.ID,
		PostingDate: row.PostingDate,
		RowVersion:  row.RowVersion,
		UpdatedBy:   &in.actor,
	}); err != nil {
		return out, err
	}
	fullEntry := gldb.GlJournalEntry{
		ID:                      row.ID,
		OrganizationID:          in.organizationID,
		JournalNo:               journalNo,
		FinancialOrganizationID: orig.FinancialOrganizationID,
		LedgerID:                orig.LedgerID,
		FiscalPeriodID:          orig.FiscalPeriodID,
		PostingDate:             row.PostingDate,
		JournalSource:           "Clearing",
		SourceModule:            &srcModule,
		SourceDocumentRef:       &srcRef,
		CurrencyCode:            currency,
		ExchangeRate:            rate,
		Status:                  "Posted",
		CorrelationID:           corr,
		RowVersion:              row.RowVersion + 1,
	}
	if err := upsertBalancesAndEmitOutbox(ctx, q, fullEntry, listLines, in.actor, "", srcRef); err != nil {
		return out, err
	}

	updatedBy := in.actor
	n, err := q.UpdateOpenItemAfterClearing(ctx, gldb.UpdateOpenItemAfterClearingParams{
		ID:                        in.item.ID,
		RemainingAmount:           calc.remainingAmount,
		RemainingFunctionalAmount: calc.remainingFunc,
		Status:                    calc.status,
		UpdatedBy:                 &updatedBy,
		RowVersion:                in.item.RowVersion,
	})
	if err != nil {
		return out, err
	}
	if n == 0 {
		return out, clearingConflict()
	}
	updatedItem, err := q.GetOpenItem(ctx, in.item.ID)
	if err != nil {
		return out, err
	}

	var grirClearingID *uuid.UUID
	if in.grir != nil {
		grRemaining := platform.NumericToRat(in.grir.RemainingAmount)
		if calcAmount := platform.NumericToRat(calc.amount); calcAmount.Cmp(grRemaining) > 0 {
			return out, clearingConflict()
		}
		newRemaining := new(big.Rat).Sub(grRemaining, platform.NumericToRat(calc.amount))
		newCleared := new(big.Rat).Add(platform.NumericToRat(in.grir.ClearedAmount), platform.NumericToRat(calc.amount))
		_, newRemainingNum, err := roundRat(newRemaining, 4)
		if err != nil {
			return out, err
		}
		_, newClearedNum, err := roundRat(newCleared, 4)
		if err != nil {
			return out, err
		}
		if (newRemaining.Sign() == 0) != (calc.status == "Cleared") {
			return out, clearingConflict()
		}
		grStatus := "PartiallyCleared"
		if newRemaining.Sign() == 0 {
			if in.clearingType == "GRIR_WRITEOFF" {
				grStatus = "WrittenOff"
			} else {
				grStatus = "Cleared"
			}
		}
		m, err := q.UpdateGRIRClearingAmounts(ctx, gldb.UpdateGRIRClearingAmountsParams{
			ID:              in.grir.ID,
			ClearedAmount:   newClearedNum,
			RemainingAmount: newRemainingNum,
			Status:          grStatus,
			UpdatedBy:       &updatedBy,
			RowVersion:      in.grir.RowVersion,
		})
		if err != nil {
			return out, err
		}
		if m == 0 {
			return out, clearingConflict()
		}
		updatedGr, err := q.GetGRIRClearing(ctx, in.grir.ID)
		if err != nil {
			return out, err
		}
		out.GrIrClearing = &updatedGr
		grirClearingID = &updatedGr.ID
	}

	docRef := journalNo
	doc, err := q.CreateClearingDocument(ctx, gldb.CreateClearingDocumentParams{
		OrganizationID:    in.organizationID,
		OpenItemID:        in.item.ID,
		GrIrClearingID:    grirClearingID,
		ClearingType:      in.clearingType,
		ClearingDate:      in.clearingDate,
		SourceDocumentRef: &docRef,
		JournalEntryID:    &row.ID,
		ClearingAmount:    calc.amount,
		DiscountAmount:    zero,
		FunctionalAmount:  calc.clearedFunctional,
		RemainingAmount:   calc.remainingAmount,
		FxGainLossAmount:  zero,
		CreatedBy:         in.actor,
	})
	if err != nil {
		return out, err
	}
	out.OpenItem = updatedItem
	out.ClearingDocument = doc
	out.JournalEntry = fullEntry
	return out, nil
}
